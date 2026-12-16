# Spec Delta

## ADDED Requirements

### Requirement: Authenticated user can change own password
The system SHALL allow an authenticated user to change their own password by providing the current password and a new password.

#### Scenario: Successful password change
- **WHEN** an authenticated user submits the correct current password and a valid new password
- **THEN** the system updates the password hash, revokes all sessions for that user, and records an audit event

#### Scenario: Incorrect current password
- **WHEN** an authenticated user submits an incorrect current password
- **THEN** the system rejects the request with a bad request error and does not change the password

#### Scenario: Invalid new password
- **WHEN** an authenticated user submits a new password shorter than 8 characters
- **THEN** the system rejects the request as invalid and does not change the password

## MODIFIED Requirements

### Requirement: Authentication events are auditable
The system SHALL record audit events for authentication lifecycle outcomes, including login success, login failure, logout, token refresh success, refresh token reuse detection, session revocation caused by user disablement, and password change success.

#### Scenario: Authentication action produces audit record
- **WHEN** an authentication lifecycle action completes or is rejected for a security-relevant reason
- **THEN** the system records an audit event containing the action, outcome, time, and subject or target identifier when known without recording secrets
