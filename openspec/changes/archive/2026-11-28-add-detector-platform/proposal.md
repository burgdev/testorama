# The detector platform: extraction, policy, assertion-strict, plugin protocol, JS detectors

## Why (the owner, 2026-11-21, verbatim)

"Move our two defect detection code into two plugins. Make it more
generic, options select which run and what is the main one. We can
add more algorithm, like strict by assertion or stuff. Maybe we need
to support plugin settings as well. Would it be possible to even add
algorithm just with for example js directly in the gui? So any
project (or global) could add custom ones?"

## THE JS RUNTIME: CURRENT DESIGN

> THE CANONICAL SECTION (2026-11-24: the second opus review's ten
> items, folded). ONE authoritative statement of the script-runtime
> rulings and their corrections. Every history section below that
> carried a JS-runtime ruling is marked SUPERSEDED and defers here
> on conflict; the banners name what stays live.

### THE MODEL

Scripts vs Plugins, ONE underlying system: the JS sandbox is the
shared SCRIPT RUNTIME (one engine, many mount points); real
out-of-process plugins stay the full-power tier; BOTH are
adapters onto the ONE Detector interface — the engine sees only
the interface, zero change per producer type. THE CRITERION
(sharpened): a mount point is scriptable when it is
DETERMINISTIC, STRINGS-IN/STRINGS-OUT, needs NO I/O, AND A PURE
FUNCTION OF ITS OWN INPUT — one result in, facts out; no
cross-result state, no batch-position dependence. Mount points:
defect detectors (this umbrella's first), result tagging at
ingest, custom normalizers, simple transforms — later slices
reuse the SAME runtime and budgets. Trackers/notifiers/importers
(anything touching the network) stay plugin-only forever: the
reduced functionality IS the trade that makes GUI authoring
safe for any admin.

WHY NO SCRIPT NETWORK (the owner's ruling): scripts are
any-admin, browser-authored, instantly deployed — no deploy
gate. Network from there = SSRF + exfiltration + secrets-in
code. WASM zero-host-imports makes those impossible BY
CONSTRUCTION; plugins earn network via the operator deployment
boundary.

PERFORMANCE (the honest numbers): the Go builtins are
effectively free (ns-us per result) and STAY Go — 'ours does not
need to be the js ones' is answered NO; JS is opt-in; JS is
~10-50x per string op but batched and budget-capped; the real
cost at sustained millions-volume is consumer throughput loss
proportional to the JS share — hence opt-in per project and the
spike gate.

### PURITY ENFORCED

A FRESH QuickJS context per key(result) call (or a frozen
globalThis — the implementation choice, settled by the spike):
no state can survive between results. The per-result API: the
host loops key(result); the batch array is NEVER shown to user
code. The determinism surface: Date/Math.random/performance/
Intl/WeakRef/error-stacks throw. Input caps 16KB message/trace;
code <=64KB; output validated; <=4 facts/result. THE PREVIEW
RUNS TWICE AND REJECTS ANY DIFFERENCE — and the second pass is
SHUFFLED + RE-CHUNKED: the same-order preview cannot catch a
batch-position leak; shuffle + re-chunk can.

### AUTHORSHIP (the security fix)

A tier's author needs the role that edits that tier's
fingerprint_policy WITH NO STANDING FILTER — the author must be
able to read every failure their detector will ever see:
project tier (js:p.): the project maintainer/admin; space tier
(js:s.): a space admin sans standing_filter; org tier (js:g.):
the org owner/admin. NEVER the developer/triage role. The
channel this closes: a standing-filtered developer authors a
detector whose Keys copy unseen failure content into defect
groups the author CAN read — the readable Key IS the
exfiltration channel even with zero network. ORACLE: a filtered
author gets 403.

### ORG ISOLATION IN THE DATA MODEL

The detectors table is keyed (org_id, tier, owner_id, slug) —
tier ∈ {org, space, project}; owner_id the owning org/space/
project; org_id ALWAYS the owning org (the space's org, the
project's org). js:g.<slug> is the ORG tier, never instance-
global: org-A code running on org-B failures is cross-tenant
execution, and readable Keys are an exfiltration channel even
without network. Names resolve through the RESULT'S PROJECT'S
org + current space ONLY — never the requesting actor's org,
never a global namespace. BATCHES SPLIT BY (project, detector
generation): one project, one generation per batch execution —
a mid-batch activation never mixes generations. THE MIGRATION:
result_fingerprints gains fp_gen + detector_id, both TEXT NOT
NULL DEFAULT '' — the re-key story: '' is gen-0/builtin; the
host writes both columns from the first async fact onward;
facts carry detector_id + fp_gen so a slug reuse can never
match old facts. ORACLE: org-B enabling org-A's slug → 400 at
policy save; nothing executes.

### PARK SEMANTICS (the split-brain closed)

Async primary unavailable or no-fact ⇒ NO attach, the result
parks (suggestions only) and the missing-facts sweep re-enqueues
(5min/24h, <=3 attempts, the negative-fact outcome recorded) —
for TRANSIENT CAUSES ONLY: producer down, timeout; bounded by
triage.async_park_max (default 1h). Every DETERMINISTIC cause
attaches the declared builtin fallback IMMEDIATELY with
match_source='fallback' (shown on the defect) — kill switch
off, breaker-disabled, type unregistered, space move (the
project's js:s.* entries disabled on move/ungroup, audited).
NEVER an hour of park for a cause that cannot heal.

### THE KILL SWITCH (defined)

ONE operator boot key: triage.js_detectors in the deploy config.
There is exactly one switch — org opt-in is enabled[] itself; no
second per-org switch. OFF means: the runtime NEVER instantiates
(no engine, no WASM compile); authoring and preview answer 409
with the reason; js:* entries in enabled[] still VALIDATE (a
saved policy never breaks) but resolve as unregistered — the
immediate-fallback path per PARK SEMANTICS. THE RATIONALE:
ENGINE failures — a broken engine build hurts every tenant at
once; NOT 'a wrong shipped regex': org-tier authorship already
bounds one org's bad detector to that org. The shipped default
stays OFF (the working default stands; the reframe is the
rationale, not the default).

### THE SANDBOX (QuickJS→WASM under wazero)

THE STUB-WASI MODULE — these imports and nothing else:
clock_time_get → a constant clock; random_get → a fixed seed;
fd_write → to nowhere (discarded); NO path_*, NO sock_* exist
at all. THE NAMED WAZERO SETTINGS: WithMemoryLimitPages(1024)
— the 64MB hard ceiling (wazero-only); WithCloseOnContextDone
(true) — without it a timed-out batch never stops: the context
cancel must close the module instance. QUICKJS'S OWN LIMITS:
JS_SetMemoryLimit, JS_SetMaxStackSize, and the interrupt
handler (the JS-level loop kill). THE VENDORED .WASM: a pinned
checksum + the reproducible build recipe (exact source revision,
flags, toolchain; a rebuild that misses the checksum fails the
vendor step). The GUI renders stored code as UNTRUSTED TEXT
(never evaluated in the browser; CodeMirror 6 — CSP rules out
Monaco; the CSP unchanged).

### THE GOJA FALLBACK (hardened)

vm.Interrupt CANNOT kill a single-native-call allocation: 'x'.
repeat(1e9) allocates inside one native call — the interrupt
fires between bytecode ops, never inside it. IF the spike
forces goja (wazero misses the floor): goja runs in a RE-EXEC'D
CHILD of the same binary — `testorama-srv sandbox-worker` —
under rlimits; the parent SIGKILLs the child on breach: a real
kill, not a cooperative one. regexp2 MatchTimeout on every
regexp evaluation. THE RISK RE-FLAGGED: project-tier authorship
raised the stakes — the author pool grew from org admins to
every project maintainer; the child isolation is mandatory if
goja ships.

### BUDGETS, GENERATIONS, RECOMPUTE

THE 250MS BUDGET is measured FROM THE CPU-POOL SLOT — queue
wait never counts against the script. Breaches = no facts
stored + the breaker (threshold, re-enable, audit);
breaker-disabled = the immediate-fallback path. THE DETECTOR
CAP: stored types per failure beyond the builtins <=8 (the 400
+ the truncate-with-log). THE GENERATION TAG: domainTag(type,
codeGen, engineVersion, xIdentityConfigHash) — the registered
type name, the immutable code generation, the engine version
(an engine bump IS a deliberate regrouping), the identity-
affecting config hash (the x-identity schema annotation;
plugins declare generation in describe). Builtin gen-0's tag IS
the legacy tag (v1\n, v2\n, m1\n; the Key the exact legacy
byte stream — the equivalence gate holds). The host hashes
domainTag(...)+Key from day one — plugins and JS return
readable Keys, never raw hashes (the 512B Key cap + persistence
per fix 7). ACTIVATING A GENERATION runs the recompute
precedent: claims re-derive from seeds under the new gen,
bounded by the seed-job limits, ADMINS NOTIFIED — the org-edit
recompute notifies the org's admins. The seed-facts job: 30d/
10k window, 500-chunks, resumable, below consumer priority.

### SCOPING & LIFECYCLE

Type names: js:g.<slug> | js:s.<slug> | js:p.<slug> (slugs
[a-z0-9][a-z0-9-]{0,63}); bare-word builtins and plugin:<slug>
per the vocabulary law (fix 1 stays current; placement answers
the registry, never the prefix). A space-scoped script serves
every project under the space; each project still opts in via
enabled[]. LIFECYCLE: meta (name/description/types/config JSON
Schema — stored, never evaluated) → draft (immutable, audited
generation) → PREVIEW (the same sandbox over the last N
failures the author can read; merge/split counts + sample
groups; rate-limited on the CPU pool) → activate → the types
appear in the primary/suggest pickers; selection is the
detection_policy. Settings: the schema-declared config lives in
the settings planes (audited), carried INLINE per batch —
stateless. The resolution chain (S2's law): project > space >
org > instance > boot > default; opt-in happens at the project
or space plane, never implicitly by authoring; an inner-plane
list REPLACES the outer (never unions).

### ORACLES (the additions; fix 9's per-slice table stays)

S3: the subset oracle — every assertion_strict group a subset of
exactly ONE top group on the corpus — AND the existing types
byte-identical: adding the fifth window changes nothing about
the four. S5: THE PER-ENGINE ADVERSARIAL LIST (wazero AND the
goja child, every item): infinite loop; deep recursion;
repeat(1e9); catastrophic regex; oversized output; the clock/
random stubs (a script reading either gets the constants —
determinism proven); the shuffled determinism (a batch-position-
dependent script is rejected by the preview); the cross-org 400
(org-B enabling org-A's slug); the filtered-author 403; the
kill-switch fallback (off → authoring 409, enabled[] still
validates, immediate fallback attaches). THE SPIKE FLOOR: a
reference script at >=X results/s/core with p99 <=250ms per
500-result batch on the generator corpus — X measured by the
spike, reported for the wazero-vs-goja call.

### ASSERTION-STRICT (corrected — the non-JS sibling on the
### shared type/domain-tag surface)

THE FIFTH WINDOW: the owner's 'all 4' are top, bottom, case_top,
case_bottom ALREADY (the activation ruling below) — assertion-
strict is the FIFTH fingerprint type, not 'the 4th'. THE NAME:
a bare-word builtin — assertion_strict — per the vocabulary
law. THE FORMULA: normalized message lines with literals kept +
the first surviving raw frame WITH its line number, Key parts
LENGTH-PREFIXED — the subset property is BY CONSTRUCTION (an
assertion_strict Key is a top Key's parts plus further length-
prefixed parts; no prefix ambiguity; every group refines exactly
one top group). THE DOMAIN TAG: its OWN — not v1/v2/m1 — per
the generation tag above. NO MIGRATION: fp_type is TEXT with no
CHECK constraint (verified: migrations 00051/00006) — the fifth
value ships in code. THE SURFACE: ValidFingerprintType, the
enabled[] validation, and the coherence check extended to the
fifth name; opt-in via enabled[] per the default-active ruling.
STRICTNESS IS A REFINEMENT RELATION, never a linear rank:
assertion_strict refines top; case_top refines top along the
case axis; the two are INCOMPARABLE — the type metadata carries
refinement edges, not a rank. THE UI WARNS: line numbers split
groups — identical messages at different lines are different
defects under this window; the enable flow and preview say so.

### THE SLICE ORDER (recorded)

S3 ∥ S4a → S5 → S4b. S4b last is PRIORITY, not dependency: the
JS runtime is the owner's directive; its original blocker — the
customs zone — is free since add-custom-patterns archived
2026-11-24.

## The advisor's ruling (full design carried; the owner's two calls
## at the end)

> **SUPERSEDED in part by "THE JS RUNTIME: CURRENT DESIGN"**: THE
> JS DETECTORS, THE RISKS, THE HOST HASHES' generation detail, and
> ASSERTION-STRICT are restated there, corrected. THE SHAPE (the
> Detector interface), THE PLACEMENT (sync/async), and THE POLICY
> (primary/fallback/suggest + the settings substrate) remain the
> platform law.

THE SHAPE: a Detector interface (ID/Placement/Types/Needs/
ConfigSchema/Detect) — the two builtins (fingerprint, message)
migrate as its reference implementations (zero behavior change,
proven by the synthetic-generator equivalence gate: defects/
suggestions/confidences identical before+after). THE HOST HASHES:
detectors return readable signature Keys; the host hashes
domainTag(detectorID, generation)+Key — namespaces disjoint by
construction, plugins and JS never mint raw hashes.

THE PLACEMENT: sync (Go builtins: ingest tx + consumer) vs async
(plugin/JS: the consumer's batched pre-pass ONLY, never the ingest
tx, opt-in per project — the millions bar holds). The split-brain
fix: an async primary means the ingest stamp seeds facts and does
NOT attach; the consumer owns the attach.

THE POLICY (the settings): one primary (attach-eligible) + a
builtin fallback + an ORDERED suggest list (the first hit by list
order sets defect_id with its declared confidence; proposed_by
recorded); per-detector config validated against the detector's JSON
Schema, carried INLINE per batch (stateless); the legacy spellings
(match_type, plugin_types, case_scoped, signature_anchor) parse into
the new structure. Identity-affecting knob changes = a new formula
generation (the recompute precedent) with a required preview diff.

ASSERTION-STRICT: the first new builtin (Go, sync): normalized
message lines with literals kept + the first surviving raw frame
with its line number. Stricter than top — safe as primary.

THE PLUGIN PROTOCOL: detector.describe/detector.detect (batched,
config inline), capability provider:triage.detector, the adapter
onto the interface, the adversarial hung/flapping tests, the
production wiring of AttachFingerprintHooks (the half-built seam).

THE JS DETECTORS (the owner's sharpest ask — FEASIBLE, with
conditions): embedded server-side, async class, batched one VM call
per batch. The sandbox: QuickJS->WASM under wazero (pure Go, static
binary preserved, a HARD memory ceiling, zero host imports — no
fs/net/clock, SSRF impossible by construction; goja the fallback
accepting its no-memory-limit risk on the record, gated by a timed
spike on the generator corpus). THE API: pure string-only (status/
message/trace/messageLines/frames/rawFrames/labels), single file,
no imports, Date/Math.random stubbed (DETERMINISM IS A CORRECTNESS
LAW — a nondeterministic key splits a defect every run). Budgets:
~250ms/batch, ~64MB, <=4 facts/result; breaches = no facts stored +
the breaker/auto-disable. Storage: the detectors table (scope
global|project, immutable audited generations, engine_version in
the generation tag — an engine bump is a DELIBERATE regrouping).
Permissions: project admins author project, org admins global; the
instance kill switch triage.js_detectors on top. PREVIEW BEFORE
ACTIVATION: the draft runs server-side in the same sandbox over the
last N failures, showing merge/split counts + sample groups (the
pattern_preview precedent). The GUI: a code editor rendering stored
code as UNTRUSTED TEXT (never evaluated in the browser; CSP
unchanged).

THE RISKS (each with its mitigation, stated in the ruling): new
types have no history (the bounded seed-facts job); async flapping
gaps (the missing-facts sweep); row growth (the per-project active
cap ~8); over-merge primaries (the strictness warning + the
required preview); wazero throughput unknown (the spike gate).

## THE OWNER'S CALLS — RULED (2026-11-24, "Speccm, review and apply js plugins")

> **SUPERSEDED by "THE JS RUNTIME: CURRENT DESIGN"** — all four
> calls folded, corrected: (1) the kill switch is defined (the
> engine-failure rationale; the wrong-regex fear is bounded by
> org-tier authorship); (2) goja hardened (the re-exec'd child);
> (3) the authorship ladder is the no-standing-filter rule;
> (4) assertion-strict is the FIFTH window, not the 4th.


1. The kill-switch default: the owner asked for clarification; the
   working default is OFF (orgs opt in per plane) pending their word
   — a wrong shipped regex must never hurt every tenant at once.
2. goja-with-watchdog: ACCEPTED as the fallback if the wazero spike
   misses the perf floor ("Sounds good").
3. The authorship tiers: "Yes org, or even spaces and project" —
   JS detectors are authored down the FULL plane ladder (project >
   space > org; the instance plane stays boot-time built-ins only).
   The S2 policy planes carry the enablement; the authorship ACL
   follows the same ladder (org owners/admins author org-tier;
   project triage roles author project-tier).
4. Assertion-strict: IN ("Yes") — the 4th fingerprint type lands
   with this umbrella (opt-in via enabled[], per the default-active
   ruling; the strictness = the assertion text joins the hash).

THE OWNER'S DIRECTIVE (verbatim): "Speccm, review and apply js
plugins .." — the JS script runtime (slice 5's centerpiece, the
two-tier model) specs now, reviews (opus), then applies.

## THE TWO-TIER GENERALIZATION (the owner's follow-up, 2026-11-21:
"Ours does not need to be the js ones, or should it? What is the

> **SUPERSEDED by "THE JS RUNTIME: CURRENT DESIGN"** — the model
> and the sharpened criterion live there; the performance stance
> is restated (the builtins stay Go; JS opt-in; the spike gate).

performance impact? Should the js stuff not [apply] in general for
plugins? Not just defects? Maybe with reduced functionality compared
to a 'real' plugin?")

THE MODEL: Scripts vs Plugins — the JS sandbox becomes the shared
SCRIPT RUNTIME (one engine, many mount points), and real
out-of-process plugins stay the full-power tier. THE CRITERION: a
hook point is scriptable when it is DETERMINISTIC, STRING-IN/
STRING-OUT, and needs NO I/O. Mount points: defect detectors (this
umbrella's first), result tagging/classification at ingest, custom
normalizers, simple transforms — later slices reuse the SAME runtime
and budgets. Trackers/notifiers/format importers (anything touching
the network) stay plugin-only forever: the reduced functionality IS
the trade that makes GUI authoring safe for any admin.

PERFORMANCE (the honest numbers): the Go builtins are effectively
free (inline, ns-us per result). JS is ~10-50x per string op, but
batched (one VM call per ~500-result batch) and budget-capped
(~250ms) — the real cost shows at sustained millions-volume as
consumer throughput loss proportional to the JS share; hence opt-in
per project + the wazero spike as a GATE before any commitment.

## THE OWNER'S PLATFORM RULINGS (2026-11-21, verbatim-adjacent)

> **SUPERSEDED in part by "THE JS RUNTIME: CURRENT DESIGN"**: the
> script rulings — WHY NO SCRIPT NETWORK, SCOPING, SETTINGS,
> REGISTRATION — are restated there with the org-isolation data
> model. STILL CURRENT HERE: the native-plugin-scopes ruling
> (deliberately last-priority, not in the v1 slices) and the
> one-underlying-system law (restated in the canonical section).


- WHY NO SCRIPT NETWORK: scripts are any-admin, browser-authored,
  instantly deployed — no deploy gate. Network from there = SSRF +
  exfiltration + secrets-in-code. WASM zero-host-imports makes those
  impossible BY CONSTRUCTION; plugins earn network via the operator
  deployment boundary. (Admin-approved allowlists = a possible later
  tier, not now.)
- BUILTINS WHEREVER POSSIBLE: the builtins are the defaults; custom
  deployments add their own plugins; orgs on their own instance run
  sidecars freely — the platform already works this way.
- SCOPING (the owner, 2026-11-21: "Add spaces also already in v1"):
  scripts scope global(instance) | space | project in v1 — the full
  chain. A space-scoped script is available to every project under
  the space (each project still opts in via the enabled list); the
  resolution: project settings can enable/disable, spaces provide
  their own authored tier, globals available everywhere. Type names:
  js:g.<slug> | js:s.<slug> | js:p.<slug>.
- SETTINGS: ONE substrate. Scripts declare a JSON Schema in meta ->
  the settings UI renders from it -> values in the SETTINGS PLANES
  (audited). Plugins declare a schema over their protocol -> the SAME
  planes -> carried inline per batch ({project: config}), stateless.
- REGISTRATION: builtins register via their Detector implementation
  (ID, Types with name/role/confidence/strictness, ConfigSchema) ->
  the settings list automatically. Scripts: meta(name/description/
  types/config) -> draft (immutable audited generation) -> the
  PREVIEW (server-side, last N failures, merge/split diff) ->
  activate -> the types appear in the primary/suggest pickers.
  Selection = the detection_policy.
- NATIVE PLUGIN SCOPES (the owner: "Could native plugin scopes be
  added as well? Mainly interesting for sidecars .. but currently not
  that important"): SPECCED, deliberately LAST-priority. The design:
  the plugin platform's registration gains an optional scope
  (instance | org) — an org-scoped plugin registration (the
  sidecar case: one org's own instance-side plugin, invisible to
  other orgs on a shared deployment) with its config.deliver carried
  per-registration rather than instance-wide. NOT in the v1 slices:
  the current need is single-org instances where instance-wide IS
  the org scope; the spec slice exists so the interface does not
  preclude it (the config channel carries scope keys from day one).
- ONE UNDERLYING SYSTEM (the law): scripts and plugins are BOTH
  adapters onto the ONE Detector interface; the engine sees only the
  interface — ZERO change per producer type.

## The spec review's fixes (the opus review: FIX — applied verbatim)

> **SUPERSEDED in part by "THE JS RUNTIME: CURRENT DESIGN"**:
> fixes 2 (park — now transient/deterministic), 5 (the org tier —
> now the (org_id, tier, owner_id, slug) key), 6 (space lifecycle —
> now under park semantics), 7's sweep/cap portions (now S4a),
> 8 (assertion-strict — now length-prefixed parts + the refinement
> relation), 9 (oracles — now plus the per-engine adversarial
> list), and 10 (the JS checklist — now the canonical sandbox/
> purity/preview sections) are folded, corrected. STILL CURRENT:
> fix 1 (the type vocabulary law), fix 3 (generations stored —
> extended by the canonical generation tag and the fp_gen +
> detector_id migration), fix 4 (the domain-tag law; gen-0 = the
> legacy tags), fix 7's remainder (the seed job, the message-tier
> column drop, x-identity, the legacy parse rules, the Key cap),
> and the fidelity/hygiene notes 11-13.


MUST-FIX (settled into the design):
1. THE TYPE VOCABULARY LAW: bare builtins | plugin:<slug> | js:g.
   |js:s.|js:p.<slug> (slugs [a-z0-9][a-z0-9-]{0,63}, no dots);
   PLACEMENT answered by the detector registry (IsAsyncType), never
   the prefix; slice 0 may ship prefix checks, slice 1 MUST replace
   every IsPluginFingerprintType placement decision with the
   registry lookup; non-Go producers forced async by the host.
2. THE PARK RULE (the split-brain fully closed): async primary
   unavailable or no-fact => NO attach, the result parks
   (suggestions only) + the missing-facts sweep re-enqueues; after
   triage.async_park_max (default 1h) the declared builtin fallback
   attaches with match_source='fallback' (shown on the defect);
   never during the park window. Slice 0 acceptance: (a)-(e) the
   adversarial tests as listed in the review.
3. GENERATIONS STORED: fp_gen on result_fingerprints (host-written);
   frozen-within-a-generation; activating a generation runs the
   recompute precedent (claims re-derive from seeds under the new
   gen, bounded by the seed-job limits, admins notified);
   deliberate regrouping = genuine formula disagreement only.
4. THE DOMAIN-TAG LAW: builtin gen-0's tag IS the legacy tag
   (v1\n/v2\n; the Key is the exact legacy byte stream — the
   equivalence gate holds); the tag is domainTag(TYPE, gen) not
   detectorID; slice 0's wire returns Keys not hashes — the host
   hashes from day one, the example hook migrates.
5. THE ORG TIER (the review's cross-tenant catch — js:g. = the ORG
   tier authored by org owners/admins, NOT instance-global: org-A
   code running on org-B failures is cross-tenant execution and the
   readable Keys are an exfiltration channel even without network;
   the instance tier keeps only the kill switch) — RULING: carry as
   the design, flagged to the owner as a deviation from
   'global(instance)'. Space ADMINS author js:s. (the permissions
   line now says so).
6. SPACE LIFECYCLE: type names resolve through the project's
   CURRENT space; a move/ungroup disables that project's js:s.*
   entries (audited, the park-fallback applies); facts carry
   detector_id + fp_gen so a slug reuse can never match old facts.
   The chain: detection_policy resolves project > space > org >
   instance > boot > default; opt-in happens at project or space
   plane, never implicitly by authoring; an inner-plane list
   REPLACES the outer (never unions).

SHOULD-FIX (carried):
7. The seed-facts job (30d/10k window, 500-chunks, resumable,
   below consumer priority), the missing-facts sweep (5min/24h,
   <=3 attempts, the negative-fact outcome recorded), the detector
   cap (stored types per failure beyond the 4 builtins <=8; the 400
   + the truncate-with-log), the message-tier column drop as a
   NAMED later slice, the x-identity schema annotation (annotated
   knob changes bump generations; plugins declare generation in
   describe), the legacy parse rules (mixed => 400; auto stays a
   primary), the Key persistence + 512B cap.
8. ASSERTION-STRICT REFINES TOP: Key = top's Key + literal-kept
   message lines + the raw first frame WITH its line number —
   subset by construction; slice 3's oracle: every group a subset
   of exactly one top group on the corpus.
9. THE ORACLE TABLE: per slice — s1 the grouping/suggestion/hash
   equivalence on the named corpus; s2 the policy round-trip every
   plane + the seed bound; s3 fix 8's; s4 the hung/flapping/
   garbage + Keys-only wire; s5 fix 10. THE SPIKE FLOOR DEFINED: a
   reference script at >=X results/s/core with p99 <=250ms per
   500-result batch on the generator corpus (X measured by the
   spike, reported for the owner's call-2 ruling).
10. THE JS CHECKLIST COMPLETED: fresh VM per batch call; the
   per-result API (the host loops key(result) — the batch array is
   never shown to user code); the nondeterminism surface (Date/
   Math.random/performance/Intl/WeakRef/error-stacks throw; the
   preview runs twice and rejects any difference); wazero pinned
   (no WASI fs/sock); the interrupt + stack-depth limits; input
   caps (16KB message/trace); code <=64KB + output validated;
   meta stored never evaluated; the breaker (threshold, re-enable,
   audit, disabled = the park path); the preview scope (only
   failures the author can read); the CPU pool + preview rate
   limit; CodeMirror 6 (CSP rules out Monaco); kill-switch-off =
   park path; the 64MB ceiling is wazero-only.

FIDELITY (11-12): the editorial [apply] removed from the quote;
the owner's verbatim asks pasted where the review flagged
verbatim-adjacent (the settings/registration/one-system/network/
sidecar questions are carried verbatim in the section title);
the explicit answer to 'Ours does not need to be the js ones':
NO — the builtins stay Go (ns-us per result); JS is opt-in;
the 'two plugins' ask answered by the in-process Detector reading
STATED as the ruling; plugin:<slug> resolves within the caller's
org (slug collisions across orgs impossible).

HYGIENE (13): tasks.md B (not 0) blocking only slice 5; each
slice its own line with its gate; the delta lists the capabilities
each slice touches (plugins, web-ui-settings, security,
web-ui-defects).

## THE OWNER'S ACTIVATION RULING (2026-11-21, verbatim)

"All 4 should be available, but per default only top and bottom
should be active. If someone wants he can change that (as deploy
config, or in the global/space/project config. But we dont need all
fours if not needed usually. To add them is good, we might even add
more. But maybe need feedback first what people need .."

THE LAW: ALL REGISTERED TYPES ARE AVAILABLE; THE DEFAULT ACTIVE SET
IS top + bottom ONLY. case_top/case_bottom (and any later builtin
or plugin/js type) are OPT-IN — the enabled[] list on the policy
planes (boot default > instance/global > org > space > project),
the deploy config providing the boot default. The seeding, the
heal-count expectation, and the storage rows follow the ACTIVE set
(the always-stored assumption dies; the detector cap counts the
active set). MORE ALGORITHMS: designed, not rushed — the
assertion-strict slice stays specced but its dispatch is
owner-gated (feedback first on what people need).

(Correction carried in the canonical section: the 'all 4' here
are top, bottom, case_top, case_bottom — assertion-strict is the
FIFTH window, opt-in the same way.)

## Slicing (each through the full pipeline law; 0 first, no forks)

THE ORDER (2026-11-24, recorded): S3 ∥ S4a → S5 → S4b. S4b last
is priority (the JS runtime is the owner's directive), not
dependency — its original blocker, the customs zone, is free
since add-custom-patterns archived 2026-11-24.

0. FINISH add-fingerprint-types (in flight) incl. the split-brain
   fix + the plugin wire method + the AttachFingerprintHooks wiring.
1. add-detector-interface (the two builtins migrate + the
   equivalence gate)
2. add-detection-policy (the settings + the seed-facts job)
3. add-assertion-strict-detector (the fifth window; runs PARALLEL
   with S4a) — gate: the subset oracle + the existing-types
   byte-identical check
4a. add-async-detector-substrate (the shared async substrate: the
   park window, the missing-facts sweep, the fp_gen + detector_id
   migration, the breaker, the detector cap, host-side key
   hashing) — gate: the substrate oracles (transient vs
   deterministic park, the sweep, the re-key, breaker→fallback,
   the cap, Keys-only host hashing)
5. add-js-detectors (SECURITY-CRITICAL: opus spec review + opus
   code review + the per-engine adversarial list; the spike gate
   first)
4b. add-detector-plugin-protocol (the plugin wire + the customs
   kind) — gate: the adversarial hung/flapping/garbage + the
   customs kind composing without re-implementing the matcher

## Zone ruling with add-custom-patterns (2026-11-23)

Custom PATTERNS are routing rules (owned by `add-custom-patterns`:
matcher.go, resolveAttachTx, overrides.go, retriage.go). Slice 4's
custom DETECTORS compose them: the `custom_patterns` table becomes one
detector kind on the plugin wire. Slice 4 must not re-implement the
matching engine — it wires the detector platform around the customs
pass.

(2026-11-24: add-custom-patterns is ARCHIVED — the zone is free.
The composition rule stands: slice 4b wires the detector platform
around the customs pass and never re-implements the matching
engine; its late ladder position is priority, not the zone.)
