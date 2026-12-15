# Tasks

## 1. Backend user lifecycle

- [x] 1.1 Add service/repo support for creating users (unique username, min password length 8, hash stored, active default) and resetting passwords (update hash, revoke all sessions, audit event); add/extend unit tests for create/reset/self-reset behavior and verify `go test ./internal/service -run TestUserService` passes.
- [x] 1.2 Add `POST /api/v1/users` and `POST /api/v1/users/{userId}/reset-password` handlers/routes under `user/manage` authz; verify handler/service integration tests cover success/conflict/invalid/not-found/unauthorized/forbidden.

## 2. API contract and frontend

- [x] 2.1 Update OpenAPI and frontend users API module for create/reset-password endpoints; verify `pnpm run build` passes.
- [x] 2.2 Add "新建用户" and "重置密码" actions to Users view (dialogs/forms, success/error handling, list refresh); verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) for changed scope; verify commands pass.
- [x] 3.2 Run `openspec validate add-user-lifecycle-management --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
