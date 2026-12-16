# Tasks

## 1. Credential data model and management

- [x] 1.1 Add migration and domain/repository for application credentials (client_id, secret hash, status, timestamps, one-time secret generation support); add tests for create/list/disable/revoke/rotate repository behavior and verify `go test ./...` passes.
- [x] 1.2 Add service/handler/routes for credential management under `authora/rbac/manage` (`POST/GET /applications/{appId}/credentials`, disable/revoke/rotate actions) with audit; add tests covering create-once-secret, list-no-secret, forbidden, and rotate invalidates old secret; verify `go test ./...` passes.

## 2. Token introspection

- [x] 2.1 Add introspection service/handler (`POST /api/v1/auth/introspect`) with HTTP Basic service credential auth, JSON `{token}` request, active/inactive response, and audit on auth failures; add tests covering active token, inactive token, bad credential, and bad request; verify `go test ./...` passes.

## 3. Contract and docs

- [x] 3.1 Update OpenAPI and `docs/integration.md` for credential management and introspection (including error semantics and one-time secret note); verify documented paths match `docs/api/openapi.yaml`.
- [x] 3.2 Update `docs/specs/openspec/changes/add-service-token-introspection` delta as needed and verify `openspec validate add-service-token-introspection --strict` passes.

## 4. Verification

- [x] 4.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and verify commands pass.
- [x] 4.2 Run `openspec validate add-service-token-introspection --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
