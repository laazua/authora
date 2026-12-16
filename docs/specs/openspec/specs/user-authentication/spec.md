# user-authentication Specification

## Purpose

Provide platform user credential authentication and a revocable session lifecycle so Authora APIs can establish a trusted subject context.

## Requirements

### Requirement: Platform user credential login
The system SHALL authenticate a platform user using a username and password and SHALL issue a new session token pair only when the credentials are valid and the user is active.

#### Scenario: Successful login
- **WHEN** an active user submits a valid username and password to the login endpoint
- **THEN** the system returns an access token, a refresh token, and token expiry metadata for a new session

#### Scenario: Invalid credentials
- **WHEN** a user submits an unknown username or an incorrect password to the login endpoint
- **THEN** the system rejects the request with an authentication failure and does not reveal whether the username exists

#### Scenario: Disabled user login
- **WHEN** a disabled user submits valid credentials to the login endpoint
- **THEN** the system rejects the request with an authentication failure and does not issue tokens

### Requirement: Password credentials are protected
The system MUST store user passwords only as non-reversible secure password hashes and MUST NOT expose passwords, password hashes, or issued tokens in logs or API responses.

#### Scenario: Credential material is not exposed
- **WHEN** a user logs in successfully or unsuccessfully
- **THEN** API responses and system logs do not contain the password, password hash, access token, or refresh token values beyond the intended token issuance response

### Requirement: Access token establishes trusted subject context
The system SHALL treat a valid, unexpired, unrevoked access token as proof of an authenticated platform subject and SHALL provide the subject's identity context to protected endpoints.

#### Scenario: Valid access token
- **WHEN** a request to a protected endpoint includes a valid access token
- **THEN** the system authenticates the request and makes the authenticated subject identity available to the endpoint

#### Scenario: Missing or invalid access token
- **WHEN** a request to a protected endpoint has no access token or an invalid, expired, or revoked access token
- **THEN** the system rejects the request as unauthenticated

### Requirement: Refresh token rotation
The system SHALL allow an authenticated session to be renewed with a valid refresh token by issuing a new access token and refresh token and invalidating the previous refresh token.

#### Scenario: Successful refresh
- **WHEN** a client submits a valid, unexpired, unrevoked refresh token to the refresh endpoint
- **THEN** the system issues a new token pair for the same session and invalidates the previous refresh token

#### Scenario: Refresh token reuse is rejected
- **WHEN** a client submits a refresh token that was already rotated or revoked
- **THEN** the system rejects the refresh request and revokes the affected session

### Requirement: Logout revokes current session
The system SHALL allow an authenticated user to log out and MUST revoke the current session so its tokens can no longer be used.

#### Scenario: Logout invalidates session tokens
- **WHEN** an authenticated user calls the logout endpoint for the current session
- **THEN** the system revokes that session and subsequent requests using its access or refresh token are rejected as unauthenticated

### Requirement: Disabled users lose access
The system MUST prevent disabled users from creating new authenticated sessions and MUST revoke their existing sessions.

#### Scenario: Existing session becomes invalid after disable
- **WHEN** a user account is disabled
- **THEN** the user's active sessions are revoked and requests using previously issued tokens are rejected as unauthenticated

### Requirement: Authentication events are auditable
The system SHALL record audit events for authentication lifecycle outcomes, including login success, login failure, logout, token refresh success, refresh token reuse detection, session revocation caused by user disablement, and password change success.

#### Scenario: Authentication action produces audit record
- **WHEN** an authentication lifecycle action completes or is rejected for a security-relevant reason
- **THEN** the system records an audit event containing the action, outcome, time, and subject or target identifier when known without recording secrets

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
