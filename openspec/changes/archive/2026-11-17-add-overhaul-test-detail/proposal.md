# Overhaul the report's test-detail tabs: full-height sections, the master-detail defects/attachments planes, clickable trend bars, the honest back

## Why (the owner, verbatim, 2026-11-17)

'The tabs in a test details should use the full height, no Tests shown
when Meta, Failure, Defects and Attachments is selected. Only under
Summary (rename to Tests).'

'* Meta shows Envs and Executor, full height. On the right show the
overview.'

'* Failures shows failures, on click show below all tests with this
failures, more interesting are defects, and failures we can just filter
(and use flat view) which gives the same result.' (leaning removal:
"We probably dont need failures")

'* Similar with the defects, on selection show all tests to one
defect. The defect links do not work, verify them.'

'* Attachments should only show Global Attachments, Full height on the
left, if clicked show the attachment on the right plane ..'

'In a test view under defects I want to see suggestions as well. And
similar filter than on the defect page.'

'In the test overview the trend bars should be clickable as well (same
as dashboard).'

'The back button does not work in a test run, e.g.
http://home:8670/spaces/testing/projects/avantgarde-system-integration-test/testruns/run_01M7MBMZB936GBHPXXGXEDE0QZ/report'

## Oracle facts (studied on the vendored awesome, same run
run_01M7MBMZB936GBHPXXGXEDE0QZ, live on the demo)

- **Section-per-tab is the oracle's own sidebar anatomy**: the awesome
  report's left pane carries `Results 368` · `Quality Gates 0` ·
  `Global Attachments 0` · `Global Errors 0` · `Metadata 32` — each a
  SECTION owning the pane, with the results tree living only under
  Results (the quick filters Retry/Flaky/Transition/Tags, the status
  row, Order, then the tree). Our capped 320px panel above an
  always-visible tree is the divergence; the owner's layout law
  restores the oracle's shape.
- **Metadata order**: executor first (`#318 · #318`), then the rest.
- **Global Attachments / Global Errors** are the oracle's own
  separate run-level sections (they badge their counts in the strip).
- **Trend bars as run links** (owner round 3, item 9, already the
  dashboard's law in `dashboardCharts.ts`/`WidgetRenderer.vue`): each
  x position is one run, pointer cursor, click opens that run's
  report, plus the visually-hidden anchor strip as the keyboard/AT
  path.
- **The deterministic back law** (`ui-shell` "Deterministic back
  affordances"): a back affordance navigates to a deterministic
  destination, never `router.back()`. The report's `(< back)` today
  DISABLES itself when nothing is selected (reproduced on the demo:
  the owner's URL has no hash — the entry posture — and the button is
  dead). The section-list grammar says where it must go: the project's
  runs list, flags riding along.

## Reproduced breaks (demo, 2026-11-17)

- **Back**: entering the report (no selection) renders
  `report-back-btn` disabled — clicking it does nothing (the owner's
  literal report).
- **Defect links**: the report's Defects tab links to
  `/defects/{id}`; the DefectsView's `load()` clears
  `selectedDefectId` when the defect is not among the first 30 open /
  60 closed rows of the registry feed — on registries past those
  pages (or under an active filter) the link lands on the bare
  registry with no detail (the URL says the defect, the pane shows the
  list). The small demo registry (7 rows) answers on page 1, which is
  why the unit spec never caught it; the owner's production registry
  does not.

## What Changes

1. **The tab layout law** (report view): the strip reads
   **Tests** / **Meta** / **Defects** / **Attachments**; the ACTIVE
   tab's content takes the FULL height below the strip. The filter
   cluster and the results tree render ONLY under Tests (session
   picks migrate `summary` → `tests`). The height-capped pane panel
   and its compact fold are gone; every tab body owns the pane. The
   old Summary payloads move to their honest homes: the pass-rate
   chips join the overview's totals card; the run links join Meta;
   the globals folds join Attachments (Global attachments/errors).
2. **The Meta tab**: left pane full height — **Environments**
   (env.*/environment.*, prefix-stripped), **Executor**
   (executor.*/build.*), **Other** (the rest) through the shared
   MetadataSection anatomy, plus the run's rendered links; right pane
   the run overview (the URL's #rid selection still wins — deep links
   stay honest).
3. **The Failures decision (owner leans removal — DECIDED: DROP)**:
   the failures-by-reason tab is removed. Rationale (FABLE-style, for
   the owner): the endpoint now exists and serves real groups, but
   the tab duplicates the defect registry's triage story with a worse
   drill-down (one representative result); the failures census is one
   gesture away — a **Failures quick filter** on the Tests tab
   (failed+broken as one toggle, switching the flat per-case view on)
   gives the same list grouped by case, exactly as the owner
   described. The message-suggestion lane in the tags menu keeps its
   lazy failure-groups feed (fetch on menu open, not-mounted state
   honest on route-less servers).
4. **The Defects tab (master-detail)**: left full height — the
   defects context TorFilter (status/category/testcase/testrun)
   scoped `testrun==<this run>`, this run's defects as rows, and the
   **suggestions** (the registry's merge candidates into this run's
   defects) listed under them; selecting a defect shows **all tests
   with that defect in this run** in the right pane (the defect's
   occurrences walked from the paged endpoint, joined with the loaded
   results), and clicking a test opens the report's own detail (the
   #rid push law). Each defect row keeps its open-the-defect-page
   affordance. **The defect-links fix**: the DefectsView never clears
   a defect id the URL names — a deep link beyond the registry's
   first pages stays open (URL truth beats page caps).
5. **The Attachments tab (master-detail, globals only)**: left full
   height — the run's GLOBAL attachments (+ stdout/stderr captures)
   from the detail envelope's globals section, and the Global errors
   fold; clicking an attachment shows it in the RIGHT pane preview
   (the shared AttachmentChip in expanded/pane posture — one preview
   implementation). The retired per-result attachment fan-out is
   dropped (the owner: only Global Attachments).
6. **Clickable trend bars**: the overview's Trend chart binds the
   dashboard's run-link interaction — click a bar opens that run's
   report (named route, session flags kept), with the
   visually-hidden anchor strip for keyboard/AT.
7. **The honest back**: the report's `(< back)` is never disabled —
   a selection open closes it (existing law); a tab-local selection
   (defect/attachment) closes that; otherwise it navigates
   deterministically to the project's runs list, session flags
   riding along (the backContract family).

## Capabilities

### report-surface

- The tab layout law: full-height sections, Tests-only tree, the
  Tests rename, the Failures removal + quick-filter equivalent, the
  Meta two-plane, the Attachments globals master-detail, the
  clickable trend bars.

### ui-shell

- The report back button joins the deterministic-back family.
- The Meta panel anatomy grows the Environments/Executor/Other
  sections + links (two-plane).

### triage-defects

- The run page's Defects tab becomes the master-detail with
  suggestions + the structured filter; defect deep links stay open
  beyond the registry's first pages.

## Zones

- `web/src/views/TestRunReportView.vue` (the layout law, tabs, back),
  `web/src/components/report/*` (RunOverviewView, RunGlobalsFold,
  AttachmentChip, ReportDetailBody), `web/src/views/DefectsView.vue`
  (the deep-link fix), `web/tests/*` (the report/detail/defects
  specs), docs page + zensical nav. No server changes. App.vue and
  the nav components are a sibling lane's — untouched.
