# Tasks

## 1. Permission query path

- [x] 1.1 Add repository/service method to list effective `(resource_code, action_code)` for a subject and `app_code` (active chain only); verify integration/unit tests cover grants returned, disabled/missing chain excluded, and unknown app returns empty.
- [x] 1.2 Add `GET /api/v1/authz/me/permissions?app_code=...` handler/route (authenticated, self-only) with 400 for missing app_code and 200 empty list for missing/disabled/no-grant cases; verify handler/API tests cover 401, 400, empty result, and populated result.

## 2. Contract and verification

- [x] 2.1 Update `docs/api/openapi.yaml` for the new endpoint and response schema; verify OpenAPI matches route and responses.
- [x] 2.2 Run project checks for changed scope (`gofmt`, `go vet`, `go test ./...`, `go build ./...`) and `openspec validate --change add-authz-me-permissions --strict`; verify all commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
