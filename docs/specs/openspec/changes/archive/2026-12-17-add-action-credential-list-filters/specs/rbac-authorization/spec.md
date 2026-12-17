# Spec Delta

## MODIFIED Requirements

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
