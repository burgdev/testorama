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

## THE OWNER'S TWO CALLS (BLOCKED until ruled)

1. The DEFAULT for the triage.js_detectors kill switch (on/off).
2. goja-with-watchdog accepted IF the wazero spike misses the floor.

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
