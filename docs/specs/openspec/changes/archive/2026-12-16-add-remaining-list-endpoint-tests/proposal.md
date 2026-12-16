# Proposal

## Why

After adding list/count coverage for users and applications, other paginated endpoints still lack behavioral tests for list/count consistency.

## What Changes

- Add repository integration tests for remaining list/count endpoints (resources, actions, permissions, roles, role-permissions, user-role-assignments, app credentials count).
- Add a handler-level test confirming app-credential list response includes `meta.total`.
- No production behavior change.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None (test-only; no spec-level behavior change).

## Impact

- **Backend tests**: `backend/internal/repository/*_integration_test.go`, `backend/internal/handler/handler_test.go`.
- **No API/DB/runtime behavior changes**.
