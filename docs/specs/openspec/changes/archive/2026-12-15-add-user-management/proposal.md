# Proposal

## Why

Authora can bootstrap users but has no admin API to view or disable them. Operators cannot revoke access for a compromised or departed user through the platform.

## What Changes

- Add authenticated RBAC-protected user management endpoints to list/get users and disable/enable user accounts.
- On disable, set user status to disabled and revoke all active sessions immediately; on enable, restore active status.
- Add `authora/user/manage` system permission and bootstrap seeding/binding for the system admin role.
- Update OpenAPI and tests; no password-hash exposure.

## Capabilities

### New Capabilities

- `user-management`: Admin management of platform user accounts (list/get/disable/enable) with session revocation on disable.

### Modified Capabilities

- None.

## Impact

- **Backend**: user repository/service/handler/router, bootstrap seed extension, session revocation on disable.
- **API**: `GET/POST /api/v1/users...` endpoints protected by `authora/user/manage`.
- **Security**: no password hash in responses; self-disable blocked; disable revokes sessions; audit events.
- **Out of scope**: user creation API, delete, password reset, last-admin protection.
