# Proposal

## Why

Login, refresh, and introspection rate limits are hardcoded (10/30/60 per minute). Operators need to tune them per environment without code changes.

## What Changes

- Add env-configurable rate limit values with existing defaults:
  - `RATE_LIMIT_LOGIN_PER_MIN` (default 10)
  - `RATE_LIMIT_REFRESH_PER_MIN` (default 30)
  - `RATE_LIMIT_INTROSPECT_PER_MIN` (default 60)
- Keep fixed 1-minute window and existing in-memory IP limiter behavior.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `service-credentials`: Introspection rate limit remains required; default/operational value is configurable.

## Impact

- **Backend**: config parsing and limiter wiring in `cmd/server/main.go`.
- **Docs**: document env vars/defaults.
- **Behavior**: no change unless env vars are set.
