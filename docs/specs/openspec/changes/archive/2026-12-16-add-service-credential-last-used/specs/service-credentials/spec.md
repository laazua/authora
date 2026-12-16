# Spec Delta

## MODIFIED Requirements

### Requirement: Service credentials are managed within application scope
The system SHALL allow an authorized administrator to create, list, disable, revoke, and rotate service credentials for an application. Each credential SHALL have a human-readable name and MAY have a description.

#### Scenario: Create service credential
- **WHEN** an authorized administrator creates a service credential for an application with a name and optional description
- **THEN** the system returns a `client_id` and a one-time `client_secret`, stores only a non-reversible secret hash, and persists the name and description

#### Scenario: List service credentials
- **WHEN** an authorized administrator lists service credentials for an application
- **THEN** the system returns credential metadata including name, description, and last-used time without secret values

#### Scenario: Rotate service credential
- **WHEN** an authorized administrator rotates a service credential
- **THEN** the system issues a new one-time `client_secret`, invalidates the previous secret, and keeps credential identity and metadata traceable

#### Scenario: Disabled or revoked credential cannot authenticate
- **WHEN** a service credential is disabled or revoked
- **THEN** requests authenticated with that credential are rejected as unauthenticated

#### Scenario: Unauthorized management is denied
- **WHEN** an authenticated subject without the required RBAC management permission manages service credentials
- **THEN** the system denies the request as forbidden

## ADDED Requirements

### Requirement: Service credential usage is observable
The system SHALL record the last successful authentication time for a service credential.

#### Scenario: Successful authentication updates last-used time
- **WHEN** a service credential authenticates successfully
- **THEN** the system records the credential's last-used time
