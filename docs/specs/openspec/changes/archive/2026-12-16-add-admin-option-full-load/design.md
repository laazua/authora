# Design

## Context

See `proposal.md`. Selectors/reference loads use fixed `limit=100`.

## Goals / Non-Goals

**Goals:**
- Remove fixed 100-item truncation for selector/reference data.
- Keep selects usable (filterable).

**Non-Goals:**
- Backend search endpoints, API/contract changes, N+1 refactor.

## Decisions

### 1) Fetch all pages on the client
- **Decision:** Loop with existing `limit/offset` until a page returns fewer than `limit` items.
- **Rationale:** No backend change; correct within existing API.

### 2) Keep structure, add filterable
- **Decision:** Keep existing load structure; add `filterable` to selects.
- **Rationale:** Minimal change.

## Risks / Trade-offs

- [Many requests for large datasets] Acceptable for current admin scale; backend search can replace later.

## Migration Plan

1. Update the two views.
2. Build/test.

## Open Questions

- None.
