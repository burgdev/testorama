# Add the page anatomy: four archetypes from `ui/` primitives, scoped laws, and the lanes that bring every surface onto them

## Why

The owner's order of 2026-11-29, verbatim: "Keep finishing all open
tasks, use opus advisor if u have questions. Make sure ui looks
similiar/same for tests, defects and so on. Use screenshots. Use same
style/components where possible .." The second sentence is this
change's why. The first delegated its open questions to advice, and
the audit and the rulings below were taken under it: the opus UX
auditor's parity matrix (`openspec/advice/2026-11-29-ux-audit.md`), the
design consultant's six rulings and the lane order
(`openspec/advice/2026-11-29-ux-rulings.md`, written by the GLM fallback
standing in while the opus weekly quota was out; confirmed on the record
by the opus spec review of 2026-11-29, which read the six rulings and
confirmed them, ruling 3 in direction with its item 1 folded here), and
the opus advisor's frame
(`openspec/advice/2026-11-29-open-questions.md`, its section "UI: making
'the same' reviewable").

What the sweep shows. The run `ui-consistency-1` shot every route,
both themes, the widths 390, 820 and 1440, both roles, every popover,
the states and the focus cells, and the cross-surface sheets put pages
of one kind in one row. The audit's headline: **the tokens already
match; the structure drifts.** The page-title rule
(`font-size: var(--tor-text-xl); font-weight: 600; letter-spacing:
var(--tor-tracking-tight)`) is the same in ten hand copies
(`TestRunsView.vue:1332`, `MilestonesView.vue:355`,
`SettingsView.vue:786`, `DashboardView.vue:753`,
`DashboardsManage.vue:384`, `CaseDetailView.vue:861`,
`StorageView.vue:373`, `DashboardBoardView.vue:712`,
`PreferencesView.vue:207`, `SpaceView.vue:291`; an eleventh,
`DashboardsLanding.vue:160`'s `.empty-title`, the third review found:
the zero-board landing's page title), and the split-pane
titles all read `--tor-text-md`/600 under a ruling already made
(fix-one-shell D3). What differs is placement, slot order and
duplicates: the filter lives in the app top bar on Test runs and in
the pane everywhere else (D1); Defects stacks two search fields and
wears a third quick-row shape (D3); the Test runs and Milestones
tables scroll sideways and clip their columns at 390 where Test cases
shows two-line rows (D4); four row anatomies read side by side (D5);
the Cases right pane repeats the page title at a size larger than the
h1 (D2); the board's title sits under its tabs and filter with three
menus (D8). Four archetypes, not three: List, Workspace, Detail,
Board, with Settings as a form of Detail.

The owner's "same style/components where possible" is the slots: the
header per level, the filter bar, the row, the count line, the states.
The two layouts stay, because they encode the house's navigation law
(section 7.1 of the design system: a Test runs row navigates to
another entity's home, its report; a Cases, Defects or report row
selects inside the page) and the owner ruled the split for cases on
21 Nov. This change names the archetypes, cuts six primitives for the
slots, pins them with laws scoped to the views already migrated, and
walks every surface onto them lane by lane, each lane proven by
screenshots.

## What changes

The six rulings (each under the owner's delegation; the records
`2026-11-29-ux-rulings.md`, sections 1 to 6):

1. **R-U1, four archetypes (ruling 1).** List, Workspace, Detail and
   Board, plus the Settings family. Test runs, Milestones, Projects,
   Dashboards-manage, the dashboards landing when a project has no
   board, Storage and Space are Lists. The report, Cases,
   Defects and every compare mode are Workspaces whose page h1 is a
   `TorPaneHeader` level 1, whose right pane title, in the
   list-selection panes (Cases, Defects), never exceeds the h1 or
   repeats its title or count (the report's overview title and the
   compare modes' pair header are kept sites: design 9), and whose
   right pane is a `TorSheet` below 1024, never stacked. Members of one
   archetype use
   the same header, filter-bar, row-slot and count primitives; each
   surface's row order stays its recorded ruling (the defect row's
   id-first order is the owner's, `RegistryRow.vue` "OWNER RULING 2").
2. **R-U2, the filter's home (ruling 2).** Every filter renders inside
   its surface's `TorFilterBar`; the app top bar renders no `TorFilter`;
   `meta.filterable` is retired. The removal and the Test runs
   `TorFilterBar` mount land in ONE commit (lane P), so no commit shows
   two filters or none.
3. **R-U3, one filter for Defects (ruling 3, with the opus review of
   record's item 1).** One `TorFilter` (words and structured tokens)
   in the Defects `TorFilterBar`. The defect filter grammar accepts
   free words as `title~=` terms with today's `?q=` behaviour (the
   same predicate per dialect, `title LIKE '%word%'`): a `title` text
   field in `defectFields` (`internal/query/fields.go`, a new `kText`
   kind compiled in `internal/query/compile.go`: `~=`, one term, never
   `ILIKE`) plus a `rawGrammar` on the host, the report's own hook
   (each bare word its own term, joined with `and`). The text-mode bar
   is removed, and Defects joins the one-filter law in the same lane.
   ONE BAR KEEPS BOTH, as the owner asked on 2026-11-16: "We need
   both, search and filter, e.g. only defects from one test run"
   (`openspec/changes/archive/2026-11-16-fix-defects-surfaces/proposal.md`).
   The words are the search: they narrow the defect titles on the
   server AND still run, on the client, over the suggestion and the
   mute rows while every term of the filter is a `title~=` term, a bare
   word's mapping or a typed one (a suggestion by
   its message, trace and case; a mute by its case and reason:
   `rowSearchText`, `registryRows.ts:302`), so a word never empties
   the registry of suggestions and mutes. The tokens are the filter: a
   term on another field (status, category, test case, test run)
   removes
   those two kinds, as today, because they are not defects and cannot
   match the grammar. Folding the words into the filter without that
   pass would have hidden every suggestion and mute as soon as a word
   was typed (`DefectsView.vue:295` to `:297` today), and confirmation
   3 would have been false.
4. **R-U4, the status word's case (ruling 4).** The word follows its
   anatomy: a counts row or stats label (`TorStatusCounts`,
   `TorStatusCount`) and the report's result-status line use Allure's
   capitalized word; every other chip, label or row, including the
   report overview's verdict pill and the compare views' status chips,
   uses the lowercase word from the one status palette, owned by
   `TorStatusChip`. A quick filter is a button label, sentence case
   ("Flaky", "Muted"), not a status word. A status is capitalized
   only at the two named parity sites, enforced as a law.
5. **R-U5, the route name (ruling 5).** `dashboard` and
   `DashboardView.vue` stay, listed under "not changing" as internal
   names; a comment at `routes.ts:92` states the route is the Projects
   overview. The rename is a later mechanical change, if ever.
6. **R-U6, the 390 form of tables (ruling 6).** Below 1024 the body of
   a List renders as `TorListRow` two-line rows (status, title and
   meta on the first line; counts and chips on the second; hairline
   separators; no horizontal scroll). A table with a pinned identity
   column never renders below 1024; `useStickyColumns` and the edge
   fade are removed if no table keeps them. From 1024 the
   `testruns_view` preference chooses table or cards as today. The
   line is 1023 (L8 allows 640 and 1023 only), not the audit's 820.

The six primitives (zone P, T2 under `web/src/components/ui/`), each
with its `/_styleguide` section and its chapter (L9):
`TorPageHeader`, `TorPaneHeader`, `TorDetailHeader`, `TorFilterBar`,
`TorListRow`, `TorSection`. Their contracts are design 2; `TorPaneHeader`
level 1 is two rows (the top row, then the h1 row: design 2);
`TorListRow` is a slot container with no fixed order and no fixed line
form (the host assigns the slots to its lines), and below 1024 a List
table's body becomes its two-line form (a virtualized table keeps its
window: design 2).

The laws, **L26 to L36** in `web/tests/designLaw/laws.ts` (the records
number them L21 to L31; L21 to L25 are taken by the muted-on-fill law,
the text-opacity ban, the var() hex-fallback ban and the two icon laws,
so they take the next free ids, the precedent `laws.ts` records for
L24 and L25): one header per migrated routed view; no hand page-title
rule outside `ui/`; a `TorFilter` sits inside `TorFilterBar`; at most
one `TorFilter` per bar; list rows are `TorListRow`; a
`TorDetailHeader` passes its entity id; section headings are
`TorSection`; at most one `TorToolbarMore` per header; the count line
comes from the header's `count` prop; one `TorEmptyState` per pane and
no prose empty paragraphs; the status word's case (L36, the addition
the rulings asked for). Every one is keyed to a `MIGRATED_VIEWS` list
that only grows: the violator lists stay EMPTY (AGENTS.md rule 9), a
migrated view that violates fails with no list to land on, and the
closeout asserts the list plus the exemption list equals every page
view (every `web/src/views/*.vue` file and every routed component
outside `views/`, derived from `routes.ts`; the deliberate non-pages
are a closed, reasoned exemption list). The laws are registered as
`ANATOMY_LAW_IDS` beside `LAW_IDS`, so the shrink-only ratchet loop
never iterates them and SEED writes nothing for them; a separate block
scans the reach (the migrated views' files and their zone's components,
minus the kept parity files, `KEPT_FILES`) and asserts zero violations
and zero waivers; the list's growth is checked against the branch the
lanes land on (`@{u}` when set, else
`origin/design-testorama-allure-architecture`; `origin/main` sits at the
Initial commit) by a pure, unit-tested comparison (design 3).

The lane order (the rulings' R1): **P alone first** (the primitives,
their twelve styleguide files, the laws, D1 atomically, the zone map
with the script's `--wave` check, the fold of `fix-fullscreen-echarts`);
**then A1 beside A1b beside B** (A1 Test runs: its view, its
virtualized table and card; A1b Milestones: its view and table; B
Defects, which begins with the Go `title` field); **then A2 beside C**
(A2 Cases and the Detail master; C the Board, the Projects list,
Dashboards-manage, the dashboards landing with no board,
`MetricHistoryPanel`); **then D beside F beside E**
(D the compare modes; F the Settings family's headers and Storage's and
Space's bodies; E thin and gated on pixel equality, or it drops out); **then the cross-surface pass** by opus over the regenerated
sheets, the closeout gate. No two open lanes share a file; the master
lands by strict pathspec.

The zone map corrections (design 6): A split by archetype (A1, A2),
and A1 split again into Test runs (A1) and Milestones (A1b), eight
lanes beside P; `CaseDetailView.vue` and `CaseMetricsView.vue` move to A2 so all
`Case*.vue` sit in one zone; `components/report/compare/**` is carved
out to D; `ResultDefectLinks.vue` is B's and shared (A2 and E route
requests to B); `components/TestRunTable.vue` and `TestRunCard.vue`
at the root of `components/` are A1's; `MetricHistoryPanel.vue` is
C's; the Projects list (`DashboardView.vue`) and `DashboardsManage.vue`
are C's against the List anatomy; `StorageView.vue` is F's (zones.md
put it in the dashboards bucket) and `SpaceView.vue` with it for D9;
the shell views nobody owned are P's. `zones.md` is updated in P.

The copy rulings (design 5): UI copy writes "test run(s)" and "test
case(s)" in two words, sentence case (`testrun` and `testcase` stay
the code and URL vocabulary); the count line reads the total first
then the breakdown ("4 defects · 2 open · 2 suggested"); "Show hidden"
and "Show archived" in sentence case as one toggle shape; "Group by:
None"; quick filters as button labels in sentence case, with the
report's words where the concept is shared; the back link reads "‹
<Parent page name>" (the plural for an entity list); one "⋮" through
`TorToolbarMore`; the compare title "Compare" with the mode as a tab;
the five em dashes (the audit's three: `CaseDetailView`'s note, the
Storage subtitle, the Preferences topic sentence; and the two
`StorageView` sites the spec review found, the refresh error template
and the as-of stamp's `title`) become a colon or a full stop.

The cuts and the keeps (the rulings' R1): **cut** D11's save model
(explicit Save against autosave is product behaviour: deferred with
the consultant's words; the owner has not ruled; it returns BLOCKED
for the owner's wording), the Settings row-grammar re-skin (F does the
headers, the row-group headings' swap and Storage's and Space's
bodies: the h1 is the page name, a level-2 header per topic,
`TorSection` per sub-section), and D10's `CompareFilterBar` (it filters pairs by transition, not a `TorFilter`
grammar; D does the `TorPaneHeader` only); **keep** D9 for Milestones,
Storage and Space; **add** the Workspace narrow-tier law for Defects
(B), the status-word law (P), and the final opus cross-surface pass
as the closeout gate rather than a lane.

**Not changing:** the layouts (Test runs stays a full-page List; Cases
and Defects keep the split); the route name `dashboard` and the file
`DashboardView.vue`; the report's internals (the tree rows, the status
letters, `.tor-type-v1`, `ComposedResultDetail`) under Allure parity
(AGENTS.md rule 6; the allure-parity skill); the save model of
Settings against Preferences; the `CompareFilterBar`; the deliberately
not unified surfaces (`report-compare`, `login`, `not-found`'s
`TorResourceState` grammar, the styleguide, the bare mounts `?nav=0`
and `?embed=1`, the landing and project-home redirects); R9b (plugin
supplied tier-0 rules), which stays BLOCKED for the owner.

## Capabilities

### New capabilities

None.

### Modified capabilities

- `design-system`: ADDED. The anatomy (four archetypes and the
  Settings family, the Workspace laws, the 1023 line), the six
  primitives' contracts, the scoped laws L26 to L36 with
  `MIGRATED_VIEWS`, the filter's home, the copy rulings, the route
  name, the deliberately not unified surfaces, and the docs the
  change ships (DESIGN.md's "Page anatomy" section, the chapters).
- `web-ui-shell`: MODIFIED. "Filterable test run list" (the filter
  renders in the page's `TorFilterBar`; the top bar renders none;
  `meta.filterable` retired); "Cards and tables" (the preference
  applies from 1024 up); "Scrolling tables show the edge that holds
  more" (the fade law holds from 1024 up; below 1024 no List table
  scrolls); "Design-system law gate with ratchet" (the scoped laws
  beside the ratchet loop, the list that only grows against the merge
  base, the closeout that asserts it).
- `web-ui-defects`: MODIFIED. "The defects registry filters
  structurally" (one `TorFilter`; free words as `title~=`; the
  text-mode bar removed); "Registry polish (the Opus sweep's M10 +
  m1-m11 wave)" (its m10 one-column scroll item and scenario become
  the sheet law: below 1024 a fresh selection opens the detail as a
  `TorSheet`).
- `api-query`: ADDED. "The defect filter accepts a title text field"
  (the wire contract of R-U3's server half).
- `web-ui-compare`: MODIFIED. "The unified compare shell" (row 1 is a
  `TorPaneHeader` level 1: the back slot, the title "Compare", the
  mode switch as tabs, the base trigger, Swap and the presentation
  switch in the actions slot; row 2 stays the `CompareFilterBar`).
- `web-ui-dashboards`: MODIFIED. "The board view's edit surface
  (ux-overhaul lane C)" (the filter bar sits under the header; one
  `TorToolbarMore` merges the title-row menu into the active tab's;
  "n widgets · updated" moves into the header's count/meta).
- `web-ui-settings`: ADDED. "Settings and Preferences name the page in
  the h1" (the h1 is the page name on both; each topic is a level-2
  header with `TorSection` sub-sections; the save model is out of
  scope: deferred with the consultant's words, the owner has not
  ruled).

## The evidence

The run `ui-consistency-1` (2026-11-29, 08:42 to 09:16 UTC, base
`http://127.0.0.1:8670`, the live demo, gitignored under `.review/`
by the evidence law):

- Cells: `.review/screens/ui-consistency-1/`, **860 cells, 0 errored**,
  814 PNGs on disk: base 336, styleguide 162, open 274, state 20,
  role 42, focus 24, hover 2. 89 routes. The widths 390 (316 cells),
  820 (274), 1440 (270). Both themes, 430 and 430. Roles: admin 498,
  non-admin(user) 42 (the role phase), the rest role-free. The
  manifest: `.review/screens/ui-consistency-1/manifest.json`; the
  sweep's own findings: `FINDINGS.md` beside it.
- The manifest's measurements: `minFontPx` 12 in 616 cells, 11 in
  152 (all inside `.tor-type-v1`, the report's scale, which Cases and
  Defects carry too: report 58, defects 32, cases 18, report-detail 18,
  report-bare 12, compare 6, defect-detail 6, toast-undo 2; two of
  the 11px examples are CONTENT, the case row's meta line
  `span.crow-meta` and the defect id chip `span.idc`, both on
  `--tor-text-2xs` where DESIGN.md's floor keeps content at
  `--tor-text-min`: a pre-existing finding outside the fourteen drifts,
  ledgered by the master, and closed where the rows land on
  `TorListRow`, whose meta and id slots read the floor; the lanes'
  check is "no cell below its before reading"), 13 in 80, 14 in 10,
  13.3333 in 2.
  `scrollGate` 858 pass, 2 fail (`open-quick-transition-light-390`
  and `-dark-390`: the report's quick-transition popover at 390,
  scrollWidth 418 over viewport 390; a finding in `FINDINGS.md`, for
  the report's owner, not this change's). `smallInteractive` boxes at
  the coarse pointer (the 44px floor) are listed per cell at 390 (852
  cells carry a list); the lanes' check is "no new box against the
  before cell". axe: 14 cells with contrast violations, 58 axe-skipped
  (the state and role cells; a skip is data, never a clean result).
- The sweep's own completeness check FAILED, a harness gap ledgered
  and not a surface defect: 121 triggers in the inventory, 53
  captured, 41 skipped with reasons, 31 failures (71 trigger keys
  never opened; the audit's reading: 13 in the styleguide's sections,
  5 in the top bar's own dialogs).
- The cross-surface sheets: `.review/sheets-ui-consistency-1/`, 78
  files, 13 groups (list-1 to list-4, detail-1 to detail-3, board-1
  and board-2, settings-1 and settings-2, shell-1 and shell-2), each
  at light and dark and 390, 820, 1440, pages of one kind in one row,
  built by `_work/ui-sheets.mjs` (uncommitted; task 1 carries it into
  `scripts/` so every lane's clone regenerates the sheets). The
  native cells the records cite by name:
  `base-cases-light-1440.png`, `base-testruns-light-390.png`,
  `base-testruns-light-820.png`, `base-milestones-light-390.png`,
  `state-registry-empty-empty-light-390.png`,
  `open-quick-transition-light-390.png`.
- The one gap in its reading: the auditor read the LIGHT sheets at
  1440 and 390 only; the dark sheets and the 820 cells were written
  after its pass. The consultant read them (`list-1-dark-1440`,
  `list-2-dark-1440`, `list-1-light-820`, the native cells for cases,
  testruns at 390 and 820, milestones at 390, board, report) and found
  the same placement and type as light, so P stays a primitives change
  and not a token change (rulings, R1). Recorded there; PAID on the
  record: the opus spec review of 2026-11-29 read the dark sheets and
  the 820 cells (`list-1-dark-1440`, `board-1-dark-390` and
  `settings-1-dark-820` among them) and found the same placement and
  type as light: no token drift, and P stays a primitives change.

Every lane shoots its after from a filtered sweep in its own clone
(design 7), light and dark, 390, 820 and 1440, both roles, and
regenerates the sheets for its routes; the closeout regenerates all
thirteen groups from the committed tree.

## Open questions for the owner

NONE left open by this spec: the six the audit put were ruled under
the delegation ("use opus advisor if u have questions"). Put to the
owner as a confirmation, not a blocker, in the consultant's sentences:

1. "Test runs stays a full-page list because opening a run opens its
   report; Test cases and Defects keep the split you ordered on 21
   Nov; all of them will share one header, filter bar, row grammar
   and count line."
2. "Test runs' filter moves from the app's top bar into the page, like
   Test cases and Defects; the top bar goes back to one row on
   phones."
3. "Defects get one search-and-filter bar like the others, so you still
   have both search and filter, as you asked on 16 Nov; free words match
   defect titles as before and still find suggestions and mutes by
   message and test case."
4. "The counters keep Allure's 'Failed 4'; our own chips read 'failed'
   everywhere, including both title chips of the report."
5. "The Projects page's internal route name is `dashboard` for
   history's sake and invisible to users; I would rename it in a later
   cleanup, not in this change."
6. "On screens under 1024 wide, the Test runs and Milestones tables
   become the same two-line rows Test cases uses; your Table/Cards
   choice keeps applying on wider screens."

R9b (plugin-supplied tier-0 rules) is not this change's: it stays
BLOCKED for the owner with the advisor's recommendation, in the
open-questions record.

## Impact

- Files by zone (design 6 has the map with every file): P
  `web/src/components/ui/{TorPageHeader,TorPaneHeader,TorDetailHeader,TorFilterBar,TorListRow,TorSection}.vue`,
  `web/src/views/styleguide/sections/<Name>.vue` (six),
  `web/styleguide/<Name>.md` (six), `web/STYLEGUIDE.md`,
  `web/src/views/StyleguideView.vue` (only if the section list needs
  it; the glob collects), `web/tests/designLaw/{laws,scan}.ts`,
  `web/tests/designLaw/migratedViews.ts` (new),
  `web/tests/designSystemLaw.spec.ts`,
  `web/tests/designSystemLaw.fixtures.spec.ts`, `web/tests/ui/**` (the
  primitives' component tests, plus `web/tests/ui/torStatusChip.spec.ts`,
  new: L36's one test), `web/src/lib/plural.ts` (new: `pluralize`), root
  `DESIGN.md`, `web/src/App.vue`,
  `web/src/router/routes.ts` (the comment; `meta.filterable` retired),
  `web/src/views/TestRunsView.vue` (the one mount, in P's commit
  only), `web/src/components/ui/TorFullscreen.vue`,
  `openspec/changes/archive/2026-11-24-add-design-system/zones.md`,
  `scripts/check-design-zones.sh` (the `--wave` mode),
  `scripts/ui-sheets.mjs` and `justfile` (the sheets recipe);
  A1 `web/src/views/TestRunsView.vue`,
  `web/src/components/{TestRunTable,TestRunCard}.vue`,
  `web/src/components/runs/**`,
  `web/src/composables/useStickyColumns.ts` (removed: only
  `TestRunTable.vue` reads it); A1b `web/src/views/MilestonesView.vue`,
  `web/src/components/milestones/**`;
  B `web/src/views/DefectsView.vue`, `web/src/components/defects/**`,
  `web/src/composables/{useDefectsRoute,useRegistryBulk}.ts`, and the
  Go sub-zone `internal/query/fields.go`, `internal/query/compile.go`,
  `internal/triage/defects.go`, with the tests by name
  `internal/query/defects_test.go` and `internal/triage/defects_test.go`;
  A2 `web/src/views/{CasesView,CaseDetailView,CaseMetricsView}.vue`,
  `web/src/components/case/**`, `web/src/components/cases/**`; C
  `web/src/views/{DashboardView,DashboardBoardView,DashboardsManage,DashboardsLanding}.vue`,
  `web/src/components/dashboards/**`, `web/src/components/analytics/**`,
  `web/src/components/MetricHistoryPanel.vue`; D
  `web/src/views/{CompareModeView,CompareEntryView,TestRunCompareView,CompareResultsView}.vue`,
  `web/src/components/report/compare/**`; F
  `web/src/views/{SettingsView,PreferencesView,StorageView,SpaceView}.vue`
  and `web/src/components/{settings,preferences}/**` (the headers, the
  row-group headings' swap, the Storage and Space bodies); E
  `web/src/views/TestRunReportView.vue`, `web/src/components/report/**`
  minus `compare/**`.
- The web gates, every lane: `just _web-test` (the token lint, the
  vocabulary gate, the quarantine gate, `vue-tsc -b`, vitest, eslint),
  the vitest slice for the zone, `designSystemLaw.spec.ts` with its
  fixtures (a planted violation in a scratch copy must fail red, first),
  `just check-design-zones`, the zone's journeys, and the visual suite.
- The visual baselines under `web/tests/visual/__screenshots__/` never
  refresh automatically: a lane whose change moves pixels on purpose
  runs `just visual` first and keeps the diff images
  (`_work/visual-artifacts/`) in its report, then `just visual update`,
  and the refreshed baselines land by pathspec with that evidence. The
  six key views (runs, cases, defects, report, board, projects
  overview; both themes) change on purpose as their lanes land; the
  styleguide suite gains the six primitives' sections (twenty-four
  baselines: six sections, both themes, desktop and 390).
- Docs: root `DESIGN.md` gains the "Page anatomy" section (the
  anatomy text, design 1); `web/STYLEGUIDE.md` gains six rows in the
  primitives table, the anatomy among the patterns, and the laws in
  its gate paragraph (L26 to L36); six chapters under
  `web/styleguide/`. The docs site does not render DESIGN.md (checked:
  it is only named in `developers/frontend-audit.md`), so no docs-site
  page is owed.
- Dependencies: the lanes start after `quarantine-web-red-set` has
  landed (each UI lane carries its zone's red specs, so no spec file
  has two owners); P waits for nothing else; B's Go sub-zone runs
  under the two-heavy-lane rule of the ledger.

## Follow-ups

- `fix-web-red-set`: each UI lane carries its zone's red specs (by
  cluster, cause-first, with a mutant per fix) once
  `quarantine-web-red-set` has landed; the quarantine's owner cannot
  archive while one remains.
- The route rename (`dashboard` to `projects`): a later mechanical
  change, if ever (17 source files and 13 test files, no pixel
  change).
- The save model of Settings against Preferences (explicit Save
  against autosave): deferred, product behaviour, the owner's call; the
  owner has NOT ruled (no words of the owner's exist on it in
  PRODUCT.md, the archives or the three advice records); carried with
  the consultant's words (design 10), and it returns BLOCKED for the
  owner's wording.
