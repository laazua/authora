# Proposal

## Why

Authenticated users can only sign out the current session or lose all sessions indirectly (password change/reset/disable). They cannot see their active sessions or revoke other sessions, which makes it hard to recover from a forgotten login on another device.

## What Changes

- Add authenticated self-service session management APIs: list own active sessions, revoke one own session, revoke all other own sessions.
- Record audit events for self-service session revocation actions.
- Add a "My Sessions" page in the authenticated frontend for all logged-in users (no RBAC manage permission required).

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `user-authentication`: Add requirements for authenticated users to list and revoke their own active sessions.
- `admin-frontend-auth`: Add authenticated UI entry/page for viewing and revoking own sessions.

## Impact

- **Backend**: session repository/service/handler/routes, audit actions, tests.
- **API**: `GET /api/v1/auth/sessions`, `DELETE /api/v1/auth/sessions/{sessionId}`, `POST /api/v1/auth/sessions/revoke-others` in OpenAPI.
- **Frontend**: auth API module, route/nav entry, sessions page.
- **Security**: endpoints require authentication; users can only access own sessions; no tokens/secrets exposed.
- **Out of scope**: IP/UA/device metadata, admin revocation of other users' sessions, session history, push notification.
