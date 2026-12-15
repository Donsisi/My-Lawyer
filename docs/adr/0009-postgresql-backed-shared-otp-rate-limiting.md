# ADR-0009: PostgreSQL-backed Shared OTP Rate Limiting

- **Status:** Accepted
- **Date:** 2026-12-15
- **Deciders:** Product owner, lead architect
- **Related:** Architecture Blueprint sections 5.3 and 6; S-01 OTP rate-limit hardening; `identity.otp_request_ledger`

## Context

The OTP request budget was initially held in an in-process Go map. S-01 separated request accounting from challenge state so deleting or expiring a challenge no longer resets the request budget. That fix remains process-local: a backend restart loses the budget, separate backend instances do not share it, and the map has no bounded lifecycle.

The project already defines PostgreSQL 16 as its target relational database and plans the `identity.otp_request_ledger` table. The local development Compose stack includes PostgreSQL 16 with a named persistent volume and Redis 7. The current Redis service has no persistence volume or explicit persistence configuration in the Compose file. No database driver, schema, migration, or persistence adapter currently exists in the Go core.

OTP throttling is a security control. Its decision must be consistent across backend instances and must not silently fall back to weaker process-local enforcement when the shared store is unavailable.

## Decision

1. PostgreSQL 16 is the authoritative shared store for OTP request-rate accounting. Redis will not be used as the source of truth for OTP quotas or cooldowns.
2. Persist request accounting independently from the OTP challenge lifecycle, using the identity module's `otp_request_ledger` table. Challenge expiration, deletion, successful verification, or attempt exhaustion must not reset the request budget.
3. Enforce quota and cooldown updates atomically in PostgreSQL. Concurrent requests from different backend instances must not collectively exceed the configured budget. The implementation must use a transaction or single atomic SQL operation with appropriate row-level concurrency control; a read-then-write sequence without serialization is prohibited.
4. Preserve the current policy unless a separate approved decision changes it:
   - Maximum 3 OTP requests per normalized mobile identifier in a 15-minute window.
   - Minimum 60-second cooldown between requests.
   - Maximum 5 verification attempts per challenge.
5. The shared-store check must complete before dispatching an OTP. If PostgreSQL is unavailable or the quota decision cannot be completed reliably, the request fails closed: no OTP is dispatched and no in-memory fallback is permitted.
6. Quota accounting is separate from challenge state. The implementation must define conservative behavior for delivery failures and ambiguous SMS-provider outcomes; an ambiguous outcome must not permit an attacker to obtain extra sends by repeatedly retrying. This delivery-outcome policy must be covered by tests and documented in the implementation.
7. Expired ledger records must have a bounded retention and cleanup strategy. Cleanup must not delete an active window or reset a live quota. Avoid storing a raw mobile number as the ledger key where a keyed pseudonymous identifier can meet lookup requirements; key rotation and migration must be addressed if this approach is used.
8. Redis remains available for other suitable ephemeral/cache workloads, but it is not part of the authoritative OTP rate-limit path.

## Alternatives considered

| Option | Why not selected |
|---|---|
| Process-local in-memory map | Lost on restart, not shared across instances, and requires bounded eviction. |
| Redis as authoritative limiter | Adds a second source of security-critical state; current local Compose configuration does not establish durable persistence. Could be reconsidered with an explicit operational and durability design. |
| PostgreSQL as authoritative ledger | Selected: already part of the target architecture, durable in the local Compose stack, and supports atomic cross-instance updates. |

## Consequences

**Positive**
- OTP request budgets survive backend restarts.
- All backend instances consult the same authoritative quota state.
- Atomic database operations prevent concurrent instances from independently granting the same remaining quota.
- No additional infrastructure dependency is introduced for OTP throttling.

**Negative / risks**
- OTP request admission depends on PostgreSQL availability; failures deny OTP dispatch. This is intentional fail-closed behavior.
- Database transactions and contention add latency to OTP requests. Keep the ledger operation narrow and index its lookup key.
- Ledger rows require retention and cleanup to prevent unbounded growth.
- SMS delivery and database accounting cannot be made one atomic distributed transaction. The implementation must handle provider timeouts and ambiguous outcomes conservatively.
- The current Go core has no persistence integration; schema, migration, driver, repository, and tests are implementation work, not completed by this ADR.

## Implementation acceptance criteria

- Two independently running OTP service instances sharing one PostgreSQL database enforce one combined per-mobile budget.
- A backend restart does not reset an active request window or cooldown.
- Concurrent requests cannot exceed the configured maximum.
- Challenge deletion, expiry, successful verification, and max-attempt cleanup do not reset request accounting.
- PostgreSQL unavailability prevents OTP dispatch; there is no in-memory fallback.
- Expired ledger data is cleaned according to a bounded retention policy without affecting active windows.
- Tests cover successful delivery, definite delivery failure, and ambiguous provider outcomes.
- The implementation is migrated and tested without logging raw OTPs, raw mobile identifiers, or secrets.

## Revisit triggers

- PostgreSQL availability or latency causes OTP admission failures above the service SLO for two consecutive reporting periods.
- Measured ledger contention causes OTP admission p95 latency to exceed the agreed authentication latency budget.
- The system introduces a separately operated, durable shared rate-limit service with documented atomicity, failover, and recovery guarantees.
- The OTP policy changes, including request count, window duration, cooldown, or identifier normalization.
