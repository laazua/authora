# Tasks

## 1. Shell

- [x] 1.1 Refresh `AppLayout.vue` (sidebar/header/content spacing, page container) and `HomeView.vue`/`LoginView.vue`/`AccessDeniedView.vue` presentation.

## 2. List and detail views

- [x] 2.1 Unify toolbars/pagination/status display in `UsersView.vue`, `ApplicationsView.vue`, `ActionsView.vue`, `AuditLogsView.vue`, `SessionsView.vue`.
- [x] 2.2 Tidy `ApplicationDetailView.vue` section headers, tables, and status tags without changing behavior.

## 3. Verification

- [x] 3.1 Run `pnpm run build` and `npx vitest run`; verify commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and verification are complete.
- Verify the archived change state.
- Standing rule (user request): future code implementations must include corresponding tests (N/A for pure presentation change unless logic added).
