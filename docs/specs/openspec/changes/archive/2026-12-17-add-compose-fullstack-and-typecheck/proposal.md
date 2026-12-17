# Proposal

## Why

Local full-stack startup requires manual wiring, and frontend lacks a dedicated typecheck script.

## What Changes

- Add backend/frontend Dockerfiles and optional `full` profile services in docker-compose for one-command local full stack.
- Add Make targets and README quick-start notes.
- Add frontend `typecheck` script.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- None (tooling/docs only).

## Impact

- **Deploy/Docs**: `deploy/docker-compose.yml`, `Makefile`, `README.md`, Dockerfiles.
- **Frontend**: `frontend/package.json`.
