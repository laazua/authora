# audit-log Specification

## Purpose

Provide authorized administrators with a read-only way to query audit events for security review and incident investigation.

## Requirements

### Requirement: Authorized admins can query audit events
The system SHALL allow an administrator with audit read permission to list audit events in reverse chronological order.

#### Scenario: List audit events
- **WHEN** an authorized administrator requests audit events
- **THEN** the system returns audit events ordered by occurred time descending with identity, action, outcome, detail, and timestamps

#### Scenario: Filter audit events
- **WHEN** an authorized administrator requests audit events with supported filters
- **THEN** the system returns only events matching the provided filters

#### Scenario: Unauthenticated request is rejected
- **WHEN** an unauthenticated request calls the audit events endpoint
- **THEN** the system rejects the request as unauthenticated

#### Scenario: Unauthorized request is denied
- **WHEN** an authenticated subject without audit read permission calls the audit events endpoint
- **THEN** the system denies the request as forbidden

### Requirement: Audit query does not expose secrets
The system SHALL NOT expose passwords, tokens, or secret material in audit query responses.

#### Scenario: Response fields are limited
- **WHEN** an authorized administrator receives audit events
- **THEN** each record contains only audit metadata fields and no password or token values
