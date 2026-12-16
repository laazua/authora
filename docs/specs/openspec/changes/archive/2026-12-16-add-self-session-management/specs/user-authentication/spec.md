# Spec Delta

## ADDED Requirements

### Requirement: Authenticated user can list own active sessions
The system SHALL allow an authenticated user to list their own active sessions.

#### Scenario: List active sessions
- **WHEN** an authenticated user requests their session list
- **THEN** the system returns the user's active sessions including session identity, creation time, last used time, and whether the session is current

#### Scenario: Revoked sessions are not listed
- **WHEN** an authenticated user requests their session list after a session has been revoked
- **THEN** the revoked session is not included in the result

### Requirement: Authenticated user can revoke an own session
The system SHALL allow an authenticated user to revoke one of their own sessions.

#### Scenario: Revoke another own session
- **WHEN** an authenticated user revokes one of their own non-current active sessions
- **THEN** the system revokes that session and its tokens and records an audit event

#### Scenario: Revoke current session
- **WHEN** an authenticated user revokes their current session
- **THEN** the system revokes that session and its tokens and subsequent requests using that session are rejected as unauthenticated

#### Scenario: Revoke unknown or non-owned session
- **WHEN** an authenticated user attempts to revoke a session that does not exist, is not active, or does not belong to them
- **THEN** the system rejects the request as not found and does not revoke any other user's session

### Requirement: Authenticated user can revoke other own sessions
The system SHALL allow an authenticated user to revoke all of their active sessions except the current session.

#### Scenario: Revoke other sessions
- **WHEN** an authenticated user requests revocation of other sessions
- **THEN** the system revokes all other active sessions for that user, keeps the current session active, and records an audit event

#### Scenario: No other active sessions
- **WHEN** an authenticated user requests revocation of other sessions and no other active sessions exist
- **THEN** the system completes successfully without changing the current session

## MODIFIED Requirements

### Requirement: Authentication events are auditable
The system SHALL record audit events for authentication lifecycle outcomes, including login success, login failure, logout, token refresh success, refresh token reuse detection, session revocation caused by user disablement, self-service session revocation, and password change success.

#### Scenario: Authentication action produces audit record
- **WHEN** an authentication lifecycle action completes or is rejected for a security-relevant reason
- **THEN** the system records an audit event containing the action, outcome, time, and subject or target identifier when known without recording secrets
