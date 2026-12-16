# Proposal

## Why

Users can only have passwords reset by an administrator, which is operationally awkward and weak for routine credential rotation. Authenticated users need a self-service way to change their own password.

## What Changes

- Add authenticated self-service password change API requiring current password and a new password.
- On success update password hash, revoke all sessions (including current), and record audit event.
- Return 400 for invalid current password to avoid 401 refresh-interceptor behavior.
- Add frontend "修改密码" dialog in the authenticated layout.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `user-authentication`: Add self-service password change requirement and include it in auditable authentication events.
- `admin-frontend-auth`: Add authenticated UI entry for changing the current user's password.

## Impact

- **Backend**: auth handler/service/repo support, route, audit event, tests.
- **API**: `POST /api/v1/auth/change-password` in OpenAPI.
- **Frontend**: layout action/dialog and auth API call.
- **Security**: current password verified; no secrets exposed; sessions revoked after change.
- **Out of scope**: forgot-password flow, forced password change, password complexity beyond min length.
