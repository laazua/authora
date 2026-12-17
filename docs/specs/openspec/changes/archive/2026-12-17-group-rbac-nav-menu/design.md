# Design

## Context

AppLayout currently renders a flat menu. Applications/Actions are RBAC-managed routes; resources/roles/permissions are inside ApplicationDetail.

## Goals / Non-Goals

**Goals:** Make RBAC entry obvious via menu grouping.
**Non-Goals:** New pages/routes, backend changes, permission model changes.

## Decisions

### 1) Submenu grouping
- **Decision:** Use an Element Plus submenu "权限管理" containing existing Applications/Actions menu items.
- **Rationale:** Minimal change, no new routes.

### 2) Keep detail flow
- **Decision:** Keep ApplicationDetail under application route and existing tabs.
- **Rationale:** Avoid scope creep.

## Risks / Trade-offs

- [Slightly deeper click path] One extra level for RBAC items. -> Acceptable for clarity.

## Migration Plan

1. Update AppLayout menu.
2. Verify build.
