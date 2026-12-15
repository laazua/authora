# Design

## Context

See `proposal.md`. Current RBAC exposes `POST /api/v1/authz/check` for point checks (`backend/internal/handler/rbac_handler.go`, `service/rbac_service.go`, `repository/rbac_repository.go`). Main spec is `rbac-authorization`.

## Goals / Non-Goals

**Goals:**
- Provide a self-only, read-only endpoint to list effective permissions for one `app_code`.
- Keep default-deny/no-leak semantics.

**Non-Goals:**
- Query other users, role names, pagination, permission management changes.

## Decisions

### 1) Endpoint shape
- **Decision:** `GET /api/v1/authz/me/permissions?app_code=<code>` under authenticated group (no `rbac/manage` required).
- **Rationale:** Self-service context; aligns with existing `/auth/me` and `/authz/check`.
- **Alternative:** Reuse POST check only — rejected (requires enumeration by caller).

### 2) Response and leakage
- **Decision:** 200 with `{app_code, permissions:[{resource_code,action_code}]}`; missing/disabled app or no grants => empty list; missing `app_code` => 400.
- **Rationale:** No app existence leak; simple for clients.
- **Alternative:** 404 for unknown app — rejected (leaks existence).

### 3) Query
- **Decision:** Repository query joins assignments/roles/apps/role_permissions/permissions/resources/actions with active-status filters, returning distinct resource/action code pairs.
- **Rationale:** Reuses existing data model and active-status rules.

## Risks / Trade-offs

- [Empty list hides typos] unknown app_code returns empty → documented behavior; clients can validate app_code via admin APIs.
- [No pagination] large permission sets could grow → acceptable for per-user-per-app baseline.

## Migration Plan

1. No DB migration.
2. Deploy code + OpenAPI.

## Open Questions

- None.
