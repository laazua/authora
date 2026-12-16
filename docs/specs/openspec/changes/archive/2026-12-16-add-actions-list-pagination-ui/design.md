# Design

## Context

See `proposal.md`. ActionsView already calls listActions with limit.

## Goals / Non-Goals

**Goals:**
- Add prev/next + page size for actions list.

**Non-Goals:**
- Total count, backend changes.

## Decisions

### 1) Offset-based prev/next
- **Decision:** Use existing offset/limit; disable next when result count < limit.
- **Rationale:** No API change.

## Risks / Trade-offs

- [No total count] no total pages shown.

## Migration Plan

1. Update ActionsView.
2. Build/test.

## Open Questions

- None.
