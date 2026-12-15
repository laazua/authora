# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: RBAC management supports read and controlled lifecycle updates
The system SHALL allow authorized administrators to list and view RBAC objects and to perform controlled lifecycle updates without breaking application-scope isolation.

#### Scenario: List and get RBAC objects
- **WHEN** an authorized administrator requests a list or a single application, resource, action, permission, role, binding, or assignment within scope
- **THEN** the system returns the requested RBAC objects and returns not found for missing or cross-application targets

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
