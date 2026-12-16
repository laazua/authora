# admin-management-console Specification

## Purpose

Provide an authenticated admin console for managing users and RBAC entities through existing Authora management APIs.

## Requirements

### Requirement: Admin can manage users
The system SHALL provide a user management view for authorized administrators to list users, create users, reset passwords, and change user status.

#### Scenario: List users
- **WHEN** an authorized administrator opens the user management view
- **THEN** the system displays users with identity and status information

#### Scenario: Search users
- **WHEN** an authorized administrator searches users by keyword
- **THEN** the system displays only users whose username or display name matches the keyword

#### Scenario: Filter users by status
- **WHEN** an authorized administrator filters users by status
- **THEN** the system displays only users with the selected status

#### Scenario: Create a user
- **WHEN** an authorized administrator submits a valid new user from the user management view
- **THEN** the system creates the user and shows it in the user list

#### Scenario: Reset a user password
- **WHEN** an authorized administrator submits a valid new password for a user
- **THEN** the system resets the password and confirms the action

#### Scenario: Disable a user
- **WHEN** an authorized administrator disables an active user from the user management view
- **THEN** the system marks the user disabled and shows the updated status

#### Scenario: Enable a user
- **WHEN** an authorized administrator enables a disabled user from the user management view
- **THEN** the system marks the user active and shows the updated status

### Requirement: Admin can manage user role assignments
The system SHALL allow an authorized administrator to view, assign, and revoke roles for a selected user.

#### Scenario: View assigned roles
- **WHEN** an authorized administrator opens a user's role assignment view
- **THEN** the system displays the roles currently assigned to that user

#### Scenario: Assign a role
- **WHEN** an authorized administrator assigns an available role to a user
- **THEN** the system records the assignment and shows it in the user's role list

#### Scenario: Revoke a role
- **WHEN** an authorized administrator revokes an assigned role from a user
- **THEN** the system removes the assignment and no longer shows it in the user's role list

### Requirement: Admin can manage applications
The system SHALL provide an application management view for authorized administrators to create, view, update, enable, and disable applications.

#### Scenario: Create application
- **WHEN** an authorized administrator submits a valid new application
- **THEN** the system creates the application and shows it in the application list

#### Scenario: Update application
- **WHEN** an authorized administrator changes an application's name
- **THEN** the system saves the new name and shows the updated application

#### Scenario: Disable and enable application
- **WHEN** an authorized administrator disables or enables an application
- **THEN** the system updates the application status and shows the new status

#### Scenario: Search applications
- **WHEN** an authorized administrator searches applications by keyword
- **THEN** the system displays only applications whose code or name matches the keyword

#### Scenario: Filter applications by status
- **WHEN** an authorized administrator filters applications by status
- **THEN** the system displays only applications with the selected status

### Requirement: Admin can manage resources per application
The system SHALL allow an authorized administrator to create, view, update, enable, and disable resources within an application.

#### Scenario: Create resource
- **WHEN** an authorized administrator submits a valid resource for an application
- **THEN** the system creates the resource and shows it in that application's resource list

#### Scenario: Update or change resource status
- **WHEN** an authorized administrator updates a resource name or changes its enabled status
- **THEN** the system saves the change and shows the updated resource

### Requirement: Admin can manage global actions
The system SHALL provide an action management view for authorized administrators to create, view, update, enable, and disable actions.

#### Scenario: Create action
- **WHEN** an authorized administrator submits a valid new action
- **THEN** the system creates the action and shows it in the action list

#### Scenario: Update or change action status
- **WHEN** an authorized administrator updates an action name or changes its enabled status
- **THEN** the system saves the change and shows the updated action

### Requirement: Admin can manage permissions per application
The system SHALL allow an authorized administrator to create, list, and delete permissions for an application.

#### Scenario: Create permission
- **WHEN** an authorized administrator selects a resource and action for an application
- **THEN** the system creates the permission and shows it in the application's permission list

#### Scenario: Delete permission
- **WHEN** an authorized administrator deletes an existing permission
- **THEN** the system removes the permission and no longer shows it in the permission list

### Requirement: Admin can manage roles and role-permission bindings
The system SHALL allow an authorized administrator to manage roles within an application and bind or revoke permissions for a role.

#### Scenario: Create or update role
- **WHEN** an authorized administrator creates a role or updates a role name within an application
- **THEN** the system saves the role and shows it in the application's role list

#### Scenario: Change role status
- **WHEN** an authorized administrator disables or enables a role
- **THEN** the system updates the role status and shows the new status

#### Scenario: Bind and revoke role permission
- **WHEN** an authorized administrator binds or revokes a permission for a role
- **THEN** the system updates the role's permission bindings and shows the current bindings

### Requirement: Admin can view audit logs
The system SHALL provide a read-only audit log view for authorized administrators to inspect audit events.

#### Scenario: View audit logs
- **WHEN** an authorized administrator opens the audit log view
- **THEN** the system displays audit events with action, outcome, subject, target, detail, and time

#### Scenario: Filter audit logs
- **WHEN** an authorized administrator applies supported filters
- **THEN** the system displays only matching audit events

#### Scenario: Filter audit logs by time range
- **WHEN** an authorized administrator applies an occurred time range filter
- **THEN** the system displays only audit events within that time range

#### Scenario: Paginate audit logs
- **WHEN** an authorized administrator navigates audit log pages
- **THEN** the system displays the requested page of audit events without changing the active filters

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

### Requirement: Admin list views support pagination
The system SHALL provide pagination controls for main admin list views.

#### Scenario: Paginate users list
- **WHEN** an authorized administrator navigates the users list pages
- **THEN** the system displays the requested page of users and the total count

#### Scenario: Paginate applications list
- **WHEN** an authorized administrator navigates the applications list pages
- **THEN** the system displays the requested page of applications and the total count

#### Scenario: Paginate credentials list
- **WHEN** an authorized administrator navigates an application's credentials list pages
- **THEN** the system displays the requested page of credentials and the total count

#### Scenario: Paginate role-permission bindings
- **WHEN** an authorized administrator navigates a role's permission bindings list
- **THEN** the system displays the requested page of bindings and the total count

#### Scenario: Paginate user role assignments
- **WHEN** an authorized administrator navigates a user's role assignment list
- **THEN** the system displays the requested page of assignments and the total count

#### Scenario: Paginate application resource role permission tables
- **WHEN** an authorized administrator navigates application resources, roles, or permissions tables
- **THEN** the system displays the requested page of items and the total count

#### Scenario: Paginate actions list
- **WHEN** an authorized administrator navigates the actions list pages
- **THEN** the system displays the requested page of actions and the total count

### Requirement: Admin selectors use complete reference data
The system SHALL load complete reference data for admin selectors and label mappings instead of a fixed truncated request.

#### Scenario: Application detail selectors include all options
- **WHEN** an authorized administrator opens application detail selectors for resources, actions, or permissions
- **THEN** the system provides the complete available options, not limited to a single fixed-size page

#### Scenario: User role assignment selectors include all options
- **WHEN** an authorized administrator assigns roles to a user
- **THEN** the system provides complete application and role options for selection and label mapping
