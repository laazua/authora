# Proposal

## Why

The RBAC core (`add-rbac-core`) only exposes create/bind/assign plus an authorization check. Administrators cannot list, inspect, update, disable, or revoke RBAC objects through the API, which blocks real management and makes mistaken grants hard to correct safely.

## What Changes

- Add management-read endpoints (list/get) for applications, resources, actions, permissions, roles, role-permission bindings, and user-role assignments.
- Add safe lifecycle operations: update (`name` only) and disable/enable for status-bearing entities (application, resource, action, role); delete for permissions; revoke/unbind for role-permission and user-role bindings.
- Define idempotency/conflict semantics: create duplicate remains conflict; bind/assign duplicate succeeds idempotently; revoke/unbind of a missing binding succeeds idempotently; disable/enable repeated state succeeds idempotently; missing/cross-application targets return not found.
- Keep all RBAC management endpoints protected by authentication and `authora/rbac/manage` permission; keep default-deny authorization behavior unchanged.
- Update OpenAPI, audit coverage, and tests for the expanded management surface.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `rbac-authorization`: Extend RBAC management requirements to cover list/get/update/disable/enable/delete/revoke operations and explicit idempotency/conflict semantics, while preserving default-deny and authz protection.

## Impact

- **Backend**: `handler`, `service`, `repository`, `domain` interfaces for RBAC query/update/state/revoke operations; router wiring.
- **API**: New `/api/v1` RBAC management endpoints (GET/PATCH/POST disable-enable/DELETE) under existing authn+RBAC guard; OpenAPI update.
- **Database**: No new tables expected (status fields already exist for app/resource/action/role); may add indexes only if needed by list queries.
- **Security/Audit**: Preserve default deny; audit update/disable/enable/delete/revoke actions; no secret leakage.
- **Out of scope**: tenant/org scope, menu/module, permission-model split (read/manage), code rename, permission disable field, bulk operations.
