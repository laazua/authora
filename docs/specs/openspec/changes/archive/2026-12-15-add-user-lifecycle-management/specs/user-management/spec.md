# Spec Delta

## ADDED Requirements

### Requirement: Authorized admins can create users
The system SHALL allow an authorized administrator to create a user with a username, display name, and initial password, and MUST store only a password hash.

#### Scenario: Create user
- **WHEN** an authorized administrator submits a valid new user with username, display name, and password
- **THEN** the system creates the user as active and returns the user without any password hash

#### Scenario: Duplicate username is rejected
- **WHEN** an authorized administrator creates a user with a username that already exists
- **THEN** the system rejects the request as a conflict

#### Scenario: Invalid create request is rejected
- **WHEN** an authorized administrator submits a create request missing required fields or with a password shorter than 8 characters
- **THEN** the system rejects the request as invalid

### Requirement: Resetting a password revokes user sessions
The system SHALL allow an authorized administrator to reset a user's password and MUST revoke that user's active sessions after the password is changed.

#### Scenario: Reset another user's password
- **WHEN** an authorized administrator resets another user's password with a valid new password
- **THEN** the system updates the password hash, revokes that user's active sessions, and records an audit event

#### Scenario: Reset own password
- **WHEN** an authorized administrator resets their own password with a valid new password
- **THEN** the system updates the password hash, revokes the administrator's active sessions, and records an audit event

#### Scenario: Reset missing user
- **WHEN** an authorized administrator resets the password for a user that does not exist
- **THEN** the system returns not found
