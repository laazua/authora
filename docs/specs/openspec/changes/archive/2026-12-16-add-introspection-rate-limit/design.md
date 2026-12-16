# Design

## Context

See `proposal.md`. Introspection (`POST /api/v1/auth/introspect`) has no limiter. Login/refresh use in-memory per-IP fixed-window `middleware.RateLimit` wired via server dependencies.

## Goals / Non-Goals

**Goals:**
- Rate limit introspection with existing middleware pattern.
- Return 429 when exceeded.

**Non-Goals:**
- Distributed/Redis limiter, per-client_id limiter, audit/response semantic changes.

## Decisions

### 1) Reuse existing middleware (IP, fixed window)
- **Decision:** Add `IntrospectLimiter` dependency (gin.HandlerFunc) using `middleware.RateLimit(60, time.Minute)`; apply to introspection route group.
- **Rationale:** Minimal, consistent with login/refresh; no new deps.
- **Alternative:** Redis/global limiter or per-client_id key.

## Risks / Trade-offs

- [Per-instance/in-memory] counters reset on restart and are per process → acceptable (matches existing); gateway can add global limit.
- [NAT sharing] IP-based may throttle shared backends → 60/min chosen as moderate default.

## Migration Plan

1. Wire limiter in server/main.
2. Update OpenAPI/docs.
3. Add/adjust tests.

## Open Questions

- None.
