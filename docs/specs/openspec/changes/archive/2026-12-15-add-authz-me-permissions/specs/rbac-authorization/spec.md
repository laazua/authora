# Spec Delta

## ADDED Requirements

### Requirement: Authenticated subjects can query their effective permissions
The system SHALL allow an authenticated subject to query their own effective permissions for an application without revealing other subjects' data or policy secrets.

#### Scenario: Subject lists effective permissions
- **WHEN** an authenticated subject requests their permissions for an application code
- **THEN** the system returns the resource and action codes granted by active roles, permissions, and assignments for that application

#### Scenario: Missing, disabled, or unauthorized application returns empty result
- **WHEN** an authenticated subject requests their permissions for an application code that is missing, disabled, or has no effective grants
- **THEN** the system returns an empty permission list without revealing whether the application exists

#### Scenario: Invalid permission query is rejected
- **WHEN** an authenticated subject requests their permissions without a valid application code
- **THEN** the system rejects the request as invalid

#### Scenario: Unauthenticated permission query is rejected
- **WHEN** an unauthenticated request queries effective permissions
- **THEN** the system rejects the request as unauthenticated
