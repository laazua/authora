# Design

## Context

See `proposal.md`. Backend CI runs `go test ./...` without a database, so repo integration tests skip on missing `TEST_DATABASE_DSN`. Frontend CI runs build only.

## Goals / Non-Goals

**Goals:**
- Execute existing repo integration tests in CI.
- Execute existing frontend vitest tests in CI.

**Non-Goals:**
- New product tests/features.
- Changing test behavior.

## Decisions

### 1) Postgres service in backend job
- **Decision:** Add a `postgres` service container and pass `TEST_DATABASE_DSN` to `go test ./...`.
- **Rationale:** Reuses existing integration test contract (`TEST_DATABASE_DSN`).

### 2) Apply SQL migrations before tests
- **Decision:** Apply `backend/migrations/*up.sql` in order with `psql` before tests.
- **Rationale:** No migrate command exists; SQL migrations are the source of truth.

### 3) Frontend vitest step
- **Decision:** Add `pnpm exec vitest run` step.
- **Rationale:** No `test` script in package.json; minimal change.

## Risks / Trade-offs

- [Migration ordering] Use sorted `*up.sql` glob. -> Matches existing numbered filenames.
- [CI time] Adds Postgres startup + tests. -> Small.

## Migration Plan

1. Update CI workflow.
2. Verify workflow YAML is valid and commands are correct locally where possible.

## Open Questions

- None.
