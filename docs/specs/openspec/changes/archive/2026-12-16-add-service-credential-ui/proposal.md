# Proposal

## Why

Service credentials can be managed by API but administrators have no UI to create, rotate, or revoke them. This makes application onboarding dependent on manual API calls.

## What Changes

- Add a "服务凭证" tab to the application detail page for listing/creating/disabling/revoking/rotating credentials.
- Show `client_secret` only once in a result dialog after create/rotate with copy and warning.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Add service credential management UI within application detail.

## Impact

- **Frontend**: application detail view, rbac/api types for credentials.
- **Backend/API**: No changes.
- **Security**: secret shown once in UI; no secret persistence in frontend state beyond dialog.
