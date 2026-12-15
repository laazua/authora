# Spec Delta

## ADDED Requirements

### Requirement: Navigation reflects authorized management areas
The system SHALL show management navigation entries only for areas the current user is authorized to access.

#### Scenario: User has user management permission
- **WHEN** an authenticated user has the `authora/user/manage` permission
- **THEN** the navigation shows the user management entry

#### Scenario: User lacks RBAC management permission
- **WHEN** an authenticated user does not have the `authora/rbac/manage` permission
- **THEN** the navigation hides RBAC management entries

## MODIFIED Requirements

### Requirement: Protected routes require an authenticated session
The system SHALL prevent unauthenticated access to protected admin routes and SHALL prevent access to permission-gated routes when the current user lacks the required Authora permission.

#### Scenario: Unauthenticated visit to protected route
- **WHEN** an unauthenticated user navigates to a protected route
- **THEN** the system redirects the user to the login page

#### Scenario: Authenticated visit to login
- **WHEN** an authenticated user navigates to the login page
- **THEN** the system redirects the user to the protected home view

#### Scenario: Authenticated user lacks required permission
- **WHEN** an authenticated user navigates to a route that requires an Authora permission the user does not have
- **THEN** the system blocks access to the route and shows an access denied result
