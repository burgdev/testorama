/**
 * The browser title of every route (openspec add-page-titles): the page's
 * own name, then the project on a project-scoped route, then
 * "Testorama", joined by " · " (the page first: a narrow tab shows only
 * the first words).
 *
 * PURE: the table and `pageTitle`. The names come in through
 * `TitleNames`; composables/usePageTitle binds them to the stores and is
 * the one writer of document.title. Before a name is there, and when its
 * load fails, a citable entity reads as its short id (entityId's law) or
 * the registry's noun, never as a full id; a project is named by its
 * listed name or left out.
 */
import { ENTITY, isEntityId, shortId, type EntityKind } from '@/lib/entityId'
import { reportHashRid } from '@/lib/reportHash'
import { GENERAL_SPACE, GENERAL_SPACE_LABEL } from '@/lib/spaceNav'

const PRODUCT = 'Testorama'
const SEPARATOR = ' · '

/** the parts of the current route the titles read */
export interface TitleRoute {
  name?: unknown
  params?: Record<string, string | string[]>
  hash?: string
}

/** the loaded names, each by the id its address carries; undefined or ''
 *  = not loaded */
export interface TitleNames {
  /** a name only a view has, by id (Settings and Preferences: the open
   *  section, under the route's name) */
  named: (id: string) => string | undefined
  run: (id: string) => { title?: string; externalRef?: string } | undefined
  project: (id: string) => string | undefined
  /** a space by its URL segment (id or slug), the general one aside */
  space: (segment: string) => string | undefined
  board: (project: string, board: string) => string | undefined
  widget: (project: string, board: string, widget: string) => string | undefined
}

interface Page {
  param: (key: string) => string
  hash: string
  names: TitleNames
}

interface TitleEntry {
  /** the page's own part, or parts */
  page: (p: Page) => string | string[]
  /** the project's segment stands before the product name */
  project?: true
}

const cited = (kind: EntityKind, id: string): string => (isEntityId(kind, id) ? shortId(kind, id) : ENTITY[kind].noun)

const run = (p: Page): string => {
  const id = p.param('testrunId')
  const loaded = p.names.run(id)
  return loaded?.title || loaded?.externalRef || cited('run', id)
}
const test = (p: Page, id: string): string[] => [p.names.named(id) || cited('result', id), run(p)]
const testCase = (p: Page): string => p.names.named(p.param('caseId')) || cited('case', p.param('caseId'))
const board = (p: Page): string => p.names.board(p.param('project'), p.param('dashboardId')) || 'Dashboard'
const section = (p: Page, key: string, page: string): string[] => [p.names.named(key) || '', page]

const fixed = (label: string): TitleEntry => ({ page: () => label })
const inProject = (label: string): TitleEntry => ({ page: () => label, project: true })

/** ONE entry per named route that is not a redirect (router/routes.ts) */
export const PAGE_TITLES: Record<string, TitleEntry> = {
  landing: fixed('Opening'),
  'project-space-redirect': fixed('Opening'),
  'project-home': fixed('Opening'),
  // a legacy report link can stop on an error: the title names the link
  'report-legacy': fixed('Report link'),
  'report-legacy-testorama': fixed('Report link'),
  dashboard: fixed('Projects'),
  space: {
    page: (p) => {
      const segment = p.param('spaceId')
      return segment === GENERAL_SPACE ? GENERAL_SPACE_LABEL : p.names.space(segment) || 'Space'
    },
  },
  dashboards: inProject('Dashboards'),
  'dashboards-manage': inProject('All dashboards'),
  board: { page: board, project: true },
  'board-edit': { page: (p) => ['Edit', board(p)], project: true },
  'board-widget': {
    page: (p) => [p.names.widget(p.param('project'), p.param('dashboardId'), p.param('wid')) || 'Widget', board(p)],
    project: true,
  },
  testruns: inProject('Test runs'),
  // a selected test is the one selection the title follows: the hash's rid
  'testrun-report': {
    page: (p) => {
      const rid = reportHashRid(p.hash)
      return rid ? test(p, rid) : run(p)
    },
    project: true,
  },
  'report-external': { page: (p) => test(p, p.param('resultId')), project: true },
  'testrun-compare': { page: (p) => ['Compare', run(p)], project: true },
  'compare-mode': inProject('Compare'),
  'compare-results': inProject('Compare'),
  'report-compare': { page: (p) => ['Report comparison', run(p)] },
  'bare-attachment': { page: (p) => ['Attachment', run(p)] },
  cases: inProject('Test cases'),
  'case-detail': { page: testCase, project: true },
  'case-metrics': { page: (p) => ['Metrics', testCase(p)], project: true },
  defects: inProject('Defects'),
  'defect-detail': {
    page: (p) => p.names.named(p.param('defectId')) || cited('defect', p.param('defectId')),
    project: true,
  },
  milestones: inProject('Milestones'),
  settings: { page: (p) => section(p, 'settings', 'Settings') },
  preferences: { page: (p) => section(p, 'preferences', 'Preferences') },
  storage: fixed('Storage'),
  login: fixed('Sign in'),
  styleguide: fixed('Style guide'),
  'not-found': fixed('Nothing at this address'),
}

/** the document's title for a route. A route without an entry (none yet:
 *  the first navigation has not settled) keeps the product name */
export function pageTitle(route: TitleRoute, names: TitleNames): string {
  const name = typeof route.name === 'string' ? route.name : ''
  if (!Object.hasOwn(PAGE_TITLES, name)) return PRODUCT
  const entry = PAGE_TITLES[name]!
  const param = (key: string): string => {
    const v = route.params?.[key]
    return typeof v === 'string' ? v : ''
  }
  const own = entry.page({ param, hash: route.hash ?? '', names })
  const project = entry.project ? names.project(param('project')) : ''
  return [...(Array.isArray(own) ? own : [own]), project, PRODUCT].filter(Boolean).join(SEPARATOR)
}
