# Design

## Context

See `proposal.md`. Backend/API already support `occurred_from`/`occurred_to`.

## Goals / Non-Goals

**Goals:**
- Expose time-range filtering in AuditLogsView.

**Non-Goals:**
- Backend/API changes, export.

## Decisions

### 1) Use date-time picker bound to ISO strings
- **Decision:** Use Element Plus date-time range picker and pass ISO values as `occurred_from`/`occurred_to`.
- **Rationale:** Matches existing API contract; minimal UI.

## Risks / Trade-offs

- [Timezone/format] Values are sent as ISO strings; relies on picker output.

## Migration Plan

1. Update AuditLogsView.
2. Build/test.

## Open Questions

- None.
