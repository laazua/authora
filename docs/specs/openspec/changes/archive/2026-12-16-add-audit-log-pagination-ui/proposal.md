# Proposal

## Why

The audit log view supports offset/limit in state but has no pagination controls, so operators can only view the first page.

## What Changes

- Add previous/next pagination and page-size controls to the audit log view.
- Keep existing filters; no backend/API changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Audit log view supports pagination.

## Impact

- **Frontend**: `AuditLogsView.vue` only.
- **Backend/API**: None.
