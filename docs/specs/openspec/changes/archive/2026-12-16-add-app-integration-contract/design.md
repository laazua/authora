# Design

## Context

See `proposal.md` for motivation. Authora already provides opaque-token authentication and RBAC authorization APIs (`/auth/*`, `/authz/check`, `/authz/me/permissions`) but no integration contract for business applications. The architecture defers integration method/protocol to OpenSpec.

## Goals / Non-Goals

**Goals:**
- Define a normative, reviewable integration contract for existing APIs.
- Provide a developer guide (`docs/integration.md`) with the canonical call sequence and error-handling rules.
- Make trust boundaries and snapshot-vs-check semantics explicit.

**Non-Goals:**
- New endpoints/protocols (token introspection, OIDC/SSO redirect, client credentials, webhooks).
- SDK or middleware implementation.
- Permission caching infrastructure or invalidation push.

## Decisions

### 1) Contract only (no new runtime capability)
- **Decision:** Document and specify existing behavior; no API/code changes.
- **Rationale:** Scope A; lowest risk and matches current opaque-token model.
- **Alternative:** Add introspection endpoint (scope B) — deferred; requires service credential model.

### 2) Dual authorization mode (P1)
- **Decision:** Support both `/authz/check` (per-action authoritative decision) and `/authz/me/permissions` (effective-permission snapshot).
- **Rationale:** Both exist and serve different needs; contract must bound snapshot freshness.
- **Alternative:** Check-only (P2) — simpler but leaves snapshot use undefined.

### 3) Canonical integration sequence
- **Decision:** Business frontend authenticates with Authora and sends access token to business backend; backend resolves subject (`/auth/me`) and enforces authorization via `/authz/check` (default) or a bounded snapshot from `/authz/me/permissions`.

```text
[User] -> [Biz Frontend] -> POST /auth/login (Authora) -> access token
[Biz Frontend] -> [Biz Backend] (Bearer token)
[Biz Backend] -> GET /auth/me (Authora)            -> subject
[Biz Backend] -> POST /authz/check (Authora)       -> allow/deny  (per sensitive action)
              or GET /authz/me/permissions?app_code=... (snapshot for UI / bounded cache)
[Biz Backend] -> allow or deny (default deny)
```

- **Rationale:** Uses existing endpoints; keeps authorization server-side.
- **Alternative:** Frontend-only permission enforcement — rejected (not a security boundary).

### 4) Deliverable form (D1)
- **Decision:** New OpenSpec capability `app-integration` + `docs/integration.md` guide.
- **Rationale:** Normative guarantees in OpenSpec (source of truth) and practical guide in docs.
- **Alternative:** Docs only — drifts from specs.

## Risks / Trade-offs

- [Snapshot staleness] caller caches permissions too long → contract requires Authora as source of truth and check for sensitive actions; no push invalidation promised.
- [Extra latency] backend calls Authora per check → acceptable for v1 contract; optimization (cache/introspection) is a future change.
- [Contract/docs drift] → keep guide aligned with spec and OpenAPI; no behavior change in this change.

## Migration Plan

1. Add `app-integration` delta spec and archive/sync into main specs.
2. Add `docs/integration.md` and link from relevant docs if needed.
3. No deployment or data migration.

## Open Questions

- None.
