# Tasks

## 1. Data model and migration

- [x] 1.1 Add PostgreSQL migration for `users` and `user_sessions` (or equivalent) including unique username, password hash, status, token hash/expiry/revocation fields, and lookup indexes; verify migration applies on a clean database.
- [x] 1.2 Add repository/data access interfaces and GORM-backed implementations for user and session persistence; verify integration tests cover create user, find by username, create session, revoke session, and revoke all user sessions.

## 2. Authentication domain and service

- [x] 2.1 Implement password hashing/verification (argon2id) behind an interface; verify unit tests cover correct/incorrect password and hash output is non-reversible/non-empty.
- [x] 2.2 Implement token generation (opaque random), token hashing, and session lifecycle service (login, refresh with rotation, logout, disable-user revocation, reuse detection); verify unit tests cover login success/failure, disabled login rejection, refresh rotation, refresh reuse revocation, logout revocation, and disable-all-sessions.
- [x] 2.3 Add an operator bootstrap command/path to create the first admin user (no public API); verify a documented command creates a user record with a hashed password.

## 3. HTTP API and middleware

- [x] 3.1 Implement auth handlers for `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, and `GET /api/v1/auth/me` with DTO validation and generic 401 errors; verify API tests cover success and failure responses (including no account-enumeration message).
- [x] 3.2 Implement authentication middleware that resolves Bearer access tokens to a trusted subject context and enforces 401 for missing/invalid/expired/revoked tokens; verify API tests cover protected-route access, missing token, invalid token, and revoked-session token.
- [x] 3.3 Update OpenAPI contract for the new auth endpoints/schemas/errors and document the bootstrap command; verify OpenAPI matches handler behavior and the documented bootstrap command runs as written.

## 4. Audit and abuse protection

- [x] 4.1 Record audit events for login success/failure, logout, refresh success, refresh reuse detection, and disable-triggered session revocation (no secrets); verify tests assert audit records are created with action/outcome/subject-or-target context.
- [x] 4.2 Add minimal rate limiting for login and refresh endpoints (configurable defaults); verify tests cover limit-exceeded responses without leaking sensitive details.

## 5. Integration verification

- [x] 5.1 Run end-to-end API flow verification (login -> me -> refresh -> me -> logout -> rejected refresh/reuse case) against a test database; verify all acceptance scenarios pass.
- [x] 5.2 Run project checks for changed scope (`gofmt`, `go vet`, `go test ./...`, `go build ./...`, frontend build if touched, migration check) and `openspec validate --change add-auth-baseline --strict`; verify all commands pass.

## Workflow follow-up

- Archive the change after implementation, review, and spec sync are complete.
- Verify the archived change and main spec state.
