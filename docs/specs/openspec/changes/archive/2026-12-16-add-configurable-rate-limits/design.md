# Design

## Context

See `proposal.md`. Limits are hardcoded in `cmd/server/main.go`; config is env-based.

## Goals / Non-Goals

**Goals:**
- Make login/refresh/introspect per-minute limits configurable via env with current defaults.

**Non-Goals:**
- Configurable window, Redis/distributed limiter, per-client_id limiting.

## Decisions

### 1) Env vars with safe defaults
- **Decision:** Add `RATE_LIMIT_LOGIN_PER_MIN`, `RATE_LIMIT_REFRESH_PER_MIN`, `RATE_LIMIT_INTROSPECT_PER_MIN` parsed as positive ints; invalid/missing uses defaults (10/30/60).
- **Rationale:** Matches existing config style; no behavior change by default.

## Risks / Trade-offs

- [Misconfiguration] very low/high values can block or weaken protection → invalid values fall back to defaults.

## Migration Plan

1. Add config fields/parsing.
2. Wire main.go.
3. Update docs/tests.

## Open Questions

- None.
