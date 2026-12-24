# config Specification (delta)

## ADDED Requirements

### Requirement: The cold storage settings
The configuration SHALL carry `[storage] cold_url` (`TESTORAMA_STORAGE_COLD`; `storage_cold`
in the config dir) with the two forms of the storage URL and no default: unset means no
cold tier. It SHALL be boot-time like the storage URL: a reload never re-points a running
process, a changed value is listed as pending a restart, and exports redact it the same
way. A malformed value, or a cold root equal to, inside or around the hot root, SHALL fail
the boot naming the key and the env. A runtime settings write that changes it SHALL be
refused while any object is cold.

The retention settings SHALL carry `cold_after_days`
(`TESTORAMA_RETENTION_COLD_AFTER_DAYS`), a non-negative integer, default 14, where 0 stops
new moves. A negative or non-integer value SHALL be refused at the load that reads it. The
key is global: a project's retention block SHALL refuse it.

#### Scenario: No cold root
- **WHEN** neither key is set
- **THEN** the server boots and behaves as before this change

#### Scenario: One store named twice
- **WHEN** `cold_url` names the hot root, a directory inside it or a prefix around it
- **THEN** the boot fails naming `storage.cold_url` and `TESTORAMA_STORAGE_COLD`

#### Scenario: Zero stops the moves
- **WHEN** `cold_after_days` is 0 and some objects are already cold
- **THEN** no object moves, and the cold ones are still served and still deleted at their
  retention age

#### Scenario: A project cannot set the age
- **WHEN** `projects/checkout.yaml` carries `cold_after_days` in its retention block
- **THEN** the load is refused naming the file and the key
