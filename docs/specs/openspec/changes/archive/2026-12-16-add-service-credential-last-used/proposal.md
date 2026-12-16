# Proposal

## Why

Operators cannot tell whether a service credential is still in use. A last-used timestamp provides low-noise observability without storing per-call audit volume.

## What Changes

- Add nullable `last_used_at` to service credentials (migration).
- Update `last_used_at` when a credential authenticates successfully.
- Expose `last_used_at` in management API responses and admin UI.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `service-credentials`: Record and expose credential last-used time.
- `admin-management-console`: Show credential last-used time.

## Impact

- **Backend**: migration, domain/repo/service/handler updates.
- **API/Docs**: OpenAPI/integration updated.
- **Frontend**: credential table column.
