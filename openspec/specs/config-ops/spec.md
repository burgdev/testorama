# config-ops Specification

## Purpose
TBD - created by archiving change add-auth-config. Update Purpose after archive.
## Requirements

### Requirement: Config precedence
Effective config SHALL resolve defaults < config dir < env < DB overrides, with DB
overrides visibly marked; invalid files keep last-good with an alarm event.

#### Scenario: Invalid YAML pushed
- **WHEN** a config file fails validation on reload
- **THEN** the previous config stays active, an alarm event and audit entry are emitted


### Requirement: Secrets lifecycle
Secret-typed settings SHALL never appear in exports or snapshots and are re-provisioned
after restore; doctor lists missing secrets post-restore.

#### Scenario: Export contains no secrets
- **WHEN** `testorama config export` runs
- **THEN** no secret-typed value appears in the output
