# Proposal

## Why

The frontend is a scaffold with no authentication flow, so users cannot sign in or use protected backend capabilities from the UI.

## What Changes

- Add a minimal admin frontend auth shell: login page, authenticated layout, logout, and session bootstrap.
- Add token/session handling (access token in memory, refresh token persisted) with refresh-on-boot and one retry on unauthorized responses.
- Add route guarding for authenticated pages and display current user plus effective Authora permissions.

## Capabilities

### New Capabilities

- `admin-frontend-auth`: Frontend authentication session, guarded navigation, and current-user/permission context display for the Authora admin UI.

### Modified Capabilities

- None.

## Impact

- **Frontend**: router guards, auth store, API client interceptors, login/home views, basic layout.
- **Backend API usage**: consumes existing `/auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/me`, `/authz/me/permissions`.
- **Security**: no access token persistence; refresh token stored client-side; unauthorized sessions return to login.
- **Out of scope**: RBAC/user CRUD pages, fine-grained route permission mapping, SSO.
