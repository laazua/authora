# Proposal

## Why

Paginated admin lists lack total counts, so users cannot see total size or page position.

## What Changes

- Add `meta.total` to paginated list API responses (backward-compatible; `data` remains array).
- Return total counts for all paginated list endpoints.
- Show total/range in admin list views.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `admin-management-console`: Paginated list views show total count.

## Impact

- **Backend**: list repo count queries, handler responses, shared response helper.
- **API/OpenAPI**: list responses include `meta.total`.
- **Frontend**: API client/types and paginated views.
