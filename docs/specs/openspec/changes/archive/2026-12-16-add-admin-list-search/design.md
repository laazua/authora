# Design

## Context

See `proposal.md`. User/app list endpoints support limit/offset but no keyword filter.

## Goals / Non-Goals

**Goals:**
- Add optional `q` keyword filter for users and applications.
- Keep existing pagination behavior.

**Non-Goals:**
- Search for other entities, full-text search, advanced filters.

## Decisions

### 1) Extend ListOptions with Q
- **Decision:** Add `Q string` to `domain.ListOptions`; handlers read trimmed `q`.
- **Rationale:** Minimal change, consistent with existing list options.

### 2) ILIKE with escaped wildcards
- **Decision:** Match `username`/`display_name` (users) or `code`/`name` (apps) using ILIKE with `%` `_` `\` escaped.
- **Rationale:** Simple and safe enough; no new dependency.

## Risks / Trade-offs

- [No index for ILIKE] Acceptable at current scale; add index later if needed.
- [Empty q] Treated as no filter.

## Migration Plan

1. Update domain/repo/service/handlers.
2. Update OpenAPI and frontend.
3. Run checks.

## Open Questions

- None.
