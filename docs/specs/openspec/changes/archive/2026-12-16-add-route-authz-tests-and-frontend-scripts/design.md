# Design

## Context

See `proposal.md`. Router wiring lives in `server` package; CI currently runs `pnpm exec vitest run`.

## Goals / Non-Goals

**Goals:**
- Prove auth/authz middleware is wired on protected routes.
- Standardize frontend test script.

**Non-Goals:**
- Full end-to-end HTTP+DB coverage.
- Behavior changes.

## Decisions

### 1) Router-level tests with fakes
- **Decision:** Build router with fake services/repos and assert 401/403/200 for representative routes.
- **Rationale:** Covers wiring without DB.

### 2) Minimal frontend script
- **Decision:** Add `"test": "vitest run"` and update CI to `pnpm run test`.
- **Rationale:** Consistent local/CI command.

## Risks / Trade-offs

- [Fake wiring effort] Keep to a few representative routes. -> Enough to catch missing middleware.

## Migration Plan

1. Add tests/scripts.
2. Run `go test ./...`, `pnpm run test`.

## Open Questions

- None.
