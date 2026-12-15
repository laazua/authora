# Proposal

## Why

Clients can check a single permission via `authz/check` but cannot discover which permissions the current subject holds in an application. This forces callers to guess or hardcode checks and blocks frontend/consumer integration.

## What Changes

- Add an authenticated endpoint for the current subject to list their effective permissions in an application by `app_code`.
- Return only stable permission identifiers (`resource_code`, `action_code`) for active grants; return an empty list when the app is missing/disabled or no grants apply (no existence leak).
- Update OpenAPI and tests for the new read-only authorization query.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `rbac-authorization`: Add requirement for querying the current subject's effective permissions within an application scope.

## Impact

- **Backend**: RBAC repository/service/handler/router query path for current-subject permissions.
- **API**: New `GET /api/v1/authz/me/permissions?app_code=...` endpoint (auth required).
- **Security**: Self-only query, no secret leakage, no app existence leak.
- **Out of scope**: querying other users' permissions, role details, pagination, admin management APIs.
