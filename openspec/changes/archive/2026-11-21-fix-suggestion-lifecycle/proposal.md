# The suggestion lifecycle: sticky, editable, merge-continuous

## Why (the owner, 2026-11-20/21, across the design conversation)

"I think there are still many issues with defects, e.g. merging,
muting, and so on.." — the design (_work/suggestion-persistence/
design.md) found the persisted rows exist but the lifecycle breaks
(P1-P7). The owner's rulings through the conversation:

- The registry/alias law (a): YES — "I imagine a fingerprint DB,
  always the same base on our algorithms, then a defect can have many
  fingerprints (initially one, but I can merge, then the other defect
  is deleted, and the other has two ..) This way I could also split
  again later." Merges/confirm-into CLAIM the shape for the future.
- The dismiss (b): "we should probably distinguish between just
  dismiss for this run or ignore in future .. (should ask on a
  dismiss)" — the dismiss ASKS: this-run hide vs future-ignore (with
  an optional until-date).
- Scale bar: "keep in mind it needs to work for millions of test
  results."

## The slices (from the design; S1-S5 + the cache)

- S1 CHEAP WINS: confirm kicks StartReTriage (P3 — the N-1 attach,
  pinning test); merge PINS every source occurrence to the target
  (P1 at merge time); the per-batch override-matcher CACHE (the
  reload-per-failure hot spot); the copy fixes.
- S2 IDENTITY: sug_ ULIDs (SUG-XXXXXXX display, the law); the
  recompute fold TOMBSTONES (absorbed + redirect) instead of
  deleting; the resolution column (how a row ended).
- S3 STICKY DISMISS + THE ASK: the live index (open|dismissed) so a
  new failure BUMPS the dismissed row instead of re-minting; the
  dismiss dialog: "dismiss for this run" (run-scoped hide) vs
  "ignore in future" (with until-date optional; indefinite = until
  reopened); dismissed_seen + last_seen stay visible; reopen.
- S4 EDITABLE SUGGESTIONS: title (never a bare hash fallback — from
  the message head), draft pattern + note + pin on the row (the PATCH
  verb); confirm uses the draft when present (retiring the
  client-only draft).
- S5 THE FINGERPRINT REGISTRY (the re-key work is BOUNDED: the
  adversarial test is "a flip never orphans claims" + the
  pruned-seed case; add-fingerprint-types RETIRES the recompute pass
  afterward): defect_fingerprint_aliases ((project,
  fingerprint) -> defect, the owner's model: one fingerprint one
  owner, a defect carries many, merges move them, splits release
  them); tier 1b after overrides; confirm-into/merge write claims;
  the Signature-tab claim list + remove verb (the split); recompute
  re-keying (the hardest part, adversarial tests).

## Gates bar

Millions of test results: every pass chunked; the hot path +1 indexed
read max; no new hot-path writes (the design's cost table).
