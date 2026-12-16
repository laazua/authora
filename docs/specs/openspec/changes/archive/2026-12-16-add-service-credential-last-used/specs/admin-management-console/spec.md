# Spec Delta

## MODIFIED Requirements

### Requirement: Admin can manage service credentials in application detail
The system SHALL provide a service credential management tab in application detail for authorized administrators.

#### Scenario: Create credential shows one-time secret
- **WHEN** an authorized administrator creates a service credential with a name and optional description
- **THEN** the system shows the `client_id` and one-time `client_secret` with a copy action and a warning that the secret will not be shown again

#### Scenario: Rotate credential shows one-time secret
- **WHEN** an authorized administrator rotates a service credential
- **THEN** the system shows the new one-time `client_secret` and the old secret is no longer usable

#### Scenario: List credentials without secret
- **WHEN** an authorized administrator views the credential list
- **THEN** the system displays credential metadata including name, description, and last-used time without any secret value

#### Scenario: Disable or revoke credential
- **WHEN** an authorized administrator disables or revokes a credential
- **THEN** the system updates the credential status in the list
