# Fix the race battery's shape: a bounded parallelism, the slot rule and the heavy-package manifest

## Why

THE BATTERY CANNOT FINISH ON THIS BOX. The lane gate of the test
strategy's archive (`$TMPDIR/ats-gates-check.log`, a committed-tree
clone at `1974fc75`, load 0.90 4.34 9.47 at its start) took slot 1 of
2 at line 1029 and ran `test(T2): non-server packages at -race +
coverage` at line 1030; six packages were cut at the 20 m ceiling
(`panic: test timed out after 20m0s` at lines 1045, 1275, 1394, 1697,
1954 and 5864: `internal/auth` 1200.228 s, `internal/db` 1200.375 s,
`internal/ingest` 1200.234 s, `internal/ops` 1201.517 s,
`internal/query` 1200.587 s, `internal/triage` 1204.216 s), 52
packages were green, two more went red under load (`internal/live`
800.702 s and `internal/script` 223.410 s, the load-class reds of
`fix-load-class-reds`, a change of their own), and the battery stopped
there: the vitest slice, the builds and the docs build never ran in
the gate. The ledger's entry and open question 14, widened, carry it.

THE SHAPE BEHIND IT (the advice's F3, verified in the justfile). Tier 1
runs without `-race` (`justfile:234`, "unit suites (no race)").
`_test-tier2` runs every non-server package in ONE `go test` at the
default `-p` (`justfile:417` to `:418`: no `-p`, so GOMAXPROCS, 20
here), and each binary runs its `t.Parallel` tests at GOMAXPROCS 20 as
well. Two slots mean up to 40 race binaries on 20 cores, each fanning
out inside. `_test-full` has the same sweep (`justfile:496`).

WHY THE SHAPE, NOT SIX CEILINGS. Six packages cut at once is
oversubscription, not six slow packages. A per-package ceiling alone
hides that. `GOMAXPROCS` alone starves `t.Parallel` inside packages.
`-p` bounds the number of race binaries, which is the multiplier.
Triage is 36 min quiet even alone, so it needs its own ceiling until
the shared template database (`add-db-template-fixture`) makes it fit.
Leaving `_test-full` out of the promise is right for the rig, wrong
for the lane gate: both batteries take the same shape.

THE SLOT COUNT stays two, conditional on the coupling this change
builds (`RACE_P x race_slots <= ncpu/2`): the failure was unbounded
`-p`, not the second slot.

THE ORDER: `fix-lint-gate` lands first; this change lands after it
(both touch the justfile: one owner at a time).

## What changes

1. `RACE_P`, one variable, passed as `go test -p` to the sweep of
   `_test-tier2` and of `_test-full` and to the sdk module's run. Its
   default is chosen by MEASUREMENT on a quiet box (the two-slot
   candidates 2, 4 and 5, quiet and with the second slot held; the
   knee over that series; 6 and 8 are read at one slot and reported
   for the owner's one-slot question, never the default), a task the
   master schedules. Every run prints it.
2. THE RULE, `RACE_P x race_slots <= ncpu/2`, checked before the slot
   is taken (a violation refuses with exit 2 and runs nothing) and
   printed at the slot take with its numbers.
3. THE HEAVY-PACKAGE MANIFEST, `scripts/test-heavy.txt` (package,
   ceiling, reason): each heavy package runs in its own `go test`
   with its own `-timeout`, alone, after the sweep, which omits it by
   an exact match. The founding rows come from readings: triage 45m;
   auth and ingest 25m; db, ops and query as measured. A list that
   only shrinks, owned by `add-db-template-fixture`, which empties it.
   Tier 2 merges each heavy package's coverage into the total. The
   guards follow `scripts/test-serial.txt`'s precedent (no directory,
   no reason, outside the sweep, duplicate), plus the ceiling's shape
   (a single `<integer><unit>`, the unit `s`, `m` or `h`).
4. THE SATURATION PROMISE, restated as the advice words it (a RULING
   that amends the load contract): "Tier 1 is green under the rig
   (R1). Tier 2 and Tier 3 promise green on this box with a slot held,
   at `RACE_P`, alongside at most `race_slots` batteries plus any
   Tier-1 lanes. They make no promise under the rig."
5. THE DOCS: the strategy page's tiers table, its slots section and
   its load contract paragraph (the page is shared by four changes in
   flight; this change's paragraphs land second, design 7).

## Capabilities

### Modified capabilities

- `ci-release`: "The load contract of a tier" (the restated promise)
  and "The heavy race batteries take a machine-wide slot" (`RACE_P`
  and the rule) are modified; "The heavy-package manifest" is added.
- `test-strategy`: "A focused run may widen its own timeout; a gate
  may not" is modified: the manifest's rows are the one named
  exception, each a dated debt with its owner change (the advice's
  step 1 amends R17's rejection of per-package ceilings, openly).

## Impact

- `justfile`: `_test-tier2`, `_test-full` (the sweep's `-p`, the
  rule, the heavy step, the coverage merge) and one variable,
  `race_p`.
- `scripts/test-heavy.txt` (new).
- `docs-site/docs/developers/test-strategy.md`, `DEVELOPMENT.md`.
- No product file, no test file, no migration, no API change.

## Follow-ups to ledger

- THE TIER-2 RIG RUN (`just check-saturated`) stays owed by the test
  strategy's design 4.1; the restated promise does not deliver it.
- THE SERVER BATTERY's own bound (`SERVER_SHARDS x
  SERVER_SHARD_PARALLEL`, 4 x 6 on 20 cores) is not touched: it was
  not among the six, and the advice did not name it. If the evidence
  runs cut a server shard, it is a ledger item with the reading.
