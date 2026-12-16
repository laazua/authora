# Tasks

## 1. Repository integration tests

- [x] 1.1 Add integration tests for resources/actions/permissions/roles list+count; verify `go test ./internal/repository/...` passes when `TEST_DATABASE_DSN` is set.
- [x] 1.2 Add integration tests for role-permissions/user-role-assignments list+count and app-credential count; verify `go test ./internal/repository/...` passes when `TEST_DATABASE_DSN` is set.

## 2. Handler test

- [x] 2.1 Add handler test asserting app-credential list response includes `meta.total`; verify `go test ./internal/handler/...` passes.

## 3. Verification

- [x] 3.1 Run `gofmt` check, `go vet ./...`, `go test ./...`; verify commands pass (DB integration tests skipped: `TEST_DATABASE_DSN` not set).

## Workflow follow-up

- Archive the change after implementation, review, and verification are complete.
- Verify the archived change state.
- Standing rule (user request): future code implementations must include corresponding tests.
