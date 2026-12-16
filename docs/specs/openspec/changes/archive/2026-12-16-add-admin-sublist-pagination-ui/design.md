# Design

## Context

See `proposal.md`. Backend list APIs already accept `limit/offset`.

## Goals / Non-Goals

**Goals:**
- Paginate remaining sublists.

**Non-Goals:**
- Total count, backend changes, select-dropdown pagination.

## Decisions

### 1) Offset-based prev/next
- **Decision:** Use existing offset/limit; disable next when result count < limit.
- **Rationale:** No API change.

## Risks / Trade-offs

- [No total count] no total pages shown.

## Migration Plan

1. Update views.
2. Build/test.

## Open Questions

- None.
