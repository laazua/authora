# Proposal

## Why

Authora can authenticate platform users but cannot decide whether an authenticated subject is allowed to perform an action on an application resource. Without an RBAC model and server-side decision path, protected APIs cannot enforce least privilege or default deny.

## What Changes

- Introduce core RBAC entities: Application, Resource, Action, Permission, Role, RolePermission, and UserRoleAssignment.
- Introduce server-side authorization decisions for `subject + application + resource + action` with default deny.
- Add authenticated management APIs for RBAC entities and bindings, protected by RBAC permissions (no "logged-in means admin").
- Add bootstrap/seed support for the system `authora` application and initial administrator assignment.
- Add authorization audit events, database migrations, OpenAPI updates, and allow/deny tests.

## Capabilities

### New Capabilities
- `rbac-authorization`: Application-scoped RBAC management and server-side authorization decisions for protected resources and actions.

### Modified Capabilities
- None.

## Impact

- **Backend**: domain/service/repository/handler/middleware for RBAC entities, assignment, and decision checks; bootstrap command extension.
- **Database**: PostgreSQL migrations for RBAC tables, constraints, indexes, and audit records.
- **API**: New `/api/v1` RBAC management and authorization-check endpoints; OpenAPI update.
- **Security**: Default deny, server-side enforcement, cross-application/cross-user denial tests, audit of management changes.
- **Out of scope**: Organization/tenant scope, menu model, ABAC/policy engine, permission caching, SSO/external app ticketing.
