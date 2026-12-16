# Tasks

## 1. Route wiring tests

- [x] 1.1 Add server/router tests for representative protected endpoints returning 401 (no auth) and 403/200 (authz deny/allow); verify `go test ./internal/server/...` passes.

## 2. Frontend scripts

- [x] 2.1 Add `test` script to `frontend/package.json` and update CI to use `pnpm run test`; verify `pnpm run test` passes.

## 3. Verification

- [x] 3.1 Run `gofmt` check, `go vet ./...`, `go test ./...`; verify commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and verification are complete.
- Verify the archived change state.
- Standing rule (user request): future code implementations must include corresponding tests.
