# plugins Specification

## ADDED Requirements

### Requirement: The JS detector registry adapter and the project-aware resolver

The system SHALL host every js:&lt;g|s|p&gt;.&lt;slug&gt; type through ONE
js-runtime adapter registered on the Detector registry (the placement
authority — IsAsyncType answers async for the whole js: family), and
SHALL resolve each name through a project-aware resolver: the result's
project maps to (org, space, project), the name's tier picks the
lookup plane, and the detectors row's id — never the adapter's — is
the detector_id threaded through the classifier's ownership arm, the
gen-aware fact read, parkResultTx's detID, StorePluginFacts'
producer column, and the breaker key (org, row id): one org's bad
detector never trips another org's circuit.

#### Scenario: The row id is the identity everywhere

- **WHEN** a js:p.foo fact stores, a result parks waiting on js:p.foo,
  and the producer's breaker is probed
- **THEN** result_fingerprints.detector_id, result_fp_parks.detector_id
  and the breaker key all carry the detectors ROW's id (the adapter's
  registry id appears nowhere in stored rows or breaker state), and a
  second org running a same-slug detector of its own hashes, parks and
  breaks independently

#### Scenario: Resolution follows the result's chain only

- **WHEN** a policy names js:s.foo and the owning project's CURRENT
  space holds no live space-tier row for that slug, or names js:g.foo
  with no live org-tier row in the result's org
- **THEN** the name classifies unregistered (deterministic — immediate
  fallback) regardless of whether the requesting actor's org owns a
  live row — never the actor's org, never a global namespace

### Requirement: The detectors table and immutable code generations

The system SHALL store JS detectors in a table keyed
(org_id, tier, owner_id, slug) with tier ∈ {org, space, project},
org_id always the owning org, ids prefixed det_ + ULID body (display
DET-&lt;last7&gt; per the ULID display law), and SHALL keep every code
generation as an immutable row (draft → active → retired) that
survives the detector's deletion as the audit trail; deletion is soft
and a same-slug re-create mints a NEW row id so its facts can never
match the old rows' (the host-side domain tag embeds the row id).

#### Scenario: Slug reuse never matches old facts

- **WHEN** a detector row is deleted and a new row is created with the
  same (org, tier, owner, slug), and the new code computes the same
  key bytes an old-generation fact stored
- **THEN** the new row's stored hashes differ (the domain tag names the
  new row id) and its probes never read the old rows — the freed
  unique key re-registers cleanly with zero cross-generation claims

#### Scenario: Generations are immutable and audited

- **WHEN** a draft is activated and later code is replaced
- **THEN** the activated generation row is never edited (a new draft
  mints a new generation row), the trail carries who drafted,
  activated and retired what when, and the migration's down path drops
  both tables whole on each dialect

### Requirement: The JS generation tag

The system SHALL speak every JS fact under the exact composite
fp_gen string `c&lt;codeGen&gt;.e&lt;engineVer&gt;.g&lt;marker&gt;` — codeGen the
ACTIVE generation row's code hash, engineVer the vendored .wasm
checksum (an engine bump IS a deliberate regrouping), marker the
per-(project, detector) x-identity generation marker keyed by the row
id — and asyncFactGen SHALL learn codeGen from the activated
generation row (never from the draft); the seed marker SHALL be
invalidated by ACTIVATION (not only the config-hash), and each seed
chunk SHALL pin one generation for its whole run.

#### Scenario: Activation re-keys without a config change

- **WHEN** a detector's new generation is activated with zero knob
  changes (the planes hash is unchanged)
- **THEN** the seed marker reads stale (its completed-under generation
  differs from the current composite), the bounded seed job re-derives
  under the new tag, and facts from before and after the activation
  coexist as distinct identities on the same result

#### Scenario: A chunk never mixes generations

- **WHEN** a seed chunk is mid-flight when an activation lands
- **THEN** the chunk completes under the generation it pinned at its
  start and the next chunk re-pins — no chunk stores facts under two
  tags, and convergence is the marker's own staleness check

### Requirement: The consumer's project-and-generation batch split

The consumer's typed pre-pass SHALL split the JS family's execution
by (project, generation) — today one hookBatch crosses projects and
mixes orgs; each group runs as its own sandbox batch under its own breaker scope,
so one org's failing detector counts against that (org, row id)
circuit only, and a mid-batch activation never mixes generations in
one VM batch; the plugin-hook path keeps its existing batch shape.

#### Scenario: One org's breach does not park another org's results

- **WHEN** a consumer batch carries failing results of two orgs, both
  with js:g primaries of their own, and org A's detector breaches its
  budget
- **THEN** org A's results fold the failure (breaker count, no facts
  from the breached run) while org B's results complete and attach —
  the breaker key carried org B's own row id

### Requirement: Detector authorship ACL

The system SHALL gate authorship on the no-standing-filter law per
tier: the org tier (js:g.) to the ORG OWNER ONLY (the org admin is
content-blind — OrgContentScopes' empty bundle and
OrgRoleBypassesStandingFilters' admin-exclusion make the intersection
of "edits the org plane's fingerprint_policy" and "bypasses standing
filters" exactly the owner), the space tier (js:s.) to a space admin
who bypasses standing filters on EVERY member project (an explicit
per-project grant carrying a standing filter narrows a space admin —
the check fails closed), the project tier (js:p.) to the project
maintainer/admin — never the developer/triage role; the check runs at
AUTHORING time and is RE-CHECKED at ACTIVATION (memberships, space
composition and grants may have drifted since the draft), and the
activation records the re-check.

#### Scenario: The filtered author gets a blind 403

- **WHEN** a standing-filtered developer, a space admin filtered on a
  member project, or an org admin (content-blind) attempts any
  authoring action on any tier
- **THEN** the answer is 403 naming WHO was refused and the TIER's
  requirement — the body reveals nothing about whether the slug or
  row exists, and the same 403 answers for a nonexistent slug

#### Scenario: Stale authorship fails at activation

- **WHEN** a space-tier draft's authoring check passed, then the space
  gains a member project the author cannot read unfiltered, and the
  draft is activated
- **THEN** the activation re-check fails with the same 403 shape, the
  draft stays a draft, and the refusal is audited

### Requirement: The policy-save resolution hook and the tier grammar

The fingerprint-policy save path SHALL gain a save-time hook mounted
in the server's settings handlers (the KV planes validate SHAPE only
— the packages cannot see the registry) that resolves every js:*
entry of primary/suggest/enabled against the detectors table in the
SAVING plane's org — the resolution runs against the table whether or
not the kill switch is on (a switched-off runtime's saved policy
still validates) — rejecting with the honest 400 when the saving org
owns no live row for the name at that tier; and the tier grammar
SHALL hold: the instance and boot planes reject js:* outright, the
org plane may list js:g.* only, the space plane js:g.* and js:s.*,
the project plane js:g.*, js:s.* and its own js:p.* — a tier's names
are listable only at-or-inside the tier's owner plane.

#### Scenario: The cross-org 400 at save time

- **WHEN** org B's project plane saves an enabled[] naming js:g.foo
  that only org A's row owns
- **THEN** the save answers 400 naming the unresolved entry, nothing
  executes, and the same save under the kill switch off still answers
  400 the same way (resolution is table-based, not runtime-based)

#### Scenario: The plane grammar enforces

- **WHEN** the instance or boot plane saves a policy naming any js:*
  entry, or the org plane names js:p.*, or a project plane names
  another project's js:p.*
- **THEN** each save is the honest 400 naming the plane's allowed
  tier vocabulary — tenant-authored executable content is never
  nameable on the operator planes

### Requirement: The JS runtime kill switch

The system SHALL gate the runtime on ONE operator boot key,
triage.js_detectors, a *bool (nil = unset = the shipped default OFF;
explicit true/false the pointer pattern's three-state read), wired at
the server's service construction; OFF means the engine NEVER
instantiates (no wasm compile), authoring's create/draft/preview/
activate answer 409 with the reason while reads and listings stay
200, and a METADATA-ONLY adapter owns the js: family in the registry
so js:* entries with live rows classify kill_switch_off — the dead
cause made assertable, distinct from unregistered (the audit story
differs: an operator flipped a switch vs the slug never existed);
the adapter registers no Detect path and touches no engine.

#### Scenario: Off is honest about the cause

- **WHEN** the switch is off, a live js:g.foo row exists, and a
  project with js:g.foo enabled ingests failures
- **THEN** the classification is kill_switch_off (deterministic —
  immediate fallback, match_source='fallback'), the park path never
  runs, and the audit/cause distinguishes it from a never-registered
  slug's unregistered

#### Scenario: Authoring answers 409, reading answers 200

- **WHEN** the switch is off and create/draft/preview/activate are
  called, then the detector list and a detector's reads are called
- **THEN** the four writes answer 409 carrying the switch's name and
  the off state, and the reads answer 200 — a switched-off deployment
  stays inspectable

### Requirement: The stub-WASI surface and the vendored engine

The stub-WASI host module SHALL stub the vendored QuickJS-wasm
module's EXACT import section and nothing more — clock_time_get a
constant, random_get a fixed seed, fd_write discarded, and the
runtime's own needs (proc_exit, args_*, environ_*, fd_close,
fd_seek, fd_fdstat_get, fd_prestat_get, and the named interrupt
import env.should_interrupt) — with every import outside the shipped
set stubbed EBADF/ENOSYS and proc_exit treated as a trap (the script
died, not returned); an import-section PARSE TEST SHALL pin the
vendored module's imports as a subset of the allowlist with ZERO
path_*, sock_* or poll_oneoff imports, and the vendored .wasm SHALL
carry a pinned checksum plus a reproducible build recipe (exact
QuickJS-ng revision — the regex engine calls the interrupt check,
so quickjs-ng ≥ 2024 — flags, toolchain) whose rebuild missing the
checksum fails the vendor step.

#### Scenario: The parse test catches a drifted build

- **WHEN** the vendored .wasm is rebuilt and its import section grew
  (a new path_* or sock_* import, or any import outside the
  allowlist)
- **THEN** the parse test fails naming the unexpected import, the
  checksum pin fails the vendor step, and the engine never boots
  against an unstubbed surface

#### Scenario: The constants hold

- **WHEN** a script reads the clock or draws randomness through WASI
- **THEN** it receives the constant clock and the fixed-seed bytes —
  the WASI layer's determinism stands even where the JS layer's
  throws are bypassed (defence in depth)

### Requirement: The interrupt, the CPU pool, and the per-result budget

The runtime SHALL interrupt scripts through the named host import
env.should_interrupt (listed explicitly in the allowlist): QuickJS's
interpreter and regex engine call it between operations, and the host
answers interrupt when the per-result deterministic op-count budget
or the CPU-pool slot's wall deadline is spent; module instances are
created per result (WithCloseOnContextDone closes the in-flight
instance on context cancel) so ONE slow result's breach fails THAT
result — the batch continues with the next result, the breach folds
as the batch's ErrDetectorBudget outcome (the breaker counts, no
facts store from the breached result), and 499 healthy results never
park as timeout; the CPU pool SHALL have a bounded worker count
(triage.detector_cpu_slots, default min(4, GOMAXPROCS)), a queue
priority (consumer batches above the seed job above previews), and a
preview rate limit (one concurrent preview per org) whose overflow is
the 429 with the error code detector_preview_rate_limited and
Retry-After.

#### Scenario: One slow result does not sink the batch

- **WHEN** a 500-result batch contains one script that spins forever
- **THEN** the op-count budget interrupts exactly that result (its
  answer is nothing, its failure counts once toward the breaker), the
  other 499 results complete and store facts, and the batch outcome
  folds the breach — never a batch-wide timeout classification for
  the healthy majority

#### Scenario: The preview queue yields to production

- **WHEN** consumer batches are draining and a preview is requested
- **THEN** the preview waits behind the consumer work (bounded pool),
  a second concurrent preview for the same org answers 429 with
  detector_preview_rate_limited and Retry-After, and the pool's slot
  measurement starts the 250ms budget only when the slot is entered
  (queue wait never counts against a script)

### Requirement: The memory and stack ceilings

The engine SHALL pin the named ceilings: wazero
WithMemoryLimitPages(1024) — the 64MB hard ceiling — with QuickJS's
JS_SetMemoryLimit set WELL BELOW it (48MB), leaving headroom for the
module's static data, WASM stack and linear-memory slack so QuickJS
throws its catchable OOM BEFORE memory.grow fails at the wasm
boundary; the build recipe pins -z stack-size (1MB) and
JS_SetMaxStackSize sits below it (768KB) so the QuickJS check fires
first — no silent linear-memory corruption from a blown native stack;
the wazero config names the compiler mode on amd64/arm64 with the
interpreter mode the fallback elsewhere.

#### Scenario: The OOM is a JS exception, not a wasm fault

- **WHEN** a script allocates until the ceiling answers
- **THEN** QuickJS raises its out-of-memory error inside the sandbox
  (the result contributes no facts, the failure counts like any
  breach) — the wazero ceiling is never the first refusal the script
  sees, and the stack ceilings' ordering holds in the vendor checks

### Requirement: The spike gate

The JS runtime SHALL be gated by a measured spike BEFORE any engine
dependency enters go.mod: a reference detector script (the purity
API's realistic middle — parse, normalize, group-shape keying) run
over a named synthetic corpus (the generator corpus derived from the
frozen normalizer fixtures' shapes, 50k failures) measuring
results/s/core, p99 per 500-result batch, the fresh-context cost per
result, and the parse-vs-bytecode-vs-frozen-globalThis comparison
THAT SETTLES the purity choice; the numbers decide — the MASTER
decides on the numbers when the floor holds (p99 ≤ 250ms per
500-batch and the provisional throughput floor 200 results/s/core),
the OWNER decides only when the floor is missed (accept lower, ship
the goja re-exec'd-child fallback under rlimits with regexp2
MatchTimeout, or defer); the spike's harness lives on as a `just
bench` target, and wazero (and goja + regexp2 on the fallback path)
stay OUT of go.mod until the decision — the binary-size delta
reported with the numbers (the sandbox-worker subcommand slot in
testorama-srv's main switch reserved for the fallback's re-exec'd
child only).

#### Scenario: The floor holds

- **WHEN** the spike reports wazero meeting p99 and the throughput
  floor on the corpus
- **THEN** the master records the decision with the numbers table,
  wazero enters go.mod at the pinned version, and the goja fallback
  path is not built (the slot stays reserved, documented)

#### Scenario: The floor is missed

- **WHEN** the spike reports wazero below the floor on either axis
- **THEN** the numbers go to the owner with the fallback's own
  measured numbers and the binary-size delta — nothing is merged
  until the owner's call, and no engine dependency sits in go.mod
  meanwhile

### Requirement: Two-layer determinism and the pure per-result API

Determinism SHALL be enforced at BOTH layers with an oracle each: the
JS layer THROWS on Date, Math.random, performance, Intl, WeakRef and
error-stack capture (the vendored build and the purity shim replace
or refuse them), and the WASI layer returns constants (the stub
clock, the fixed-seed random) as defence in depth — a bypass of one
layer still meets the other; the host loops key(result) per result
(the batch array is never shown to user code, a fresh context per
result or the frozen globalThis per the spike's settled choice), one
detector declares exactly ONE type (slugs cannot contain dots — the
vocabulary law), one type stores at most one fact per result per
generation, and every answer walks ValidProducerKey → HostHashKey
(readable Keys in, host-side hashes stored — the sandbox never sees
a hash input).

#### Scenario: Each layer's oracle stands alone

- **WHEN** a script reaches for Date.now() or Math.random through JS,
  and another script reads the clock or draws bytes through WASI
- **THEN** the first throws the determinism error (its preview
  rejects), the second receives the constants (its second pass
  matches), and neither layer's test depends on the other's presence

#### Scenario: The shuffled preview rejects batch-position leaks

- **WHEN** a preview's first pass runs ordered and its second pass
  runs SHUFFLED and re-chunked over the same failures
- **THEN** any difference in the two passes' keys is reported as the
  mismatch it is (the script never activates), and a pure script's
  two passes agree byte-for-byte

### Requirement: The detector HTTP contracts, preview, and activation

The API SHALL expose the authoring lifecycle — create/meta, draft,
preview, activate, plus CRUD reads/listings scoped to what the caller
could author — with the preview bounded to the last N=200 failing
results the author can read, answering merge/split counts, sample
groups of both passes, and the shuffled-second-pass mismatch report;
a rate-limited preview answers 429 detector_preview_rate_limited;
every route enters the OpenAPI table (the drift and golden tests
extend), the MCP surface is RULED OUT for this slice (authoring
executable content stays on the human-in-the-loop GUI/HTTP lanes —
the agent-credential lane may gain read-only listing with the plugin
protocol's MCP exposure, recorded as the ruling's reason), and
ACTIVATION notifies the org's admins (the recompute precedent): the
audited activation emits a subscribable detector.generation.activated
event whose default audience is the org's admins, carrying the
detector, tier and generation.

#### Scenario: The preview answers the author's question

- **WHEN** an eligible author previews a draft
- **THEN** the answer carries the N it ran over, the merge/split
  counts against the current active generations, sample groups, and
  the second-pass mismatch verdict — and a rate-limited call answers
  429 with the code and Retry-After

#### Scenario: Activation is audited and announced

- **WHEN** a generation activates after the ACL re-check passes
- **THEN** the audit row and the org-admin notification both land
  (the event names the detector, tier and generation), and the seed
  obligation the activation creates is visible to the admins it
  notifies

### Requirement: The authoring GUI

The web UI SHALL ship the owner's literal ask in this slice — "add
algorithm just with … js directly in the gui" — as a detector
authoring surface: the tier-scoped list, the meta form (name,
description, the config JSON Schema edited as stored text), the code
editor rendering stored code as UNTRUSTED TEXT (CodeMirror 6 — CSP
rules out Monaco; the CSP unchanged; the code is never evaluated in
the browser), the preview diff view (counts, samples, the mismatch
report) and the activate flow with the staleness re-check surfaced;
the surface follows the testorama-design process (tokens and product
truth from DESIGN.md/PRODUCT.md, the ui/ primitives and laws, the
designSystemLaw ratchet lists stay empty, purposeful motion with
reduced-motion respected), every id shown reads DET-&lt;last7&gt; with
the full id in the title, and the change carries the opus UI review
plus screenshot-verified evidence per the pipeline law.

#### Scenario: Code renders as text, never as script

- **WHEN** the editor displays a stored draft
- **THEN** the code renders through CodeMirror as untrusted text
  (no eval, no script injection path, the CSP header unchanged), and
  the save path round-trips the bytes the server stored

#### Scenario: The tier's author sees the tier's detectors

- **WHEN** an org owner, an eligible space admin and a project
  maintainer each open the authoring surface
- **THEN** each sees exactly the tiers they may author (listings
  scoped like the API's), the 403 shapes surface as the design-law
  error states, and the visual verification evidence (screenshots
  against the tokens) accompanies the change

## The re-check's three + two (folded at r2)

- **THE FAMILY LOOKUP**: the registry's exact-name `owner[t.Name]`
  map gains a PREFIX-OWNER slot — when no exact owner exists and the
  name starts `js:`, the family adapter answers. Zone B gains
  detector.go (the shared-file list with it).
- **THE KILL-SWITCH ARM ASKS THE RESOLVER**: the arm checks a live
  row (a table read — works with the switch off): live row →
  kill_switch_off; NO row → falls through to unregistered. Scenario:
  switch off + no live row → unregistered (distinct audit stories).
- **JS ROLE/CONFIDENCE**: ruled — JS detectors are PRIMARY-role only
  in this slice with a fixed declared confidence (high); suggest-role
  is DEFERRED (its own spec when a need names itself). The four
  readers (matcher.go:315, facts.go:300, fpolicy.go:618/625,
  detector_config.go:57/63) get the fixed answers via the family
  adapter's TypeRole/DeclaredConfidence — project-independent by
  construction (the role is the family's, not the row's).
- **FP_GEN'S LEGACY NAMESPACE**: existing non-JS facts carry the
  plain integer marker; JS rows carry `c<codeGen>.e<engineVer>.g<marker>`
  — distinguishable by the leading `c` + the dotted shape; the
  resolver treats a legacy marker as gen 0 (recorded).
- **THE BREAKER'S PRE-ACTIVATION KEY**: before the first activation
  there is no row id — the breaker key falls back to
  (org, `draft:<slug>`) for the preview path only (never the
  consumer's; the consumer only sees activated rows).
