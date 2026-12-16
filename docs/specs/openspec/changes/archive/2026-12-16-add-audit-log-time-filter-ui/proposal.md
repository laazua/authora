# Proposal

## Why

Audit log API supports time-range filtering, but the admin UI does not expose it.

## What Changes

- Add occurred time range filter controls to the audit log view.
- No backend/API changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Audit log view supports time-range filtering.

## Impact

- **Frontend**: `AuditLogsView.vue` only.
- **Backend/API**: None.
