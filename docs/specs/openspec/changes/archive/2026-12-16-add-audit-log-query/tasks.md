# Tasks

## 1. Backend audit query

- [x] 1.1 Extend bootstrap to seed `authora/audit/read` (idempotent, bound to admin role) and add audit repository list/query method with filters + pagination; verify `go test ./...` passes for touched packages.
- [x] 1.2 Add `GET /api/v1/audit-events` handler/route protected by `authora/audit/read`; add/extend tests covering success, filters, unauthenticated, and forbidden; verify tests pass.

## 2. Frontend audit page

- [x] 2.1 Update OpenAPI and add frontend audit API module/types; verify `pnpm run build` passes.
- [x] 2.2 Add permission-gated audit log route/nav/page with filter form and table; verify `pnpm run build` passes.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and frontend checks (`pnpm run build`, `npx vitest run`) for changed scope; verify commands pass.
- [x] 3.2 Run `openspec validate add-audit-log-query --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
