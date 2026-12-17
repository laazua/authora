# Proposal

## Why

RBAC-related admin entries (applications/actions) are flat and easy to miss; users expect a clearer permission-management entry.

## What Changes

- Group sidebar navigation under a "权限管理" submenu containing Applications and Actions.
- Keep existing routes, permissions, and application-detail tabs unchanged.
- No new standalone role/permission pages.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- None (navigation presentation only; no spec-level behavior change).

## Impact

- **Frontend**: `frontend/src/views/AppLayout.vue` (menu grouping/active/title logic as needed).
- No backend/API/DB changes.
