/**
 * Primary nav (add-dashboard-refactoring §1.1): Dashboards · Test runs ·
 * Test cases · Defects · Milestones (+ Storage below the fold, Settings
 * below the separator). Projects has NO nav item (the user's call: "Drop
 * Projects from the left menu, it can be selected in the navbar. Open with
 * dashboards.") — the projects overview stays a route (`dashboard`, the
 * breadcrumb root + the switcher footer action) and the app LANDING is
 * the dashboards section (routes.ts AppLanding). Reports is NOT a
 * destination — the viewer opens from test-run surfaces. Live has no
 * nav item (the live-updating Test runs table covers it; the SSE store
 * stays).
 *
 * Entity icons read lib/glyphs ENTITY_GLYPH (fix-defect-icon-system
 * §2b): the main menu is the canonical entity glyph set, and every
 * other surface that draws an entity reads the same map.
 */
import { ENTITY_GLYPH } from '@/lib/glyphs'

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
  // the DIRECT compare entry (ux-overhaul #4): same-run diffing is a
  // testruns surface — switching projects lands on the section LIST,
  // never on a param-less (and therefore empty) compare page
  'compare-results': 'testruns',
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
  { name: 'dashboards', label: 'Dashboards', icon: ENTITY_GLYPH.dashboards },
  { name: 'testruns', label: 'Test runs', icon: ENTITY_GLYPH.testruns },
  { name: 'cases', label: 'Test cases', icon: ENTITY_GLYPH.testcases },
  { name: 'defects', label: 'Defects', icon: ENTITY_GLYPH.defects },
  // MILESTONES joins the rail (fix-one-shell, the audit's M10): the
  // page existed with no nav entry - reachable only through Settings'
  // config. It is a project-scoped section like its siblings.
  { name: 'milestones', label: 'Milestones', icon: ENTITY_GLYPH.milestones },
  // storage analytics (add-storage-analytics-retention): org-plane,
  // admin-scoped (the view degrades to a guidance state on 403)
  { name: 'storage', label: 'Storage', icon: ENTITY_GLYPH.storage, global: true },
]

/** project-scoped section LIST routes — the project switcher's legal
 *  landing names. Detail views map here first (sectionRouteOf); any
 *  other route (the spaces overview `/spaces/:spaceId`, the projects
 *  overview, settings, storage, an unknown name) has no :project scope
 *  to swap, so the switch opens the new project at FIRST_SECTION
 *  (§1.2, ux-overhaul #4). milestones now carries its rail item
 *  (fix-one-shell); it stays in the set either way. */
export const PROJECT_SECTIONS: ReadonlySet<string> = new Set([
  ...NAV_ITEMS.flatMap((i) => (i.global ? [] : [i.name])),
  'milestones',
])

/** the crumb label for a project id: the NAME (never the raw id once
 *  the listing loads), virtual projects carrying their (view) marker,
 *  the id as the pre-load fallback. ONE implementation for the shell
 *  trail and the report/compare crumbs (ux-overhaul #7: project name,
 *  not id). */
export function projectLabel(id: string, items: { id: string; name?: string }[]): string {
  if (id.startsWith('vp_')) return `${id} (view)`
  return items.find((p) => p.id === id)?.name ?? id
}

