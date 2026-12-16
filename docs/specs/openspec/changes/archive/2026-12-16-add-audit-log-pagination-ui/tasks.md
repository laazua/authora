# Tasks

## 1. Audit log pagination UI

- [x] 1.1 Add prev/next and page-size controls to `AuditLogsView.vue` using existing offset/limit; verify `pnpm run build` passes.

## 2. Verification

- [x] 2.1 Run frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 2.2 Run `openspec validate add-audit-log-pagination-ui --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
