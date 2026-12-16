# Proposal

## Why

Middleware and handler denial tests exist, but there is no route-level test proving protected routes are wired with auth/authz, and frontend test command is not standardized in package scripts.

## What Changes

- Add server/router integration tests for representative protected routes (401/403/200).
- Add frontend `test` script and use it in CI.
- No product behavior change.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None (test/tooling only; no spec-level behavior change).

## Impact

- **Backend tests**: `backend/internal/server/*_test.go`.
- **Frontend/CI**: `frontend/package.json`, `.github/workflows/ci.yml`.
- **No API/DB/runtime product changes**.
