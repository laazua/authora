# Proposal

## Why

Service credentials only expose `client_id`, which is hard to identify when an application has multiple credentials. Operators need a human-readable name and optional description.

## What Changes

- Add `name` (required) and `description` (optional) to service credentials.
- Accept name/description on create; return them in list/create/rotate responses.
- Add DB migration (nullable columns for backward compatibility).
- Update admin UI create flow to collect name/description and display them.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `service-credentials`: Credential metadata includes name/description.
- `admin-management-console`: Credential management UI collects/displays name/description.

## Impact

- **Backend**: migration, domain/repository/service/handler/request-response changes.
- **API/Docs**: OpenAPI and integration guide updated.
- **Frontend**: credential create dialog and table columns.
