# Tasks

## 1. Repository and domain support

- [x] 1.1 Extend RBAC domain/repository interfaces for list/get/update/disable-enable on applications, resources, actions, roles; list/get/delete for permissions (reject delete when bound); list/revoke for role-permission and user-role bindings with idempotent revoke semantics; verify repository integration tests cover found/not-found, cross-app 404, bound-permission conflict, and idempotent revoke.
- [x] 1.2 Implement GORM repository methods including `limit/offset` list queries and status/name updates; verify integration tests pass for list pagination basics and disable/enable state persistence.

## 2. Service and HTTP handlers

- [x] 2.1 Add service/handler logic for read and lifecycle endpoints (list/get/update/disable/enable/delete/revoke) enforcing the agreed semantics (409 duplicate create, idempotent bind/assign duplicate, 204 revoke-missing, 404 missing/cross-app, 409 delete bound permission); verify handler/service tests cover allow/deny paths where applicable and each semantic case.
- [x] 2.2 Wire new routes in server router under existing `authn + authora/rbac/manage` guard and keep existing endpoints unchanged; verify router/API tests cover 401/403/200/204/404/409 for representative endpoints.

## 3. Audit and API contract

- [x] 3.1 Record audit events for update/disable/enable/delete/revoke management actions (actor/target/outcome/time, no secrets); verify tests assert audit records are written for revoke/disable/delete.
- [x] 3.2 Update `docs/api/openapi.yaml` (and README/bootstrap notes only if affected) for new endpoints/schemas/responses; verify OpenAPI paths match implemented routes and semantics.

## 4. Integration verification

- [x] 4.1 Add/extend end-to-end verification (seed admin -> create objects -> list/get/update/disable/enable -> revoke -> delete unbound permission -> bound-permission 409 -> idempotent bind/revoke) against temp PostgreSQL; verify scenarios pass.
- [x] 4.2 Run project checks for changed scope (`gofmt`, `go vet`, `go test ./...`, `go build ./...`) and `openspec validate --change complete-rbac-management --strict`; verify all commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
