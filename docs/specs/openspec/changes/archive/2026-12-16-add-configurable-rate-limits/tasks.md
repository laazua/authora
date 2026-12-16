# Tasks

## 1. Configurable rate limits

- [x] 1.1 Add rate limit fields/default parsing to `backend/internal/config` (login/refresh/introspect per-minute, defaults 10/30/60, invalid<=0 falls back); add tests; verify `go test ./...` passes.
- [x] 1.2 Wire config values into limiter construction in `backend/cmd/server/main.go`; verify `go test ./...` passes.

## 2. Docs and verification

- [x] 2.1 Document env vars/defaults in README/docs as appropriate.
- [x] 2.2 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and `openspec validate add-configurable-rate-limits --strict`; verify pass.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
