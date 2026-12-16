# Tasks

## 1. Pagination UI

- [x] 1.1 Add pagination controls to `UsersView.vue` (users list) and `ApplicationsView.vue`; verify `pnpm run build` passes.
- [x] 1.2 Add pagination controls to credentials list in `ApplicationDetailView.vue`; verify `pnpm run build` passes. (also added backend limit/offset support for credentials list)

## 2. Verification

- [x] 2.1 Run frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 2.2 Run `openspec validate add-admin-list-pagination-ui --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
