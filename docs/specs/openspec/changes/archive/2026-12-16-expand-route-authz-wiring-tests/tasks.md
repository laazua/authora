# Tasks

## 1. Router wiring tests

- [x] 1.1 Add router tests for representative auth-only (`/api/v1/auth/me`), user/manage (`/api/v1/users`), and rbac/manage (`/api/v1/applications`) endpoints (401/403/200 as applicable); verify `go test ./internal/server/...` passes.

## Workflow follow-up

- Archive the change after implementation and verification are complete.
- Standing rule (user request): future code implementations must include corresponding tests.
