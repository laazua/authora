# Design

## Context

See `proposal.md`. AuditLogsView already tracks `limit/offset` and calls the API with them.

## Goals / Non-Goals

**Goals:**
- Add prev/next and page-size controls.

**Non-Goals:**
- Total count, backend changes, other list pages.

## Decisions

### 1) Offset-based prev/next
- **Decision:** Use existing offset/limit; disable next when result count < limit.
- **Rationale:** No API change needed.

## Risks / Trade-offs

- [No total count] UI cannot show total pages → acceptable for S1.

## Migration Plan

1. Update AuditLogsView.
2. Build/test.

## Open Questions

- None.
