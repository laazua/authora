# Design

## Context

See `proposal.md`. Backend credential APIs already exist (`/applications/{appId}/credentials` create/list/disable/revoke/rotate) and are protected by `authora/rbac/manage`.

## Goals / Non-Goals

**Goals:**
- Add credential management tab in existing application detail page.
- Show one-time secret safely after create/rotate.

**Non-Goals:**
- Backend/API changes, credential naming, separate page.

## Decisions

### 1) Tab in ApplicationDetailView (F1)
- **Decision:** Add "服务凭证" tab alongside existing tabs.
- **Rationale:** Consistent with current app-detail UX.

### 2) One-time secret dialog (S1)
- **Decision:** Show secret in a dialog with copy and warning; clear local state on close.
- **Rationale:** Prevents accidental loss and makes one-time nature explicit.

## Risks / Trade-offs

- [Secret copy exposure] user may paste into insecure place → warning text; UI does not persist secret.

## Migration Plan

1. Add frontend API/types.
2. Add tab UI and secret dialog.
3. Build/validate.

## Open Questions

- None.
