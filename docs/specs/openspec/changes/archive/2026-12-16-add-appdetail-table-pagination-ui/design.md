# Design

## Context

See `proposal.md`. Table data and selector/label data are currently coupled.

## Goals / Non-Goals

**Goals:**
- Paginate resources/roles/permissions tables without breaking selectors.

**Non-Goals:**
- Backend changes, total count.

## Decisions

### 1) Separate table and option data
- **Decision:** Keep paged table refs for display; load separate option refs (limit 100) for selects/labels.
- **Rationale:** Smallest safe refactor.

## Risks / Trade-offs

- [Option cap] selectors still use limit 100 reference data.

## Migration Plan

1. Refactor ApplicationDetailView.
2. Build/test.

## Open Questions

- None.
