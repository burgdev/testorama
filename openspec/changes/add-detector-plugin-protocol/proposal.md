# Detector slice 4b: the plugin wire and the customs kind

## Why (the owner, 2026-11-21, verbatim)

"Move our two defect detection code into two plugins. Make it more
generic, options select which run and what is the main one. We can
add more algorithm, like strict by assertion or stuff. Maybe we need
to support plugin settings as well. Would it be possible to even add
algorithm just with for example js directly in the gui? So any
project (or global) could add custom ones?"

And the platform law the umbrella carries from the same thread:
scripts and plugins are BOTH adapters onto the ONE Detector interface;
the engine sees only the interface, zero change per producer type.
Real out-of-process plugins stay the full-power tier ("plugins earn
network via the operator deployment boundary").

The umbrella (`openspec/changes/add-detector-platform/proposal.md`)
places this slice last, by priority and not by dependency: "S3 ∥ S4a →
S5 → S4b. S4b last is PRIORITY, not dependency: the JS runtime is the
owner's directive; its original blocker, the customs zone, is free
since add-custom-patterns archived 2026-11-24." The zone ruling stands:
"Custom PATTERNS are routing rules (owned by `add-custom-patterns`:
matcher.go, resolveAttachTx, overrides.go, retriage.go). Slice 4's
custom DETECTORS compose them: the `custom_patterns` table becomes one
detector kind on the plugin wire. Slice 4 must not re-implement the
matching engine, it wires the detector platform around the customs
pass."

## What this slice delivers

The detector platform's last open half. Slices 0 to 5 landed the
interface, the policy, the fifth window, the async substrate and the JS
runtime; the plugin half is a built but UNWIRED seam
(`AttachFingerprintHooks` has no production caller) with no wire method
and no capability.

1. THE WIRE. A `provider:triage.detector` capability (plugin API
   1.2.0), a manifest `detectors:` declaration, and two methods:
   `detector.describe` (types, roles, confidence, generation, needs,
   config schema) and `detector.detect` (batched, config inline, Keys
   only, never an identity). Design section 2.
2. THE ADAPTER AND THE PRODUCTION WIRING. One `plugin:` family adapter
   on the Detector registry reading the plugin host's describe
   snapshot; the bridge hook; `AttachFingerprintHooks` called by the
   server at every plugin host (re)load. Design section 3.
3. THE ADVERSARIAL HARDENING (the gate). Hung, flapping and garbage
   plugins are classified, bounded and isolated: per-org grouping (the
   end of the all-hooks-get-everything batch), one in-flight call per
   plugin process (the seed job included), skipped groups that record
   no outcome, the deadline law (progress never extends it), the
   determinism probe, the health record per (org, producer), strict
   validation of every answer, and the new deterministic
   `plugin_disabled` cause. Design sections 4 and 5.
4. THE SURFACING. The candidates read lists registered plugin types
   (state, role, confidence, warning); the policy editor's per-role
   chains offer them; the typed entry stays for unowned names. Design
   section 6.
5. THE CUSTOMS KIND. The `custom_patterns` table appears as the fourth
   detector kind (`builtin | plugin | js | custom`) with the plugin
   wire's descriptor shape and one provenance vocabulary; it is a VIEW
   with no evaluating behavior (no delegating resolver: nothing would
   call it). Design section 7.
6. THE AUTHORSHIP RULING. Who registers a plugin detector (the operator
   only) versus the JS tier ladder, with the difference named. Design
   section 8.

## The gate

1. The adversarial list (design section 5): every hung (H1 to H7),
   flapping (F1 to F6) and garbage (G1 to G12) row green against the
   test plugin and the triage fakes, on sqlite and postgres where a
   store is involved.
2. The customs composition gate: a `DetectorKindOf` table over every
   real provenance value; an allow-list AST test on the kind's file; the
   order law with a real plugin primary; the archived customs suites
   pass untouched; the read-only zone diff is empty.
3. The substrate oracles still hold with a real plugin as the
   producer: transient versus deterministic park, the sweep, the
   re-key, breaker to fallback, the cap, Keys-only hashing.
4. The generated protocol reference and schema match the registry (the
   existing drift test).

## The composition rule

The detector platform wires AROUND the customs pass. It never
re-implements the matching engine. Concretely: tier-0 stays first in
`resolveMatchTx`; a plugin or js primary never attaches what a
replace or standalone custom claimed; a supplement custom composes; the
customs kind owns no regex, no cache and no ordering of its own, and no
code path that evaluates.

## Pipeline law and security

SECURITY-CRITICAL (an out-of-process producer receives failure text and
returns identity): an opus spec review before any implementation, an
opus code review after, a fix round for fix-first verdicts, then the
master lands by strict pathspec and re-checks the committed tree.
Implementers never commit. The web zone adds the UI review and visual
verification per AGENTS.md rules 8 and 9.

## Deferred (design section 11, each with its reason)

A plugin preview; plugin-supplied pattern rules (BLOCKED on the owner,
R9b); org-scoped plugin registration; refinement edges from plugins; a
read-only MCP detector listing; cross-restart Key drift detection; a
per-method response cap in the read loop. The activation event for
plugin generations is NOT deferred: it ships (design section 9).

## Capabilities touched

`plugins` (the protocol, the registry adapter, the hardening, the
customs kind); `web-ui-settings` (the policy editor's plugin states and
the tier-0 note).
