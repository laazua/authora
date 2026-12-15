# Proposal

## Why

Authora has no authentication capability, so the platform cannot establish a trusted subject context. This blocks RBAC, protected APIs, and any audited user action. The authentication baseline must be defined before authorization and application-access features are implemented.

## What Changes

- Introduce a minimal platform user identity model for Authora-managed users (username-based, admin-created).
- Add credential-based login, token refresh, logout, and current-subject (`me`) flows for the platform's own API.
- Introduce opaque access/refresh token issuance, server-side verification, rotation, and revocation.
- Add authentication middleware that establishes a trusted subject context for protected endpoints.
- Add baseline audit events for authentication outcomes and session revocation.
- Add database migration, OpenAPI contract updates, and automated tests for success and denial scenarios.

## Capabilities

### New Capabilities
- `user-authentication`: Platform user credential authentication, session/token lifecycle (issue, refresh, revoke), and trusted subject context for Authora's own APIs.

### Modified Capabilities
- None.

## Impact

- **Backend**: `backend/internal/domain`, `service`, `repository`, `handler`, `middleware`, `server`, `config`, and infrastructure wiring; password hashing and token handling.
- **Database**: PostgreSQL migrations for users and authentication session/token records (hashed token storage, revocation/expiry fields, constraints/indexes).
- **API**: New `/api/v1/auth/*` endpoints (`login`, `refresh`, `logout`, `me`) with explicit 401/403 behavior; OpenAPI update required.
- **Frontend**: Future integration point for login/session handling via Axios client; no SSO/app-ticket integration in this change.
- **Security/Audit**: No plaintext passwords/tokens in logs or responses; rate limiting and audit events for auth actions.
- **Out of scope**: SSO/OIDC/SAML, external app ticketing, self-registration, password reset, MFA, organization/tenant model, RBAC authorization decisions.
