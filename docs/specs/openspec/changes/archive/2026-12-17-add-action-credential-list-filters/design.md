# Design

## Context

Actions and credentials list handlers/repos only use limit/offset. Existing list filter pattern is already used for users/applications/resources/roles.

## Goals / Non-Goals

**Goals:** Add q/status filtering for actions and credentials, consistent with existing pattern.
**Non-Goals:** Permission list filtering (no code/name/status field).

## Decisions

### 1) Filter semantics
- **Decision:** Actions: q matches code/name; status active|disabled. Credentials: q matches name/client_id; status active|disabled|revoked.
- **Rationale:** Matches each entity's natural identifiers.

### 2) Validation and repo filtering
- **Decision:** Validate status in handler (400 invalid); apply escaped ILIKE q and status in repo list/count.
- **Rationale:** Same as existing lists.

## Risks / Trade-offs

- [Credential q matches client_id] client_id is not secret; acceptable for admin management. -> No secret data exposed.

## Migration Plan

1. Backend repo/handler + tests.
2. OpenAPI + frontend.
3. Verify.
