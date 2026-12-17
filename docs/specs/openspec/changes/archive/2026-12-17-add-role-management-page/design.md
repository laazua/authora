# Design

## Context

Roles are application-scoped and already managed via existing RBAC APIs and ApplicationDetail.

## Goals / Non-Goals

**Goals:** Provide a direct role-management entry with app context.
**Non-Goals:** New backend APIs, duplicated permission-binding UI.

## Decisions

### 1) App-first page
- **Decision:** Require selecting an application, then show role list/actions for that app.
- **Rationale:** Matches role's application scope.

### 2) Reuse existing APIs
- **Decision:** Use existing application/role list+CRUD endpoints.
- **Rationale:** No backend change.

### 3) Binding link-out
- **Decision:** Provide link to application detail for permission binding.
- **Rationale:** Avoid duplicating complex binding UI.

## Risks / Trade-offs

- [Extra click to bind permissions] Link-out instead of inline binding. -> Keeps scope small.

## Migration Plan

1. Add route/menu/view.
2. Verify build/test.
