# Proposal

## Why

Authora records audit events but provides no way for administrators to review them, limiting security visibility and incident investigation. A read-only audit query API and UI are needed.

## What Changes

- Add admin-only audit event query API (`authora/audit/read`) with basic filters and pagination.
- Seed `authora/audit/read` permission in bootstrap (idempotent) and bind to admin role.
- Add read-only audit log page in admin console.

## Capabilities

### New Capabilities

- `audit-log`: Read-only query of audit events for authorized administrators.

### Modified Capabilities

- `admin-management-console`: Add audit log view protected by audit read permission.

## Impact

- **Backend**: audit repository query, handler, route, bootstrap seed, tests.
- **API**: `GET /api/v1/audit-events` in OpenAPI.
- **Frontend**: audit API module, route/nav entry, audit log page.
- **Security**: endpoint requires authn + `authora/audit/read`; no secrets/tokens exposed.
- **Out of scope**: export, full-text search, realtime streaming, audit deletion/mutation.
