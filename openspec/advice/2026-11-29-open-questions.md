# Advice of 2026-11-29: the test strategy's open questions, the lint debt, the ledger's order, the surfaces' look

The owner's order of 2026-11-29, verbatim: "Keep finishing all open tasks,
use opus advisor if u have questions. Make sure ui looks similiar/same for
tests, defects and so on. Use screenshots. Use same style/components where
possible .."

The questions the test strategy left for the owner (its archive, design.md
sections 15 and 19.4) and the findings of its last gates were put to the opus
advisor under that delegation. Below is the advisor's answer WHOLE and
VERBATIM, its punctuation kept (em-dashes included: it is a quote, not copy).
How it was taken, the same day:

- Q12 (the hold point): advised as a change of its own, `add-retriage-hold-point`, scheduled after the database template fixture. Taken.
- Q13 (the web red set): advised a bulk quarantine first (`quarantine-web-red-set`), then fixes by cause (`fix-web-red-set`). Taken; the spec is being written.
- Q14 (the race battery's ceiling): advised `RACE_P` as `go test -p` with the coupling rule, a heavy manifest that only shrinks, then the template fixture and the composite index. Taken; the spec `fix-race-battery-shape` is being written.
- Q15 (the search bar under -race): advised the 100 ms bar asserted only in the non-race build. Taken; folded into `fix-load-class-reds`.
- Q16 (the audit-pills fixture): advised the journey assert the real law (no overflow at 390, the first rung that fits) instead of a rung number. Taken.
- The slot count: advised TWO, conditional on the coupling rule. Taken.
- R9b (plugin-supplied tier-0 rules): advised propose-only with a per-project, per-plugin auto-merge opt-in and five guards. NOT RULED HERE: the advisor itself names it a trust-boundary call, so it stays BLOCKED for the owner, with this advice as the recommendation.
- LINT: advised the honest recipe now with a dated baseline that only goes down, the void directives fixed, then four debt changes by risk class. Taken; the spec `fix-lint-gate` is being written. (The advisor counted 31 void directives. A first count by the master said 95, from a grep that also walked ignored build copies; the tracked tree holds 33: 31 with the dash and 2 with a bare reason, in eight end-to-end test files of the command.)
- The ledger's order: taken as the working order (the gates' own defects first, then the owner's UI order in parallel, then product bugs, then hygiene); its stale entries to be closed one by one against HEAD, each with its closing sha.
- UI: taken as the frame of the change `add-ui-page-anatomy` (three archetypes from `ui/` primitives, new laws scoped to migrated views, the zone order P, then A beside B, C beside D, E beside F), with the audit of the fresh sweep `ui-consistency-1` as its evidence.

---

# Advisor's answers: test strategy's open questions, LINT, the ledger's order, UI consistency

Context: the orchestrator delegated the owner's open calls to this advisor (owner, verbatim: "Keep finishing all open tasks, use opus advisor if u have questions. Make sure ui looks similiar/same for tests, defects and so on. Use screenshots. Use same style/components where possible .."). This is analysis only. No file was edited. Facts below were checked in the tree and in `~/.tmp-ci` on 2026-11-29.

## Facts I checked that change the picture

- F1 LINT: the real count is higher than the orchestrator's corrected one too. `ats-battery-final.log:1007` reads "332 issues" with five linters capped at 50, as corrected. On top of that, 31 `//nolint:<linter> — reason` directives (an em-dash reason, which `.golangci.yml`'s own comment tells you to write) are **not parsed** by golangci-lint v2. The log's line 2 reads "Found unknown linters in //nolint directives: gosec — fixture bytes, noctx — e2e …". So those suppressions are void, and the config comment teaches a form that does not work.
- F2 The committed-tree battery lints a `git archive` that has no `.git`. So `--new-from-rev` and `new-from-merge-base` **cannot work there**.
- F3 Tier 1 runs without `-race` (`justfile` ~line 259: "unit suites (no race)"). `_test-tier2` runs every non-server package in one `go test` at the default `-p` (= GOMAXPROCS = 20), and each binary runs `t.Parallel` at GOMAXPROCS 20 as well. With `race_slots=2`, two batteries mean up to 40 race binaries on 20 cores.
- F4 The web red set clusters by cause, not by file (`ats-w-specs-evidence/suite-after.log`). There are 49 "Cannot call trigger on an empty DOMWrapper" (stale selectors), 11 `emitsOptions` null (stubs), 9 "no active Pinia" (setup), and 8 `filter-input` inside the one-shell resource state (fix-one-shell). By file family: attachment* 76, report*/testRunReport ~100, dashboards ~22, defects ~16, the rest ~35. `scripts/check-quarantine.sh` already reads vitest `it.fails` in `web/tests/**/*.spec.ts`.
- F5 `web/src/components/ui/` has no page-level primitive: no page header, no list or detail scaffold, no filter bar. The anatomy lives in each view, and `TestRunReportView.vue` alone runs past 3,900 lines.

---

## Q12 The hold point in `retriage.go`

- **RECOMMENDATION:** allow it, as a small change of its own: a nil-in-production hook, plus a package-wide "held" mode that turns every caller's missing wait into a deterministic red.
- **WHY:** the static pin proves only the helper's anchor. The design's own review measured 21 calls in 11 tests that stay green with a wait that waits for nothing. That is a real hole in the house's own law L4, and the precedent already exists (`spawnAndHandshake`). "Leave the static pin" keeps a known hole on the record for good.
- **NEXT STEP:** `add-retriage-hold-point`, one lane, zone `internal/triage/retriage.go` plus its tests.
  - `var retriageHold func(context.Context)`, nil in production, called once before the pass's first scan. Only an internal test can set it: unexported, no build tag needed.
  - `TestMain` installs a 50 ms hold when `TRIAGE_HOLD_RETRIAGE=1`. One test runs the 18 waiting tests with it set.
  - Oracle by mutation: delete any one caller's `awaitRetriage` and that test goes red 20 of 20.
  - Opus spec review, sonnet code review. Schedule it AFTER the dbtemplate fixture (Q14), because the held mode makes the package slower.
- **WHAT WOULD CHANGE MY MIND:** a planned refactor that removes the detached pass, or makes it synchronous in tests. Then the hook is wasted.

## Q13 The web red set (249 tests, 47 files)

- **RECOMMENDATION:** option (c), then (a). First a bulk quarantine, as a change of its own, so `just test` is honestly green now. Then a sweep change that fixes by cause cluster.
- **WHY:** the gates must be honest before anything else is proven by them. The checker already supports `it.fails`. And the clusters are shared causes, not 249 separate problems (F4): one stale selector helper or one Pinia setup fix clears dozens. A zone inside the archived test-strategy change is not possible.
- **NEXT STEP:**
  1. `quarantine-web-red-set`: one lane, owning all 47 spec files briefly.
     - Each red gets `it.fails` + `QUARANTINE` + a Reason (its first error line, by cluster) + Owner `fix-web-red-set`.
     - The bounds:
       - Only the enumerated 249. The list is printed in the spec.
       - No new entries under that owner.
       - The count may only fall (self-lifting on an unexpected pass is already law).
       - The owner change cannot archive while any remain.
     - Known cost, recorded: `it.fails` also passes on a NEW failure mode. That is why the bound is a dated, owned list.
     - Sonnet review.
  2. `fix-web-red-set`: clusters first, cause-first in each.
     - Lane A = attachment* + dashboards* files.
     - Lane B = report*/testRunReport*/defects* files.
     - The shared test helpers and `web/tests/setup*` belong to one owner (lane A first, then released).
     - Each test is FIXED with a mutant, DELETED with a reason (a spec of a retired feature), or re-quarantined as a PRODUCT red under its own ledger owner.
     - Sonnet review per cluster.
- **WHAT WOULD CHANGE MY MIND:** if more than ~30% turn out to be product reds rather than stale specs, the fix lanes must be routed to product zones instead, and they will collide with the UI lanes. The order with the UI lanes is then re-planned.

## Q14 The race battery's ceiling

- **RECOMMENDATION:** bound the battery's parallelism explicitly and couple it to the slot count, and put the heavy packages in a manifest with explicit ceilings that may only shrink. Then remove the ceilings structurally with a shared once-migrated DB template.
- **WHY:**
  - Six packages cut at once is oversubscription, not six slow packages (F3).
  - A per-package ceiling alone hides that.
  - `GOMAXPROCS` alone starves `t.Parallel` inside packages.
  - `-p` bounds the number of race binaries, which is the multiplier.
  - Triage is 36 min quiet even alone, so only the template (about −14 min) plus sharding it like the server package reaches 20 m.
  - Leaving `_test-full` out of the promise is right for the rig, wrong for the lane gate.
- **NEXT STEP:**
  1. `fix-race-battery-shape`: one lane, zone `justfile` plus the manifest script.
     - `RACE_P` (default chosen by measurement: try 4, 6 and 8, quiet and with the second slot held; pick the knee) passed as `go test -p`.
     - A rule `RACE_P × race_slots ≤ ncpu/2` printed at the slot take.
     - `scripts/test-heavy.txt` (package, ceiling, reason): triage 45m, auth and ingest 25m, the others as measured. Each runs in its own `go test` with its own `-timeout`. It is a list that only shrinks, owned by the template change.
     - Sonnet review.
  2. `fix-load-class-reds`, in parallel with 1: zones `internal/script/engine_test.go` and `internal/live/lease_test.go`.
     - The house shapes: a wider wall for the oracle, or a quiet precondition.
     - Sonnet review.
  3. `add-db-template-fixture`.
     - Lane 1: the helper in `internal/testutil/dbtemplate`, migrate once per test binary and copy the file per test.
     - Then lanes per package fixture (triage / auth+ingest / db+query+ops), two at a time.
     - Each package leaves `test-heavy.txt` when it fits 20 m at `RACE_P`. Shard triage's binary only if it still does not.
  4. The composite index for the seed scan: a new migration, the triage owner, its own small change, with an EXPLAIN oracle.
- **THE SATURATION PROMISE should say:** "Tier 1 is green under the rig (R1). Tier 2 and Tier 3 promise green on this box with a slot held, at `RACE_P`, alongside at most `race_slots` batteries plus any Tier-1 lanes. They make no promise under the rig."
- **WHAT WOULD CHANGE MY MIND:** if `RACE_P=4` still cuts db, query or ops quiet, they have their own fixture cost. Measure them like task 3.7 did before adding them to the template lanes.

## Q15 The search bar under -race

- **RECOMMENDATION:** assert the 100 ms product bar only in the non-race build (Tier 1, F3). Under `//go:build race` the test records its reading and never asserts.
- **WHY:** the bar is a product claim. A race build measures the detector's overhead, not the product. A widened race bar is an arbitrary number. And the current bar fails at a 10%-busy box, which makes it a flaky oracle. No product fix is owed while the non-race reading sits well under 100.
- **NEXT STEP:** fold it into `fix-load-class-reds` (zone `internal/query/fts_test.go` plus a `race_on.go`/`race_off.go` constant pair in the test package). Sonnet review. Also make the quiet-only skip visible (see ledger item 6).
- **WHAT WOULD CHANGE MY MIND:** a non-race quiet reading above ~50 ms. Then the margin is the product's problem and a product fix is owed.

## Q16 The audit-pills fixture

- **RECOMMENDATION:** neither as posed. Change the journey cell's assertion from "rung == 2" to the real law: at 390 the row does not overflow, and the chosen rung is the FIRST that fits. Keep `statusCountsRung.spec.ts` for the ladder's logic.
- **WHY:** jsdom cannot measure layout, so retiring the journey loses the only real-layout pin. Re-tuning the fixture (six digits, against the 20k batch cap) re-creates a premise the next product improvement retires again.
- **NEXT STEP:** fold it into `fix-web-red-set` lane A, or into the first UI lane that owns `audit-cells.e2e.ts`. Lift the quarantine. Mutant: force rung 0 and the cell goes red. Sonnet review.
- **WHAT WOULD CHANGE MY MIND:** if the owner wants the specific rung-2 rendering pinned as a visual decision. Then re-tune with margin.

## The slot count: two

- **RECOMMENDATION:** keep two, conditional on the `RACE_P × slots` coupling from Q14.
- **WHY:** the box runs two heavy lanes. One slot serialises every gate and doubles the master's wait. The failure today was unbounded `-p`, not the second slot.
- **WHAT WOULD CHANGE MY MIND:** if two concurrent batteries at the measured `RACE_P` still cut a non-heavy package. Then use one.

## R9b Plugin-supplied tier-0 rules

- **RECOMMENDATION (the ruling):** a plugin may PROPOSE tier-0 rules but never activate them. Activation needs a human, unless a project admin has opted that one plugin into auto-merge: "User can decide for auto merge", read as a per-project, per-plugin switch, default off.
- **THE GUARDS:**
  - A proposed rule is inactive, with provenance `proposed_by = plugin:<id>`.
  - Accepting it records the human as its author.
  - An auto-merged rule is fenced in five ways:
    1. Its priority is capped below every human-authored rule.
    2. It can never be a `replace` over a defect a human linked.
    3. The confirm gate stays.
    4. One switch disables or revokes every rule of that plugin at once.
    5. An audit row is written per auto-merge.
- **WHY:** tier-0 outranks the whole chain, so an out-of-process author without a human is the risk the customs model did not cover. Propose-then-accept fits the existing suggestion flow.
- **NEXT STEP:** `add-plugin-supplied-rules` (a `detector.rules` wire method, the proposal states, the opt-in switch). This is a FEATURE, so it queues AFTER the refactor and bugfix phase, by the standing order. Opus spec review, opus code review (a security-adjacent trust boundary), UI review for the switch.
- **WHAT WOULD CHANGE MY MIND:** if the owner wants plugins to be fully trusted (like the server's own code). Then auto-merge is the default, and only the priority cap stays.

## LINT (re-answered on the corrected facts, plus F1 and F2)

### (a) Sequencing

Make the recipe honest NOW, in the same change as a **baseline ratchet**. Do not fix the debt behind a leaking recipe: that leaves the gate dishonest for weeks.

- **The baseline mechanism:** `--new-from-rev` is out (F2).
  - Set `max-issues-per-linter: 0` and `max-same-issues: 0` in `.golangci.yml`, so the true count prints.
  - A script runs `golangci-lint run --output.json`, groups by (package directory, linter), and compares with `scripts/lint-baseline.txt`.
  - It fails on any new key or a higher count.
  - It also fails when a count fell but the file was not lowered (it stays tight).
  - Both `lint` and `_check-committed-full` call it.
- **Hard rule 9 says ratchet lists stay empty:** so the baseline is a dated debt list owned by the debt changes, like the quarantine. The last debt change cannot archive until the file is empty, and then the script and the file are deleted.
- **Only the master regenerates the baseline, and only downward, at landing.** Lanes never edit it, so it is never a shared file between lanes.
- **Also in this first change:** fix the 31 em-dash directives to `//nolint:x // reason`, and fix the config comment that teaches the broken form (F1). Expect the count to move once they parse.

### (b) The split, by linter class (risk), then by package zone. Product code before tests within each class.

| # | Change | Classes | Review tier |
|---|---|---|---|
| L1 | `fix-lint-gate` | recipe, caps off, baseline script, em-dash directives, config comment | sonnet. It changes no behaviour, and the gate's own oracle is a planted finding going red. |
| L2 | `fix-lint-mechanical` | unused (dead code), ineffassign, staticcheck (QF and style), govet, nolintlint | sonnet. For `unused`, check that nothing is reached through reflection or plugin glue. |
| L3 | `fix-lint-resources` | bodyclose, sqlclosecheck, rowserrcheck, errcheck, errorlint | sonnet by mutation. errcheck and errorlint change error paths, so each changed path needs a test or a stated reason. |
| L4 | `fix-lint-context` | contextcheck, noctx | opus spec review and **opus code review for product files** (`auth/middleware.go`, `sessions.go` touchLastUsed, `commands/watch.go` shutdown, `routes_oidc.go`, `tus.go`, `live/bridge.go`). A deliberate detach becomes `context.WithoutCancel(r.Context())` with a comment. A shutdown-path new context stays, with a scoped nolint and its reason. Sonnet for the test files. |
| L5 | `fix-lint-gosec` | gosec (G115 conversions, G304 and the rest) | opus code review on product files: each G115 is either a bounds check or a nolint that states the bound. Sonnet for tests. |

### (c) Scoped out of the gate on purpose, each a recorded ruling that amends SG-1's "no path-wide excludes"

- `noctx` and `contextcheck` in `_test.go` files. They are hygiene linters, not security linters. A test request without a ctx is harmless, and most of today's directives and test findings are exactly this (for example `it_orgs_tenancy_test.go`'s 18).
- golangci v2's `std-error-handling` exclusion preset: errcheck on `Close`, `Flush` and `Fprint*`. It is a standard and well-understood exclusion.
- Keep gosec, bodyclose, sqlclosecheck and rowserrcheck on tests: leaks in tests hide real leak signals.
- Decide gosec test excludes (G101 fixture credentials, G304 test file paths) only after the uncapped count by rule is read, and only if they dominate.

### (d) Per-package budgets: the baseline keys ARE the budgets

Each lane takes a zone of package directories and drives its keys to zero. File-disjoint zones, two at a time:

- Z1 `internal/server` product files (`routes_*`, `middleware_*`, `tus.go`).
- Z2 `internal/server` `it_*_test.go` (disjoint files from Z1).
- Z3 `cmd/testorama` + `internal/commands`.
- Z4 `internal/query` + `internal/snapshot`.
- Z5 `internal/triage` + `internal/importfmt`.
- Z6 `examples/synthetic` + `plugins/**`.
- Z7 the rest (auth, live, ops, offline, db, netguard, tui).

Classes L2 to L5 each walk the zones. Never two lanes in one zone at once, even of different classes.

**Order note:** L1 is the first of the gates' own defects (below).

---

## The ledger's order (the first ten changes)

The principle: the gates' own defects first, because every later change is proven by them. Then the owner's explicit UI order, in parallel with the gate fixes once those are honest. Then product bugs, then hygiene. At most two heavy (Go race) lanes at once. Web lanes are lighter and can pair with one Go lane.

1. **`fix-lint-gate`** (L1): the honest recipe + the baseline + the 31 broken directives. It turns the lane gate's lint leg honest on day one.
2. **`fix-race-battery-shape`** ∥ **`fix-load-class-reds`** (Q14 steps 1 and 2, plus Q15): after these the lane gate can go green on this box.
3. **`quarantine-web-red-set`** (Q13 step 1): `just test` honestly green. Web lane, so it can run alongside 2.
4. **`add-ui-page-anatomy`**: the spec, and the primitives lane (see UI below). The owner's order of today. Its spec is written while 1 to 3 run; its implementation starts once the gates are honest.
5. **`add-db-template-fixture`** (Q14 step 3): empties `test-heavy.txt` and cuts the gate time for every later lane.
6. **`fix-ui-consistency-*`** zone lanes (UI below), interleaved with **`fix-web-red-set`** (Q13 step 2). They share spec files, so each lane takes its view zone together with that zone's red specs. Fold **`fix-fullscreen-echarts`** (`TorFullscreen.vue:334`, the quarantined `attachments.e2e.ts`) into the `ui/` primitives lane.
7. **The lint debt** L2 → L3 → L4 → L5, by zone. Fill the second Go slot whenever 5 is not using it.
8. **Product correctness, one group by subsystem:**
   - the generation booking retries forever past ~72k projects;
   - the read pool reopens its connections under a burst, under the write lock;
   - the command wrapper's missing `WaitDelay` (`commands/run.go:306`);
   - a kill writes a timeout row in the kill-to-dead window;
   - a pool child's wait called twice;
   - the policy resolver degrades without a word;
   - a plugin reload misses a swapped binary.

   Two lanes: script/pool vs server/db.
9. **Gate visibility:** surface skip counts (the "ok hides a skip" entry plus the six quiet-only pins). Use `go test -json` in the tiers, plus a recipe that prints the skips per package. Without it, the Q15 bar and the quiet pins never visibly assert.
10. **Script and pid hygiene, one change:**
    - a check-only mode in `stop-recorded-pid.sh` for `_demo-serve`/`_journey-serve`;
    - the rig's KILL-path parent check;
    - the `testo.sh` stamp before the zip, and its SIGTERM narration;
    - the docs serve recipes run the generators without the lock;
    - the two server harness leaks;
    - the e2e temp dir leak.

    Then `add-retriage-hold-point` (Q12), then `add-plugin-supplied-rules` (R9b) once the bugfix phase closes.

**Close as stale. Verify each against HEAD; the master records the closing sha:**
- Every entry headed RESOLVED (lines ~85, 134, 181, 188, 202, 211, 231, 370, 477, 586): move them to an archive section.
- "The journey recipe kills a stale pid…" (~282): done by R11.
- "Eighteen journeys fail at HEAD…" (~294): superseded by task 5.7's table.
- "`TestDefectCaseRuns` can race…" (~346): done by R5 plus the static pin. Its residue is Q12.
- "The triage package outgrows the race gate's fixed ceiling…" (~431): superseded by ~918 and Q14.
- "A time oracle in the search tests with no quiet precondition" (~681): done by task 3.8. Its residue is Q15.
- "A stray test run was uploaded into the live demo…" (~709): a process note, already handled.
- Also fix the file's header: it still reads "Follow-ups ledger — CLOSED" and "New findings go into a change spec, never back into a ledger", while the ledger is in live use.

---

## UI: making "the same" reviewable

- **RECOMMENDATION:** define a written PAGE ANATOMY with three archetypes (List, Detail, Board), each built from a fixed set of `ui/` primitives, and pin it with design-system laws, so that "the same" is a checklist on screenshots, not a matter of taste.
- **THE ANATOMY** (the spec `add-ui-page-anatomy`, DESIGN.md gains a section):
  - **List** (testruns, testcases, defects, milestones): page header (title, entity count, primary action, `TorToolbarMore`), then a filter bar, then the table or row list (one row anatomy: `TorStatusLetter`/`TorStatusChip`, `TorEntityId`, title, `TorMetaLine`, `TorStatusCounts`), then `TorLoadMore`/`TorNewItemsPill`, with `TorResourceState`/`TorEmptyState`/`TorSkeleton`/`TorErrorState` for the states.
  - **Detail** (case, defect, report, compare): a detail header (back, `TorEntityId` with the full id in the title, status, a meta line, actions), then tabs or sections (`TorCollapsible`), then a side sheet (`TorSheet`) or a split (`TorSplitDivider`).
  - **Board** (dashboards, case metrics): the page header, then a widget grid with one card frame.
  - **Settings and preferences:** the Detail archetype with `TorInlineForm` sections.
- **THE NEW PRIMITIVES (F5):** `TorPageHeader`, `TorFilterBar`, `TorDetailHeader`, and one `TorListRow` (or a slot contract over the existing tables). Do not build a generic `TorPage` layout god-component.
- **THE NEW LAWS** (L21 and on, in `designSystemLaw.spec.ts`): every routed view under `web/src/views` renders exactly one `TorPageHeader` or `TorDetailHeader`; the page title's type and spacing tokens are only set inside them; filter inputs live only in `TorFilterBar`. Every law lands with its violations fixed, so the lists stay EMPTY per rule 9. Each law therefore ships with the zone lane that clears it, or is scoped to the views already migrated, with the list of the remaining views as the change's open tasks, not as a ratchet.
- **THE AUDIT:**
  - Use the fresh `.review/screens/ui-consistency-1/` sweep.
  - An **opus** UI reviewer (`lane-ui-reviewer`) builds a side-by-side matrix per archetype: the same viewport and theme, the pages in one row. It scores each anatomy slot (present, primitive used, tokens) into a table of findings with file:line.
  - Sonnet re-checks the screenshots after each fix lane.
  - Opus does the final cross-surface pass.
  - glm models for the per-lane visual verification of simple fixes only, per rule 8.
- **THE ORDER OF THE FIX LANES BY ZONE** (two in parallel, file-disjoint; zones taken from `add-design-system/zones.md`, which the change updates):
  1. **P (primitives, alone first):** `web/src/components/ui/*` new and changed primitives, `TorFullscreen` fix, STYLEGUIDE, the law file. It blocks the rest because they consume it.
  2. **A ∥ B:**
     - A = `views/TestRunsView.vue`, `CasesView.vue`, `MilestonesView.vue`, `components/runs/`, `case/`, `cases/`, `milestones/` (the List archetype).
     - B = `views/DefectsView.vue`, `components/defects/`, `detectors/` (List and Detail for defects).
  3. **C ∥ D:**
     - C = `views/Dashboard*.vue`, `CaseMetricsView.vue`, `components/dashboards/`, `analytics/` (Board).
     - D = `views/*Compare*.vue`, `CaseDetailView.vue` (Detail).
  4. **E ∥ F:**
     - E = `views/TestRunReportView.vue`, `components/report/` (alone; the largest file, and the parity skill applies, with rulings recorded where we differ from Allure).
     - F = `views/SettingsView.vue`, `PreferencesView.vue`, `StorageView.vue`, `components/settings/`, `preferences/`.
  - `components/nav/`, `entity/`, `filter/` and the app shell stay with P's owner: a lane needing a change there routes it back.
  - Each lane carries that zone's `fix-web-red-set` specs (Q13) and its journeys, so no spec file has two owners.
  - Each lane goes through: spec (one change, `fix-ui-consistency`, its tasks per zone), opus spec review, implementation, sonnet code review by mutation, opus UI review with before and after screenshots at 390/820/1440 × both themes × both roles, master lands, re-check.
- **WHAT WOULD CHANGE MY MIND:** if the sweep shows the divergence is mostly tokens (spacing, type scale) rather than structure. Then P becomes a token-law change, and the zone lanes shrink to sonnet-reviewed token swaps.

## Verification of this advice (for the orchestrator)

- LINT counts: `grep -c` over `~/.tmp-ci/ats-battery-final.log` (line 1007 holds the summary, line 2 the void directives); `grep -rn '//nolint:[a-z]* —' --include=*.go .` gives 31.
- Web red set clusters: `~/.tmp-ci/ats-w-specs-evidence/suite-after.log`, the first error lines grouped.
- Battery shape: `justfile` `_test-tier2` (no `-p`), Tier 1 "(no race)".
- Before ruling R9b, check that "the owner delegated" covers a trust-boundary decision. If unsure, carry the ruling to the owner as the recommendation, kept BLOCKED with their wording.
