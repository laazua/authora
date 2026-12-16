# Tasks

## 1. Backend status filter

- [x] 1.1 Add `Status` to `ListOptions` and status filtering for user/application list queries; validate status in handlers; verify `go test ./...` passes.
- [x] 1.2 Update `docs/api/openapi.yaml` to document `status` for `listUsers` and `listApplications`.

## 2. Frontend filter UI

- [x] 2.1 Add status filter controls to `UsersView.vue` and `ApplicationsView.vue` (reset offset on filter); verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 3.2 Run `openspec validate add-admin-list-status-filter --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
