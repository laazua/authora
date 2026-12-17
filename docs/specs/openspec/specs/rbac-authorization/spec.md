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

#### Scenario: Duplicate create is rejected
- **WHEN** an authorized administrator creates an RBAC object whose unique identifier already exists in the same scope
- **THEN** the system rejects the request as a conflict and does not create a duplicate

#### Scenario: Duplicate bind or assignment is idempotent
- **WHEN** an authorized administrator repeats an existing role-permission binding or user-role assignment
- **THEN** the system returns a successful result without creating a duplicate binding or assignment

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

### Requirement: RBAC management supports read and controlled lifecycle updates
The system SHALL allow authorized administrators to list and view RBAC objects and to perform controlled lifecycle updates without breaking application-scope isolation.

#### Scenario: List and get RBAC objects
- **WHEN** an authorized administrator requests a list or a single application, resource, action, permission, role, binding, or assignment within scope
- **THEN** the system returns the requested RBAC objects and returns not found for missing or cross-application targets

#### Scenario: Filter resource and role lists
- **WHEN** an authorized administrator lists resources or roles with `q` and/or `status`
- **THEN** the system returns only matching records within the same application scope, where `q` matches code or name case-insensitively and an invalid `status` is rejected as a bad request

#### Scenario: Filter action list
- **WHEN** an authorized administrator lists actions with `q` and/or `status`
- **THEN** the system returns only matching actions, where `q` matches code or name case-insensitively and an invalid `status` is rejected as a bad request

#### Scenario: Update mutable fields
- **WHEN** an authorized administrator updates the display name of an application, resource, action, or role
- **THEN** the system persists the new name and keeps the stable identifier unchanged

#### Scenario: Disable and enable status-bearing objects
- **WHEN** an authorized administrator disables or enables an application, resource, action, or role
- **THEN** the system updates the object status, treats a repeated target state as an idempotent success, and uses the status in authorization decisions

### Requirement: RBAC bindings and assignments can be revoked safely
The system SHALL allow authorized administrators to revoke role-permission bindings and user-role assignments with idempotent behavior.

#### Scenario: Revoke existing binding or assignment
- **WHEN** an authorized administrator revokes an existing role-permission binding or user-role assignment
- **THEN** the system removes the binding or assignment and records the change

#### Scenario: Revoke missing binding or assignment
- **WHEN** an authorized administrator revokes a role-permission binding or user-role assignment that does not exist
- **THEN** the system returns an idempotent success without creating data

### Requirement: Permission deletion is constrained by bindings
The system SHALL allow authorized administrators to delete a permission only when it is not referenced by role bindings.

#### Scenario: Delete unbound permission
- **WHEN** an authorized administrator deletes a permission that has no role-permission bindings
- **THEN** the system deletes the permission

#### Scenario: Delete bound permission is rejected
- **WHEN** an authorized administrator deletes a permission that is still bound to a role
- **THEN** the system rejects the request as a conflict and keeps the permission and bindings

### Requirement: Authenticated subjects can query their effective permissions
The system SHALL allow an authenticated subject to query their own effective permissions for an application without revealing other subjects' data or policy secrets.

#### Scenario: Subject lists effective permissions
- **WHEN** an authenticated subject requests their permissions for an application code
- **THEN** the system returns the resource and action codes granted by active roles, permissions, and assignments for that application

#### Scenario: Missing, disabled, or unauthorized application returns empty result
- **WHEN** an authenticated subject requests their permissions for an application code that is missing, disabled, or has no effective grants
- **THEN** the system returns an empty permission list without revealing whether the application exists

#### Scenario: Invalid permission query is rejected
- **WHEN** an authenticated subject requests their permissions without a valid application code
- **THEN** the system rejects the request as invalid

#### Scenario: Unauthenticated permission query is rejected
- **WHEN** an unauthenticated request queries effective permissions
- **THEN** the system rejects the request as unauthenticated
