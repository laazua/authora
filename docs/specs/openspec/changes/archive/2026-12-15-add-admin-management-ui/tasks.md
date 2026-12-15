# Tasks

## 1. Foundation and permission-aware shell

- [x] 1.1 Add Element Plus dependency and register it in the frontend app entry; verify `pnpm run build` succeeds.
- [x] 1.2 Add typed API modules for users and RBAC endpoints (users/apps/resources/actions/roles/permissions/bindings/assignments) using the existing client envelope; verify TypeScript build passes.
- [x] 1.3 Add a permission helper (`hasPermission`) and update router/auth guard to support P1 route permission checks and access-denied handling; add focused unit tests for the permission helper and guard decision logic and verify tests pass.
- [x] 1.4 Replace home-only view with authenticated layout/navigation (home/users/apps/actions entries shown by permission) and wire routes; verify build passes and navigation renders permitted entries.

## 2. User management UI

- [x] 2.1 Implement user list view with enable/disable actions and status refresh; verify `pnpm run build` passes and the view uses the user management API.
- [x] 2.2 Implement user role assignment panel (view assigned roles, assign role, revoke role) with role selection data from RBAC APIs; verify build passes and role assignment/revoke flows call the expected APIs.

## 3. RBAC management UI

- [x] 3.1 Implement actions management view (list/create/update name/disable/enable); verify `pnpm run build` passes.
- [x] 3.2 Implement applications management view (list/create/update name/disable/enable) and application detail navigation; verify build passes.
- [x] 3.3 Implement application-scoped resources, roles (including permission bind/revoke), and permissions (create/list/delete) views/tabs; verify build passes and each mutation refreshes displayed data.

## 4. Integration verification

- [x] 4.1 Run frontend checks for changed scope (`pnpm run build` and all frontend tests) and confirm no backend/API contract changes; verify commands pass.
- [x] 4.2 Run `openspec validate add-admin-management-ui --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
