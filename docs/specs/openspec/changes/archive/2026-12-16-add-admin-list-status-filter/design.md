# Design

## Context

See `proposal.md`. Lists support q but not status.

## Goals / Non-Goals

**Goals:**
- Add optional status filter for users and applications.

**Non-Goals:**
- Status filters for other entities.

## Decisions

### 1) Extend ListOptions with Status
- **Decision:** Add `Status string` to ListOptions; handlers validate allowed values.
- **Rationale:** Minimal and consistent.

### 2) Validate status
- **Decision:** Empty means no filter; invalid value returns 400.
- **Rationale:** Avoid silent wrong filters.

## Risks / Trade-offs

- [Enum validation] Kept local to each handler.

## Migration Plan

1. Backend + OpenAPI.
2. Frontend.
3. Verify.

## Open Questions

- None.
