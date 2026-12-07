# Proposal: fix-micro-2026-12-06 (the daily micro)

## Why

The owner's ruling A13 (2026-12-03): comment, doc, citation and config
fixes queue into one daily micro-change: one spec as a list, one lane,
one review, one landing. Thirteen items were routed to this change (eleven at the spec, two after the
review) by the
ledger (`openspec/FOLLOWUPS.md`, 2026-12-06), each named there today
with the record that found it. Ten are this micro's; item 10 touches
an in-flight change's file and is a NOTE for that change (hard rule 3:
one owner per file). Every zone below was checked against the three
changes in flight at drafting (`improve-dashboards`,
`unify-defects-runs-anatomy`, `fix-dashboards-tabs-a11y`: their designs
and deltas name none of these files).

## What Changes

THE LIST. Per item: what, the record, SIZE (XS one line; S one sit; M
the master's hand), ZONE (the files it may edit). Code is cited by
symbol (A4); the how is the design's.

1. THE STALE REMEDY (`web-build` is no recipe). The not-built page
   (`serveUINotBuilt`, `internal/server/routes_ui.go`), its pin
   (`TestUIShell`'s not-built branch, `internal/server/it_ui_test.go`)
   and `requireWebBundle`'s two messages (`internal/server/
   it_analytics_test.go`) tell a reader to run `just web-build`; the
   entry is the dispatcher `just web build` (`_web-build` is private).
   All four read `just web build`. The same defect sits in nine
   comments that name the command (`cmd/testorama-srv/srv_test.go` one;
   `justfile` two; `web/web.go` two; `web/justfile` one; `web/.gitignore`
   one; `web/scripts/gen-embed.sh` two, one of them the generated
   bridge file's header): corrected with them, and the gate is one
   grep. Record: fix-server-red-set-2's design ("THE STALE REMEDY
   (NAMED, the ledger)"). SIZE S. ZONE: those eight files, strings and
   comments only.
2. THE SILENT BUILT-ONLY ASSERT. `TestReportStyleRoutingMatrix`
   (`internal/server/it_report_styles_test.go`) guards its one
   built-only assert (`#app` on the testorama style root) with
   `web.Built() &&`: unbuilt, it is dropped without a word, uncounted.
   RULED: through `skipWithoutBundle`, as its own shell-reading test.
   The matrix keeps every both-mode assert and never skips for want of
   the bundle; the `#app` assert moves into a test of its own on the
   helper's road (counted when unbuilt, naming `just web build`; never
   skipping when built: TestMain fails the binary if it does). Record:
   the same design ("Kept as they are ... Micro items: it"); its spec
   review's F2. SIZE S. ZONE: `it_report_styles_test.go`; the export
   road (`internal/server/export_test.go`, one name) if the new test
   sits in `package server_test`.
3. THE TWO OLDER SKIPS THROUGH THE HELPER. `TestUIShell`'s skip after
   the notice's asserts and `TestUIStorageDeepLink`'s skip
   (`internal/server/it_ui_test.go`) call `t.Skip` uncounted; both go
   through `skipWithoutBundle`: a counted skip by the named reason when
   unbuilt, none when built. The helper's own comment block
   (`internal/server/it_security_usercontent_test.go`) stops deferring
   them to the micro queue. `requireWebBundle` keeps its CI contract (a
   fatal under CI, where the bundle is required); its LOCAL skip stays its own, uncounted (Q1, RULED at the review: the letter; design 3, and the counts' line reads four). Record: the same
   design. SIZE S. ZONE: `it_ui_test.go`, `export_test.go`,
   `it_security_usercontent_test.go`'s comment.
4. THE MERGE WORDING, TO THE PIN'S LAW. The pin
   (`voidDefectForMergeTx`, `TestMergePinsEverySourceOccurrence`,
   `6f655c72` of 2026-11-21, the owner's words) ended re-entry: every
   occurrence the void loads PINS to the survivor outright, whatever
   the reason, and the source's shape is claimed for the survivor in
   the registry. Stale against it: `MergeDefects`' head comment
   ("re-enter the matching order", "re-enter triage instead of
   re-linking", a reason list lacking the `pattern-conflict` the code
   answers since `95bde82b`) and `DefectMergeResult`'s two json
   comments (`Detached` "re-entered triage"; `Reason`'s list), all in
   `internal/triage/defect_merge.go`; and the spec on the books, two
   requirements of `openspec/specs/web-ui-defects/spec.md` (the bulk
   MERGE verb's body; the pattern web surface's Merge bullet and its
   scenario), three phrases. The product's own copy and the API document say the stale law too: the first bullet of the list below, not this micro's. Comments and spec text only: no code path,
   no string a test asserts, no API (the field stays `detached`).
   Record: the same design ("STALE DOC (NAMED, the micro queue)") and
   the ledger's line on the json comment. SIZE S. ZONE:
   `defect_merge.go` (comments), the web-ui-defects delta.
5. THE TASKS-ORACLE WORDING. The archived
   `openspec/changes/archive/2026-12-06-fix-web-followups/tasks.md`
   reads eight web oracles as `dev test <Focus> web`: that is Go's
   `testf` with `web` for a package, and the Go package there carries
   no test (a vacuous pass). The web vitest takes no file filter
   through the devtool; each oracle reads the by-hand focused form the
   lane-worker law has (`cd web && pnpm run test <spec files>
   --maxWorkers=2`; `test` is `vitest run`), and one provenance note
   at the file's head names this micro. The Go oracle in that file is
   right and stays; no other change's files carry the wrong form
   (scanned, live and archived). Record: that lane's report ("a fold
   for the review"). SIZE S. ZONE: that one archived file, wording and
   provenance only (no reading changes).
6. THE DEVTOOL BINARY IGNORED. `just dev-build` writes `./devtool`
   into the repo root; every worktree grows one and `git status` shows
   it untracked. `.gitignore`'s "stray runtime artifacts" block gains
   `/devtool` with its reason. Record: the ledger ("a micro item
   (ignore it)"). SIZE XS. ZONE: `.gitignore`.
7. THE LIFECYCLE REQUIREMENT, SYNCED INTO THE MAIN SPEC.
   `fix-suggestion-lifecycle` (landed `6f655c72` + `4a100edc`; archived
   `53d8ec96`, 2026-11-21) ADDED "The suggestion lifecycle holds" (two
   scenarios: "Merge then rerun", "The dismiss ask"); the archive step
   left it out of `openspec/specs/web-ui-defects/spec.md`, and it is in
   no main spec (scanned). ADDED here, the archived delta's text
   verbatim. No code: its pins are on the tree
   (`TestMergePinsEverySourceOccurrence`'s last leg, a later failure of
   the source's shape; `web/tests/defectsSuggestionLifecycle.spec.ts`
   for the ask). Record: the opus re-confirmation of the three in-flight
   specs ("A LEDGER ITEM"). SIZE S. ZONE: the web-ui-defects delta.
8. P2c: THE TWO SYMMETRIC PIN GAPS. The stage toggle's re-check (O1):
   `P2b` in `web/tests/composedResultDetail.spec.ts` kills "Set up's
   guard on the unfiltered list" alone; three mutants survive it (Tear
   down's guard unfiltered; both guards as `visible*.length > 0`). The
   code is right (`hasExpandableNode` on the visible lists); the pins
   are owed, per stage: (a) an all-shared stage under "hide fixtures"
   renders no ghost, and its ghost returns with the fixtures; (b) a
   hidden expandable node beside a visible plain leaf renders the leaf
   and no ghost. Record: `_work/briefs/recheck-fix-report-stage-toggle.
   round2.md`. SIZE S. ZONE: that spec file alone (no product change).
9. THE MASK'S REGION PINNED. `StatusDonut.vue`'s reveal mask carries
   `maskUnits="userSpaceOnUse"` and the region x 0, y 0, width 100,
   height 100 (the svg box whole); no test reads those five attributes
   (a probe halving the region stays green). Pinned in
   `web/tests/statusDonut.spec.ts` beside P2 and P3, on a ring with
   slices and on the empty ring. The requirement's "complete at rest"
   names its third condition (web-ui-reports, one clause, one AND).
   Record: the donut's code review, F3. SIZE S. ZONE:
   `web/tests/statusDonut.spec.ts` (and `donutParity.spec.ts` if the
   implementer reads the source string there); the component
   untouched.
10. `scrollActiveIntoView`'S FRAME: DONE HERE, BY THE MASTER'S RULING.
    `DashboardTabs.vue` is `fix-dashboards-tabs-a11y`'s sole zone while
    that change is in flight, and the fix is logic (a coordinate
    frame), outside A13's class. The note's full text is the design's
    section 8, for that change's master: its fix round, or a one-item
    change after it lands. Record: that change's spec review R1 ("AN
        ASIDE for the micro queue"). RULED (the ledger, 2026-12-06): the tab strip
    having landed, design 8's lawful form ships in this lane with its pin
    (four legs at the unit tier, red first on the tip). SIZE S. ZONE:
    `DashboardTabs.vue` (`scrollActiveIntoView` alone), `web/tests/
    dashboardNarrowMode.spec.ts`.
11. THE STYLEGUIDE BASELINES, DIAGNOSED. (b) `TorEntityId` at 390:
    RULED a stale baseline, not a regression. The section's first row
    renders one id per `FIXTURE_IDS` entry; the `detector` kind entered
    the fixture at `1c04a93a` (2026-11-26) after all four baselines were
    written (`37f8b113`, 2026-11-22); the committed desktop baseline
    shows seven ids in that row, the 390 one seven lines; at 390 the
    section is 117 px wide and the eighth id wraps to a line of its own
    (1317 to 1341 px: the 24). OBSERVED, not only derived: an earlier
    lane's visual run (2026-12-03, the tree at `8f24edf8`) left the
    light 390 pair under `~/.tmp-ci/anat-d-base/_work/visual-artifacts/`:
    the actual 117 by 1341 against the expected 117 by 1317, the first
    row reading eight ids, and the diff's counted pixels beginning at
    the eighth line (`DET- JS7K3Y2`) and covering all below it, with
    sub-threshold noise alone above. At desktop the eighth id joins the
    row under the suite's `maxDiffPixelRatio: 0.001`, so only the 390
    pair reads red. (a) `TorEntityIdCard`: four baselines MISSING (in
    `SECTIONS` since `22bc2f92`; never a committed PNG on any ref). The
    refresh is the master's at the composed tree, once, in the quiet
    window: each of the six cells with its diff image read by eye (the
    `TorEntityId` 390 pair must show the same shape as that diff, or
    the item returns BLOCKED with it), committed in the landing; the
    lane writes no png and runs no visual gate. Record: the ledger
    (lane P, 2026-11-30; fix-web-followups' landing, 2026-12-06). SIZE
    M (six PNGs, the master's hand). ZONE: the six files under
    `web/tests/visual/__screenshots__/styleguide.vis.ts-snapshots/`
    (the master alone writes them).
12. (R, the master's committed-tree web check, 23:07) `TorGroupLevels.vue`'s doc comment
    named the token with a colon after it ("--tor-filter-quick-h: at most three"), which
    the token lint's grep reads as a component defining a `--tor-*` token: the colon
    to a comma, a comment alone (A8), folded by the master at the micro's landing.
13. (the master, 2026-12-07; the ledger's "THE LENS'S ROOT CAUSE, FOUND")
    THE SHIM'S PROPS TYPE. `web/src/shims-vue.d.ts` declares every `.vue`
    module as `DefineComponent<object, object, unknown>`: `object` has no
    index signature, so a plain TypeScript server (pi-lens's `typescript`
    server; any editor without the Vue plugin) rejects every prop on every
    mounted component in every spec (TS 2353), and the shim's own stated
    purpose (its comment: editors and linters on the plain TS server) is
    defeated by one type. vue-tsc resolves SFCs natively and never reads
    the shim for a real `.vue` file. THE FIX: the props type
    `Record<string, unknown>`, one line, with a comment clause naming why.
    `Record<string, any>` measured and REFUSED: both take the plain
    server's TS 2353 to 0; `any` hides two more of the errors that remain
    (9 against 11) but reds the web lint (`no-explicit-any` on the shim).
    THE PROOF, BEFORE to AFTER (the lane's clone; typescript 5.9.3,
    vue-tsc 3.3.14): (a) the real gate unchanged: `cd web && pnpm exec
    vue-tsc -b` exit 0 and `pnpm exec vue-tsc -p tsconfig.vitest.json
    --noEmit` exit 0, both sides; (b) the plain server, `pnpm exec tsc -p
    tsconfig.vitest.json --noEmit`: 73 errors in 15 files to 11 in 4; TS
    2353 50 in 9 spec files to 0 (`tests/dashboardChartFormSwitch.spec.ts`
    12 to 0, on lines 210 to 471); (c) the lens, `lens_diagnostics
    source=lsp paths=[web/tests/dashboardChartFormSwitch.spec.ts]`: 12
    findings to 0. A SUPPORTING MUTANT (the props type as `{ nope:
    string }`): the plain server 658 errors, TS 2353 back at 50; vue-tsc
    exit 0 on both projects: it does not read the shim. THE ELEVEN THAT
    REMAIN are the shim's next items, listed, not fixed: an SFC's named
    exports invisible to the plain server (TS 2614, six: `buildGroupTree`,
    `flattenTree`, `wholeWordCut`, `EXPAND_PAGE`, `GROUP_KEY_SEP` of
    `TestRunGroupedList.vue` in `tests/testRunsGroupedLevels.spec.ts`;
    `TorListRowSlot` of `TorListRow.vue` in `tests/ui/torListRow.spec.ts`)
    and the three implicit parameters that follow from them (TS 7006); a
    prop READ indexed (`c.props('milestone').id`, `tests/milestones.spec.ts`,
    TS 2571); a typed props object refused by the index signature
    (`props: EidProps`, `tests/ui/TorEntityId.spec.ts`, TS 2322). SIZE XS.
    ZONE: `web/src/shims-vue.d.ts`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-ui-defects`: MODIFIED "The registry bulk MERGE verb" (its body's
  "occurrences re-enter and attach" to the pin's law; the scenario is
  already right) and MODIFIED "The pattern web surface (popover,
  editor, merge, split)" (its Merge bullet and its scenario, the same
  three phrases); ADDED "The suggestion lifecycle holds" (item 7, the
  archived text verbatim).
- `web-ui-reports`: MODIFIED "The summary ring paints every verdict
  about the centre" (the mask's region as the third condition of
  "complete at rest").

No other delta: items 1, 2, 3, 5, 6, 8, 10, 11, 12 and 13 move no requirement
(the helper's law for items 2 and 3 is the landed change's design and
the code's own; the pins of 8 and 9 pin behaviour the web-ui-reports
and stage-toggle requirements already state, save the region). `api`:
none, since no API surface moves (`DefectMergeResult`'s JSON is
unchanged, its comments alone; the notice page's text is no contract).

## Impact

Go: four remedy strings, nine comments, one new test, two skips
re-routed, one exported name, one comment block (three server test
files, one triage file, the page, the justfiles' comments). Web: three
spec files gain pins; one function of one component moves (item 10); one
type of the Vue shim opens to every prop (item 13); six PNGs by the
master.
Docs: one archived tasks file's wording, two main specs through the
deltas. Config: `.gitignore`. No migration, no API, no token.

## Not in this micro (found while drafting; the master routes)

- THE MERGE COPY AND THE API DOCUMENT, AGAINST THE SAME PIN (found at
  the review; outside A13's class, and four of its files are owned in
  flight): the law item 4 writes into the comments is contradicted by
  what the product SAYS. `web/src/components/defects/MergeDefects.vue`
  five strings (the strip's "its occurrences re-enter triage as
  suggestions"; the warn paragraph's "re-enter triage as suggestions
  titled from their failure messages"; the two info toasts'
  "re-entered triage and may open new suggestions"; the success
  toast's "re-matched"), pinned at `web/tests/defectsPattern.spec.ts`
  ('may open new suggestions'); `DefectView.vue`'s fast-merge toast and
  `useRegistryBulk.ts`'s bulk toast ("N re-entered triage ... and may
  open suggestions for a human"); the consequence copy of
  `RegistryLane.vue`'s merge strip and of `SignatureTab.vue`'s
  fast-merge confirm ("or re-enter triage when no single pattern
  covers both shapes honestly"); `workflow.ts`'s
  `ClientMergeResult.reason` lacks `pattern-conflict`, which the server
  answers since `95bde82b`, so its narrowing reads a conflict merge as
  null and the toast says "the pattern now claims both shapes";
  `internal/server/openapi.go`'s `DefectMergeResult` (`detached`
  "re-entered triage (attached to the target or re-queued)"; its
  `reason` list two of the four; the golden regenerated); and two
  comments, `signature.ts` ("re-enter triage instead of re-linking") and
  `workflow.ts` (`detached` "re-entered triage"). ZONES TODAY:
  `DefectView.vue`, `useRegistryBulk.ts` and `RegistryLane.vue` are
  `unify-defects-runs-anatomy`'s PAR-D; `openapi.go` and its golden are
  `improve-dashboards`' DASH-S: those wait. The rest is named by no
  change in flight. ONE ROUTED ITEM: a copy change with its pins (the
  sonnet code and UI reviews), after the two land; the two comments may
  ride item 4 by the master's call.
- THE SPEC'S OTHER MERGE LINE AGAINST ITS OWN SCENARIO: landed with
  item 4 above (the two MODIFIED requirements); the triage row's note
  string (`"merged into ... (N occurrence(s) detached, ...)"`, a
  product string with its own readers) is left as is: the ledger's.
- THE HELPER'S LAW IN NO MAIN SPEC: "a test that reads the built
  product skips by a named reason when its binary was compiled without
  it, and never when compiled with it" lives in fix-server-red-set-2's
  design and the code's comments alone (the ci-release requirement
  covers the battery's preamble). A one-requirement `test-harness`
  sync is (7)'s twin: the next micro's, or a fold here by the master's
  call.
- THE PARITY CHANGE AND THE STYLEGUIDE CELLS: `unify-defects-runs-
  anatomy`'s PAR-P edits `TorPaneHeader.vue` and `TorSheet.vue` and
  their styleguide sections, so the `styleguide-TorPaneHeader-*` cells
  can move on its tree; its P14 lists keyViews alone. That change's
  master reads the styleguide group at its landing.
- THE 390 STYLEGUIDE FRAME (ledgered 2026-11-30): every 390 baseline is
  117 px wide behind the route's own rail; the refresh keeps them so.
  A layout ruling, not a micro's.
- THE TWO UNCOUNTED SHELL-READING SKIPS LEFT (Q1, RULED the letter):
  `requireWebBundle`'s local branch (three callers) and
  `TestWireCompressionStaticAsset`'s discovery skip
  (`internal/server/it_compression_test.go`, its reason naming a shape
  change). One `skipWithoutBundle(t)` before each, the count then
  eight: the next micro's, or a fold here by the master's call (the
  count is written in five places: design 2, the Risks, tasks 2.3, 2.6
  and 6.3).

