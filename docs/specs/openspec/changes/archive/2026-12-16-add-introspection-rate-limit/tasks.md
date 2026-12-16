# Tasks

## 1. Introspection rate limit

- [x] 1.1 Add `IntrospectLimiter` to server dependencies and apply it to `POST /api/v1/auth/introspect`; wire `middleware.RateLimit(60, time.Minute)` in `cmd/server/main.go`; add/adjust tests proving over-limit returns 429; verify `go test ./...` passes.

## 2. Contract and docs

- [x] 2.1 Update OpenAPI/integration docs to document 429 for introspection; verify docs match behavior.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and verify commands pass.
- [x] 3.2 Run `openspec validate add-introspection-rate-limit --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
