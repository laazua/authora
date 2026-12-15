# Design

## Context

See `proposal.md`. Backend has user list/get/disable/enable and bootstrap-only creation. Frontend users page supports list/enable/disable/role assignment. No create/reset-password API or UI exists.

## Goals / Non-Goals

**Goals:**
- Admin (`authora/user/manage`) can create users and reset passwords via API and UI.
- Reset revokes all target sessions and is audited; self-reset allowed.

**Non-Goals:**
- Self-service registration/change-password, forced password change, user delete, password complexity beyond minimum length.

## Decisions

### 1) API shape
- **Decision:** `POST /api/v1/users` (body: username, display_name, password) creates active user. `POST /api/v1/users/{userId}/reset-password` (body: password) resets password.
- **Rationale:** Matches existing action-style endpoints (`disable/enable`); clear RBAC boundary.
- **Alternative:** `PATCH /users/{id}` for password (mixes concerns, easy to overexpose).

### 2) Password rules
- **Decision:** Server requires non-empty password with minimum length 8; hash with existing password hasher; never return hash.
- **Rationale:** Minimal safe baseline without inventing complex policy.
- **Alternative:** No minimum (weaker).

### 3) Session revocation on reset
- **Decision:** Reset revokes all sessions for target user (including self) and records audit event (`user.password_reset`).
- **Rationale:** Matches disable security posture; prevents stale sessions after credential change.
- **Alternative:** Keep sessions (rejected).

### 4) Frontend
- **Decision:** Add "新建用户" dialog and per-row "重置密码" action on existing Users view; call new APIs and refresh list.
- **Rationale:** Smallest UI change.

## Risks / Trade-offs

- [Self-reset kicks admin out] → expected; UI shows success then session expires/redirects on next request.
- [No password policy beyond length] → baseline only; can harden later.

## Migration Plan

1. Add backend endpoints/service/repo methods and tests.
2. Update OpenAPI and frontend.
3. No DB migration (users table already exists).

## Open Questions

- None.
