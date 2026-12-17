# Proposal

## Why

Roles are only manageable inside application detail; admins need a direct role-management entry.

## What Changes

- Add a standalone Role Management page (`/roles`) under RBAC management.
- Page lets admin pick an application, then list/search/filter/paginate/create/edit/disable/enable roles.
- Permission binding remains in Application Detail (link-out), not duplicated.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- None (UI entry only; reuses existing APIs and behavior).

## Impact

- **Frontend**: new `frontend/src/views/RolesView.vue`, `frontend/src/router/index.ts`, `frontend/src/views/AppLayout.vue`.
- No backend/API/DB changes.
