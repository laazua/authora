# user-management Specification

## Purpose

Provide controlled administrative management of platform user accounts so operators can inspect access and disable accounts safely.

## Requirements

### Requirement: Authorized admins can view platform users
The system SHALL allow authorized administrators to list and view platform users without exposing password hashes or secrets.

#### Scenario: List users
- **WHEN** an authorized administrator requests the user list
- **THEN** the system returns user records with identity and status fields and without password hashes

#### Scenario: Search users by keyword
- **WHEN** an authorized administrator requests the user list with a keyword
- **THEN** the system returns only users whose username or display name matches the keyword

#### Scenario: Filter users by status
- **WHEN** an authorized administrator requests the user list with a status filter
- **THEN** the system returns only users with the requested status

#### Scenario: Get missing user
- **WHEN** an authorized administrator requests a user that does not exist
- **THEN** the system returns not found

### Requirement: Disabling a user revokes access
The system SHALL allow an authorized administrator to disable a user account and MUST revoke that user's active sessions when the account is disabled.

#### Scenario: Disable active user
- **WHEN** an authorized administrator disables an active user
- **THEN** the system marks the user disabled, revokes the user's active sessions, and records an audit event

#### Scenario: Disable is idempotent
- **WHEN** an authorized administrator disables a user that is already disabled
- **THEN** the system returns a successful result with the user remaining disabled

#### Scenario: Administrator cannot disable self
- **WHEN** an authenticated administrator attempts to disable their own account
- **THEN** the system rejects the request and keeps the account active

### Requirement: Enabling a user restores account access eligibility
The system SHALL allow an authorized administrator to enable a disabled user account.

#### Scenario: Enable disabled user
- **WHEN** an authorized administrator enables a disabled user
- **THEN** the system marks the user active and records an audit event

#### Scenario: Enable is idempotent
- **WHEN** an authorized administrator enables a user that is already active
- **THEN** the system returns a successful result with the user remaining active

### Requirement: User management endpoints require RBAC authorization
The system SHALL protect user management endpoints with authentication and RBAC permission checks.

#### Scenario: Authenticated but unauthorized user is denied
- **WHEN** an authenticated subject without user management permission calls a user management endpoint
- **THEN** the system denies the request as forbidden

#### Scenario: Unauthenticated request is rejected
- **WHEN** an unauthenticated request calls a user management endpoint
- **THEN** the system rejects the request as unauthenticated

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
