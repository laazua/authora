# Proposal

## Why

Admin selectors and reference-data loads still use a fixed `limit=100`, which can truncate options and label mappings when data exceeds 100 items.

## What Changes

- Load selector/reference data by paging through all pages (using existing `limit/offset`) instead of a single fixed-limit request.
- Make affected selects filterable for usability.
- No backend/API changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Admin selector/reference data is not truncated by a fixed limit.

## Impact

- **Frontend**: `ApplicationDetailView.vue`, `UsersView.vue`.
- **Backend/API**: None.
