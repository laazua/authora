# Proposal

## Why

User and application admin lists support pagination but no search, making it slow to find entries as data grows.

## What Changes

- Add optional `q` keyword filter to `GET /users` and `GET /applications` (matches username/display_name and code/name respectively).
- Add search inputs to the users and applications admin views.
- Update OpenAPI and relevant specs.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `user-management`: List users supports keyword filtering.
- `admin-management-console`: Users and applications list views support search.

## Impact

- **Backend**: domain ListOptions, user/rbac repo+handler+service, list query parsing.
- **API**: `GET /users`, `GET /applications` accept `q`.
- **Frontend**: `UsersView.vue`, `ApplicationsView.vue`.
- **Docs**: `docs/api/openapi.yaml`.
