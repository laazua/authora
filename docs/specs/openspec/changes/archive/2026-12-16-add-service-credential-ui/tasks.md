# Tasks

## 1. Frontend credential management

- [x] 1.1 Add frontend credential API/types and verify `pnpm run build` passes.
- [x] 1.2 Add "服务凭证" tab in `ApplicationDetailView` with list/create/rotate/disable/revoke actions and one-time secret dialog (copy + warning); verify `pnpm run build` passes.

## 2. Verification

- [x] 2.1 Run frontend checks (`pnpm run build`, `npx vitest run`) and verify commands pass.
- [x] 2.2 Run `openspec validate add-service-credential-ui --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
