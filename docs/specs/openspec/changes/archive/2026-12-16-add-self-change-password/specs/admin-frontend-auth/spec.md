# Spec Delta

## ADDED Requirements

### Requirement: Authenticated user can change password from the UI
The system SHALL provide an authenticated UI action for the current user to change their password.

#### Scenario: Successful password change from UI
- **WHEN** an authenticated user submits a valid current password and new password in the change-password dialog
- **THEN** the system confirms success and returns the user to the login page

#### Scenario: Incorrect current password in UI
- **WHEN** an authenticated user submits an incorrect current password in the change-password dialog
- **THEN** the system shows an error and keeps the user on the current page
