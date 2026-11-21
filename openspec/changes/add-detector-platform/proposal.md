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
