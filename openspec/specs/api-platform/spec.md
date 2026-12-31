# api-platform Specification

## Purpose

Cross-cutting laws of the public HTTP API: version resolution and deprecation signaling, the fixture gate, and the one testrun/testcase vocabulary over every plane.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `api-versioning` — 3 requirements — version resolution, the fixture gate, deprecation signaling
- `api-vocabulary` — 1 requirement — the testrun/testcase vocabulary across the public surface
## Requirements
### Requirement: Version resolution
Every API request SHALL resolve an effective version (header > key pin > project default >
latest), echo it in the response, and reject unknown versions with a supported list.

#### Scenario: Preview via header
- **WHEN** a request sends Testorama-Version with a supported version
- **THEN** the response is served and echoed at that version without changing the key pin

### Requirement: Fixture gate
CI SHALL canonically compare golden responses per supported version; any diff without a
new dated version fails the build.

THE ALPHA AMENDMENT (the owner's ruling of 2026-12-02, verbatim: "We
are in alpha without customer, just add breaking api changes"), added
after the sentence above, which it amends while the product is in
alpha: a breaking change SHALL land in every version (no field gated by
version, no shaper, no dated version cut) and the
goldens of EVERY version SHALL regenerate carrying it, under review:
the regen is the test's own remedy, run focused on the gate, and its
diff is read line by line in the review (the diff is exactly the
change's own lines, nothing else). From the FIRST CUSTOMER the earlier
law returns: a
dated version is frozen, a breaking change cuts a new dated version,
and the earlier versions' goldens stay as cut. The amendment changes
the remedy for an intentional change, never the comparison: the gate
compares exact shapes at every version, the dated ones with the rolling
`latest`, and its red-probe SHALL keep proving the gate reds.

#### Scenario: Accidental shape change
- **WHEN** a response field changes without a version bump
- **THEN** the fixture test fails

#### Scenario: An intentional breaking change in alpha
- **WHEN** a change alters a response shape at every version while the
  product is in alpha
- **THEN** no dated version is cut and no field is gated; the goldens
  of every version regenerate through the gate's own `-update-golden`
  under a focused run, the diff is exactly the change's own lines,
  nothing else, and the review reads it before the landing

#### Scenario: The regen touches nothing else
- **WHEN** the goldens regenerate
- **THEN** the run is focused on the gate's name, and the diff names
  only the golden files under `testdata/apiversion/`: the OpenAPI
  artifact and the documents golden, which read the same flag, are not
  rewritten by it

#### Scenario: The gate still bites after the amendment
- **WHEN** a golden's regenerated line is reverted and the gate runs
- **THEN** that version's subtest reds naming the missing key, and the
  red-probe (an injected rename or added field) still reds as before

#### Scenario: The API reference states the alpha law
- **WHEN** the OpenAPI description of the versions endpoint is read
- **THEN** it says a breaking change lands in every version in alpha,
  never that shape changes cut a new dated version

### Requirement: Deprecation signaling
Deprecated versions SHALL be signaled via response headers (Testorama-Version-Deprecated
with sunset date); keys pinned to removed versions floor to the oldest supported version
with a floor header and admin notice.

#### Scenario: Sunset approaching
- **WHEN** a key is pinned to a version inside its sunset window
- **THEN** responses carry the deprecation header and the admin dashboard lists the pin

### Requirement: One vocabulary across the public surface
The HTTP API, SSE topics, event names, auth scopes, and OpenAPI SHALL use
testrun/testcase naming matching the UI URLs and CLI, with no legacy aliases.

#### Scenario: Full rename, no alias
- **WHEN** a client calls GET /api/v1/projects/{p}/testruns
- **THEN** it lists test runs, GET on the retired pre-rename path returns 404 (no
  redirect, no alias), and /testruns/{id}/report serves the viewer

### Requirement: The detector.rules wire method

The host SHALL define the capability `provider:triage.rules` (plugin API
1.3.0, the `triage` resource's `rules` qualifier) gating ONE new
host-to-plugin request, `detector.rules`, SHALL call it once per process
spawn after `initialized` for a plugin whose manifest declares the
capability and whose negotiation is at least 1.3.0, with the params
`{}` and under the default call budget, and SHALL accept an answer of at
most 4 MiB shaped `{"rules": [{"key", "messageRe", "traceRe"}]}` with
at most 100 entries, each `key` matching
`^[a-z0-9][a-z0-9-]{0,63}$` and unique in the answer, each regex at
most 2 KiB and compiling under the host's engine, and the pair never
both empty. A rule SHALL carry no name and no description: the host
stores and shows neither (a proposal is known by its key and shown by
its plugin id and key), so neither is taken. No project, org, case,
result or defect identifier SHALL cross the wire in either direction.
The host SHALL refuse the WHOLE answer, write `plugin.rules_rejected`
naming the field, and ask nothing more of the plugin for that spawn,
when the answer is structurally garbage (over the cap, not an object,
`rules` absent, null or not a list, over 100 entries, a duplicate or
malformed key) or when an entry carries a REFUSED
FIELD by presence (`name`, `description`, `targetDefectId`, `target`,
`defectId`, `mode`, `autoMerge`, `priority`); it SHALL drop only the
ENTRY for content garbage (a non-compiling or over-long regex, an empty
pair), count the drops in one rate-limited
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

- **WHEN** an entry carries `name` (or `description`, `targetDefectId`, `target`, `defectId`, `mode`, `autoMerge`, `priority`)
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

### Requirement: The opaque 500 names its correlation id in one sentence
An error the API answers as an opaque 500 SHALL be opaque and SHALL carry
its correlation id in the one sentence every writer shares: `internal
error; quote correlation id <id> when reporting this`, the id an
alphanumeric string the server logs under `correlationId`. The web shell
reads the id from that sentence and shows it as sent until the envelope
carries it as a field.

#### Scenario: The one error writer
- **WHEN** the server's one error writer answers an opaque error
- **THEN** the answer is status 500, error `internal`, and a message of
  exactly that sentence with an alphanumeric id; a reworded sentence fails
  the pin

#### Scenario: The project list's internal error
- **WHEN** the project list is forced to an internal error on its route
- **THEN** the answer is the same sentence, and the web shell's copy for
  that answer shows the id the sentence carries

#### Scenario: An upload's internal error
- **WHEN** an upload is forced to an internal error on its route, on the
  same broken-schema server
- **THEN** the answer is the same sentence from the third writer, so a
  reworded sentence in any one of the three writers fails the pin

### Requirement: The API reference states an attachment read's answers
The OpenAPI artifact SHALL describe, on every route that streams an
attachment's bytes by the report's attachment read, the read's answers by
cause: the bytes; the placeholder 404 `report-attachment-unavailable` for
an object the storage does not have; 503 `storage-slow` with
`Retry-After` for a storage that did not answer (never a 500 for a slow
storage); and 503 `storage-cold-unavailable` for a file the cold storage
would have to answer for while it is away. The artifact SHALL be regenerated by its generator and never
edited, the dated docs copy beside it recut with it, and the golden SHALL
stay green.

#### Scenario: An attachment stream's entry names the answers
- **WHEN** the OpenAPI description of the result-scoped attachment
  stream is read from the generated artifact
- **THEN** it names the placeholder for an absent object and the 503
  `storage-slow` with `Retry-After` for a storage that did not answer,
  and the 503 `storage-cold-unavailable` for a cold storage that is away;
  with the description left at the bytes alone the pin reds, and with
  the artifact or the dated docs copy edited by hand the golden reds
  (red)

