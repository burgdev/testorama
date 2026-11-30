# Design: the usage view's instance plane

## 1. Context: what exists, read in the tree at `77e51187`

Every line below is a reading of the tree, none of it a ruling.

- THE TEST (`internal/server/it_orgs_tenancy_test.go:855` to `:931`).
  `bootBattEnv` boots a sweep env, sleeps 1.2 s, seeds orgs and a
  project bundle. The test then inserts two live org-keyed blobs
  (1000 bytes on the default org, 4000 on org B) straight into `blobs`,
  asks as the org-B key (`GET /api/v1/admin/usage?scope=org`, expects
  `org_id` org B and `blob_bytes` 4000), then asks as the operator
  (`e.admin`) and compares `blob_bytes` with
  `SELECT COALESCE(SUM(size),0) FROM blobs WHERE refcount > 0`, read
  at `:903` to `:907`. The failing line is `:917`. The test never calls
  `POST /api/v1/admin/usage/refresh` and never writes a snapshot.
- THE READ (`internal/server/routes_storage.go:223` to `:247`,
  `buildUsageView`). `ops.LatestUsageRollup` reads the newest
  `usage_snapshots` bucket. When the principal is instance-plane
  (`org == ""`) AND a bucket exists, `buildUsageViewRollup` answers
  every byte and row figure from that bucket (`:271` to `:279`:
  `rollup.Org.BlobBytes` is the bucket's `project_id = ''` row). When
  no bucket exists, or the principal is org-bound, the legacy live path
  answers (`buildUsageViewLive`).
- THE ROLLUP READER (`internal/ops/usage.go:383`, `LatestUsageRollup`):
  `MAX(bucket_day)`, then every row of that day; `project_id = ''` is
  the org row. A bucket whose org row is absent leaves `Org` the zero
  value, which serializes as `blob_bytes` 0.
- THE WRITERS (`WriteUsageSnapshots`, `internal/ops/usage.go:197`): one
  upsert per project plus the `''` org row, per day, last write wins.
  Three carriers call it: the quota job (`quota.go:444`), the
  analytics-rollup job (`analytics.go:251`, through
  `RecomputeUsageRollup`) and the refresh verb
  (`routes_storage.go:190`). The `usage-refresh` job
  (`usage_refresh.go`) calls `RecomputeUsageRollup` too, but its first
  `Tick` only seeds the outbox cursor and returns (`:163` to `:172`),
  and a recompute needs an observed `testrun.finished` plus the 60 s
  window (`DefaultUsageRefreshWindow`) behind a 15 s poll. In a 16 to
  17 s test it cannot be the writer of a first bucket.
- THE BOOT PASSES (`internal/ops/jobs.go:281`, `bootSlots`): the
  alphabetically i-th `RunOnStart` job waits `5 + 10*i` seconds, so
  `analytics-rollup` fires at about +5 s, `audit-prune` at +15 s,
  `quota` at +25 s after `Registry.Start`. `analytics-rollup` and
  `quota` both write a usage bucket. Whether the sweep env starts the
  registry at all is read in task 1, not assumed here.
- THE ARCHIVED LAW (`openspec/changes/archive/2026-11-12-add-usage-precompute`,
  its `specs/storage-ops/spec.md`, now `### Requirement: Usage
  snapshots and the storage analytics read` in
  `openspec/specs/storage/spec.md:434`): "The read at open SHALL NOT
  aggregate the ledger live: every byte/row figure is the rollup's
  state, stamped with its as-of time (as_of, epoch ms; 0 = the live
  fallback answered because no rollup exists yet ...)", and the
  scenario "The view reads the rollup, not the ledger": the ledger
  changes "appear only after the next scheduled pass or a manual
  refresh". Its task 1.4 records the owner's delta policy: "NO live
  aggregation at open".
- THE SIBLING TEST that pins the rollup law
  (`internal/server/it_storage_analytics_test.go:224`,
  `TestUsageViewReadsRollupNotLedger`): it writes a snapshot, moves the
  ledger, and asserts the view keeps the rollup's world until refresh.
  `TestUsageViewLiveFallbackWhenNoRollup` (`:308`) pins the as_of 0
  fallback.
- THE HISTORY. The test's instance-plane leg predates the rollup
  (`ddddd364`, 11-11, "unchanged" in its comment). `3cc630dc` (11-12)
  changed the instance plane's read path and touched this test file
  only in the stamp-lane inventory table, not in the leg. Per the
  ledger, nothing touched the writers since 11-20.

## 2. The two outcomes, stated before the reading

The instance plane's figures, at read time, are either the rollup's
state or the ledger's live union. The archived law says the first; the
test asserts the second. Both cannot hold, and the failing test shows
they do not. Exactly one of these is true, and the reading decides:

- (X) THE PRODUCT IS RIGHT, THE TEST IS THE STALE SPEC. The instance
  plane serves the latest bucket by law; the bucket the read found was
  written before the seeds, and the test's expectation is the live
  union the law abolished at open. Whether the test passes then depends
  on a race it never named: with no bucket the live fallback answers
  and the test is green; with a boot-pass bucket it answers the
  bucket's `0` and the test is red. A race-built, slow boot moves the
  boot passes into the test's window.
- (Y) THE PRODUCT IS WRONG. After a forced recompute the instance
  plane still answers a figure other than the ledger's union at that
  pass: the org row is not written, is written under a wrong key, or
  the read takes the wrong row or the wrong day.

## 3. The candidate causes (CANDIDATES, none asserted)

- C1, A ROLLUP ROW NEVER WRITTEN. The latest bucket lacks the `''` org
  row (or the writer's `''` upsert fails silently), so
  `rollup.Org.BlobBytes` is the zero value. A reading shows it by
  listing the bucket's `project_id` values after a forced recompute.
  Decides toward (Y).
- C2, THE WRONG ROW OR DAY. The reader picks a bucket whose figures are
  not the newest (the `MAX(bucket_day)` is a string max over a UTC day
  key, the writer's day key is `now.UTC()`; a clock or a seed with a
  future or odd `bucket_day` would win). Decides toward (Y).
- C3, READ BEFORE THE FIRST WRITE THAT COUNTS. A bucket exists, written
  by a boot pass (analytics-rollup at about +5 s, or quota at +25 s)
  before the test's seeds landed, so the view answers that bucket's 0
  while the test's expectation is read from the ledger after the seeds.
  The `usage-refresh` job's `Tick` is not this writer in a 16 to 17 s
  run (design 1). Decides toward (X).
- C4, THE BUCKET IS RIGHT AT ITS PASS AND THE TEST'S SEED IS INVISIBLE
  TO THE WRITER. The seeds insert `blobs` rows with `refcount = 1` and
  no attachment row or project ref; if `GlobalUsage` reads the ledger
  through a join that needs a ref, a forced recompute would also answer
  0 or the boot bundle's 9 bytes only. Decides toward (Y) if a
  recompute over the seeded ledger does not equal
  `SUM(size) WHERE refcount > 0`; toward a test-fixture defect if the
  law's own definition of "live" excludes the seeds.

The reading that decides (task 1), in order, each step logged under
`$HOME/.tmp-ci/` with the prefix `fu-` and the load at the first line:

1. THE BISECT. Find the commit that turned the test red. Build clones
   (never the working tree), run the test alone under `-race` on a quiet
   box through `just testf TestOrgsUsageViewOrgBound ./internal/server`
   (race is the shape that failed; the slot rule applies), over the
   range from `3cc630dc` to the tip, by halving. The expected finding,
   a CANDIDATE only: the test was never green under `-race` once the
   boot passes fell inside its window, and the tip's first red is not a
   commit but a timing boundary (the race build's slower boot). The
   bisect records what it finds, including "no commit: the leg's
   outcome is a race against the first boot pass at every commit since
   `3cc630dc`".
2. THE STATE AT THE FAILING READ. In a clone, add temporary
   instrumentation (never committed: the clone is discarded) that prints,
   immediately before `:908`: the bucket days and `project_id` rows of
   `usage_snapshots` with their `created_at`, the registry's started
   state, and the boot-pass timestamps. It answers C1 to C4 at once:
   no bucket (the live path ran, then the red is something else, a
   fifth candidate to name), a bucket with the `''` row at 0 written
   before the seeds (C3), a bucket without the `''` row (C1), or a
   bucket with a wrong day (C2).
3. THE FORCED RECOMPUTE. Same clone: call `POST
   /api/v1/admin/usage/refresh` as the operator after the seeds, read
   `blob_bytes`, compare with the ledger. Equal is (X); unequal is (Y)
   and C4's definition is read next.

## 4. The law the fix restores (the oracle is the archived spec)

The rollup's archived spec is the oracle (design 1, "THE ARCHIVED
LAW"). It rules the question the ledger left open: the view's
contract SAYS precomputed figures may lag the ledger, by design, with
`as_of` stamping them, and the owner's delta policy forbids a live
aggregation at open. THEREFORE:

- "The instance plane's figures equal the ledger's live union at read
  time" is NOT the law and SHALL NOT be restored. A fix that
  re-aggregates the ledger at open to make the test green is rejected:
  it reverts the owner's ruling of 11-12 and the 23 ms read it bought.
- The law that holds, and that the fix restores or pins, is: (a) the
  instance plane's `blob_bytes` equals the `''` org row of the latest
  bucket, and the bucket is a COMPLETE rollup (every project row AND
  the org row, written by one pass); (b) a rollup pass writes the org
  row from the ledger's distinct-hash live union at that pass;
  therefore (c) after a forced recompute (the refresh verb, or a
  direct `RecomputeUsageRollup`), the instance plane's `blob_bytes`
  equals the ledger's union at that pass.
- If the reading lands on (X): the product stays as is, and the fix is
  the test's: the instance-plane leg forces the rollup state (calls the
  refresh verb after its seeds, asserts `as_of` advanced and
  `blob_bytes` equals the ledger's union read after the refresh) and
  never reads a state that depends on whether a boot pass has run. A
  second leg, optional and cheap, pins the lag by design on this
  endpoint too (the ledger moves after the refresh, the view does not).
- If the reading lands on (Y): the fix is in the writer or the reader
  (C1 to C4), the pin is the same test plus a unit test in
  `internal/ops` on the defect's own shape, written red first.
- THE OWNER'S QUESTION, and whether it BLOCKS: none gates the fix.
  The question the brief raised (the figures must equal the live union,
  or the contract allows lag) is RULED by the archived spec and the
  owner's 11-12 policy quoted in design 1; this design restates it, it
  does not make it. Not blocking, for the owner to veto on the spec
  review: whether the order of the two outcomes is acceptable (the
  default recommendation is (X), the test as the stale party, ONLY if
  the forced recompute at step 3 equals the ledger). If the reading
  proves (Y), the law above still holds and the fix is product.

## 5. Rejected shapes

- A LIVE FALLBACK WHEN THE LEDGER HAS MOVED. Comparing the bucket to the
  ledger at open to decide whether to answer live is a live aggregation
  at open under another name. Rejected by the delta policy.
- A TEST SLEEP PAST THE BOOT PASSES. The test would wait for the first
  boot pass to land before it seeds. It couples the test to the job
  slots (`5 + 10*i` seconds), makes it 26 s longer under race, and does
  not state the law. Rejected: the refresh verb is the law's own
  deterministic hook.
- DISABLING THE JOBS IN THE TEST ENV. Hides the race (the fallback then
  answers every time) and leaves the instance-plane leg pinning a path
  production never takes once a bucket exists. Rejected as the only
  fix; allowed as an additional isolation only if the reading shows the
  env starts jobs it should not.

## 6. The oracles

- O1, THE READING: the logs `fu-bisect.log`, `fu-state.log`,
  `fu-recompute.log` under `$HOME/.tmp-ci/`, each with the load at its
  first line; the task's note names the commit or the timing boundary
  and the candidate (C1 to C4, or a named fifth) the reading decided.
- O2, THE TEST PIN, red first: the leg's new assertions run RED against
  the tip (or against the named mutant of the defect under (Y)) and
  GREEN after the fix, alone under `-race`, 3 of 3, through
  `just testf TestOrgsUsageViewOrgBound ./internal/server` in a
  committed-tree clone; the logs `fu-pin-red.log` and `fu-pin-green.log`.
  Under (X) the red is the old leg run beside a forced early bucket
  (the mutant: a recompute fired before the seeds); under (Y) the red
  is the defect's own mutant.
- O3, THE NEIGHBORS stay green: `TestUsageViewReadsRollupNotLedger`,
  `TestUsageViewLiveFallbackWhenNoRollup`, `TestUsageRefreshAuthBoundary`
  and the `internal/ops` usage tests, run through `just testf`.
- O4, THE GATE: `just check` green on the committed tree, and
  `npx --no-install openspec validate fix-usage-view-instance-plane
  --strict` ending `Change 'fix-usage-view-instance-plane' is valid`.

## 7. The zones (one owner per file while this change is in flight)

`openspec/changes/archive/2026-11-24-add-design-system/zones.md` is the
design system's web zone map (its slices own `web/` globs); it does not
apply to server code, so this change names its packages.

| Zone | Files | Owner |
|---|---|---|
| Z1, the reading | none edited in the tree (clones, logs under `$HOME/.tmp-ci/fu-*`) | task 1 |
| Z2, the server usage read | `internal/server/routes_storage.go` (only if the reading lands on C2 or a reader defect) | task 2 |
| Z3, the rollup writer | `internal/ops/usage.go`, `internal/ops/analytics.go`, `internal/ops/quota.go`, `internal/ops/usage_refresh.go` (only if the reading lands on C1, C4 or a writer defect) | task 2 |
| Z4, the test pin | `internal/server/it_orgs_tenancy_test.go` (the leg at `:899` to `:931`), and an `internal/ops` unit test file only under (Y) | task 3 |
| Z5, the docs | `docs/self-hosting/database-storage.md`, only if the reading changes a stated behavior | task 2 |

Z2 and Z3 are the alternatives of ONE task: the reading names exactly one
of them or neither. Z4 follows Z2/Z3 in time, never alongside. The
shared files of `fix-lint-gate`, `fix-race-battery-shape`
(`justfile`, `scripts/`) are not touched.

## 8. What stays out

- The `TestAPIVersionFixtureGate` red (the first of the TWO REAL REDS)
  is a frozen version's drift owed a ruling of its own, not this change.
- The plugin plane's and the tus pool's lifecycle leaks (the next
  ledger entry) are the server's lifecycle owner's.
- The battery's shape (the shard count, parallelism, timeout) is
  `fix-race-battery-shape`'s.
- No migration, no API shape change, no web change, no re-aggregation
  at open.

## 9. Risks

- THE TEST WAS NEVER GREEN UNDER RACE since the rollup, and the bisect
  finds no commit. Mitigation: the reading's third step decides (X) or
  (Y) independently of the history; the history is a record, not the
  verdict.
- THE FORCED RECOMPUTE IS SLOW under race on a shared box. Mitigation:
  the refresh verb at the test's ledger shape is a handful of rows; the
  verb's budget is the maintenance budget, not the view's.
- A FIFTH CAUSE: no bucket at all at `:908` and the live path still
  answers 0. Mitigation: step 2 prints the bucket state before anything
  else, and the task's note names a fifth candidate rather than forcing
  the four.

## 10. Open questions

1. NOT BLOCKING. Is (X) the acceptable default when the forced
   recompute equals the ledger (the test is the stale spec, the product
   stays)? The archived spec and the owner's 11-12 policy rule it; the
   spec review confirms the reading of them.
2. BLOCKED only if the reading proves (Y) AND the defect's repair needs
   a change to the rollup's contract (for example an org row that must
   count blobs without a ref): then the question goes to the owner with
   the reading's numbers, and the task comes back BLOCKED with that
   wording, never dropped.
