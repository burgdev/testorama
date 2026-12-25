# config Specification (delta)

## MODIFIED Requirements

### Requirement: Config precedence
Effective config SHALL resolve defaults < config dir < env < DB overrides, with DB
overrides visibly marked; invalid files keep last-good with an alarm event.

#### Scenario: Invalid YAML pushed
- **WHEN** a config file fails validation on reload
- **THEN** the previous config stays active, an alarm event and audit entry are emitted

#### Scenario: A malformed projects.yaml
- **WHEN** `projects.yaml` fails its validation at boot, or fails on a later reload
- **THEN** the boot fails naming the file, the line and the entry and no server starts; on a reload the last-good snapshot is kept (the declarations last applied stand in the database), with the alarm event and the audit entry of the rejected reload

#### Scenario: The access-grace key resolves and refuses
- **WHEN** retention.yaml sets `access_grace_days: 30`, the environment carries
  `TESTORAMA_RETENTION_ACCESS_GRACE_DAYS=0`, and a later reload reads the file's
  key as `-1`
- **THEN** the env wins (the grace off, the age-only ladder), and the reload with
  `-1` keeps the last-good view with the alarm event and the audit entry — the
  key is validated non-negative (0 is legal; a negative or non-integer value is
  not), like every retention knob, at the load that reads it
