# Spec Delta

## MODIFIED Requirements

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
