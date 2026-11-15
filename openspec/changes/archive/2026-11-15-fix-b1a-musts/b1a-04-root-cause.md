# B1A-04 — the defect-count contradiction: root cause (named before the fix)

THE SYMPTOM (fable round 1): the defect `d7b63e79…` ("Failed: firefox x bob:
session cookie missing…") read **Open, 2×, "Last 12 runs, 2 with this
defect"** while the report's History showed `test_login_matrix[firefox-bob]`
failing with the byte-identical message in **all 12** runs, and a same-titled
**10× "merge candidate"** sat in triage.

## The cause: STALE STORED FINGERPRINT, not the matcher

The matching engine is **innocent** — proven three ways:

1. **The matcher attaches identical failures.** The adversarial test
   `TestB1A04IdenticalFailuresAlwaysAttach` (internal/triage/matcher_test.go)
   creates a defect from an occurrence with the demo's exact payload shape,
   ingests eleven more byte-identical failures, and asserts every one
   attaches, the count climbs 1→12, no suggestion ever opens, and the stored
   fingerprint equals the live formula at every step. Green.

2. **All 12 demo results hash identically today.** Recomputing
   `Fingerprint()` over every `failed` result of the case
   (`c10499baeed3df944335aae6e`) under the current engine yields ONE
   fingerprint — `a1944715…` — including the defect's own two attached
   occurrences.

3. **The defect's stored row is the relic.** Hashing the defect's OWN stored
   signature JSON with today's formula yields `a1944715…`; the row stores
   `87c2d2f2…` — a value no longer derivable from anything. The defect was
   confirmed on Nov 9 02:41 by an engine build that has since evolved (the
   demo SQLite state persists across server rebuilds by design). From the
   first rebuild on:
   - tier 2 (fingerprint attach) looked up `a1944715…`, found nothing (the
     defect stores `87c2d2f2…`) → **no attach, count frozen at 2**;
   - tier 3 (message-only) found the defect by message key → the failures
     piled into the open fingerprint suggestion with `defect_id` set and
     confidence `medium` → **the 10× "merge candidate"**.

   This is the flip-law gap `admin fingerprint-recompute` exists for (knob
   flips have the same effect); it simply never ran on the demo, and it does
   not replay occurrences by itself.

## The fix (public surfaces only)

1. **The engine guard**: the adversarial test above (permanent).
2. **The demo repair** — `scripts/demo-triage-repair.sh`, idempotent, riding
   the designed passes:
   - `admin fingerprint-recompute` re-derives stored identity under the
     current formula and absorbs the stale-identity suggestion;
   - one pattern save + clear (`PUT`/`DELETE /defects/{id}/pattern`) kicks
     the project-wide re-triage replay so every failure re-resolves and the
     occurrence rows converge;
   - verified on the live demo: the defect now reads **12 occurrences, 12
     occurrence rows, 12 stamped results, 0 open suggestions** — and the
     re-captured `defect-detail-*` shows "Last 12 runs, 12 with this defect"
     ( agreeing with the report History).

## Cross-block hand-off

Deployments that upgrade the engine across fingerprint-formula changes hit
the same drift until an admin runs the recompute (and nothing replays
occurrences automatically). That durability question belongs to the triage
engine lane (Block 3), per fable's cross-block note.
