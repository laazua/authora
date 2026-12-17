# Proposal

## Why

Actions and service credentials lists support pagination only; admins cannot filter by keyword or status.

## What Changes

- Add optional `q` and `status` filters to `GET /actions` and `GET /applications/{appId}/credentials`.
- Actions: `q` matches code/name (case-insensitive); `status` is `active|disabled`; invalid status returns 400.
- Credentials: `q` matches name/client_id (case-insensitive); `status` is `active|disabled|revoked`; invalid status returns 400.
- Update OpenAPI and admin console list toolbars.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `rbac-authorization`: action list endpoint accepts `q` and `status` filters.
- `service-credentials`: credential list endpoint accepts `q` and `status` filters.

## Impact

- **Backend**: action/credential handler validation + repository filters + tests.
- **OpenAPI**: query params for listActions/listAppCredentials.
- **Frontend**: Actions view and application-detail credentials tab toolbars.
