# Design

## Context

See `proposal.md`. Current integration uses end-user bearer tokens for `/auth/me` and `/authz/check`. There is no application service credential model or token introspection endpoint.

## Goals / Non-Goals

**Goals:**
- Application-bound service credentials with one-time secret display and hashed storage.
- Service-credential-authenticated token introspection endpoint.
- Admin management API and audit.

**Non-Goals:**
- Frontend credential UI, OAuth2/OIDC, permission scopes, IP allowlists, SDK.

## Decisions

### 1) Credential bound to Application (C1)
- **Decision:** Store credentials in a new `application_credentials` table keyed by application.
- **Rationale:** Reuses existing Application boundary.
- **Alternative:** Separate service client model.

### 2) client_id + client_secret, HTTP Basic (K1)
- **Decision:** Generate `client_id` and random secret; return secret once; store Argon2 (or existing password hasher) hash; authenticate introspection via HTTP Basic.
- **Rationale:** Standard and simple; no plaintext secret at rest.
- **Alternative:** single API key.

### 3) Minimal introspection response (E1)
- **Decision:** `POST /api/v1/auth/introspect` with JSON `{token}` returns `{active:false}` or `{active:true,user_id,username,session_id}`.
- **Rationale:** Single responsibility; no permission leakage.
- **Alternative:** include permissions.

### 4) Admin management API only (M1)
- **Decision:** CRUD-lite under `/applications/{appId}/credentials` guarded by `authora/rbac/manage`; no frontend UI.
- **Rationale:** Secure baseline first.

### 5) Error semantics
- **Decision:** Bad/missing service credential => 401. Bad/missing token in request => 400. Inactive user token => 200 active:false.
- **Rationale:** Avoids token oracle details; matches RFC7662 shape.

## Risks / Trade-offs

- [Secret exposure window] secret shown once in create/rotate response → only over TLS; never logged/stored.
- [No scopes] any valid app credential can introspect any user token → acceptable for trusted backend v1; scopes can be added later.
- [Migration] adds table → standard migration.

## Migration Plan

1. Add migration for `application_credentials`.
2. Implement repository/service/handler/routes/tests.
3. Update OpenAPI and integration docs.

## Open Questions

- None.
