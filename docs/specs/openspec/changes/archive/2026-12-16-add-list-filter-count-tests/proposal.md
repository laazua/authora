# Proposal

## Why

Recent list features (keyword search, status filter, total counts) were merged without behavioral tests, leaving filtering/count/response-contract logic unprotected against regressions.

## What Changes

- Add backend tests covering list filtering (`q`, `status`) and count/total behavior for affected endpoints.
- Add handler-level tests for invalid status validation and `meta.total` response shape where practical.
- No production behavior change.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None (test-only; no spec-level behavior change).

## Impact

- **Backend tests**: `backend/internal/repository/*_integration_test.go`, `backend/internal/handler/*_test.go` (new), possibly `backend/internal/service/*_test.go`.
- **No API/DB/runtime behavior changes**.
