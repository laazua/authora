# Tasks

## 1. Audit log time filter UI

- [x] 1.1 Add occurred time-range filter controls to `AuditLogsView.vue` and pass `occurred_from`/`occurred_to`; verify `pnpm run build` passes.

## 2. Verification

- [x] 2.1 Run frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 2.2 Run `openspec validate add-audit-log-time-filter-ui --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
