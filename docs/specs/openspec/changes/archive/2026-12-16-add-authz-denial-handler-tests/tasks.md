# Tasks

## 1. Handler denial tests

- [x] 1.1 Add 401 tests for user admin handlers (create/disable/enable/reset-password) when subject is missing.
- [x] 1.2 Add 401 tests for credential handlers (create/disable/revoke/rotate) when subject is missing.

## 2. Verification

- [x] 2.1 Run `gofmt` check, `go vet ./...`, `go test ./...`; verify commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and verification are complete.
- Verify the archived change state.
- Standing rule (user request): future code implementations must include corresponding tests.
