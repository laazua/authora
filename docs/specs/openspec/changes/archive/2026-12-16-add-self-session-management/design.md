# Design

## Context

See `proposal.md`. Authora already has session creation/revocation primitives (`user_sessions`, `user_session_tokens`, `RevokeSessionByID`, `RevokeAllSessionsByUserID`) but no self-service list/revoke API or UI. Session records store no IP/UA metadata.

## Goals / Non-Goals

**Goals:**
- Let an authenticated user list and revoke their own active sessions.
- Reuse existing session revocation and audit patterns.

**Non-Goals:**
- IP/UA/device metadata, session history, admin management of other users' sessions, push notification.

## Decisions

### 1) Self-only scope (S1)
- **Decision:** Endpoints operate only on the authenticated subject's own sessions; no new RBAC permission.
- **Rationale:** Smallest safe closure; avoids admin-scope complexity.
- **Alternative:** Admin can revoke others' sessions (S3) — deferred.

### 2) API shape
- **Decision:** `GET /api/v1/auth/sessions` (list active own sessions), `DELETE /api/v1/auth/sessions/{sessionId}` (revoke one own session), `POST /api/v1/auth/sessions/revoke-others` (revoke all except current).
- **Rationale:** Maps directly to the three user actions; explicit revoke-others avoids ambiguous bulk delete.
- **Alternative:** DELETE with query flags — less explicit.

### 3) Ownership and error semantics
- **Decision:** Session not found, not active, or not owned returns 404. Revoke-others is idempotent. Revoking current session is allowed (equivalent to logout).
- **Rationale:** Prevents session ID leakage; keeps behavior simple.

### 4) Data and audit
- **Decision:** Add repository query for active sessions by user; add service methods that verify ownership and record audit events (`session.revoked` / `session.revoke_others` style action strings, no secrets). No schema migration.
- **Rationale:** Reuse existing tables and audit pipeline.

### 5) Frontend (U1)
- **Decision:** Add "我的会话" page and nav entry in authenticated layout; use existing auth API client; on revoking current session clear local session and go to login.
- **Rationale:** Completes the user flow with minimal UI.

## Risks / Trade-offs

- [No device metadata] users identify sessions by time/current marker only → acceptable for S1.
- [Current-session revoke via API] duplicates logout semantics → harmless; UI can prefer logout for clarity.

## Migration Plan

1. Repository/service/handler/route + tests.
2. OpenAPI + frontend API/page/nav.
3. No DB migration.

## Open Questions

- None.
