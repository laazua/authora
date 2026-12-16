# Spec Delta

## MODIFIED Requirements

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
