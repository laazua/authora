# Tasks

## 1. Integration contract spec

- [x] 1.1 Finalize `specs/app-integration/spec.md` for the agreed A/P1/D1 scope (supported surface, server-side check/permissions snapshot boundary, trust boundaries, 401/403/400 semantics) and verify `openspec validate add-app-integration-contract --strict` passes.

## 2. Developer integration guide

- [x] 2.1 Create `docs/integration.md` with the canonical integration sequence, endpoint usage (`/auth/login|refresh|logout|me`, `/authz/check`, `/authz/me/permissions`), error-handling rules, and snapshot/caching boundary; verify documented paths match `docs/api/openapi.yaml`.
- [x] 2.2 Add a short cross-reference to `docs/integration.md` from `docs/architecture.md` integration section and verify the referenced file/path exists.

## 3. Verification

- [x] 3.1 Run `openspec validate add-app-integration-contract --strict` and verify it passes.

## Workflow follow-up

- Archive the change after the spec and guide are reviewed and synced.
- Verify the archived change and main spec state.
