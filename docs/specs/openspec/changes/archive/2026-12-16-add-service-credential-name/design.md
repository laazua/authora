# Design

## Context

See `proposal.md`. Credentials currently have no human-readable label; create API takes empty body.

## Goals / Non-Goals

**Goals:**
- Add `name` (required) and `description` (optional) to credentials.
- Backward-compatible DB migration.

**Non-Goals:**
- Editing credential metadata after creation, search/filter.

## Decisions

### 1) Nullable DB columns, required name on create
- **Decision:** Add nullable `name`/`description` columns via 000004 migration; API requires `name` on create, accepts optional `description`.
- **Rationale:** Compatible with existing rows; enforces identifiability for new credentials.

### 2) No edit endpoint
- **Decision:** Metadata set at create only.
- **Rationale:** Minimal scope; rotate/create covers most needs.

## Risks / Trade-offs

- [Existing rows] old credentials have null name → UI falls back to `client_id`.

## Migration Plan

1. Add 000004 migration.
2. Update domain/repo/service/handler/tests.
3. Update OpenAPI/docs/frontend.

## Open Questions

- None.
