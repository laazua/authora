# Proposal

## Why

The admin frontend can authenticate users but provides no management screens, so administrators cannot manage users or RBAC entities through the UI. M2 needs a complete, permission-gated management console built on existing backend APIs.

## What Changes

- Add Element Plus as the admin UI component baseline for management tables/forms/dialogs.
- Upgrade frontend navigation from a single home view to an authenticated layout with permission-gated menu items and routes.
- Add user management UI: list users, view details, enable/disable, view/assign/revoke user role assignments.
- Add RBAC management UI: manage applications, resources (per app), actions (global), roles (per app), permissions (per app), and role-permission bindings.
- Enforce P1 frontend access control: hide unauthorized entries and block unauthorized routes based on `authora` permissions (`user/manage`, `rbac/manage`).

## Capabilities

### New Capabilities

- `admin-management-console`: Admin UI for managing users and RBAC entities (applications, resources, actions, roles, permissions, bindings, user-role assignments) using existing Authora APIs.

### Modified Capabilities

- `admin-frontend-auth`: Extend authenticated shell from G1 (display-only permissions) to P1 (permission-aware navigation and route guarding) so management routes/menus require the matching Authora permission.

## Impact

- **Frontend**: add Element Plus dependency; new layout/nav, views, API modules, route meta/guards, permission helper; updates to auth store/router.
- **Backend API usage**: consumes existing `/users*`, `/applications*`, `/resources*`, `/actions*`, `/permissions*`, `/roles*` and role/assignment endpoints. No backend code/API contract changes.
- **Security**: frontend route/menu gating is UX only; backend RBAC remains enforcement boundary.
- **Out of scope**: user create/delete/password reset, audit log UI, organization/tenant, complex search, backend changes.
