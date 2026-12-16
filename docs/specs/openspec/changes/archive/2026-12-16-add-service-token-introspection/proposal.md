# Proposal

## Why

Business backends can currently validate user access tokens only by calling Authora with the user's own bearer token. There is no service-credential-based introspection path, which limits server-to-server integration patterns and was explicitly deferred by the integration contract.

## What Changes

- Add application-bound service credentials (`client_id` + `client_secret`, secret shown once, hash stored) with admin management API (create/list/disable/revoke/rotate) protected by `authora/rbac/manage`.
- Add `POST /api/v1/auth/introspect` authenticated by service credential (HTTP Basic) to validate user access tokens and return minimal subject state.
- Update integration contract/docs/OpenAPI to include introspection as a supported integration surface.
- Add DB migration for service credentials.

## Capabilities

### New Capabilities

- `service-credentials`: Application-bound service credential lifecycle and credential-authenticated token introspection.

### Modified Capabilities

- `app-integration`: Extend supported integration surface to include service-credential-authenticated token introspection.

## Impact

- **Backend**: migration, domain/repository/service/handler for credentials and introspection, tests.
- **API**: credential management endpoints and `POST /api/v1/auth/introspect` in OpenAPI.
- **Docs**: `docs/integration.md` updated for introspection flow.
- **Security**: secrets hashed, shown once, auditable lifecycle; introspect does not leak token/permission details.
