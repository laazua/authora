# Tasks

## 1. Backend last-used tracking

- [x] 1.1 Add migration `000005_service_credential_last_used` (nullable `last_used_at`) and update domain/repository; verify `go test ./...` passes.
- [x] 1.2 Update credential auth/service to set `last_used_at` on successful authentication and expose it in responses; update tests; verify `go test ./...` passes.

## 2. Contract and frontend

- [x] 2.1 Update OpenAPI and `docs/integration.md` for `last_used_at`.
- [x] 2.2 Update frontend types and credential table to display last-used time; verify `pnpm run build` and `npx vitest run` pass.

## 3. Verification

- [x] 3.1 Run backend checks (`gofmt` check, `go vet ./...`, `go test ./...`, `go build ./...`) and verify commands pass.
- [x] 3.2 Run `openspec validate add-service-credential-last-used --strict`; verify it passes.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
