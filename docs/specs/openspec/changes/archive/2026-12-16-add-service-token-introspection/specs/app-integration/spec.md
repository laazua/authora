# Spec Delta

## MODIFIED Requirements

### Requirement: Authora exposes a stable integration surface
The system SHALL treat the authentication endpoints (`/api/v1/auth/login`, `/api/v1/auth/refresh`, `/api/v1/auth/logout`, `/api/v1/auth/me`), the service introspection endpoint (`/api/v1/auth/introspect`), and authorization endpoints (`/api/v1/authz/check`, `/api/v1/authz/me/permissions`) as the supported integration surface for business applications. Management endpoints SHALL NOT be required for business application runtime authorization.

#### Scenario: Business application uses supported endpoints
- **WHEN** a business application integrates with Authora for user authentication and authorization
- **THEN** it can complete the integration using only the supported integration surface without calling management endpoints

#### Scenario: Backend uses service credential introspection
- **WHEN** a business backend needs to validate a user access token using its own service credential
- **THEN** it can use the introspection endpoint without using the end user's token as the caller credential
