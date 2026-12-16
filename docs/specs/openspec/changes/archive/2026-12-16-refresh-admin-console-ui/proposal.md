# Proposal

## Why

Backend capabilities have grown, but the admin console UI remains a bare skeleton, making changes hard to notice and workflows harder to scan.

## What Changes

- Refresh admin shell layout (sidebar/header/content structure, spacing, page headers).
- Unify list view toolbars and pagination areas; show status as colored tags.
- Tidy detail/audit sections for clearer information hierarchy.
- No new dependencies, no API/contract/behavior changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None (presentation-only; no spec-level behavior change).

## Impact

- **Frontend**: `frontend/src/views/AppLayout.vue`, `HomeView.vue`, `LoginView.vue`, `UsersView.vue`, `ApplicationsView.vue`, `ApplicationDetailView.vue`, `ActionsView.vue`, `AuditLogsView.vue`, `SessionsView.vue`, `AccessDeniedView.vue`.
- **No backend/API/DB changes**.
