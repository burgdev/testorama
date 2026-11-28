# Design: add-detector-plugin-protocol (slice 4b, the detector platform's last slice)

Status: SPEC, the opus review's FIX-FIRST verdict folded (ten items
and the rulings' additions; section 14 maps each to where it landed),
awaiting the spot re-check of the round-2 fold (three passages, marked
SPOTn below and listed in section 14). The
umbrella (`openspec/changes/add-detector-platform/proposal.md`, "THE JS
RUNTIME: CURRENT DESIGN" and the slicing) is the source of truth; the
archived `add-js-detector-runtime` design is the precedent for how a
detector kind is specified. Where the umbrella left a real decision
open, this file writes a RULING with its why and marks it
**FOR REVIEW**. Section 12 lists them all.

## 1. What exists, and what is missing (verified in the tree)

- The seam is built and unwired. `triage.FingerprintHook`
  (`internal/triage/fingerprint_hook.go`) is the contract; the consumer
  calls `runFingerprintHooks` from `typedPrePass`
  (`internal/triage/consumer.go`). Nothing outside tests calls
  `AttachFingerprintHooks`; the production registry holds the three
  builtins and the js family adapter (`internal/triage/service.go`
  `NewService`). A `plugin:<slug>` name today is a shape-valid,
  host-forced-async name that no producer owns, so it classifies
  `unregistered` (immediate fallback).
- The substrate is landed (add-async-detector-substrate): the park
  window and sweep (`park.go`), the per-(org, producer) breaker
  (`breaker.go`), the host-side key hashing (`host_hash.go`,
  `HostHashKey`, `ValidProducerKey`), the detector cap
  (`triage.detector_max_types`), the fp_gen + detector_id columns.
- The plugin platform has no detector method and no detector
  capability. Its capability registry (`internal/plugin/resources.go`)
  carries results, defects, analytics, requests and events resources.
  The stdio JSON-RPC lane, the supervisor (crash backoff, the 3-streak
  circuit breaker, `StableUptime` 30 s), the call budget (5 s), the
  64 MiB framing cap and the `callHook` timeout accounting all exist
  and are reused unchanged.
- The customs pass is landed (add-custom-patterns, archived
  2026-11-24): tier-0, `customPassTx` in `custom_matcher.go`, called
  from `resolveMatchTx`, before the computed ladder.

S4b delivers the missing half: the wire, the adapter, the production
wiring, the adversarial hardening, the surfacing, and the customs kind.

## 2. The wire contract

### 2.1 Capability and manifest

- Capability `provider:triage.detector` (the umbrella's name). The
  resource registry gains the resource `triage` ("Triage: defect
  detection producers (provider)"); the qualifier is `detector`. Since
  plugin API `1.2.0` (`PluginAPI` bumps 1.1.0 to 1.2.0; the host range
  `>=1.0.0 <2.0.0` is unchanged, so every existing plugin keeps
  loading). The generated reference and `schemas/plugin-protocol.v1.json`
  regenerate; the drift test is the gate.
- Manifest key `detectors:` (the load-time half, the `formats:`
  precedent). A list of `{id, types}` entries: `id` is the detector id
  (`[a-z0-9][a-z0-9-]{0,63}`), `types` a list of `{name, role}` objects:
  `name` the full `plugin:<slug>` name it will register (shape
  `pluginTypeShapeRe`), `role` `primary` or `suggest` (review item
  3: the role is declared at load time so the role law and the editor
  know it for a type that is declared but never described, after boot or
  while describe has not answered; describe MUST repeat the same role
  and a difference is a `ProtocolError`). Confidence stays a describe
  field: until a describe has answered, the snapshot holds confidence
  unknown and the registry adapter answers `medium`, the conservative
  value (it only ever labels an attach, and an attach needs a stored
  fact, which only a described run wrote). Required when the capability
  is declared and the manifest's api range includes 1.2.0.
  THE LAST VALID DESCRIBE IS KEPT FOR DISPLAY (ruled on the wiring
  lane's report): a detector's name, description, warning and confidence
  come from the describe, and the describe belongs to the process that
  answered it; when that process is down, restarting, disabled or
  stopped, the snapshot KEEPS the fields of the last valid describe
  (they are the plugin's declaration, true until its next describe) and
  clears them only when the plugin is removed or its manifest changes.
  Otherwise an operator's disable would blank the row's name in the very
  state where a reader needs it. A type never described has no display
  name, and the editor shows the type name alone.
  Why at load time: a stored policy naming `plugin:x` while its plugin
  is down must classify as "owned, unavailable" (transient park), not
  `unregistered` (deterministic fallback); the host needs the
  ownership before any process speaks.
- The host's states against the UI states and the park causes (the
  table the classifier and the candidates read share; the host's real
  states are `loaded | starting | running | restarting | disabled |
  stopped`, `internal/plugin/host.go`):

  | host state | candidates `state` | park cause | class |
  |---|---|---|---|
  | `loaded` (manifest validated, never started) | `starting` | `producer_down` | transient |
  | `starting` | `starting` | `producer_down` | transient |
  | `running`, describe answered and valid | `running` | arms 4 and 5 decide (breaker, health, then `no_fact_yet`) | per arm |
  | `running`, describe not yet answered or refused | `unavailable` | `producer_down` | transient |
  | `restarting` (crash backoff) | `down` | `producer_down` | transient |
  | `disabled` (operator, `enabled: false`, host breaker, a permanent error) | `disabled` | `plugin_disabled` | deterministic |
  | `stopped` (host unloaded) | `down` | `producer_down` | transient (the next host load re-attaches) |
  | `stopping` (a deliberate stop has begun: an operator's disable, a reload, the server's stop; not yet a host state today, added by the ruling below) | `down` | `producer_down` | transient |
  | loser of a type-ownership conflict | `conflict` | the owner's | the owner's |
  | no loaded manifest declares the type | row absent, typed entry | `unregistered` | deterministic |

  A describe `ProtocolError` is NOT a permanent error (`isPermanent`,
  `internal/plugin/errors.go`, covers only version, digest and
  entrypoint refusals), so the real arc of a plugin that keeps answering
  describe wrongly is: `restarting` (transient, `producer_down`, the
  types read `unavailable` or `down`) three times, then the host
  breaker disables it (`disabled`, deterministic, `plugin_disabled`,
  the immediate fallback). H5 and F5 below follow this arc, not an
  "expiry fallback".
- THE SENT CONTRACT (ruled on the wire's second review, which found the
  restart gap by mutation): `plugin.ErrPluginDead` is returned ONLY for an
  UNPLANNED death of the process AFTER the request was written. Every
  refusal before the write is `plugin.ErrNotSent`, which the detector
  surface wraps in `ErrDetectorUnavailable`: no outcome, no breaker
  count. A DELIBERATE STOP IS NOT A CRASH: when an operator disables a
  plugin, the host reloads, or the server stops, the plugin is marked
  `stopping` BEFORE the shutdown notice; from then on new calls are
  refused as not sent, a written call the stop abandons returns
  `plugin.ErrStopped` (not `ErrPluginDead`), no breaker counts it, no
  result reads `error`, and the results park transiently until the park
  sweep re-asks after the next successful spawn. A call the plugin
  ANSWERED and then exited is the answer, never a death: the caller
  reads the answer channel before the death channel. THE SAME LAW HOLDS
  ONE LEVEL DEEPER, AT THE SUPERVISE LOOP (ruled on the fix round the
  seed trigger lane's report opened): a re-arm that lands before the
  replaced loop observed the disable is not a crash either. Every step
  the loop takes is decided against the loop's generation and, where a
  process is involved, against the process it supervises, and never for
  a plugin that was stopped or disabled meanwhile: never against the
  plugin's state alone. A replaced loop records nothing and ends: no
  detach of the re-armed process, no streak, no second loop. THE SAME
  FOR A PLAIN DISABLE (the addendum's fourth window): a disable with no
  re-enable that lands between a spawn's start and its attach counts
  nothing; the attach guard refuses for a plugin stopped or disabled in
  the meantime, as its three siblings do, so no handshake is spent on a
  plugin that is down and no failure is counted against it. Two
  behaviours follow and are recorded: a restart is counted when the
  respawn reaches running, as the `plugin.restarted` row already was;
  and a disable that kills a process still starting counts no crash.
- Wire methods (gated by the capability, listed in the registry so the
  generated docs carry them): `detector.describe`, `detector.detect`.
  Both are host-to-plugin requests. No notification is added; the
  existing `progress` notification is deliberately NOT honored for
  `detector.detect` (section 4.3).

### 2.2 `detector.describe`

Called once per (re)spawn at registration, after `initialized`, like
`format.describe`. Request params `{}`. Result:

```json
{ "detectors": [ {
  "id": "failing-file",
  "name": "Failing file",
  "description": "One defect per failing file.",
  "generation": "3",
  "needs": ["status", "trace"],
  "types": [ { "name": "plugin:failing-file", "role": "primary",
               "confidence": "high", "strictness": "window",
               "warning": "" } ],
  "configSchema": null
} ] }
```

Host validation (any failure = `ProtocolError`, the plugin never
reaches `running` for detection, audited, its types read
`unavailable`):

- `detectors[].id` and `types[].name` MUST be inside the manifest's
  declared set; extra or missing entries refuse (the formats law).
- `needs` is a subset of `status | message | trace | stable_key`.
- `role` is `primary` or `suggest` and EQUALS the manifest's role for
  that type; `confidence` is `high` or `medium` (the vocabulary
  `ConfidenceHigh` / `ConfidenceMedium`); `strictness` is one of the
  four label strings (a display hint only, as in `detector.go`).
- `name` is at most 80 bytes and `description` at most 400 bytes
  (review item 7: both are rendered in the editor and were unbounded);
  `warning` is at most 400 bytes. All three are free text rendered as
  untrusted text (never HTML), and all three REFUSE (the describe is a
  `ProtocolError`) any control character (Unicode category Cc, newline
  and tab included: these are single-line labels), the line and
  paragraph separators (U+2028, U+2029), every zero-width character
  (U+200B to U+200D, U+2060 to U+2064, U+FEFF), and any bidirectional
  override or isolate character (U+202A to U+202E, U+2066 to U+2069,
  U+200E, U+200F, U+061C), so a plugin cannot break, reorder or hide
  the text an operator's tenants read (the zero-width and separator
  refusal was the review of record's optional note, taken).
- `generation` is a non-empty string, at most 32 bytes of
  `[A-Za-z0-9._-]`. It is the plugin's formula generation (the umbrella:
  "plugins declare generation in describe").
- `configSchema` is JSON Schema draft 2020-12 or null; it must compile
  under the same validator `detector_config.go` uses, and at most
  16 KiB. An `x-identity: true` annotation is ACCEPTED by the schema
  law and has NO EFFECT on the plugin path (RULING, from the docs
  lane's reading, which overturned the earlier 'keeps its existing
  meaning'): a plugin's generation is the plugin's alone (section 9), it
  bumps only in the describe, and a project's config change re-seeds and
  never bumps (the seed job's marker path returns before any bump for a
  plugin-bridge type). The plugin branch inside `BumpGenerationOnIdentityChange`
  is therefore unreachable for plugin types and is removed (it also
  keyed its marker by the derived config key where the plugin identity
  reads the marker by the producer id: a latent mismatch). A plugin
  author whose config knob changes what the Keys mean ships a new
  generation; the docs say so.
- A type name already owned by another loaded plugin (or by a builtin,
  or any `js:` name) refuses: among the LOADED manifests (the manifest
  set the host holds after discovery, whatever each plugin's process
  state) the plugin whose id sorts first owns it, the other reads
  `conflict` (deterministic, id-sorted, so a reload never flips
  owners). When the owner is removed (its manifest leaves the plugin
  directory) the next reload recomputes the sort over the remaining
  manifests (RULING, from the wiring lane's report: a reload REBUILDS
  the host when the discovered plugin directory's contents changed, not
  only when the plugins settings changed; today `rebuildPlugins` is a
  no-op otherwise, which made this paragraph unreachable in production
  without an edit to plugins.yaml, and the oracle had to edit a timeout
  to force it; zone S, task 6): the former loser becomes the owner, its type reads
  according to its own state, and facts stored under the removed
  owner's `detector_id` (`<removedPlugin>/<detectorId>`) never match
  under the new owner's (the producer id differs, section 3), so the
  new owner re-derives through the seed job and nothing crosses.
  Owner changes by removal write the audit row
  `detector.plugin.owner_changed`.
  RULING (the wire's review of record): ADDING a plugin can move
  ownership too. A newly loaded plugin whose id sorts first takes the
  type at that load, the former owner reads `conflict`, and the audit
  row says so in its own words (a second text, distinct from the
  removal text, which must not claim the old owner stopped declaring
  the type). "A reload never flips owners" holds only for an
  UNCHANGED manifest set: the id sort is stable across reloads of the
  same set, not across a set that grows or shrinks. Facts stored under
  the former owner's `detector_id` never match under the new owner's
  (the producer id differs), so the new owner re-derives through the
  seed job, as after a removal.
  A CONFLICT IS WORTH A ROW AT FIRST SIGHT (RULING, from the docs lane's
  finding that a first boot with two declarers said nothing): the host
  keeps each type's sorted declarers beside the owner table (carried
  across a reload with it), and after the owner-changes audit writes one
  `detector.plugin.conflict` row per type with more than one declarer
  (the owner as the plugin, the losers as the source, the type as the
  target) whenever the winner or the loser set differs from the
  PREVIOUS LOAD'S declarers, INCLUDING the first time; a reload that
  changes nothing writes nothing; a conflict that resolves and returns
  is a new event and writes a second row.
- THE CONFIG KEY (review item 4). A plugin detector's config is stored
  in the policy's `detectors{}` map. `validateDetectionFields` refuses
  a key outside `[a-z0-9-]` (max 64), and `<pluginId>/<detectorId>`
  holds `.` and `/`, while the bare detector id collides across
  plugins. The key is therefore DERIVED, not typed: `p-` followed by the
  first 16 lowercase hex characters of `sha256("<pluginId>/<detectorId>")`
  (18 characters, inside the grammar, so `fpolicy.go`'s grammar check
  accepts it unedited). The parse is migration-free: nothing is stored
  that names the plugin, the key is a one-way label, and the host
  resolves it back to `<pluginId>/<detectorId>` by looking it up in the
  current describe snapshot's derived-key table (rebuilt at each
  snapshot swap). Two detectors deriving the same key refuse at load
  (the later id-sorted one reads `conflict`; at 64 bits this is a
  safety net, not an expected event). A key with no snapshot entry
  (plugin removed) validates by grammar alone and is inert (the reviewer
  confirmed `checkDetectorConfig`, `detector_config.go`, refuses an
  unregistered key today, so the edit that lets a plugin-shaped `p-` key
  with no snapshot entry pass by grammar sits in zone T, in that file) (kept, never
  sent anywhere), like a removed type's name. THE SAVE-TIME PATH: the
  registry-aware validation (`detector_config.go`, the path that
  validates a builtin's config) resolves the key through the snapshot
  and validates the value against the DESCRIBED `configSchema`, so an
  invalid config is a 400 at save; a plugin whose describe has not
  answered (no schema known) accepts the value by grammar alone and the
  grouping step re-validates against the schema once known, a failing
  config reading as `error` detail `config-invalid` for that group
  (nothing sent, no breaker count, because the host refused it).
  RULING (the triage review of record, on the implementer's question):
  the read-time sanitize (`sanitizedDetectorConfigs`, the archived
  MUST-FIX 4 law) runs before anything groups and would drop a
  schema-failing plugin value silently, leaving the detector to run on
  its defaults while the policy read still shows the stored value. A
  derived key (`p-<16 hex>`) is therefore EXEMPT from the sanitize's
  schema validation (grammar only, as the inert path is). The safety
  argument: the wire is reachable only through `pluginDetectGroup`,
  whose gate validates every config before any call, from the consumer,
  the seed and the park re-ask alike, so no invalid config can be sent;
  the save path still refuses one with a 400. The exemption's comment
  names that invariant, and the verdict is cached by (producer,
  generation, config hash) so the per-group gate is the one place
  validation runs.
  canonical config hash of the grouping (section 4.1) is the hash of the
  canonical JSON of that value (empty object when the detector has no
  schema or the key is absent). 
- `refines` is NOT accepted from a plugin (RULING R6): refinement edges
  are claims about subset relations that only a corpus oracle can prove;
  the over-merge guard for a plugin type is its `warning` text. A
  future slice may add edges with an oracle.

### 2.3 `detector.detect`

Request params (the host sends ONLY the fields named in `needs`, never
an identity):

```json
{ "detector": "failing-file", "generation": "3",
  "config": { },
  "requests": [ { "i": 0, "status": "failed", "message": "...", "trace": "..." } ] }
```

- `i` is the batch-local index (0..n-1). The plugin never sees a result
  id, project id, org id, case id, defect id, a stored hash or a domain
  tag. THE SEAM LAW (the substrate's) holds in both directions: requests
  carry raw text, answers are Keys, the host hashes.
- Text caps (RULING R7): `message` and `trace` are truncated to 16 KiB
  each, `stableKey` to 512 B. These are the JS lane's input caps: one
  input law for both async producers. Truncation is on a UTF-8 rune
  boundary.
- A call carries at most 500 requests and at most 8 MiB of request
  JSON; a larger group splits into several calls.
- `config` is the resolved per-detector config of the group (section
  4.1), inline, stateless; `{}` when the detector declares no schema.

Result:

```json
{ "generation": "3",
  "results": [ { "i": 0, "facts": [ { "type": "plugin:failing-file",
                                       "key": "failed\nshop.spec.ts\n" } ] } ] }
```

- A result with no entry, or an entry with `facts: []`, is a lawful
  decline (the negative-fact outcome the park already records for a
  healthy declining producer).
- The echoed `generation` MUST equal the request's. A mismatch means the
  process serving the call is not the formula the host believes (an
  upgrade mid-flight): the batch rejects (garbage class, section 5).
- `key` is a readable string under ONE Key law for the JS lane and the
  plugin lane: `ValidProducerKey` (`host_hash.go`: non-empty, at most
  512 B, valid UTF-8), called as it stands, with nothing added in the
  bridge (review item 7). The earlier extra rule against U+0000 is
  DROPPED: its stated reason (Postgres TEXT cannot store NUL) is false,
  because a Key is never stored, only `HostHashKey`'s hex digest is, so
  a NUL inside a Key is harmless to the host. DECODING NOTE: Go's
  `encoding/json` replaces invalid UTF-8 inside a string with U+FFFD on
  decode, so a check on the decoded string can never see the violation.
  The bridge therefore decodes each fact's `key` as a `json.RawMessage`
  first and checks `utf8.Valid` on those RAW bytes before decoding the
  string (an invalid byte sequence drops that fact, G6). A JSON escape
  that decodes to U+FFFD (`\ufffd`, or a lone surrogate escape) is
  VALID UTF-8 once decoded and is accepted: the law is on what the host
  hashes, and U+FFFD hashes like any other text.
- At most 4 facts per result per detector (the JS bound), at most one
  fact per type per result.

## 3. Discovery, addressing, and the registry

- Discovery is the plugin host's own: the operator's plugin directory,
  `plugin.yaml`, the digest pin, `plugins.yaml`. Nothing new.
- ONE metadata adapter owns the `plugin:` family on the Detector
  registry (the js adapter's pattern, `jsRuntimeAdapter`): it
  implements `FamilyDetector` with prefix `plugin:`, answers role,
  confidence and placement (always async) for each described type from
  the host's CURRENT describe snapshot, and answers `ok=false` for a
  name no loaded plugin owns. No per-type `Register` churn, so reload,
  enable and disable never need an `Unregister` on the registry
  (RULING R2: the registry gains nothing; the adapter reads a snapshot
  pointer swapped atomically on every host (re)load).
- THE ONE PRODUCER ID (review item 2) is `<pluginId>/<detectorId>`. It
  is the SAME string in every place the substrate keys a producer: the
  stored `detector_id` column, the `HostHashKey` domain tag, the breaker
  key `(org, producer)`, the health record `(org, producer)` (section
  5.5) and the hook's `ID()`. The hook owner map (`fpHookOwner`) maps a
  type to THIS id, never to the plugin id (a plugin may host several
  detectors, and one plugin id would make two detectors share a breaker
  and a health entry). The plugin id is dotted lowercase and contains
  neither `/` nor an underscore, so the producer id can never equal a js
  `det_` row id. `fp_gen` is `p<generation>.g<marker>` where `marker`
  is the existing x-identity marker. The hash is the substrate's
  `HostHashKey(type, detector_id, fp_gen, key)`: a slug reuse or a
  generation bump hashes differently from the same Key.
- Addressing in the policy: `plugin:<slug>` in `enabled[]`, as primary
  or in the suggest list, exactly the shipped grammar. The slug is the
  type's, not the plugin id's.
- The seam wiring: `Service.AttachFingerprintHooks` is called by the
  server at every plugin host (re)load with one `FingerprintHook` per
  detector (producer id) of EVERY plugin that declares detectors,
  WHATEVER its state (`loaded`, `starting`, `running`, `restarting`,
  `disabled`, `stopped`; review item 3). A hook that is not attached
  would make `asyncHookOwner` miss and arm 3 of `classifyAsyncSelection`
  (`park.go`) answer `unregistered`, a deterministic immediate fallback,
  before the `plugin_disabled` arm or the transient arm could speak,
  contradicting "owned even while its process is down". The hook is the
  bridge in `internal/triage/plugindetector.go` (triage imports
  `internal/plugin`, the `ingest` precedent: `plugin` stays a leaf). The
  hook's `Types()` and `ID()` come from the MANIFEST (so they exist
  before any process speaks) and are static per snapshot; liveness is
  read per call from the plugin state, not cached at attach (the plugin
  state is the truth for disabled versus down, the health record is the
  outcome of the last real call, section 5.5).
- ATTACH KEEPS WHAT IT DOES NOT REPLACE (review item 2).
  `AttachFingerprintHooks` today resets the whole `fpHookHealth` and
  `fpHookOwner` maps on every call, including the outcomes of JS rows
  (which record through `setHookHealth` with nothing attached), and it
  will now run on every plugin reload. The contract becomes: an attach
  REPLACES only the plugin-hook entries (the owner map entries of plugin
  types, the health entries keyed to plugin producers), and it leaves
  every other producer's outcome alone (the JS rows' entries, and the
  entries of plugin producers whose hook is unchanged). A plugin
  producer's per-org outcomes reset to healthy in TWO moments only
  (RULING from the wiring's review, which found that the old attach
  after an enable reset nothing: it read the old epoch, because the
  spawn epoch is set inside the asynchronous spawn): when the host is
  loaded or reloaded (the attach sees a new host), and when an OPERATOR
  ENABLES the plugin (an explicit reset from the server: a deliberate
  fresh start, as the host clears its own state). NEVER on a crash
  respawn: the per-org consecutive-failure count must survive a
  respawn, or an org whose content crashes the plugin on every call
  would never reach three, and the host breaker would disable the
  plugin for every tenant, which is the outcome the per-org breaker
  exists to prevent. The host's spawn-epoch accessor (`SpawnEpoch`)
  stays what the attach compares at a load or reload. A producer the
  new set no longer carries is deleted. The substrate's suites that attach with
  an empty or replaced set keep passing unchanged..

## 4. Invocation

### 4.1 Grouping and isolation (RULING R3)

`typedPrePass` today puts every gated project's failures into ONE
`hookBatch` and sends the whole batch to EVERY attached hook. That
crosses tenants and over-shares content: org A's failure text reaches a
plugin that only org B enabled. S4b replaces it for plugin detectors:

- A group is `(org, detector, generation, canonical config hash)`. A
  result joins a group only if its project's EFFECTIVE `enabled[]` /
  suggest list names a type that detector owns. Groups never mix orgs;
  projects of one org with the same resolved config share a call (the
  efficiency the js lane's per-project split gave up).
- The plugin sees only the fields in its `needs`.
- The breaker key stays `(org, <pluginId>/<detectorId>)`, so one org's
  failing detector never trips another's circuit (the substrate's law).
  The plugin HOST's own breaker (process level, instance-wide, no
  auto re-enable) is a second, outer layer and stays as it is. STATED
  PLAINLY (review item 5): that outer breaker is INSTANCE-WIDE. Org A's
  content that makes a plugin hang three times in a row disables the
  plugin for EVERY org, and no per-org grouping can prevent it; the
  per-org breaker isolates only the triage-side classification and
  health. The plugin operator, not a tenant, owns that exposure
  (section 8), and the scenarios never imply otherwise.
- THE SEAM LAW FOR THE BINDING (review rulings, R3's addition): the
  per-org grouping bounds what the DETECT WIRE carries. It does not
  bound a plugin's own `torp_` token scopes, which the operator grants
  separately through the registration surface; a plugin with a broad
  token can read what the token allows regardless of the groups it is
  sent. The isolation claim is about the detect wire only.
- THE SEED JOB USES THE SAME GROUP CALL (review item 1). Today
  `seedChunkPinned` (`seed_job.go`) falls through to
  `runFingerprintHooks(ctx, reqs)` for a plugin type, which calls EVERY
  attached hook, so a project's failures reach plugins the project never
  enabled, on every new enable and every generation re-seed. That path
  is replaced: the seed chunk for a plugin type calls the bridge's
  per-detector group method (the same one the consumer uses) for the
  detector that owns the seeded type, with the project's resolved config
  and the seeded type only; no other attached hook is called. The seed
  job sits in zone T (task 4). The ONE-IN-FLIGHT LOCK lives at the
  bridge, one per plugin PROCESS, so the consumer and the seed job share
  it: a seed chunk takes it non-blocking and, when the consumer's call
  holds it, the chunk defers. THE DEFERRAL IS A SENTINEL, NOT A NIL ERROR (round-2
  SPOT 1): `seedChunkPinned` returns `errSeedDeferred` and `seedPass`
  (`seed_job.go`, the chunk loop) recognizes it with `errors.Is` and
  STOPS THE PASS WITHOUT WRITING THE COMPLETION MARKER, the way the
  "activation landed mid-pass" `break` leaves the marker stale. A nil
  return would be read as "a chunk that ran and stored nothing": the
  loop would carry on, write the marker over the chunk it skipped, and
  nothing would ever re-pick the unit (chunk 1 stores, chunk 2 finds the
  consumer holding the lock, the marker lands, chunk 2's results never
  get the type's facts). The sentinel records no outcome, writes no
  health, trips no breaker and is not logged as a failure (a debug line
  at most); the pass returns nil to its caller so the unit stays
  pending, and the job re-picks it on its next tick (seeding is below
  the consumer's priority by the umbrella's law). Seed calls record
  outcomes the way the consumer's do (a plugin that really fails on a
  seed chunk is a real failure), except a deferral records none.
  ORACLE: the consumer holds the lock during chunk 2: the marker stays
  ABSENT (or stale), and the next tick completes the unit. **SPOT 1**

### 4.2 Concurrency and the consumer's time

- Detector groups of different plugins run concurrently (a bounded
  worker set, size `min(4, GOMAXPROCS)`), joined before facts store, so
  the consumer's batch time is the slowest plugin, not the sum.
- Per plugin PROCESS: at most ONE detect call in flight (RULING R4),
  held at the bridge (section 4.1), the consumer and the seed job
  sharing it. The call is `pr.call`, NOT `longCall` (`longCall` resets
  its deadline on every progress notification, `process.go`; section
  4.3). A call abandoned at its deadline leaves the plugin process
  possibly still computing; a second call piling onto a serial plugin
  would time out too and walk the host breaker to disable on a plugin
  that is merely slow. While a prior call is unanswered, further groups
  for that plugin in the same batch are SKIPPED BY OUR OWN SCHEDULING.
- A SKIPPED GROUP RECORDS NO OUTCOME AND LEAVES EVERY BREAKER ALONE
  (review item 5). Counting a skip as `timeout` would trip a per-org
  breaker on a healthy plugin: with ten orgs, each group's call 2 s and
  the 15 s cap below, orgs 8 to 10 would be skipped every batch and walk
  to the deterministic fallback; the same for org B's group skipped
  behind org A's hang. A skipped group's results PARK as transient (the
  park's `producer_down` attempt counting is unchanged) and are served
  by the next batch. The host's hang streak counts ONE hang, the real
  one, for the call that actually hung.
- FAIRNESS: the group start order ROTATES across batches (a per-plugin
  cursor advances by the number of groups served each batch, round
  robin over `(org, detector, generation, config hash)`), so the same
  orgs are not the ones starved at the tail every batch..
- Total per-plugin wall budget per consumer batch: 3 call budgets
  (default 15 s), the probe's call included (section 5.2). Groups still
  unserved at that point are skipped the same way (no outcome, park,
  rotate).

### 4.3 Timeouts and the deadline law

- The call budget is the existing `callHook` budget (manifest/config
  override, default `FingerprintHookTimeout`, 5 s). `detector.detect`
  uses `pr.call`, NOT `longCall`: a `progress` notification never
  extends its deadline (a plugin cannot keep a detect call alive by
  chattering). Pinned by a test.
- On the deadline: the pending entry is dropped (a late answer is
  discarded and never stored), `TimeoutError` is returned (the host's
  hang streak counts it), the triage outcome is `timeout`.

## 5. Classification: hung, flapping, garbage (the adversarial list)

The gate is this table, run against `internal/plugin/testplugin`
(extended with a `TESTORAMA_TESTPLUGIN_DETECTOR_MODE` behavior switch,
test-only) and against triage fakes. Each row names the host's response
and the outcome the substrate records. Outcome kinds are the existing
`ok | error | timeout | budget`; no new enum value is added (a
nondeterministic or garbage answer is an `error` with a detail string).

### 5.1 Hung

| id | adversary | response |
|---|---|---|
| H1 | detect never answers | deadline at the call budget, `timeout`, no facts, results park (transient); 3 consecutive hangs: the host breaker disables and kills the plugin FOR EVERY ORG (the host breaker is instance-wide, section 4.1), `plugin_disabled`, immediate fallback |
| H2 | answers after the deadline | the late line is dropped (pending removed); nothing stored; the next call works |
| H3 | progress-spam during detect | the deadline is NOT extended; times out on schedule |
| H4 | ignores cancel, wedged on stdin | the breaker kill ends the process group; no goroutine outlives the process (a goroutine-count assertion across the run) |
| H5 | describe never answers | the handshake deadline; a describe failure is a `ProtocolError`, NOT a permanent error (`isPermanent`), so the supervisor restarts it: `restarting`, the types read `unavailable` or `down`, results park transient (`producer_down`); the third consecutive failure disables it (host breaker), the types read `disabled`, `plugin_disabled`, immediate fallback (section 2.1's table) |
| H6 | slow but lawful (80% of budget) | `ok`, not counted anywhere |
| H7 | one hung plugin beside a healthy one | the healthy plugin's facts store on time (the concurrency law); the builtin heal is never blocked. Test home: `internal/triage` with the REAL test plugin binary (it needs the consumer) |
| H8 | org A's group hangs the plugin; org B's group queued behind it | org B's group is skipped by scheduling, records NO outcome, org B's breaker stays closed and its results park transient; the next batch serves B first (rotation); only org A's breaker counts the hang |
| H9 | ten orgs, each group's call takes 2 s, per-plugin cap 15 s | orgs beyond the cap are skipped with no outcome and no breaker count, and the NEXT batch starts at the first skipped org; across batches every org is served and no org's breaker opens |

### 5.2 Flapping

| id | adversary | response |
|---|---|---|
| F1 | crash-loop mid-detect | the supervisor's backoff (250 ms to 2 s) and 3-streak breaker apply; `error`; no restart storm (spawn count asserted over a window) |
| F2 | up and down across batches | each batch records its own outcome; park attempts stay bounded (3 re-enqueues, the 24h reap); no attach under a transient cause; no fallback attach inside `async_park_max`. Test home: `internal/triage` with the real test plugin binary (it needs the consumer and the park) |
| F3 | nondeterministic answers (same input, different keys) | the DETERMINISM PROBE rejects the batch: `error` (detail `nondeterministic`), facts dropped, the breaker counts |
| F4 | describe set changes on respawn: a declared type is missing from the describe | the describe REFUSES (design 2.2: extra or missing entries refuse; ruled by the wire's review of record): the type stays OWNED while the plugin restarts (`starting` or `restarting`, transient), and the plugin follows the section 2.1 arc: `restarting` three times, then `disabled` (`plugin_disabled`, deterministic), never `unavailable` and never `unregistered`; the name classifies `unregistered` only when the manifest itself no longer declares it (an operator edit and reload) |
| F5 | describe set changes: type outside the manifest | `ProtocolError` at registration; the arc of the section 2.1 table: `restarting` (transient) three times, then `disabled` (`plugin_disabled`, deterministic), not an expiry fallback |
| F6 | generation changes across a respawn | new facts store under the new `fp_gen`; old facts stay (frozen); audit row `detector.plugin.generation_changed`; the plugin-path seed marker's generation leg (section 9) makes the unit stale so the seed job re-derives for enabling projects; the activation event goes to the affected orgs (section 9) |

THE DETERMINISM PROBE (RULING R5, FOR REVIEW): once per
`(org, detector)` on the first batch after every process (re)spawn, and
thereafter on every 16th batch, the host re-sends a sample (at most 8
requests, SHUFFLED, re-indexed) as a second call and compares keys per
request. Any difference rejects the batch. Cost: at most one extra
small call per 16 batches. THE PROBE'S ACCOUNTING (review rulings, R5):
the probe is a real detect call, so it COUNTS toward the one-in-flight
rule (it runs after the group's own call returned, under the same
bridge lock, never concurrent with it) and toward the 3-call-budget cap
(it spends one budget). A probe that times out records the outcome
`timeout` against `(org, producer)` like any call, and the host's hang
streak counts it (it is a real hang). "Rejects the batch" means the
PROBED GROUP's calls: that group's results store nothing and read
`error` detail `nondeterministic`; other groups of the same batch are
untouched. CROSS-SPAWN DRIFT (a Key that changes only across a restart
without a generation bump) stays DEFERRED (section 11): the probe runs
inside one process lifetime. Why a probe and not trust: facts are frozen
at first write, so a flapping Key cannot be repaired afterwards; it
mints a wrong defect per result. The umbrella's JS purity law (one
result in, facts out, no batch-position dependence) applies to every
async producer; the JS lane proves it in the preview (shuffled second
pass), and plugins have no preview in this slice (section 11), so the
runtime probe is the equivalent. The probe cannot see an over-merging
or over-splitting formula (a determinism check, not a quality check);
that is the `warning` text's and a future plugin preview's job.

### 5.3 Garbage

STRUCTURAL garbage rejects the WHOLE batch (`error`, nothing stored):
a producer confused about its inputs gives partial facts that are worse
than none. CONTENT garbage drops the offending fact or result and logs
rate-limited.

| id | adversary | class | response |
|---|---|---|---|
| G1 | non-JSON stdout line | process | the existing readLoop kills the process (kept) |
| G2 | JSON of the wrong shape (`results` missing or not an array, `facts` not an array) | structural | `ProtocolError`, batch rejected |
| G3 | `i` out of range, negative, duplicate, non-integer | structural | batch rejected |
| G4 | echoed `generation` differs | structural | batch rejected |
| G5 | response over the detect cap (4 MiB) | structural | batch rejected (RULING R8: the 64 MiB wire framing cap is process-wide and stays; killing at 64 MiB bounds memory, the 4 MiB cap bounds what is parsed and stored) |
| G6 | key empty, over 512 B, or invalid UTF-8 (judged on the RAW bytes before decode, section 2.3; a `\ufffd` escape is valid and accepted); the law is `ValidProducerKey`, the same for JS and plugins | content | that fact dropped |
| G7 | type unknown, not owned by this plugin, a builtin name, or a `js:` name | content | that fact dropped (a plugin can never write another producer's identity) |
| G8 | type owned by this plugin but not enabled for the group's projects | content | that fact dropped (data the policy did not ask for). Test home: `internal/triage` with the real test plugin binary (it needs the group's enabled set) |
| G9 | more than 4 facts for one result, or the same type twice | content | that RESULT contributes nothing |
| G10 | every answered fact invalid (at least one answered, zero valid) | escalation | `error` (the producer is broken, not declining) |
| G11 | huge or oversized single line over 64 MiB | process | framing error kills the process (kept) |
| G12 | the request leaks identity | pin | a test asserts the request JSON holds only `needs` fields and `i`: no result, project, org, case id and no hash or tag. Test home: `internal/triage` with the real test plugin binary and its request recorder |
| G13 | describe `name`, `description` or `warning` over its cap (80, 400, 400 bytes), or carrying a control or bidi character | describe | `ProtocolError` at registration (section 2.2); the plugin follows the section 2.1 arc |
| G14 | a log notification flood during detect (`onNotification` logs every `log` line with no limit, `host.go`) | process | the host rate-limits plugin log notifications per plugin (a token bucket, 20 lines per second, burst 40, excess dropped and counted; one summary line `plugin log lines dropped: N` per second at most); the call's deadline, the detect result and the host's memory are unaffected; the counter is asserted |

| G15 | a described `configSchema` whose `$ref` names a file or a URL (found by the master's probe after the spec's approval: the validator's default loader READS `file://` URLs, so the host opened the file and put its first offending character into the error; `http:` was refused too, but by accident of that default, not by law) | describe | `ProtocolError` at registration (section 2.2): the compile is HERMETIC, through a loader that refuses every external reference, so only references inside the schema resolve; the file is not read, nothing is fetched, and a recursive internal reference does not hang (bounded by the handshake's deadline) |

| G16 | a described `configSchema` whose reference graph expands exponentially (found by the wire's review of record by probe: a 20-level chain where each level is `allOf` of two references to the next is 1307 bytes, compiles in 1.5 ms, and validating the empty config takes 1.7 to 2.6 s, about four times slower per two levels; at 30 levels, about 2 KB, roughly half an hour; the 16 KiB cap allows far deeper, and the grouping step re-validates configs, so a hostile plugin could wedge the triage consumer) | describe | `ProtocolError` at registration: after the compile the host computes the memoized expansion cost over the subschema and reference graph (a reference cycle counted once, because recursion is driven by the instance) and refuses by name above the bound (10 000 nodes); the G15e and G15f rows still compile. RULING (the wire's review of record, by probe): a `$dynamicRef` is NOT modelled but REFUSED outright, together with `$recursiveRef`: the validator resolves it at validation time (to the outermost `$dynamicAnchor` of that name in scope), so an 18-level chain of 2896 bytes computes an expansion of 7 and validates the empty config in 1.67 s; a config schema has no use for dynamic recursion. A reference into a non-schema position (a keyword container such as `#/$defs`, or data such as `#/default`) is refused conservatively as unbounded |

Healthy-but-empty (`results: []` for a non-empty batch) is a lawful
decline, not garbage: the park's negative-fact outcome handles it.

### 5.4 The new deterministic cause

`park.go` gains ONE cause, `plugin_disabled` (deterministic, immediate
fallback): the owning plugin's state is `disabled` (the operator disabled
it, `plugins.yaml enabled: false`, or the host breaker opened; the
supervisor has no auto re-enable by D-S1.4, so a park hour cannot heal
it). States `loaded`, `starting`, `restarting` and `stopped`, and a
running plugin whose describe has not answered, stay transient
(`producer_down`; the full table is section 2.1). THE ARM ORDER (R10 as
corrected by review item 3), in `classifyAsyncSelection`:
(1) kill switch (js only), (2) enabled-list miss (`gated_off`), (3) the
registry: owned by an attached hook, which now holds for EVERY plugin
that declares the type whatever its state, so a down or starting plugin
is OWNED and never reads `unregistered`, (3b) NEW, `plugin_disabled`
when the owner's state is `disabled` (deterministic), (3c) NEW,
`producer_down` (transient) when the owner's state is not `running`
or has no valid describe, (4) the breaker `(org, producer)`, (5) the
health record `(org, producer)` (section 5.5), (6) `no_fact_yet`. The
plugin state is read through the bridge's liveness probe (never a
producer call).

There is NO new boot key (RULING R10): the umbrella's "exactly one
switch" law covers the js engine, whose failure hurts every tenant at
once. A plugin is operator-deployed; the operator's kill switch is the
plugin host itself (`plugins.yaml enabled: false`,
`POST /api/v1/plugins/{id}/disable`), and `plugin_disabled` is its
classification.

### 5.5 The health record is per (org, producer)

Review item 2. `setHookHealth(h.ID(), o)` keys the record by producer
only, and arm 5 reads it, so org A's failing group would flip the health
that org B's results classify under (B reads `producer_down` while B's
breaker is closed). For plugin producers the record is keyed by
`(org, <pluginId>/<detectorId>)`: new accessors
`setPluginHookHealth(org, producer, outcome)` and
`pluginHookHealthOf(org, producer)` over a second map under the same
lock, selected by arm 5 when the producer id contains `/` (a JS row's
`det_` id never does). The JS rows' accessors and `jsrun.go` stay
untouched (read-only zone): a JS row is single-org by construction, so
its producer-only key was already per-org in effect. A skipped group
(section 4.2) writes nothing to either map. The legacy
`asyncTypeAvailable` (producer-only, used by selectors that have no org)
is not extended to plugin types: any selector reading a plugin type's
availability goes through the classifier's org-aware read, and an
implementer who finds a caller outside zone T records it for the master
before touching it..

## 6. Surfacing: the candidates read and the policy chain

D4 of the archived policy picker said no HTTP surface lists registered
plugin types, so the editor takes a typed `plugin:<id>` entry. S4b adds
that surface.

- `GET /api/v1/projects/{project}/detection-policy/candidates` (the
  existing read; the response gains a `plugins` array and a `tier0`
  object, both additive). Each `plugins[]` entry: `type`, `pluginId`,
  `detectorId`, `name`, `description`, `role`, `confidence`,
  `strictness`, `warning`, `generation`, `state`
  (`running | starting | down | disabled | conflict | unavailable`),
  `configKey` (the derived `p-<16 hex>` key of section 2.2, so a client
  saving the detector's config never recomputes the hash itself;
  metadata, additive, round-2 **SPOT 3**; the OpenAPI schema gains it),
  `nameable` (always true at the project plane; the flag is the generic
  row law), `reason`. METADATA ONLY: never the plugin's directory,
  digest, environment, stderr, or the config schema text (the schema is
  read through the existing settings route when a detector declares one).
- WHERE THE READ LIVES (review item 6): the handler is
  `internal/server/routes_detection_policy.go`
  (`handleDetectionPolicyCandidates`, which answers
  `{data, plane, runtime}` as a map, so `plugins` and `tier0` join it
  additively there) and the js row type is
  `jsdetector.PolicyCandidate` (`internal/jsdetector/port.go`), which is
  NOT edited: the plugin row is a NEW type `PluginCandidate` in triage.
  `fpolicy_read.go` is the policy-field read and is not the response.
  The server handler file is in the zone map (section 10).
- The `state` vocabulary and its source are the section 2.1 table.
- This read sits OUTSIDE any authorship filter, like the js rows
  (D5's ruling): a project maintainer sees which plugin types exist
  because the project plane may name them. A plugin type is instance
  metadata, not tenant content, so no cross-tenant leak exists; on a
  shared deployment every org's settings readers see every operator
  plugin's metadata. That is stated, not silent; the org-scoped plugin
  registration the umbrella deferred is what would narrow it.
- The per-role chain vocabulary (D3) extends: Matching type: every
  REGISTERED plugin type whose role is `primary` (whatever its state,
  as the spec delta says: a down plugin's type stays selectable with
  its honest state shown, because the policy names intent and the
  fallback is declared);
  Suggestions: plugin types whose role is `suggest` (the ordered list,
  the first hit wins, the declared confidence shown); Active types: all
  plugin types; Fallback: never a plugin type. The typed
  "Add a plugin type" entry stays for names no loaded plugin owns (a
  stored policy that names a plugin removed since), rendered with the
  honest `unregistered` note.
- `warning` renders wherever the type is enabled, as the assertion-strict
  warning does (untrusted text, escaped).

## 7. The customs kind (RULING R9, FOR REVIEW)

THE FACTS. Custom patterns are routing rules, not identities: tier-0,
evaluated BEFORE the computed ladder, pointing at a defect (replace,
supplement, standalone; `link_kind` match | manual | custom;
`proposed_by = 'custom'` on suggestions). They are not policy types
(a layer naming one is the 400 of `fpolicy.go`) and the detector model
(Keys hashed into a registry, one fingerprint to one defect) is a
different shape. The umbrella's ruling is that the `custom_patterns`
table becomes ONE DETECTOR KIND on the plugin wire, and that the
detector platform wires AROUND the customs pass and NEVER re-implements
the matching engine.

THE RULING. The customs kind is the detector platform's VIEW and
PROVENANCE of the tier-0 pass, not a second matcher:

1. KIND VOCABULARY. The platform's kinds are `builtin | plugin | js |
   custom`, one function `DetectorKindOf(source)` (new, in
   `internal/triage/customs_kind.go`) maps a defect/suggestion's
   provenance (`match_source`, `link_kind`, `proposed_by`) to a kind,
   so every surface says "matched by" in one vocabulary.
2. THE DESCRIPTOR. The detector listing (the candidates read's
   `tier0` object) describes the customs kind with the SAME descriptor
   shape a plugin's `detector.describe` returns (id `custom-patterns`,
   `kind: custom`, `evaluation: host`, `types: []`, plus the project's
   active pattern count and the highest priority), so the one detector
   list is uniform across kinds. The active count and the highest
   priority come from an EXISTING customs read, `ListCustomPatterns`
   (`custom_patterns.go`, whose rows carry `Active` and `Priority`),
   counted and maxed in `customs_kind.go`: no new `active` predicate, no
   SQL of the kind's own (review item 8). A custom is never in `enabled[]`, never
   a primary, never a suggest entry; `tier0` states that customs run
   first and outrank the chain.
3. NO DELEGATING RESOLVE (review item 8). The earlier `CustomsKind.Resolve`
   is DROPPED. Nothing in production would call it (`resolveMatchTx`
   calls `customPassTx` directly and stays read-only), so "the kind agrees
   with the pass because it calls the pass" could never fail, a
   tautology that gates nothing. The kind is the VIEW: the descriptor
   (2) and the provenance vocabulary (1), nothing that evaluates. The
   `customs_kind.go` file holds `DetectorKindOf`, the descriptor builder
   and the `ListCustomPatterns` count, and no matcher. Wire side:
   `detector.detect` is NEVER served by an out-of-process producer for
   this kind; the kind is host-evaluated and its descriptor says so.
   (If a later change gives the kind a production caller, a delegating
   adapter may return with that caller as its proof; not here.)
4. THE ORDER LAW (pinned): a plugin or js primary can never attach a
   failure that a tier-0 replace or standalone custom claimed; a
   supplement custom composes (the computed or plugin match stays, the
   custom-kind link is added). The platform changes nothing in
   `resolveMatchTx`.
5. THE ZONE. `custom_matcher.go`, `matcher.go` (the `resolveAttachTx`
   and `resolveMatchTx` bodies), `overrides.go`, `retriage.go`,
   `custom_patterns.go`, `custom_backfill.go` are READ-ONLY for this
   change. If the adapter needs an exported seam, it is a NEW function
   in `customs_kind.go`; an edit to an archived file needs a master
   ruling recorded here first.

ALTERNATIVE CONSIDERED, NOT TAKEN (R9b, deferred BLOCKED for the
owner; the review rules the deferral right): plugin-SUPPLIED pattern rules, a plugin returning regex pairs
that the host compiles with the existing matcher and feeds the customs
pass as extra candidates. It would let an out-of-process producer enter
the tier-0 priority law (priority, created_at, target defect state,
confirm gate) with no human author, which the owner's customs model
("User can decide for auto merge") does not cover. It needs the
owner's word on who may write tier-0 rules; the wire above does not
preclude it (a future `detector.rules` method).

THE COMPOSITION GATE (section 10, task 9), rebuilt to test what
carries weight (review item 8):

- AN ALLOW-LIST AST TEST on `customs_kind.go`: the file may call ONLY a
  named set of functions (`ListCustomPatterns`, the standard library's
  `sort`, `strings` and `fmt` helpers it names, and its own functions);
  any other call fails the test. An allow-list, not a ban on `regexp`
  and `overrideMatcher`, because a ban misses the kind calling
  `customCandidatesTx` or `attachCustomLinkTx`, or writing its own
  `active` SQL for the tier-0 count.
- A `DetectorKindOf` TABLE over EVERY real `match_source`, `link_kind`
  and `proposed_by` value the tree can write (enumerated from the
  schema and the writers: `match_source` values, `link_kind` `match |
  manual | custom`, `proposed_by` including `custom`), each mapped to
  its kind, and an unknown value mapped to a named default with a test.
- THE ORDER LAW with a REAL plugin primary (task 9c): a replace or
  standalone custom beats a running plugin primary, a supplement
  composes, driven through `resolveMatchTx` with the real test plugin.
- The archived customs suites pass untouched; `git diff` over the
  read-only list is empty (modulo a recorded ruling).
- The tier-0 `active` count equals the active rows `ListCustomPatterns`
  returns on a fixture of mixed active and inactive patterns.

## 8. Authorship (who may register a plugin detector)

The JS ladder's ruling is that a tier's author must hold the role that
edits that tier's policy with NO standing filter, because a tenant
author's readable Keys can exfiltrate content they cannot read. The
plugin kind is the other side of the umbrella's trade ("plugins earn
network via the operator deployment boundary"):

- REGISTER: instance operator only. The path is the plugin directory
  (filesystem access), the optional digest pin in `plugins.yaml`, and the
  admin API `plugins:write` (an ADMIN resource, KindGlobal; never a PAT
  ceiling a tenant holds). No tenant tier can register, edit, or
  replace a plugin detector, so there is no tenant-authored Key channel
  and the no-standing-filter rule has nothing to guard at authorship.
- ENABLE: unchanged. Whoever may edit the plane's `fingerprint_policy`
  may name `plugin:<slug>` there (the shape law and the role law, plus
  the registry-aware check: a name no loaded plugin owns still
  validates, as today, and resolves `unregistered`).
- THE DIFFERENCE (named, per the brief): the js ladder authorizes
  tenant AUTHORS per tier; the plugin ladder authorizes ONE operator and
  gives tenants only an opt-in. A tenant enabling a plugin type sends
  that project's failure text (the `needs` fields, capped) to an
  operator-trusted process; that is the same trust the operator already
  extends to every plugin, now scoped by section 4.1 so only enabling
  projects' results reach it and never across orgs.
- Not decided here (deferred, section 11): org-scoped plugin
  registration, which would let one org's own sidecar be invisible to
  others.
- THE ADVERSARY OF THE PLUGIN LADDER (review's R11 note): the actor the
  scenario refuses is an ORG-STAMPED KEY holding `plugins:write`, not a
  project maintainer. The admin surface is refused for it by
  `instancePlaneGate` (`handlePluginRegister` in `routes_plugin.go`
  calls it before any wiring check; pinned by
  `it_orgs_tenancy_test.go`'s instance-plane case), so no org-stamped
  delegation can register or replace a plugin detector even with the
  scope string in hand. A project maintainer lacks the scope outright, a
  weaker case.

## 9. Generations and recompute

A plugin's `generation` is the formula identity; the plugin bumps it
when its Keys change meaning. The host does not diff Keys across
generations. The umbrella (`add-detector-platform/proposal.md`)
says: "ACTIVATING A GENERATION runs the recompute precedent: claims
re-derive from seeds under the new gen, bounded by the seed-job limits,
ADMINS NOTIFIED". The plugin path follows it (review item 9; the earlier
R12 "no activation event" contradicted the umbrella and is overruled):

- THE LAST-DESCRIBED GENERATION IS PERSISTED (round-2 SPOT 2). A
  change cannot be detected against the in-memory snapshot alone: the
  usual upgrade is the operator replacing the plugin binary and
  RESTARTING THE SERVER, and the first describe after boot has no
  previous snapshot, so no audit row and no event would fire while the
  marker's generation leg still re-derived facts: tenant defects would
  regroup silently, exactly what item 9 closed. The last-described
  generation of each producer is therefore stored in a settings row,
  `triage.detection.plugingen:<pluginId>/<detectorId>` (the value is the
  generation string; the precedent is the `detectionGenPrefix` and seed
  marker rows in the settings KV; a producer whose plugin is removed
  keeps an inert, tiny row). EVERY describe is compared against it,
  INCLUDING THE FIRST AFTER BOOT: an absent row records the generation
  and fires nothing (a first sight is not a change); a differing value
  is a change, fires the audit row and the event once, and the row is
  updated on the change IN THE SAME WRITE TRANSACTION as the audit row
  and the event's outbox row, the JS precedent (`Activate`: the active
  generation flips and the `detector.generation.activated` outbox row
  land together), so the event fires exactly once: neither lost nor
  duplicated. The SAME generation
  reappearing (a restart with no bump) fires nothing, now implementable
  because the comparison is against the stored value. ORACLE: restart
  with a bumped generation: the audit row and the event fire once;
  restart with the same generation: nothing fires. **SPOT 2**
- ON A CHANGED GENERATION (so detected) the host writes the audit row
  `detector.plugin.generation_changed` (in that transaction) and the seed
  job re-derives
  claims under the new `fp_gen` for the projects that enable the type
  (bounded by the seed job's window, chunk and priority limits).
- THE SEED MARKER'S GENERATION LEG (the edit item 1's zone carries; CORRECTED by the
  final seam review: the leg also carries the PRODUCER, as
  `<producer>@p<gen>.g<marker>` on both the write and the compare, because
  without it an ownership change between two plugins that describe the
  same generation string, the common default, reads the marker as current
  and the new owner's facts never land: every first failure under the new
  owner would open a fresh defect).
  Today the staleness check has two legs only on the JS path
  (`seed_job.go`: the config hash AND `seedJSWantGen`); the plugin path
  compares the config hash alone, so "invalidate the seed marker" has
  nothing to key on. The plugin path gains the same second leg: a marker
  is current only when its `ConfigHash` AND its `FPGen` equal the wanted
  pair, the wanted generation read from the describe snapshot
  (`p<generation>.g<marker>`). A unit whose type has no described
  generation yet (declared, never described) is skipped for this tick
  with the marker untouched. This is a `seed_job.go` edit, in the same
  zone as item 1's seed-path change.
- THE ACTIVATION EVENT. The existing `detector.generation.activated`
  event (`internal/notify/model.go`, org-scoped, default audience the
  org's admins) is sent to EACH ORG whose projects enable a type of the
  plugin whose generation changed, with the payload's existing flat
  fields (`orgId`, `detectorId` = `<pluginId>/<detectorId>`, `type`,
  `tier` = `instance`, `generationId` = the new generation string,
  `reseedProjects` = that org's enabling-project count, `message`; and
  `displayId` for a plugin producer is the PRODUCER ID ITSELF, because
  the display law covers ULIDs and a plugin id is not one),
  so an operator's plugin upgrade never regroups tenant defects
  silently. An org that enables no type of the plugin gets nothing. A
  cross-restart generation drop (the same generation reappearing) sends
  nothing. If the existing payload cannot carry `tier = instance`
  without a model edit, the implementer reports it to the master rather
  than inventing a field; the fallback ruling, if the owner wants the
  deviation, is a BLOCKED item carrying the umbrella's words, never
  "deferred"..

## 10. The zone map (one owner per file while this change is in flight)

Zone P, the plugin package (`internal/plugin/`): `protocol.go`
(constants, wire types, `PluginAPI` 1.2.0), `resources.go` (the
`triage` resource and capability), `manifest.go` (the `detectors:`
key, validation), `host.go` (describe at handshake, the describe
snapshot, `DetectorProviders()`, the per-plugin rate limit on `log`
notifications in `onNotification`), `hooks.go` (the detect adapter and the
response validation), `protodoc.go` and `gendocs` (the generated
reference), `testplugin/main.go` (the adversarial modes).

Zone T, triage (`internal/triage/`): `plugindetector.go` (NEW: the
family adapter, the bridge hook and its per-process in-flight lock,
grouping, the probe, the validation, the generation event),
`fingerprint_hook.go` (`runFingerprintHooks` split; the attach that
keeps what it does not replace; the per-(org, producer) plugin health
accessors), `consumer.go` (`typedPrePass`: the group split), `seed_job.go`
(`seedChunkPinned`'s plugin path through the per-detector group call; the
plugin path's generation leg on the seed marker, section 9), `park.go`
(the `plugin_disabled` and transient arms, arm 5's per-org read),
`facts.go` (plugin producer resolution in `StorePluginFacts`),
`service.go` (registry registration of the family adapter),
`fpolicy_read.go` (the policy-field read, only if the editor's derived
config key needs a resolver there) and the NEW `PluginCandidate` row
builder in `plugindetector.go`, `detector_config.go` (the save-time
validation against the described schema through the derived key),
`customs_kind.go` (NEW: the kind vocabulary and the descriptor; no
resolver, section 7).

Zone S, server: `internal/server/routes_plugin.go` (re-attach on
reload and enable/disable), `internal/server/routes_detection_policy.go`
(`handleDetectionPolicyCandidates`, the response map gains `plugins` and
`tier0`; review item 6), `internal/server/openapi.go` (the candidates
schema, the plugin descriptor), `cmd/testorama-srv/serve.go`
(wiring the host's snapshot to the triage service).

Zone W, web: `web/src/components/settings/DetectionPolicyChain.vue`
(and the form it composes), `web/src/api/` (the candidates types),
`web/STYLEGUIDE.md` (the new state chips) and the journey spec (the
policy picker's precedent). SEQUENCING (review item 6): the open change
`fix-ledger-sweep-1` currently HOLDS `DetectionPolicyChain.vue` and
`routes_detectors.go` (its tasks 2 and 4); zone W's task 10 starts only
AFTER the sweep has landed, and no task of this change edits
`routes_detectors.go` (it is not in the zone map; the candidates
handler is `routes_detection_policy.go`).

Zone G, docs: `docs-site/docs/developers/write-a-plugin.md` (a detector
provider section), the generated plugin reference and
`schemas/plugin-protocol.v1.json`, `docs-site/docs/guides/defects.md`
(the chain and the tier-0 note).

READ-ONLY (archived zones): `custom_matcher.go`, `matcher.go`,
`overrides.go`, `retriage.go`, `custom_patterns.go`,
`custom_backfill.go`, `host_hash.go`, `breaker.go`, `jsdetector*.go`,
`jsrun.go`, `internal/jsdetector/port.go` (`PolicyCandidate` and the
service port; the plugin row is a new type, not an edit), and
`fpolicy.go`'s `validateDetectionFields` (the derived config key fits
its grammar unedited). `breaker.go` and `host_hash.go` stay untouched on purpose
(the plugin path feeds them as they are).

THE ONE NAMED EXCEPTION (ruled after the triage lane's report, before
its review): `internal/triage/jsdetector.go`, the PLUGIN branch only
of `asyncIdentityFor`. On the read path a hook-owned type's `fp_gen`
was computed as the marker's generation, so a fact stored under
`p<gen>.g<marker>` was never found, and two spec scenarios ("Recovery
re-drives the park", "A supplement composes with the plugin match")
were red on exactly that. The branch that resolves a plugin type's
identity may call the plugin identity resolver (or route through
`asyncIdentityTx`); the JS branch stays byte-identical and pinned by
the existing JS suites; no other line of the file changes. Zone T owns
that branch for this change.

ONE COMPILE (ruled the same way). The host compiles a described
`configSchema` at describe, hermetically, under the dialect rule and
the expansion bound (G15, G16). The save-time path REUSES that compiled
schema through an accessor on the host's snapshot (zone P adds it) and
never compiles the text again: two hermetic compiles would drift, and
the second would not know the first's bounds. Until the accessor
lands, a local hermetic compile with its own validation-time bound is
the interim, and it is removed when the accessor is used.

## 11. Deferrals, with the reason

- A plugin PREVIEW (merge and split counts before enabling): it would
  call a plugin with content the previewer might be filtered from, so
  it needs the authorship-style no-standing-filter gate designed on its
  own. Until then the `warning` text and the determinism probe are the
  guards.
- Plugin-supplied pattern rules (R9b): needs the owner's word.
- Org-scoped plugin registration (the umbrella's last-priority native
  plugin scopes): single-org instances are the current need.
- Refinement edges from plugins (R6): needs a corpus oracle per
  claimed edge.
- A read-only MCP verb listing detectors (the js design allowed it to
  join here): no consumer asks, it adds an `mcp` delta and a scope
  review; the candidates read already serves the web. Recorded, not
  dropped.
- Cross-restart Key drift without a generation bump: a plugin bug the
  host cannot see without comparing against stored Keys; frozen facts
  bound the damage to new results.
- A per-method response cap enforced in the read loop (the framing
  scanner has one global ceiling): the 64 MiB framing cap plus the
  4 MiB parse cap is the accepted bound.
- Cross-spawn Key drift under the determinism probe (the probe runs
  within one process lifetime, section 5.2).

## 12. The rulings the opus review must rule on

R1 the capability name `provider:triage.detector` with a new `triage`
resource (versus `provider:defects.detector` under the existing
`defects` resource); R2 one family adapter reading an atomic snapshot
(no registry `Unregister`); R3 grouping by (org, detector, generation,
config hash) and the end of the all-hooks-get-everything batch; R4
one in-flight detect call per plugin; R5 the determinism probe (rate,
sample size, shuffled); R6 no `refines` from plugins; R7 the 16 KiB
input caps and the 500-request, 8 MiB call caps; R8 the 4 MiB detect
response cap; R9 the customs kind as a VIEW (the delegating Resolve is
dropped, section 7), with R9b plugin-supplied rules deferred BLOCKED; R10 no new boot key, the plugin host
is the switch, the new `plugin_disabled` cause; R11 authorship:
operator only, enablement unchanged; R12 OVERRULED by the review: a
plugin generation change sends the existing
`detector.generation.activated` event to each org whose projects enable
the type (section 9). The review's rulings on R1 to R11 are folded where
sections 2 to 9 state them; the items' additions are in section 14.

## 13. The vocabulary

testrun and testcase everywhere; the detector vocabulary adds `plugin:`
type names, `provider:triage.detector`, `detector.describe`,
`detector.detect`, and the kind names `builtin | plugin | js | custom`.
The vocabulary gate stays green.

## 14. Where each review item landed (the fold's map)

The final seam review of the whole slice as landed (opus, after the four
landings) added three corrections at the zone boundaries, each with its
oracle in the fix round: the activation event's enabling-orgs query
honours the deploy plane (the boot active set), not only the four stored
planes; plugin facts are stored under the identity pinned FROM THE CALL
(the group's producer and the generation the plugin echoed for that
call), dropped and retried when that identity changed inside the join
window; and the seed marker carries the producer (the generation leg
below).

The final review's third pass was completed by the fallback reviewer
while the opus reviewer's quota was out, the opus reviewer's own gates
(all green) read from disk; it swept the supervise loop one leg at a
time and found three state legs with no deterministic oracle, with their
harms shown (`c8d5a3d3` closed the windows before it; `cbaeb5d2` gave the
six legs an oracle each; `a9f855af` the one-line hardening its re-check
recommended). The opus confirmation follows on the record.

The addendum's re-check (opus, at `36888dd4`) confirmed the three
landings by mutation and found five gaps in their oracles and one in a
harness read, all closed in `c8d5a3d3` and `de30de5a`: the booking
row's prefix spelled once (the second spelling removed, the constant
exported from the triage package, which owns the row); the trigger
oracle anchored on the respawn, not on the booking; the harness read
that waits on an absent row; every supervise window given an oracle
that always lands in it, through two test-only hold points that cost
one pointer comparison each in production; the two-step order pinned
by an oracle on the audit sink; and a fourth window found on the way,
a plain disable before the attach, closed in the attach guard.

The fix round before it surfaced a fourth, closed the same way: the
seed job's discovery had no plugin leg in its hash, so the re-seed the activation
event promises waited for an unrelated policy write or a restart. The
hash now carries the booked generation rows and the live owner table,
as the JS activation leg does; measured, one discovery scan costs
about 70 ms per thousand projects against a 15 second tick, so nothing
is debounced. And the seed trigger lane found the re-arm race in the
host: a plugin disabled and enabled at once was read as a crash by the
replaced supervise loop, in three windows (the death branch, the attach,
the failed handshake), each of which could detach the re-armed process,
count a crash against the breaker or start a second loop. The loop now
carries a generation and decides every step against it and against the
process it supervises (section 2.1, the sent contract).

| item | landed in |
|---|---|
| 1 seed job sends every project's failures to every plugin | section 4.1 (the seed path through the group call, the lock at the bridge, per process), section 10 (seed_job.go in zone T), tasks 4 |
| 2 health is instance-wide; attach resets the map; one producer id | section 3 (the one producer id, attach keeps what it does not replace), section 5.5 (per-(org, producer)), tasks 4 and 5 |
| 3 down or starting plugin reads `unregistered` | section 2.1 (manifest role, the state table), section 3 (a hook for every declaring plugin), section 5.1 H5, 5.2 F4 and F5, section 5.4 (the arm order) |
| 4 a plugin detector's config has no storable key | section 2.2 (the derived key `p-<16 hex>`, the save-time schema path) |
| 5 budget skips punish healthy orgs | section 4.1 (instance-wide host breaker stated), section 4.2 (no outcome, park, rotation), section 5.1 H8 and H9, section 5.2 (the probe's accounting) |
| 6 candidates read outside the zone map; sweep holds files | section 6 (where the read lives), section 10 (zones and the sequencing), tasks 7 and 10 |
| 7 garbage rows | section 2.2 (name and description caps, control and bidi), section 2.3 (one Key law, raw-byte check, NUL dropped), section 5.3 G6, G13, G14 |
| 8 the customs gate is a tautology | section 7 (Resolve dropped, `ListCustomPatterns`, the allow-list AST, the table, the order law), tasks 8 and 9 |
| 9 R12 contradicts the umbrella | section 9 (the event, the marker's generation leg), section 10, spec delta (plugins), tasks 4 and 6 |
| 10 the tasks' ladder | tasks 1, 4, 10; section 6 (the offer), section 2.2 (among loaded manifests, owner removal), section 5 test homes |
| the master's probe, after approval: the schema compile follows a `file://` `$ref` | section 5.3 G15; spec delta (plugins), the hermetic schema requirement; tasks 1 and 2 |
| the triage lane's report: a read-path identity gap blocks two scenarios; the schema compiled twice | section 10 (the named exception in `asyncIdentityFor`'s plugin branch; ONE COMPILE through a host accessor); tasks 3 and 4 |
| the docs lane's report: no signal at load for a same-type duplicate; the wire's last spot re-check: the published reference rendered a regex wrong through an unescaped brace | section 2.2 (the conflict row at first sight, `detector.plugin.conflict`); task 2 (the conflict audit; the brace escape and the compiler row's skip/fail split) |
| the docs lane's fix round: the x-identity annotation has no effect on the plugin path; the design had said it kept its meaning | section 2.2 (the annotation accepted and inert; the dead plugin branch removed, task 4); the docs (write-a-plugin.md) state it |
| the wiring's review (sonnet, nine mutations): the one-transaction booking, the attach and unwire calls | section 3 (the per-org record's two reset moments; no reset on a crash respawn); spec delta (plugins), the seam requirement's corrected sentence and two scenarios; tasks 4 and 6 |
| the wire's second review (opus, seven mutations): the sent contract holds in the product code, but a refused describe could become the kept display unproven, an answered call could read as a death at random, and a deliberate stop counted as a crash | section 2.1 (THE SENT CONTRACT: the `stopping` row, ErrNotSent, ErrStopped, the answered-then-exited read order); spec delta (plugins), the scenario 'An operator disables a plugin with calls in flight'; tasks 2, 4 and 5 |
| the wiring lane's report: a disabled plugin's row lost its described name; a reload was a no-op unless the settings changed | section 2.1 (the last valid describe is kept for display; zones P and T), section 2.2 (a reload rebuilds on a changed plugin directory; zone S); spec delta (plugins), the scenarios 'A disabled plugin keeps its described name' and 'The owner is removed'; tasks 2, 3 and 6 |
| the triage review of record (sonnet, with mutation tests): the retry set keeps ids that are never served and one org can fill the cap; a partly served group forgets its unsent chunks; the cross-org oracle the spec names did not exist as a test; a stored config failing a later describe must be refused, not sanitized | section 2.2 (the sanitize exemption ruling), section 4.2 (the retry set's liveness and per-org share); spec delta (plugins), the stored-config scenario; tasks 1 and 4 |
| the wire's review of record (opus): an exponential schema must be refused at describe; refusal details reach the audit table unbounded; the owner-changed text when a plugin is added; a held handle can call a starting process; the doc comment | section 5.3 G16; section 2.2 (the ownership ruling; the zero-width and separator refusal), section 5.2 F4 (the arc, not `unavailable`); spec delta (plugins), the expansion requirement; tasks 1 and 2 |
| R3 (detect wire only), R4 (`pr.call`), R5 (probe accounting), R10 (arm order), R11 (adversary), R12 (overruled) | sections 4.1, 4.2, 5.2, 5.4, 8, 9 |

Round 2 (the spot re-check; the earlier items 2 to 8 and 10 are closed):

| spot | landed in |
|---|---|
| SPOT 1: a seed deferral must not let the marker land over holes | section 4.1 (the `errSeedDeferred` sentinel, no marker, no outcome; the oracle), spec delta (seed requirement), tasks 4 |
| SPOT 2: the last-described generation persisted, so a restart upgrade is detected | section 9 (the settings row, compare every describe including the first after boot), spec delta (identity requirement), tasks 6 |
| SPOT 3: `configKey` on each candidates entry | section 6 (the entry list), spec delta (candidates requirement), tasks 7 |
| notes for the implementer | section 3 (the `SpawnEpoch` accessor in `host.go`, zone P), section 9 (`displayId` is the producer id), section 2.2 (the inert-key edit sits in `detector_config.go`, zone T) |

The three passages for the re-check: SPOT 1, SPOT 2, SPOT 3 above.

THE OPUS CONFIRMATION (2026-11-28, on the record). The slice closed on
the fallback reviewer's verdict while the opus reviewer's quota was
out; that reviewer resumed the same evening and CONFIRMED the verdict
on its own evidence: its third-pass gates all green at `977f37d4`
(build and vet; the server suites under `-race`, 478 s; the triage
`TestPlugin*` under `-race`, 817 s; `internal/plugin/...`, 148 s); its
seven mutants each killed 3 of 3 by their own oracle; the seven legs
of `cbaeb5d2` and `a9f855af` each killed 3 of 3, re-run by itself on a
copy, one leg removed at a time (one of them planted by hand after its
driver's first two runs wrote no edit and were discarded); the reap
probe clean across fifty re-arm cycles in three shapes. The six
rulings, seconded: (1) F2's dropped lower bound is right, the
`plugin.started` stamp is the audit drainer's write time, which
nothing orders against the booking, and S1 already waits for the
marker leg, which only exists after the respawn's describe; (2) W2a's
host `Stop` is right, the stop-mark window is "marked and still the
current process", which `DisablePlugin` cannot reach because it
clears the process first; (3) W2b's direct call into the breaker's
step runs the production step itself, and what triggers it is pinned
by H1; (4) the order law read from the row's side is exact, under the
plugin's lock on the publishing goroutine; (5) the hold points cost
one inlined atomic load and nil test per spawn, never per call, and
are nil in production; (6) the fourth window's one-line fix gives
`attachIfCurrent` its siblings' state check, and W4's three red lines
are the bug's three effects. One note for the ledger, not a fix:
`TestDetectorRearmDisableEnableAtOnceIsNotACrash` (P1) failed once on
the unmutated tree at load about 15, its "held in its handshake"
shape timing out on a fixed 5 s wait; the window oracles have replaced
it as evidence, so it is a load-sensitive gate flake to measure and
widen, or whose covered shapes to retire (`openspec/FOLLOWUPS.md`).
