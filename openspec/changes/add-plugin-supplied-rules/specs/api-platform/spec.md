# api-platform Specification (delta)

## ADDED Requirements

### Requirement: The detector.rules wire method

The host SHALL define the capability `provider:triage.rules` (plugin API
1.3.0, the `triage` resource's `rules` qualifier) gating ONE new
host-to-plugin request, `detector.rules`, SHALL call it once per process
spawn after `initialized` for a plugin whose manifest declares the
capability and whose negotiation is at least 1.3.0, with the params
`{}` and under the default call budget, and SHALL accept an answer of at
most 4 MiB shaped `{"rules": [{"key", "name", "description?",
"messageRe", "traceRe"}]}` with at most 100 entries, each `key` matching
`^[a-z0-9][a-z0-9-]{0,63}$` and unique in the answer, `name` present and
at most 80 bytes, `description` at most 400 bytes, both under the
detector text law (no control, line separator, zero-width or
bidirectional character), each regex at most 2 KiB and compiling under
the host's engine, and the pair never both empty. No project, org, case,
result or defect identifier SHALL cross the wire in either direction.
The host SHALL refuse the WHOLE answer, write `plugin.rules_rejected`
naming the field, and ask nothing more of the plugin for that spawn,
when the answer is structurally garbage (over the cap, not an object,
`rules` absent, null or not a list, over 100 entries, a duplicate or
malformed key, a missing `name`) or when an entry carries a REFUSED
FIELD by presence (`targetDefectId`, `target`, `defectId`, `mode`,
`autoMerge`, `priority`); it SHALL drop only the ENTRY for content
garbage (a non-compiling or over-long regex, an empty pair, an unclean or
over-long `name` or `description`), count the drops in one rate-limited
log line per plugin per second, and refuse the answer when every entry
is dropped; an empty `rules` list SHALL be a valid answer (the plugin
proposes nothing that spawn) and SHALL NOT be refused as
every-entry-dropped. The validated set SHALL be stored on the plugin state and
reported through a host hook fired after the spawn's state transition,
carrying the plugin id, the rules and the spawn epoch. A refused answer
SHALL cost the plugin its rules for that spawn and nothing else.

#### Scenario: A rules plugin is asked once per spawn

- **WHEN** a plugin declares `provider:triage.rules` with an api range including 1.3.0 and its process spawns
- **THEN** the host sends `detector.rules` with params `{}` after `initialized`, stores the validated set, and fires the hook once with the spawn's epoch

#### Scenario: The request carries no identity

- **WHEN** the host sends a `detector.rules` request
- **THEN** its params are `{}`, and no project, org, case, result or defect identifier is sent

#### Scenario: A target field refuses the whole answer

- **WHEN** an entry carries `targetDefectId` (or `target`, `defectId`, `mode`, `autoMerge`, `priority`)
- **THEN** the answer is refused, the audit row `plugin.rules_rejected` names the field, no rule of that spawn is stored, and the plugin keeps its other capabilities

#### Scenario: Content garbage drops one entry

- **WHEN** one of three entries carries a regex that does not compile
- **THEN** the other two are stored, the drop is counted in one rate-limited log line, and the answer is not refused

#### Scenario: An empty list is a valid answer

- **WHEN** a rules plugin answers `{"rules": []}`
- **THEN** the answer is accepted, nothing is refused or dropped, the empty set is stored and reported through the hook, and the booking writes nothing

#### Scenario: A plugin below 1.3.0 is never asked

- **WHEN** a plugin declares the capability but negotiates 1.2.0
- **THEN** `detector.rules` is never called, a warning names the negotiated version, and the plugin loads as before

#### Scenario: The protocol reference carries the method

- **WHEN** the protocol artifacts are regenerated from source
- **THEN** `schemas/plugin-protocol.v1.json` and the plugins reference list `detector.rules` under `provider:triage.rules`, since 1.3.0, and the drift test is green

#### Scenario: The bump carries the deprecation's removal

- **WHEN** a manifest declaring `provider:results.format` negotiates a plugin API below 1.1.0 on the 1.3.0 host
- **THEN** the spawn is refused with the deprecation named, `importFormats.list` is never called, and a first-party format plugin (range `>=1.0.0 <2.0.0`) negotiates the current version and registers its formats through `format.describe` as before
