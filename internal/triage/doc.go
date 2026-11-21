// Package triage implements the defect/mute/triage-queue workflows
// (openspec add-triage-defects; full design in docs/explanation/specs/12):
//
//   - fingerprint normalization (language-agnostic, conservative —
//     over-split beats over-merge) with its own fixture suite;
//   - the Detector interface + registry (openspec
//     add-detector-interface): every identity producer — the two
//     builtin reference implementations (the four fingerprint
//     windows; the message tier), out-of-process plugins, sandboxed
//     scripts — is an adapter onto ONE interface; the registry answers
//     every placement question (the vocabulary law: sync builtins |
//     plugin: | js:g|s|p.<slug>, the engine branches on Placement
//     only);
//   - match-on-ingest as an event_outbox consumer (zero ingest-code
//     coupling): fingerprint hit → attach the result occurrence and
//     suppress re-triage; miss → triage suggestion rows; scope-based
//     defects (label / RSQL over testRun props / project) suggest links
//     only, never silent auto-attach;
//   - the defect state machine new → known → fixed → verified (+ invalid)
//     with both verified paths (explicit links all green after fixed_at;
//     scope-only defects quiet for verify_window, default 7 d) and manual
//     override;
//   - mutes with reason + expiry (manual and defect-driven), lifted
//     automatically on expiry and defect resolution;
//   - prefill-link templates (test/defect/testRun/props namespaces) with
//     mandatory marker injection; every substituted URL value is
//     percent-encoded.
//
// Operational assumptions:
//
//   - ONE consumer process per database. The matcher is an outbox tailer
//     with a single-row cursor (triage_consumer); running two consumers
//     would split the event stream between them. The writes are still
//     made safe under accidental double-consume (unique indexes +
//     idempotent upserts: occurrences keyed (defect_id, result_id), one
//     defect-driven mute per (case, defect), suggestion increments
//     suppressed for a replayed result id) — but the cursor only tracks
//     one tail, so it is a single-consumer component by design.
//
//   - Parameter naming: a case is referenced as `case` in query strings
//     and path segments (GET defects?case=…, DELETE …/links/{case},
//     GET …/testcases/{case}/prefill, GET mutes?case=…); JSON bodies use
//     camelCase caseId/caseIds. `case_id` is not used anywhere.
package triage
