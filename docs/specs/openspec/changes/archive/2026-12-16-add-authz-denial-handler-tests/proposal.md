# Proposal

## Why

Security requirements demand explicit denial coverage, but handler-level unauthenticated (401) cases are mostly untested.

## What Changes

- Add handler tests asserting 401 when subject is missing for subject-required handlers (user admin actions and credential management actions).
- No production behavior change.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None (test-only; no spec-level behavior change).

## Impact

- **Backend tests**: `backend/internal/handler/handler_test.go`.
- **No API/DB/runtime product changes**.
