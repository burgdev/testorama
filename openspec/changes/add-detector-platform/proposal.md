# The detector platform: extraction, policy, assertion-strict, plugin protocol, JS detectors

## Why (the owner, 2026-11-21, verbatim)

"Move our two defect detection code into two plugins. Make it more
generic, options select which run and what is the main one. We can
add more algorithm, like strict by assertion or stuff. Maybe we need
to support plugin settings as well. Would it be possible to even add
algorithm just with for example js directly in the gui? So any
project (or global) could add custom ones?"

## The advisor's ruling (full design carried; the owner's two calls
## at the end)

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

## Slicing (each through the full pipeline law; 0 first, no forks)

0. FINISH add-fingerprint-types (in flight) incl. the split-brain
   fix + the plugin wire method + the AttachFingerprintHooks wiring.
1. add-detector-interface (the two builtins migrate + the
   equivalence gate)
2. add-detection-policy (the settings + the seed-facts job)
3. add-assertion-strict-detector (the first new algorithm)
4. add-detector-plugin-protocol (the wire + the adapter)
5. add-js-detectors (SECURITY-CRITICAL: opus spec review + opus
   code review + adversarial tests; the spike gate first)

## Zone ruling with add-custom-patterns (2026-11-23)

Custom PATTERNS are routing rules (owned by `add-custom-patterns`:
matcher.go, resolveAttachTx, overrides.go, retriage.go). Slice 4's
custom DETECTORS compose them: the `custom_patterns` table becomes one
detector kind on the plugin wire. Slice 4 must not re-implement the
matching engine — it wires the detector platform around the customs
pass.
