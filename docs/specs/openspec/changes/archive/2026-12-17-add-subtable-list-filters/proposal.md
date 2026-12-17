# Proposal

## Why

Resources and roles sublists in application detail only support pagination; admins cannot filter by keyword or status.

## What Changes

- Add optional `q` and `status` filters to `GET /applications/{appId}/resources` and `GET /applications/{appId}/roles`.
- `q` matches code/name (case-insensitive); invalid `status` returns 400.
- Update OpenAPI and admin console sublist toolbars.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `rbac-authorization`: resource/role list endpoints accept `q` and `status` filters.

## Impact

- **Backend**: RBAC handler validation + repository filters + tests.
- **OpenAPI**: query params for listResources/listRoles.
- **Frontend**: application detail resource/role toolbars.
