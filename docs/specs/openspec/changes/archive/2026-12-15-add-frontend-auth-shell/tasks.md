# Tasks

## 1. Auth state and API client

- [x] 1.1 Add auth store (access token memory, refresh token localStorage persistence/clear, session/user/permissions state) and API client token injection/401-refresh-retry logic; verify with focused unit/store logic tests or a scripted check covering refresh retry and session clear on failure.
- [x] 1.2 Add auth API functions for login/refresh/logout/me/permissions using existing backend endpoints; verify requests target configured `VITE_API_BASE_URL` and responses map to store state.

## 2. Routes and views

- [x] 2.1 Add login view and protected app layout/home view showing current user and Authora permissions; verify manual/scripted flow: invalid login shows error, valid login lands on home with user+permissions.
- [x] 2.2 Add router guards for authenticated-only protected routes and login redirect rules plus boot-time session restore; verify reload with valid refresh token stays authenticated and missing/invalid refresh redirects to login.

## 3. Verification

- [x] 3.1 Run frontend checks for changed scope (`pnpm run build` and any added tests) and confirm no backend/API contract changes; verify commands pass.
- [x] 3.2 Run `openspec validate --change add-frontend-auth-shell --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
