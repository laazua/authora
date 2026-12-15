# Tasks

## 1. Data model and migration

- [x] 1.1 Add PostgreSQL migration for `applications`, `resources`, `actions`, `permissions`, `roles`, `role_permissions`, and `user_role_assignments` with required FKs/unique constraints/indexes; verify migration applies on a clean database.
- [x] 1.2 Add domain models and repository interfaces/implementations for RBAC entities and assignments; verify integration tests cover create/find, uniqueness/conflict, and cross-application binding rejection.

## 2. Authorization decision service

- [x] 2.1 Implement RBAC decision service for `subject + app_code + resource_code + action_code` (default deny, disabled/missing objects denied); verify unit tests cover allow, no-grant deny, missing object deny, and cross-application isolation.
- [x] 2.2 Implement authorization middleware/guard that uses the decision service and returns 401/403 correctly; verify tests cover unauthenticated, authenticated-but-forbidden, and allowed cases.

## 3. Management API and bootstrap

- [x] 3.1 Implement RBAC management handlers/endpoints for applications/resources/actions/permissions/roles/bindings/assignments, protected by authn+RBAC; verify API tests cover authorized admin success and authenticated non-admin 403.
- [x] 3.2 Implement `POST /api/v1/authz/check` endpoint returning allow/deny for the current subject; verify API tests cover allow and deny responses without leaking secrets.
- [x] 3.3 Extend bootstrap command to seed system `authora` app/resources/actions/permissions/role and assign an initial admin user; verify command is idempotent for seed and documented.

## 4. Audit and docs

- [x] 4.1 Record audit events for RBAC management changes (create/update/delete/bind/assign/revoke) with actor/target/outcome/time; verify tests assert audit records are written.
- [x] 4.2 Update OpenAPI for RBAC endpoints/schemas/errors and document system permission codes/bootstrap usage; verify OpenAPI matches handler behavior and docs are present.

## 5. Integration verification

- [x] 5.1 Run end-to-end verification (bootstrap admin -> create app/resource/action/permission/role -> assign -> authz/check allow/deny -> non-admin 403) against a test database; verify scenarios pass.
- [x] 5.2 Run project checks for changed scope (`gofmt`, `go vet`, `go test ./...`, `go build ./...`, migration check) and `openspec validate --change add-rbac-core --strict`; verify all commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
