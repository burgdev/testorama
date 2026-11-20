# tracker-security Specification

## Purpose
TBD - created by archiving change fix-b4-23. Update Purpose after archive.
## Requirements

### Requirement: Tracker tokens resolve only on the declared host

The system SHALL resolve a provisioned tracker token only when the
destination host equals the operator-declared host
(TESTORAMA_TRACKER_<NAME>_HOST, or the file-layer host beside the token);
an undeclared token binds the type's public default host and nothing
else, across process restarts.

#### Scenario: Recreate after restart at a foreign host

- **WHEN** a tracker name with a provisioned token is deleted and, after
  a fresh server start on the same database, recreated at a host other
  than the declared one
- **THEN** the request carries no token

#### Scenario: Downgrade on the same host

- **WHEN** the declared host is reached over http and is not on
  allow_private_hosts
- **THEN** the request is refused

#### Scenario: No host in the refusal

- **WHEN** a token-bearing request is refused
- **THEN** the refusal message names no host
