# Tasks

## 1. Backend change-password

- [x] 1.1 Add auth service/repo support for self password change (verify current password, min length 8, update hash, revoke all sessions, audit); add unit tests for success/wrong-current/invalid-new and verify `go test ./internal/service -run TestAuthService -count=1` passes.
- [x] 1.2 Add `POST /api/v1/auth/change-password` handler/route (authenticated) returning 400 for wrong current password/invalid input; add/extend tests covering success, wrong current password, unauthenticated; verify tests pass.

## 2. Frontend and API contract

- [x] 2.1 Update OpenAPI and frontend auth API module for change-password; verify `pnpm run build` passes.
- [x] 2.2 Add change-password dialog/action in authenticated layout with success redirect to login and error handling; verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) for changed scope; verify commands pass.
- [x] 3.2 Run `openspec validate add-self-change-password --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
