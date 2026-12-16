# Proposal

## Why

Repository integration tests and frontend unit tests exist but CI does not execute them (no Postgres/DSN for Go integration tests; no vitest step for frontend).

## What Changes

- Run Go integration tests in CI by provisioning Postgres, applying SQL migrations, and setting `TEST_DATABASE_DSN`.
- Run frontend vitest in CI.
- No product behavior change.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None (CI-only; no spec-level behavior change).

## Impact

- **CI**: `.github/workflows/ci.yml`
- **No API/DB/runtime product changes**.
