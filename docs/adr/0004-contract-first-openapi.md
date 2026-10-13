# The HTTP API is contract-first: one OpenAPI file generates both sides

`api/openapi.yaml` (OpenAPI 3.0.3) is the single source of truth for the HTTP API. Go server interfaces and models are generated with oapi-codegen (`std-http-server` + `strict-server`); the TypeScript client and TanStack Query hooks are generated with orval. Generated code is committed, and a gen-check step fails the build when it is stale, so contract drift becomes a compile error instead of a runtime bug.

## Considered Options

- OpenAPI 3.1: rejected for now because oapi-codegen's 3.1 support is only "initial".
- openapi-typescript + openapi-fetch: rejected because the project stopped receiving updates and requires TypeScript 5.
- Code-first (spec generated from Go) and no spec at all: rejected because frontend and backend tasks run in separate agent sessions and need one artifact both sides compile against.
