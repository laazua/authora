# Spec Delta

## MODIFIED Requirements

### Requirement: Admin can manage users
The system SHALL provide a user management view for authorized administrators to list users, create users, reset passwords, and change user status.

#### Scenario: List users
- **WHEN** an authorized administrator opens the user management view
- **THEN** the system displays users with identity and status information

#### Scenario: Search users
- **WHEN** an authorized administrator searches users by keyword
- **THEN** the system displays only users whose username or display name matches the keyword

#### Scenario: Filter users by status
- **WHEN** an authorized administrator filters users by status
- **THEN** the system displays only users with the selected status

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

### Requirement: Admin can manage applications
The system SHALL provide an application management view for authorized administrators to create, view, update, enable, and disable applications.

#### Scenario: Create application
- **WHEN** an authorized administrator submits a valid new application
- **THEN** the system creates the application and shows it in the application list

#### Scenario: Update application
- **WHEN** an authorized administrator changes an application's name
- **THEN** the system saves the new name and shows the updated application

#### Scenario: Disable and enable application
- **WHEN** an authorized administrator disables or enables an application
- **THEN** the system updates the application status and shows the new status

#### Scenario: Search applications
- **WHEN** an authorized administrator searches applications by keyword
- **THEN** the system displays only applications whose code or name matches the keyword

#### Scenario: Filter applications by status
- **WHEN** an authorized administrator filters applications by status
- **THEN** the system displays only applications with the selected status
