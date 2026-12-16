# Tasks

## 1. Pagination UI

- [x] 1.1 Add pagination controls to role-permission bindings in `ApplicationDetailView.vue`; verify `pnpm run build` passes. (resources/roles/permissions tables left as fixed limit because they feed select options/labels)
- [x] 1.2 Add pagination controls to user role assignment list in `UsersView.vue`; verify `pnpm run build` passes.

## 2. Verification

- [x] 2.1 Run frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 2.2 Run `openspec validate add-admin-sublist-pagination-ui --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
