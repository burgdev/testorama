# plugins Specification (delta)

## ADDED Requirements

### Requirement: The detector provider capability and manifest declaration

The system SHALL define the capability `provider:triage.detector` (plugin API 1.2.0, a new `triage` resource in the registry) gating the wire methods `detector.describe` and `detector.detect`, and SHALL require a manifest declaring it to list its detectors under `detectors:` as `{id, types}` entries whose `types` are `{name, role}` objects (the name `plugin:<slug>` shaped, the role `primary` or `suggest`), so type ownership and role are known at load time before any process speaks.

#### Scenario: A manifest declares a detector

- **WHEN** a manifest declares `provider:triage.detector` with `detectors: [{id: failing-file, types: [{name: plugin:failing-file, role: primary}]}]` and an api range including 1.2.0
- **THEN** the manifest loads, the capability appears in the generated protocol reference, and the type `plugin:failing-file` is owned by this plugin even while its process is down

#### Scenario: A declared type is owned and has a role before it is described

- **WHEN** a plugin declares `plugin:failing-file` with role `primary` and its process has not yet answered `detector.describe`
- **THEN** the type is owned, its role is `primary`, and its confidence is unknown and treated as `medium` until a describe answers

#### Scenario: The declaration is required with the capability

- **WHEN** a manifest declares the capability but no `detectors:` entry
- **THEN** the load refuses with an error naming the missing key

#### Scenario: An existing plugin keeps loading

- **WHEN** a plugin whose api range is `>=1.0.0 <2.0.0` and which declares no detector capability loads on the 1.2.0 host
- **THEN** it loads exactly as before

### Requirement: The describe contract is validated against the manifest

The system SHALL call `detector.describe` once per process spawn and SHALL refuse any result whose detector ids or type names differ from the manifest's declaration, whose `needs` leave the vocabulary `status | message | trace | stable_key`, whose role is not `primary` or `suggest` or differs from the manifest's role for that type, whose confidence is not `high` or `medium`, whose generation is empty or not `[A-Za-z0-9._-]{1,32}`, whose `name` exceeds 80 bytes, whose `description` or `warning` exceeds 400 bytes, whose `name`, `description` or `warning` holds a control or bidirectional override character, whose `configSchema` does not compile or exceeds 16 KiB, or that carries a `refines` edge.

#### Scenario: A described type outside the manifest

- **WHEN** a plugin describes `plugin:other` while its manifest declares only `plugin:failing-file`
- **THEN** registration fails with a protocol error, the plugin is not served for detection, an audit row is written, and its declared types read unavailable

#### Scenario: A type owned by another plugin

- **WHEN** two loaded plugins both declare `plugin:dup`
- **THEN** among the loaded manifests the plugin whose id sorts first owns it, the other reads `conflict`, and a reload never flips the owner

#### Scenario: The owner is removed

- **WHEN** the owning plugin's manifest leaves the plugin directory and the host reloads, with no settings edit
- **THEN** the sort is recomputed over the remaining manifests, the former loser owns the type, an audit row `detector.plugin.owner_changed` is written, and facts stored under the removed owner's producer id never match under the new owner's

#### Scenario: Describe text is bounded and clean

- **WHEN** a describe result carries a 500-byte `description`, or a `name` containing a newline or a right-to-left override character
- **THEN** registration refuses with a protocol error naming the field

#### Scenario: A plugin cannot claim a refinement edge

- **WHEN** a describe result carries `refines: ["top"]` on a type
- **THEN** registration refuses with a protocol error naming the field

### Requirement: A plugin detector's config is stored under a derived key and validated against its schema

The system SHALL store a plugin detector's config in the policy's `detectors{}` map under the derived key `p-` followed by the first 16 lowercase hex characters of the SHA-256 of `<pluginId>/<detectorId>` (a key inside the existing `[a-z0-9-]` grammar, so no migration and no edit to the grammar check), SHALL resolve the key back to its detector through the current describe snapshot, SHALL validate a saved value against the detector's described `configSchema` when one is known, SHALL validate a stored value against that schema at grouping time when a schema becomes known only later, refusing the group unsent rather than running the detector on its defaults, and SHALL keep a key whose plugin is gone as an inert, grammar-valid entry.

#### Scenario: Two plugins with the same detector id

- **WHEN** plugins `acme.one` and `acme.two` each describe a detector `failing-file` and a project configures both
- **THEN** the two configs are stored under two different derived keys and neither overwrites the other

#### Scenario: An invalid config is refused at save

- **WHEN** a policy saves a config that violates the detector's described `configSchema`
- **THEN** the save is refused with a 400 naming the violation

#### Scenario: A stored config that fails a later describe

- **WHEN** a stored config was saved while the detector described no schema, and a later describe arrives with a schema the value fails
- **THEN** the group is refused unsent, its `(org, producer)` record reads `error` with detail `config-invalid`, no breaker counts, nothing reaches the plugin, and no read-time step drops the value silently

#### Scenario: A removed plugin's key is inert

- **WHEN** a stored policy holds a derived key whose plugin is no longer loaded
- **THEN** the policy still validates and saves, and the value is never sent to any process

### Requirement: A described config schema resolves no external reference

The system SHALL compile a described `configSchema` hermetically: a `$ref` naming a file or a URL, or a remote `$schema`, SHALL be refused with the describe rejected (the plugin follows the restarting-then-disabled arc), and the host SHALL read no file and make no request on a plugin's behalf; a reference inside the schema SHALL resolve; the schema text SHALL be bounded before it is parsed.

#### Scenario: A schema references a local file

- **WHEN** a described `configSchema` carries `$ref: file:///etc/hostname`
- **THEN** the describe is refused, the audit row names the external reference without any character of the file, and the file is not read

#### Scenario: A schema references a URL

- **WHEN** a described `configSchema` carries a `$ref` to an `http:` or `https:` URL, or a remote `$schema`
- **THEN** the describe is refused and no request is made

#### Scenario: A schema references itself

- **WHEN** a described `configSchema` uses internal `#/` references only, one of them recursive
- **THEN** it compiles within the handshake's timeout

### Requirement: A described config schema is bounded in expansion

The system SHALL refuse, at registration and with the plugin following the restarting-then-disabled arc, a described `configSchema` whose memoized expansion over its subschema and reference graph exceeds 10,000 nodes, counting a reference cycle once; a schema within the bound SHALL compile and validate in time bounded by that expansion. A `$dynamicRef` or `$recursiveRef` keyword SHALL be refused outright: the validator resolves it at validation time, out of the expansion model's reach, and a config schema has no use for dynamic recursion.

#### Scenario: A reference-doubling chain

- **WHEN** a described `configSchema` is a 20-level chain where each level is `allOf` of two references to the next
- **THEN** the describe is refused with the expansion named, and no config is ever validated against it

#### Scenario: A dynamic reference chain

- **WHEN** a described `configSchema` builds its doubling through `$dynamicRef` and `$dynamicAnchor`, so that every static reference lands on a cheap local anchor while the dynamic one lands on the next level
- **THEN** the describe is refused with the keyword named, whatever its computed expansion

#### Scenario: A recursive reference within the bound

- **WHEN** a described `configSchema` uses a recursive internal reference within the bound
- **THEN** it compiles, because the cycle is counted once

### Requirement: The detect wire carries Keys and raw text only

The system SHALL send `detector.detect` requests containing only the fields named in the detector's `needs`, each request identified by a batch-local index `i`, with `message` and `trace` truncated to 16 KiB and `stableKey` to 512 B on a rune boundary, at most 500 requests and 8 MiB per call, and SHALL accept answers whose facts are readable Keys, lawful under the ONE Key law the JS lane also uses (`ValidProducerKey`: non-empty, at most 512 bytes, valid UTF-8), that the host alone hashes under the producer-namespaced domain tag. No result id, project id, org id, case id, defect id, stored hash or domain tag SHALL cross the wire in either direction.

#### Scenario: The request holds no identity

- **WHEN** the host sends a detect call for a group of results
- **THEN** the request JSON contains the detector id, the generation, the config and per-request `i` plus only the declared needs, and contains no result, project, org or case identifier and no hash

#### Scenario: The host hashes

- **WHEN** a plugin answers the Key `failed\nshop.spec.ts\n` for type `plugin:failing-file`
- **THEN** the stored fact is the host's `HostHashKey(type, <pluginId>/<detectorId>, fp_gen, key)` and the plugin never learns the hash

#### Scenario: A decline is not garbage

- **WHEN** a healthy plugin answers `results: []` for a non-empty batch
- **THEN** the batch is `ok`, no facts store, and the park records the negative-fact outcome

### Requirement: One metadata adapter owns the plugin family on the registry

The system SHALL register ONE metadata adapter owning the `plugin:` type-name family on the Detector registry through the prefix-owner slot, answering role, confidence and async placement for each type in the plugin host's current describe snapshot and answering no owner for a name no loaded plugin holds, and SHALL swap the snapshot atomically on every plugin host load, reload, enable and disable without registering or unregistering individual types.

#### Scenario: Placement is the registry's

- **WHEN** the engine asks the registry whether `plugin:failing-file` is sync
- **THEN** the answer is async regardless of the name's prefix, and the type never computes inside the ingest transaction

#### Scenario: A removed type reads unregistered

- **WHEN** a plugin upgrade stops describing a type that a stored policy still enables
- **THEN** the policy still validates and the type classifies `unregistered`, so the declared builtin fallback attaches immediately

### Requirement: The production seam is wired

The system SHALL call `AttachFingerprintHooks` from the server at every plugin host load and reload with one hook per detector of every plugin that declares detectors, whatever the plugin's state, so a type of a plugin that is down or starting is owned and never reads `unregistered`, SHALL unwire the hooks when a reload turns plugins off or a rebuild fails, SHALL make an attach replace only the plugin-hook entries and keep every other producer's outcome (the JS rows' and the unchanged plugin hooks'), SHALL read each hook's liveness from the plugin state on every call rather than caching it at attach, SHALL reset a plugin's per-org triage records when an operator enables it through an explicit call, and SHALL NOT reset them when the plugin crashes and respawns on its own.

#### Scenario: A plugin type matches in production wiring

- **WHEN** a project enables `plugin:failing-file` as its primary and the plugin is running
- **THEN** the consumer's typed pre-pass calls the plugin, stores its facts under the host's hash, and the attach uses them with no test-only attach call

#### Scenario: A down plugin's type is owned

- **WHEN** a project's primary is `plugin:failing-file` and the plugin's process is down or still starting
- **THEN** the type classifies as an unavailable owned type (transient park), never `unregistered`

#### Scenario: An operator's re-arm starts the plugin's records clean

- **WHEN** an operator disables a plugin whose per-org record holds failures and enables it again
- **THEN** the plugin's per-org records are reset before its next call, and its next failure classifies from the plugin's live state

#### Scenario: A crash respawn keeps the per-org count

- **WHEN** a plugin crashes on a call and respawns on its own
- **THEN** every org's consecutive-failure count for it is kept, so an org whose content crashes it three times opens its own breaker before the host's breaker disables it for every tenant

#### Scenario: A reload does not erase another producer's health

- **WHEN** a JS detector row has recorded a failing outcome and a plugin host reload re-attaches the hooks
- **THEN** the JS row's recorded outcome is unchanged

#### Scenario: Disable and enable are seen

- **WHEN** an operator disables a plugin through the admin API and later re-enables it
- **THEN** the next consumer batch skips it while disabled and calls it again once running

### Requirement: Detect calls are grouped per org and minimized

The system SHALL group detect requests by `(org, detector, generation, canonical config hash)`, SHALL include a result only when its project's effective policy names a type that detector owns, SHALL never place results of two orgs in one call, SHALL use the same group call for the seed job (a seed chunk reaches only the detector that owns the seeded type, never every attached plugin; a chunk that finds the plugin's in-flight lock held SHALL defer through a sentinel that stops the pass without writing the completion marker, records no outcome and is not logged as a failure), and SHALL key the triage breaker and the health record per `(org, <pluginId>/<detectorId>)`, one producer id across the owner map, health, breaker and `detector_id`. The bound covers the detect wire only: a plugin's own `torp_` token scopes are operator-granted and separate.

#### Scenario: Org B's plugin never sees org A's failures

- **WHEN** org A enables no plugin type and org B enables `plugin:failing-file`, and both orgs ingest failures in one consumer batch
- **THEN** the plugin receives only org B's failures, in calls that contain no org A result

#### Scenario: Two projects of one org share a call

- **WHEN** two projects of one org enable the same type with the same resolved config
- **THEN** their results ride one call, and a different resolved config splits them into two calls

#### Scenario: The seed job reaches only the owning detector

- **WHEN** a project newly enables `plugin:failing-file` and the seed job derives its window while another plugin `acme.other` is attached and running
- **THEN** only `failing-file`'s detector receives that project's failures, and `acme.other` receives none

#### Scenario: A deferred seed chunk leaves the marker absent

- **WHEN** a seed pass stores chunk 1, then chunk 2 finds the consumer holding the plugin's in-flight lock
- **THEN** the pass stops without writing the completion marker, no outcome is recorded and no failure is logged, and the next tick completes the unit

#### Scenario: One org's failing group does not trip another's circuit or health

- **WHEN** the plugin fails every batch for org A's group and answers org B's group
- **THEN** org A's circuit opens and org B's stays closed, and org B's results classify under org B's own health record, not org A's

#### Scenario: The host breaker is instance-wide

- **WHEN** org A's content makes a plugin hang three consecutive calls
- **THEN** the plugin host disables the plugin for every org, because the host breaker is instance-wide, and every org's types classify `plugin_disabled`

#### Scenario: An operator disables a plugin with calls in flight

- **WHEN** an operator disables a plugin while a batch for one org is written to it and further results arrive
- **THEN** no call of that org counts toward any breaker, no result reads `error`, the abandoned results park transiently, and they are re-asked after the plugin's next successful spawn

### Requirement: Detect calls are concurrent across plugins and serial within one

The system SHALL run the detect calls of different plugins concurrently with a bounded worker set, SHALL allow at most one detect call in flight per plugin, SHALL hold that one-in-flight lock per plugin process at the bridge so the consumer and the seed job share it, SHALL skip the remaining groups of a plugin whose prior call is unanswered or whose batch budget is spent WITHOUT recording any outcome and without touching any breaker (their results park transient, the host breaker counts only the one real hang), SHALL rotate the group start order across batches so the same orgs are not starved, and SHALL cap a plugin's wall time per consumer batch at three call budgets, the determinism probe's call included.

#### Scenario: A hung plugin beside a healthy one

- **WHEN** plugin A never answers and plugin B answers normally for the same consumer batch
- **THEN** plugin B's facts store within B's own call time, the batch takes no longer than A's call budget plus B's time in parallel, and the builtin typed-facts heal is not delayed

#### Scenario: No pile-up on a slow plugin

- **WHEN** a plugin's first call is abandoned at its deadline and two more groups wait for it
- **THEN** the two groups are skipped without being sent, record no outcome, leave their orgs' breakers closed, and the plugin host's hang streak rises by one

#### Scenario: Healthy orgs are not starved or tripped by the cap

- **WHEN** ten orgs each have a group taking 2 s against a 15 s per-plugin cap over several batches
- **THEN** the orgs beyond the cap are skipped with no outcome and no breaker count, the next batch starts where the last stopped, and every org is served within a few batches with every breaker closed

### Requirement: A hung plugin is bounded and its late answer discarded

The system SHALL bound `detector.detect` by the plugin call budget (default 5 s), SHALL NOT extend that deadline on `progress` notifications, SHALL discard any answer arriving after the deadline without storing facts, and SHALL record the outcome `timeout` against the triage breaker and the host's hang streak.

#### Scenario: Progress spam does not keep a call alive

- **WHEN** a plugin sends `progress` notifications every 100 ms during a detect call and never answers
- **THEN** the call times out at the budget

#### Scenario: A late answer is never stored

- **WHEN** a plugin answers a detect call one second after its deadline
- **THEN** no fact from that answer is stored, and the next call to the plugin proceeds normally

#### Scenario: Repeated hangs disable the plugin deterministically

- **WHEN** a plugin hangs on three consecutive calls
- **THEN** the host breaker disables and kills it for every org, its types classify `plugin_disabled`, and the declared builtin fallback attaches immediately instead of a park hour

### Requirement: A nondeterministic plugin is rejected by the determinism probe

The system SHALL, once per `(org, detector)` on the first batch after each process spawn and on every 16th batch after, re-send a sample of at most 8 requests, shuffled and re-indexed, as a second call and SHALL reject the probed group's calls as outcome `error` with detail `nondeterministic`, storing no facts for that group and counting against the breaker, if any request's keys differ between the two calls. The probe SHALL count toward the one-in-flight rule and the three-budget cap, and a probe that times out SHALL record `timeout` and count as a host hang.

#### Scenario: Same input, different Key

- **WHEN** a plugin answers a counter-suffixed Key for the same request on the two calls
- **THEN** the batch is rejected, no facts store, and the breaker counts one failure

#### Scenario: A probe that hangs is a real hang

- **WHEN** the probe call times out
- **THEN** the outcome `timeout` is recorded against that org's breaker, the host's hang streak counts it, and the probed group stores nothing

#### Scenario: A deterministic plugin pays one small call

- **WHEN** a deterministic plugin serves sixteen batches
- **THEN** the probe ran on the first and the sixteenth batch only, and no batch was rejected

### Requirement: A flapping plugin never causes park thrash or an early fallback attach

The system SHALL treat a plugin that crashes or alternates between answering and failing as a transient producer-down cause bounded by the park window, the three-attempt sweep and the 24 h reap, SHALL attach nothing under the declared fallback inside `triage.async_park_max` for a transient cause, and SHALL rely on the supervisor's backoff so no restart storm occurs.

#### Scenario: Crash loop

- **WHEN** a plugin exits mid-detect on every call
- **THEN** the supervisor's backoff and three-streak breaker apply, each batch records `error`, parked results are re-driven at most three times, and no defect attaches under the fallback during the park window

#### Scenario: Recovery re-drives the park

- **WHEN** a plugin that failed three batches answers the fourth
- **THEN** the parked results attach under the plugin's type on the next sweep

### Requirement: Garbage answers are classified, not trusted

The system SHALL reject a whole detect batch (outcome `error`, nothing stored) for STRUCTURAL garbage (a result of the wrong shape, an `i` out of range, negative, duplicate or non-integer, an echoed generation that differs, or a response over 4 MiB), SHALL drop only the offending fact for CONTENT garbage (a key that fails the Key law (empty, over 512 B or invalid UTF-8, judged on the raw bytes before decoding); a type that is unknown, not owned by this plugin, a builtin or a `js:` name; a type not enabled for the group), SHALL drop a result carrying more than 4 facts or one type twice, and SHALL record `error` when at least one fact was answered and none was valid.

#### Scenario: Wrong shape

- **WHEN** a plugin answers `{"results": "none"}`
- **THEN** the batch is rejected with a protocol error and no fact stores

#### Scenario: A plugin cannot write another producer's identity

- **WHEN** plugin A answers a fact of type `plugin:owned-by-b` and a fact of builtin type `top`
- **THEN** both facts are dropped and A's valid facts for its own types store

#### Scenario: An over-long key

- **WHEN** a plugin answers a 600-byte Key for one result and valid Keys for the rest
- **THEN** only that fact is dropped

#### Scenario: Invalid UTF-8 in a key is caught before decoding

- **WHEN** a plugin answers a key whose raw bytes are not valid UTF-8
- **THEN** only that fact is dropped, and a key containing a NUL is accepted and hashed like any other valid text

#### Scenario: A log notification flood

- **WHEN** a plugin sends thousands of `log` notifications per second during a detect call
- **THEN** the host rate-limits that plugin's log lines, counts the drops, and the call's deadline, answer and the host's memory are unaffected

#### Scenario: A non-JSON line

- **WHEN** a plugin writes a non-JSON line to stdout during a call
- **THEN** the host kills the process and the call fails, as for every capability

#### Scenario: Every fact invalid

- **WHEN** a plugin answers only invalid facts for a batch
- **THEN** the outcome is `error`, not a decline

### Requirement: A disabled plugin's types resolve the fallback immediately

The system SHALL classify a selection whose owning plugin is in state `disabled` (an operator disable, `enabled: false` in `plugins.yaml`, or an opened host breaker) as the deterministic cause `plugin_disabled`, attaching the declared builtin fallback immediately with `match_source = 'fallback'`, SHALL keep `loaded`, `starting`, `restarting`, `stopped` and a running plugin without a valid describe as the transient `producer_down`, SHALL order the classifier arms registry, `plugin_disabled`, transient `producer_down`, breaker, health, `no_fact_yet`, and SHALL add NO boot key: the plugin host is the operator's switch.

#### Scenario: Operator disables a plugin

- **WHEN** a project's primary is `plugin:failing-file` and the operator disables the plugin
- **THEN** new failures attach under the fallback immediately and are not parked

#### Scenario: A plugin that keeps answering describe wrongly

- **WHEN** a plugin's describe fails with a protocol error on every spawn
- **THEN** it restarts with its types unavailable and results parked transient three times, then the host disables it and its types classify `plugin_disabled` with the immediate fallback, not an expiry fallback

#### Scenario: A plugin starting up

- **WHEN** the plugin is in `starting`
- **THEN** results park transiently and attach under the plugin's type once it runs

### Requirement: Plugin facts carry the producer and generation identity

The system SHALL store a plugin detector's facts under `detector_id = <pluginId>/<detectorId>` and `fp_gen = p<generation>.g<marker>`, SHALL never match facts across a different detector id or generation, and SHALL persist each producer's last-described generation in a settings row and compare every describe against it, including the first describe after a server boot (an absent row records the generation and fires nothing), SHALL on a changed generation write the audit row `detector.plugin.generation_changed`, treat the plugin-path seed marker as stale when its generation differs from the described one (the second leg the JS path already has) so enabling projects re-derive within the seed job's bounds, and send the existing `detector.generation.activated` event to each org whose projects enable a type of that plugin.

#### Scenario: A generation bump never matches old facts

- **WHEN** a plugin bumps its generation and answers the same Key bytes an old-generation fact stored
- **THEN** the hashes differ and the old fact never matches

#### Scenario: A restart with a bumped generation is detected

- **WHEN** an operator replaces the plugin binary with one describing a new generation and restarts the server
- **THEN** the audit row `detector.plugin.generation_changed` and the activation event fire once, against the persisted last-described generation

#### Scenario: A restart with the same generation fires nothing

- **WHEN** the server restarts and the plugin describes the generation stored in the settings row
- **THEN** no audit row and no event are produced

#### Scenario: Admins are told

- **WHEN** an operator upgrades a plugin so its generation changes and two orgs enable its type while a third does not
- **THEN** the two orgs receive `detector.generation.activated` carrying their enabling-project count, and the third receives nothing

#### Scenario: The seed marker goes stale on a generation change

- **WHEN** a plugin's generation changes while a project's seed marker records the old generation under an unchanged config hash
- **THEN** the seed job treats the unit as pending and re-derives it

#### Scenario: Frozen facts

- **WHEN** a generation changes
- **THEN** facts already stored are not rewritten

### Requirement: Only the operator registers a plugin detector

The system SHALL allow a plugin detector to be registered only through the operator-owned plugin directory, the optional digest pin and the admin `plugins:write` surface, SHALL give no tenant tier any registration, edit or replace right, and SHALL leave enablement as the existing right to edit the plane's `fingerprint_policy`.

#### Scenario: An org-stamped key with the plugin scope cannot register

- **WHEN** an org-stamped key holding `plugins:write` calls the plugin registration endpoint
- **THEN** the instance-plane gate refuses it, and no plugin detector or credential is created

#### Scenario: A project maintainer cannot register

- **WHEN** a project maintainer calls the plugin registration endpoint
- **THEN** the request is refused by the admin scope, and no plugin detector is created

#### Scenario: Enablement is the policy right

- **WHEN** a project maintainer saves a policy enabling an operator-registered `plugin:failing-file`
- **THEN** the save succeeds under the existing policy-edit right and sends only that org's failures to the plugin

### Requirement: The customs kind is the platform's view of the existing pass

The system SHALL present the `custom_patterns` table as the detector kind `custom` through one descriptor in the plugin wire's descriptor shape (`kind: custom`, `evaluation: host`, no types, the active pattern count and highest priority taken from the existing `ListCustomPatterns` read) and one provenance vocabulary (`builtin | plugin | js | custom`) mapped by `DetectorKindOf` over every real `match_source`, `link_kind` and `proposed_by` value, and SHALL give the kind no behavior that evaluates: no regex, matcher construction, cache, priority ordering, link write, SQL or call into the customs pass of its own, and no edit to the archived customs files. A gate SHALL restrict the kind's source file to an allow-list of callable functions.

#### Scenario: The provenance vocabulary is total

- **WHEN** `DetectorKindOf` is run over every `match_source`, `link_kind` and `proposed_by` value the tree can write
- **THEN** each maps to its kind, and an unknown value maps to the named default

#### Scenario: The active count comes from the existing read

- **WHEN** a project has two active and one inactive custom pattern
- **THEN** the descriptor reports `active: 2`, computed from `ListCustomPatterns`, with no new SQL predicate

#### Scenario: No second matcher, by allow-list

- **WHEN** the customs kind's source file is inspected by the gate
- **THEN** it calls only the named allow-listed functions, so a call to `customCandidatesTx`, `attachCustomLinkTx` or any other function fails the gate

#### Scenario: The archived zone is untouched

- **WHEN** the change's diff is taken over `custom_matcher.go`, `matcher.go`, `overrides.go`, `retriage.go`, `custom_patterns.go` and `custom_backfill.go`
- **THEN** it is empty unless a master ruling recorded in the design names the edit

### Requirement: Tier-0 outranks every detector producer

The system SHALL evaluate customs before any plugin or js primary, SHALL never attach under a plugin or js type a failure that a replace or standalone custom claimed, and SHALL let a supplement custom compose by adding its custom-kind link beside the plugin or computed match.

#### Scenario: A replace custom beats a plugin primary

- **WHEN** a replace-mode custom matches a failure and the project's primary is a running plugin type served by the real test plugin
- **THEN** the failure routes through the custom and no plugin-type match attaches

#### Scenario: A supplement composes with a plugin match

- **WHEN** a supplement-mode custom with auto-merge on matches a failure that the plugin primary also matches
- **THEN** the failure keeps the plugin match link and gains a custom-kind link on the custom's target

### Requirement: The candidates read lists registered plugin types and the tier-0 note

The system SHALL extend `GET /api/v1/projects/{project}/detection-policy/candidates` additively with `plugins[]` entries (type, pluginId, detectorId, name, description, role, confidence, strictness, warning, generation, state, configKey, nameable, reason) and a `tier0` object describing the customs kind with the project's active pattern count, SHALL answer the metadata only (never a plugin directory, digest, environment, stderr or config schema text), and SHALL serve it under `project-settings:read` outside any authorship filter.

#### Scenario: A reader sees the registered types

- **WHEN** a project viewer reads the candidates while one plugin runs and one is disabled
- **THEN** both plugin types appear with their states `running` and `disabled`, and no filesystem path or digest appears

#### Scenario: A client reads the config key

- **WHEN** a client reads a plugin type's entry and wants to save that detector's config
- **THEN** the entry carries `configKey` (`p-` and 16 hex), the key the config is stored under, and the OpenAPI schema declares it

#### Scenario: The tier-0 note

- **WHEN** a project has three active custom patterns
- **THEN** `tier0` carries the customs descriptor with `active: 3`

#### Scenario: The existing fields are unchanged

- **WHEN** a client written against the previous response reads the new one
- **THEN** every previous field is present and unchanged

#### Scenario: A disabled plugin keeps its described name

- **WHEN** an operator disables a plugin that had described a detector with the name `Failing file`
- **THEN** the plugin's `plugins[]` entries keep that name, description and confidence, with `state` reading `disabled`
