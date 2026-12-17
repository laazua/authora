# Design

## Context

`listOpts` already parses `q/status`; applications list validates status and repo applies filters. Resources/roles repo list/count ignore q/status.

## Goals / Non-Goals

**Goals:** Add q/status filtering for resources and roles, consistent with existing list pattern.
**Non-Goals:** Permissions/credentials filtering; new indexes.

## Decisions

### 1) Reuse existing list pattern
- **Decision:** Validate status in handler (400 on invalid), apply q (ILIKE code/name, escaped) and status in repo list/count.
- **Rationale:** Matches users/applications behavior.

### 2) Frontend toolbar
- **Decision:** Add keyword + status select + search to Resources/Roles tabs; reset offset on search.
- **Rationale:** Same pattern as other admin lists.

## Risks / Trade-offs

- [No index] Small tables; acceptable for admin console.

## Migration Plan

1. Repo/handler + tests.
2. OpenAPI + frontend.
3. Verify.
