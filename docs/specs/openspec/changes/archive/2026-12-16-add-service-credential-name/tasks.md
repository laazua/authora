# Tasks

## 1. Backend credential name/description

- [x] 1.1 Add migration `000004_service_credential_name` (nullable `name`, `description`) and update domain/repository for the new fields; update tests; verify `go test ./...` passes.
- [x] 1.2 Update credential create service/handler to require `name` and accept optional `description`; return fields in responses; update tests; verify `go test ./...` passes.

## 2. Contract and frontend

- [x] 2.1 Update OpenAPI and `docs/integration.md` for credential name/description.
- [x] 2.2 Update frontend types/API and credential create dialog/table to collect and display name/description; verify `pnpm run build` and `npx vitest run` pass.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and verify commands pass.
- [x] 3.2 Run `openspec validate add-service-credential-name --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
