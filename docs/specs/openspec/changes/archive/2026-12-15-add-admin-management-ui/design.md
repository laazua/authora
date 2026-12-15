# Design

## Context

See `proposal.md` for motivation. The frontend (Vue 3 + TS + Vite + Pinia + Router + Axios) has an M1 auth shell (`admin-frontend-auth`): login/bootstrap/refresh, login-guarded routes, and a home view showing user/permissions. Backend already exposes management APIs for users and RBAC entities, protected by `authora/user/manage` and `authora/rbac/manage`.

## Goals / Non-Goals

**Goals:**
- Deliver M2-full admin management console (users + RBAC entities) with Element Plus.
- Add P1 permission-aware navigation and route guarding based on fetched `me/permissions`.
- Keep frontend changes scoped; no backend/API contract changes.

**Non-Goals:**
- User create/delete/password reset, audit UI, org/tenant, complex search.
- New backend endpoints, new permission model, or server-side UI config.

## Decisions

### 1) UI baseline: Element Plus
- **Decision:** Add `element-plus` and use its table/form/dialog/menu components.
- **Rationale:** M2-full is form/table heavy; baseline already lists Element Plus.
- **Alternative:** Plain HTML (more code, inconsistent UX).

### 2) Route and layout structure
- **Decision:** One authenticated layout (`/`) with child routes: home, users, actions, applications, application detail (tabs: resources/roles/permissions). Routes carry `meta.requiresAuth` and optional `meta.permission` (`{resource, action}`).
- **Rationale:** Matches app-scoped backend model; keeps nav simple.
- **Alternative:** Flat routes per entity (loses app context).

### 3) Permission gating (P1)
- **Decision:** Add a small `hasPermission(resource,action)` helper over auth store permissions. Router guard blocks missing permission (redirect to home with denied state / show access-denied view). Menu renders only permitted entries.
- **Rationale:** Reuses existing `/authz/me/permissions?app_code=authora`; backend remains enforcement boundary.
- **Alternative:** Menu-only hiding (P2, rejected).

### 4) API modules
- **Decision:** Add thin typed API modules (`users`, `rbac`) using existing `apiClient` envelope pattern.
- **Rationale:** Keeps views small and consistent with existing `api/auth.ts`.
- **Alternative:** Inline calls in views (duplication).

### 5) Data loading / mutations
- **Decision:** Views load on mount and refresh after mutations; show loading/error/empty states. Use simple limit/offset defaults (no complex pager UI).
- **Rationale:** Smallest complete behavior.
- **Alternative:** Global entity stores/cache (unneeded now).

## Risks / Trade-offs

- [Large UI surface] many screens increase regression risk → keep each view thin, reuse API patterns, verify build/tests.
- [Permission mismatch] frontend gating can drift from backend → backend 403 remains authoritative; show API errors.
- [No user create/reset] admin flow depends on bootstrap/existing users → explicit non-goal.

## Migration Plan

1. Install Element Plus and register it in app entry.
2. Add API modules, permission helper, layout/routes/views.
3. No backend migration.

## Open Questions

- None.
