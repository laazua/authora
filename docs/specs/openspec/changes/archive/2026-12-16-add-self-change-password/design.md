# Design

## Context

See `proposal.md`. Auth service already supports login/refresh/logout and session revocation. User service already supports admin password reset.

## Goals / Non-Goals

**Goals:**
- Authenticated self-service password change with current-password verification.
- Safe response semantics for frontend interceptor.

**Non-Goals:**
- Forgot password, forced password change, password policy beyond min length 8.

## Decisions

### 1) Endpoint
- **Decision:** `POST /api/v1/auth/change-password` (authenticated) with `{current_password,new_password}`.
- **Rationale:** Self-scoped action belongs under auth; no userId param.
- **Alternative:** `/users/me/password` (also fine, but auth group is consistent).

### 2) Error semantics
- **Decision:** Wrong current password returns 400 `bad_request` (not 401).
- **Rationale:** Frontend treats 401 as expired token and attempts refresh/retry.

### 3) Session revocation
- **Decision:** On success update hash, revoke all user sessions, record `user.password_change` (or auth audit action) audit event.
- **Rationale:** Consistent with reset; removes stale sessions.

### 4) Frontend
- **Decision:** Add "修改密码" action in AppLayout header opening a dialog; on success clear session and route to login.
- **Rationale:** Minimal UI; no new page.

## Risks / Trade-offs

- [Current session revoked] user must re-login → intended.
- [Admin reset vs self change audit action names differ] both recorded; queryable.

## Migration Plan

1. Backend service/handler/route/tests.
2. OpenAPI + frontend API + layout dialog.
3. No DB migration.

## Open Questions

- None.
