# Proposal

## Why

Router wiring tests only cover audit routes; other protected route groups lack 401/403/200 wiring proof.

## What Changes

- Extend server router tests to cover representative routes for auth-only, user/manage, and rbac/manage groups.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- None (test-only).

## Impact

- **Backend tests**: `backend/internal/server/server_test.go`
- No product behavior changes.
