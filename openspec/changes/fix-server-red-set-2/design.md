# Design: the server battery's seventeen reds, their causes by symbol

Source: the owner's words of 2026-12-06, verbatim: "Do all thd follow-ups." The
ledger's plan (A) names this change and its oracle. Lines cited: the reading at
`d7ee986f`, re-read by task 1; symbols over line numbers (A4). The focused runs went
by name only, in a throwaway worktree; the logs are under `$HOME/.tmp-ci/srs2-logs/`
(`lease-six-count2.log`: the liveness six, 12 of 12 green at `-count=2` alone; the
other logs beside it).

## 0. The oracle, and the law that runs through the change

THE ORACLE: `just test-server` on a `git archive` extract of the committed tree WITH
the bundle built first (section 6) prints `ok` on each of its four shards; re-read
by T1 (the T1 record's method: the extract, `just dev-build`, the slot held, the
FULL list at 4 x 6). The `ok` line is the proof (go test discards a passing binary's
output).

THE WALL-CLOCK LAW (R5; R8 to R11 apply it too): A TEST SHALL HOLD NO WALL-CLOCK
WINDOW IT CANNOT HOLD UNDER THE BATTERY'S LOAD. A bounded poll until a state is
lawful; a window the test must reach inside is not (a cadence against a timeout, a
TTL the next request must beat). The T1 outlived a 1.2 s heartbeat timeout at 12x
its cadence and a 750 ms TTL between two consecutive requests.

## 1. Context: the seventeen FAILs of the T1, by family

| family | tests | the T1's line | the cause (section) |
| --- | --- | --- | --- |
| inventory | TestOrgStampLaneInventory | `it_orgs_tenancy_test.go:1880` | two lanes unclassified (R1) |
| archive artifact | TestSecurityUserContentCSPExtras | `it_security_usercontent_test.go:782`, `:791` | no `web/dist` in an extract (R2) |
| the matrices | TestForeignIDMatrixIT, TestSecurityTenancyMatrixPostgres | `:66`, `:91` | no seed for the opt-in route (R3) |
| the walk | TestRBACRouteTableRoleColumns | `it_rbac_test.go:224` x6 | a literal `{project}` (R4) |
| liveness | TestUploadLeaseBeginAndRefusalShapes, TestUploadLeaseStartedEvent, TestLeaseCarryingBatchStaysLive, TestLeaseOutlivesBatchQuietPeriods, TestHeartbeatKeepsTestRunAlive, TestExportJobLifecycle | `:46`, `:85`, `:139`, `:189`; `it_live_test.go:428`; `it_query_test.go:1247` | windows the load outlived (R5) |
| retired expectations | TestDefectS0MergeAtomic, TestTriagePatternOverrideOwnershipE2E | `it_defectview_s0_test.go:557`; `it_triage_signature_test.go:262` | the owner's rulings of 2026-11-21 and 2026-11-24, completed by the master's (A) (R6) |
| product | TestCompareAdversarialIT | `it_compare_test.go:369` | the hidden final attempt (R7) |
| the waits, red in the T1 | TestDefectD0CaseRuns, TestTusCrossInstanceRecovery, TestRemoteImportStreamingBatches | `:480`; `it_serverless_test.go:96`; `it_remoteimport_stream_test.go:185` | R8, R9, R10 |
| red on 12-05 only, green in the T1 | TestDefectD0PatternPreview, TestCSVExportStreamAndJob (fixed: R8, R11); TestTrackerWebhookFloodGuardE2E, TestTreeGroupMergedSourceNeverAppears (left: R12) | `:395`; `testing.go:1619` (the 12-05 battery) | R8, R11; R12 |

## 2. The rulings

### R1 The org-stamp inventory: two lanes classified and probed

THE CAUSE. `TestOrgStampLaneInventory` refuses any `KindGlobal` route without a
`stampLaneInventory` disposition; `GET` and `PUT /api/v1/config/link-types`
(b6494da3) carry none. Both handlers open with
`instancePlaneGate(w, r, "link types")` — the `/config/links` law.

THE FIX: two entries, kind `instance-gate`; the stamp battery's
`config-family instance-plane` subtest gains two probes (`link-types list`;
`link-types put` with a replace body; the surface exactly `link types`) and its
census a `link_types` row.

THE PIN: the inventory green with both lanes seen; the probes answer the uniform
403; the registry's count does not move.

THE MUTANTS: M1 the entries removed — today's two `INVENTORY GAP` lines. M2 (a
scratch product copy) the gate dropped from `handleLinkTypesList` —
`link-types list: org-stamped narrow key = (200, …), want the 403 instance-plane
refusal`. M3 an entry whose lane no longer resolves — `INVENTORY STALE`, the
existing guard.

### R2 The archive-method artifact: honest about the built product

THE CAUSE. `TestSecurityUserContentCSPExtras` reads the CSP of `/` and
`/testruns/{id}/report/`. The SPA is embedded at COMPILE time
(`web/distembed_gen.go`, the bridge `web/scripts/gen-embed.sh` writes after
`just web build`: `//go:embed all:dist`; `web.Built()` is false without the bridge).
An extract lacks it, so both paths serve `serveUINotBuilt` (`uiBaseCSP`, the
baseline without the extras; only the built bundle's path adds them, `uiCSPWith`).
Green with the bundle is NOT YET PROVEN (the ledger's owed proof): task 3.

THE LAW: A TEST THAT READS THE BUILT PRODUCT SHALL SKIP, BY A NAMED REASON, WHEN ITS
BINARY WAS COMPILED WITHOUT IT, AND SHALL NEVER SKIP WHEN ITS BINARY WAS COMPILED
WITH IT.
- Kept as they are: `TestUIShell`, `TestUIStorageDeepLink` (`it_ui_test.go`) and
  `requireWebBundle`'s callers (`it_analytics_test.go`, CI-fatal) — each guarded by
  `!web.Built()` — and `TestReportStyleRoutingMatrix` (`it_report_styles_test.go`):
  a built-only `#app` assert, dropped silently when unbuilt. Micro items: it and the
  two `it_ui_test.go` skips; the helper is the one road for new shell-reading tests.

THE FIX: `skipWithoutBundle(t)` (the test's file, `package server`): when
`!web.Built()` it counts itself in a package-level counter (through
`export_test.go`, the env-boot counters' road) and skips `web-dist-not-embedded`,
naming the remedy. TestMain, after `m.Run()`: the bundle embedded and the counter
above zero — the binary FAILS (`shell-reading test skipped with the bundle
embedded`); the bundle absent — the counts' line carries the count. One gate for
every shell-reading test.

THE PIN: with the bundle embedded the test runs green against the built shells; the
preamble (section 6) makes the absence visible on a passing battery.

THE MUTANTS: M1 the gate removed (today's test), the bundle ABSENT — the T1's five
messages. M2 the gate widened to an unconditional skip, the bundle EMBEDDED —
TestMain exits 1 naming the test. M3 (a scratch product copy) the extras dropped
from `uiCSPWith`, the bundle embedded — red at the three SPA directives.

### R3 The matrices: the opt-in route's seed

THE CAUSE. `foreignMatrixRows` derives its probes from `OpenAPIRoutes()` and refuses
a parameter it cannot resolve. `PUT …/custom-patterns/plugin-opt-ins/{id}` takes a
PLUGIN ID — a registry key, never an owned row — and `idOwner` has no entry: the
unresolved probe rides `fm-unresolved`, body-less, and answers 400 `bad-json`. The
Postgres twin reads the same table.

THE PRODUCT, read: `handlePluginRuleOptInPut` checks the id's shape
(`plugin.ValidPluginID`), refusing 400 before any write; `SetPluginRuleOptIn`
upserts `(project, plugin_id)` — the CALLER's own switch row, no existence check —
the spec rules it (plugins, "A plugin id the host does not know": the no-op switch).
NOT a gap, nothing routed. The upsert class of `PUT /settings/label-kinds/{kind}`.

THE FIX: `fmSeeds.pluginID` (`fm-optin-plugin`), an `idOwner` entry, the body
`{"autoMerge":false}`, and a documented accept:
`{200, "autoMerge":false, "upsert: the switch is the CALLER project's own row keyed
by plugin id — no B data"}`. One seed, both matrices.

THE PIN: the completeness error gone; the probe resolves and answers the documented
200 — the fired count stays 150, the unresolved probe was already counted — and the
leak loop still reads its body.

THE MUTANTS: M1 the seed removed — today's two lines. M2 (a scratch product copy)
the handler refusing an unregistered id with 404 —
`foreign-id PUT … = 404, documented accept 200`.

### R4 The RBAC walk names a real project

THE CAUSE (the probe's own print: `project="{project}"`,
`path=/api/v1/projects/{project}/detectors/id-sw-miss-own`).
`TestRBACRouteTableRoleColumns` passes the FULL mux pattern to `expandSweepPath`,
which skips `{project}` by contract ("substituted by the caller") — the walk never
does: every route fires at a project that does not exist, and `sweepParamSeeds`'
sentinel `id-sw-miss-own` preempts the owner table, so every `{id}` is a sentinel
too: nearly every "granted leg reached the handler" is a 404. The detector family is
the first whose HANDLER answers 403 for an unknown project: `jsMayAuthorProject` is
false for a project that is not the org's, the three tiers read false, and
`writeDetectorBlind403` answers before the probe (the spec'd order). THE REFUSAL IS
THE PRODUCT'S; the precondition is the test's: on the real project the maintainer
reads `capabilities.project: true` and the create reaches the kill switch's 409.

THE FIX: (a) the walk splices its own project —
`"/api/v1/projects/" + rbacProj + expandSweepPath(t, suffix, …)`, every other
caller's idiom — and refuses an unexpanded pattern (`Fatalf`); (b) the real project
un-hides a second hollow pass: `POST /dashboards` for the developer answers 403
`dashboard-scope-forbidden`, the SPEC'D law (web-ui-dashboards, "Editor saves
personal, not project"). The walk gains `rbacHandlerRefusals` (keyed
`method + suffix`, then role): the leg asserts EXACTLY 403 with the named code,
counted apart from the middleware boundary; one entry today, its comment naming the
requirement; an entry never fired reds `STALE LAW`.

THE PIN: the walk green against the real project; the developer's dashboard leg
proves the law instead of tripping over it.

THE MUTANTS: M1 the splice removed — today's six detector lines AND the
unexpanded-pattern guard. M2 the entry removed —
`ROLE COLUMN: POST /dashboards refused 403 for developer`. M3 (a scratch product
copy) `mayCreate(scope)` always true in `internal/query/dashboards.go` —
`ROLE COLUMN LAW: POST /dashboards = 201 for developer`.

### R5 The liveness six: the wall-clock law

THE CAUSE (one for six; the fixture-clock hypothesis RULED OUT). `finishTimedOut`
selects live runs whose last activity —
`MAX(created_at, the newest upload batch, the heartbeat property,
lease_refreshed_at)`, every leg a server-clock stamp (`stalePredSQLite`) — is older
than `HeartbeatTimeout`. The fixture's 2025-12-31 result dates are among no leg, and
the six pass at `-count=2` alone. In the battery each held a window the load
outlived: a seed and the next call at `liveOpts`' 250 ms (`refresh: 409`,
`begin: 409`); a lease batch and the headerless batch (the lease's grace and the
wire's `uploading` flag share the knob — `AlignLeaseGrace`); a 100 ms cadence
against 250 ms; a 100 ms beat against 1200 ms, "generous" and outlived; the
in-memory job's 750 ms TTL, evicted before the next request (`sweepExpiredLocked`).
The ledger's "8 of 8 at -count=2 on the base" is not reproduced on this tree.

THE FIX (the law of section 0):
- `sturdyLiveOpts` (`HeartbeatTimeout = 10 * time.Second`) boots the three shape
  tests; the cold-lease stamp, ten minutes, stays cold.
- `ageRunActivity(t, e, id, d)`: one UPDATE each on `testruns.created_at`,
  `lease_refreshed_at`, the run's `upload_batches` `created_at` AND `completed_at`,
  and the heartbeat property's `num_value` (the `source = 'heartbeat'` row) — the
  finisher's four legs, moved `d` (60 s) into the past together; a lapse leg ages,
  then polls for the `timeout` finish.
- `TestLeaseOutlivesBatchQuietPeriods`: the lease opened; the other legs aged; three
  refreshes 100 ms apart; ten sweeps (500 ms, more under load) and the run is live
  AND `uploading` (the lease leg alone carries it: the pair's point (1)); the lease
  stamp aged; the honest lapse (2).
- `TestHeartbeatKeepsTestRunAlive`: three beats (each 200, the stored
  `_heartbeat_at` advancing); the other legs aged; two beats; ten sweeps; live; the
  heartbeat aged; the lapse.
- `TestExportJobLifecycle`, two envs: TTL 30 s — the cap leg and
  delete-after-download; TTL 1 s — the expiry leg (C → 202, polled to 404, the
  download 404). The name and the three legs stand.

THE PIN: the laws the six pinned are pinned still. THE MUTANTS (scratch product
copies): the lease leg dropped from `stalePredSQLite` — the pair's live leg reds;
the heartbeat leg dropped — the heartbeat's reds; `sweepExpiredLocked` a no-op — the
expiry poll never sees 404; the `MaxJobs` check removed —
`export B while A is live: want 429`. The widened timeouts' pin is the oracle.

### R6 Two expectations that rulings retired

R6a `TestDefectS0MergeAtomic`. RULED (A) by the master (the owner may overturn): the
pin covers every merge. THE CAUSE (the dump): the target-patternless merge answered
`detached: 1`; the source reads `occurrences: 0`, `matchSource: override`; the
occurrence's owner is the survivor (`link_kind: match`, `occurrences: 1`).
`voidDefectForMergeTx` PINS every match-kind occurrence to the survivor outright,
every reason (6f655c72, 2026-11-21, fix-suggestion-lifecycle's S1, the owner's registry model; 95bde82b moved it); the
match stamp stays on the voided source by the snapshot law. The spec on the books
(web-ui-defects, "Many defects land in one survivor", 1ad33f6f, 2026-11-09, never
amended) ruled "only a non-representable union (opposite wildcards, a patternless
target) re-enters triage"; the test's leg ("it went back to triage", 2026-11-08) is
its letter, and a test-only flip is silent drift (Hard rule 6). THE RULING (A): this
change carries the web-ui-defects MODIFIED delta, the sentence amended to the pin's
law (task 8). THE EXPECTATION IS THE DEFECT. THE FIX: the leg asserts the pin
(`detached == 1`, the source empty, the survivor holding it, no open suggestion
carrying the shape). THE MUTANT (a scratch copy): the pin's `attachMatchTx` skipped
— `the voided occurrence must pin to the survivor`.

R6b `TestTriagePatternOverrideOwnershipE2E`. THE CAUSE (the dump): after the broaden
the defect holds three results; the abandoned-shape failure is defect-less and stays
so. `SavePatternOverride` answers `RetriageStarted: false` — "the no-backfill law" —
and the spec rules it (web-ui-defects: the rescan on save "is RETIRED (the owner's
ruling: 'usually no backfill on pattern change') in favor of an opt-in long-running
backfill", 2026-11-24). The deadlock hung this test before the leg and hid the
contradiction. THE EXPECTATION IS THE DEFECT. THE FIX: the leg asserts
`retriageStarted == false` and the count 3 once the queue is empty (the
absorb-attach is synchronous); the arithmetic downstream shifts by one (B3 → 4;
after the clear, A3 → 5), the comments citing the ruling. THE MUTANT (a scratch
copy): the pass restored after the commit and the flag true — red at the flag.

### R7 The compare's maintainer view, the one product defect

THE CAUSE (the dump: after the hide the row reads `latest=0 hidden=1`). The hide
demotes the row by its own law (`SetHidden`: "latest is a property of the case's
VISIBLE chain, never of a hidden row"). `compareRows` pairs final attempts only
(`r.is_latest = 1`, always) and under `showHidden` re-admits hidden rows by dropping
the hidden predicate alone — a demoted row never passes, so the maintainer view
reads `removed`. The spec rules the view (web-ui-compare: "hidden runs/results
excluded unless ?show=hidden by a maintainer"): a PRODUCT DEFECT with its law on the
books, fixed here in one function.

THE FIX: under `showHidden` the `is_latest` filter is dropped and the per-key NEWEST
row is the final attempt (the existing MAX(seq) dedupe keeps one row per pairing
key). Unhidden cases read as before; a case whose newest row is hidden pairs that
row for the maintainer; an older hidden attempt under a visible newest one changes
nothing.

THE PIN: `TestCompareAdversarialIT` green at `:369`, its other legs untouched; the
package's compare tests unchanged.

THE MUTANTS: M1 the filter restored for the hidden view (today's code) — `:369` red.
M2 (over-broad, a scratch copy) the `is_latest` filter dropped for the ORDINARY view:
green in the server IT (`:363` pins the hidden predicate; on lawful data `is_latest` and
MAX(seq) name one visible row), red in `internal/query` (`compare_test.go:186`, the hand row).

### R8 The snapshot brackets settle the planes first

THE CAUSE. `d0Snapshot` counts the mutation tables and the event, outbox, consumer
and audit planes. `TestDefectD0CaseRuns` snapshots right after `s0WaitOcc(…, 2)`:
the ingest stamp is synchronous, run 3's broken event is still queued, and the
consumer mints and audits between the brackets (`triage_suggestions: 1 -> 2`,
`audit_log: 2 -> 4`). `TestDefectD0PatternPreview` brackets two previews while the
seeded uploads drain (`event_outbox: 24 -> 25`). Both pass alone.

THE FIX: `d0Settle(t)` beside `d0Snapshot`: `eventually` until
`triage_consumer.last_event_id` equals the outbox's newest id, then a steady probe
(two snapshots one consumer poll apart, 60 ms, equal); every bracket calls it first,
the bracket itself unchanged. The shared `eventually` bound goes 8 s → 20 s (a real
failure still reds).

THE MUTANTS (scratch product copies): the case-runs GET writing one audit row —
`case-runs wrote audit_log` red after the settle; a preview writing one outbox row —
`preview wrote event_outbox` red. The settle must not weaken the bracket.

### R9 The tus recovery waits for the writes it reads

THE CAUSE (reproduced alone: `:96` and `:125`). The test waits for the attachments
ROW (`insertAttachment`), then in the same instant checks the staged file — removed
by the DEFERRED `removeStaged` three writes later on the one-connection pool — and
reads the outbox for `attachment.stored`, emitted in a separate write. THE FIX: two
bounded `waitFor`s (the file's absence; the stored event), the assertions as they
stand. THE MUTANTS (scratch copies): `removeStaged` a no-op — the first; the
emission dropped — the second.

### R10 The streaming import's window

THE CAUSE (read, not proven). The job landed 300 results and sat at `phase:finish`
when the 60 s expired. The finish phase is `FinishTestRun` (`RefreshVerdict`, then
`maintainTestRunCases` over every case) on the write pool's one connection,
interleaved with the consumer's per-event transactions over the 300 new events:
bounded work, no external wait — a window outlived, not a stall (green alone in 11
s). THE FIX: this test's window 60 s → 180 s. THE PIN: the oracle.

### R11 The harness's temp dir

THE CAUSE (the disposition's B.5). `newEnv` takes `t.TempDir()`; its cleanup closes
the HTTP server, the planes and the pool, and `srv.Close` does not wait for the jobs
registry, the consumer and the tracker plane. A plane's late request starts the
pool's OPENER, whose `Connect` (on the pool's own context) re-creates a header-only
`test.db` after `RemoveAll` unlinked the real one: `directory not empty`. THE FIX:
`envTempDir(t)` — `os.MkdirTemp`, its cleanup registered BEFORE the env's own (LIFO:
it runs LAST, after `srv.Close` and `d.Close`), removing the dir with five retries
50 ms apart, then `t.Errorf` naming the leftover. `newEnv` alone takes it. THE
MUTANT: a scratch test leaving a file — the cleanup reds naming it.

## 3. The zones (one owner per file while this change is in flight)

All under `internal/server/` unless named. Zone A, the inventory:
`it_orgs_tenancy_test.go`. Zone B, the artifact: `it_security_usercontent_test.go`,
`export_test.go`, `baseline_db_test.go`. Zone C, the matrices:
`it_foreign_id_matrix_test.go`. Zone D, the walk: `it_rbac_test.go`. Zone E, the
liveness six: `it_upload_lease_test.go`, `it_live_test.go`, `it_query_test.go`. Zone
F, the retired expectations: `it_triage_signature_test.go`,
`it_defectview_s0_test.go`. Zone G, the compare (PRODUCT):
`internal/query/compare.go`; `it_compare_test.go` (no edit expected). Zone H, the
waits: `it_defectview_d0_test.go`, `it_triage_test.go` (the `eventually` bound),
`it_serverless_test.go`, `it_remoteimport_stream_test.go`, `it_test.go`. Zone I, the
recipe: `justfile`; this change's directory.

No overlap with `fix-triage-followups` (`internal/triage`) or `fix-web-followups`
(`it_ui_paths_golden_test.go`) or `improve-dashboards` (`verdict.go`,
`dashboards.go`, `openapi.go`); A to H are independent, I independent of them all.

## 4. What stays out, and why

- THE RBAC WALK'S REAL IDS (NAMED): the sentinel `{id}`s hide row-level laws (a
  foreign personal dashboard's delete: 403 `dashboard-forbidden`); the real-id walk
  needs prefix tables and per-role seeds — a ledger item.
- THE IMPORT FINISH'S BUDGET (NAMED): the finish shares the one writer with the
  consumer's per-event transactions; a load-class ledger item.
- R12, THE LOAD-ONLY PAIR: `TestTrackerWebhookFloodGuardE2E` (a 60/min bucket
  against 70 deliveries that must land inside about 6 s) and
  `TestTreeGroupMergedSourceNeverAppears` were green in the T1 and every focused
  run; the first's lever is a clock seam in the LIMITER (`tracker`'s `ipLimiter`:
  `Allow` reads `time.Now()` itself — a product seam), the second gains R8's wider
  `eventually`. Neither is otherwise edited.
- THE DETECTORS' UNKNOWN-PROJECT 403 (an observation): a user's write on a project
  that does not exist answers the blind 403 where other routes answer the project
  404; nothing leaks.
- TIER 2'S CARVE (the ledger's); a pin for the opt-in backfill's claim of an
  absorbed suggestion's other occurrences (its own lane's reading).
- THE COMPARE PAIR'S HIDDEN MARKER (NAMED): `CompareSide` carries rid, status,
  duration — a maintainer cannot tell a hidden final attempt from a visible one; its
  own change (struct + web).
- THE OTHER ENV ROOTS' `t.TempDir()` (NAMED): fifty-odd files share R11's race,
  unedited; one `envTempDir` for every root is a ledger item, as is the env's close
  that waits for no plane.
- `MergeDefects`' STALE DOC (NAMED, the micro queue): its head comment still says a
  non-broadened merge's occurrences re-enter triage; the pin ended that (6f655c72).
- THE MERGE'S HIDDEN OCCURRENCES (NAMED, the ledger): the void loads only visible occurrences (`r.hidden = 0`, no hidden run), so a hidden one stays on the voided source; the delta's "every non-survivor's occurrences" speaks of the visible ones, and the same stale wording sits on `DefectMergeResult.Detached`'s json comment ("re-entered triage").
- TIER 2 WITHOUT A BUNDLE (NAMED): `_ci` builds none, so CI's battery reads the
  absent notice and `requireWebBundle`'s CI branch fatals — a `ci-release` ruling
  for the ledger.
- THE STALE REMEDY (NAMED, the ledger — product code, its own change): the not-built page (`routes_ui.go`), its pin (`it_ui_test.go`) and `requireWebBundle`'s messages name the hyphenated `web-build`, which is no recipe; this change's notice names `just web build`.

## 5. Risks and trade-offs

- [R2's skip could hide a regression] → only with the bundle absent, and the
  preamble then says so; embedded, TestMain fails a skipping binary.
- [R4's refusal table could become a dump site] → one entry, naming its requirement;
  a never-fired entry reds.
- [R5's aging reaches four tables] → the finisher's predicate; a fifth leg reds.
- [R7 widens the maintainer's view] → rows already readable on every other
  `show=hidden` surface; M2 pins the ordinary view.
- [R8's poll; the wider `eventually` delay] → 60 ms; 12 s more on a real red only.
- [R11's retries mask a leak] → five, then red naming the leftover.
- [The bundle build lengthens the battery] → once, through the compile slot.

## 6. The recipe and the delta

THE RECIPE (justfile). `_check-committed-full` builds the bundle in its copy BEFORE
any Go step compiles: the web install moves to right after the extract, then
`just web build` (through the compile slot), then `go build ./...` and the rest as
they stand. `test-server` prints, before `go test -list` compiles the binary,
`server battery: web bundle embedded`, or
`server battery: web bundle ABSENT — the shell-reading tests skip
(web-dist-not-embedded); run just web build before the battery to pin the committed
product`. The preamble is its own recipe, `_server-bundle-state`, printed by
`test-server` before `go test -list`, so a lane can run it alone; it reads the
bridge file, never `web/dist` alone, and never builds the bundle itself
(`_test-tier2` calls it nested inside its held RACE slot, and Tier 2's `_ci` builds
no bundle — a ledger item). T1's runner takes the same two lines (task 11).

THE DELTAS: `ci-release`'s "The committed tree is the last gate" (MODIFIED): law and
four scenarios verbatim, two sentences and two scenarios added; `web-ui-defects`'
"The registry bulk MERGE verb" (MODIFIED, R6a): its text verbatim but one THEN
sentence, the pin's law.

## 7. The review tiers

THE SPEC REVIEW: the fallback profile now (a GLM FALLBACK VERDICT); opus confirms at
13:50 (A6). THE CODE REVIEW: sonnet, Hard rule 2's tier (product code, R7); no UI
review. The mutants are the implementer's, restored byte-identical; the review
re-plants R7's two and one of R5's.

## 8. Questions

RULED by this spec (the reviewer rules on each): R1 to R11 and section 4's R12; the
law of section 0; R2's law; R7 fixed here; the deltas, R6a's pin under the master's
(A), the owner free to overturn. THE OWNER'S: none BLOCKED. The brief's three
questions, by the tree: the lease reds are not the fixture clock's (R5); the RBAC
refusal is the product's, the walk's precondition the test's (R4); the import's
window is tight, not stalled (R10).
