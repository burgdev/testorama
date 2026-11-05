/**
 * Primary nav (openspec add-ui-refactor): Dashboard · Test runs · Test
 * cases · Defects (+ Settings below the separator). Dashboard is the
 * promoted projects overview (health + recent runs) and the app landing;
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
  /** global items are not project-scoped (Dashboard = all projects):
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
  'testrun-detail': 'testruns',
  'testrun-report': 'testruns',
  'case-detail': 'cases',
  'case-metrics': 'cases',
  ...DASH_SECTIONS,
}

export function sectionRouteOf(routeName: string): string {
  return DETAIL_SECTIONS[routeName] ?? routeName
}

/** first project-scoped section — where "open this project" lands
 *  (spec scenario; Dashboard is excluded: it is cross-project). */
export const FIRST_SECTION = 'testruns'

export const NAV_ITEMS: NavItem[] = [
  { name: 'dashboard', label: 'Dashboard', icon: 'gauge', global: true },
  { name: 'testruns', label: 'Test runs', icon: 'play' },
  { name: 'cases', label: 'Test cases', icon: 'layers' },
  { name: 'defects', label: 'Defects', icon: 'shield' },
  { name: 'dashboards', label: 'Dashboards', icon: 'projects' },
]

