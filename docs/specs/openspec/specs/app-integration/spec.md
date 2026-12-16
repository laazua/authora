# app-integration Specification

## Purpose

Define the normative contract for business applications to authenticate subjects and enforce Authora authorization using existing APIs.

## Requirements

### Requirement: Authora exposes a stable integration surface
The system SHALL treat the authentication endpoints (`/api/v1/auth/login`, `/api/v1/auth/refresh`, `/api/v1/auth/logout`, `/api/v1/auth/me`), the service introspection endpoint (`/api/v1/auth/introspect`), and authorization endpoints (`/api/v1/authz/check`, `/api/v1/authz/me/permissions`) as the supported integration surface for business applications. Management endpoints SHALL NOT be required for business application runtime authorization.

#### Scenario: Business application uses supported endpoints
- **WHEN** a business application integrates with Authora for user authentication and authorization
- **THEN** it can complete the integration using only the supported integration surface without calling management endpoints

#### Scenario: Backend uses service credential introspection
- **WHEN** a business backend needs to validate a user access token using its own service credential
- **THEN** it can use the introspection endpoint without using the end user's token as the caller credential

### Requirement: Business application authorization is enforced server-side
The system SHALL require business applications to enforce authorization on their own server side using an authenticated Authora subject and an Authora authorization decision. A business application MUST deny access by default when no explicit allow decision applies.

#### Scenario: Backend checks a protected action
- **WHEN** a business application backend receives a request for a protected action
- **THEN** it resolves the subject through Authora and allows the action only after an explicit Authora allow decision for the target application, resource, and action

#### Scenario: No explicit grant
- **WHEN** Authora returns no matching grant for the requested action
- **THEN** the business application denies the action

### Requirement: Permission snapshot is advisory and bounded
The system SHALL allow a business application to use `/api/v1/authz/me/permissions` as an effective-permission snapshot for the authenticated subject and application. A snapshot MAY be used for display or short-lived server-side caching, but Authora MUST remain the source of truth for authorization decisions.

#### Scenario: Snapshot used for display
- **WHEN** a business application loads permissions for an authenticated subject
- **THEN** it may use the snapshot to show or hide interface actions without treating the snapshot as a server-side authorization grant

#### Scenario: Sensitive action requires authoritative decision
- **WHEN** a business application performs a sensitive or state-changing action
- **THEN** it obtains an authoritative allow or deny decision from Authora before allowing the action

### Requirement: Integration errors distinguish authentication and authorization failures
The system SHALL expose integration failures with distinguishable semantics: unauthenticated or invalid session as authentication failure, authenticated but not granted as authorization denial, and malformed requests as invalid request.

#### Scenario: Invalid or expired token
- **WHEN** a business application calls a protected Authora integration endpoint with a missing, invalid, expired, or revoked access token
- **THEN** Authora rejects the request as unauthenticated

#### Scenario: Authenticated but not granted
- **WHEN** an authenticated subject requests an action that is not granted
- **THEN** Authora returns a deny or forbidden result and does not expose secrets or unrelated subjects' data

#### Scenario: Invalid request
- **WHEN** a business application calls an integration endpoint with missing or invalid required parameters
- **THEN** Authora rejects the request as invalid

### Requirement: Integration contract does not trust client-submitted authorization context
The system MUST NOT treat client-submitted identity, roles, permissions, or application context as authoritative authorization input.

#### Scenario: Client supplies authorization claims
- **WHEN** a business application receives role or permission claims from a client
- **THEN** it ignores those claims for authorization and uses Authora-authenticated subject context and Authora authorization decisions instead
