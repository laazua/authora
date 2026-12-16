# Tasks

## 1. Full-load selectors

- [x] 1.1 In `ApplicationDetailView.vue`, load resource/action/permission options by paging through all pages and make selects filterable; verify `pnpm run build` passes.
- [x] 1.2 In `UsersView.vue`, load application/role options for role assignment by paging through all pages and make selects filterable; verify `pnpm run build` passes.

## 2. Verification

- [x] 2.1 Run frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 2.2 Run `openspec validate add-admin-option-full-load --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
