# Tasks

## 1. Backend session management

- [x] 1.1 Add session repository/service support to list active own sessions and revoke own session(s) with ownership checks and audit records; add unit tests for list/revoke/revoke-others/current-session/not-owned cases and verify `go test ./internal/service -run TestAuthService -count=1` passes.
- [x] 1.2 Add `GET /api/v1/auth/sessions`, `DELETE /api/v1/auth/sessions/{sessionId}`, and `POST /api/v1/auth/sessions/revoke-others` handlers/routes (authenticated); add/extend tests covering list, revoke own, revoke current, not found/not owned, and revoke-others; verify `go test ./...` passes.

## 2. Frontend and API contract

- [x] 2.1 Update OpenAPI and frontend auth API module/types for session endpoints; verify `pnpm run build` passes.
- [x] 2.2 Add "我的会话" page and authenticated navigation entry (no RBAC manage permission) with list/revoke/revoke-others actions; verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) for changed scope; verify commands pass.
- [x] 3.2 Run `openspec validate add-self-session-management --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
