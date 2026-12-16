/**
 * The route table as data — SPACE-SCOPED project paths so every view is
 * shareable by URL (openspec add-spaces-first-class, the owner ruling:
 * "spaces should be fixed in the url and each projects needs to belong
 * to a space").
 *
 * URL anatomy (openspec add-ui-nav + add-ui-refactor +
 * add-dashboard-refactoring §1.3 + add-spaces-first-class):
 *   /                             AppLanding → dashboards of the resolved
 *                                 default project (user pref → last
 *                                 project → first project → the overview)
 *   /projects                     Projects (the promoted projects overview
 *                                 — health + recent runs; NO nav item
 *                                 anymore: the breadcrumb root and the
 *                                 switcher footer keep it reachable).
 *                                 Project-scoped DEEP paths under
 *                                 /projects/{…} answer the REVERSED
 *                                 redirect below (they carry no space).
 *   /spaces/{space}               the space landing (member projects +
 *                                 aggregate health); {space} is the space
 *                                 id or the reserved "general" segment
 *                                 (the default/ungrouped space)
 *   /spaces/{space}/projects/{p}  project home → the dashboards shell
 *   /spaces/{space}/projects/{p}/dashboards   DashboardsShell: '' resolves
 *                                 the landing board (nested: manage,
 *                                 board, board/edit); ?nav=0 on a board =
 *                                 the fullscreen board (derived bare,
 *                                 §5.1), &tv=1 the TV scale,
 *                                 ?focus=<wid> the in-place widget focus
 *   …/dashboards/{id}             one board (view)
 *   …/dashboards/{id}/edit        the builder (a route, §2.1)
 *   …/dashboards/manage           the full dashboards list
 *   …/dashboards/{id}/widgets/{wid}  ONE widget, bare (§5.2: the
 *                                 same-origin embed surface; inherits the
 *                                 board's filter params, ?theme)
 *   …/testruns                    Test runs (+ /{testrunId}/report — THE
 *                                 two-panel report, the run-open target)
 *   …/testcases                   Test cases
 *   …/defects                     Defects (?tab=defects|queue|mutes)
 *   …/defects/{id}                the same shell, detail filled
 *   …/defects/{id}/compare        defect-based compare (S4) — a redirect
 *                                 into the unified compare shell
 *   /settings                     key + theme + connection
 *
 * THE SPACE SEGMENT (add-spaces-first-class): every project route lives
 * under /spaces/{space}/projects/{p}/… — including the default space
 * (the reserved "general" segment names ungrouped projects; the space
 * is ALWAYS in the URL). The segment grammar mirrors the server's URL
 * law (orgs/projecturl.go): id or slug interchangeably, "general"
 * reserved. The server 301s project-scoped paths to their space-scoped
 * canonical on reload; the SPA matches the space-scoped form DIRECTLY
 * and the c21ece6 redirect is REVERSED — a flat /projects/{p}/… path
 * redirects TO its space-scoped form (ProjectSpaceRedirect resolves
 * the project's space; the rest, query and hash ride along verbatim),
 * never away from it.
 *
 * The report's SERVER mounts live under /testruns/{id}/report…
 * (routes_reports.go — the vendored awesome viewer, its data files, and
 * artifact negotiation); the SPA's report is the space-scoped
 * …/testruns/{id}/report route above (add-report-redesign — selecting
 * a testrun opens it directly; the legacy deep-route SPA mounts
 * redirect onto it).
 *
 * meta.filterContext names the filter context (lib/filterContexts) the
 * surface runs — the component
 * never infers context from the route name.
 *
 * This module is PURE DATA (no createRouter call): tests rebuild a real
 * router (memory history) from the SAME array to resolve nav targets
 * against the router's truth — the nav-link contract test: every
 * NAV_ITEM must land on its named route, never the catch-all. Route
 * NAME ≠ URL segment (cases → /testcases), so only the router itself can
 * build honest hrefs.
 */
import type { RouteRecordRaw } from 'vue-router'

export const routes: RouteRecordRaw[] = [
  // THE LIVING STYLEGUIDE (add-design-system §4.1, S2): `/_styleguide`
  // — every ui/ primitive in every state, pure fixtures, real tokens.
  // HIDDEN BY CONTRACT (owner call 11.2): lazy chunk in the release
  // build, UNLINKED from every nav (this table is the only writer —
  // no nav item, no footer, no docs link), noindex'd by the view
  // itself, never in any sitemap. The URL carries the view's state
  // (?s=, ?sg-theme=, ?sg-scale=, ?sg-frame=) so deep links and the
  // visual suite are deterministic.
  { path: '/_styleguide', name: 'styleguide', component: () => import('@/views/StyleguideView.vue') },
  // the landing resolves ASYNC (user pref / last project / first
  // project) — a redirect record cannot fetch, so `/` mounts the tiny
  // AppLanding resolver (§1.3, the ProjectHomeRedirect pattern)
  { path: '/', name: 'landing', component: () => import('@/views/AppLanding.vue') },
  // THE PROJECTS OVERVIEW (R-U5, add-ui-page-anatomy): `/projects` IS
  // the Projects overview, a List page of the anatomy (DESIGN.md, "Page
  // anatomy"). The internal names stay (`dashboard`, DashboardView.vue):
  // they are history, not the page's name; a rename is a later
  // mechanical change, if ever.
  { path: '/projects', name: 'dashboard', component: () => import('@/views/DashboardView.vue') },
  {
    // space landing page (add-spaces 6.1, delivered by add-review-hygiene
    // task 8): member projects + aggregate health for one space — the
    // space-scoped counterpart of the projects overview, composed from
    // the projects listing (spaceId/spaceName) + newest-run fetches.
    // The segment is the space id or the reserved "general" (the
    // default/ungrouped space — the selector switches here).
    path: '/spaces/:spaceId',
    name: 'space',
    component: () => import('@/views/SpaceView.vue'),
  },
  {
    // THE REVERSED c21ece6 REDIRECT (add-spaces-first-class): flat
    // project paths (/projects/{p}/…) redirect TO their space-scoped
    // form — the space is always in the URL. A resolver component, not
    // a sync redirect: the target space is the project's OWN, resolved
    // from the visibility-scoped listing (the server 301s the same
    // paths on fresh loads; this record carries stale client-side
    // histories, old links and the journey suite's flat URLs). The
    // resolver answers every route change that lands on the flat URL while
    // it is the matched view — never once per mount
    // (fix-report-deeplink-selection-race).
    path: '/projects/:pathMatch(.*)*',
    name: 'project-space-redirect',
    component: () => import('@/views/ProjectSpaceRedirect.vue'),
  },
  {
    // project home: the default-dashboard redirect (M5) — a real landing
    // component (vue-router redirects are sync; the default check is a
    // fetch): ProjectHomeRedirect resolves the settings seam and replaces
    path: '/spaces/:spaceId/projects/:project',
    name: 'project-home',
    component: () => import('@/views/ProjectHomeRedirect.vue'),
  },
  {
    // THE DASHBOARDS SHELL (add-dashboard-refactoring §2.1, slice B): the
    // dashboards IA lives under ONE parent so the tab strip stays mounted
    // across board switches (no remount flash); the board area swaps in a
    // nested <router-view> with a 120ms opacity crossfade. Children:
    //   ''                name 'dashboards'         resolves the landing
    //                                                board (defaultId, or
    //                                                the session's
    //                                                last-viewed) and
    //                                                replace()s to :id;
    //                                                no boards → the
    //                                                template-picker
    //                                                empty state
    //   ':dashboardId'   name 'board'               view mode (the name
    //                                                is UNCHANGED: every
    //                                                existing board link
    //                                                keeps working)
    //   ':dashboardId/edit' name 'board-edit'       edit mode IS A ROUTE
    //                                                (shareable, Back
    //                                                exits, and the
    //                                                onBeforeRouteLeave
    //                                                guard owns unsaved
    //                                                drafts)
    //   'manage'         name 'dashboards-manage'   the full list (the
    //                                                old DashboardsView)
    // The parent record is deliberately UNNAMED: the name 'dashboards'
    // lives on the '' child so resolve({name:'dashboards'}) keeps
    // yielding the project's dashboards shell (FIRST_SECTION, nav,
    // switcher). The parent path carries the space segment like every
    // project route (add-spaces-first-class).
    path: '/spaces/:spaceId/projects/:project/dashboards',
    component: () => import('@/views/DashboardsShell.vue'),
    children: [
      { path: '', name: 'dashboards', component: () => import('@/views/DashboardsLanding.vue') },
      { path: 'manage', name: 'dashboards-manage', component: () => import('@/views/DashboardsManage.vue') },
      { path: ':dashboardId/edit', name: 'board-edit', component: () => import('@/views/DashboardBoardView.vue') },
      { path: ':dashboardId', name: 'board', component: () => import('@/views/DashboardBoardView.vue') },
    ],
  },
  {
    // THE SINGLE WIDGET (add-dashboard-refactoring §5.2, slice D): one
    // widget edge-to-edge — the same-origin embed surface (an iframe or
    // an internal page on this host; the session cookie authenticates,
    // every visibility/standing-filter boundary applies as the viewer —
    // §5.3, no new auth). meta.bare: App.vue serves the embed shell (no
    // sidenav/topbar). Deliberately TOP-LEVEL, not a shell child: the
    // bare surface owns its whole viewport (no tab strip). It inherits
    // the board's URL filter grammar (?v.*, ?filter, ?from/&to), the
    // refresh cadence (?refresh), ?title=0 hides the title bar, and
    // ?theme=light|dark forces the scheme.
    path: '/spaces/:spaceId/projects/:project/dashboards/:dashboardId/widgets/:wid',
    name: 'board-widget',
    component: () => import('@/components/dashboards/BoardWidgetView.vue'),
    meta: { bare: true },
  },
  {
    path: '/spaces/:spaceId/projects/:project/testcases',
    name: 'cases',
    component: () => import('@/views/CasesView.vue'),
    // fix-case-view-parity: UNCAPPED like the report: the run
    // experience's shell carries its filter INSIDE the left pane's
    // cluster (the report's law); the resizable split, not a page
    // column, is the width governor (.content.uncapped's full-height
    // frame feeds the per-pane scroll)
    meta: { filterContext: 'cases', uncapped: true },
  },
  {
    path: '/spaces/:spaceId/projects/:project/testcases/:caseId',
    name: 'case-detail',
    component: () => import('@/views/CaseDetailView.vue'),
  },
  {
    path: '/spaces/:spaceId/projects/:project/testcases/:caseId/metrics',
    name: 'case-metrics',
    component: () => import('@/views/CaseMetricsView.vue'),
  },
  {
    path: '/spaces/:spaceId/projects/:project/testruns',
    name: 'testruns',
    component: () => import('@/views/TestRunsView.vue'),
    meta: { filterContext: 'testruns' },
  },
  {
    // MILESTONES (openspec add-analytics-foundations §4): the release
    // entities list + the Unassigned bucket + Re-derive. Project-scoped
    // and shareable by URL like every section. ?tab=unassigned opens the
    // bucket directly (the page's own tabs own the view state; the
    // runs list itself filters by milestone==X through the testruns
    // route's ?filter=).
    path: '/spaces/:spaceId/projects/:project/milestones',
    name: 'milestones',
    component: () => import('@/views/MilestonesView.vue'),
  },
  {
    // THE RUN-DETAIL ROUTE IS RETIRED (add-report-ux-refinements item
    // 2.3): the report's right pane renders the OVERVIEW dashboard
    // with no #<hash> selection, so the bare run URL has no job left —
    // it redirects to the report route (query + hash preserved: old
    // links, ?show=hidden deep links and back/forward keep working).
    // The name stays registered: nothing pushes onto it anymore, but a
    // registered redirect is the honest answer for stale histories.
    path: '/spaces/:spaceId/projects/:project/testruns/:testrunId',
    name: 'testrun-detail',
    redirect: (to) => ({
      name: 'testrun-report',
      params: { spaceId: to.params.spaceId, project: to.params.project, testrunId: to.params.testrunId },
      query: to.query,
      hash: to.hash,
    }),
  },
  // THE REPORT (openspec add-report-redesign): the two-panel Allure-grade
  // surface. Selecting a testrun opens it DIRECTLY (the overview is a
  // nav destination, never an interstitial). URL law:
  // …/testruns/{id}/report/#<result-hash> — the hash is the view's own
  // selection semantic (open = push / step = replace, the measured
  // awesome law — see TestRunReportView's back law).
  // CHROME (add-report-refinements item 2): the app shell (topbar +
  // sidenav) stays ON by default; ?nav=0 renders the report BARE (own
  // viewport, no spanning app chrome) — a DERIVED bare like ?embed=1
  // (App.vue), NOT route meta: the shell decision travels in the URL,
  // shareable and per-link. With the shell on, the view's own header
  // drops its duplicate theme toggle; with nav=0 the Overview back
  // button is gone too (nothing to go "back" to without the shell).
  // UNCAPPED (item 4 hand-off): the two-pane report spans the FULL
  // content width — no max-width cap at 1920 nor 2560 (meta.uncapped;
  // the shell's .content column otherwise caps at 1440).
  {
    path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report',
    name: 'testrun-report',
    component: () => import('@/views/TestRunReportView.vue'),
    meta: { uncapped: true },
  },
  // THE COMPARE PAGE (openspec add-report-v3, C4): the run-pairing
  // composition over C3's API — ?base= (absent = the default base under
  // the history policy), ?mode=diff|dual (diff is C4's; dual is C6's),
  // #:caseId the selected pair. Uncapped like the report: the resizable
  // split, not a page column, is the width governor.
  {
    path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/compare',
    name: 'testrun-compare',
    component: () => import('@/views/TestRunCompareView.vue'),
    meta: { uncapped: true },
  },
  // open-external (add-report-redesign): a chrome-free standalone page
  // rendering ONLY one test's details — shareable for showing someone.
  {
    path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report/external/:resultId',
    name: 'report-external',
    component: () => import('@/views/ReportExternalView.vue'),
    meta: { bare: true },
  },
  // LEGACY deep-route mounts (add-report-redesign URL law): the bare
  // /testruns/{id}/report SPA route is REMOVED. The server still serves
  // the SPA shell at these paths (routes_reports.go — the awesome viewer
  // and its data stay), so the shell boots here and REDIRECTS to the
  // project-scoped report URL (ReportRedirectView resolves the project
  // from the mount's summary.json, preserving #hash and mapping the old
  // ?layout=single to the external view). Old bookmarks keep working.
  {
    path: '/testruns/:testrunId/report',
    name: 'report-legacy',
    component: () => import('@/views/ReportRedirectView.vue'),
  },
  {
    path: '/testruns/:testrunId/report/testorama',
    name: 'report-legacy-testorama',
    component: () => import('@/views/ReportRedirectView.vue'),
  },
  {
    path: '/testruns/:testrunId/report/compare-awesome-testorama',
    name: 'report-compare',
    component: () => import('@/views/ReportCompareView.vue'),
    // bare: the dev parity harness renders WITHOUT the app chrome (no
    // sidenav, no topbar — App.vue serves the embed shell; the compare
    // view carries its own header + theme toggle)
    meta: { bare: true },
  },
  // THE DIRECT COMPARE (openspec add-result-compare; add-report-v3 C7
  // front door): the front component is CompareEntryView — the legacy
  // redirect ruling (the compare spec's "the old ?left&right redirects
  // in", refined per the C5+C6 critic's F3): cross-run links
  // (?left&right&leftRun=A&rightRun=B, A≠B) redirect INTO the run-
  // pairing page (current=B, base=A, #caseId); same-run pairs
  // (?run= — matrix siblings, the two-row pick) and every other entry
  // keep CompareResultsView (base==current is refused server-side, so
  // the direct view stays the home of same-run diffing). Old bookmarks
  // keep working on every path.
  // THE UNIFIED COMPARE (openspec fix-compare-unified, opus M1+M8):
  // ONE shell, three modes — the mode is a PATH segment (it changes
  // the entity): /compare/history (the test's own attempts, M2),
  // /compare/matrix (the parameter table, M3), /compare/defect (the
  // defect's occurrences, M4 — the defect id rides ?defect=). ?base=
  // pins the base (push — Back restores it), #<rid> is the target
  // (replace), ?mode=dual the presentation, ?group= matrix's group-by.
  // The legacy ?left/?right front door (compare-results) and the
  // legacy /defects/:id/compare redirect in here. Uncapped: the
  // resizable split, not a page column, governs width.
  {
    path: '/spaces/:spaceId/projects/:project/compare/:mode',
    name: 'compare-mode',
    component: () => import('@/views/CompareModeView.vue'),
    meta: { uncapped: true },
  },
  {
    path: '/spaces/:spaceId/projects/:project/compare',
    name: 'compare-results',
    component: () => import('@/views/CompareEntryView.vue'),
  },
  {
    path: '/spaces/:spaceId/projects/:project/defects',
    name: 'defects',
    component: () => import('@/views/DefectsView.vue'),
    // FX-3 (Opus sweep M1): the registry adopts the report's frame.
    // UNCAPPED like testrun-report: the shell's .content padding and
    // 1440 cap are the ~30px canvas gutter the sweep measured; with
    // them gone the panes butt against the sidebar and the page never
    // scrolls (the report's own mechanism, meta.uncapped)
    meta: { uncapped: true },
  },
  // THE DEFECT DETAIL (openspec add-defect-view-refactoring §2.2): the
  // SAME shell component as the defects route with the detail pane
  // filled — the same resolved component means the router reuses the
  // instance, so lane state survives the push. Opening a defect PUSHES
  // (Back closes the detail); switching defects inside REPLACES (a
  // selection change — useDefectsRoute carries the URL law). Query is
  // the defects query plus occ=<resultId> (the selected occurrence)
  // and sec=<section> (the scroll target).
  //
  // FX-3 (M1): uncapped here too: opening a defect PUSHES to this
  // route, so the frame must not flip posture between the two URLs.
  {
    path: '/spaces/:spaceId/projects/:project/defects/:defectId',
    name: 'defect-detail',
    component: () => import('@/views/DefectsView.vue'),
    meta: { uncapped: true },
  },
  // THE DEFECT COMPARE (§2.2 + §4): S4's surface — RETARGETED by
  // fix-compare-unified to the unified shell: the defect mode of
  // …/compare/defect owns the surface now (the same CaseRunGroups rail
  // and the same walk law, plus Diff/Side by side and the mode switch);
  // this legacy URL stays registered as a redirect so old links and
  // histories keep working (query + hash preserved, the defect id moves
  // to ?defect=; the space segment rides along like every project
  // route — add-spaces-first-class).
  {
    path: '/spaces/:spaceId/projects/:project/defects/:defectId/compare',
    name: 'defect-compare',
    redirect: (to) => ({
      name: 'compare-mode',
      params: { spaceId: to.params.spaceId, project: to.params.project, mode: 'defect' },
      query: { ...to.query, defect: String(to.params.defectId) },
      hash: to.hash,
    }),
  },
  { path: '/settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
  // PREFERENCES (add-settings-redesign §3.1): the personal home — no
  // scope, no project in the URL; reachable from the rail's tail and
  // the More sheet in every auth state, and from the identity menu
  // when signed in (fix-micro-2026-12-04; signed-out anonymous visitors
  // get real preferences too). The optional section rides the path
  // (appearance | defaults | notifications | profile | tokens |
  // sessions | connection).
  {
    path: '/preferences/:section?',
    name: 'preferences',
    component: () => import('@/views/PreferencesView.vue'),
  },
  // storage analytics (add-storage-analytics-retention): the org-wide
  // usage view — global like settings (admin-plane read: usage:read).
  { path: '/storage', name: 'storage', component: () => import('@/views/StorageView.vue') },
  // the login door (M2): bare-route mounted (own centered panel, no
  // sidenav/topbar chrome — the shell renders the embed shell for it)
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { bare: true } },
  // bare attachment viewer (attachment batch item 4): shareable, no shell
  {
    path: '/testruns/:testrunId/attachments/:hash',
    name: 'bare-attachment',
    component: () => import('@/views/BareAttachmentView.vue'),
    meta: { bare: true },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
  },
]
