# Proposal

## Why

User and application lists can be searched but not filtered by status.

## What Changes

- Add optional `status` filter to `GET /users` and `GET /applications`.
- Add status filter controls to users and applications admin views.
- Update OpenAPI and relevant specs.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `user-management`: List users supports status filtering.
- `admin-management-console`: Users and applications list views support status filtering.

## Impact

- **Backend**: domain ListOptions, user/rbac repo+handlers.
- **API**: `GET /users`, `GET /applications` accept `status`.
- **Frontend**: `UsersView.vue`, `ApplicationsView.vue`.
- **Docs**: `docs/api/openapi.yaml`.
