/**
 * Primary nav (openspec add-ui-nav): TestOps-informed order with Test
 * cases first; Live has NO nav item (user decision — the live-updating
 * Test runs table covers it, the SSE store stays); Dashboards is a
 * reserved, not-yet-live slot so the order reads final.
 */
export interface NavItem {
  /** router route name; undefined for reserved slots */
  name?: string
  label: string
  icon: string
  /** reserved slot: rendered but not navigable */
  disabled?: boolean
}

/** detail views belong to one project: switching projects maps them to
 *  their section LIST (the stale testrunId/caseId is not the new
 *  project's). Section routes pass through unchanged; '' = unknown. */
const DETAIL_SECTIONS: Record<string, string> = {
  'testrun-detail': 'testruns',
  'case-detail': 'cases',
  'case-metrics': 'cases',
}

export function sectionRouteOf(routeName: string): string {
  return DETAIL_SECTIONS[routeName] ?? routeName
}

export const NAV_ITEMS: NavItem[] = [
  { name: 'cases', label: 'Test cases', icon: 'layers' },
  { name: 'testruns', label: 'Test runs', icon: 'list' },
  { name: 'defects', label: 'Defects', icon: 'shield' },
  { name: 'reports', label: 'Reports', icon: 'file' },
  { label: 'Dashboards', icon: 'gauge', disabled: true },
]
