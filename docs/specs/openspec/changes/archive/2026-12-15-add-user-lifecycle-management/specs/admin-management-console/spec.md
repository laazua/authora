# Spec Delta

## MODIFIED Requirements

### Requirement: Admin can manage users
The system SHALL provide a user management view for authorized administrators to list users, create users, reset passwords, and change user status.

#### Scenario: List users
- **WHEN** an authorized administrator opens the user management view
- **THEN** the system displays users with identity and status information

#### Scenario: Create a user
- **WHEN** an authorized administrator submits a valid new user from the user management view
- **THEN** the system creates the user and shows it in the user list

#### Scenario: Reset a user password
- **WHEN** an authorized administrator submits a valid new password for a user
- **THEN** the system resets the password and confirms the action

#### Scenario: Disable a user
- **WHEN** an authorized administrator disables an active user from the user management view
- **THEN** the system marks the user disabled and shows the updated status

#### Scenario: Enable a user
- **WHEN** an authorized administrator enables a disabled user from the user management view
- **THEN** the system marks the user active and shows the updated status
