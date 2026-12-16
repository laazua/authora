# Spec Delta

## MODIFIED Requirements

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
