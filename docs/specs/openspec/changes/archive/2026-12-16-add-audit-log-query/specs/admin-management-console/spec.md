# Spec Delta

## ADDED Requirements

### Requirement: Admin can view audit logs
The system SHALL provide a read-only audit log view for authorized administrators to inspect audit events.

#### Scenario: View audit logs
- **WHEN** an authorized administrator opens the audit log view
- **THEN** the system displays audit events with action, outcome, subject, target, detail, and time

#### Scenario: Filter audit logs
- **WHEN** an authorized administrator applies supported filters
- **THEN** the system displays only matching audit events
