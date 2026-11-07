/**
 * Primary nav (add-dashboard-refactoring §1.1): Dashboards · Test runs ·
 * Test cases · Defects (+ Storage below the fold, Settings below the
 * separator). Projects has NO nav item (the user's call: "Drop Projects
 * from the left menu, it can be selected in the navbar. Open with
 * dashboards.") — the projects overview stays a route (`dashboard`, the
 * breadcrumb root + the switcher footer action) and the app LANDING is
 * the dashboards section (routes.ts AppLanding). Reports is NOT a
 * destination — the viewer opens from test-run surfaces. Live has no
 * nav item (the live-updating Test runs table covers it; the SSE store
 * stays).
 */
export interface NavItem {
  /** router route name */
  name: string
  label: string
  icon: string
  /** global items are not project-scoped (Storage = org-plane usage):
   *  nav hrefs build without a :project param */
  global?: boolean
}

/** detail views belong to one project: switching projects maps them to
 *  their section LIST (the stale testrunId/caseId is not the new
 *  project's). Section routes pass through unchanged. */
/** project-scoped dashboards (M5 → add-dashboard-refactoring §2.1): the
 * shell's children all map to the dashboards section — a board (view),
 * board-edit, and the manage list; switching projects from any of them
 * lands on the new project's dashboards shell (its default board) */
const DASH_SECTIONS: Record<string, string> = {
  board: 'dashboards',
  'board-edit': 'dashboards',
  'dashboards-manage': 'dashboards',
}

const DETAIL_SECTIONS: Record<string, string> = {
  // testrun-detail retired (add-report-ux-refinements 2.3): the report
  // route is the run's one surface — it maps to the section list
  'testrun-report': 'testruns',
  'testrun-compare': 'testruns',
  'case-detail': 'cases',
  'case-metrics': 'cases',
  // defect detail + defect compare (add-defect-view-refactoring §2.2):
  // both live inside the defects section — switching projects lands on
  // the new project's defect registry (the stale defectId is not the
  // new project's)
  'defect-detail': 'defects',
  'defect-compare': 'defects',
  ...DASH_SECTIONS,
}

export function sectionRouteOf(routeName: string): string {
  return DETAIL_SECTIONS[routeName] ?? routeName
}

/** first project-scoped section — where "open this project" lands
 *  (spec scenario). Dashboards per §1.1: the app opens there and the
 *  project switcher lands there (the user's "Open with dashboards"). */
export const FIRST_SECTION = 'dashboards'

export const NAV_ITEMS: NavItem[] = [
  { name: 'dashboards', label: 'Dashboards', icon: 'charts' },
  { name: 'testruns', label: 'Test runs', icon: 'play' },
  { name: 'cases', label: 'Test cases', icon: 'layers' },
  { name: 'defects', label: 'Defects', icon: 'shield' },
  // storage analytics (add-storage-analytics-retention): org-plane,
  // admin-scoped (the view degrades to a guidance state on 403)
  { name: 'storage', label: 'Storage', icon: 'database', global: true },
]

