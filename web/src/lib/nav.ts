/**
 * Primary nav (openspec add-ui-refactor, relabeled add-report-refinements
 * item 1): Projects · Dashboards · Test runs · Test cases · Defects (+
 * Settings below the separator). Projects (formerly "Dashboard") is the
 * promoted projects overview (health + recent runs) and the app landing,
 * offering cards OR list; Dashboards moved to 2nd (the user's order).
 * Reports is NOT a destination — the viewer opens from test-run surfaces
 * (report dialog + per-result pane). Test runs carries the play/run icon.
 * Live has no nav item (the live-updating Test runs table covers it; the
 * SSE store stays).
 */
export interface NavItem {
  /** router route name */
  name: string
  label: string
  icon: string
  /** global items are not project-scoped (Projects = all projects):
   *  nav hrefs build without a :project param */
  global?: boolean
}

/** detail views belong to one project: switching projects maps them to
 *  their section LIST (the stale testrunId/caseId is not the new
 *  project's). Section routes pass through unchanged. */
/** project-scoped dashboards (M5): the detail-map sends dashboard → its
 *  section list; the nav carries the section after Defects — the M5
 *  builder shipped unreachable (no nav entry): this restores reachability */
const DASH_SECTIONS: Record<string, string> = { board: 'dashboards' }

const DETAIL_SECTIONS: Record<string, string> = {
  // testrun-detail retired (add-report-ux-refinements 2.3): the report
  // route is the run's one surface — it maps to the section list
  'testrun-report': 'testruns',
  'testrun-compare': 'testruns',
  'case-detail': 'cases',
  'case-metrics': 'cases',
  ...DASH_SECTIONS,
}

export function sectionRouteOf(routeName: string): string {
  return DETAIL_SECTIONS[routeName] ?? routeName
}

/** first project-scoped section — where "open this project" lands
 *  (spec scenario; Projects is excluded: it is cross-project). */
export const FIRST_SECTION = 'testruns'

export const NAV_ITEMS: NavItem[] = [
  { name: 'dashboard', label: 'Projects', icon: 'projects', global: true },
  { name: 'dashboards', label: 'Dashboards', icon: 'charts' },
  { name: 'testruns', label: 'Test runs', icon: 'play' },
  { name: 'cases', label: 'Test cases', icon: 'layers' },
  { name: 'defects', label: 'Defects', icon: 'shield' },
  // storage analytics (add-storage-analytics-retention): org-plane,
  // admin-scoped (the view degrades to a guidance state on 403)
  { name: 'storage', label: 'Storage', icon: 'database', global: true },
]

