# Design

## Context

See `proposal.md`. The admin console uses Element Plus defaults with minimal layout/styling.

## Goals / Non-Goals

**Goals:**
- Make existing features visibly clearer without changing behavior.
- Keep implementation small and dependency-free.

**Non-Goals:**
- New backend APIs, data aggregation dashboard, or new business features.
- New icon/design dependencies.

## Decisions

### 1) No new dependencies
- **Decision:** Use existing Element Plus components/styles only.
- **Rationale:** Smallest safe change.

### 2) Shared visual patterns, local to views
- **Decision:** Apply consistent page header/toolbar/table/pagination/status-tag patterns across views (simple CSS/classes in views or AppLayout).
- **Rationale:** Visible consistency without introducing a component system.

### 3) Status tags
- **Decision:** Render active/disabled/revoked with `el-tag` types.
- **Rationale:** Fast visual scan.

## Risks / Trade-offs

- [Style drift] Small duplicated CSS across views. -> Acceptable for current size.
- [Subjective taste] Keep neutral/default Element Plus look.

## Migration Plan

1. Update layout shell.
2. Update list/detail views.
3. Build and manually smoke-check.

## Open Questions

- None.
