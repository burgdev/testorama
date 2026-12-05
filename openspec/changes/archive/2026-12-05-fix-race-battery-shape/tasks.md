# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet: the
advice's tier for step 1) follows the last implementation task;
fix-first verdicts get a fix round. SECURITY-CRITICAL SURFACES: the
slot block and the manifest's guards. Every task names its ZONE
(design section 7) and its ORACLE (design section 6). Implementers
never commit; the master lands by strict pathspec and re-checks the
committed tree. Commands go through `just`. THE ORDER: `fix-lint-gate`
lands FIRST; this change lands after it (both touch the justfile: one
owner at a time); `fix-load-class-reds` runs in parallel with zones
disjoint from the justfile and the manifest (the page is shared and
sequenced, its paragraph third). A BEFORE red is recorded, never asserted: its log
lands under `TMPDIR` with this change's prefix (`frb-`), never a bare
`/tmp` name, and the first line of every evidence log carries the
load (the battery's precedent). No product file and no test file is
edited. The box does not go quiet on its own: the master schedules
every measurement (tasks 2 and 5), and a reading taken outside the
promise's conditions is repeated and the load named, never argued
with.

- [x] 0. THE OPUS SPEC REVIEW. The review rules on design sections 2
      to 5 (R-S1 to R-S4: `RACE_P` and its measurement protocol, the
      rule's arithmetic and its place before the slot, the manifest
      against R17's rejection, the restated promise) and on the
      modified requirements ("The load contract of a tier", "The heavy
      race batteries take a machine-wide slot", "A focused run may
      widen its own timeout; a gate may not"). ORACLE: the review
      record; `npx --no-install openspec validate
      fix-race-battery-shape --strict` ends `Change
      'fix-race-battery-shape' is valid`. (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota ran out at about 10:30, so the GLM fallback reviewer took the brief; FIX-FIRST, seven items and the pair's three, folded in one round; a fresh fallback re-review approved the fold and left two items, an unreadable confirmation line and a mutant count, which the master folded verbatim as that re-review wrote them and read once more. THE OPUS CONFIRMATION IS OWED on the record once the quota returns, 23:00 Europe/Zurich, against the same briefs: _work/briefs/spec-review-gates-1.md and spec-rereview-gates-1.md.)

      (THE OPUS REVIEW OF RECORD, 2026-11-29, after the quota returned:
      the fallback's approval and its folds CONFIRMED; RACE_P 5 and the
      base-ten rule CONFIRMED (08, 010, 0, 00 and a 20-digit value all
      refused); the five ceilings as the sonnet review ruled them
      CONFIRMED, with the cut counts across the eleven runs matching the
      manifest; the two newest ledger lines (the focused recipe's
      default, TestRunOneShotPassSQLite) reopening nothing; the deltas
      whole, the ci-release delta standing after the lint gate's archive;
      the copy laws. FIX-FIRST on three items of text, folded by the
      master: the page's two citations (:368 and :581 were comment
      blocks; :370 and :589 the attribute lines above their recipes);
      the db ruling written into design 4.4, the manifest's header and
      the ledger (a held cut founds a row only for a package that does
      not also fit quiet; db fits at 876 s); task 5's re-founding
      window closed as the landing closed it (the founding is this
      change's until task 8; never a row after the founding binds later
      changes). With the reviewer's note: the ops row's green alone
      reading (1042 s, 25m at 1.44x) named for task 5's rewrite. The
      brief's number was wrong (the fallback answered gates-1, as task
      0's note says); the reviewer read the right one. A FRESH
      RE-REVIEW OF THE FOLD is owed.)

      (THE RE-REVIEW, 2026-11-29, opus, fresh: every item read in place,
      the citations on their attribute lines, the db ruling in its three
      places against the logs, the window closed in task 5, the manifest
      five rows, the blocks whole, the counts, the copy laws, validate;
      one leftover in design 4.4, "still uncommitted" beside the commit
      that contradicts it, folded now. A FOURTH SHORT RE-REVIEW of the
      fix is owed.)

      (THE FOURTH CONFIRMATION, 2026-11-29, opus, fresh: the three fixes
      right; one parenthesis missing in each of the two records, the
      same slip as before, restored now; nothing else a lane would trip
      on. THE SPEC'S DEBT IS CLOSED on the reviewer's own words.)
- [x] 1. THE BEFORE RED, recorded from the lane gate's log (zone:
      none, a reading): `$TMPDIR/ats-gates-check.log`, the clone at
      `1974fc75`, the load at its first line, `race-slot: took slot 1
      of 2` at line 1029, six `panic: test timed out after 20m0s`
      (lines 1045, 1275, 1394, 1697, 1954, 5864), the FAIL lines of
      `internal/auth`, `internal/db`, `internal/ingest`,
      `internal/ops`, `internal/query` and `internal/triage` at about
      1200 s each, the two reds under load (`internal/live`,
      `internal/script`), 52 `ok` lines, and the two error lines that
      end it. ORACLE: the task's note carries each figure with its
      line, and the shape of the sweep (no `-p`, one invocation, 20
      wide, two slots) quoted from `justfile:417` to `:418` and
      `:336`.
      (DONE 2026-11-29, the master's reading: the lane gate's log
      `$TMPDIR/ats-gates-check.log`: six packages cut at 1200 s (auth, db,
      ingest, ops, query, triage), 52 ok, the battery at the default
      parallelism of twenty; the saturated Tier 1 after-run green on the
      change's own packages.)
- [x] 2. THE MEASUREMENT, scheduled by the master on a quiet box
      (zone: none, readings only; design 2, the protocol). TWO SERIES.
      Series one, the default's (two slots): for each candidate of 2,
      4 and 5, `RACE_P=P just _test-tier2` in a committed-tree clone,
      to the sweep's end, (a) quiet and (b) with the second slot held
      by a real second battery started first in another clone
      (confirmed by the two take lines at the same sha: the holder's
      `race-slot: took slot 1 of 2` in its own log and the measured
      run's `race-slot: took slot 2 of 2`, the holder's sweep still
      running at the measured run's take; the waiting line never
      prints with one holder and two slots).
      Series two (one slot): 6 and 8 at `RACE_SLOTS=1`, (a) only,
      since two slots on 20 cores admit at most 5 and the recipe runs
      nothing above it; reported for the owner's one-slot question,
      never eligible as the default. Recorded per run: the sweep's
      wall time, the packages cut at 20 m, the packages red. Then each
      of the six packages ALONE at `-race`, quiet (`go test -race
      -count=1 -timeout 60m ./internal/<pkg>`): the heavy rows'
      readings. THE KNEE (design 2's definition, over series one only:
      the smallest of 2, 4 and 5 within a tenth of the fastest of that
      series in both (a) and (b), with no cut outside the prior's six)
      is the default. ORACLE: the table of readings in the task's DONE
      note, each with its log's name and first line; the knee named
      with its readings; series two reported with its readings and
      marked never the default; if 4 and 5 both cut a prior package in
      (b), the note carries it to the owner as the advice's "what
      would change my mind", never decided here.
      (DONE 2026-11-29, the master's block, 13:07 to 21:16, on clones
      carrying the four files; logs `$TMPDIR/rbsm-*.log`, the runner's
      summary `$TMPDIR/rbsm-run.log`; the first start slept in a wait
      loop whose condition was upside down, restarted at 13:07 after a
      truth table. SERIES ONE, two slots, the sweep's wall: quiet at 2:
      83 min, 57 ok, ingest, ops and triage cut; at 4: 52 min, 55 ok,
      auth, ingest, ops, query, triage cut; at 5: 44 min, 55 ok, the
      same five cut. BESIDE A SECOND BATTERY, the measured run: at 2:
      100 min, 55 ok, auth, db, ingest, ops, triage cut; at 4: 69 min,
      53 ok, the six prior cut and `internal/live` RED at 471 s
      (`TestClaimRespectsLateRefresh`, `lease_test.go:239`: a stale
      run must finish; a load-class red, not a cut: green in every
      quiet run); at 5: 57 min, 53 ok, the same seven. The holders:
      51, 51 and 56 min. SERIES TWO, one slot: at 6, 42 min, 55 ok, the
      five cut; at 8, 38 min, 54 ok, the six prior cut. THE KNEE by
      design 2's letter: the fastest of series one is 5 in both
      conditions (44 and 57 min); within a tenth (48.4 and 62.7) only 5;
      no CUT outside the prior's six in any two-slot run at 4 or 5 (the
      live red is a failing test at eight minutes, ledgered as a
      load-class red, not a ceiling cut). So the default is 5; the
      one-slot series is reported for the owner's one-slot question and
      is never the two-slot default.)
- [x] 3. `RACE_P` AND THE RULE (zone A; design 2 and 3): the variable
      `race_p` beside `race_slots` with the measured default and a
      comment naming the readings; `-p "$race_p"` on the sweep of
      `_test-tier2`, the sdk module's run, the sweep of `_test-full`
      and its sdk run; the validation and the rule (integer product
      against `nproc/2`, floored) before the slot block in both
      recipes, exit 2 and nothing run on a refusal; the rule's line
      printed right after the take line. ORACLE: O2, five readings per
      recipe, each recorded with its log: `RACE_P=6` at two slots
      refused with `12 > ncpu/2 = 10`, no slot file written (the slot
      files' mtimes unchanged) and no test run; `RACE_P=5` admitted
      with the rule's line after the take; an empty value, a letter, a
      zero and a negative each refused as a usage error; a run with
      `RACE_P` unset prints the measured default in the rule's line.
      (DONE 2026-11-29; the default written from task 2's reading: 5.)
- [x] 4. THE MANIFEST, founded from the readings (zone B; design 4):
      `scripts/test-heavy.txt` with its header (the law: the entry
      shape, a single `<integer><unit>` with the unit `s`, `m` or `h`,
      the reason's content, the admission reading, "only
      shrinks", the owner `add-db-template-fixture`) and a row for
      each package that task 2 measured cut at 20 m at the measured
      `RACE_P` with the second slot held (the prior: triage 45m, auth
      and ingest 25m, db, ops and query as measured; a package that
      fits the sweep at `RACE_P` is not a row, and the note says so
      for each of the six), each reason carrying the reading, the log,
      the margin and the owner (the slot-held reading of task 5 is
      added when it exists, design 4.4). THE HEAVY STEP in both
      batteries (zone A): the guards before the slot (the serial
      manifest's four plus the ceiling's shape: one regex,
      `^[0-9]+(s|m|h)$`, one conversion to seconds against 1200), the
      sweep's list dropping the entries by `grep -vxF` with the
      MODULE-PREFIXED entries as the pattern file (`go list -m`,
      `sed "s|^|$module/|"`, built after the guards, the serial
      manifest's precedent at `justfile:250` and `:266`; with bare
      entries `-x` matches nothing and every row runs twice, once cut
      in the sweep, and no guard sees it), the sequential heavy step
      after the sweep with its prints, the none line, Tier 2's
      `-coverprofile="$TMPDIR/heavy-<package>.cover" -covermode=atomic`
      per row (the path's slashes replaced by underscores; never the
      server battery's `btmp`) and the merge's
      `for f in "$TMPDIR"/heavy-*.cover; do [ -e "$f" ] || continue;
      tail -n +2 "$f"; done` after the shards' loop (each heavy
      profile's `mode: atomic` header skipped, as the shards'; an
      unmatched glob skipped). ORACLE: O3, seven mutants in a scratch
      copy of the manifest, each failing the battery before any test
      runs and naming the entry (recorded): the serial manifest's
      four, a ceiling not of the shape in its two refused shapes
      `1h30m` and `20m0s`, and a ceiling of `20m`; the
      module-prefixing's own proof, a scratch run with bare entries
      as the pattern file shows a row twice in one battery (the
      defect, recorded) and the prefixed file once;
      O4, a row runs once (counted from a run's output: absent from
      the sweep's list, one result line of its own); O5, the coverage
      stays the total (the merged total read, and `go tool cover
      -func` listing the heavy packages' functions); O6, the empty
      manifest runs as before and prints the none line; the
      vocabulary gate; `just --evaluate race_p` prints the measured
      default.
      (DONE 2026-11-29; five rows founded from the reading: triage 45m
      (36 min alone, the strategy's task 3.7, x1.25), auth, ingest, ops
      and query 25m (cut at 20 m in ten, eleven, eleven and nine of the
      eleven runs; their alone -race times owed to the template
      fixture's lanes, the ceilings the sweep's x1.25 until then). db
      is NOT a row: it fits the sweep alone quiet at 2, 4 and 5, and is
      cut only beside a second battery or at 8 one-slot: a ledger item
      for the template fixture's db lane.)
- [x] 5. THE EVIDENCE RUNS (zone: none; design 6, O1), scheduled by
      the master like task 2: at the measured default, `just
      _test-tier2` in a committed-tree clone, once quiet and once with
      the second slot held by a real second battery; each log under
      `$TMPDIR` with the prefix `frb-`, its first line carrying the
      load. ORACLE: over the sweep's part of each log `grep -c 'panic:
      test timed out'` is 0 and every sweep package prints `ok`; each
      heavy row finishes under its ceiling, and THIS SLOT-HELD READING
      IS EACH CEILING'S READING OF RECORD (design 4.4; law L3: the
      bound states what proves it): the slot-held time and its log's
      name are written into each row's reason beside the alone reading
      (the ops row's alone reading at this rewrite: the green 1042 s of
      fix-ops-budget-race-pin's package run, 25m at 1.44x, beside the
      763 s of its red run), before the landing, and a row cut here is re-founded from the
      slot-held reading with its margin while the founding is still this
      change's, that is until task 8, the master's landing of record (the
      founding's commit `44524608` came before this leg; "never a row
      after the founding" binds later changes), never a higher ceiling
      after it; a red that is
      not a cut is read as `fix-load-class-reds`'s and named with its
      line; a server shard cut is a ledger item with its reading
      (design 5: the
      server battery keeps its own bound). OWED, if
      the box is not quiet in the lane's window: written so in the
      task, never silently, and the master re-schedules.

      (THE EVIDENCE LEG RESUMED, 2026-11-30, on the quiet box after the
      web lanes: the query row read ALONE at 849.669 s (14.2 min;
      `just testf '.' './internal/query -count=1' 30m`, the log
      $HOME/.tmp-ci/quiet-query.log), its ceiling founded on a reading:
      25 m, 1.76x, the floor's. The ops row read alone green at 1119 s
      in the pin's committed-tree check ($HOME/.tmp-ci/quiet-ops.log),
      its ceiling 1.34x. The rows' comments carry both. OWED STILL: the
      server battery, then the slot-held leg (each heavy row under its
      ceiling beside a real second battery), the slot-held readings
      written into the rows before task 8.)

      (THE QUIET TIER 2 READING, 2026-11-30, on a committed-tree clone
      of 7ee1054e with the box quiet of this workspace's lanes (GLM's
      limit; one other workspace's lane idle), RACE_P 5, the rule's line
      "RACE_P 5 x 2 slot(s) = 10 <= ncpu/2 = 10", slot 1 of 2 taken; the
      log $HOME/.tmp-ci/frb-quiet-t2/tier2.log: the sweep 55 ok; the
      heavy rows, each alone, ALL GREEN under their ceilings: triage
      2131.8 s (35.5 min, 1.27x its ceiling; the alone reading 2050 s
      holds within 4 percent), auth 831.0 s, ingest 890.8 s, ops 765.3 s
      (GREEN under race where it was red before the storage pin), query
      751.5 s (12.5 min; its ceiling 25 m carries 2.0x). THE SERVER
      BATTERY: 702 tests in 4 shards of 175 at parallel 6, EVERY SHARD
      CUT by go test's 20 m timeout (1201 s) on the quiet box, with 8
      reds before the cut: TestUploadLeaseBeginAndRefusalShapes,
      TestUploadLeaseStartedEvent, TestLeaseCarryingBatchStaysLive and
      TestLeaseOutlivesBatchQuietPeriods (one cause: the begin refused,
      testRun is finished, a race between the lease and the finisher's
      sweep a loaded box hid), TestCompareAdversarialIT (the maintainer
      view must pair the hidden result), TestJSDetectorContractIT's
      lifecycle (2 skips for 1), TestTreeGroupModeParamsAndSettingDefault
      (a suggestion open timed out), TestAPIVersionFixtureGate's
      2026-11-09 (case-history body drift without a version bump). The
      wall 08:14 to 10:27. OWED NOW: the eight alone under race on the
      quiet box, the shards' true wall with SERVER_SHARD_TIMEOUT widened,
      then the held leg.)

      (THE SLOT-HELD LEG HELD, 2026-11-30, on the owner's ruling of the
      box: the diagnostic of the day (FOLLOWUPS, "The 7 x 2 candidate
      and the diagnostic that named the cause") read the box as a
      28 W laptop CPU (i7-1280P, 6 P-cores and 8 E-cores) whose clocks
      collapse to 600 to 1100 MHz under 7 to 14 busy threads at the
      `balanced` platform profile, every test 3x to 5x its alone cost
      for every process alike; two batteries side by side are above
      that budget by construction (the 11-29 measurement read them
      1.3x slower beside a holder), so each heavy row's ceiling cannot
      be PROVEN here as the box stands: the leg would read every row
      cut, a reading of the box, not of the ceilings. Written so here,
      never silently. Re-scheduled after the ruling: the profile set to
      performance and one 4 x 6 server run on the quiet box first;
      then the leg as written. The shards' true wall: 906 s for one
      shard alone at 6-wide, the serial phase 424 s on one core.)
- [x] 6. THE DOCS (zone C): `docs-site/docs/developers/test-strategy.md`:
      the tiers table's Tier 2 and Tier 3 rows (the sweep's bounds
      gain `-p RACE_P`; the heavy packages' row), the slots section
      gains the rule and its line, the load contract paragraph carries
      the restated promise in the advice's words, and a section "The
      heavy-package manifest" states the entry shape, the guards, the
      admission reading, "only shrinks" and the owner;
      `DEVELOPMENT.md`'s battery rows say the same in a clause. The
      page and `DEVELOPMENT.md` are shared: this change's edits land
      SECOND among the four changes in flight (after `fix-lint-gate`,
      then `fix-load-class-reds`'s L3 paragraph, then
      `quarantine-web-red-set`'s L7 paragraph; design 7), so the task
      waits its turn if another holds the page.
      ORACLE: `just docs build` is green with the page; every recipe
      and script the page names exists (a grep against `just --list`
      and `ls scripts`, zero misses); the vocabulary gate; no em-dash
      on an added line (a grep over the diff, zero); sentence case.
      (DONE 2026-11-29; the page's transient sentence replaced by the
      reading at the landing.)
- [x] 7. THE CODE REVIEW (sonnet, fresh context, by mutation: the
      reviewer re-plants at least one manifest mutant (O3), the
      rule's refusal (O2) and the coverage merge (O5), and reads the
      slot block in both recipes against design 3). Fix-first verdicts
      get a fix round. ORACLE: the review record; the lane gate `just
      check` green on the lane's tree, its race battery finishing
      with no non-heavy package cut, or its reds read as task 5 says.
      (DONE 2026-11-29 on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and reviewed by the light methods
      only (dry runs, bash -n, the stub method, scratch manifests and
      profiles): every oracle read true; FIX-FIRST on two items, folded
      by the master: a leading-zero RACE_P walked around the rule (08
      read as an invalid octal, the error swallowed, the battery running
      at sixteen binaries on twenty cores; base ten forced on both
      numbers, both recipes, the slot count's older trap closed with it);
      the coverage merge took every heavy profile under the shared
      temporary root by glob, so a removed row's stale file would stay
      in the total forever (the merge now reads the rows the run held).
      The sonnet review is owed on the record.)
      (THE SONNET REVIEW OF RECORD, 2026-11-29, after the quota returned: by the light methods in a clone, every oracle read true (bash -n on both dry-run texts; the rule's twelve refusals and its admissions on both recipes, RACE_P=08 refused as 8 x 2 = 16, RACE_SLOTS=08 admitted without a hang, the odd-ncpu floor conservative; the guards on both recipes, the reviewer's own included; the prefixing proof; the merge with a stale profile excluded and one header; the order and the identical guard blocks; awk quoting; the header's example never an entry; just lint green at 2487 in 193). FIX-FIRST on four items, all text, folded by the master: the page's citations 13 lines stale from 644 on (grown by the later folds) and :358 now :361; the manifest rows' log path (the runs live under $TMPDIR/rbsm/, not the runner's summary); the rows' alone readings now known from the evidence leg (triage 34.2 min, auth 13.9, ingest 15.2, ops 12.7 on a run red on the budget pin); ops cut in ten of the eleven runs, not all. THE CEILINGS RULED: keep all five, none lowered; triage 45m carries 1.32; auth and ingest cannot carry exactly 1.25 under the guard's 20 m floor, so 25m is the floor's (1.8x and 1.64x); query a placeholder until the evidence leg reads it; the slot-held proof owed to the leg for all five. A DISCLOSURE ledgered: two of the reviewer's runs took the real slot for seconds because the justfile's own export of TMPDIR overrides the environment's.)
- [x] 8. THE MASTER LANDS by strict pathspec (zones A to C) and
      re-checks the committed tree: `just check committed-full`,
      whose race suite is the first on this box to finish the sweep
      without a non-heavy package cut, the heavy rows under their
      ceilings. ORACLE: the battery's log, its first line carrying
      the load, the rule's line after each take, the sweep's `ok`
      lines counted (every non-server package not in the manifest),
      each heavy row's `ok` line, and the legs after the battery
      (vitest, builds, docs) running for the first time behind a
      finished race battery on this box; the vocabulary gate on the
      committed tree.

## THE MASTER'S NOTES (2026-12-05)

- Task 5 DONE, the readings of record (the readings lane 0ef648cc;
  `_work/briefs/final-battery-2026-12-05.report.md`): QUIET
  (`$TMPDIR/frb-quiet-1448.log`, the sweep leg of the committed-tree
  legs, load 2.19 at the go): the sweep 61 packages `ok`, no cut, no
  timeout; auth 385.9 s, ingest 127.4, ops 518.3, query 342.9, db
  1113.1 (then in the sweep, 93 percent of its alarm). SLOT-HELD (two
  tier-2 batteries at once on the tip 050a0919; `$TMPDIR/frb-held-1-1712.log`
  and `frb-held-2-1712.log`): 61 `ok` each, no cut; auth 436.6 and
  435.9 s, ingest 133.9 and 133.9, ops 370.4 and 371.5, query 235.3 and
  244.3, db 722.6 and 721.6; every ceiling carries (db the tightest at
  48 percent). A ROW CUT HERE WAS FOUNDED: internal/db 25 m at 07640f57
  (cut at the alarm in the first held pair, `frb-held-1-1555.log` and
  `frb-held-2-1555.log`; 1.25x is 23.2 min over the floor). The two
  runs' `EXIT 2` is the coverage merge's artifact (the stubbed server
  line leaves no shard profiles): a ledger item for the recipe's owner.
  Two earlier sweep attempts void by the box's load (the logs kept).
- Task 8 DONE: the manifest's five rows carry the slot-held time and
  its log's name beside the quiet reading (this landing); the
  committed-tree oracle read on 2026-12-05: the sweep's `ok` lines (61,
  every non-server package not in the manifest), each heavy row's `ok`
  (quiet and held), the legs after the battery (the web leg's two
  allowed reds with its Errors line named in the ledger, the builds,
  the strict docs) run behind the finished race suite; the server
  battery's cut is the ledger item (fix-server-battery-bound). The
  vocabulary gate on the committed tree. Archived.
