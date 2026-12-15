# Proposal

## Why

Authora can only create the first user via bootstrap and cannot reset passwords, which blocks normal admin onboarding and account recovery. Administrators need managed user creation and password reset in both API and UI.

## What Changes

- Add admin-only user creation API (`authora/user/manage`) with unique username, display name, initial password, and active default status.
- Add admin-only password reset API (`authora/user/manage`) that sets a new password and revokes all target user sessions; self-reset is allowed and also revokes current sessions.
- Add admin UI actions on user management page for creating users and resetting passwords.
- Record audit events for user creation and password reset.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `user-management`: Add requirements for admin user creation and admin password reset (with session revocation and audit).
- `admin-management-console`: Add UI requirements for creating users and resetting passwords.

## Impact

- **Backend**: user handler/service/repository, routes, validation, audit events, tests.
- **API**: new endpoints in OpenAPI (`POST /users`, `POST /users/{userId}/reset-password`).
- **Frontend**: Users view actions/dialogs and API calls.
- **Security**: password hashed server-side; reset revokes sessions; no password/hash exposure.
- **Out of scope**: self-service registration/change-password, forced password change, user delete.
