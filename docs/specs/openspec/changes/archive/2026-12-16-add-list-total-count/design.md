# Design

## Context

See `proposal.md`. List endpoints return arrays with no total.

## Goals / Non-Goals

**Goals:**
- Add `meta.total` for paginated list endpoints.
- Show total in admin UI.

**Non-Goals:**
- Cursor pagination, changing `data` shape.

## Decisions

### 1) Backward-compatible meta
- **Decision:** Keep `data` as array; add optional `meta.total`.
- **Rationale:** No break for existing consumers.

### 2) Count with same filters
- **Decision:** Compute count using same filters as list query.
- **Rationale:** Correct totals.

## Risks / Trade-offs

- [Extra count query] Acceptable for admin scale.
- [Many endpoints] Mechanical changes.

## Migration Plan

1. Backend response+counts.
2. OpenAPI.
3. Frontend.
4. Verify.

## Open Questions

- None.
