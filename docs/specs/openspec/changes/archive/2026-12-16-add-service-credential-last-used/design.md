# Design

## Context

See `proposal.md`. Credentials have no usage timestamp.

## Goals / Non-Goals

**Goals:**
- Record and display `last_used_at` for credentials.

**Non-Goals:**
- Per-call audit events, usage count, IP, write throttling.

## Decisions

### 1) Update on successful authentication
- **Decision:** Set `last_used_at` when `AuthenticateClient` succeeds.
- **Rationale:** Simple and reflects actual credential use.

### 2) Nullable column
- **Decision:** Add nullable `last_used_at`; old/unused credentials show empty.

## Risks / Trade-offs

- [Write per use] updates on each successful auth → acceptable for expected volume.

## Migration Plan

1. Add 000005 migration.
2. Update domain/repo/service/handler/frontend.
3. Update docs/tests.

## Open Questions

- None.
