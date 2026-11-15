# auth-tenancy Specification

## ADDED Requirements

### Requirement: Known-good pairs outlive idle sessions

The system SHALL keep a known-good address pair's account-block
exemption for the session lifetime (30 days) and SHALL evict
oldest-first under map pressure, never by whole-map wipe.

#### Scenario: The idle-session return

- **WHEN** a pair succeeded from address A, the account is later
  drained from address B, and a login arrives from A past the old
  30-minute TTL
- **THEN** the login from A succeeds
