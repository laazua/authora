# Design

## Context

See `proposal.md`. Backend list APIs already accept `limit/offset` and return arrays.

## Goals / Non-Goals

**Goals:**
- Add prev/next + page size for users, applications, credentials.

**Non-Goals:**
- Total count, backend changes, other lists/drawers.

## Decisions

### 1) Offset-based prev/next
- **Decision:** Use existing offset/limit; disable next when result count < limit.
- **Rationale:** No API change.

## Risks / Trade-offs

- [No total count] no total pages shown.

## Migration Plan

1. Update the three views.
2. Build/test.

## Open Questions

- None.
