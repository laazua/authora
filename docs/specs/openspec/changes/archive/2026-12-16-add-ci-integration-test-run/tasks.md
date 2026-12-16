# Tasks

## 1. CI workflow

- [x] 1.1 Update backend CI job to provision Postgres, apply `backend/migrations/*up.sql` in order, set `TEST_DATABASE_DSN`, and run `go test ./...`.
- [x] 1.2 Update frontend CI job to run `pnpm exec vitest run`.

## 2. Verification

- [x] 2.1 Verify workflow file is valid YAML and `openspec validate add-ci-integration-test-run --strict` passes.

## Workflow follow-up

- Archive the change after implementation, review, and verification are complete.
- Verify the archived change state.
- Standing rule (user request): future code implementations must include corresponding tests.
