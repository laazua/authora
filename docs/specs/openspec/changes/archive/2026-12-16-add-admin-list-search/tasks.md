# Tasks

## 1. Backend search support

- [x] 1.1 Add `Q` to `ListOptions` and keyword filtering (escaped ILIKE) for user and application list queries in repo; update service/handlers to pass `q`; verify `go test ./...` passes.
- [x] 1.2 Update `docs/api/openapi.yaml` to document `q` for `listUsers` and `listApplications`.

## 2. Frontend search UI

- [x] 2.1 Add search input + query handling to `UsersView.vue` and `ApplicationsView.vue` (reset offset on search); verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 3.2 Run `openspec validate add-admin-list-search --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
