# Design

## Context

See `proposal.md` for motivation. The `rbac-authorization` spec (main) defines M1 entities and default-deny decisions. Current implementation (`backend/internal/handler/rbac_handler.go`, `repository/rbac_repository.go`, `server/server.go`) exposes only create/bind/assign + `POST /api/v1/authz/check`, all behind `authn + authora/rbac/manage`.

Constraints: server-side enforcement/default deny, no tenant scope, PostgreSQL fact source, no ABAC, keep stable codes as identifiers.

## Goals / Non-Goals

**Goals:**
- Complete RBAC management surface (read + controlled lifecycle + revoke/delete-permission).
- Make idempotency/conflict semantics explicit and testable.
- Preserve existing security model and existing routes.

**Non-Goals:**
- Permission model split (read vs manage), code rename, bulk APIs, tenant/org/menu, permission status field.

## Decisions

### 1) Lifecycle by entity type
- **Decision:** App/Resource/Action/Role get `disable/enable` (status toggle) and `update(name)`; no hard delete. Permission gets hard `delete` but only when unbound. Bindings/assignments get `revoke` (hard delete of relation).
- **Rationale:** Status entities already drive decision deny; soft-disable is reversible and FK-safe. Bindings are relation rows where revoke is the natural delete.
- **Alternative:** Hard delete for all entities — rejected due to FK cascades/audit loss.

### 2) Idempotency/conflict semantics
- **Decision:** create duplicate -> 409. bind/assign duplicate -> 200 idempotent success. revoke/unbind missing -> 204. disable/enable repeated -> 200 idempotent success. missing/cross-app target -> 404.
- **Rationale:** Retries safe for operations clients may repeat; create keeps 409 to surface identity conflicts.
- **Alternative:** Keep 409 for duplicate bind/assign — rejected (worse retry ergonomics; request asked for explicit idempotency).

### 3) API shape
- **Decision:** Add REST routes listed in proposal (GET list/get, PATCH name, POST disable/enable, DELETE revoke/delete). List uses `limit/offset` with sane defaults/max.
- **Rationale:** Explicit POST for state transitions avoids ambiguous PATCH status; keeps existing POST create/bind/assign routes.
- **Alternative:** PATCH status — rejected (less explicit, easier to misuse).

### 4) Permission and audit
- **Decision:** Reuse `authora/rbac/manage` for all new management endpoints. Record audit events for update/disable/enable/delete/revoke (and keep existing create/bind/assign).
- **Rationale:** Minimal change; satisfies audit requirement.
- **Alternative:** Split read/manage permissions — deferred (needs seed/migration of existing grants).

## Risks / Trade-offs

- [Behavior relax] duplicate bind/assign becomes 200 instead of 409 → document in spec/OpenAPI and update tests.
- [Permission delete blocked] bound permission returns 409 → client must unbind first; safer than cascade.
- [No pagination cursor] limit/offset is simple but not stable under heavy writes → acceptable for admin scale.

## Migration Plan

1. No schema migration required (existing status columns/tables suffice). Add index only if list query needs it.
2. Deploy code + OpenAPI.
3. Rollback: revert code; no data migration.

## Open Questions

- None blocking (all resolved in explore).
