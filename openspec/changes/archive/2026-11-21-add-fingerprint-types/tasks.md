# Tasks

- [x] 1. THE FACTS TABLE (fresh schema under rule 5; typed rows seeded at ingest — NO migration ladder): result_fingerprints (result_id, fp_type, hash) + the builtin top/bottom computation at ingest; the index; the migration (the existing single fingerprint backfills into typed rows)
- [x] 1b. CLAIMS FOR EVERY TYPE (the review's X7 — without it a flip over-splits): whenever a defect gains a member (confirm, confirm-into, attach, merge) write registry rows for EVERY stored type's hash of that member; defects.fingerprint and uq_suggestions_live_fp gain fp_type
- [x] 2. THE TYPED REGISTRY: (project, fp_type, hash) -> defect; the matching-settings type selector (the anchor knob becomes one); auto as the rule over stored types
- [x] 3. THE PLUGIN HOOK: BATCHED per ingest batch, in the async consumer NEVER the ingest tx; timeout/plugin-down stores builtin types only + falls back to builtin matching while unavailable (logged); a hung-plugin adversarial test; the type registration + settings gate; a worked example plugin
- [x] 4. THE RELATED SURFACE: the alternate-anchor query on the defect detail (read-time)
- [x] 5. THE BACKFILL RETIREMENT: the knob flip changes matching only; the old fold pass deleted; adversarial tests
- [x] 5b. RETENTION: result_fingerprints rows reclaimed with their results (the GC ladder)
- [x] 6. Gates: (the millions bar: N rows per FAILING result only); a docs task per rule 6; the millions bar (N inserts per failure bounded by registered types; point reads); go suites red-first; OpenAPI; vocabulary

## Delivery notes (per-task)

- Task 1: migration 00051 (new table) + in-place folds in 00002
  (defects.fp_type) and 00006 (aliases PK + suggestions fp_type + the
  typed live index); seeding rides the existing defect-matcher seam
  (MatchFailureTx seeds inside the ingest tx, like message_key) and
  the consumer's typed pre-pass heals legacy rows. The "existing
  fingerprint backfills into typed rows" is the migration DEFAULT
  ('top' — the historical default formula) plus the repurposed admin
  seeding pass for pre-typed rows.
- Task 3: the worked example plugin is ExampleFailingFileHook
  (internal/triage/fingerprint_hook.go) — a complete, tested reference
  implementation; the production wiring of a REAL plugin-platform
  adapter onto triage.Service.AttachFingerprintHooks is the flagged
  follow-up (internal/server + internal/plugin are outside this
  lane's zone).
- Task 6: OpenAPI — the new read surface
  (Service.RelatedByAlternateAnchor) has no HTTP route (internal/server
  routes are the sibling lane's zone); flagged as the follow-up. The
  typed claims list (FingerprintClaim.FpType) rides the EXISTING
  fingerprints route unchanged.
