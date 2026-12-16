# Proposal

## Why

Remaining admin sublists (resources/roles/permissions/bindings/user-role assignments) still use fixed `limit=100` without pagination controls.

## What Changes

- Add previous/next and page-size controls to remaining admin sublists.
- No backend/API changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Remaining admin sublists support pagination.

## Impact

- **Frontend**: `ApplicationDetailView.vue`, `UsersView.vue`.
- **Backend/API**: None.
