# 006 — Contract-first API pipeline

## Context

ADR 0004 makes `api/openapi.yaml` the single source of the HTTP API: oapi-codegen generates the Go server, orval generates the web client, and a gen-check fails the build when generated code is stale. Earlier tasks provide: 001 `internal/app` (http.Server, ServeMux, `GET /healthz`, a JSON 404 Problem for any `/api/` path, access log + `X-Request-Id`), `internal/clock` (`Clock`, `Real`, `Fake`), `internal/config`, the `oapi-codegen` and `sqlc` tools in `go.mod`, `Taskfile.yml` (`lint`, `test`, `test:go:one`, `build`, `verify`); 002 `internal/db` (open, migrate, settings row), `sqlc.yaml`, `internal/db/store` and the Taskfile `gen` task with the sqlc command; 003 the web scaffold (`web/package.json`, `src/main.tsx`, `src/i18n/ru.ts` + `t.ts`, `src/test/setup.ts` + `render.tsx`, Biome, Taskfile web tasks). This task generates `internal/apigen` and `web/src/api/gen`, mounts the API at `/api/v1` behind the request validator, implements `getMeta`, answers every other operation with 501 `not_implemented`, and builds the Problem/ApiError plumbing both sides use. Later tasks: 007 puts the CSRF, media-type and session middleware around this handler and makes the test harness log in; each feature task deletes the stubs of the operations it implements; 008 adds the 401 redirect hook to `customFetch`; 031 adds the offline and new-version banners.

## Goal

Every operation of `api/openapi.yaml` is reachable through generated, validated Go and TypeScript code, with one error format (RFC 9457 Problem ↔ `ApiError`).

## Dependencies

- 002 and 003 are `done` (and 001 through them; 005 is normally done too, nothing here needs it). Assumed facts:
  - `go.mod` declares the tools `oapi-codegen` v2.8.0 and `sqlc` v1.31.1 (`go tool oapi-codegen`, `go tool sqlc`).
  - `app.NewHandler(app.HandlerDeps{Config, DB, Clock, Logger, Version}) http.Handler` in `internal/app/handler.go` (001, 002: `Config config.Config; DB *sql.DB; Clock clock.Clock; Logger *slog.Logger; Version string`) builds the mux and returns it wrapped by 001's middleware; `Serve` and `newTestHandler(t)` call it.
  - `db.OpenDataDir(ctx, dataDir, clk, logger) (*db.Handle, error)` opens, migrates a data dir and ensures the settings row; `(*db.Handle).Close()` closes it (002).
  - 003's `t()` replaces `{name}` placeholders; `web/src/test/render.tsx` (`renderWithProviders`, `renderRoute`, `createTestQueryClient()` with `retry: false`) wraps Mantine, `ModalsProvider`, `Notifications`, a `QueryClientProvider` and a router (A-15).
  - 003 already installed orval 8.41.0, msw 3.0.3 and @tanstack/react-query 5.104.2 at the A-2 versions, set the `web/package.json` script `gen` = `orval --config ./orval.config.ts` and set `"allowImportingTsExtensions": true` in the tsconfig files.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `api/oapi-codegen.yaml` and the generated `internal/apigen/apigen.gen.go` (A-7).
- `internal/httpapi`: `Server` (strict interface), `getMeta`, 44 stubs answering 501, Problem errors, the request validator, `Cache-Control: no-store`, mount at `/api/v1/`.
- Test harness for `internal/httpapi` (real root handler, temp DB, fake clock) used by every later API task.
- `web/orval.config.ts` and the generated `web/src/api/gen`; `src/api/fetcher.ts` (`customFetch`, `ApiError`), `src/api/errors.ts`, `src/api/queryClient.ts` (A-14.1 retry rules), MSW test server.
- Russian messages for every error code and field code (`errors.*`).
- Taskfile `gen` (oapi-codegen + sqlc + orval), `gen:check`, and `gen:check` inside `verify`.

## Out of scope

- Session check, login, CSRF, security headers, 415 media-type check — 007.
- 401 redirect to `/login` in `customFetch` — 008.
- Offline banner, new-version banner — 031.
- Every operation except `getMeta`: auth — 007; settings — 009; projects — 010; board and columns — 011; tasks — 013; attachments — 017; time entries — 018; timesheet — 019; search — 020; archive — 021; moveTaskToProject — 022; agenda — 023; telegram — 024; downloadBackup — 027 (each deletes its stubs).
- Upload body size limits — 017 (puts its limit in front of the validator).

## Files

| Path | Action | Purpose |
|---|---|---|
| `api/oapi-codegen.yaml` | create | codegen config (A-7) |
| `internal/httpapi/problem.go` | create | `Error`, constructors, `WriteProblem` |
| `internal/httpapi/server.go` | create | `Deps`, `Server`, `New`, `GetMeta` |
| `internal/httpapi/stubs.go` | create | the 44 stub methods (the "006 stub file") |
| `internal/httpapi/handler.go` | create | `NewHandler`, validator, error handlers, no-store |
| `internal/httpapi/validation.go` | create | `problemFromValidation` (validator error → field codes) |
| `internal/httpapi/harness_test.go` | create | `newTestAPI` harness |
| `internal/httpapi/pipeline_test.go` | create | pipeline tests (meta, stubs, 404, no-store) |
| `internal/httpapi/validation_test.go` | create | `TestValidationMapping` |
| `internal/app/handler.go` | modify | mount `/api/v1/` in `NewHandler`; `/api/` catch-all via `httpapi.WriteProblem` |
| `Taskfile.yml` | modify | `gen`, `gen:go`, `gen:web`, `gen:check`, `verify` |
| `go.mod`, `go.sum` | modify | runtime deps |
| `web/orval.config.ts` | create | orval config (A-7) |
| `web/src/api/fetcher.ts` | create | `customFetch`, `ApiError`, `ErrorType`, `BodyType` |
| `web/src/api/errors.ts` | create | `errorMessage`, `fieldErrorMessage`, `retryAfterMinutes` |
| `web/src/api/queryClient.ts` | create | `createQueryClient()` |
| `web/src/test/msw/handlers.ts` | create | `defaultHandlers` (empty here; 008, 009 add theirs) |
| `web/src/test/msw/server.ts` | create | MSW `setupServer(...defaultHandlers)` |
| `web/src/test/setup.ts` | modify | start/reset/stop MSW |
| `web/src/main.tsx` | modify | use `createQueryClient()` |
| `web/src/i18n/ru.ts` | modify | `errors.*` strings |
| `web/biome.json` | modify | exclude `src/api/gen` |
| `web/package.json`, `web/package-lock.json` | modify only if Step 16 finds a gap | deps, `gen` script (003 normally has both) |
| `web/src/api/fetcher.test.ts` | create | fetcher tests (MSW) |
| `web/src/api/errors.test.tsx` | create | message tests (Russian text) |
| `web/src/api/queryClient.test.ts` | create | retry rule tests |

Generated (do not edit): `internal/apigen/apigen.gen.go`; `web/src/api/gen/endpoints/<tag>/<tag>.ts` (14 tags) and `web/src/api/gen/model/*.ts`.

## Contracts

### API

`getMeta` — `GET /api/v1/meta` (P-18, P-19). 200 `api/openapi.yaml#/components/schemas/Meta`: `version` = the version string `internal/app` already uses for `/healthz`; `serverTime` = `clock.Now().UnixMilli()`. 401 arrives with 007; 500 `internal` on an unexpected error.

All other 44 operations: 501 Problem `{"type":"about:blank","title":"Not Implemented","status":501,"code":"not_implemented"}` after the request passed validation.

Pipeline for `/api/v1/` (outermost first): `noStore` → nethttp-middleware validator → generated std-http mux (`apigen.HandlerWithOptions`, `BaseURL: "/api/v1"`) → strict handler → `*Server`.

- Validator: `nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{Options: openapi3filter.Options{AuthenticationFunc: <returns nil>, MultiError: true}, ErrorHandlerWithOpts: validationErrorHandler, SilenceServersWarning: true})`, `spec` from `apigen.GetSwagger()`. Keep `servers: /api/v1` in the spec and set no `Prefix`: the kin-openapi router matches the full path. Register `openapi3filter.FileBodyDecoder` once (`sync.Once`) for `image/png`, `image/jpeg`, `image/gif`, `image/webp`, `application/octet-stream` (A-7).
- `validationErrorHandler`: `opts.StatusCode == 404` (unknown path, or a method the path does not have) → 404 `not_found`; `opts.StatusCode == 400` → `problemFromValidation(err)`; anything else → 500 `internal` (logged).
- `problemFromValidation(err) *Error` (`validation.go`; the only place that maps validator errors to field codes, later tasks never re-implement it) walks `openapi3.MultiError` → `*openapi3filter.RequestError` → (`openapi3.MultiError` | `*openapi3.SchemaError` | other) and builds `fields` (the first code per field wins):

| Error | Field name | Field code |
|---|---|---|
| `RequestError` with `Parameter`, `Err` is `openapi3filter.ErrInvalidRequired` or `ErrInvalidEmptyValue` | parameter name | `required` |
| `RequestError` with `Parameter`, any `SchemaError` inside | parameter name | per `SchemaField` below |
| `RequestError` with `Parameter`, other cause (`*openapi3filter.ParseError`) | parameter name | `invalid_format` |
| `RequestError` for the body, `SchemaError` with non-empty `JSONPointer()` | `strings.Join(JSONPointer(), ".")` | per `SchemaField` below |
| body missing, malformed JSON, wrong `Content-Type`, root-level schema error | — (no `errors` member) | — |

`SchemaField` → code: `required` → `required`; `maxLength`, `maxItems` → `too_long`; `minLength` → `required` when the value is the empty string (every `minLength` in the contract is 1), else `out_of_range`; `minimum`, `maximum`, `exclusiveMinimum`, `exclusiveMaximum`, `minItems` → `out_of_range`; everything else (`pattern`, `format`, `enum`, `type`, `nullable`, …) → `invalid_format`. The result is 400 `validation_failed`; `errors` is omitted when `fields` is empty.
- Generated std-http `ErrorHandlerFunc` (path/query binding; normally unreachable behind the validator): `*apigen.RequiredParamError` → `errors[ParamName] = required`; `*apigen.InvalidParamFormatError`, `*apigen.UnmarshalingParamError`, `*apigen.TooManyValuesForParamError` → `invalid_format`; other → 400 without `errors`.
- Strict options: `RequestErrorHandlerFunc` (body decode failed) → 400 `validation_failed` without `errors`; `ResponseErrorHandlerFunc` → `WriteProblem(w, r, err)`.
- `noStore`: sets `Cache-Control: no-store` before calling the next handler (A-7); a handler may overwrite it (017 does for images).

`internal/httpapi/problem.go`:

```go
type Error struct {
	Status            int
	Code              apigen.ErrorCode
	Fields            map[string]apigen.FieldCode // validation_failed only
	CurrentVersion    *int64                      // version_conflict only
	RetryAfterSeconds int32                       // too_many_attempts only
}
func (e *Error) Error() string                              // "<status> <code>"
func NewError(status int, code apigen.ErrorCode) *Error
func NotFound() *Error                                      // 404 not_found
func Conflict(code apigen.ErrorCode) *Error                 // 409 with the given code
func VersionConflict(current int64) *Error                  // 409 version_conflict + currentVersion
func Validation(fields map[string]apigen.FieldCode) *Error  // 400 validation_failed
func TooManyAttempts(retryAfterSeconds int32) *Error        // 429 too_many_attempts
var ErrNotImplemented = NewError(http.StatusNotImplemented, apigen.ErrorCodeNotImplemented)
var ErrUnauthorized = NewError(http.StatusUnauthorized, apigen.ErrorCodeUnauthorized)
func WriteProblem(w http.ResponseWriter, r *http.Request, err error)
```

`WriteProblem`: `errors.As(err, &*Error)` → that Problem; any other error → 500 `internal` and `slog.ErrorContext(r.Context(), "api error", "method", r.Method, "path", r.URL.Path, "err", err)`. It sets `Content-Type: application/problem+json`, `Cache-Control: no-store`, `Retry-After: <n>` when `RetryAfterSeconds > 0`, writes the status and encodes `apigen.Problem{Type: "about:blank", Title: http.StatusText(status), Status, Code, Errors (nil when empty), CurrentVersion, RetryAfterSeconds (nil when 0)}`. Validation failures are not logged (the access log shows the 400).

`internal/httpapi/server.go`: `type Deps struct { DB *sql.DB; Clock clock.Clock; Version string }`, `func New(d Deps) *Server` (keeps `store.New(d.DB)` as `s.q`), `var _ apigen.StrictServerInterface = (*Server)(nil)`, `func NewHandler(s *Server) (http.Handler, error)` lives in `handler.go`.

Test harness (`internal/httpapi/harness_test.go`, package `httpapi_test`; every later API task uses these names): `newTestAPI(t) *testAPI`; `type testAPI struct { db *sql.DB; clock *clock.Fake; srv *httptest.Server; client *http.Client }`; methods `(a *testAPI) do(method, path string, jsonBody any) apiResponse` and `(a *testAPI) doRaw(method, path, contentType string, body io.Reader, header http.Header) apiResponse`; `apiResponse{Status int; Header http.Header; Body []byte}`; `decodeJSON[T any](t, apiResponse) T`; `readProblem(t, apiResponse) apigen.Problem`; const `testPassword = "test-password-1"`.

`internal/app/handler.go`: `app.NewHandler` keeps its signature `NewHandler(d HandlerDeps) http.Handler`; it builds `httpapi.New(httpapi.Deps{DB: d.DB, Clock: d.Clock, Version: d.Version})`, calls `httpapi.NewHandler` and panics on its error (only a broken embedded spec can cause it; record it under Decisions), then `mux.Handle("/api/v1/", apiHandler)`. Rewrite 001's `/api/` catch-all to call `httpapi.WriteProblem(w, r, httpapi.NotFound())` so one writer makes every Problem; its test stays green.

### Database

No migration and no query.

### UI

No screen. `web/orval.config.ts` (A-7 verbatim, plus `clean: true` so removed operations leave no files):

```ts
import { defineConfig } from 'orval';

export default defineConfig({
  microjira: {
    input: '../api/openapi.yaml',
    output: {
      mode: 'tags-split',
      target: 'src/api/gen/endpoints',
      schemas: 'src/api/gen/model',
      client: 'react-query',
      httpClient: 'fetch',
      baseUrl: { getBaseUrlFromSpecification: true },
      clean: true,
      override: {
        mutator: { path: 'src/api/fetcher.ts', name: 'customFetch' },
        fetch: { includeHttpResponseReturnType: false },
        query: { version: 5 },
      },
    },
  },
});
```

`web/src/api/fetcher.ts` (A-7):

- `class ApiError extends Error` with `readonly status: number`, `code: ErrorCode` (from `./gen/model`), `fieldErrors: Partial<Record<string, FieldCode>>` (`{}` when none), `currentVersion?: number`, `retryAfterSeconds?: number`, `problem: Problem | null` (the raw body).
- `export type ErrorType<E> = ApiError & { readonly problem: E | null }; export type BodyType<B> = B;`
- `customFetch<T>(url: string, options: RequestInit): Promise<T>`: `fetch(url, { ...options, credentials: 'same-origin' })` — the URL already starts with `/api/v1` (orval `baseUrl`), never prefix it. Not ok → parse the body as JSON when `Content-Type` contains `json`; a body with a string `code` is a Problem → `ApiError` from it; else `ApiError` with `code: 'internal'`, `problem: null`. `retryAfterSeconds` = `problem.retryAfterSeconds`, else the integer `Retry-After` header, else `undefined`. Ok → `undefined` for 204 or an empty body; `res.json()` when `Content-Type` contains `application/json`; else `res.blob()`. A rejected `fetch` (network) rethrows the original error unchanged.

`web/src/api/errors.ts`: `errorMessage(error: unknown): string` (`ApiError` → `t('errors.<code>')`, with `{ n: retryAfterMinutes(error) }` for `too_many_attempts`; anything else → `t('errors.network')`); `fieldErrorMessage(code: FieldCode): string` → `t('errors.field.<code>')`; `retryAfterMinutes(error: ApiError): number` = `Math.max(1, Math.ceil((error.retryAfterSeconds ?? 60) / 60))`.

`web/src/api/queryClient.ts`: `createQueryClient()` → `new QueryClient({ defaultOptions: { queries: { retry: (failureCount, error) => failureCount < 2 && !(error instanceof ApiError && error.status >= 400 && error.status < 500), refetchOnWindowFocus: true } } })` (A-14.1: network errors retry twice, 4xx never).

Strings (`web/src/i18n/ru.ts`; all approved, product.md or brief §12.2):

| Key | String | Source |
|---|---|---|
| `errors.validation_failed` | «Проверьте введённые данные» | brief §12.2 |
| `errors.unauthorized` | «Требуется вход» | brief §12.2 |
| `errors.invalid_password` | «Неверный пароль» | P-17 |
| `errors.too_many_attempts` | «Слишком много попыток. Повторите через {n} мин.» | P-17 |
| `errors.not_found` | «Не найдено» | brief §12.2 |
| `errors.version_conflict` | «Задача изменена в другом окне» | P-15 |
| `errors.anchor_not_found` | «Порядок изменился, повторите действие» | brief §12.2 |
| `errors.name_taken` | «Такое название уже есть» | brief §12.2 |
| `errors.too_many_columns` | «Не больше 20 колонок» | brief §12.2 |
| `errors.last_column` | «Последнюю колонку нельзя удалить» | brief §12.2 |
| `errors.column_not_empty` | «В колонке есть задачи» | brief §12.2 |
| `errors.column_not_final` | «Колонка не финальная» | brief §12.2 |
| `errors.task_archived` | «Задача в архиве» | P-13 |
| `errors.task_not_completed` | «Задача ещё не выполнена» | brief §12.2 |
| `errors.no_final_column` | «В проекте нет финальной колонки» | P-16.4 |
| `errors.too_many_attachments` | «Не больше 100 вложений» | brief §12.2 |
| `errors.unsupported_media_type` | «Формат не поддерживается. Можно PNG, JPEG, GIF, WebP» | P-11 |
| `errors.payload_too_large` | «Файл больше 10 МБ» | P-11 |
| `errors.image_too_large` | «Изображение слишком большое» | P-11 |
| `errors.telegram_not_configured` | «Бот не настроен» | P-16.1 |
| `errors.telegram_not_linked` | «Не подключено» | P-16.1 |
| `errors.telegram_error` | «Не удалось связаться с Telegram» | brief §12.2 |
| `errors.not_implemented` | «Функция ещё не готова» | brief §12.2 |
| `errors.internal` | «Ошибка сервера» | brief §12.2 |
| `errors.network` | «Нет связи с сервером» | P-19 |
| `errors.field.required` | «Обязательное поле» | brief §12.2 |
| `errors.field.too_long` | «Слишком длинное значение» | brief §12.2 |
| `errors.field.invalid_format` | «Неверный формат» | brief §12.2 |
| `errors.field.out_of_range` | «Недопустимое значение» | brief §12.2 |
| `errors.field.in_future` | «Дата не может быть в будущем» | brief §12.2 |
| `errors.field.duplicate` | «Такое значение уже есть» | brief §12.2 |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Go pipeline | 1–12 | AC-2, AC-7, AC-8, AC-9 | 9 (`api/oapi-codegen.yaml`, `problem.go`, `server.go`, `stubs.go`, `handler.go`, `harness_test.go`, `pipeline_test.go`, `internal/app/handler.go`, `Taskfile.yml`; ≈ 600 lines, 180 of them mechanical stubs) |
| B — validation mapping | 13–15 | AC-3, AC-4, AC-5, AC-6 | 3 (`validation.go`, `validation_test.go`, `handler.go`) |
| C — web client and gen | 16–30 | AC-1, AC-10, AC-11, AC-12 | 14 (orval config, `fetcher.ts`, `errors.ts`, `queryClient.ts`, `msw/handlers.ts`, `msw/server.ts`, `setup.ts`, `main.tsx`, `ru.ts`, `biome.json`, `Taskfile.yml`, three tests) |

- After A: `/api/v1` is mounted behind the validator, `getMeta` works, every other operation answers 501, unknown paths answer 404 Problems, every API answer is `no-store`; a validation failure is a 400 `validation_failed` without `errors`. `go tool task verify` is green.
- After B: validation failures carry the D5 field codes in `errors`. `go tool task verify` is green.
- After C: orval client, `ApiError`, Russian error messages, retry rules, MSW test server; `gen` runs oapi-codegen + sqlc + orval and `gen:check` is the first step of `verify`, which is green.

## Steps

Part A — Go pipeline

1. From the repo root run `go get github.com/oapi-codegen/runtime@v1.7.0 github.com/oapi-codegen/nethttp-middleware@v1.2.0 github.com/oapi-codegen/nullable@v1.2.0 github.com/getkin/kin-openapi@v0.149.0`.
2. Create `api/oapi-codegen.yaml`: `package: apigen`; `generate: {std-http-server: true, strict-server: true, models: true, embedded-spec: true}`; `compatibility: {always-prefix-enum-values: true}`; `output: internal/apigen/apigen.gen.go`. No `output-options` (A-7: no `nullable-type`).
3. In `Taskfile.yml`, add `gen:go` (desc "oapi-codegen and sqlc"): `go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml`, then 002's sqlc command unchanged. Leave `gen` as 002 made it until Step 21.
4. Run `go tool task gen:go`; check that `go build ./...` passes. Do not run `go mod tidy` yet: no hand-written code imports nethttp-middleware or kin-openapi before Step 8, so tidy would drop them.
5. Create `internal/httpapi/problem.go` as in Contracts → API.
6. Create `internal/httpapi/server.go` with `Deps`, `Server`, `New` and `GetMeta` returning `apigen.GetMeta200JSONResponse{Version: s.version, ServerTime: s.clock.Now().UnixMilli()}`.
7. Create `internal/httpapi/stubs.go`: one method per `apigen.StrictServerInterface` operation except `GetMeta` (44), in interface order, each `return nil, ErrNotImplemented`, with the file comment `// Stubs: each feature task deletes the methods it implements.`
8. Create `internal/httpapi/handler.go` with `NewHandler`, `validationErrorHandler`, `paramErrorHandler`, `noStore` and the decoder registration, as in Contracts → API. Until Step 13, the 400 branch of `validationErrorHandler` writes `Validation(nil)` (400 `validation_failed` without `errors`). Then run `go mod tidy` and check that `go.mod` still pins nethttp-middleware v1.2.0, kin-openapi v0.149.0, runtime v1.7.0 and nullable v1.2.0; if tidy dropped or changed one, run Step 1 again.
9. In `NewHandler` (`internal/app/handler.go`), build `httpapi.New(httpapi.Deps{DB: d.DB, Clock: d.Clock, Version: d.Version})`, mount `httpapi.NewHandler`'s result at `/api/v1/` (panic on its error; Contracts → `internal/app/handler.go`), and switch the `/api/` catch-all to `httpapi.WriteProblem`.
10. Create `internal/httpapi/harness_test.go` (package `httpapi_test`): `newTestAPI(t) *testAPI` opens a data dir in `t.TempDir()` with `db.OpenDataDir` (002; `Close` in `t.Cleanup`), creates the 001 fake clock at `2026-10-14T08:00:00Z`, builds the root handler with `app.NewHandler(app.HandlerDeps{Config, DB: h.DB, Clock, Logger: slog.New(slog.DiscardHandler), Version})`, config password `testPassword` (const `"test-password-1"`) and version `"test"`, starts `httptest.NewServer`, and gives an `*http.Client` with a `cookiejar`; DB, server and client close in `t.Cleanup`. `type testAPI struct { db *sql.DB; clock *clock.Fake; srv *httptest.Server; client *http.Client }` (later tasks use exactly these names). Methods on `*testAPI`: `do(method, path string, jsonBody any) apiResponse` (marshals a non-nil body, sets `Content-Type: application/json`), `doRaw(method, path, contentType string, body io.Reader, header http.Header) apiResponse`; `apiResponse{Status int; Header http.Header; Body []byte}` (body read and closed inside); helpers `decodeJSON[T any](t, apiResponse) T` and `readProblem(t, apiResponse) apigen.Problem` (fails unless `Content-Type` is `application/problem+json`).
11. Create `internal/httpapi/pipeline_test.go` with `TestGetMeta`, `TestStubReturns501`, `TestUnknownAPIPath` and `TestAPIResponsesAreNoStore` (AC-2, AC-7, AC-8, AC-9).
12. Run Verify lines 1, 3, 4, 5, then `go tool task verify`. Commit Part A.

Part B — validation mapping

13. Create `internal/httpapi/validation.go` with `problemFromValidation` as in Contracts → API (D5 mapping); in `handler.go`, make the 400 branch of `validationErrorHandler` call it.
14. Create `internal/httpapi/validation_test.go` with `TestValidationMapping` and the subtests of AC-3 to AC-6.
15. Run Verify line 2, then `go tool task verify`. Commit Part B.

Part C — web client and gen

16. In `web/`, confirm that `package.json` has `orval` 8.41.0 and `msw` 3.0.3 in `devDependencies` and `@tanstack/react-query` 5.104.2 in `dependencies` (003). Install only a missing one: `npm install --save-exact --save-dev orval@8.41.0 msw@3.0.3` or `npm install --save-exact @tanstack/react-query@5.104.2`.
17. Create `web/orval.config.ts` as in Contracts → UI; confirm the `package.json` script `"gen": "orval --config ./orval.config.ts"` (003); add it only if missing.
18. In `web/biome.json`, exclude generated code: add `"!src/api/gen/**"` to `files.includes` (Biome 2 syntax; keep existing entries).
19. Confirm that `web/tsconfig.app.json` has `"allowImportingTsExtensions": true` (003; orval 8.41.0 imports `'../../../fetcher.ts'`); add it only if missing.
20. Create `web/src/api/fetcher.ts` as in Contracts → UI (type errors until Step 22 are expected).
21. In `Taskfile.yml`, add `gen:web` (desc "orval", `dir: web`, cmd `npm run gen`) and make `gen` run `task: gen:go` then `task: gen:web`.
22. Run `go tool task gen:web`; then `npx tsc -b` in `web/` must pass.
23. Create `web/src/api/queryClient.ts`; in `web/src/main.tsx`, replace 003's `new QueryClient(...)` with `createQueryClient()`.
24. Add the strings of Contracts → UI to `web/src/i18n/ru.ts`.
25. Create `web/src/api/errors.ts`.
26. Create `web/src/test/msw/handlers.ts` (`export const defaultHandlers: HttpHandler[] = [];`, type `HttpHandler` from `msw`) and `web/src/test/msw/server.ts` (`export const server = setupServer(...defaultHandlers);`, `setupServer` from `msw/node`); in `web/src/test/setup.ts` add `beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))`, `afterEach(() => server.resetHandlers())`, `afterAll(() => server.close())`. `resetHandlers()` keeps the default handlers and drops those a test added with `server.use`; later tasks add their default handlers to this array (008: session; 009: settings and meta).
27. Create `web/src/api/fetcher.test.ts`, `web/src/api/errors.test.tsx` and `web/src/api/queryClient.test.ts` with the tests named in the acceptance criteria (handlers use `http` and `HttpResponse` from `msw` and relative paths such as `/api/v1/meta`).
28. Run Verify lines 6–8 until they pass.
29. In `Taskfile.yml`, add `gen:check` (below) and put `gen:check` first in `verify` (A-4 order: `gen:check`, `lint`, `test`, `build`).
30. Run Verify lines 9–10; write the Report. Commit Part C.

`gen:check` (compares with the working tree before `gen`, so it works before commit; the snapshot index lives inside `.git`):

```yaml
  gen:check:
    desc: Run gen and fail if it changes any generated file
    vars:
      DIRS: internal/apigen internal/db/store web/src/api/gen
    cmds:
      - GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git read-tree HEAD
      - GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git add -A -- {{.DIRS}}
      - task: gen
      - GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git diff --exit-code --stat -- {{.DIRS}}
      - test -z "$(GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git ls-files --others --exclude-standard -- {{.DIRS}})"
```

## Acceptance criteria

- AC-1: `go tool task gen` writes `internal/apigen/apigen.gen.go` and `web/src/api/gen`; `go tool task gen:check` passes when nothing changed and fails after one character of `internal/apigen/apigen.gen.go` is edited by hand (restore it after). Proof: Verify line 9 output plus the failing run, both pasted in the Report.
- AC-2: `GET /api/v1/meta` → 200 `{"version":"test","serverTime":1791964800000}`. Proof: `internal/httpapi/pipeline_test.go` `TestGetMeta`.
- AC-3: `POST /api/v1/projects` with `{}` → 400 `validation_failed`, `errors` = `{"name":"required"}`; `{"name":""}` → `required`; a 61-character name → `too_long`. Proof: `internal/httpapi/validation_test.go` `TestValidationMapping/missing_field`, `/empty_string`, `/too_long`.
- AC-4: `POST /api/v1/tasks` with `{"projectId":1,"columnId":1,"title":"a\nb"}` → `errors.title = invalid_format`; with `{}` → `projectId`, `columnId`, `title` all `required` in one answer. Proof: `TestValidationMapping/bad_pattern`, `/several_fields`.
- AC-5: `POST /api/v1/projects` `{"name":5,"color":"pink"}` → `name` and `color` `invalid_format`; `POST /api/v1/tasks/1/time-entries` `{"workDate":"2026-10-14","minutes":0}` → `errors.minutes = out_of_range`; `PATCH /api/v1/settings` `{"timeZone":null}` → `invalid_format`. Proof: `TestValidationMapping/type_and_enum`, `/out_of_range`, `/null_not_allowed`.
- AC-6: `GET /api/v1/projects/1/search` without `q` → `errors.q = required`; `GET /api/v1/tasks/abc` → `errors.taskId = invalid_format`; body `{` → 400 `validation_failed` without an `errors` member. Proof: `TestValidationMapping/missing_query`, `/bad_path_param`, `/malformed_json`.
- AC-7: a valid request to a stub (`GET /api/v1/backup/archive`, the last stub to go, task 027) → 501 Problem `not_implemented`. Proof: `TestStubReturns501`.
- AC-8: `GET /api/v1/nope`, `DELETE /api/v1/meta` and `GET /api/v2/x` → 404 Problem `not_found` with `Content-Type: application/problem+json`. Proof: `TestUnknownAPIPath`.
- AC-9: the 200 of `getMeta` and a 400 both carry `Cache-Control: no-store`. Proof: `TestAPIResponsesAreNoStore`.
- AC-10: `customFetch`: 200 JSON → the object; 204 → `undefined`; 400 Problem → `ApiError` with `status`, `code` and `fieldErrors`; 409 → `currentVersion`; 429 → `retryAfterSeconds` from the body, or from `Retry-After` when the body lacks it; a non-Problem 502 → `code: 'internal'`; the request goes to `/api/v1/meta` with `credentials: 'same-origin'`; `HttpResponse.error()` → the promise rejects with a non-`ApiError`. Proof: `web/src/api/fetcher.test.ts` "returns data", "parses problems", "reads retry after", "non-problem error", "sends same-origin credentials", "network error is not an ApiError".
- AC-11: every value of the generated `ErrorCode` and `FieldCode` has a non-empty message; `too_many_attempts` with 661 s reads «Слишком много попыток. Повторите через 12 мин.»; a `TypeError` gives «Нет связи с сервером». Proof: `web/src/api/errors.test.tsx` "every code has a message", "throttle minutes", "network message".
- AC-12: the query retry function returns `false` for an `ApiError` 404, `true` for a `TypeError` at failure counts 0 and 1 and `false` at 2. Proof: `web/src/api/queryClient.test.ts` "retry rules".

## Verify

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestGetMeta
go tool task test:go:one PKG=./internal/httpapi RUN=TestValidationMapping
go tool task test:go:one PKG=./internal/httpapi RUN=TestStubReturns501
go tool task test:go:one PKG=./internal/httpapi RUN=TestUnknownAPIPath
go tool task test:go:one PKG=./internal/httpapi RUN=TestAPIResponsesAreNoStore
go tool task test:web:one FILE=src/api/fetcher.test.ts
go tool task test:web:one FILE=src/api/errors.test.tsx
go tool task test:web:one FILE=src/api/queryClient.test.ts
go tool task gen:check
go tool task verify
```

Part A: lines 1, 3, 4, 5, then `go tool task verify`. Part B: line 2, then `go tool task verify`. Part C: lines 6–10 (`gen:check` exists only from Step 29).

## Definition of Done

Global DoD in AGENTS.md, plus:

- `internal/apigen` and `web/src/api/gen` are committed exactly as `gen` writes them; `gen:check` is part of `verify`.
- Every operation except `getMeta` answers 501 `not_implemented` (after validation).
- No UI string outside `ru.ts`; every `errors.*` string matches product.md or brief §12.2 exactly.

## Notes for the worker

- The task is about 25 hand-written files and 1 200 lines, so it runs in the three Parts above, one commit each, without asking (D1). Do not merge them back into one commit.
- Part A's temporary `Validation(nil)` branch keeps every Part A test honest: AC-3 to AC-6 are asserted only in Part B.
- Facts checked against the cached modules (oapi-codegen v2.8.0, kin-openapi v0.149.0, nethttp-middleware v1.2.0): with `MultiError: true` every bad field arrives together; a missing body property is a `SchemaError` with `SchemaField == "required"` and the property name as `JSONPointer()`; `?q=` arrives as a `minLength` error with value `""`; an unknown path and a wrong method both reach `ErrorHandlerWithOpts` with `StatusCode` 404 and `MatchedRoute == nil`; a wrong `Content-Type` is a `RequestError` without `Err`; a non-integer path id is a `*openapi3filter.ParseError`.
- Without `AuthenticationFunc` every cookie-secured operation fails with `ErrAuthenticationServiceMissing` (A-7). The validator reads the whole body into memory before the handler.
- Generated names: `apigen.ErrorCodeNotImplemented`, `apigen.FieldCodeRequired`, `apigen.GetMeta200JSONResponse`, `apigen.StrictHTTPServerOptions{RequestErrorHandlerFunc, ResponseErrorHandlerFunc}`, `apigen.StdHTTPServerOptions{BaseURL, BaseRouter, ErrorHandlerFunc}`, `apigen.NewStrictHandlerWithOptions`, `apigen.HandlerWithOptions`, `apigen.GetSwagger`. `SettingsPatch.PublicUrl` is `nullable.Nullable[string]` because the spec carries `x-go-type`.
- oapi-codegen warns when it finds no `go.mod`; run it from the repo root (Taskfile does).
- Leave `output-options.nullable-type` unset (A-7): the spec's `x-go-type` already makes the four PATCH fields `nullable.Nullable[T]`; with `nullable-type: true` they would become `nullable.Nullable[nullable.Nullable[T]]`.
- `bodyclose` (001 lint set) also checks tests: no `*http.Response` leaves the harness.
- MSW 3.0.3 exports `http` and `HttpResponse` from `msw` and `setupServer` from `msw/node`; its fetch interceptor resolves relative URLs against `location` in jsdom.
- TypeScript: `ErrorType<E>` must use `E` (unused type parameters fail `tsc` under `noUnusedParameters`).
- Never import from `web/src/api/gen` by hand-edited relative deep paths that orval may rename; import hooks from `src/api/gen/endpoints/<tag>/<tag>.ts` and types from `src/api/gen/model`.
- The `GET /api/v1/backup/archive` test must be deleted by task 027 when `downloadBackup` stops being a stub; say so in a comment above `TestStubReturns501`.
- Do not add the session middleware, CSRF, a 401 redirect or a body size limit here (007, 008, 017).

## Report

Three commits, one per Part, all on `task/006-api-pipeline`. `go tool task verify` is green at the end of
every Part.

### What changed

**Part A — Go pipeline** (`feat(httpapi): generate the API and serve getMeta behind the validator`)

- `api/oapi-codegen.yaml`: the A-7 config (`std-http-server`, `strict-server`, `models`, `embedded-spec`,
  `always-prefix-enum-values`, no `output-options`), and the generated `internal/apigen/apigen.gen.go`
  (7 886 lines, 45 operations).
- `internal/httpapi/problem.go`: `Error`, the constructors, `ErrNotImplemented`, `ErrUnauthorized` and the one
  `WriteProblem` (`application/problem+json`, `Cache-Control: no-store`, `Retry-After`; no log for a validation
  failure, `slog.ErrorContext` and 500 `internal` for any other error).
- `internal/httpapi/server.go`: `Deps`, `Server` (`store.New(d.DB)`), `New`, `GetMeta`.
- `internal/httpapi/stubs.go`: the 44 stub methods in interface order, each `return nil, ErrNotImplemented`, with the
  file comment the task file names.
- `internal/httpapi/handler.go`: `NewHandler` builds `noStore` → validator (`AuthenticationFunc` no-op, `MultiError: true`,
  `ErrorHandlerWithOpts`, `SilenceServersWarning`) → `apigen.HandlerWithOptions` (`BaseURL: "/api/v1"`) → the strict
  handler → `*Server`; plus `validationErrorHandler`, `requestErrorHandler`, `responseErrorHandler`, `paramErrorHandler`
  and the `sync.Once` registration of the file body decoders (PNG, JPEG, GIF, WebP, octet-stream).
- `internal/app/handler.go`: mounts `httpapi.NewHandler` at `/api/v1/` (panics on its error, which only a broken embedded
  spec can cause), sends the `/api/` catch-all and the `/healthz` 503 through `httpapi.WriteProblem`, and drops the local
  `writeProblem`/`problem` pair.
- `internal/httpapi/harness_test.go` and `pipeline_test.go`: the harness later API tasks use (`newTestAPI`, `testAPI`,
  `do`, `doRaw`, `apiResponse`, `decodeJSON`, `readProblem`, `testPassword`) and the four pipeline tests.
- `Taskfile.yml`: `gen:go` (oapi-codegen, then 002's sqlc command).

**Part B — validation mapping** (`feat(httpapi): map validator errors to field codes`)

- `internal/httpapi/validation.go`: `problemFromValidation`, the only place that maps validator errors to the D5 field
  codes; the 400 branch of `validationErrorHandler` calls it.
- `internal/httpapi/validation_test.go`: `TestValidationMapping` with the eleven subtests of AC-3 to AC-6.

**Part C — web client and gen** (`feat(web): orval client, ApiError plumbing and gen:check`)

- `web/orval.config.ts` (A-7 verbatim plus `clean: true`) and the generated `web/src/api/gen`: 14 tag files
  (`endpoints/<tag>/<tag>.ts` plus `endpoints/index.ts`) and 60 models (`model/*.ts` plus `model/index.ts`).
- `web/src/api/fetcher.ts` (`customFetch`, `ApiError`, `ErrorType<E>`, `BodyType<B>`), `errors.ts` (`errorMessage`,
  `fieldErrorMessage`, `retryAfterMinutes`) and `queryClient.ts` (`createQueryClient`).
- `web/src/test/msw/handlers.ts` (`defaultHandlers: HttpHandler[] = []`) and `msw/server.ts` (`setupServer`); MSW is
  started, reset and closed in `web/src/test/setup.ts`.
- `web/src/main.tsx` uses `createQueryClient()`; `web/src/i18n/ru.ts` gains every `errors.*` string of the table;
  `web/biome.json` excludes `!src/api/gen/**`.
- `Taskfile.yml`: `gen` runs `gen:go` then `gen:web`; `gen:check` snapshots the three generated directories into
  `$(git rev-parse --git-path gen-check.index)`, runs `gen` and fails on any change; `verify` runs `gen:check` first
  (A-4 order).
- Three test files: `fetcher.test.ts` (8 tests), `errors.test.tsx` (5 tests), `queryClient.test.ts` (2 tests).

Hand-written: 24 distinct files, 1 757 added lines (Part A 9 files / ~900 lines, Part B 3 / ~290, Part C 14 / ~500),
plus `go.mod`, `go.sum` and the one test file beyond the Files table; the Parts table counts 26 entries because
`handler.go` and `Taskfile.yml` each appear in two Parts. Committed generated code, exactly as `gen` writes it:
84 files, ~14 500 lines. `web/package.json` and `web/package-lock.json` are untouched: orval 8.41.0, msw 3.0.3 and
@tanstack/react-query 5.104.2 were already installed at the A-2 versions.

### Decisions

1. **`/healthz` shares the one Problem writer.** Every Problem now comes from `httpapi.WriteProblem`, so the 503 of the
   healthz database check does too: `httpapi.WriteProblem(w, r, httpapi.NewError(503, apigen.ErrorCodeInternal))`. The
   body is identical to 001's (`about:blank` / `Service Unavailable` / 503 / `internal`), so
   `TestHealthzDatabase/database_down` stays green and `internal/app` no longer keeps a second copy of the RFC 9457 body.
2. **`internal/app/handler_test.go` is one file beyond the Files table.** `TestAPINotFound/post_below_v1` posted to
   `/api/v1/projects`, which is a real operation now and correctly answers 400 `validation_failed` for a missing body; it
   can no longer prove 001's `/api/` catch-all. The case now posts to `/api/projects`, and the test proves the same thing.
3. **`problemFromValidation` walks `openapi3.MultiError` explicitly and recurses into nested `MultiError` values.** A body
   error (`RequestError.Parameter == nil`) holds one `MultiError` of `SchemaError`s, and `errors.As` alone would take only
   the first one, dropping the other bad fields of the same answer (AC-4 `several_fields`, AC-5 `type_and_enum`). A
   `RequestError` without a `Parameter` whose `Err` names no `SchemaError` with a JSON pointer (missing body, malformed
   JSON, wrong `Content-Type`, root-level schema error) names no field at all, so its 400 carries no `errors` member
   (`Problem.Errors` is a pointer with `omitempty`).
4. **`paramErrorHandler` answers an unknown parameter error with `Validation(nil)`**: 400 `validation_failed` without
   field codes, as the task file's table says.
5. **`readBody` reads the text of a JSON answer before parsing it** (`JSON.parse(text)` instead of `res.json()`) so that an
   empty 200 body becomes `undefined` instead of a syntax error, and it treats a zero-length Blob the same way. Same
   observable behaviour as A-7 asks for.
6. **`ApiError.status` is `problem.status` when a Problem is present, else the HTTP status**; `retryAfterSeconds` is the
   Problem field, then the integer `Retry-After`, then `undefined`. Only `customFetch` builds an `ApiError`, so the
   constructor takes `(status, code, problem, retryAfterSeconds)`.
7. **No new dependency.** `go mod tidy` keeps exactly the four A-2 pins (`kin-openapi` v0.149.0, `nethttp-middleware`
   v1.2.0, `nullable` v1.2.0, `runtime` v1.7.0 — `nullable` stays direct because the generated `SettingsPatch` imports it);
   the tests compare with `==`/`reflect.DeepEqual` instead of adding `go-cmp`.
8. **`gen:check` works in the same commit that adds the generated files**: it builds its snapshot index from the working
   tree (`git add -A`), not from `HEAD`.

### Deviations from the task file

1. **MSW option name (Step 26).** MSW 3.0.3 has no `onUnhandledRequest`; `server.listen` takes `onUnhandledFrame`. The
   literal text of Step 26 does not compile against the pinned version, so `web/src/test/setup.ts` uses
   `server.listen({ onUnhandledFrame: 'error' })` — the same intent, an unhandled request fails the test.
2. **`internal/app/handler_test.go`** (see Decision 2): one hand-written file beyond the Files table.
3. **Part A size.** The Parts table estimates ≈ 600 lines for Part A; it is 900, because the 44 stubs carry the interface
   comments of the generated code (272 lines, 44 × 5 lines). The Part A file list is exactly the prescribed one.

### Follow-ups

- 007 replaces the no-op `AuthenticationFunc` with the session middleware, answers the `auth` stubs and adds the CSRF and
  media-type layer in front of the validator.
- 008 adds the 401 redirect to `customFetch` and the session handler to `web/src/test/msw/handlers.ts`.
- 017 puts the upload body limit in front of the validator and answers the `attachments` stubs; the file body decoders
  registered here are what keep a multipart upload out of the validator's 400.
- 027 deletes `TestStubReturns501` together with the `downloadBackup` stub; its comment says so.

### Acceptance criteria

| Criterion | Proof |
|---|---|
| AC-1 | `go tool task gen:check` green, and red after one hand edit of `internal/apigen/apigen.gen.go`; both runs below |
| AC-2 | `internal/httpapi/pipeline_test.go` › `TestGetMeta` (exact `{"version":"test","serverTime":1791964800000}`) |
| AC-3 | `internal/httpapi/validation_test.go` › `TestValidationMapping/missing_field`, `/empty_string`, `/too_long` |
| AC-4 | `TestValidationMapping/bad_pattern`, `/several_fields` |
| AC-5 | `TestValidationMapping/type_and_enum`, `/out_of_range`, `/null_not_allowed` |
| AC-6 | `TestValidationMapping/missing_query`, `/bad_path_param`, `/malformed_json` |
| AC-7 | `internal/httpapi/pipeline_test.go` › `TestStubReturns501` (`GET /api/v1/backup/archive`) |
| AC-8 | `TestUnknownAPIPath` (`unknown_path`, `wrong_method`, `wrong_version`) |
| AC-9 | `TestAPIResponsesAreNoStore` (`get_meta_200`, `validation_failed_400`) |
| AC-10 | `web/src/api/fetcher.test.ts` › `returns data`, `returns nothing for 204 and for an empty body`, `parses problems`, `reads the current version of a conflict`, `reads retry after`, `non-problem error`, `sends same-origin credentials`, `network error is not an ApiError` |
| AC-11 | `web/src/api/errors.test.tsx` › `every code has a message`, `every field code has a message`, `throttle minutes`, `throttle minutes without an answer`, `network message` |
| AC-12 | `web/src/api/queryClient.test.ts` › `retry rules`, `refetches on window focus` |

No visual criterion: the task cites no design frame and asks for no screenshot.

The single tests of the Verify list:

```
$ go tool task test:go:one PKG=./internal/httpapi RUN=TestGetMeta
ok  	microjira/internal/httpapi	0.829s
$ go tool task test:go:one PKG=./internal/httpapi RUN=TestValidationMapping
ok  	microjira/internal/httpapi	0.741s
$ go tool task test:go:one PKG=./internal/httpapi RUN=TestStubReturns501
ok  	microjira/internal/httpapi	0.839s
$ go tool task test:go:one PKG=./internal/httpapi RUN=TestUnknownAPIPath
ok  	microjira/internal/httpapi	0.814s
$ go tool task test:go:one PKG=./internal/httpapi RUN=TestAPIResponsesAreNoStore
ok  	microjira/internal/httpapi	0.845s
$ go tool task test:web:one FILE=src/api/fetcher.test.ts
 Test Files  1 passed (1)
      Tests  8 passed (8)
$ go tool task test:web:one FILE=src/api/errors.test.tsx
 Test Files  1 passed (1)
      Tests  5 passed (5)
$ go tool task test:web:one FILE=src/api/queryClient.test.ts
 Test Files  1 passed (1)
      Tests  2 passed (2)
```

AC-1, `gen:check` green with nothing changed:

```
$ go tool task gen:check; echo "exit=$?"
task: [gen:check] GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git read-tree HEAD
task: [gen:check] GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git add -A -- internal/apigen internal/db/store web/src/api/gen
task: [gen:go] go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml
task: [gen:go] go tool sqlc generate
task: [gen:web] npm run gen
microjira - 🎉 microjira API - Your OpenAPI spec has been converted into ready to use orval!
task: [gen:check] GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git diff --exit-code --stat -- internal/apigen internal/db/store web/src/api/gen
task: [gen:check] test -z "$(GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git ls-files --others --exclude-standard -- internal/apigen internal/db/store web/src/api/gen)"
exit=0
```

AC-1, one hand edit of `internal/apigen/apigen.gen.go` (`sed -i 's/^package apigen$/package apigenX/'`, restored with
`git checkout -- internal/apigen/apigen.gen.go` afterwards) fails `gen:check`:

```
$ go tool task gen:check; echo "exit=$?"
task: [gen:check] GIT_INDEX_FILE="$(git rev-parse --git-path gen-check.index)" git diff --exit-code --stat -- internal/apigen internal/db/store web/src/api/gen
 internal/apigen/apigen.gen.go | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
task: Failed to run task "gen:check": exit status 1
exit=201
$ git checkout -- internal/apigen/apigen.gen.go && git status --short internal/apigen
(clean)
```

`go tool task verify` (gen:check → lint → test → build), the gate of the task:

```
$ go tool task verify; echo "exit=$?"
task: [gen:check] … (gen:go, gen:web; no diff, no new file)
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
task: [test] go test ./...
ok  	microjira/cmd/microjira	(cached)
ok  	microjira/internal/app	(cached)
ok  	microjira/internal/clock	(cached)
ok  	microjira/internal/config	(cached)
ok  	microjira/internal/db	(cached)
ok  	microjira/internal/httpapi	(cached)
ok  	microjira/internal/spa	(cached)
 Test Files  9 passed (9)
      Tests  53 passed (53)
task: [build:web] npm run build
task: [build] go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version=91f29f6-dirty" -o bin/microjira.exe ./cmd/microjira
exit=0
```

`git status --short` is empty after the last commit: no staged and no untracked leftovers.
