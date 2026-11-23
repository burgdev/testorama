# Custom patterns: user-authored triage rules (the owner's model, the advisor's shape)

## Why (the owner, 2026-11-23, verbatim)

"I was thinking about the 'custom' defects where we change pattern. I
think there should be a custom pattern defect model. If i change a
signatures pattern it is added there with ref to signature (optional).
User can decide for auto merge, then the signature ref is needed. If any
custom patter matches on incoming thes this is used and has higher prio
than the signature(s) ref. Usually no backfill on pattern change (maybe
optional as long running backgroun job). A new custom pattern had its
own signature. This would also allow any custom pattern."

Plus the multi-defect ruling (same day, verbatim): "It should ne
possible to have two defects for one test, or not? I thinking a bit
more generic, more like categories. But multiple defects seem
realistic?" — RULED by the advisor: yes, a SECOND defect on a result
by HAND (automatic matching keeps choosing one); the DB already allows
it (defect_occurrences is many-to-many; the CI check reads any attached
defect); the fix is the write rule + the UI verb + re-triage preserving
manual secondaries.

## The advisor's rulings (both folded in)

1. A custom pattern is a FIRST-CLASS ROUTING RULE that always points
   at a defect — never an identity itself (the one-fingerprint→one-
   defect registry intact; "a new pattern has its own signature" = the
   pattern + a pattern-born defect in ONE tx, match_source='pattern').
2. A custom match is a USER-AUTHORED TIER-1 (checked before the policy
   ladder — already where overrides run today). Pattern-vs-pattern:
   explicit priority column, ties by created_at (visible to users).
3. NO BACKFILL by default (reverses today's every-save re-triage full
   scan) with an optional long-running background job.
4. The two confirmed bug-fixes ride along: clearing a pattern RELEASES
   its stolen claims (today they linger); re-triage PRESERVES manual
   secondary defect links (today it deletes them).

## What Changes

1. THE TABLE: `custom_patterns` (org, project, message_re, trace_re
   nullable, target_defect_id, priority, mode replace|supplement,
   auto_merge bool [requires the ref], created_by/at, active). One
   pattern = one row (the OR rule: message OR trace — the two-column
   pair today can't express it).
2. THE MATCHING: tier-0 (before the policy's tier-1): the batch
   evaluates customs first (O(patterns) RE2, the per-batch cache
   pattern); the winning custom routes to its target; replace mode =
   today's override semantics (the computed match suppressed);
   supplement = BOTH computed matching AND the custom (the defect keeps
   its signature claims, the custom adds).
3. THE PATTERN-BORN DEFECT: creating a standalone custom (no ref)
   creates its defect in the same tx (state new, the signature built
   from the pattern, category from the ref's or the default); auto_
   merge=ON requires the ref and routes into the existing defect.
4. THE BACKFILL: no default; the optional job (the S-N background
   pattern: chunked, resumable, below consumer priority).
5. THE MIGRATION: existing override defects (override_message/
   override_trace) become replace-mode customs with refs (one-time
   migration); the columns retire after.
6. THE MULTI-DEFECT WRITE RULE: manual attach to a SECOND defect (the
   UI verb on the result detail + the case view); re-triage preserves
   manual secondaries (only the primary moves); test_results.defect_id
   stays the primary's frozen copy (the read paths unchanged).

## Not changing

The fingerprint registry (one-fingerprint-one-defect); the detection
policy ladder; categories (a defect field, not the tag system); labels.

## The oracle

A pattern edit spawns the custom (ref optional); a standalone custom +
its pattern-born defect in one tx; customs outrank signatures; the
claim-release on clear; the manual-secondary survival through
re-triage; the no-backfill default; the zero-behavior-change for
non-custom flows (the generator-corpus equivalence).
