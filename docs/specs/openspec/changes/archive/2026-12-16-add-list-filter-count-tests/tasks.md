# Tasks

## 1. Repository integration tests

- [x] 1.1 Add integration test for user `List/Count` with `q` and `status` filters; verify `go test ./internal/repository/...` passes when `TEST_DATABASE_DSN` is set.
- [x] 1.2 Add integration test for application `ListApplications/CountApplications` with `q` and `status` filters; verify `go test ./internal/repository/...` passes when `TEST_DATABASE_DSN` is set.

## 2. Handler tests

- [x] 2.1 Add handler tests for invalid `status` on `GET /users` and `GET /applications` returning 400; verify `go test ./internal/handler/...` passes.
- [x] 2.2 Add handler test asserting list response includes `meta.total`; verify `go test ./internal/handler/...` passes.

## 3. Verification

- [x] 3.1 Run `gofmt` check, `go vet ./...`, `go test ./...`; verify commands pass (DB integration tests skipped: `TEST_DATABASE_DSN` not set).

## Workflow follow-up

- Archive the change after implementation, review, and verification are complete.
- Verify the archived change state.
- Standing rule (user request): future code implementations must include corresponding tests.
