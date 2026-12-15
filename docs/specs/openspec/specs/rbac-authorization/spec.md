# rbac-authorization Specification

## Purpose

Provide application-scoped RBAC management and server-side authorization decisions so protected actions are allowed only when explicitly granted.

## Requirements

### Requirement: RBAC entities are managed within application scope
The system SHALL allow authorized administrators to manage applications, resources, actions, permissions, roles, role-permission bindings, and user-role assignments with unique identifiers within their defined scope.

#### Scenario: Create application-scoped RBAC objects
- **WHEN** an authorized administrator creates an application, a resource and role within that application, and a permission binding
- **THEN** the system persists the objects and rejects duplicate codes or duplicate bindings within the same scope

#### Scenario: Cross-application resource isolation
- **WHEN** an administrator attempts to create or bind a permission using a resource or role from a different application
- **THEN** the system rejects the request and does not create the binding

### Requirement: Authorization decisions are server-side and default deny
The system MUST evaluate authorization on the server using the authenticated subject, target application, resource, and action, and MUST deny access when no explicit grant applies.

#### Scenario: Explicit grant allows access
- **WHEN** an authenticated subject requests an action and has a role assignment granting the matching application, resource, and action permission
- **THEN** the system allows the request

#### Scenario: No matching grant denies access
- **WHEN** an authenticated subject requests an action without a matching grant, or the target application, resource, action, or assignment is missing or disabled
- **THEN** the system denies the request

#### Scenario: Unauthenticated request is rejected
- **WHEN** a request without a valid authenticated subject targets a protected RBAC-managed endpoint
- **THEN** the system rejects the request as unauthenticated

### Requirement: RBAC management APIs require RBAC authorization
The system SHALL protect RBAC management endpoints with authentication and RBAC permission checks; being authenticated alone MUST NOT grant management access.

#### Scenario: Authenticated but unauthorized user is denied
- **WHEN** an authenticated subject without the required RBAC management permission calls an RBAC management endpoint
- **THEN** the system denies the request as forbidden

#### Scenario: Authorized administrator can manage RBAC
- **WHEN** an authenticated subject with the required RBAC management permission calls an RBAC management endpoint
- **THEN** the system performs the requested management action

### Requirement: Authorization decisions are explainable to callers without leaking secrets
The system SHALL provide an authorization check result indicating allow or deny for a requested application, resource, and action.

#### Scenario: Authorization check returns deny
- **WHEN** an authenticated subject checks an action they are not granted
- **THEN** the system returns a deny result without exposing secrets, policy internals, or unrelated subjects' data

### Requirement: RBAC management changes are auditable
The system SHALL record audit events for RBAC management changes, including application, resource, action, permission, role, binding, and assignment changes.

#### Scenario: Assignment change is audited
- **WHEN** an authorized administrator grants or revokes a user-role assignment
- **THEN** the system records an audit event containing the actor, action, target, outcome, and time without recording secrets
