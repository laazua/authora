# Proposal

## Why

No end-to-end smoke covers the admin console login flow.

## What Changes

- Add Playwright config and one admin smoke test (login -> home -> logout).
- Add CI e2e job running backend + Postgres + Redis + frontend and Playwright smoke.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- None (test/CI only).

## Impact

- **Frontend**: Playwright config/test, devDependency, scripts.
- **CI**: `.github/workflows/ci.yml` e2e job.
