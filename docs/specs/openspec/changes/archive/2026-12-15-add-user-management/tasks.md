# Tasks

## 1. Domain and repository

- [x] 1.1 Extend user repository/service support for list/get/update-status and session revocation hook on disable; verify tests cover status update, self-disable guard logic, and session revocation call/path.
- [x] 1.2 Extend bootstrap seed to add `authora/user/manage` and bind to admin role idempotently; verify bootstrap run remains idempotent.

## 2. API and protection

- [x] 2.1 Add user management handler/routes (`list/get/disable/enable`) protected by `authn + authora/user/manage`; verify API tests cover 401/403/404/409/200 and password hash not exposed.
- [x] 2.2 Ensure disable revokes all user sessions and writes audit events (disable/enable); verify tests cover revocation and audit records.

## 3. Contract and verification

- [x] 3.1 Update `docs/api/openapi.yaml` (and README note if needed) for user management endpoints and permission; verify contract matches behavior.
- [x] 3.2 Run project checks for changed scope (`gofmt`, `go vet`, `go test ./...`, `go build ./...`) and `openspec validate --change add-user-management --strict`; verify all commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
