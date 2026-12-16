# Proposal

## Why

Authora already exposes authentication and authorization APIs, but there is no official contract for how business applications integrate with them. `docs/architecture.md` defers application integration method, token format, SSO, and service-to-service authentication to OpenSpec, leaving integrators without a stable, reviewable source of truth.

## What Changes

- Define a normative application integration contract for existing Authora capabilities (no new protocol or endpoint).
- Document the supported integration surface: `/api/v1/auth/login|refresh|logout|me`, `/api/v1/authz/check`, and `/api/v1/authz/me/permissions`.
- Define caller responsibilities and trust boundaries (server-side enforcement, default deny, no trust in client-submitted identity/roles).
- Define integration error semantics (401/403/400) and permission-snapshot caching boundaries.
- Add a developer-facing integration guide at `docs/integration.md`.

## Capabilities

### New Capabilities

- `app-integration`: Normative contract for how business applications authenticate subjects and enforce Authora authorization using existing APIs.

### Modified Capabilities

- None.

## Impact

- **Specs**: New `specs/app-integration/spec.md` delta defining integration guarantees.
- **Docs**: New `docs/integration.md`; may cross-reference existing API/security docs.
- **Code/API**: No code or API behavior changes.
- **Security**: Makes trust boundaries and denial semantics explicit for integrators.
