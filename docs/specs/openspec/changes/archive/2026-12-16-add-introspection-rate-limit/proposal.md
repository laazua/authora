# Proposal

## Why

`POST /api/v1/auth/introspect` is a public endpoint (service-credential authenticated) with no rate limiting, unlike login and refresh. This leaves it exposed to credential brute force and request flooding.

## What Changes

- Apply IP-based rate limiting to the introspection endpoint, consistent with existing login/refresh limiter.
- Default limit: 60 requests per minute per IP; over-limit returns 429 `too_many_requests`.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `service-credentials`: Add rate-limiting requirement for the introspection endpoint.

## Impact

- **Backend**: router wiring and limiter injection (reuse existing `middleware.RateLimit`).
- **API/Docs**: document 429 response for introspection.
- **Security**: reduces brute-force/flood risk; in-memory per-instance limit (same as existing).
