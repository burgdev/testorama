## ADDED Requirements

### Requirement: The login rate limiter bounds every attempt

The login limiter SHALL count every password attempt (correct or not)
toward its bound, with a known-good (account, IP) exemption for
honest users, so password guessing is bounded.

#### Scenario: Repeated correct guesses

- **WHEN** an attacker submits correct passwords repeatedly from one
  IP
- **THEN** the attempts count toward the limiter bound and are
  eventually refused

### Requirement: Tracker egress is guarded by default

The tracker client SHALL dial through the netguard allowlist by
default (same-host redirects only; no query-string injection into the
base URL), with an operator allowlist for on-prem endpoints.

#### Scenario: A tracker base_url pointing at a private host

- **WHEN** a tracker definition targets a private address outside the
  allowlist
- **THEN** the egress is refused

### Requirement: Blob URLs check tenancy at serve time

A blob URL SHALL serve only while the blob is referenced by a result
visible to the caller's project; revoked or foreign-project references
answer 404.

#### Scenario: A revoked credential's known hash

- **WHEN** a caller whose credential lost files:read requests a blob
  URL they previously saw
- **THEN** the answer is 404

### Requirement: Auth mode none gates on Origin

The none-mode insecure-bind path SHALL reject requests whose Host or
Origin is not the loopback or an explicitly allowed host, so DNS
rebinding cannot drive a local instance.

#### Scenario: A foreign-origin request to a local instance

- **WHEN** a page on an external origin requests an admin endpoint of
  a loopback-bound none-mode instance
- **THEN** the request is refused
