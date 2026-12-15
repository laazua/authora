# Design

## Context

Authentication (change `add-auth-baseline`, archived) provides a trusted subject context but no authorization model. See `proposal.md` for motivation. Current stack is Go/Gin/GORM/PostgreSQL/Redis with modular monolith layering and OpenAPI.

Constraints:
- Server-side enforcement, default deny, authn/authz separation.
- PostgreSQL is fact source; Redis not sole fact source.
- No tenant/org scope in this change; Application is the scope boundary.
- M1 model and G1 protection model were confirmed in explore.

## Goals / Non-Goals

**Goals:**
- Deliver M1 RBAC entities and a decision path usable by middleware and API.
- Protect RBAC management APIs with authentication + RBAC permission checks.
- Provide bootstrap path for system `authora` app and first admin assignment.

**Non-Goals:**
- Tenant/org hierarchy, menu model, permission cache, ABAC/policy engine.
- External app SSO/ticket integration.
- Role inheritance.

## Decisions

### 1) Data model (M1)
- **Decision:** Tables: `applications`, `resources`, `actions`, `permissions`, `roles`, `role_permissions`, `user_role_assignments`.
- **Rationale:** Normalized boundaries match domain terms and enable auditable decisions.
- **Alternatives:** String permission codes (rejected: weak boundary/governance).

### 2) Scope and uniqueness
- **Decision:** `applications.code` globally unique. `resources(app_id,code)`, `roles(app_id,code)`, `permissions(app_id,resource_id,action_id)`, `role_permissions(role_id,permission_id)`, `user_role_assignments(user_id,role_id)` unique.
- **Rationale:** Prevents ambiguous grants and cross-app mixing.

### 3) Authorization decision
- **Decision:** Decision input is authenticated subject + `app_code` + `resource_code` + `action_code`. Query joins assignment->role->permission->resource/action/application; return allow only on explicit active match, else deny.
- **Rationale:** Single server-side path; default deny.
- **Alternatives:** Client-provided permission list (rejected).

### 4) Management API protection (G1)
- **Decision:** All RBAC management endpoints require Bearer auth and RBAC check against `authora` application permissions (e.g. `rbac/application.manage`, `rbac/role.manage` style codes finalized in implementation/spec detail). No login-only admin path.
- **Rationale:** Preserves default deny and least privilege.
- **Alternatives:** Authenticated-only management (rejected: privilege escalation).

### 5) Bootstrap
- **Decision:** Extend bootstrap command with a mode to seed system `authora` app/resources/actions/permissions/roles and assign admin role to an existing user.
- **Rationale:** Solves chicken-egg without public backdoor.
- **Alternatives:** SQL/manual seed only (rejected as primary path: error-prone).

### 6) API shape
- **Decision:** Versioned REST under `/api/v1`. Resource-oriented CRUD/bind endpoints plus `POST /api/v1/authz/check` for explicit decision checks.
- **Rationale:** Supports middleware reuse and integration verification.

## Risks / Trade-offs

- [Bootstrap complexity] → Keep command idempotent for system seed; document exact command.
- [No cache] → Acceptable for baseline correctness; add cache with invalidation later.
- [No tenant scope] → Future tenant support requires scope migration; tracked as out of scope.
- [Action global dictionary] → Simple now; per-app actions can be added by later change if needed.

## Migration Plan

1. Add migration for RBAC tables + unique/FK/index constraints.
2. Deploy migration, then code.
3. Run bootstrap seed/assignment command for first admin.
4. Rollback: revert app; tables are additive (down-migration only before data reliance).

## Open Questions

- Final resource/action code naming for system `authora` app (must be documented in OpenAPI/bootstrap help).
