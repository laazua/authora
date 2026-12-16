# Spec Delta

## MODIFIED Requirements

### Requirement: Admin can view audit logs
The system SHALL provide a read-only audit log view for authorized administrators to inspect audit events.

#### Scenario: View audit logs
- **WHEN** an authorized administrator opens the audit log view
- **THEN** the system displays audit events with action, outcome, subject, target, detail, and time

#### Scenario: Filter audit logs
- **WHEN** an authorized administrator applies supported filters
- **THEN** the system displays only matching audit events

#### Scenario: Filter audit logs by time range
- **WHEN** an authorized administrator applies an occurred time range filter
- **THEN** the system displays only audit events within that time range

#### Scenario: Paginate audit logs
- **WHEN** an authorized administrator navigates audit log pages
- **THEN** the system displays the requested page of audit events without changing the active filters
