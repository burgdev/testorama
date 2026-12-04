/**
 * THE PAGE ANATOMY'S LISTS (add-ui-page-anatomy, design 3 and design 9):
 * the laws L26 to L36 (laws.ts) scan no corpus of their own. They read
 * the REACH of the views listed here and nothing else:
 *
 *   MIGRATED_VIEWS   the routed view files on the anatomy. Each entry
 *                    names its `rows`, the files that render its list
 *                    rows: L30's structural arm and L35's file prong
 *                    read them and no other law does. The list only
 *                    grows: a lane adds its views in the SAME commit
 *                    that puts them on the anatomy, and the gate's
 *                    growth check (missingSince, in scan.ts) fails when
 *                    a path leaves it.
 *   ANATOMY_EXEMPT   the deliberate non-pages (design 9), each with its
 *                    reason. The closeout counts them: since task 5
 *                    (2026-12-04) MIGRATED_VIEWS plus ANATOMY_EXEMPT is
 *                    ASSERTED to equal the set of page views, so a view
 *                    in neither list fails the gate (designSystemLaw.spec.ts).
 *   KEPT_FILES       the files inside a zone that no anatomy law reads,
 *                    each with its reason.
 *
 * The reach of a view is its own file plus every web/src/components/**
 * file its zone's block in zones.md names (ui/ excepted: the primitives
 * are the law's source), minus KEPT_FILES. reachOf (scan.ts) builds it;
 * the gate filters the corpus through it before the laws run, so a file
 * outside the reach is never scanned by that view's migration.
 *
 * The licensed sites BY FILE live here too, each with its reason: the
 * grammar is right for that one file and for no other. The fixtures
 * (designSystemLaw.fixtures.spec.ts) pin each set by name, so none grows
 * silently.
 */

/** a routed view on the anatomy: its repo-relative path and the files
 *  that render its list rows (repo-relative; empty when it renders none) */
export interface MigratedView {
  path: string
  rows: readonly string[]
}

/**
 * MIGRATED_VIEWS. Lane P's step 2 lists the one view that is on the
 * anatomy today and changes no pixel by being listed:
 * `NotFoundView.vue` renders `TorResourceState` alone (fix-one-shell D4:
 * its own grammar, which counts as a header for L26). Every other page
 * view joins here in its own lane's commit (task 1.2's letter: "P's own
 * migrated views or is empty"). `web/src/views/DashboardsLanding.vue`
 * is NOT an exemption: the zero-board landing is a page (design 9) and
 * joined this list with `rows: []` in lane C's commit (task 3.C).
 */
export const MIGRATED_VIEWS: readonly MigratedView[] = [
  // lane P, step 2: the catch-all page, TorResourceState alone
  { path: 'web/src/views/NotFoundView.vue', rows: [] },
  // lane B (add-ui-page-anatomy task 2.B): the Defects Workspace; its
  // rows render through RegistryRow inside RegistryLane (the rows file
  // L30's structural arm and L35's file prong read)
  { path: 'web/src/views/DefectsView.vue', rows: ['web/src/components/defects/RegistryLane.vue'] },
  // lane A1 (task 2.A1): the List master, Test runs, on TorPageHeader;
  // its rows: the flat virtualized table (and its two-line narrow form)
  // and the single-key grouped grid
  {
    path: 'web/src/views/TestRunsView.vue',
    rows: ['web/src/components/TestRunTable.vue', 'web/src/components/runs/TestRunGroupedList.vue'],
  },
  // lane A1b (task 2.A1b): the Milestones page on the List anatomy; its
  // one rows file is the table (the milestone rows and the nested case
  // rows of the census expand, both tier bodies). The Unassigned lane's
  // own table is not among the nine row files (design 3, row L30) and is
  // not named here
  { path: 'web/src/views/MilestonesView.vue', rows: ['web/src/components/milestones/MilestonesTable.vue'] },
  // lane C (task 3.C): the Board and the Lists of the dashboards section.
  // The two Lists name their own view file (the Projects table and cards,
  // the manage list's rows render in the view); the board and the
  // zero-board landing render no rows (the board's widgets are a grid,
  // the landing's body is the create flow)
  { path: 'web/src/views/DashboardBoardView.vue', rows: [] },
  { path: 'web/src/views/DashboardView.vue', rows: ['web/src/views/DashboardView.vue'] },
  { path: 'web/src/views/DashboardsManage.vue', rows: ['web/src/views/DashboardsManage.vue'] },
  { path: 'web/src/views/DashboardsLanding.vue', rows: [] },
  // lane A2 (task 3.A2): the Cases Workspace (its two windows, the flat
  // list and the package tree, render their rows in the view itself:
  // L30's structural arm and L35's file prong read it) and the two
  // Detail pages, which render no rows
  { path: 'web/src/views/CasesView.vue', rows: ['web/src/views/CasesView.vue'] },
  { path: 'web/src/views/CaseDetailView.vue', rows: [] },
  { path: 'web/src/views/CaseMetricsView.vue', rows: [] },
  // lane F (task 4.F): the Settings family (the page name on
  // TorPageHeader, the topic on TorPaneHeader level 2; no rows) and the two
  // Lists whose bodies render in the view (Storage's per-project table, Space's
  // member list: L30's structural arm and L35's file prong read them)
  { path: 'web/src/views/SettingsView.vue', rows: [] },
  { path: 'web/src/views/PreferencesView.vue', rows: [] },
  { path: 'web/src/views/StorageView.vue', rows: ['web/src/views/StorageView.vue'] },
  { path: 'web/src/views/SpaceView.vue', rows: ['web/src/views/SpaceView.vue'] },
  // lane D (task 4.D): the compare family, three Workspace members. The
  // run-pair page (testrun-compare) and the three compare modes
  // (compare-mode: history, matrix, defect) lead the split with the
  // TorPaneHeader (the back link, the title "Compare", the mode switch
  // as tabs, the base trigger, Swap and the presentation switch in the
  // actions); the front door renders CompareResultsView as its page
  // body (compare-results: CompareEntryView is the exempt door). None
  // renders list rows through a rows file: the compare rail is not among
  // the nine (design 3, row L30)
  { path: 'web/src/views/CompareModeView.vue', rows: [] },
  { path: 'web/src/views/TestRunCompareView.vue', rows: [] },
  { path: 'web/src/views/CompareResultsView.vue', rows: [] },
  // lane E (task 4.E): the report, a Workspace member for its pane head
  // and filter bar only (its internals keep Allure parity, design 9).
  // The tree rows render through TreeNodeRow, a kept parity internal:
  // the report is no rows file (design 3, row L30)
  { path: 'web/src/views/TestRunReportView.vue', rows: [] },
]

/**
 * ANATOMY_EXEMPT: the deliberate non-pages (design 9), each with its
 * reason. None is a product page in the anatomy's sense, so none is
 * read by the laws and none is ever a MIGRATED_VIEWS entry. The one
 * exception to "non-page" is the last entry: the report IS a product
 * page (the Workspace master the primitives were cut from) and is
 * exempt by the pixel gate's verdict, not by nature (task 5, 2026-12-04).
 */
export const ANATOMY_EXEMPT: readonly { path: string; reason: string }[] = [
  {
    path: 'web/src/views/ReportCompareView.vue',
    reason: 'report-compare, the parity lab: its own bare chrome, kept out of the anatomy (design 9)',
  },
  {
    path: 'web/src/views/LoginView.vue',
    reason: 'login, a bare card by design (the route\'s meta.bare): no page chrome to put on the anatomy (design 9)',
  },
  {
    path: 'web/src/views/StyleguideView.vue',
    reason: 'the styleguide, a dev surface: its sections are the primitives\' own fixtures, never a product page (design 9)',
  },
  {
    path: 'web/src/views/ReportExternalView.vue',
    reason: 'report-external, a bare mount (?nav=0): the report without the shell (design 9)',
  },
  {
    path: 'web/src/views/BareAttachmentView.vue',
    reason: 'bare-attachment, a bare mount (?embed=1): one attachment without the shell (design 9)',
  },
  {
    path: 'web/src/views/AppLanding.vue',
    reason: 'landing, a resolver: it replace()s onto the dashboards and renders nothing of its own (design 9)',
  },
  {
    path: 'web/src/views/ProjectHomeRedirect.vue',
    reason: 'project-home, a resolver: a redirect and nothing else (design 9)',
  },
  {
    path: 'web/src/views/ProjectSpaceRedirect.vue',
    reason: 'project-space-redirect, a resolver: a redirect and nothing else (design 9)',
  },
  {
    path: 'web/src/views/ReportRedirectView.vue',
    reason: 'report-legacy (and report-legacy-testorama), a resolver: a redirect and nothing else (design 9)',
  },
  {
    path: 'web/src/views/DashboardsShell.vue',
    reason: 'the dashboards shell, a nested router-view host: its children carry the page (design 9)',
  },
  {
    // the one routed component outside views/ (routes.ts imports it
    // from components/dashboards/): the closeout derives it from the
    // routes' imports, never from this line
    path: 'web/src/components/dashboards/BoardWidgetView.vue',
    reason: 'board-widget, the single-widget embed: a routed component outside views/, no page in the anatomy\'s sense (design 9)',
  },
  {
    path: 'web/src/views/CompareEntryView.vue',
    reason: 'compare-results, the compare front door: a URL mapping onto the shell (router.replace); the page it hosts, CompareResultsView.vue, is lane D\'s to migrate and is no exemption (design 9)',
  },
  {
    // task 5 (2026-12-04), the master's ruling on lane E's drop-out: the
    // one exempt PRODUCT page, by the pixel gate's verdict (design 11, R2)
    path: 'web/src/views/TestRunReportView.vue',
    reason: 'testrun-report, the Workspace master the primitives were cut from: lane E DROPPED OUT on its pixel gate (2026-12-04), its run id fitting no head line (58px free against 88 needed at 1440 on the parity run, 82 at 390), and the head is not redesigned in this change (the owner\'s head-room ruling is owed); the report keeps Allure parity (design 9), its three pixel-equal swaps wait on fix-report-anatomy, and no anatomy law reads it',
  },
]

/** the awesome report's own anatomy: Allure parity (AGENTS.md rule 6;
 *  allure-parity: anatomy from awesome, built from their components) */
const REPORT_PARITY_INTERNALS = [
  'TreeNodeRow',
  'StepRows',
  'ComposedResultDetail',
  'AttachmentChip',
  'ResultErrorBlock',
  'TracebackView',
  'TagLabelPopup',
  'ReportViewer',
  'ReportDetailBody',
  'StatusDonut',
  'PaneTabStrip',
  'RunSwitcher',
  'ResultsTreeSidebar',
  'RunGlobalsFold',
  'LangIcon',
  'HistoryKeyPicker',
  'DescriptionSection',
  'MetadataSection',
  'CompareSection',
] as const

/**
 * KEPT_FILES: the files inside a zone that no anatomy law reads, each
 * with its reason (design 3, and design 9's two keeps). A kept file is
 * never scanned: a planted violation in one of them passes every law.
 */
export const KEPT_FILES: readonly { path: string; reason: string }[] = [
  ...REPORT_PARITY_INTERNALS.map((name) => ({
    path: `web/src/components/report/${name}.vue`,
    reason: 'the awesome report\'s own anatomy: Allure parity internals, read by no anatomy law (AGENTS.md rule 6; design 3)',
  })),
  {
    path: 'web/src/components/report/ResultDefectsTab.vue',
    reason: 'the report\'s own tab: its tab-internal TorFilter (:349) and its .rdt-chip capitalize (:615) were lane E\'s named swaps and are never law findings (design 3); lane E dropped out and the report view is ANATOMY_EXEMPT since task 5, so no reach holds this file today',
  },
  {
    path: 'web/src/components/report/RunOverviewView.vue',
    reason: 'the report\'s overview title (.ov-title, an h2 at xl): a parity ruling the requirement scopes out (design 9), and its .ov-verdict capitalize (:436) was lane E\'s named swap (E dropped out: the report view is ANATOMY_EXEMPT since task 5, so no reach holds this file today)',
  },
  {
    path: 'web/src/components/defects/compare/CompareFilterBar.vue',
    reason: 'the ruling\'s keep: it filters pairs by transition class and is no TorFilter grammar; lane D gives it the TorPaneHeader above it and no lane edits it (design 9)',
  },
  {
    path: 'web/src/components/report/compare/PairHeader.vue',
    reason: 'the compare modes\' pair header: the pair\'s own header, not a TorPaneHeader level 2; a kept site of the right-pane law, which lane D does not touch (design 9)',
  },
  {
    // NOT in design 3's list: found by step 2's own gate (the finding
    // is the lane report's). NotFoundView's zone is S6b in zones.md
    // today, so filter/** is in its reach, and the primitive renders
    // ITSELF twice (the named-filter editor at :2460, the dialog builder
    // at :2507), which is no page's filter. The ui/ exception's own
    // reason applies: the primitives are the law's source.
    path: 'web/src/components/filter/TorFilter.vue',
    reason: 'the filter primitive, the law\'s source as ui/ is: its two nested TorFilter tags (:2460, :2507) are the primitive rendering itself in its own popover and dialog, never a page\'s filter',
  },
]

/**
 * L27's licensed site, by file (design 3, row L27; the spec's "a named
 * non-page title passes"): the single-widget focus mode's own title.
 */
export const L27_LICENSED_FILES: readonly { path: string; reason: string }[] = [
  {
    path: 'web/src/components/dashboards/DashboardRuntime.vue',
    reason: 'the single-widget focus mode\'s own title (.focus-title, a widget\'s name): the rule is right for it and it is no page\'s title',
  },
]

/**
 * L28's licensed sites, by file (design 3, row L28; design 9): the
 * dashboards edit surface's two pickers. The board's OWN filter
 * (`DashboardFilterBar.vue`) was a third, PENDING entry from lane P's
 * step 2 until lane C's step 3 (task 3.C, 2026-12-02) wrapped the
 * component's template in a TorFilterBar: the entry is gone, L28 reads
 * the file again, and the day its wrapper is removed the law fails
 * naming the file (the spec's scenario).
 */
export const L28_LICENSED_FILES: readonly { path: string; reason: string }[] = [
  {
    path: 'web/src/components/dashboards/DashboardSettingsPanel.vue',
    reason: 'the edit surface\'s picker (a settings panel\'s search on board-edit): not a page\'s filter, so no wrapper (design 9)',
  },
  {
    path: 'web/src/components/dashboards/WidgetConfigPanel.vue',
    reason: 'the edit surface\'s picker (a widget picker on board-edit): not a page\'s filter, so no wrapper (design 9)',
  },
]

/**
 * L32's licensed sites, by file (design 3, row L32): the four compare
 * label files (D's reach and NOT kept, so the license lives here and
 * not in KEPT_FILES), the two .origin-chip files and the report's view
 * file. The by-form license is the grammar's (scan.ts).
 */
export const L32_LICENSED_FILES: readonly { path: string; reason: string }[] = [
  {
    path: 'web/src/components/report/compare/AttachmentPairView.vue',
    reason: 'a compare label file: the pair anatomy\'s own uppercase rules at --tor-text-min (design 3, row L32)',
  },
  {
    path: 'web/src/components/report/compare/AttachmentsSection.vue',
    reason: 'a compare label file: the pair anatomy\'s own uppercase rules at --tor-text-min (design 3, row L32)',
  },
  {
    path: 'web/src/components/report/compare/ChangeList.vue',
    reason: 'a compare label file: the pair anatomy\'s own uppercase rules at --tor-text-min (design 3, row L32)',
  },
  {
    path: 'web/src/components/report/compare/TextCompare.vue',
    reason: 'a compare label file: the pair anatomy\'s own uppercase rules at --tor-text-min (design 3, row L32)',
  },
  {
    path: 'web/src/components/analytics/MilestoneSourcesCard.vue',
    reason: 'an origin badge (.origin-chip), not a section heading: 2xs, muted and uppercase with no caps tracking, so the form does not pass it (design 3, row L32)',
  },
  {
    path: 'web/src/components/settings/RequirementsSourcesSection.vue',
    reason: 'an origin badge (.origin-chip), not a section heading: 2xs, muted and uppercase with no caps tracking, so the form does not pass it (design 3, row L32)',
  },
  {
    path: 'web/src/views/TestRunReportView.vue',
    reason: 'the report\'s view file: its own two rules at --tor-text-min (.rp-rtests-h and the element-less .rp-defect-state), the report\'s internals (design 3, row L32); the view is ANATOMY_EXEMPT since task 5 (lane E dropped out), so the entry licenses nothing today and stands for the follow-up that migrates it',
  },
]

/**
 * L36's licensed site, by file (design 3, row L36; the re-review's
 * item 5): a non-status label. The two parity files the law names by
 * itself (TorStatusCount and ComposedResultDetail) are the grammar's,
 * in scan.ts.
 */
export const L36_LICENSED_FILES: readonly { path: string; reason: string }[] = [
  {
    path: 'web/src/components/settings/ImportPreviewDialog.vue',
    reason: 'the plane chip (.plane-chip): a plane\'s name, not a status word, and the capitalize is right for it; licensed by file as a non-status label (design 3, row L36)',
  },
]
