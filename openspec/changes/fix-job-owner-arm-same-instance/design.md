# Design: fix-job-owner-arm-same-instance

THE LAWS THIS DESIGN KEEPS: A4 (behaviour and acceptance, code by
symbol, test mechanics the implementer's); A16 (one arm, one change);
hard rule 4 (no migration — the set is in-memory); yesterday's
lease laws (`fix-job-lease-lifetime`: the lease measured from its
write; the release run-scoped and bounded) — unchanged, the claim's
SQL and `ReleaseJob` are byte-identical. The pins are §8, the
decisions §9, the zone §10. The evidence is the probe
(`internal/ops/jobs_ownerarm_probe_test.go`, the spec lane's,
untracked; the implementer re-cuts its shapes into the pins): the
logs `~/.tmp-ci/job-owner-arm-logs/01-` (SQLite) and `02-`
(Postgres, Docker `startPG`).

## 1. The arm as it stands

THE PREDICATE. `(*db.DB).ClaimJob` (`internal/db/jobs.go`) takes the
row over in one statement — `INSERT … ON CONFLICT (name) DO UPDATE …
WHERE jobs.lease_until <= ? OR jobs.owner = excluded.owner`: a claim
succeeds when the row's lease is past `now − margin` (the expired arm)
OR the row already names the claimant (the owner arm). The owner is
`Registry.instance` — `RegistryOptions.InstanceID`, a ULID minted once
per registry (`ids.New()` when unset, `NewRegistry`), the SAME value
for every job of that registry: the arm is registry-wide, not job- or
loop-scoped — any two concurrent claims of one name from one registry
overlap.

THE CALLERS. `(*Registry).RunOnce` is the one door to a run. The
registry's loops (`loop`, started by `Start` or `EnsureJob`) run it
SERIALLY — one goroutine per job, each tick's `RunOnce` runs the job
to completion before the next tick — so a loop alone never overlaps
itself. The overlap needs a SECOND caller of the same name, and the
product has three: the remote import's enqueue goroutine
(`routes_remoteimport.go`'s off-request `go func`: `RunOnce` then
`RemoveJob`), the scheduled fire's goroutine (the same shape in
`routes_schedules.go`), and `RunScheduleTick` (a manual/embedder door
whose doc already promises the skip). Both enqueue routes pair
`EnsureJob(Interval: time.Hour)` with the direct goroutine and
comment "the loop only re-claims after a crash".

THE DISPOSED RUN. `RemoveJob` cancels the job's loop context and
returns; a run inside a step BLIND to its context lingers; the
re-ensured job (`internal/live/volume.go`'s remove/re-ensure,
`RunOnStart: true`) fires its boot pass — a second `RunOnce` of the
same name on the same registry while the first's goroutine is still
inside `RunOnce`. Yesterday's D3 named the case and cured its STAMP
symptom (the run-scoped release); the RUN overlap stayed.

## 2. Fact — the second claim on the same instance

THE PROBE (`TestOwnerArmProbeTwoRunsOneInstance`, the import's exact
shape: `EnsureJob(Interval: 40ms)` beside a direct goroutine's
`RunOnce`, a run whose three steps sleep past the interval). SQLite
(`01-`): the loop's tick lands its own claim at t≈40ms while the
direct run is inside its first step and its context is live — max
runs in flight at one instant **2**; the jobs row `runs=2`
(`owner=instance-a`); a reader counts **18** imported rows for ONE
remote import (one run imports 9); the one shared import state's
write sequence `[run1:fetch run2:fetch run1:parse run2:parse
run1:ingest run2:ingest]` — two imports of one remote tearing one
state, twice the rows, the phases interleaved. Postgres
(`TestOwnerArmProbeTwoRunsOneInstancePostgres`, `startPG`): the same
overlap, `runs=2`, 15 rows (the second run's last step aborts at the
removal — the harm stands), the same interleaved tear. The claim's
SQL is the portable one (`Rebind`): the arm bites on both dialects.

WHAT A READER GETS (the product's terms): an import running past one hour is
started AGAIN by its own loop's tick on the same closure and `importState` —
the status route's reads interleave two runs' writes, the ingest lands twice
the rows, the job's history shows two `job.run` audit rows and two
`job.finished` events for one import, the row's `runs` counter counts two
claims. The first run's context is NOT cancelled — both runs run to their ends
(SQLite) or to the removal's abort (Postgres).

## 3. The ledger's reading — the heart

Yesterday's ledger (`TestEnsureJobLeaseExclusive`,
`exclLedger.overlaps`) classifies an overlapping pair (the earlier
run `a`, the later `b`): UNLAWFUL when `a` was dispossessed at its
own entry (a second claim landed between `a`'s claim and its first
statement); otherwise LAWFUL only when `b`'s claim clock is at or
past `a.leaseUntil + margin` — a steal after the expiry. The
same-instance re-claim is NEITHER of its named lawful cases: `a`
entered with the row naming its own worker, and `b`'s claim clock is
BEFORE `a`'s live `lease_until` (the lapse is negative) — under the
margin, the class the ledger calls UNLAWFUL. So the second claim on
the same instance is NOT a lawful steal by the ledger's own reading —
but the ledger's test never names the case, because it builds TWO
REGISTRIES (different instance ids: the challenger's claim against a
live lease of another owner is simply refused), and the DB's own
predicate ALLOWS the same-owner case. The defect is a law the lease
cannot state alone: the lease names ONE OWNER at a time (both runs
share it), so "one owner" does not imply "one run". The law must be
stated at the registry — a registry never re-claims a lease its own
run still holds — and the cure makes it structural (no claim at all
while a run of this registry is in flight), never a post-hoc
detection — the L3 shape ("exactly one run in flight with the row
naming it") becomes true by construction on one instance.

## 4. Ruling 1 — the registry-local in-flight set

THE SHAPE. `Registry` gains `inflight map[string]struct{}` guarded by
the registry's own `mu` (the field the jobs map and dyn cancels
already share). `RunOnce`, after the unknown-job lookup and BEFORE
the claim: lock; if the name is present — unlock, return the skipped
summary (the claim-refused path's own shape: not an error, the loop
logs nothing); else mark it; unlock — ONE critical section: the check
and the entry are the SAME step (lock; check; mark; unlock), a name
enters the set or the call answers skipped in the same section, no
window between finding the name absent and marking it. A deferred
delete (same lock) removes the name when `RunOnce` RETURNS — after
the release attempt, the record and the metric, on every path:
completion, the lost-lease abort, a failed claim, a panic's unwind —
the set never leaks. The check-before-claim ORDER and the ATOMIC ENTRY
are the ruling: a skip writes NOTHING (the row's `runs` unadvanced,
the lease not re-stamped, no audit row, no event) — a check after the
claim would leave the arm's write on the row and hand the run's stamp
to a refusal (§8's M1-b reds exactly that) — and a check-then-act
shape (the check one critical section, the mark a second) is refused
by the delta's LETTER, not only by this design: its window lets two
racing `RunOnce` calls of one name both claim (§8's M1-c reds the
split).

WHY REGISTRY-LOCAL AND NOT IN THE DB: the lease's row cannot tell two
runs of one owner apart (it names one owner by design), and the
registry is the only place that knows a run of its own is in flight;
two registries over one database (the replica shape, the tests' shape)
keep the lease's law between them, unchanged. The set is keyed by
NAME: any caller, any closure, one run at a time per name per
registry. THE SPAN IS THE WHOLE `RunOnce`: the name enters before the
claim and leaves at the return — including the release's wait (up to
`jobReleaseTimeout`) and the record's writes: a tick that fires while
a removed-and-lingering run is still closing its `RunOnce` skips,
which is the disposed-run ruling (§6).

## 5. Ruling 2 — the owner arm kept for its lawful case

THE ARM'S LAWFUL CASE: the registry's own run has ENDED (its `RunOnce`
returned — the name left the set) and its release did NOT land (the write
failed within its bound, the lock held past it — yesterday's logged miss): the
row still carries the registry's LIVE stamp. The registry's next tick then
re-claims AT ONCE by the owner arm — the self-heal — instead of refusing its
own claim until `lease_until + margin` (up to TTL + margin of dead time at the
product's defaults). THE CRASH READINGS, both said: a RUN that died without
its release (a panicked goroutine, a bounded release that missed) is the arm's
case — kept and pinned; a PROCESS that died is the EXPIRY's case — a restarted
process is a NEW instance id (`ids.New()` per registry), the arm never matches
it, the lease hands over at `lease_until + margin` exactly as yesterday. The
claim's predicate, `JobStealMargin`, `ReleaseJob`, the heartbeat and the
release bound are byte-identical: `internal/db/jobs.go` is not in the zone.

THE COMMENTS. The two enqueue routes' line "the loop only re-claims
after a crash" is false on one instance (the probe's t≈40ms claim).
The corrected comment states the cured truth: the enqueue goroutine's
`RunOnce` executes; the loop's tick answers `skipped` while that run
is in flight (the registry's in-flight set), and re-claims only after
it has ended — a run that ended without its release is re-claimed at
once by the same instance's arm, a dead process's lease by the
expiry. The exact wording is the implementer's (one line per file,
the same sentence); `RunScheduleTick`'s doc ("a tick while the
background loop holds the lease answers {outcome: skipped}") becomes
TRUE on one instance under the cure — no edit owed.

## 6. Ruling 3 — the disposed-run re-ensure: SKIP, not wait

THE RULING: SKIP. Three reasons. (a) The lease protocol's own answer
to a held lease is a skipped tick (`ClaimJob`: "claimed == false …
the caller simply skips this tick") — the in-flight set answers the
same shape; no new waiting semantics enter the family. (b) A step
blind to its context is UNBOUNDED in time — a waiting `RunOnce` would
pin the new loop's goroutine past any bound, against the family's
doctrine (the release's own bound exists so no write pins the
goroutine; the closed-DB stop exists so no pool state does). (c) The
loop's own cadence is the retry: each tick re-asks, and the first
tick after the old run's exit runs the job.

WHAT A READER SEES: the re-ensured job's boot pass skips while the disposed
run's `RunOnce` is still in flight; the disposed run leaves within its
REMAINING STEP and its release's wait (it is blind, not immortal — its step
ends at its own pace, its `RunOnce` then attempts its release and returns);
the job's next pass runs at the loop's next tick. The delay over the owner
arm's immediate reclaim is at most ONE STEP of the old run PLUS its bounded
release — up to `jobReleaseTimeout`, the wait §4 itself puts inside the span —
on top of the loop's own cadence (the boot pass that met the lingering run
skips; the next tick fires one interval later; a boot pass that fires after
the old run has left runs at once). On `main` the "immediate" reclaim buys
concurrency with a blind disposed run writing through a cancelled context —
the probe's second leg shows it beginning (entries run2=1 while exits run1=0).

YESTERDAY'S SCENARIO, RE-CUT. The server-ops scenario "A disposed run's late
release does not zero the new run's lease" is rewritten to the cured ordering:
the re-ensured loop's first pass skips while the disposed run's `RunOnce` is
in flight; the new claim lands only after that `RunOnce` has returned — so the
disposed run's release attempt ALWAYS precedes the new claim, and the
late-release window the scenario's mutant (`M5`, the compare dropped) attacked
is closed through this construction. The run-scoped compare STAYS in the code
(yesterday's letter, the requirement's SHALL) and KEEPS ITS RED: no
product ordering reaches the compare after the cure (one instance: the set;
two: the owner clause), so the re-cut pin REPLAYS a late release by hand —
`ReleaseJob` with the disposed run's last stamp against the new run's live
lease — and M5 reds as yesterday; this change does not touch `ReleaseJob`,
and the delta's MODIFIED span carries the re-cut scenario text only.

## 7. The screen

Does a pixel move? NO: the zone touches no `web/` file, no template, no style;
the diff under `web/src` is empty. Does a reader see a difference? YES, and it
is the defect's own disappearance: a job's history shows ONE run where two
appeared — one `job.run` audit row and one `job.finished` event per import,
the row's `runs` counter advancing once, the import's status coherent (one
writer) where the tear interleaved two. The jobs row itself is CLI territory
(`job list`, `ListJobs`); the import status route's fields are the
enqueue response's `statusUrl`) are an API cell — no `web/src` surface renders
it or the audit history (the second review's own grep: no `web/` file names the
import). UNDER A18 (the screen decides) and Opus's ruling: no screen renders the
cell, so the UI review is NOT owed (the code review alone, #65's precedent);
the logged pair is its record: the probe's logs the "before", the pins' greens
the "after".

## 8. The pins and their mutants (A4: behaviour, not mechanics)

| Pin | The fact | The construction | Red under |
|---|---|---|---|
| P1 | one instance, one run: the tick's `RunOnce` answers `skipped` while the direct run is inside its step; the ENTRY is atomic | the probe's import shape re-cut as a pin: `EnsureJob(Interval)` + a direct `RunOnce`; the run's steps sleep past the interval; the overlap ledger counts the runs in flight at any instant (max 1); the row's `runs` counts ONE claim; the shared state's write sequence is one run's (no interleave); the skipped summary is the claim-refused shape; BOTH dialects (SQLite, `startPG`); the ENTRY RACE beside it (SQLite leg — the set is registry-local, dialect-blind): two `RunOnce` callers of one name released by ONE barrier, the job's step slow — exactly one caller enters, the other answers skipped, `runs=1` | M1-a the in-flight set removed — the overlap, `runs=2`, the interleaved tear; M1-b the check AFTER the claim — the row's `runs=2` (the claim's write landed on a refusal: the lease re-stamped, the counter advanced); M1-c the atomic step split into a check-then-act shape (the check one critical section, the mark a second, the window between widened — a test-time edit) — both racing callers pass and both claim (`runs=2`, two runs in flight) |
| P2 | after the run exits, the next tick runs | the same job, the run's exit awaited; the next tick's `RunOnce` claims and runs (a SECOND, sequential run — the skip is only while in flight); the row's `runs` advances by exactly one per run | M2-a the deferred drain dropped — the name never leaves the set; every later tick answers `skipped`, the job never runs again |
| P3 | the owner arm's lawful case: the self-heal at once; the two-instance law unchanged | (a) a run ends with its release made to miss (the write lock held by a second handle past a shrunk `jobReleaseTimeout`, yesterday's P6 construction); the SAME registry's next `RunOnce` re-claims at once by the owner arm and runs; (b) two registries over one database: the other's tick is refused while the lease is live (skipped, yesterday unchanged), and claims after the expiry past the margin (the expired arm); BOTH dialects | M3-a the owner arm removed from the claim's WHERE (a test-time edit) — leg (a) reds: the registry's own unreleased lease refuses its own next claim until `lease_until + margin`; leg (b) stays green (the expired arm's law) |
| P4 | the remote import's two callers never overlap on one instance; a reader's history is single | P1's shape extended to the record: after the direct run and the removal, exactly ONE `job.run` audit row and ONE `job.finished` event for the job (the doubled history gone), the imported-rows count one run's | M1-a again — two audit rows, two events, twice the rows |
| P5 | the disposed-run re-ensure: the boot pass skips, the job starts at the next tick once the old run has left | yesterday's `disposedRunLateReleasePin` construction re-cut: `RemoveJob` while the run lingers in a blind step; re-`EnsureJob(RunOnStart)`; the boot pass's `RunOnce` answers `skipped` (no claim: the row keeps the disposed run's stamp); the old run's step ends; its `RunOnce` returns (its release lands — the default); the NEW loop's next tick claims and runs; the ZERO-READ WINDOW OPENS AT THE NEW CLAIM, pinned: the row may lawfully read `0` in the release-to-claim gap (the landed release's zero of an unclaimed row — the pin's reads may fall in it and must not fail on it) and never reads `0` from the claim on while the new run is in flight (a late release zeroing a live run's lease stays closed by the run-scoped compare); the REPLAY beside it: once the new run is in flight, the pin releases with the disposed run's last stamp (`ReleaseJob`, the same instance) and the row keeps the new run's stamp; the new run's renewals advance | M1-a — the boot pass reclaims at once while the old run lingers (two runs on one instance, the probe's second leg); M5 the compare dropped from `ReleaseJob` (the owner alone) — the replayed release zeroes the new run's lease and it aborts at its next beat |

The pins' bounds follow the wait law (`internal/testutil/wait`):
Quiet the measured time, Multiple stated, the comment naming which
Quiet is. P1 and P3 carry BOTH dialects (their subject is the claim's
admission and the arm's law) — P1's entry-race leg is SQLite (the set
is registry-local, dialect-blind) — and P5 keeps yesterday's two legs
(it IS the disposed-run pin, re-cut); P2 and P4 are SQLite-legged
(their subjects — the drain, the record's count — are registry-level;
the claim's dialect parity is pinned by P1's and P3's Postgres legs).
The mutants are applied as test-time edits (byte-recorded, restored)
— the arm-removed mutant edits `ClaimJob`'s WHERE in the tree under
test, never the shipped SQL.

## 9. What the facts were silent on: the decisions

DECIDED here: the set on the registry's own mutex, keyed by name (§4); the
check BEFORE the claim, ATOMIC with the entry (one critical section — the
check-then-act shape refused by the letter), the skip writing nothing (§4);
the span the whole `RunOnce`, the deferred drain on every return path (§4);
SKIP, not wait, for the disposed-run re-ensure (§6); the arm kept, its lawful
case the same-registry self-heal, the restart ruled the expiry's (§5); the two
comment lines corrected to the cured truth (§5); yesterday's disposed-run
scenario re-cut in the delta while the run-scoped compare stays in the code,
its red kept by the replay (§6); the UI review owed in the cheap form (§7);
the delta one MODIFIED requirement (scenario spans only) + one ADDED
requirement (the in-flight law) — the ADDED requirement is the OpenSpec-native
home for a new law; stuffing claim-admission scenarios under the release
requirement's letter would misfile them.

LEFT TO THE IMPLEMENTER (mechanics, checked in the code review): the
test names (the probe's shapes are the starting points); whether the
Postgres legs live in `jobs_test.go` or `gc_postgres_test.go`
(`startPG` is package-shared); P3's release-miss construction
(yesterday's P6 shape: the lock held past a shrunk bound — the row
keeps the run's live stamp, the arm's re-claim then observable at
once); the wait declarations' numbers; the comment sentences' exact
wording; whether `RunOnce`'s doc gains the skip's own sentence (it
should: the skipped summary's two causes — another worker's live
lease, this registry's in-flight run).

COULD NOT BE DECIDED HERE (named for the owner): whether the import's enqueue
goroutine should ALSO stop pairing `EnsureJob(Interval: time.Hour)` with the
direct run once the set exists (the loop's tick alone could carry the run — a
simplification of the callers, NOT this change's law: the pair is today's
shape and the set makes it safe; a queued item of its own if wanted); whether
`RunScheduleTick`'s promise wants its own pin at the server seam (its truth
follows from P1's law; a server-layer pin is the test-mechanics queue's
class).

## 10. The zone, the shared files, the order

ZONE: `internal/ops/jobs.go` (the in-flight set, `RunOnce`'s check, marking
and deferred drain, the doc comments); `internal/ops/jobs_test.go` (the pins
P1–P5, the re-cut disposed-run pin, the mutants' application);
`internal/ops/gc_postgres_test.go` (the Postgres legs, if the implementer
files them there); the two comment lines
`internal/server/routes_remoteimport.go` and
`internal/server/routes_schedules.go`; the change's own files. NO OTHER FILE:
`internal/db/jobs.go` untouched (the predicate stays; M3-a is a test-time
edit), `internal/live/volume.go` untouched (its comments stay true under the
ruling), `web/` untouched (an empty diff). SHARED FILES: none — the zone is
disjoint from every open lane's. THE ORDER: (1) the set with P1, P2 and their
mutants; (2) P5 (the re-cut disposed-run pin) and P4 with theirs; (3) P3 with
the arm's mutant, both dialects; (4) the two comment lines; (5) the family
green (`dev test` focused: the jobs family, the lease-exclusivity test, the
disposed-run pin), `dev lint` once at the end, `dev typos`, the vocabulary
gate, `openspec validate --strict`, the assembler's `--check --root`. The
probe file itself is REMOVED at the landing (its shapes live in the pins; the
spec lane's evidence stays in the logs).
