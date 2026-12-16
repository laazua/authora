# admin-frontend-auth Specification

## Purpose

Provide a minimal authenticated admin frontend shell so users can sign in, keep a valid session, and see their identity and effective permissions.

## Requirements

### Requirement: User can sign in and sign out from the admin UI
The system SHALL provide a login flow that establishes an authenticated session and a logout action that clears the session.

#### Scenario: Successful login
- **WHEN** a user submits valid credentials on the login page
- **THEN** the system establishes an authenticated session and navigates to the protected home view

#### Scenario: Failed login
- **WHEN** a user submits invalid credentials
- **THEN** the system shows an authentication error and does not establish a session

#### Scenario: Logout
- **WHEN** an authenticated user confirms logout
- **THEN** the system clears the local session, calls the logout API, and navigates to the login page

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

### Requirement: Session bootstrap and refresh are automatic
The system SHALL restore a session from a persisted refresh token and retry once after an unauthorized API response.

#### Scenario: Page reload with valid refresh token
- **WHEN** the application loads with a valid persisted refresh token
- **THEN** the system refreshes the session and allows protected routes without requiring credentials again

#### Scenario: Unauthorized response with valid refresh token
- **WHEN** a protected API request fails as unauthorized and a valid refresh token is available
- **THEN** the system refreshes the session once, retries the original request, and continues when refresh succeeds

#### Scenario: Refresh unavailable or invalid
- **WHEN** session refresh fails or no refresh token is available
- **THEN** the system clears the session and redirects the user to the login page

### Requirement: Navigation reflects authorized management areas
The system SHALL show management navigation entries only for areas the current user is authorized to access.

#### Scenario: User has user management permission
- **WHEN** an authenticated user has the `authora/user/manage` permission
- **THEN** the navigation shows the user management entry

#### Scenario: User lacks RBAC management permission
- **WHEN** an authenticated user does not have the `authora/rbac/manage` permission
- **THEN** the navigation hides RBAC management entries

### Requirement: Authenticated home shows identity and effective permissions
The system SHALL display the current user's identity and effective Authora permissions after authentication.

#### Scenario: Load current user context
- **WHEN** an authenticated user opens the protected home view
- **THEN** the system displays the current user identity and the effective permissions returned for the Authora application

### Requirement: Authenticated user can change password from the UI
The system SHALL provide an authenticated UI action for the current user to change their password.

#### Scenario: Successful password change from UI
- **WHEN** an authenticated user submits a valid current password and new password in the change-password dialog
- **THEN** the system confirms success and returns the user to the login page

#### Scenario: Incorrect current password in UI
- **WHEN** an authenticated user submits an incorrect current password in the change-password dialog
- **THEN** the system shows an error and keeps the user on the current page

### Requirement: Authenticated user can manage own sessions from the UI
The system SHALL provide an authenticated UI for a user to view and revoke their own active sessions.

#### Scenario: View own sessions
- **WHEN** an authenticated user opens the sessions page
- **THEN** the system displays the user's active sessions and indicates the current session

#### Scenario: Revoke another session from UI
- **WHEN** an authenticated user revokes a non-current session from the sessions page
- **THEN** the system removes that session from the list and shows a success result

#### Scenario: Revoke other sessions from UI
- **WHEN** an authenticated user confirms revoking other sessions
- **THEN** the system keeps the current session and removes other active sessions from the list
