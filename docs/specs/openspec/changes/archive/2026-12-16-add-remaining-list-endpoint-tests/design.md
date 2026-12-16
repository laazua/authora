# Design

## Context

See `proposal.md`. Users/apps list+count have integration tests; other list/count endpoints do not.

## Goals / Non-Goals

**Goals:**
- Cover remaining repository list/count methods with DB-backed integration tests.
- Add one handler test for credential list `meta.total`.

**Non-Goals:**
- New product behavior.
- Full handler fake coverage for every RBAC list endpoint.

## Decisions

### 1) Repo integration tests for remaining lists
- **Decision:** Add integration tests for resources/actions/permissions/roles/role-permissions/user-role-assignments list+count, and credential count.
- **Rationale:** Real SQL coverage with existing test harness.

### 2) Minimal handler test
- **Decision:** Add credential list handler test using real service + fake repo to assert `meta.total`.
- **Rationale:** Covers meta shape on another endpoint without large fake interface.

## Risks / Trade-offs

- [DB required] Repo integration tests need `TEST_DATABASE_DSN`. -> Same as existing.
- [RBAC handler meta not fully covered] Large fake interface cost. -> Repo tests cover count; audit/users/apps handlers already covered.

## Migration Plan

1. Add tests.
2. Run `go vet ./...` and `go test ./...`.

## Open Questions

- None.
