# Proposal

## Why

Resources/roles/permissions tables in application detail still use fixed `limit=100` because the same data also feeds selectors and labels.

## What Changes

- Separate paginated table data from selector/label reference data in application detail.
- Add pagination controls to resources, roles, and permissions tables.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Application detail resource/role/permission tables support pagination.

## Impact

- **Frontend**: `ApplicationDetailView.vue` only.
- **Backend/API**: None.
