# service-credentials Specification

## Purpose

Provide application-bound service credentials so trusted backends can authenticate to Authora and introspect user access tokens.

## Requirements

### Requirement: Service credentials are managed within application scope
The system SHALL allow an authorized administrator to create, list, disable, revoke, and rotate service credentials for an application. Each credential SHALL have a human-readable name and MAY have a description.

#### Scenario: Create service credential
- **WHEN** an authorized administrator creates a service credential for an application with a name and optional description
- **THEN** the system returns a `client_id` and a one-time `client_secret`, stores only a non-reversible secret hash, and persists the name and description

#### Scenario: List service credentials
- **WHEN** an authorized administrator lists service credentials for an application
- **THEN** the system returns credential metadata including name, description, and last-used time without secret values

#### Scenario: Filter service credential list
- **WHEN** an authorized administrator lists service credentials with `q` and/or `status`
- **THEN** the system returns only matching credentials within the same application scope, where `q` matches name or client_id case-insensitively and an invalid `status` is rejected as a bad request

#### Scenario: Rotate service credential
- **WHEN** an authorized administrator rotates a service credential
- **THEN** the system issues a new one-time `client_secret`, invalidates the previous secret, and keeps credential identity and metadata traceable

#### Scenario: Disabled or revoked credential cannot authenticate
- **WHEN** a service credential is disabled or revoked
- **THEN** requests authenticated with that credential are rejected as unauthenticated

#### Scenario: Unauthorized management is denied
- **WHEN** an authenticated subject without the required RBAC management permission manages service credentials
- **THEN** the system denies the request as forbidden

### Requirement: Service credential can introspect user access tokens
The system SHALL allow a caller authenticated with a valid active service credential to introspect a user access token.

#### Scenario: Active user token
- **WHEN** a valid service credential introspects a valid, unexpired, unrevoked user access token
- **THEN** the system returns an active result containing the authenticated subject identity and session identifier

#### Scenario: Inactive user token
- **WHEN** a valid service credential introspects a missing, invalid, expired, revoked, or unknown user access token
- **THEN** the system returns an inactive result without exposing secrets or token failure details

#### Scenario: Invalid service credential
- **WHEN** a request to the introspection endpoint uses a missing, invalid, disabled, or revoked service credential
- **THEN** the system rejects the request as unauthenticated

#### Scenario: Invalid introspection request
- **WHEN** a valid service credential submits an introspection request without a token value
- **THEN** the system rejects the request as invalid

### Requirement: Service credential lifecycle is auditable
The system SHALL record audit events for service credential creation, rotation, disablement, revocation, and introspection authentication failures.

#### Scenario: Credential management produces audit record
- **WHEN** an administrator creates, rotates, disables, or revokes a service credential
- **THEN** the system records an audit event containing actor, action, target, outcome, and time without recording secrets

### Requirement: Introspection endpoint is rate limited
The system SHALL rate limit token introspection requests to reduce credential brute force and abuse. The limit SHALL be configurable by operators with a safe default.

#### Scenario: Request within limit
- **WHEN** a client calls the introspection endpoint within the configured rate limit
- **THEN** the system processes the request normally

#### Scenario: Request over limit
- **WHEN** a client exceeds the configured introspection rate limit
- **THEN** the system rejects the request with a too-many-requests error without processing introspection

#### Scenario: Default limit applies
- **WHEN** no introspection rate limit is configured
- **THEN** the system applies the default limit of 60 requests per minute per IP

### Requirement: Service credential usage is observable
The system SHALL record the last successful authentication time for a service credential.

#### Scenario: Successful authentication updates last-used time
- **WHEN** a service credential authenticates successfully
- **THEN** the system records the credential's last-used time
