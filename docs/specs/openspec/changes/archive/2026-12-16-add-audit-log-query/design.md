# Design

## Context

See `proposal.md`. Audit events are recorded (`audit_events` table, `AuditRecorder`) but there is no query repository, API, or UI.

## Goals / Non-Goals

**Goals:**
- Read-only audit query API and admin UI with basic filters.
- Permission-gated access (`authora/audit/read`).

**Non-Goals:**
- Export, full-text search, realtime, mutation/deletion, retention policy.

## Decisions

### 1) Permission
- **Decision:** Add `authora/audit/read` resource/action/permission seeded by bootstrap (idempotent, bound to admin role) alongside existing manage permissions.
- **Rationale:** Separates read-only audit access from management permissions.
- **Alternative:** Reuse `rbac/manage` (coarser).

### 2) Query API
- **Decision:** `GET /api/v1/audit-events` with query params `action,outcome,subject_user_id,target_user_id,occurred_from,occurred_to,limit,offset`; ordered by `occurred_at desc`.
- **Rationale:** Simple and matches existing list conventions.
- **Alternative:** POST search body (unneeded).

### 3) Data shape
- **Decision:** Return audit metadata fields only (`id, action, outcome, subject_user_id, target_user_id, session_id, detail, occurred_at`).
- **Rationale:** Sufficient for audit review; no secrets stored.

### 4) Frontend
- **Decision:** Add nav entry + route guarded by `audit/read`; simple filter form and table.
- **Rationale:** Consistent with P1 console.

## Risks / Trade-offs

- [Large tables] no time-range index guarantee beyond existing schema → acceptable for baseline; can add index later.
- [Session/detail exposure] internal IDs/detail strings only; no secrets → acceptable for admin audit role.

## Migration Plan

1. Extend bootstrap seed to include `audit/read`.
2. Add repo query + handler + route + tests.
3. Add OpenAPI + frontend page.

## Open Questions

- None.
