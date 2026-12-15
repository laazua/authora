# Design

## Context

See `proposal.md`. Auth baseline (`user-authentication` spec) already disables login for inactive users and revokes sessions on refresh when disabled. There is no admin user API. System RBAC seed currently grants only `authora/rbac/manage`.

## Goals / Non-Goals

**Goals:**
- Minimal admin user lifecycle: list/get/disable/enable.
- Immediate session revocation on disable.
- Protect with `authora/user/manage`.

**Non-Goals:**
- User create/delete/password reset, last-admin protection, self-service profile.

## Decisions

### 1) Permission
- **Decision:** Add `authora/user/manage` (resource `user`, action `manage`) and bind to system admin role in bootstrap (idempotent).
- **Rationale:** Clear boundary from RBAC management.
- **Alternative:** Reuse `authora/rbac/manage` — rejected (mixed concern).

### 2) Disable semantics
- **Decision:** Disable sets status disabled and calls session revoke-all for the user in same operation flow; returns success; idempotent.
- **Rationale:** Matches auth spec and closes access immediately.
- **Alternative:** Only set status, rely on refresh — rejected (active access tokens would remain until expiry; revoking sessions is stronger).

### 3) Self-disable
- **Decision:** Reject when subject user_id == target id (409).
- **Rationale:** Prevent accidental lockout.

### 4) API shape
- **Decision:** `GET /api/v1/users?limit&offset`, `GET /api/v1/users/:id`, `POST /api/v1/users/:id/disable`, `POST /api/v1/users/:id/enable`.
- **Rationale:** Consistent with existing management style.

## Risks / Trade-offs

- [Immediate revoke] disables active sessions now → intended.
- [No last-admin guard] admin can disable other admins → operator responsibility for now.

## Migration Plan

1. No DB schema migration (users table exists).
2. Deploy code; run bootstrap seed to ensure `user/manage` permission/binding.

## Open Questions

- None.
