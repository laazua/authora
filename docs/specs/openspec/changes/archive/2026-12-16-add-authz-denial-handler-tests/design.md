# Design

## Context

See `proposal.md`. Permission middleware already has 401/403/200 tests; subject-required handlers still lack 401 tests.

## Goals / Non-Goals

**Goals:**
- Cover 401 denial for handlers that require `SubjectFromContext`.

**Non-Goals:**
- New product behavior.
- Full route-wiring integration tests.

## Decisions

### 1) Handler-level 401 tests
- **Decision:** Test handlers directly with gin context missing subject and assert 401.
- **Rationale:** Small, deterministic, matches existing handler test style.

## Risks / Trade-offs

- [Not full stack] Does not prove route wiring. -> Middleware tests already cover wiring contract; route tests can be added later.

## Migration Plan

1. Add tests.
2. Run `go vet ./...` and `go test ./...`.

## Open Questions

- None.
