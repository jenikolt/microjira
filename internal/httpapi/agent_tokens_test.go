// agent_tokens_test.go proves task 081 AC-1 and AC-2 through the real root
// handler and real migrations. Responses are also checked against the OpenAPI
// contract, so the generated schema remains an independent oracle (A-15).
package httpapi_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"microjira/internal/apigen"
)

const agentTokensPath = "/api/v1/agent-tokens"

var agentTokenValuePattern = regexp.MustCompile(`^mj_[A-Za-z0-9_-]{43}$`)

// validateAgentTokenResponse validates one response against the embedded
// OpenAPI operation, including its status, media type and response schema.
func validateAgentTokenResponse(t *testing.T, method, path string, res apiResponse) {
	t.Helper()

	spec, err := apigen.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}

	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatalf("build the OpenAPI router: %v", err)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, "http://microjira.test"+path, nil)
	if err != nil {
		t.Fatalf("build the validation request: %v", err)
	}

	route, pathParams, err := router.FindRoute(req)
	if err != nil {
		t.Fatalf("find the OpenAPI route for %s %s: %v", method, path, err)
	}

	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    req,
			PathParams: pathParams,
			Route:      route,
		},
		Status: res.Status,
		Header: res.Header,
	}
	input.SetBodyBytes(res.Body)

	if err := openapi3filter.ValidateResponse(t.Context(), input); err != nil {
		t.Errorf("%s %s response does not match OpenAPI: %v (body %q)", method, path, err, res.Body)
	}
}

// createAgentToken creates one token and answers its one-time secret and
// metadata. Every successful create is validated against M/2 and M/4.
func createAgentToken(t *testing.T, a *testAPI, name string) apigen.AgentTokenCreated {
	t.Helper()

	res := a.do(http.MethodPost, agentTokensPath, map[string]any{"name": name})
	validateAgentTokenResponse(t, http.MethodPost, agentTokensPath, res)

	if res.Status != http.StatusCreated {
		t.Fatalf("create Agent token %q: status %d, want 201 (body %q)", name, res.Status, res.Body)
	}

	return decodeJSON[apigen.AgentTokenCreated](t, res)
}

// listAgentTokens reads and validates the creation-ordered list.
func listAgentTokens(t *testing.T, a *testAPI) ([]apigen.AgentToken, apiResponse) {
	t.Helper()

	res := a.do(http.MethodGet, agentTokensPath, nil)
	validateAgentTokenResponse(t, http.MethodGet, agentTokensPath, res)

	if res.Status != http.StatusOK {
		t.Fatalf("list Agent tokens: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	return decodeJSON[[]apigen.AgentToken](t, res), res
}

// TestAgentTokenCreateAndList proves the one-time value, its exact encoding,
// metadata, stored hash and creation order without a secret in list responses.
func TestAgentTokenCreateAndList(t *testing.T) {
	a := newTestAPI(t)

	first := createAgentToken(t, a, " \tClaude Code\n ")
	if !agentTokenValuePattern.MatchString(first.Value) {
		t.Errorf("value = %q, want the 46-character mj_ base64url form", first.Value)
	}
	if first.Token.Id <= 0 {
		t.Errorf("token.id = %d, want a positive id", first.Token.Id)
	}
	if first.Token.Name != "Claude Code" {
		t.Errorf("token.name = %q, want the trimmed name", first.Token.Name)
	}
	if first.Token.CreatedAt != testNow.UnixMilli() {
		t.Errorf("token.createdAt = %d, want %d", first.Token.CreatedAt, testNow.UnixMilli())
	}
	if first.Token.LastUsedAt != nil {
		t.Errorf("token.lastUsedAt = %v, want null", *first.Token.LastUsedAt)
	}

	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(first.Value, "mj_"))
	if err != nil {
		t.Fatalf("decode the returned secret: %v", err)
	}
	if len(raw) != 32 {
		t.Fatalf("decoded secret length = %d, want 32", len(raw))
	}
	wantHash := sha256.Sum256(raw)

	var storedHash []byte
	var storedName string
	if err := a.db.QueryRowContext(t.Context(),
		`SELECT token_hash, name FROM agent_tokens WHERE id = ?`, first.Token.Id).
		Scan(&storedHash, &storedName); err != nil {
		t.Fatalf("read stored Agent token: %v", err)
	}
	if len(storedHash) != sha256.Size || !bytes.Equal(storedHash, wantHash[:]) {
		t.Errorf("stored token_hash is not the 32-byte SHA-256 of the decoded secret")
	}
	if storedName != "Claude Code" {
		t.Errorf("stored name = %q, want Claude Code", storedName)
	}

	a.clock.Advance(time.Minute)
	second := createAgentToken(t, a, "Codex")
	if second.Token.CreatedAt != a.clock.Now().UnixMilli() {
		t.Errorf("second createdAt = %d, want %d", second.Token.CreatedAt, a.clock.Now().UnixMilli())
	}

	tokens, listRes := listAgentTokens(t, a)
	if len(tokens) != 2 {
		t.Fatalf("list length = %d, want 2", len(tokens))
	}
	if tokens[0].Id != first.Token.Id || tokens[1].Id != second.Token.Id ||
		tokens[0].Name != "Claude Code" || tokens[1].Name != "Codex" {
		t.Errorf("list is not in creation order: %+v", tokens)
	}
	if bytes.Contains(listRes.Body, []byte(first.Value)) || bytes.Contains(listRes.Body, []byte(second.Value)) {
		t.Error("listAgentTokens returned a token value")
	}

	var rawList []map[string]json.RawMessage
	if err := json.Unmarshal(listRes.Body, &rawList); err != nil {
		t.Fatalf("decode the raw list: %v", err)
	}
	for index, item := range rawList {
		if _, exists := item["value"]; exists {
			t.Errorf("list item %d contains a value member", index)
		}
		if _, exists := item["tokenHash"]; exists {
			t.Errorf("list item %d contains a tokenHash member", index)
		}
	}
}

// TestAgentTokenNameRules proves trimming, blank and Unicode code-point limits,
// and case-insensitive uniqueness with the exact Problem field/error codes.
func TestAgentTokenNameRules(t *testing.T) {
	t.Run("blank", func(t *testing.T) {
		a := newTestAPI(t)
		res := a.do(http.MethodPost, agentTokensPath, map[string]any{"name": " \t\n "})
		validateAgentTokenResponse(t, http.MethodPost, agentTokensPath, res)
		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	})

	t.Run("unicode_code_points", func(t *testing.T) {
		a := newTestAPI(t)
		hundred := strings.Repeat("🙂", 100)
		created := createAgentToken(t, a, hundred)
		if created.Token.Name != hundred {
			t.Errorf("100-code-point name was not preserved")
		}

		res := a.do(http.MethodPost, agentTokensPath, map[string]any{"name": hundred + "🙂"})
		validateAgentTokenResponse(t, http.MethodPost, agentTokensPath, res)
		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeTooLong})
	})

	t.Run("case_insensitive_name_taken", func(t *testing.T) {
		a := newTestAPI(t)
		createAgentToken(t, a, "Claude Code")

		res := a.do(http.MethodPost, agentTokensPath, map[string]any{"name": "  claude code  "})
		validateAgentTokenResponse(t, http.MethodPost, agentTokensPath, res)
		wantProblem(t, res, http.StatusConflict, apigen.ErrorCodeNameTaken)

		tokens, _ := listAgentTokens(t, a)
		if len(tokens) != 1 {
			t.Errorf("tokens after the rejected duplicate = %d, want 1", len(tokens))
		}
	})
}

// TestAgentTokenLimit proves that row 20 succeeds and row 21 gets the new
// conflict code without changing the table.
func TestAgentTokenLimit(t *testing.T) {
	a := newTestAPI(t)

	for index := range 20 {
		createAgentToken(t, a, fmt.Sprintf("Agent %02d", index))
	}

	res := a.do(http.MethodPost, agentTokensPath, map[string]any{"name": "Twenty first"})
	validateAgentTokenResponse(t, http.MethodPost, agentTokensPath, res)
	wantProblem(t, res, http.StatusConflict, apigen.ErrorCodeTooManyAgentTokens)

	var count int
	if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM agent_tokens`).Scan(&count); err != nil {
		t.Fatalf("count Agent tokens: %v", err)
	}
	if count != 20 {
		t.Errorf("rows after the 21st create = %d, want 20", count)
	}
}

// TestAgentTokenConcurrentLimit starts 21 creates together. The count check
// and insert must share one immediate transaction: exactly 20 may commit.
func TestAgentTokenConcurrentLimit(t *testing.T) {
	a := newTestAPI(t)
	const attempts = 21

	start := make(chan struct{})
	responses := make([]apiResponse, attempts)
	var wg sync.WaitGroup
	wg.Add(attempts)

	for index := range attempts {
		go func() {
			defer wg.Done()
			<-start
			responses[index] = a.do(http.MethodPost, agentTokensPath,
				map[string]any{"name": fmt.Sprintf("Concurrent %02d", index)})
		}()
	}

	close(start)
	wg.Wait()

	created, conflicts := 0, 0
	for _, res := range responses {
		validateAgentTokenResponse(t, http.MethodPost, agentTokensPath, res)

		switch res.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
			wantProblem(t, res, http.StatusConflict, apigen.ErrorCodeTooManyAgentTokens)
		default:
			t.Errorf("concurrent create status = %d, want 201 or 409 (body %q)", res.Status, res.Body)
		}
	}
	if created != 20 || conflicts != 1 {
		t.Errorf("concurrent creates: created %d, conflicts %d; want 20 and 1", created, conflicts)
	}

	var count int
	if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM agent_tokens`).Scan(&count); err != nil {
		t.Fatalf("count Agent tokens: %v", err)
	}
	if count != 20 {
		t.Errorf("rows after concurrent creates = %d, want 20", count)
	}
}

// TestAgentTokenRevoke proves 204, an unknown-id 404, immediate removal from
// the list and reuse of the revoked token's name.
func TestAgentTokenRevoke(t *testing.T) {
	a := newTestAPI(t)
	created := createAgentToken(t, a, "Claude Code")
	path := agentTokensPath + "/" + strconv.FormatInt(created.Token.Id, 10)

	res := a.do(http.MethodDelete, path, nil)
	validateAgentTokenResponse(t, http.MethodDelete, path, res)
	wantNoContent(t, res)

	res = a.do(http.MethodDelete, path, nil)
	validateAgentTokenResponse(t, http.MethodDelete, path, res)
	wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)

	reused := createAgentToken(t, a, "claude code")
	if reused.Token.Name != "claude code" {
		t.Errorf("reused name = %q, want the new spelling", reused.Token.Name)
	}

	tokens, _ := listAgentTokens(t, a)
	if len(tokens) != 1 || tokens[0].Id != reused.Token.Id {
		t.Errorf("list after revoke and name reuse = %+v, want only id %d", tokens, reused.Token.Id)
	}
}
