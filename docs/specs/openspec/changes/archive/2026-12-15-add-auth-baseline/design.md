# Design

## Context

The backend has only a health/readiness skeleton (Gin + GORM/Postgres + Redis wiring) and no identity model, credential storage, or auth middleware (see `proposal.md` - Why). This change introduces the first authentication vertical for Authora's own API.

Constraints from project specs/docs:
- Authentication and authorization are separate; server-side enforcement only; default deny.
- PostgreSQL is the fact source; Redis is not the sole fact source for auth state.
- Token/session scheme must be explicitly defined (no implicit JWT/session choice).
- No secrets/tokens/password hashes in logs or responses.
- Changes must include migration, OpenAPI, and allow/deny tests.

## Goals / Non-Goals

**Goals:**
- Establish a trusted server-side subject context for protected `/api/v1` endpoints.
- Implement S1 (opaque access + refresh tokens) with server-side revocation and refresh rotation.
- Provide minimal platform-user login/logout/refresh/me flow with auditable outcomes.
- Keep the design extensible for future RBAC and (separately scoped) app integration.

**Non-Goals:**
- RBAC permission decisions, role/permission models, admin management UI.
- SSO/OIDC/SAML, external application ticket issuance.
- Self-registration, password reset/recovery, MFA, tenant/org model.
- Redis token cache (may be added later with explicit invalidation).

## Decisions

### 1) Auth carrier: opaque access + refresh tokens (S1)
- **Decision:** Issue random opaque access and refresh tokens. Store only token hashes server-side; validate by lookup. Access TTL 15 minutes, refresh TTL 7 days (configurable).
- **Rationale:** Immediate revocation on logout/disable; no signing-key/algorithm surface; fits single-service monolith and PG-as-fact-source rule.
- **Alternatives:** JWT access+refresh (rejected: revocation gap/complexity not justified now); cookie session (rejected for now: SPA/API CSRF/cross-origin considerations; can be revisited).

### 2) Session model and rotation
- **Decision:** One session record per login (multi-device allowed). Each session holds hashes/expiry for current access and refresh tokens, revocation state, and audit timestamps. Refresh rotates both tokens (or refresh+access as a pair) and marks previous refresh unusable. Reuse of a rotated/revoked refresh token revokes the session and records an audit event.
- **Rationale:** Supports logout-current-session, disable-all-sessions, and reuse detection with simple queries.
- **Alternatives:** Store only refresh tokens (rejected: access revocation would depend on short TTL only); stateless access tokens (rejected: conflicts with immediate revocation).

### 3) Password hashing
- **Decision:** Use `argon2id` via a vetted Go implementation for password hashing/verification; parameters recorded in code/config and covered by tests.
- **Rationale:** Modern memory-hard default for password storage.
- **Alternatives:** `bcrypt` (acceptable fallback if dependency/ops constraints appear; same interface).

### 4) API shape and transport
- **Decision:** Expose `/api/v1/auth/login`, `/api/v1/auth/refresh`, `/api/v1/auth/logout`, `/api/v1/auth/me`. Access token via `Authorization: Bearer <token>`; refresh token in JSON request body; never in URL.
- **Rationale:** Clear SPA/API contract; aligns with versioned REST baseline.
- **Alternatives:** Cookie transport (deferred); refresh in header (no material benefit).

### 5) Middleware and context
- **Decision:** Add authentication middleware that resolves Bearer token to a trusted subject context (user id, username, session id). Protected routes require authenticated context; missing/invalid credentials return 401. Authorization middleware remains separate (future RBAC) and returns 403 for authenticated-but-unauthorized cases.
- **Rationale:** Enforces authn/authz separation and default deny.

### 6) Error and anti-enumeration behavior
- **Decision:** Login/refresh failures return a generic authentication error (401) without distinguishing unknown user, bad password, disabled user, or token state. Detailed reason is recorded in audit logs (without secrets).
- **Rationale:** Prevents account/state enumeration.

### 7) Initial user bootstrap
- **Decision:** First platform user is created by an operator bootstrap path (CLI command or dedicated one-off admin bootstrap command run against the configured DB), not by public API/self-registration.
- **Rationale:** Avoids exposing user-creation/public registration before admin/RBAC model exists.
- **Alternatives:** Public create-user endpoint (rejected for this change: needs authz model).

### 8) Rate limiting and audit
- **Decision:** Add minimal rate limiting on login/refresh (implementation may use Redis or in-process limiter; final choice in code, but must not weaken correctness). Record audit events for login success/failure, logout, refresh success, refresh reuse detection, and disable-triggered revocation.
- **Rationale:** Baseline abuse resistance and traceability.

## Risks / Trade-offs

- [Token lookup on every request] → Acceptable for baseline; add Redis cache later only with explicit invalidation on revoke/disable.
- [Refresh concurrency (two requests with same refresh)] → Treat rotation atomically; first valid rotation wins, second sees rotated/revoked token and triggers session revocation/audit (safe default; may be relaxed later with grace window if needed).
- [Bootstrap path too manual] → Acceptable for first slice; replace with admin-managed user API under RBAC change.
- [Argon2 parameter tuning] → Use conservative defaults and test; make parameters configurable.
- [No MFA/password reset] → Explicitly deferred; document in non-goals.

## Migration Plan

1. Add migration creating `users` and `user_sessions` (names finalized in implementation) with unique username, user status, token hash/expiry/revocation fields, and indexes for lookup/revocation.
2. Deploy schema migration before application code that depends on it.
3. Bootstrap initial admin user via operator command.
4. Rollback: revert application deployment; keep additive tables if already used (no destructive rollback). If rollback required before data reliance, drop new tables in a reviewed down-migration.

## Open Questions

- Rate-limit thresholds (defaults can be conservative and configurable; no spec/contract impact).
- Whether to add a short refresh-concurrency grace window (default: no grace window; revisit only if real client behavior requires it).
