# Design

## Context

See `proposal.md`. Backend auth/RBAC APIs already exist (`/auth/login|refresh|logout|me`, `/authz/me/permissions`). Frontend is a Vite/Vue3/Pinia/Router/Axios scaffold with one `HomeView` and no auth.

## Goals / Non-Goals

**Goals:**
- Minimal usable admin auth shell (M1) with T1 session strategy and G1 permission display.
- Clear separation: auth store owns session state; API client handles token attachment/refresh retry.

**Non-Goals:**
- RBAC/user CRUD pages, fine-grained permission route mapping, SSO, remember-me UX beyond refresh token.

## Decisions

### 1) Session storage (T1)
- **Decision:** Access token in Pinia memory; refresh token in `localStorage`; user/permissions in memory.
- **Rationale:** Avoids persisting access token; supports reload recovery.
- **Alternative:** Store both tokens in localStorage (simpler, larger exposure).

### 2) Bootstrap and refresh
- **Decision:** On app start, if refresh token exists attempt refresh then load `/me` and permissions; on 401, refresh once and retry original request; on failure clear session and route to login.
- **Rationale:** Single recovery path.
- **Alternative:** No boot refresh (forces relogin on reload).

### 3) Route guard (G1)
- **Decision:** Guard checks authenticated state only. Protected routes live under an authenticated layout; `/login` is public.
- **Rationale:** Smallest M1 slice.

### 4) Permissions display
- **Decision:** Fetch `/authz/me/permissions?app_code=authora` after authentication and show resource/action list.
- **Rationale:** Uses existing backend contract.

## Risks / Trade-offs

- [XSS exposure] refresh token in localStorage → keep dependencies minimal, follow baseline security rules.
- [Concurrent 401s] multiple refresh attempts → guard with single in-flight refresh promise.
- [No permission gating] UI shows all M1 layout regardless of permissions → acceptable for M1.

## Migration Plan

1. Add frontend code and env usage (`VITE_API_BASE_URL`).
2. No backend changes.

## Open Questions

- None.
