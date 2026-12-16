# Proposal

## Why

The actions management view uses a fixed `limit=100` with no pagination controls.

## What Changes

- Add previous/next and page-size controls to the actions list view.
- No backend/API changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Actions list view supports pagination.

## Impact

- **Frontend**: `ActionsView.vue` only.
- **Backend/API**: None.
