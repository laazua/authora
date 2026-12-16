# Proposal

## Why

Main admin lists (users, applications, credentials) are hardcoded to `limit=100` with no pagination controls, which breaks down as data grows.

## What Changes

- Add previous/next and page-size controls to users, applications, and application-credentials lists.
- No backend/API changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Main admin lists support pagination.

## Impact

- **Frontend**: `UsersView.vue`, `ApplicationsView.vue`, `ApplicationDetailView.vue`.
- **Backend/API**: None.
