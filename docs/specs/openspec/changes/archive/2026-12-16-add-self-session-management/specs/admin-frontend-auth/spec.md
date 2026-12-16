# Spec Delta

## ADDED Requirements

### Requirement: Authenticated user can manage own sessions from the UI
The system SHALL provide an authenticated UI for a user to view and revoke their own active sessions.

#### Scenario: View own sessions
- **WHEN** an authenticated user opens the sessions page
- **THEN** the system displays the user's active sessions and indicates the current session

#### Scenario: Revoke another session from UI
- **WHEN** an authenticated user revokes a non-current session from the sessions page
- **THEN** the system removes that session from the list and shows a success result

#### Scenario: Revoke other sessions from UI
- **WHEN** an authenticated user confirms revoking other sessions
- **THEN** the system keeps the current session and removes other active sessions from the list
