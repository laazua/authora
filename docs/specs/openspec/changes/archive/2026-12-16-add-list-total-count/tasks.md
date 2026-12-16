# Tasks

## 1. Backend total counts

- [x] 1.1 Add list+count support for users and applications (repo/service/handler) and return `meta.total`; verify `go test ./...` passes.
- [x] 1.2 Add list+count support for resources/actions/permissions/roles/role-permissions/user-role-assignments/app-credentials (repo/handler) and return `meta.total`; verify `go test ./...` passes.
- [x] 1.3 Add list+count support for audit events and return `meta.total`; verify `go test ./...` passes.

## 2. API and frontend

- [x] 2.1 Update OpenAPI list responses to include `meta.total`.
- [x] 2.2 Update frontend API/types to read `meta.total` and show totals in paginated views; verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 3.2 Run `openspec validate add-list-total-count --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
