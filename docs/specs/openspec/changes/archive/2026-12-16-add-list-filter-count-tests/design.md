# Design

## Context

See `proposal.md`. List/search/filter/total-count behavior was added without behavioral tests. Handler tests do not exist yet; repo integration tests and service tests do.

## Goals / Non-Goals

**Goals:**
- Add regression tests for `q`/`status` filtering and `meta.total`/count behavior.
- Cover invalid status handling.

**Non-Goals:**
- New product behavior.
- Full handler test suite.

## Decisions

### 1) Repo integration tests for filter+count
- **Decision:** Add integration tests for user/application list+count with `q` and `status` filters (same DB-backed style as existing repo integration tests).
- **Rationale:** Verifies real SQL conditions and count/list consistency.

### 2) Minimal handler tests for contract edges
- **Decision:** Add handler tests (httptest + fakes) for invalid `status` => 400 and list response containing `meta.total`.
- **Rationale:** Covers API contract without DB.

### 3) Keep scope small
- **Decision:** Focus on recently added behaviors (users/apps filter, total count). Do not backfill unrelated tests.
- **Rationale:** Smallest useful safety net.

## Risks / Trade-offs

- [DB required] Repo integration tests need `TEST_DATABASE_DSN`. -> Same as existing integration tests.
- [No view tests] Frontend views remain untested. -> Accept for now; logic is thin.

## Migration Plan

1. Add tests.
2. Run `go test ./...` (and integration tests when DSN available).
3. Run frontend tests/build unchanged.

## Open Questions

- None.
