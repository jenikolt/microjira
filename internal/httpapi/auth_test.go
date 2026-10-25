package httpapi_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/auth"
)

// sessionLifetime is the 30 days of P-17 in milliseconds.
const sessionLifetime = int64(2592000000)

// contentSecurityPolicy is the A-8 policy every response must carry.
const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// sessionRow is one row of the sessions table.
type sessionRow struct {
	ID         int64
	TokenHash  []byte
	CreatedAt  int64
	LastSeenAt int64
	ExpiresAt  int64
}

// sessions reads every row of the sessions table, oldest first.
func sessions(t *testing.T, a *testAPI) []sessionRow {
	t.Helper()

	rows, err := a.db.QueryContext(t.Context(),
		"SELECT id, token_hash, created_at, last_seen_at, expires_at FROM sessions ORDER BY id")
	if err != nil {
		t.Fatalf("read sessions: %v", err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close rows: %v", err)
		}
	}()

	var out []sessionRow

	for rows.Next() {
		var row sessionRow
		if err := rows.Scan(&row.ID, &row.TokenHash, &row.CreatedAt, &row.LastSeenAt, &row.ExpiresAt); err != nil {
			t.Fatalf("scan session: %v", err)
		}

		out = append(out, row)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read sessions: %v", err)
	}

	return out
}

// sessionCookie returns the session cookie the jar of client holds.
func sessionCookie(t *testing.T, a *testAPI, client *http.Client) *http.Cookie {
	t.Helper()

	target, err := url.Parse(a.srv.URL)
	if err != nil {
		t.Fatalf("parse %s: %v", a.srv.URL, err)
	}

	for _, cookie := range client.Jar.Cookies(target) {
		if strings.HasPrefix(cookie.Name, sessionCookiePrefix) {
			return cookie
		}
	}

	t.Fatal("the client holds no session cookie")

	return nil
}

// TestLogin proves AC-1 and AC-2: the right password starts a session, the
// wrong one answers 401 invalid_password, an empty one 400 required, and five
// failures block the IP for the rest of the window.
func TestLogin(t *testing.T) {
	t.Run("success_sets_cookie", func(t *testing.T) {
		a := newAnonTestAPI(t)

		res := a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})

		if res.Status != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
		}
		if len(res.Body) != 0 {
			t.Errorf("body: got %q, want empty", res.Body)
		}

		cookie := sessionCookie(t, a, a.client)

		if got := len(cookie.Value); got != 43 {
			t.Errorf("len(cookie value): got %d, want 43 (%q)", got, cookie.Value)
		}

		want := sessionCookiePrefix + a.instanceID + "=" + cookie.Value +
			"; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax"
		if got := res.Header.Get("Set-Cookie"); got != want {
			t.Errorf("Set-Cookie:\n got %q\nwant %q", got, want)
		}

		token, err := base64.RawURLEncoding.DecodeString(cookie.Value)
		if err != nil {
			t.Fatalf("decode token %q: %v", cookie.Value, err)
		}
		if len(token) != 32 {
			t.Errorf("len(token): got %d, want 32", len(token))
		}

		hash := sha256.Sum256(token)

		rows := sessions(t, a)
		if len(rows) != 1 {
			t.Fatalf("sessions: got %d rows, want 1", len(rows))
		}
		if !bytes.Equal(rows[0].TokenHash, hash[:]) {
			t.Errorf("token_hash: got %x, want sha256 of the token %x", rows[0].TokenHash, hash)
		}
		if rows[0].CreatedAt != rows[0].LastSeenAt {
			t.Errorf("created_at %d and last_seen_at %d differ", rows[0].CreatedAt, rows[0].LastSeenAt)
		}
		if want := a.clock.Now().UnixMilli() + sessionLifetime; rows[0].ExpiresAt != want {
			t.Errorf("expires_at: got %d, want %d", rows[0].ExpiresAt, want)
		}

		res = a.do(http.MethodGet, "/api/v1/auth/session", nil)

		if res.Status != http.StatusOK {
			t.Fatalf("getSession: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}
		if got, want := res.Header.Get("Content-Type"), contentTypeJSON; got != want {
			t.Errorf("getSession Content-Type: got %q, want %q", got, want)
		}

		body := decodeJSON[apigen.SessionStatus](t, res)
		if !body.Authenticated {
			t.Errorf("getSession body: got %+v, want authenticated true", body)
		}
	})

	t.Run("wrong_password", func(t *testing.T) {
		a := newAnonTestAPI(t)

		res := a.do(http.MethodPost, loginPath, map[string]string{"password": "not-the-password"})

		if res.Status != http.StatusUnauthorized {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusUnauthorized, res.Body)
		}

		problem := readProblem(t, res)
		if got, want := problem.Code, apigen.ErrorCodeInvalidPassword; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}
		if got := res.Header.Get("Set-Cookie"); got != "" {
			t.Errorf("Set-Cookie on a failed login: got %q, want none", got)
		}
		if got := len(sessions(t, a)); got != 0 {
			t.Errorf("sessions after a failed login: got %d, want 0", got)
		}
	})

	t.Run("empty_password", func(t *testing.T) {
		a := newAnonTestAPI(t)

		for name, body := range map[string]any{
			"empty":   map[string]string{"password": ""},
			"missing": map[string]any{},
		} {
			t.Run(name, func(t *testing.T) {
				res := a.do(http.MethodPost, loginPath, body)

				if res.Status != http.StatusBadRequest {
					t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusBadRequest, res.Body)
				}

				problem := readProblem(t, res)
				if got, want := problem.Code, apigen.ErrorCodeValidationFailed; got != want {
					t.Errorf("code: got %q, want %q", got, want)
				}
				if problem.Errors == nil {
					t.Fatal("errors is missing")
				}
				if got, want := (*problem.Errors)["password"], apigen.FieldCodeRequired; got != want {
					t.Errorf("errors.password: got %q, want %q", got, want)
				}
				if got := len(sessions(t, a)); got != 0 {
					t.Errorf("sessions after a rejected body: got %d, want 0", got)
				}
			})
		}
	})

	t.Run("throttled_per_ip", func(t *testing.T) {
		a := newAnonTestAPI(t)

		// Five failures one minute apart.
		for i := range 5 {
			res := a.do(http.MethodPost, loginPath, map[string]string{"password": "not-the-password"})
			if res.Status != http.StatusUnauthorized {
				t.Fatalf("failure %d: got %d, want %d", i+1, res.Status, http.StatusUnauthorized)
			}

			a.clock.Advance(time.Minute)
		}

		// The sixth attempt is at minute 5, less than 15 minutes after the
		// first failure, and is refused even with the right password.
		res := a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})

		if res.Status != http.StatusTooManyRequests {
			t.Fatalf("throttled login: got %d, want %d (body %q)", res.Status, http.StatusTooManyRequests, res.Body)
		}
		if got, want := res.Header.Get("Retry-After"), "600"; got != want {
			t.Errorf("Retry-After: got %q, want %q", got, want)
		}

		problem := readProblem(t, res)
		if got, want := problem.Code, apigen.ErrorCodeTooManyAttempts; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}
		if problem.RetryAfterSeconds == nil {
			t.Fatal("retryAfterSeconds is missing")
		}
		if got, want := *problem.RetryAfterSeconds, int32(600); got != want {
			t.Errorf("retryAfterSeconds: got %d, want %d", got, want)
		}
		if got := len(sessions(t, a)); got != 0 {
			t.Errorf("sessions after a throttled login: got %d, want 0", got)
		}

		// At minute 15 the oldest failure left the window.
		a.clock.Advance(10 * time.Minute)

		res = a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})

		if res.Status != http.StatusNoContent {
			t.Fatalf("login after the window: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
		}
		if got := len(sessions(t, a)); got != 1 {
			t.Errorf("sessions after the window: got %d, want 1", got)
		}
	})

	t.Run("database_error", func(t *testing.T) {
		a := newAnonTestAPI(t)

		// A closed database is the one reachable infrastructure failure: the
		// handler answers 500 internal without its details (A-7, A-8).
		if err := a.db.Close(); err != nil {
			t.Fatalf("close database: %v", err)
		}

		res := a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})

		if res.Status != http.StatusInternalServerError {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusInternalServerError, res.Body)
		}

		problem := readProblem(t, res)
		if got, want := problem.Code, apigen.ErrorCodeInternal; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}
		if bytes.Contains(res.Body, []byte(testPassword)) {
			t.Errorf("the 500 body holds the password: %q", res.Body)
		}
	})
}

// TestSessionRequired proves AC-3: without a cookie every /api/v1 request is a
// 401 unauthorized Problem, whatever the path and the body.
func TestSessionRequired(t *testing.T) {
	a := newAnonTestAPI(t)

	tests := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{name: "get_meta", method: http.MethodGet, path: "/api/v1/meta"},
		{name: "post_projects", method: http.MethodPost, path: "/api/v1/projects", body: map[string]any{}},
		{name: "unknown_path", method: http.MethodGet, path: "/api/v1/nope"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := a.do(tt.method, tt.path, tt.body)

			if res.Status != http.StatusUnauthorized {
				t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusUnauthorized, res.Body)
			}

			problem := readProblem(t, res)
			if got, want := problem.Code, apigen.ErrorCodeUnauthorized; got != want {
				t.Errorf("code: got %q, want %q", got, want)
			}
			if got := res.Header.Get("Set-Cookie"); got != "" {
				t.Errorf("Set-Cookie on an anonymous request: got %q, want none", got)
			}
		})
	}

	// The login operation stays reachable without a session.
	res := a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})

	if res.Status != http.StatusNoContent {
		t.Fatalf("login without a session: got %d, want %d", res.Status, http.StatusNoContent)
	}
}

// TestSessionSliding proves AC-4: the session slides at most once an hour, and
// the refreshed cookie is the same token with the full 30 days.
func TestSessionSliding(t *testing.T) {
	a := newTestAPI(t)

	before := sessions(t, a)
	if len(before) != 1 {
		t.Fatalf("sessions after login: got %d rows, want 1", len(before))
	}

	// 59 minutes after the login the session does not slide.
	a.clock.Advance(59 * time.Minute)

	res := a.do(http.MethodGet, "/api/v1/auth/session", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("status after 59 min: got %d, want %d", res.Status, http.StatusOK)
	}
	if got := res.Header.Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie after 59 min: got %q, want none", got)
	}

	unchanged := sessions(t, a)
	if unchanged[0].LastSeenAt != before[0].LastSeenAt || unchanged[0].ExpiresAt != before[0].ExpiresAt {
		t.Errorf("the session slid after 59 min: got %d/%d, want %d/%d",
			unchanged[0].LastSeenAt, unchanged[0].ExpiresAt, before[0].LastSeenAt, before[0].ExpiresAt)
	}

	// 61 minutes after the login it slides.
	a.clock.Advance(2 * time.Minute)

	now := a.clock.Now().UnixMilli()

	res = a.do(http.MethodGet, "/api/v1/auth/session", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("status after 61 min: got %d, want %d", res.Status, http.StatusOK)
	}

	cookie := sessionCookie(t, a, a.client)
	want := sessionCookiePrefix + a.instanceID + "=" + cookie.Value +
		"; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax"

	if got := res.Header.Get("Set-Cookie"); got != want {
		t.Errorf("Set-Cookie after 61 min:\n got %q\nwant %q", got, want)
	}

	slid := sessions(t, a)
	if slid[0].LastSeenAt != now {
		t.Errorf("last_seen_at: got %d, want %d", slid[0].LastSeenAt, now)
	}
	if want := now + sessionLifetime; slid[0].ExpiresAt != want {
		t.Errorf("expires_at: got %d, want %d", slid[0].ExpiresAt, want)
	}
}

// TestSessionExpiry proves AC-4: 30 days after the last touch the session is
// worthless.
func TestSessionExpiry(t *testing.T) {
	a := newTestAPI(t)

	a.clock.Advance(30 * 24 * time.Hour)

	res := a.do(http.MethodGet, "/api/v1/auth/session", nil)

	if res.Status != http.StatusUnauthorized {
		t.Fatalf("status after 30 days: got %d, want %d (body %q)", res.Status, http.StatusUnauthorized, res.Body)
	}

	problem := readProblem(t, res)
	if got, want := problem.Code, apigen.ErrorCodeUnauthorized; got != want {
		t.Errorf("code: got %q, want %q", got, want)
	}
}

// TestLogout proves AC-5: logout deletes the row, clears the cookie and leaves
// the old cookie worthless.
func TestLogout(t *testing.T) {
	a := newTestAPI(t)

	cookie := sessionCookie(t, a, a.client)

	res := a.do(http.MethodPost, "/api/v1/auth/logout", nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	want := sessionCookiePrefix + a.instanceID + "=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax"
	if got := res.Header.Get("Set-Cookie"); got != want {
		t.Errorf("Set-Cookie:\n got %q\nwant %q", got, want)
	}
	if got := len(sessions(t, a)); got != 0 {
		t.Errorf("sessions after logout: got %d, want 0", got)
	}

	// The cookie of the ended session is refused even when it is sent again.
	res = a.doRaw(http.MethodGet, "/api/v1/auth/session", "", nil, http.Header{
		"Cookie": {cookie.Name + "=" + cookie.Value},
	})

	if res.Status != http.StatusUnauthorized {
		t.Fatalf("status with the old cookie: got %d, want %d (body %q)", res.Status, http.StatusUnauthorized, res.Body)
	}
}

// TestLogoutAll proves AC-5: logoutAll ends the session of every browser.
func TestLogoutAll(t *testing.T) {
	a := newTestAPI(t)

	first := a.client
	second := a.newClient(t)

	if got := len(sessions(t, a)); got != 2 {
		t.Fatalf("sessions after two logins: got %d, want 2", got)
	}

	a.use(second)

	if res := a.do(http.MethodGet, "/api/v1/auth/session", nil); res.Status != http.StatusOK {
		t.Fatalf("second session: got %d, want %d", res.Status, http.StatusOK)
	}

	a.use(first)

	res := a.do(http.MethodPost, "/api/v1/auth/logout-all", nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	want := sessionCookiePrefix + a.instanceID + "=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax"
	if got := res.Header.Get("Set-Cookie"); got != want {
		t.Errorf("Set-Cookie:\n got %q\nwant %q", got, want)
	}
	if got := len(sessions(t, a)); got != 0 {
		t.Errorf("sessions after logoutAll: got %d, want 0", got)
	}

	a.use(second)

	res = a.do(http.MethodGet, "/api/v1/auth/session", nil)

	if res.Status != http.StatusUnauthorized {
		t.Fatalf("the other browser after logoutAll: got %d, want %d (body %q)",
			res.Status, http.StatusUnauthorized, res.Body)
	}
}

// TestRequestHardening proves AC-13: the body media type rule, the CSRF guard
// and the security headers work through the real router.
func TestRequestHardening(t *testing.T) {
	a := newTestAPI(t)

	t.Run("text_plain_body", func(t *testing.T) {
		res := a.doRaw(http.MethodPost, "/api/v1/projects", "text/plain", strings.NewReader("{}"), nil)

		if res.Status != http.StatusUnsupportedMediaType {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusUnsupportedMediaType, res.Body)
		}

		problem := readProblem(t, res)
		if got, want := problem.Code, apigen.ErrorCodeUnsupportedMediaType; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}
	})

	t.Run("cross_origin_post", func(t *testing.T) {
		res := a.doRaw(http.MethodPost, "/api/v1/projects", contentTypeJSON, strings.NewReader(`{"name":"x"}`),
			http.Header{"Origin": {"http://evil.example"}})

		if res.Status != http.StatusForbidden {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusForbidden, res.Body)
		}

		// The rejected request did not touch the session.
		if res := a.do(http.MethodGet, "/api/v1/auth/session", nil); res.Status != http.StatusOK {
			t.Fatalf("session after a rejected request: got %d, want %d", res.Status, http.StatusOK)
		}
	})

	t.Run("headers_on_every_response", func(t *testing.T) {
		for _, path := range []string{"/healthz", "/api/v1/meta"} {
			res := a.do(http.MethodGet, path, nil)

			if res.Status != http.StatusOK {
				t.Fatalf("GET %s: got %d, want %d", path, res.Status, http.StatusOK)
			}
			if got := res.Header.Get("Content-Security-Policy"); got != contentSecurityPolicy {
				t.Errorf("GET %s: Content-Security-Policy:\n got %q\nwant %q", path, got, contentSecurityPolicy)
			}
			if got, want := res.Header.Get("X-Content-Type-Options"), "nosniff"; got != want {
				t.Errorf("GET %s: X-Content-Type-Options: got %q, want %q", path, got, want)
			}
			if got, want := res.Header.Get("Referrer-Policy"), "no-referrer"; got != want {
				t.Errorf("GET %s: Referrer-Policy: got %q, want %q", path, got, want)
			}
			if got := res.Header.Get("Strict-Transport-Security"); got != "" {
				t.Errorf("GET %s: Strict-Transport-Security: got %q, want no header", path, got)
			}
		}
	})
}

func TestLoginTrustedIPSurvivesGlobalLockout(t *testing.T) {
	var throttle *auth.Throttle

	a := newTestAPIWith(t, false, func(harness *harnessDeps) {
		throttle = harness.Services.Auth.Throttle()
	})

	res := a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})
	if res.Status != http.StatusNoContent {
		t.Fatalf("first login: got %d, want 204", res.Status)
	}

	// 30 failures from distinct other addresses fill the global limit.
	ip := netip.MustParseAddr("198.51.100.0")
	for range 30 {
		ip = ip.Next()
		throttle.Fail(ip)
	}

	res = a.do(http.MethodPost, loginPath, map[string]string{"password": testPassword})
	if res.Status != http.StatusNoContent {
		t.Fatalf("login after 30 foreign failures: got %d, want 204 (body %q)", res.Status, res.Body)
	}

	if _, blocked := throttle.Blocked(netip.MustParseAddr("192.0.2.77")); !blocked {
		t.Error("untrusted address is not blocked by the global limit")
	}
}
