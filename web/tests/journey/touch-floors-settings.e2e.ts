/**
 * Journey: the touch floors of Settings and Preferences (openspec
 * fix-touch-floors-settings, lots 1 to 5): J1, J2 and J3 over their views,
 * then the lots' own cells (K*, D1, E).
 *
 * Its own file beside `touch-floors.e2e.ts`, so the shards deal the two
 * apart. The fixture, the measure, the owed lists and the sweep cell are
 * `touchFloors.ts`; the `@pair` cells and their TOR_TF_* variables are told
 * in `touch-floors.e2e.ts`. The lists are answered on the wire, so the
 * cells write nothing into the shared world.
 */
import { appendFileSync } from 'node:fs'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page, Route } from '@playwright/test'
import { test, expect } from './helpers'
import {
  BASE,
  PROJECT,
  WIDTHS,
  seedFixture,
  CONTROLS,
  readControls,
  OWED_SIDEWAYS,
  short,
  told,
  PAIRS,
  DUMP,
  pinClock,
  keep,
  settle,
  visit,
  boom,
  coarse,
  tapBand,
  sweepCell,
  type Pin,
  type View,
} from './touchFloors'
import type { DetectionCandidatesRead, DetectionPolicyRead, EffectiveResolution, LabelKind, PropertyKeyItem, ResolutionPolicy } from '@/api/types'

/** J3 (R2): the Settings and Preferences boxes read at each lot's base */
const PINS: Pin[] = [
  // fix-touch-floors-settings, lot 1, read at 4e210892: the lot's verbs keep
  // their boxes under the band (K2); an icon that now stands 44 wide (W)
  // pins its width, its height the base's
  { view: 'set-server', sel: '.rm .iconbtn', w: 44, h: 24 },
  { view: 'set-server', sel: '.addrow .ghost', h: 28 },
  { view: 'set-variables', sel: '.acts .iconbtn', w: 44, h: 24 },
  { view: 'set-variables', sel: '.addrow .ghost', h: 28 },
  { view: 'set-sources', sel: '.head .primary', h: 28 },
  { view: 'set-sources-form', sel: '.tor-iff .primary', h: 28 },
  { view: 'set-sources', sel: 'td .ghost.small', h: 24 },
  { view: 'set-sources', sel: '.acts .iconbtn', w: 44, h: 24 },
  { view: 'set-sources', sel: '.unhide', h: 18 },
  { view: 'set-global-sources', sel: '.head .primary', h: 28 },
  { view: 'set-global-sources-form', sel: '.tor-iff .primary', h: 28 },
  { view: 'set-global-sources', sel: 'td .ghost.small', h: 24 },
  { view: 'set-global-sources', sel: '.rm .iconbtn', w: 44, h: 24 },
  { view: 'set-milestones', sel: '.head .primary', h: 28 },
  { view: 'set-milestones-form', sel: '.tor-iff .primary', h: 28 },
  { view: 'set-milestones-form', sel: '.tor-iff .ghost', h: 28 },
  { view: 'set-milestones', sel: 'td .ghost.small', h: 24 },
  { view: 'set-milestones', sel: '.acts .move', w: 44, h: 24 },
  { view: 'set-milestones', sel: '.pin-auto', h: 24 },
  { view: 'set-milestones-delete', sel: '.tor-dlg-foot .ghost.small', h: 24 },
  { view: 'set-milestones-delete', sel: '.tor-dlg-foot .primary.small', h: 28 },
  { view: 'set-milestones-global', sel: '.head .primary', h: 28 },
  { view: 'set-milestones-global', sel: 'td .ghost.small', h: 24 },
  // fix-touch-floors-settings, lot 2, read at c66cd9a2: the lot's verbs keep their
  // boxes under the band (B); an icon that now stands 44 wide (W: the arrows,
  // the pencil, Reset, Reload) pins its width, its height the base's; a
  // type's label keeps its paint while its row grows (X)
  { view: 'set-labels', sel: '.inh-selector .seg', h: 24 },
  { view: 'set-labels', sel: '.chain-toggle', h: 19.5 },
  { view: 'set-labels', sel: '.reload', w: 44, h: 24 },
  { view: 'set-labels', sel: '.head-actions .tor-btn', h: 24 },
  { view: 'set-labels', sel: '.ord .iconbtn', w: 44, h: 24 },
  { view: 'set-labels', sel: '.iconbtn.rename', w: 44, h: 24 },
  { view: 'set-labels', sel: '.displayname', h: 23 },
  { view: 'set-labels', sel: '.offer', h: 22 },
  { view: 'set-labels', sel: 'table .acts .iconbtn', w: 44, h: 24 },
  { view: 'set-labels', sel: 'table .acts .tor-btn', h: 24 },
  { view: 'set-labels', sel: '.labeltypes .n-base-selection', h: 28 },
  { view: 'set-labels-edit', sel: '.inh-selector .seg', h: 24 },
  { view: 'set-labels-edit', sel: '.chain-toggle', h: 19.5 },
  { view: 'set-labels-edit', sel: '.reload', w: 44, h: 24 },
  { view: 'set-labels-edit', sel: '.qual', h: 24 },
  { view: 'set-labels-edit', sel: '.key-in', h: 44 },
  { view: 'set-labels-edit', sel: '.name-input', h: 44 },
  { view: 'set-labels-edit', sel: '.editor .n-base-selection', h: 34 },
  { view: 'set-labels-edit', sel: '.col.check input', h: 27 },
  { view: 'set-labels-edit', sel: '.editor input[type=text]', h: 44 },
  { view: 'set-labels-edit', sel: '.editor .tor-btn', h: 24 },
  { view: 'set-labels-asked', sel: '.cstrip .btn', h: 44 },
  { view: 'set-labels-asked', sel: '.offer', h: 22 },
  { view: 'set-labels-asked', sel: 'table .acts .iconbtn', w: 44, h: 24 },
  { view: 'set-labels-global', sel: '.qual', h: 24 },
  { view: 'set-labels-global', sel: '.key-in', h: 44 },
  { view: 'set-defects', sel: '.seg', h: 24 },
  { view: 'set-defects', sel: '.chain-toggle', h: 19.5 },
  { view: 'set-defects-manual', sel: '.seg', h: 24 },
  { view: 'set-defects-manual', sel: '.chain-toggle', h: 19.5 },
  { view: 'set-defects-manual', sel: '.mode', h: 24 },
  { view: 'set-defects-manual', sel: '.field input', h: 44 },
  { view: 'set-defects-global', sel: '.mode', h: 24 },
  { view: 'set-defects-global', sel: '.field input', h: 44 },
  { view: 'set-detection', sel: '.help', h: 19.5 },
  { view: 'set-detection', sel: '.seg', h: 24 },
  { view: 'set-detection', sel: '.chain-toggle', h: 19.5 },
  { view: 'set-detection-manual', sel: '.help', h: 19.5 },
  { view: 'set-detection-manual', sel: '.seg', h: 24 },
  { view: 'set-detection-manual', sel: '.chain-toggle', h: 19.5 },
  // a checkbox is read by its label's box (the sweep's target)
  { view: 'set-detection-manual', sel: '.dp-pick input', h: 45, width: 390 },
  { view: 'set-detection-manual', sel: '.dp-pick input', h: 19.5, width: 820 },
  { view: 'set-detection-manual', sel: '.tor-iff-in', h: 44 },
  { view: 'set-detection-manual', sel: '.tor-iff .tor-btn', h: 28 },
  // fix-touch-floors-settings, lot 4, read at c66cd9a2 (K2)
  { view: 'pref-defaults', sel: '.segmented button', h: 32 },
  { view: 'pref-notifications', sel: '.tor-section-aside .primary', h: 28 },
  { view: 'pref-notifications', sel: '.tbl .ghost.small', h: 24 },
  { view: 'pref-notifications', sel: '.tbl .iconbtn', w: 44, h: 24 },
  { view: 'pref-notifications-form', sel: '.tor-iff .primary', h: 28 },
  { view: 'pref-tokens', sel: '.tor-section-aside .primary', h: 30 },
  { view: 'pref-tokens', sel: '.tbl .iconbtn', w: 44, h: 24 },
  { view: 'pref-tokens', sel: '.mcp-hint a', h: 20 },
  { view: 'pref-tokens-mint', sel: '.tor-dlg-foot .ghost', h: 30 },
  { view: 'pref-tokens-mint', sel: '.tor-dlg-foot .primary', h: 30 },
  { view: 'pref-tokens-reveal', sel: '.tor-dlg-foot .primary', h: 30 },
  { view: 'pref-sessions', sel: '.tbl .iconbtn', w: 44, h: 24 },
  // lot 3 (the painted boxes at bde9e1d4; a W verb stands 44 wide by its box,
  // and R4's arrows, remove verb and picker icons take their ruled box)
  { view: 'set-reports', sel: '.tbtn', w: 44, h: 20 },
  { view: 'set-reports', sel: '.tabadd', h: 25 },
  { view: 'set-reports', sel: '.cadd-level', h: 25.5 },
  { view: 'set-reports', sel: '.cadd', h: 25.5 },
  { view: 'set-reports', sel: '.crm', w: 44, h: 30.5 },
  { view: 'set-reports', sel: '.rm .iconbtn', w: 44, h: 24 },
  { view: 'set-reports', sel: '.actions .ghost', h: 30 },
  { view: 'set-filters', sel: '.gname', h: 23 },
  { view: 'set-filters', sel: '.addrow .ghost', h: 28 },
  { view: 'set-links', sel: '.head .btn', h: 28 },
  { view: 'set-links', sel: '.orderctl .mini', w: 44, h: 28 },
  { view: 'set-links', sel: '.iconbtn', w: 44, h: 28 },
  { view: 'set-links', sel: '.mini.danger', w: 44, h: 44 },
  { view: 'set-links-picker', sel: '.pick', w: 44, h: 44 },
  { view: 'set-links-refused', sel: '.err .dismiss', w: 24, h: 23 },
  { view: 'set-spaces', sel: 'form.row .btn', h: 35 },
  { view: 'set-spaces', sel: '.card-head .btn', h: 35 },
  { view: 'set-spaces', sel: '.current .tor-btn', h: 24 },
  { view: 'set-spaces-rename', sel: '.card-head .btn', h: 35 },
  // the Spaces pickers are filterable: a pin that reads nothing is red, so
  // the sweep cannot lose them again (a card's, the bucket's, the move's)
  { view: 'set-spaces', sel: '.card:not(.bucket) .n-base-selection', h: 28 },
  { view: 'set-spaces', sel: '.bucket .n-base-selection', h: 28 },
  { view: 'set-spaces-move', sel: '.move-area .n-base-selection', h: 28 },
  { view: 'set-virtual', sel: '.vps > .btn', h: 35 },
  { view: 'set-virtual', sel: '.card-head .btn', h: 35 },
  { view: 'set-virtual-new', sel: '.actions .btn', h: 35 },
  // fix-touch-floors-settings, lot 5, read at bde9e1d4 (K2); .det-reload's 44 is the W cure's width
  { view: 'set-detectors', sel: '.det-reload', w: 44, h: 24 },
  { view: 'set-detectors', sel: '.det-pick', h: 33 },
  { view: 'set-detectors', sel: '.det-verbs .tor-btn', h: 24 },
  { view: 'set-detectors', sel: '.det-id', h: 18 },
  { view: 'set-detectors-new', sel: '.det-tier', h: 33 },
  { view: 'set-detectors-new', sel: '.det-more .csec-head', h: 34 },
  { view: 'set-detectors-edit', sel: '.det-trail-verbs .tor-btn', h: 24 },
  { view: 'set-detectors-problems', sel: '.det-count', h: 24 },
  { view: 'set-detectors-problems', sel: '.det-diag', h: 41.7, width: 390 },
  { view: 'set-detectors-problems', sel: '.det-diag', h: 22.8, width: 820 },
  { view: 'set-detectors-problems', sel: '.dpp-locate', h: 22.8 },
  { view: 'set-detectors-preview', sel: '.dpp-items a', h: 18 },
  { view: 'set-general', sel: '.expimp .ghost', h: 30 },
  { view: 'set-import-preview', sel: '.tor-dlg-foot .ghost', h: 30 },
  { view: 'set-import-preview', sel: '.tor-dlg-foot .primary', h: 30 },
]

test.beforeAll(async ({ playwright }) => {
  test.setTimeout(180_000)
  const request = await playwright.request.newContext({ baseURL: BASE })
  await seedFixture(request)
  await request.dispose()
})

// ── fix-touch-floors-settings, lot 1: the source tables ─────────────────
// The lot's lists are answered here, in the server's own wire shape: a
// runtime setting, a template variable or a global rule written into the
// shared world would change what other journeys read.

const WRITTEN = Date.UTC(2026, 11, 1, 8, 0, 0)

const stagedRule = (id: string, name: string, origin: 'global' | 'project', position: number, hidden = false) => ({
  id,
  name,
  propertyKey: name.toLowerCase().replaceAll(' ', '-'),
  keyPattern: '^([0-9.]+)$',
  nameTemplate: `${name} {g1}`,
  kind: 'milestone',
  enabled: true,
  position,
  origin,
  hidden,
  updatedAt: WRITTEN,
  updatedBy: 'anonymous',
})

const stagedSource = (id: string, name: string, key: string, origin: 'global' | 'project', position: number, hidden = false) => ({
  id,
  name,
  labelName: key,
  linkType: key,
  keyPattern: '^([A-Z]+-[0-9]+)$',
  urlTemplate: 'https://tracker.example.com/{g1}',
  enabled: true,
  position,
  origin,
  hidden,
  updatedAt: WRITTEN,
  updatedBy: 'anonymous',
})

async function stageSettings(page: Page): Promise<void> {
  const settings = [
    { name: 'mail.smtp_password', secret: true, has_value: true, updated_at: WRITTEN, updated_by: 'anonymous' },
    { name: 'retention.results.days', secret: false, has_value: true, value: '90', updated_at: WRITTEN, updated_by: 'anonymous' },
    { name: 'share.base_url', secret: false, has_value: true, value: 'https://results.example.com/shared/testorama', updated_at: WRITTEN, updated_by: 'anonymous' },
  ]
  const vars = {
    env: [],
    vars: [
      { name: 'tracker', value: 'https://tracker.example.com/browse', description: 'the issue tracker', locked: false },
      { name: 'docs', value: 'https://docs.example.com', description: '', locked: false },
      { name: 'build_host', value: 'https://ci.example.com', description: 'pinned by the deployment', locked: true },
    ],
  }
  const globalSources = [stagedSource('gs-tickets', 'Global Tickets', 'ticket', 'global', 1), stagedSource('gs-specs', 'Global Specs', 'spec', 'global', 2)]
  const projectSources = [
    stagedSource('gs-tickets', 'Global Tickets', 'ticket', 'global', 1),
    stagedSource('gs-specs', 'Global Specs', 'spec', 'global', 2, true),
    stagedSource('ps-stories', 'Stories', 'story', 'project', 3),
  ]
  const globalRules = [stagedRule('gr-release', 'Global Release', 'global', 1), stagedRule('gr-sprint', 'Global Sprint', 'global', 2)]
  const projectRules = [
    stagedRule('gr-release', 'Global Release', 'global', 1),
    stagedRule('gr-sprint', 'Global Sprint', 'global', 2),
    stagedRule('gr-legacy', 'Global Legacy', 'global', 3, true),
    stagedRule('pr-train', 'Train', 'project', 4),
    stagedRule('pr-hotfix', 'Hotfix', 'project', 5),
  ]
  const read = (data: unknown) => (route: Route) => (route.request().method() === 'GET' ? route.fulfill({ json: { data } }) : route.fallback())
  const rules = (list: ReturnType<typeof stagedRule>[]) => (route: Route) => {
    const request = route.request()
    if (request.method() === 'GET') return route.fulfill({ json: { data: list } })
    if (request.method() !== 'PATCH') return route.fallback()
    const id = new URL(request.url()).pathname.split('/').pop()
    const rule = list.find((r) => r.id === id)!
    Object.assign(rule, request.postDataJSON())
    return route.fulfill({ json: { data: rule } })
  }
  await page.route(/\/api\/v1\/settings(\?|$)/, read(settings))
  await page.route(/\/api\/v1\/config\/vars(\?|$)/, read(vars))
  await page.route(/\/api\/v1\/config\/requirements-sources(\?|$)/, read(globalSources))
  await page.route(/\/api\/v1\/projects\/[^/]+\/requirements\/sources(\?|$)/, read(projectSources))
  await page.route(/\/api\/v1\/config\/milestone-sources(\/[^/?]+)?(\?|$)/, rules(globalRules))
  await page.route(/\/api\/v1\/projects\/[^/]+\/milestones\/sources(\/[^/?]+)?(\?|$)/, rules(projectRules))
}

async function openSettings(
  page: Page,
  section: string,
  scope: 'project' | 'global',
  ready: (p: Page) => Locator,
  over?: (p: Page) => Promise<void>,
): Promise<void> {
  await stageSettings(page)
  // a later route answers first: a view's own lists over the shared stage
  await over?.(page)
  const project = scope === 'project' ? `&project=${PROJECT}` : ''
  await visit(page, `/settings?scope=${scope}${project}&section=${section}`, ready(page))
}

/** a press that opens a form or a question, then its proof */
const press = async (page: Page, control: Locator, opens: Locator): Promise<void> => {
  await control.click()
  await expect(opens).toBeVisible()
  await settle(page, 400)
}

const serverRows = (p: Page) => openSettings(p, 'server', 'global', (q) => q.getByTestId('global-del-mail.smtp_password'))
const variableRows = (p: Page) => openSettings(p, 'variables', 'global', (q) => q.getByLabel('Value of tracker'))
const projectSourceRows = (p: Page) => openSettings(p, 'requirements', 'project', (q) => q.getByRole('button', { name: 'Delete Stories' }))
const globalSourceRows = (p: Page) => openSettings(p, 'requirements', 'global', (q) => q.getByRole('button', { name: 'Delete Global Tickets' }))
const projectRuleRows = (p: Page) => openSettings(p, 'milestones', 'project', (q) => q.getByTestId('ms-row-pr-train'))
const globalRuleRows = (p: Page) => openSettings(p, 'milestones', 'global', (q) => q.getByTestId('ms-row-gr-release'))

const SETTINGS_VIEWS: View[] = [
  {
    name: 'set-server',
    open: async (p) => {
      await serverRows(p)
      // filled, so Save is live
      await p.getByLabel('New setting name').fill('share.team_url')
      await p.getByLabel('New setting value').fill('https://teams.example.com')
    },
  },
  {
    name: 'set-server-asked',
    open: async (p) => {
      await serverRows(p)
      await press(p, p.getByTestId('global-del-retention.results.days'), p.getByTestId('global-confirm-retention.results.days'))
    },
  },
  {
    name: 'set-variables',
    open: async (p) => {
      await variableRows(p)
      await p.getByLabel('New variable name').fill('bugs')
    },
  },
  {
    name: 'set-variables-asked',
    open: async (p) => {
      await variableRows(p)
      await press(p, p.getByRole('button', { name: 'Delete docs' }), p.getByTestId('var-confirm-docs'))
    },
  },
  { name: 'set-sources', open: projectSourceRows },
  {
    name: 'set-sources-form',
    open: async (p) => {
      await projectSourceRows(p)
      await press(p, p.getByTestId('req-source-add'), p.getByTestId('req-source-form'))
      await p.getByTestId('req-source-name').fill('Change requests')
    },
  },
  {
    name: 'set-sources-asked',
    open: async (p) => {
      await projectSourceRows(p)
      await press(p, p.getByRole('button', { name: 'Delete Stories' }), p.getByTestId('req-source-confirm-ps-stories'))
    },
  },
  { name: 'set-global-sources', open: globalSourceRows },
  {
    name: 'set-global-sources-form',
    open: async (p) => {
      await globalSourceRows(p)
      await press(p, p.getByTestId('greq-source-add'), p.getByTestId('greq-source-form'))
      await p.getByTestId('greq-source-name').fill('Change requests')
    },
  },
  {
    name: 'set-global-sources-asked',
    open: async (p) => {
      await globalSourceRows(p)
      await press(p, p.getByRole('button', { name: 'Delete Global Tickets' }), p.getByTestId('greq-source-confirm-gs-tickets'))
    },
  },
  { name: 'set-milestones', open: projectRuleRows },
  {
    name: 'set-milestones-form',
    open: async (p) => {
      await projectRuleRows(p)
      await press(p, p.getByTestId('ms-add'), p.getByTestId('ms-form'))
      await p.getByTestId('ms-name').fill('Nightly')
    },
  },
  {
    name: 'set-milestones-delete',
    scope: '[data-testid="ms-delete-ask"]',
    open: async (p) => {
      await projectRuleRows(p)
      await press(p, p.getByTestId('ms-delete-pr-train'), p.getByTestId('ms-delete-confirm'))
    },
  },
  { name: 'set-milestones-global', open: globalRuleRows },
]

// The fix round's views, in stages of their own: the fourteen above stay as
// they are (their boxes and their pair read one stage).

/** three hidden globals, their names long enough that the chips stand on
 *  more than one line at 390 and at 820 */
const HIDDEN_GLOBALS = ['north', 'south', 'coast'].map((region) => `Global payment specifications ${region}`)

const answer = (data: unknown) => (route: Route) => (route.request().method() === 'GET' ? route.fulfill({ json: { data } }) : route.fallback())

/** the reads that a band's theft needs: two chips on two lines, their verbs
 *  standing one over the other */
async function chipsWrap(page: Page): Promise<void> {
  const verbs = page.locator('#main .hidden-chip .unhide')
  await expect(verbs).toHaveCount(HIDDEN_GLOBALS.length)
  const boxes = await verbs.evaluateAll((els) => els.map((e) => e.getBoundingClientRect().toJSON() as DOMRect))
  expect(
    boxes.some((a) => boxes.some((b) => b.top > a.top + 1 && b.left < a.right && a.left < b.right)),
    'two chips on two lines, their verbs overlapping across',
  ).toBe(true)
}

const SETTINGS_ROUND_VIEWS: View[] = [
  {
    name: 'set-sources-hidden',
    open: async (p) => {
      await openSettings(p, 'requirements', 'project', (q) => q.getByRole('button', { name: 'Delete Stories' }), async (q) => {
        await q.route(
          /\/api\/v1\/projects\/[^/]+\/requirements\/sources(\?|$)/,
          answer([
            stagedSource('ps-stories', 'Stories', 'story', 'project', 4),
            ...HIDDEN_GLOBALS.map((name, i) => stagedSource(`gs-hidden-${i}`, name, `spec${i}`, 'global', i + 1, true)),
          ]),
        )
      })
      await chipsWrap(p)
    },
  },
  {
    name: 'set-milestones-hidden',
    open: async (p) => {
      await openSettings(p, 'milestones', 'project', (q) => q.getByTestId('ms-row-pr-train'), async (q) => {
        await q.route(
          /\/api\/v1\/projects\/[^/]+\/milestones\/sources(\?|$)/,
          answer([
            stagedRule('pr-train', 'Train', 'project', 4),
            ...HIDDEN_GLOBALS.map((name, i) => stagedRule(`gr-hidden-${i}`, name, 'global', i + 1, true)),
          ]),
        )
      })
      await chipsWrap(p)
    },
  },
  {
    // both reads failed: the rules list and the auto-create setting
    name: 'set-milestones-failed',
    staged: true,
    open: async (p) => {
      await openSettings(p, 'milestones', 'project', (q) => q.getByTestId('ms-retry'), async (q) => {
        await q.route(/\/api\/v1\/projects\/[^/]+\/milestones\/sources(\?|$)/, (r) => r.fulfill(boom))
        await q.route(/\/api\/v1\/projects\/[^/]+\/settings(\?|$)/, (r) => r.fulfill(boom))
      })
      await expect(p.getByTestId('ms-auto-retry')).toBeVisible()
    },
  },
]

// ── fix-touch-floors-settings, lot 2: labels, policies, the inherit row ──
// The lot's screens stand on staged wire answers, so both sides of the pair
// read the same rows: the label kinds (two tables read them), the property
// keys, the version label's two planes, the defect policy's two planes and
// the detection policy's read. A Manual row is staged as a STORED layer and
// never clicked: these forms write at once.

const stagedKind = (kind: string, position: number, over: Partial<LabelKind> = {}): LabelKind => ({
  kind,
  displayName: '',
  position,
  useTree: true,
  useMetadata: true,
  useFacet: true,
  useCase: false,
  hidden: false,
  status: 'default',
  type: 'text',
  ...over,
})

/** six kinds, one of each state the registry draws: a default without a
 *  name (the pencil), a named default, a draft (Confirm and Reset), a
 *  hidden custom kind with a name, a custom kind with no offers, and a
 *  default last (its Move down disabled) */
const KINDS: LabelKind[] = [
  stagedKind('severity', 0, { useCase: true }),
  stagedKind('epic', 1, { useCase: true, displayName: 'Epic' }),
  stagedKind('layer', 2, { status: 'draft', firstSeenAt: WRITTEN - 3 * 86_400_000 }),
  stagedKind('component', 3, { status: 'confirmed', displayName: 'Component', hidden: true }),
  stagedKind('squad', 4, { status: 'confirmed', useTree: false, useFacet: false, useMetadata: false }),
  stagedKind('story', 5, { useCase: true }),
]

const VERSION_REGEX = '^(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)$'
const stagedKey = (key: string, over: Partial<PropertyKeyItem> = {}): PropertyKeyItem => ({
  key,
  type: 'text',
  status: 'inferred',
  valuesSeen: 0,
  valuesMatching: 0,
  distinctValues: 0,
  enumSuggested: false,
  firstSeenAt: WRITTEN,
  updatedAt: WRITTEN,
  updatedBy: 'anonymous',
  ...over,
})
/** four base keys: one confirmed by a regex with its three derived groups
 *  (its editor shows the preset verb), one inferred, one hidden, one an
 *  enum suggested */
const PROPERTY_KEYS: PropertyKeyItem[] = [
  stagedKey('version', { type: 'semver', regex: VERSION_REGEX, status: 'confirmed', valuesSeen: 47, valuesMatching: 47, distinctValues: 12 }),
  stagedKey('version.major', { parentKey: 'version', type: 'int', status: 'confirmed', valuesSeen: 47, valuesMatching: 47, distinctValues: 4 }),
  stagedKey('version.minor', { parentKey: 'version', type: 'int', status: 'confirmed', valuesSeen: 47, valuesMatching: 47, distinctValues: 9 }),
  stagedKey('version.patch', { parentKey: 'version', type: 'int', status: 'confirmed', valuesSeen: 47, valuesMatching: 47, distinctValues: 12 }),
  stagedKey('build', { valuesSeen: 120, valuesMatching: 120, distinctValues: 120 }),
  stagedKey('branch', { status: 'confirmed', hidden: true, valuesSeen: 30, valuesMatching: 30, distinctValues: 6 }),
  stagedKey('platform', { type: 'enum', enumSuggested: true, valuesSeen: 30, valuesMatching: 30, distinctValues: 3 }),
]

const VERSION_LABEL = 'cases.version_label'
const GLOBAL_POLICY: ResolutionPolicy = { mode: 'occurrence', n: 5, withinDays: 30 }
const PROJECT_POLICY: ResolutionPolicy = { mode: 'quietWindow', withinDays: 14 }
/** the effective resolution as the server states it: the project's layer
 *  over the global one, each field naming its plane */
const resolutionEff = (stored: boolean): EffectiveResolution => {
  const policy = stored ? PROJECT_POLICY : GLOBAL_POLICY
  return {
    // the read's policy states every field (the type's are required there)
    policy: { mode: policy.mode ?? 'occurrence', n: policy.n ?? null, withinDays: policy.withinDays ?? null },
    source: stored ? 'project' : 'global',
    fields: { mode: stored ? 'project' : 'global', n: 'global', withinDays: stored ? 'project' : 'global' },
    layers: { global: GLOBAL_POLICY, ...(stored ? { project: PROJECT_POLICY } : {}) },
  }
}

const prov = <T>(effective: T, source: DetectionPolicyRead['fields']['primary']['source'] = 'default', inherited = effective, inheritedSource = source) => ({
  effective,
  source,
  inherited,
  inheritedSource,
})
/** DET-JS7K3Y2 and DET-JS7K3Y3: a live detector and a draft-only one */
const DETECTORS = ['det_01M6VZA2NM02VB4BP69JS7K3Y2', 'det_01M6VZA2NM02VB4BP69JS7K3Y3']
const ACTIVE = ['top', 'bottom', 'js:p.checkout-shapes', 'js:p.flaky-retries', 'plugin:failing-file']
/** the detection policy's read as the server states it: a stored project
 *  layer ticks five types (the Active types row opens on Manual); none
 *  leaves every row on Inherit */
const detectionRead = (stored: boolean): DetectionPolicyRead => ({
  plane: 'project',
  ...(stored ? { stored: { dialect: 'detection', layer: { enabled: ACTIVE } } } : {}),
  fields: {
    case_scoped: prov(false),
    signature_anchor: prov('top'),
    primary: prov(''),
    fallback: prov(''),
    suggest: prov(['message']),
    enabled: {
      ...prov<string[]>(stored ? ACTIVE : ['top', 'bottom'], stored ? 'project' : 'default', ['top', 'bottom'], 'default'),
      windows: prov<string[]>(['top', 'bottom']),
      async: prov<string[]>([]),
    },
    detectors: prov<Record<string, unknown>>({}),
  },
  layers: stored ? [{ plane: 'project', dialect: 'detection', layer: { enabled: ACTIVE } }] : [],
  ignored: [],
  vocabulary: {
    types: [
      { name: 'top', role: 'primary', confidence: 'high', strictness: 'window' },
      { name: 'assertion_strict', role: 'primary', confidence: 'high', strictness: 'assertion', refines: ['top'], warning: 'Line numbers and literal values split groups.' },
      { name: 'message', role: 'suggest', confidence: 'medium', strictness: 'message' },
    ],
    fallbacks: ['top', 'bottom', 'case_top', 'case_bottom'],
    jsFamily: { role: 'primary', confidence: 'high' },
  },
  limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 },
  rewrite: null,
})
// the plugin's config key is built here, never written whole: the secret scan reads a literal as a key
const DETECTION_CANDIDATES: DetectionCandidatesRead = {
  data: [
    { id: DETECTORS[0]!, displayId: 'DET-JS7K3Y2', type: 'js:p.checkout-shapes', slug: 'checkout-shapes', name: 'Checkout shapes', description: 'Keys checkout failures by their shape', tier: 'project', ownerId: 'checkout', activeGenerationId: 'dgn_1', draftGenerationId: '', nameable: true, reason: '' },
    { id: DETECTORS[1]!, displayId: 'DET-JS7K3Y3', type: 'js:p.flaky-retries', slug: 'flaky-retries', name: 'Flaky retries', description: 'Keys a retry chain by its retries', tier: 'project', ownerId: 'checkout', activeGenerationId: '', draftGenerationId: 'dgn_2', nameable: true, reason: '' },
  ],
  plane: 'project',
  runtime: true,
  plugins: [{ type: 'plugin:failing-file', pluginId: 'testorama.journey.detector', detectorId: 'failing-file', name: 'Failing file', description: 'Keys a failure by its file', role: 'primary', confidence: 'high', strictness: 'window', warning: 'Line numbers and literal values split groups.', generation: 'g_1', state: 'running', configKey: 'p-' + 'fixture0'.repeat(2), nameable: true, reason: '' }],
  tier0: { id: 'custom-patterns', kind: 'custom', evaluation: 'host', types: [], active: 0, highestPriority: 0 },
}

/** the labels section's wires: the version label's planes (the project's
 *  effective read carries the label beside the list, openspec
 *  effective-version-label: the project's own row when Manual is staged, else
 *  the instance's, inherited; the global runtime list carries the key too: lot
 *  1's stage of that list stands under, and the global tab reads it), the kinds
 *  (two tables read them; a PUT answers the merged row, so a tap in an offer's
 *  band shows), the property keys */
async function stageLabels(page: Page, manual: boolean, staged: LabelKind[] = KINDS): Promise<void> {
  const kinds = staged.map((k) => ({ ...k }))
  const kindsWire = (route: Route) => {
    const request = route.request()
    if (request.method() === 'GET') return route.fulfill({ json: { data: kinds } })
    if (request.method() !== 'PUT') return route.fallback()
    const kind = decodeURIComponent(new URL(request.url()).pathname.split('/').pop() ?? '')
    const row = kinds.find((k) => k.kind === kind)
    if (!row) return route.fulfill({ status: 404, json: { error: { code: 'not_found', message: 'no such kind' } } })
    Object.assign(row, request.postDataJSON())
    return route.fulfill({ json: { data: row } })
  }
  await page.route(/\/api\/v1\/settings(\?|$)/, answer([{ name: VERSION_LABEL, value: JSON.stringify('label:version'), secret: false, updated_at: WRITTEN, updated_by: 'anonymous' }]))
  // the effective read's body is whole here (the field rides BESIDE the list: `answer` would nest it under `data`)
  const effective = manual ? { value: 'label:version', source: 'project' } : { value: 'label:version', source: 'global' }
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/effective(\?|$)/, (route: Route) =>
    route.request().method() === 'GET' ? route.fulfill({ json: { data: [], caseVersionLabel: effective } }) : route.fallback(),
  )
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings(\?|$)/, answer(manual ? [{ key: VERSION_LABEL, value: 'label:version' }] : []))
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/label-kinds(\?|$)/, kindsWire)
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/label-kinds\/[^/]+$/, kindsWire)
  await page.route(/\/api\/v1\/projects\/[^/]+\/property-keys(\?|$)/, answer(PROPERTY_KEYS))
}

/** the defect policy's two planes: the project's effective read (its own
 *  layer stored or not) and the global row */
async function stageResolution(page: Page, stored: boolean): Promise<void> {
  await page.route(/\/api\/v1\/projects\/[^/]+\/defects\/resolution-policy(\?|$)/, answer(resolutionEff(stored)))
  await page.route(/\/api\/v1\/admin\/triage\/resolution-policy(\?|$)/, answer({ set: true, policy: GLOBAL_POLICY, default: { mode: 'occurrence', n: 3, withinDays: 0 } }))
}

/** the detection policy's two reads (the candidates read is its own envelope) */
async function stageDetection(page: Page, stored: boolean): Promise<void> {
  await page.route(/\/api\/v1\/projects\/[^/]+\/detection-policy\/candidates(\?|$)/, (route) =>
    route.request().method() === 'GET' ? route.fulfill({ json: DETECTION_CANDIDATES }) : route.fallback(),
  )
  await page.route(/\/api\/v1\/projects\/[^/]+\/detection-policy(\?|$)/, answer(detectionRead(stored)))
}

const labelsPage = (p: Page, manual: boolean, ready: (q: Page) => Locator, kinds?: LabelKind[]) =>
  openSettings(p, 'labels', 'project', ready, async (q) => stageLabels(q, manual, kinds))
const defectRows = (p: Page, scope: 'project' | 'global', ready: (q: Page) => Locator, stored = false) =>
  openSettings(p, 'defects', scope, ready, async (q) => stageResolution(q, stored))
const detectionRows = (p: Page, ready: (q: Page) => Locator, stored = false) =>
  openSettings(p, 'detection-policy', 'project', ready, async (q) => stageDetection(q, stored))

/** lot 2's views: swept by J1, read by K3, K4 and D1, shot by the evidence cells */
const SETTINGS_LOT2_VIEWS: View[] = [
  {
    // at rest: the version label inherits (its selector, its chain verb), the kinds, the keys
    name: 'set-labels',
    open: async (p) => {
      await labelsPage(p, false, (q) => q.getByTestId('pt-registry'))
    },
  },
  {
    // the version label on Manual (its editor) with its chain open, one key's type editor open, one kind's name open
    name: 'set-labels-edit',
    open: async (p) => {
      await labelsPage(p, true, (q) => q.getByTestId('pt-registry'))
      await press(p, p.getByTestId('inherit-chain-cases.version_label'), p.getByTestId('inherit-chainlist-cases.version_label'))
      await press(p, p.getByTestId('pt-edit-version'), p.getByTestId('pt-editor'))
      // last: the name's field closes on a blur (the rename saves at once)
      await press(p, p.locator('[data-testid="lk-row"]').nth(1).locator('button.displayname'), p.getByLabel('Display name', { exact: true }))
    },
  },
  {
    // a kind's reset asked: the strip takes a line of its own under the row
    name: 'set-labels-asked',
    open: async (p) => {
      await labelsPage(p, false, (q) => q.getByTestId('pt-registry'))
      await press(p, p.getByTestId('lk-reset-layer'), p.getByTestId('lk-confirm-strip-layer'))
    },
  },
  {
    // the global plane: the version label's plain editor (no selector)
    name: 'set-labels-global',
    open: async (p) => {
      await stageLabels(p, false)
      await visit(p, '/settings?scope=global&section=labels', p.getByTestId('cvl-qual-label'))
    },
  },
  { name: 'set-defects', open: (p) => defectRows(p, 'project', (q) => q.getByTestId('inherit-mode-resolution_policy')) },
  { name: 'set-defects-manual', open: (p) => defectRows(p, 'project', (q) => q.getByTestId('resolution-mode-occurrence'), true) },
  { name: 'set-defects-global', open: (p) => defectRows(p, 'global', (q) => q.getByTestId('resolution-mode-occurrence')) },
  { name: 'set-detection', open: (p) => detectionRows(p, (q) => q.getByTestId('inherit-mode-fingerprint_policy.enabled')) },
  {
    // Active types on Manual: the types' rows (the windows, two detectors with their ids, one plugin) and the add form
    name: 'set-detection-manual',
    open: (p) => detectionRows(p, (q) => q.getByTestId('detection-policy-active-types'), true),
  },
]
/** lot 2's shot alone (the evidence cells and D1): Reports draws the inherit
 *  row too, and `ReportDefaultsForm` is lot 3's, so no J1 cell sweeps it here */
const SETTINGS_LOT2_SHOTS: View[] = [
  { name: 'set-reports', open: (p) => openSettings(p, 'reports', 'project', (q) => q.locator('[data-testid^="inheritable-"]')) },
]

/** the labels views hold two marked tables: Label kinds (rows below 1024)
 *  and the property keys (rows at 640 and below); each is read by K3 where
 *  it is rows and by K4 where it stays a table */
const SETTINGS_LOT2_LABELS = ['set-labels', 'set-labels-edit', 'set-labels-asked']

/** the first kind's offers: at 320 they wrap by themselves; the cell narrows
 *  their box until the fourth stands under the first, and reads that it does */
async function wrapOffers(page: Page): Promise<void> {
  // the LAST kind: the sweep's scope reads the last row a selector matches
  const last = page.getByTestId('lk-story-useCase')
  const box = last.locator('..')
  const lines = () => box.locator('button').evaluateAll((bs) => new Set(bs.map((b) => Math.round(b.getBoundingClientRect().top))).size)
  if ((await lines()) < 2) {
    await box.evaluate((el) => {
      ;(el as HTMLElement).style.maxWidth = '190px'
    })
  }
  expect(await lines(), 'the offers stand on two lines').toBe(2)
  const first = await box.locator('button').first().evaluate((b) => Math.round(b.getBoundingClientRect().left))
  expect(await last.evaluate((b) => Math.round(b.getBoundingClientRect().left)), 'the fourth offer starts under the first').toBe(first)
}

/** a key's last line: Confirm and Hide stand on one line at 390; the cell
 *  narrows it until the two wrap (the delta's "Two verbs of one entry") */
async function narrowKeyVerbs(page: Page): Promise<void> {
  const cell = page.getByTestId('pk-build-hide').locator('..')
  await cell.evaluate((td) => {
    ;(td as HTMLElement).style.maxWidth = '120px'
  })
  const lines = await cell.locator('button').evaluateAll((bs) => new Set(bs.map((b) => Math.round(b.getBoundingClientRect().top))).size)
  expect(lines, 'Confirm and Hide stand on two lines').toBe(2)
}

/** runs in the page: a focused control's ring, cut by no clipping ancestor */
function ringRead(el: Element): string {
  const s = getComputedStyle(el)
  if (!el.matches(':focus-visible') || s.outlineStyle === 'none') return 'no ring'
  const out = parseFloat(s.outlineWidth) + parseFloat(s.outlineOffset)
  const r = el.getBoundingClientRect()
  for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) {
    if (getComputedStyle(a).overflow === 'visible') continue
    const b = a.getBoundingClientRect()
    if (r.left - out < b.left || r.right + out > b.right || r.top - out < b.top || r.bottom + out > b.bottom) return `cut by ${a.tagName}.${a.className}`
  }
  return 'whole'
}

/** no staged row wraps its verbs by itself (four of them take 253 of 254 px
 *  at 320): the rule's cell is narrowed until they stand on two lines */
async function narrowVerbs(page: Page): Promise<void> {
  const cell = page.getByTestId('ms-row-pr-train').locator('td.tor-cell-verbs')
  await cell.evaluate((td) => {
    ;(td as HTMLElement).style.maxWidth = '200px'
  })
  const lines = await cell.locator('button').evaluateAll((bs) => new Set(bs.map((b) => Math.round(b.getBoundingClientRect().top))).size)
  expect(lines, 'the verbs stand on two lines').toBe(2)
}

/** a shot alone, at 320: the verbs wrapped (K9 reads the taps) */
const WRAPPED_VIEW: View = {
  name: 'set-milestones-wrapped',
  widths: [320],
  open: async (p) => {
    await projectRuleRows(p)
    await narrowVerbs(p)
  },
}

/** a shot alone (the evidence cells): a runtime setting's Delete reached by
 *  keyboard. No J1 cell: the screen is set-server's own */
const FOCUS_VIEW: View = {
  name: 'set-server-focus',
  open: async (p) => {
    await serverRows(p)
    await p.getByTestId('global-del-mail.smtp_password').focus()
    await p.keyboard.press('Tab')
    const del = p.getByTestId('global-del-retention.results.days')
    await expect(del).toBeFocused()
    expect(await del.evaluate(ringRead), 'the ring stands whole').toBe('whole')
  },
}

// ── fix-touch-floors-settings, lot 4: Preferences ───────────────────────
// The server here has no sign-in and runs no channel plugin, so the
// account, its tokens and sessions, and the subscriptions are answered
// here in the server's own wire shape.

const SIGNED_IN = {
  kind: 'user',
  user: { id: 'usr_tf', login: 'reader', display_name: 'Touch Reader', email: 'reader@example.test', is_admin: false, created_at: 1 },
  global_admin: false,
  groups: [],
  projects: [],
}

const DAY = 86_400_000
/** the one instant the lot's cells and its pair read (2026-12-29 12:00 UTC):
 *  the relative times take their wide words ("28d ago"), and a table that
 *  fits "3d ago" alone is not one that fits */
const PREF_CLOCK = WRITTEN + 28 * DAY + 4 * 3_600_000

async function stagePreferences(page: Page, account: boolean): Promise<void> {
  // one instant for both reads of a relative time
  await page.clock.setFixedTime(Number(process.env.TOR_TF_CLOCK) || PREF_CLOCK)
  const channels = [
    { id: 'testorama.mail', name: 'Mail', eventTypes: ['testrun.finished'] },
    { id: 'testorama.chat', name: 'Team chat', eventTypes: ['defect.state_changed'] },
  ]
  const subs = [
    { id: 'sub-runs', audience: 'self', eventType: 'testrun.finished', channel: 'testorama.mail', projectId: 'payments-nightly', predicate: 'verdict != passed', digest: 'per-run', muted: false, updatedAt: WRITTEN },
    { id: 'sub-defects', audience: 'self', eventType: 'defect.state_changed', channel: 'testorama.chat', digest: 'immediate', muted: true, updatedAt: WRITTEN },
  ]
  await page.route(/\/api\/v1\/me\/notifications(\?|$)/, answer(subs))
  await page.route(/\/api\/v1\/me\/notifications\/channels(\?|$)/, answer(channels))
  if (!account) return
  const tokens = [
    { id: 'pat-ci', name: 'ci-laptop', prefix: 'tor_9f3a', scopes: [], projects: [], revoked: false, created_by: 'reader', created_at: WRITTEN, key_version: 1 },
    { id: 'pat-agent', name: 'release agent of the payments team', prefix: 'tor_17bc', scopes: ['read:*', 'defects:write', 'testruns:write'], projects: ['payments', 'checkout'], revoked: false, created_by: 'reader', created_at: WRITTEN - 40 * DAY, last_used_at: WRITTEN, expires_at: WRITTEN + 90 * DAY, key_version: 1 },
  ]
  const sessions = [
    { id: 'ses-laptop', name: 'Firefox on the build laptop', created_at: WRITTEN - 12 * DAY, last_used_at: WRITTEN, expires_at: WRITTEN + 30 * DAY },
    // "11mo ago", the widest the relative times reach short of a year
    { id: 'ses-unnamed', created_at: WRITTEN - 310 * DAY, expires_at: WRITTEN + 28 * DAY },
  ]
  await page.route(/\/api\/v1\/me(\?|$)/, answer(SIGNED_IN))
  await page.route(/\/api\/v1\/me\/prefs(\?|$)/, (route) => route.fulfill({ json: { data: [] } }))
  // the minted token is built here, never written whole: the secret scan reads a literal as a key
  await page.route(/\/api\/v1\/me\/tokens(\?|$)/, (route) =>
    route.request().method() === 'POST'
      ? route.fulfill({ json: { data: { ...tokens[0], id: 'pat-new', name: 'nightly agent' }, token: 'tor_' + 'fixture0'.repeat(5) } })
      : route.fulfill({ json: { data: tokens } }),
  )
  await page.route(/\/api\/v1\/auth\/sessions(\?|$)/, answer(sessions))
}

async function openPreferences(page: Page, section: string, ready: (p: Page) => Locator, account = true): Promise<void> {
  await stagePreferences(page, account)
  await visit(page, `/preferences/${section}`, ready(page))
}

const defaultsPane = (p: Page) => openPreferences(p, 'defaults', (q) => q.getByTestId('pref-runs-view'), false)
const subscriptionRows = (p: Page) => openPreferences(p, 'notifications', (q) => q.getByTestId('notif-delete-sub-runs'), false)
const tokenRows = (p: Page) => openPreferences(p, 'tokens', (q) => q.getByTestId('pat-revoke-pat-ci'))
const sessionRows = (p: Page) => openPreferences(p, 'sessions', (q) => q.getByTestId('session-revoke-ses-laptop'))
const keySlot = (p: Page) => openPreferences(p, 'connection', (q) => q.getByTestId('settings-export'))

const PREF_VIEWS: View[] = [
  { name: 'pref-defaults', open: defaultsPane },
  { name: 'pref-notifications', open: subscriptionRows },
  {
    name: 'pref-notifications-form',
    open: async (p) => {
      await subscriptionRows(p)
      await press(p, p.getByTestId('notif-create-open'), p.getByTestId('notif-form'))
      // a channel, so Subscribe is live
      await p.getByTestId('notif-channel').click()
      await p.locator('.n-base-select-option', { hasText: 'Mail' }).click()
      await expect(p.getByTestId('notif-create')).toBeEnabled()
      await settle(p, 400)
    },
  },
  {
    name: 'pref-notifications-asked',
    open: async (p) => {
      await subscriptionRows(p)
      await press(p, p.getByTestId('notif-delete-sub-runs'), p.getByTestId('notif-confirm-sub-runs'))
    },
  },
  { name: 'pref-tokens', open: tokenRows },
  {
    name: 'pref-tokens-mint',
    scope: '[data-testid="pat-mint-dialog"]',
    open: async (p) => {
      await tokenRows(p)
      await press(p, p.getByTestId('pat-mint-open'), p.getByTestId('pat-mint-dialog'))
      // a name, so Mint is live
      await p.getByTestId('pat-mint-name').fill('nightly agent')
    },
  },
  {
    name: 'pref-tokens-reveal',
    scope: '[data-testid="pat-reveal"]',
    open: async (p) => {
      await tokenRows(p)
      await press(p, p.getByTestId('pat-mint-open'), p.getByTestId('pat-mint-dialog'))
      await p.getByTestId('pat-mint-name').fill('nightly agent')
      // by the keyboard: at the base the table's 773 px widen the layout
      // viewport past the device, and the foot's verb slides under the
      // visual viewport while a pointer at it is retried; Enter on the
      // focused verb opens the reveal on either side of the pair
      await p.getByTestId('pat-mint-submit').focus()
      await p.keyboard.press('Enter')
      await expect(p.getByTestId('pat-reveal-done')).toBeVisible()
      await expect(p.getByTestId('pat-mint-dialog')).toHaveCount(0)
    },
  },
  {
    name: 'pref-tokens-asked',
    open: async (p) => {
      await tokenRows(p)
      await press(p, p.getByTestId('pat-revoke-pat-ci'), p.getByTestId('pat-confirm-pat-ci'))
    },
  },
  { name: 'pref-sessions', open: sessionRows },
  {
    name: 'pref-sessions-asked',
    open: async (p) => {
      await sessionRows(p)
      await press(p, p.getByTestId('session-revoke-ses-laptop'), p.getByTestId('session-confirm-ses-laptop'))
    },
  },
  { name: 'pref-connection', open: keySlot },
  {
    name: 'pref-connection-asked',
    open: async (p) => {
      await keySlot(p)
      await press(p, p.getByTestId('pref-reset'), p.getByTestId('pref-reset-confirm'))
      await press(p, p.getByTestId('pref-reset-layout'), p.getByTestId('pref-reset-layout-confirm'))
    },
  },
]

// ── fix-touch-floors-settings, lot 3: reports, filter groups, link types, ─
// ── spaces, virtual projects ──────────────────────────────────────────────
// Every list is answered here, in the server's own wire shape: a space, a
// link type or a report setting written into the shared world would change
// what other journeys read. A write is answered too, and reaches no server.

/** an answer to every method: the read's data, and nothing written */
const held = (data: unknown) => (route: Route) => route.fulfill({ json: { data: route.request().method() === 'GET' ? data : {} } })

const linkType = (key: string, label: string, icon: string, builtin = false) => ({ key, label, icon, hasState: builtin, builtin })

/** two member projects of a space and two of none, over the world's own */
async function stagedProjects(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/projects(\?|$)/, async (route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const res = await route.fetch()
    const body = (await res.json()) as { data: Record<string, unknown>[] }
    const own = body.data.find((p) => p.id === PROJECT)!
    const more = (id: string, spaceId: string, spaceName: string) => ({ ...own, id, name: id, spaceId, spaceName, spaceIcon: '' })
    await route.fulfill({
      response: res,
      json: {
        ...body,
        data: [
          { ...own, spaceId: '', spaceName: '' },
          more('checkout-service', 'spc_payments', 'Payments platform'),
          more('wallet', 'spc_payments', 'Payments platform'),
          more('ledger-reconciliation-nightly', '', ''),
        ],
      },
    })
  })
}

const STAGED_SPACES = [
  {
    id: 'spc_payments',
    name: 'Payments platform',
    position: 0,
    project_count: 2,
    iconUrl: 'data:image/svg+xml,%3Csvg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 8 8%22%3E%3Ccircle cx=%224%22 cy=%224%22 r=%224%22 fill=%22%23046c73%22/%3E%3C/svg%3E',
    members: [
      { project_id: 'checkout-service', name: 'checkout-service' },
      { project_id: 'wallet', name: 'wallet' },
    ],
  },
  { id: 'spc_search', name: 'Search and discovery', position: 1, project_count: 0, members: [] },
]

const STAGED_VPS = [
  {
    id: 'vp_payments',
    name: 'Payments everywhere',
    members: ['checkout-service', 'wallet'],
    predicate: 'labels.platform == web',
    spaceId: 'spc_payments',
    spaceName: 'Payments platform',
    position: 0,
  },
  { id: 'vp_nightly', name: 'Nightly', members: ['checkout-service'], predicate: '', spaceId: 'spc_payments', spaceName: 'Payments platform', position: 1 },
]

async function stageLot3(page: Page): Promise<void> {
  const settings = [
    { key: 'grouping_options', value: ['suites', 'custom:platform', 'behaviors'] },
    {
      key: 'custom_groupings',
      value: [
        { id: 'platform', name: 'Platform', icon: 'layers', levels: ['platform', 'subplatform', 'component'] },
        { id: 'team', name: 'Team ownership of the service', levels: ['team', 'squad'] },
        { id: 'release', name: 'Release train', levels: ['release', 'build'] },
      ],
    },
  ]
  const types = [
    linkType('issue', 'Issue', 'bug', true),
    linkType('requirement', 'Requirement', 'clipboard-check'),
    linkType('design', 'Design document', 'file-text'),
  ]
  const groups = [
    { id: 'fg_browsers', name: 'Browsers', position: 0 },
    { id: 'fg_environments', name: 'Environments', position: 1 },
    { id: 'fg_teams', name: 'Teams', position: 2 },
  ]
  const saved = (id: string, name: string, group: string) => ({ id, name, group, filter: 'status==failed', scope: 'project', favorite: false, owner: '' })
  const filters = [
    saved('sf_chrome', 'Chrome only', 'Browsers'),
    saved('sf_firefox', 'Firefox only', 'Browsers'),
    saved('sf_staging', 'Staging', ''),
    saved('sf_slow', 'Slow ones', ''),
  ]
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings(\?|$)/, held(settings))
  await page.route(/\/api\/v1\/projects\/[^/]+\/report\/settings(\?|$)/, held({ defaultGroupBy: 'suite' }))
  await page.route(/\/api\/v1\/projects\/[^/]+\/results\/group-by(\?|$)/, held([{ key: 'suite', label: 'Suite' }, { key: 'behaviors', label: 'Behaviors' }]))
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/label-kinds(\?|$)/, held(['platform', 'subplatform', 'component'].map((kind) => ({ kind }))))
  await page.route(
    /\/api\/v1\/projects\/[^/]+\/metrics\/settings(\?|$)/,
    held({ mode: 'auto', dims: [{ key: 'browser', class: 'identity' }, { key: 'duration_ms', class: 'breakdown' }] }),
  )
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/filter-groups(\?|$)/, held(groups))
  await page.route(/\/api\/v1\/projects\/[^/]+\/filters(\?|$)/, held(filters))
  await page.route(/\/api\/v1\/config\/link-types(\?|$)/, (route) =>
    route.fulfill({ json: { data: route.request().method() === 'GET' ? { types } : {} } }),
  )
  await page.route(/\/api\/v1\/admin\/spaces(\?|$)/, held(STAGED_SPACES))
  await page.route(/\/api\/v1\/admin\/virtual-projects(\?|$)/, held(STAGED_VPS))
  await stagedProjects(page)
}

const openLot3 = (page: Page, section: string, scope: 'project' | 'global', ready: (p: Page) => Locator, over?: (p: Page) => Promise<void>) =>
  openSettings(page, section, scope, ready, async (p) => {
    await stageLot3(p)
    await over?.(p)
  })

const reportsPage = async (p: Page): Promise<void> => {
  await openLot3(p, 'reports', 'project', (q) => q.getByTestId('report-tab-suites'))
  await expect(p.getByLabel('Column 1', { exact: true })).toBeVisible()
}
const filterPage = (p: Page) => openLot3(p, 'filters', 'project', (q) => q.getByTestId('fg-row'))
const linkPage = (p: Page) => openLot3(p, 'links', 'global', (q) => q.getByTestId('link-type-row-issue'))
const spacesPage = (p: Page) => openLot3(p, 'spaces', 'global', (q) => q.getByTestId('space-card-spc_payments'))
const virtualPage = (p: Page) => openLot3(p, 'virtual-projects', 'global', (q) => q.getByTestId('vp-edit-vp_payments'))

const LINK_PICKER = '[data-testid="link-type-iconpicker-requirement"]'

const LOT3S_VIEWS: View[] = [
  { name: 'set-reports', open: reportsPage },
  {
    name: 'set-reports-open',
    open: async (p) => {
      await reportsPage(p)
      await press(p, p.getByTestId('custom-grouping-add'), p.getByTestId('custom-grouping-hierarchy-error'))
      await press(p, p.getByTestId('mx-add-dim'), p.getByTestId('mx-dim-error-2'))
      await press(p, p.getByTestId('inherit-chain-grouping_options'), p.getByTestId('inherit-chainlist-grouping_options'))
    },
  },
  {
    name: 'set-filters',
    open: async (p) => {
      await filterPage(p)
      // filled, so Add is live
      await p.getByLabel('New group name').fill('Owners')
    },
  },
  {
    name: 'set-filters-rename',
    open: async (p) => {
      await filterPage(p)
      await press(p, p.getByRole('button', { name: 'Environments' }), p.getByLabel('Group name', { exact: true }))
    },
  },
  {
    name: 'set-filters-asked',
    open: async (p) => {
      await filterPage(p)
      await press(p, p.getByRole('button', { name: 'Delete group' }).first(), p.getByTestId('fg-confirm-fg_browsers'))
    },
  },
  { name: 'set-links', open: linkPage },
  {
    name: 'set-links-picker',
    scope: LINK_PICKER,
    open: async (p) => {
      await linkPage(p)
      await press(p, p.getByTestId('link-type-icon-requirement'), p.locator(LINK_PICKER))
    },
  },
  {
    // a refused write: the error line and its dismiss
    name: 'set-links-refused',
    staged: true,
    open: async (p) => {
      await openLot3(p, 'links', 'global', (q) => q.getByTestId('link-type-row-issue'), async (q) => {
        await q.route(/\/api\/v1\/config\/link-types(\?|$)/, (r) => (r.request().method() === 'PUT' ? r.fulfill(boom) : r.fallback()))
      })
      await press(p, p.getByRole('button', { name: 'Move Issue down' }), p.getByTestId('link-types-save-error'))
    },
  },
  {
    name: 'set-spaces',
    open: async (p) => {
      await spacesPage(p)
      // filled, so Create space is live
      await p.getByTestId('space-new-name').fill('Mobile')
    },
  },
  {
    name: 'set-spaces-rename',
    open: async (p) => {
      await spacesPage(p)
      await press(p, p.getByTestId('space-rename').first(), p.getByLabel('Rename Payments platform'))
    },
  },
  {
    name: 'set-spaces-asked',
    open: async (p) => {
      await spacesPage(p)
      await press(p, p.getByTestId('space-delete-spc_search'), p.getByTestId('space-confirm-spc_search'))
    },
  },
  {
    name: 'set-spaces-member',
    open: async (p) => {
      await spacesPage(p)
      await press(p, p.getByTestId('space-ungroup-checkout-service'), p.getByTestId('space-ungroup-confirm-checkout-service'))
    },
  },
  {
    name: 'set-spaces-move',
    open: async (p) => {
      await spacesPage(p)
      await press(p, p.getByTestId('space-move-checkout-service'), p.getByTestId('move-area-checkout-service'))
    },
  },
  {
    name: 'set-spaces-icon',
    open: async (p) => {
      await spacesPage(p)
      await press(p, p.getByTestId('space-icon-toggle-spc_payments'), p.getByTestId('space-icon-file-spc_payments'))
      // picked, so Save icon is live
      await p.getByTestId('space-icon-file-spc_payments').setInputFiles({
        name: 'mark.svg',
        mimeType: 'image/svg+xml',
        buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8" fill="#046c73"/></svg>'),
      })
      await expect(p.getByTestId('space-icon-apply')).toBeEnabled()
    },
  },
  { name: 'set-virtual', open: virtualPage },
  {
    name: 'set-virtual-new',
    open: async (p) => {
      await virtualPage(p)
      await press(p, p.getByTestId('vp-new'), p.getByTestId('vp-form'))
      await p.getByTestId('vp-form-name').fill('Release view')
    },
  },
  {
    name: 'set-virtual-edit',
    open: async (p) => {
      await virtualPage(p)
      await press(p, p.getByTestId('vp-edit-vp_payments'), p.getByTestId('vp-form'))
    },
  },
  {
    name: 'set-virtual-asked',
    open: async (p) => {
      await virtualPage(p)
      await press(p, p.getByTestId('vp-delete-vp_nightly'), p.getByTestId('vp-confirm-vp_nightly'))
    },
  },
]

// ── fix-touch-floors-settings, lot 5: detectors, export and import ──────
// The server here has no detector rows, so the registry, one row's trail,
// its preview and its activation are answered here in the server's own
// wire shape; the import's preview is answered too, so nothing is written.

const DET_STAMP = WRITTEN - 3 * DAY
const detector = (n: string, slug: string, name: string, tier: 'org' | 'space' | 'project', over: Record<string, unknown> = {}) => ({
  id: `det_01M6VZA2NM02VB4BP69${n}`,
  displayId: `DET-${n}`,
  tier,
  ownerId: tier === 'project' ? PROJECT : 'general',
  type: `js:${tier[0]}.${slug}`,
  slug,
  name,
  description: 'Keys failures by their first line',
  configSchema: '',
  activeGenerationId: 'dgn_a',
  draftGenerationId: 'dgn_d',
  activeCodeHash: '3f9a1c2b8d4e6f10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  engineVersion: 'goja-20261124180248',
  createdBy: 'user:ada',
  createdAt: DET_STAMP,
  updatedAt: DET_STAMP,
  ...over,
})

const LOT5_DETECTORS = [
  detector('JS7K3Y2', 'checkout-shapes', 'Checkout failures by shape', 'project'),
  detector('PMB1VPF', 'gateway-timeouts', 'Gateway timeouts by endpoint', 'project', { activeGenerationId: '', activeCodeHash: '' }),
  detector('ORG4MEA', 'retry-storms', 'Retry storms', 'space', { draftGenerationId: '' }),
]

const DET_CODE = 'function key(result) {\n  const r = JSON.parse(result);\n  return String(r.status);\n}\n'
/** two refused globals: two marks under the editor, one row each */
const DET_BROKEN = 'function key(result) {\n  const at = Date.now();\n  return at + Math.random();\n}\n'

const trailOf = (code: string) =>
  ['retired', 'retired', 'retired', 'retired', 'active', 'draft'].map((state, i) => ({
    id: state === 'active' ? 'dgn_a' : state === 'draft' ? 'dgn_d' : `dgn_r${i}`,
    codeHash: `${i}a1c2b8d4e6f10`,
    codeHashPrefix: `${i}a1c2b8`,
    state,
    createdBy: 'user:ada',
    createdAt: DET_STAMP + i * 3_600_000,
    code: state === 'draft' ? code : DET_CODE,
    codeBytes: code.length,
  }))

const members = (g: number, n: number) =>
  Array.from({ length: n }, (_, i) => ({ resultId: `res_01M6VZA2NM02VB4BP69G${g}M${i}ABC`, testrunId: 'run_01M6VZA2NM02VB4BP69JS7K3Y2', caseId: 'case_01M6VZA2NM02VB4BP69JS7K3Y2' }))

const previewOf = (over: Record<string, unknown> = {}) => ({
  detectorId: LOT5_DETECTORS[0]!.id,
  displayId: LOT5_DETECTORS[0]!.displayId,
  generationId: 'dgn_d',
  projectId: PROJECT,
  n: 48,
  window: 'the last 200 failures',
  baseline: 'active',
  mergeCount: 12,
  splitCount: 3,
  mismatched: false,
  errorCount: 0,
  declinedCount: 0,
  samples: Array.from({ length: 8 }, (_, g) => ({ key: `failed|AssertionError: expected ${400 + g}`, count: 6, pass: 'ordered', items: members(g, 4) })),
  ...over,
})

interface DetectorStage {
  code?: string
  preview?: { status: number; body: unknown; headers?: Record<string, string> }
}

async function stageDetectors(page: Page, stage: DetectorStage = {}): Promise<void> {
  const code = stage.code ?? DET_CODE
  await page.route(/\/api\/v1\/projects\/[^/]+\/detectors(\/[^?]*)?(\?|$)/, (route) => {
    const request = route.request()
    const [, id, verb] = /\/detectors(?:\/([^/]+))?(?:\/([^/]+))?$/.exec(new URL(request.url()).pathname) ?? []
    const row = LOT5_DETECTORS.find((d) => d.id === id)
    if (!id && request.method() === 'GET') {
      return route.fulfill({ json: { data: LOT5_DETECTORS, capabilities: { org: false, space: true, project: true, runtime: true } } })
    }
    if (row && !verb && request.method() === 'GET') return route.fulfill({ json: { data: { ...row, generations: trailOf(code) } } })
    if (row && verb === 'preview') {
      const p = stage.preview ?? { status: 200, body: { data: previewOf() } }
      return route.fulfill({ status: p.status, headers: p.headers, contentType: 'application/json', body: JSON.stringify(p.body) })
    }
    if (row && verb === 'activate') {
      return route.fulfill({ json: { data: { ...row, activeGenerationId: 'dgn_d', draftGenerationId: '' }, reseedProjects: 1, message: 'activated' } })
    }
    return route.fallback()
  })
}

const EDITOR = '[data-testid="detector-editor"]'

async function detectorSection(page: Page, stage: DetectorStage = {}): Promise<void> {
  await openSettings(page, 'detectors', 'project', (q) => q.getByTestId(`detectors-edit-${LOT5_DETECTORS[0]!.id}`), (q) => stageDetectors(q, stage))
}

/** the editor over the first row's draft, its code drawn */
async function detectorEditor(page: Page, verb: 'edit' | 'preview', stage: DetectorStage = {}): Promise<void> {
  await detectorSection(page, stage)
  await page.getByTestId(`detectors-${verb}-${LOT5_DETECTORS[0]!.id}`).click()
  await expect(page.locator(`${EDITOR} .cm-content`)).toBeVisible()
  await expect(page.getByTestId('detector-editor-trail-more')).toBeVisible()
  await settle(page, 600)
}

/** the preview's answer on screen */
async function detectorPreview(page: Page, state: string, stage: DetectorStage = {}): Promise<void> {
  await detectorEditor(page, 'preview', stage)
  await expect(page.locator(`[data-testid="detector-preview-panel"][data-state="${state}"]`)).toBeVisible()
  await settle(page, 600)
}

const IMPORT_DOC = JSON.stringify({ schema_version: 1, plane: 'global' })
const IMPORT_DIFF = {
  plane: 'global',
  counts: { 'settings.update': 1, 'settings.keep': 3, 'vars.add': 1 },
  changes: [
    { section: 'settings', key: 'retention.results.days', op: 'update', before: '90', after: '120' },
    { section: 'vars', key: 'tracker', op: 'add', after: 'https://tracker.example.com/browse/payments-nightly' },
  ],
  warnings: ['mail.smtp_password is secret: the import skips it'],
}
/** a value of three lines in its lane (220 px at most): K4 stages it between a
 *  value of one line and the pair's own of two */
const LONG_URL = 'https://tracker.example.com/browse/payments-nightly/releases/2026-12-30/'
const IMPORT_DIFF_LONG = {
  ...IMPORT_DIFF,
  changes: [IMPORT_DIFF.changes[0]!, { section: 'vars', key: 'jira', op: 'add', after: LONG_URL }, IMPORT_DIFF.changes[1]!],
}

/** the Global plane's import with its diff on screen: nothing is written */
async function importPreview(page: Page, diff: unknown = IMPORT_DIFF): Promise<void> {
  await openSettings(page, 'server', 'global', (q) => q.getByTestId('settings-export'), async (q) => {
    await q.route(/\/api\/v1\/settings\/import(\?|$)/, (route) => route.fulfill({ json: { data: diff } }))
  })
  await page.getByLabel('Import Global settings file').setInputFiles({ name: 'global-settings.json', mimeType: 'application/json', buffer: Buffer.from(IMPORT_DOC) })
  await expect(page.getByTestId('import-changes')).toBeVisible()
  await settle(page, 600)
}

const LOT5_VIEWS: View[] = [
  { name: 'set-detectors', open: (p) => detectorSection(p) },
  {
    name: 'set-detectors-asked',
    open: async (p) => {
      await detectorSection(p)
      await press(p, p.getByTestId(`detectors-delete-${LOT5_DETECTORS[0]!.id}`), p.getByTestId(`detectors-delete-confirm-${LOT5_DETECTORS[0]!.id}`))
    },
  },
  {
    name: 'set-detectors-new',
    scope: EDITOR,
    open: async (p) => {
      await detectorSection(p)
      await p.getByTestId('detectors-new').click()
      await expect(p.locator(`${EDITOR} .cm-content`)).toBeVisible()
      // a name, so Save is live; the folded fields opened
      await p.getByTestId('detector-editor-name').fill('Payment refusals')
      await p.locator(`${EDITOR} .csec-head`).click()
      await expect(p.getByTestId('detector-editor-description')).toBeVisible()
      await settle(p, 600)
    },
  },
  { name: 'set-detectors-edit', scope: EDITOR, open: (p) => detectorEditor(p, 'edit') },
  {
    name: 'set-detectors-version',
    scope: EDITOR,
    open: async (p) => {
      await detectorEditor(p, 'edit')
      await press(p, p.getByTestId('detector-editor-trail-view-dgn_a'), p.getByTestId('detector-editor-version-view'))
    },
  },
  {
    name: 'set-detectors-problems',
    scope: EDITOR,
    open: async (p) => {
      await detectorEditor(p, 'edit', { code: DET_BROKEN })
      await expect(p.getByTestId('detector-editor-diagnostic-1')).toBeVisible()
      await expect(p.getByTestId('detector-preview-problems-locate')).toBeVisible()
    },
  },
  { name: 'set-detectors-preview', scope: EDITOR, open: (p) => detectorPreview(p, 'ok') },
  {
    name: 'set-detectors-preview-failed',
    scope: EDITOR,
    open: async (p) => {
      const firstError = "detector script error (script_error): TypeError: Cannot read property 'deeper' of undefined at key (detector:3:17(11))"
      await detectorPreview(p, 'ok', { preview: { status: 200, body: { data: previewOf({ n: 8, errorCount: 8, mergeCount: 0, splitCount: 0, samples: [], firstError }) } } })
      await expect(p.getByTestId('detector-preview-failed-locate')).toBeVisible()
    },
  },
  {
    name: 'set-detectors-preview-mismatch',
    scope: EDITOR,
    staged: true,
    open: async (p) => {
      const mismatch = { ...members(0, 1)[0], orderedKey: 'failed|timeout', shuffledKey: 'failed|refused' }
      await detectorPreview(p, 'nondeterministic', {
        preview: { status: 422, body: { code: 'detector_preview_nondeterministic', message: 'the two passes differ', preview: previewOf({ mismatched: true, mismatch }) } },
      })
    },
  },
  {
    name: 'set-detectors-preview-limited',
    scope: EDITOR,
    staged: true,
    open: (p) =>
      detectorPreview(p, 'rate-limited', {
        preview: { status: 429, headers: { 'Retry-After': '600' }, body: { code: 'detector_preview_rate_limited', message: 'too many previews' } },
      }),
  },
  {
    name: 'set-detectors-activate',
    scope: '[data-testid="detector-activate-dialog"]',
    open: async (p) => {
      await detectorSection(p)
      await press(p, p.getByTestId(`detectors-activate-${LOT5_DETECTORS[0]!.id}`), p.getByTestId('detector-activate-ask'))
    },
  },
  {
    name: 'set-detectors-activated',
    scope: '[data-testid="detector-activate-dialog"]',
    open: async (p) => {
      await detectorSection(p)
      await press(p, p.getByTestId(`detectors-activate-${LOT5_DETECTORS[0]!.id}`), p.getByTestId('detector-activate-ask'))
      await press(p, p.getByTestId('detector-activate-ok'), p.getByTestId('detector-activate-result'))
    },
  },
  { name: 'set-general', open: (p) => openSettings(p, 'general', 'project', (q) => q.getByTestId('settings-export')) },
  { name: 'set-import-preview', scope: '[data-testid="import-preview"]', open: importPreview },
]

/** every view of the Settings floors, in the lots' landing order */
const VIEWS: View[] = [...SETTINGS_VIEWS, ...SETTINGS_ROUND_VIEWS, ...SETTINGS_LOT2_VIEWS, ...PREF_VIEWS, ...LOT3S_VIEWS, ...LOT5_VIEWS]

// ── J1 and J2 over the Settings and Preferences views ───────────────────

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const view of VIEWS) {
      if (view.widths && !view.widths.includes(size.width)) continue
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`J1 J2 @pair ${view.name} ${theme} ${size.width}`, async ({ page, clean }) => {
          await sweepCell(page, clean, view, theme, size, PINS)
        })
      }
    }
  })
}

// ── fix-touch-floors-settings, lot 1: a table that does not fit is rows ──

interface Rows {
  /** how far the document and the main region reach past themselves */
  over: number
  mainOver: number
  faults: string[]
  /** how many lines of a name cell wrapped under its first */
  wrapped: number
  /** the fact lines read: a line for each other column */
  tables: { heads: string[]; rows: number; facts: { row: number; col: number; word: string; value: string; field: boolean; chips: boolean }[] }[]
}

/** runs in the page: every marked table of the main region that is ROWS at
 *  this width, read as rows (R1). A marked table that stays a table at this
 *  width (the property keys at 820, beside Label kinds' rows) is K4's */
function readRows(): Rows {
  const main = document.getElementById('main')!
  const faults: string[] = []
  let wrapped = 0
  const probe = document.body.appendChild(document.createElement('span'))
  probe.style.cssText = 'color: var(--color-text-muted); font-family: var(--tor-font-ui)'
  const muted = getComputedStyle(probe).color
  const sans = getComputedStyle(probe).fontFamily
  probe.remove()
  const tables = [...main.querySelectorAll('table.tor-tbl-rows')]
    .filter((table) => getComputedStyle(table).display === 'block')
    .map((table, t) => {
    const heads = [...table.querySelectorAll('thead th')].map((th) => ({ text: (th.textContent ?? '').trim(), sr: !!th.querySelector('.tor-sr') }))
    const at = `table ${t}`
    const roles = [['thead, tbody', 'rowgroup'], ['tr', 'row'], ['th', 'columnheader'], ['td', 'cell']] as const
    if (table.getAttribute('role') !== 'table') faults.push(`${at}: the role table is not written`)
    for (const [sel, role] of roles) {
      const bare = [...table.querySelectorAll(sel)].filter((el) => el.getAttribute('role') !== role).length
      if (bare) faults.push(`${at}: ${bare} of ${sel} without the written role ${role}`)
    }
    const head = table.querySelector('thead')!.getBoundingClientRect()
    if (head.width > 1.5 || head.height > 1.5) faults.push(`${at}: the head row stands in view (${head.width}x${head.height})`)
    const asking = !!table.querySelector('.confirm-row')
    const facts: Rows['tables'][number]['facts'] = []
    const rows = [...table.querySelectorAll<HTMLElement>(':scope > tbody > tr')]
    rows.forEach((tr, i) => {
      const row = tr.getBoundingClientRect()
      const cells = [...tr.querySelectorAll<HTMLElement>(':scope > td')]
      if (getComputedStyle(tr).borderBottomWidth !== '1px') faults.push(`${at} row ${i}: the row draws no hairline`)
      if (cells.length === 1) {
        const w = cells[0]!.getBoundingClientRect().width
        if (Math.abs(w - row.width) > 1) faults.push(`${at} row ${i}: the full line is ${w} of ${row.width}`)
        return
      }
      let factTop = Infinity
      let factFoot = row.top
      let name: DOMRect | undefined
      const verbs: { td: HTMLElement; line: boolean }[] = []
      cells.forEach((td, c) => {
        const h = heads[c]!
        const where = `${at} row ${i} ${h.text}`
        const s = getComputedStyle(td)
        if (s.borderBottomWidth !== '0px' || s.paddingTop !== '0px' || s.paddingRight !== '0px') faults.push(`${where}: the cell keeps its own hairline or padding`)
        const box = td.getBoundingClientRect()
        if (box.right > row.right + 0.5) faults.push(`${where}: the cell ends ${box.right - row.right} past its row`)
        // each table says which cell is which by its shared class (the name,
        // a verb or the verbs, a fact line); a cell under a column hidden
        // from the eye that is none of them (a walk order, Label kinds'
        // order arrows) is neither read nor drawn. Lot 4's reader named the
        // head's word too (Name, Event): both read the same marked cells
        const shared = td.classList
        if (shared.contains('tor-cell-name') || h.text === 'Name' || h.text === 'Event') {
          name = box
          // what wraps under the name starts at the name's own edge (a text verb
          // that pulls itself left by its own padding is read where it was pulled from)
          const parts = [...td.children].map((e) => {
            const r = e.getBoundingClientRect()
            return { top: r.top, bottom: r.bottom, right: r.right, left: r.left - Math.min(0, parseFloat(getComputedStyle(e).marginLeft)) }
          })
          parts.forEach((part, k) => {
            // nothing of a name cell runs past it (a field of a fixed width lay under the status)
            if (part.right > box.right + 0.5) faults.push(`${where}: a child ends ${Math.round(part.right - box.right)} past the name cell`)
            if (!k || part.top < parts[k - 1]!.bottom - 1) return
            wrapped++
            if (Math.abs(part.left - box.left) > 1) faults.push(`${where}: a wrapped line starts ${part.left - box.left} in`)
          })
          // a kind is the word the reader looks for: it stands on one line
          const kind = td.querySelector('.kind')
          if (kind) {
            const word = document.createRange()
            word.selectNodeContents(kind)
            const lines = new Set([...word.getClientRects()].map((q) => Math.round(q.top))).size
            if (lines > 1) faults.push(`${where}: "${kind.textContent}" breaks over ${lines} lines`)
          }
          return
        }
        if (shared.contains('tor-cell-verb') || shared.contains('tor-cell-verbs')) {
          // a verb's cell may hold no button (Label kinds' status stands at the name's right);
          // the class says which it is: ONE verb at the name's right, or a last line (a line
          // holds one verb too while a form takes the others, or by the row's nature: Label kinds'
          // status stands at the name's right)
          if (td.querySelector('button')) verbs.push({ td, line: shared.contains('tor-cell-verbs') })
          // a status in the verb's place stands at the row's right, on the name's line or under it
          else if (shared.contains('tor-cell-verb') && td.querySelector('.status') && Math.abs(box.right - row.right) > 1) {
            faults.push(`${where}: the status ends ${Math.round(row.right - box.right)} short of the row's right`)
          }
          return
        }
        if (h.sr) return
        // an empty cell under a visible head is nothing to read (Label kinds' Actions of a default kind);
        // an empty fact line takes no line, yet keeps its cell in the tree (never display: none)
        if (!td.textContent?.trim() && !td.children.length) {
          if (s.display === 'none') faults.push(`${where}: the empty cell left the tree`)
          else if (shared.contains('tor-cell-fact') && box.width > 1.5 && box.height > 1.5) faults.push(`${where}: a column word beside an empty value`)
          return
        }
        if (!shared.contains('tor-cell-fact')) {
          faults.push(`${where}: the cell is neither the name, a verb nor a fact line`)
          return
        }
        const before = getComputedStyle(td, '::before')
        if (!before.content.startsWith(`"${h.text}"`)) faults.push(`${where}: no column word before the value (${before.content})`)
        else if (before.color !== muted || before.fontFamily !== sans) faults.push(`${where}: the word wears ${before.color} ${before.fontFamily}`)
        // the value's parts are the fact line's children: they stand one under another from one
        // edge. ONE wrapper is ONE part, whatever lays out its contents (the shared `tor-cell-chips`;
        // lot 4's `.chips` and `.flow` in My tokens, whose chips and dates flow inside it): the
        // reader does not look inside a wrapper, so a table's own flowing wrapper is no fault
        const valueParts = [...td.children]
        const lefts = valueParts.map((e) => e.getBoundingClientRect()).filter((q) => q.width > 1).map((q) => Math.round(q.left))
        if (new Set(lefts).size > 1) faults.push(`${where}: the value's parts start at ${lefts.join(' and ')}`)
        const range = document.createRange()
        range.selectNodeContents(td)
        const drawn = [...range.getClientRects()].filter((q) => q.width > 1 && q.height > 1)
        if (drawn.length) {
          const left = Math.min(...drawn.map((q) => q.left))
          const right = Math.max(...drawn.map((q) => q.right))
          if (left < box.left + 95) faults.push(`${where}: the value starts ${left - box.left} in, not past the word's lane`)
          if (right > box.right + 0.5) faults.push(`${where}: the value ends ${right - box.right} past its cell`)
        }
        const field = td.querySelector('input')
        if (field && Math.abs(field.getBoundingClientRect().right - box.right) > 1) faults.push(`${where}: the field leaves ${box.right - field.getBoundingClientRect().right} of its lane`)
        // the chips' wrapper (R2, Label kinds): a chip that wraps starts under the first chip, never under the word
        const chips = td.querySelector('.tor-cell-chips')
        if (chips) {
          const first = chips.firstElementChild?.getBoundingClientRect()
          for (const chip of chips.children) {
            const b = chip.getBoundingClientRect()
            if (first && b.top > first.top + 1 && Math.abs(b.left - first.left) > 1) {
              faults.push(`${where}: a wrapped chip starts ${Math.round(b.left - first.left)} from the first chip's edge`)
            }
          }
        }
        factTop = Math.min(factTop, box.top)
        factFoot = Math.max(factFoot, box.bottom)
        // the value as a reader hears it: a field's own value, or the cell's parts joined (two
        // lines of a cell read “…3 distinct 3 distinct values…”, never "distinct3"); where the cell
        // holds ONE wrapper of parts (Confidence's two, in one block), the parts are joined. The
        // name looks inside that wrapper as before; the parts check above does not
        const only = td.children.length === 1 ? td.children[0]! : null
        const inner = only && !only.classList.contains('tor-cell-chips') && only.children.length > 1 && [...only.childNodes].every((n) => n.nodeType !== 3 || !n.textContent?.trim()) ? [...only.children] : null
        const said = inner ?? [...td.childNodes]
        const value = field?.value ?? said.map((n) => (n.textContent ?? '').trim()).filter(Boolean).join(' ')
        facts.push({ row: i, col: c, word: h.text, value: value.replace(/\s+/g, ' ').trim(), field: !!field, chips: !!chips })
      })
      if (!name) faults.push(`${at} row ${i}: no name`)
      else if (name.top > factTop) faults.push(`${at} row ${i}: the name is not the first line`)
      // where the verbs stand, read at rest: a question takes a verb away
      if (asking || !name) return
      for (const { td, line } of verbs) {
        const cell = td.getBoundingClientRect()
        const buttons = [...td.querySelectorAll('button')].map((b) => b.getBoundingClientRect())
        const first = buttons[0]!
        const last = buttons[buttons.length - 1]!
        // a verb stands inside its own cell: a cell rule that wins (its width,
        // its padding) would push the verb over its neighbour
        if (buttons.some((b) => b.left < cell.left - 0.5 || b.right > cell.right + 0.5 || b.top < cell.top - 0.5 || b.bottom > cell.bottom + 0.5)) {
          faults.push(`${at} row ${i}: a verb stands outside its cell`)
        }
        if (buttons.length === 1 && !line) {
          const mid = first.top + first.height / 2
          if (mid < name.top - 1 || mid > name.bottom + 1 || Math.abs(last.right - row.right) > 1) faults.push(`${at} row ${i}: the single verb is not at the name's right`)
        } else if (first.top < factFoot - 0.5 || Math.abs(first.left - row.left) > 1) {
          faults.push(`${at} row ${i}: the verbs are not a last line from the left`)
        }
      }
    })
    return { heads: heads.map((h) => h.text), rows: rows.length, facts }
  })
  return {
    over: document.documentElement.scrollWidth - innerWidth,
    mainOver: main.scrollWidth - main.clientWidth,
    faults,
    wrapped,
    tables,
  }
}

const SERVER_VIEWS = ['set-server', 'set-server-asked']
const RULE_DIALOG = 'set-milestones-delete'
/** the views that hold a marked table, and where each is rows: lot 1's five
 *  at 640 and below (Server's below 1024); lot 2's three at 640 and below
 *  (Label kinds' below 1024, the property keys' table staying a table at 820) */
const ROWS_VIEWS: { view: View; early: boolean }[] = [
  ...SETTINGS_VIEWS.filter((v) => v.name !== RULE_DIALOG).map((view) => ({ view, early: SERVER_VIEWS.includes(view.name) })),
  ...SETTINGS_LOT2_VIEWS.filter((v) => SETTINGS_LOT2_LABELS.includes(v.name)).map((view) => ({ view, early: true })),
]

for (const width of [320, 390, 820]) {
  test.describe(`settings rows at ${width}`, () => {
    test.use({ viewport: { width, height: width > 640 ? 1180 : 844 }, hasTouch: true, isMobile: true })

    // K3 (and K7 at 320): the views whose tables are rows at this width
    for (const { view } of ROWS_VIEWS.filter((r) => width <= 640 || r.early)) {
      test(`K3 K7 ${view.name} ${width}: the table is rows`, async ({ page, clean }) => {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        await view.open(page)
        await coarse(page)
        const read = await page.evaluate(readRows)
        clean(`${view.name} ${width}`)
        expect.soft({ document: read.over > 0 ? read.over : 0, main: read.mainOver }, 'nothing scrolls sideways').toEqual({ document: 0, main: 0 })
        expect(read.tables.length, 'the view holds a table').toBeGreaterThan(0)
        expect.soft(read.faults, 'the rows').toEqual([])
        // the reading above is empty unless a chip did wrap: at 320 one does
        if (width === 320 && view.name === 'set-server') expect(read.wrapped, 'a chip wraps under its name').toBeGreaterThan(0)
        for (const [t, table] of read.tables.entries()) {
          const node = page.locator('#main table').nth(t)
          const named = page.locator('#main').getByRole('table').nth(t)
          await expect.soft(named.getByRole('columnheader'), 'the column heads by role').toHaveCount(table.heads.length, { timeout: 1_000 })
          await expect.soft(named.getByRole('row'), 'the rows by role').toHaveCount(table.rows + 1, { timeout: 1_000 })
          for (const fact of table.facts) {
            const cell = node.locator(':scope > tbody > tr').nth(fact.row).locator(':scope > td').nth(fact.col)
            if (!fact.value) continue
            // a cell's name is its value alone: the column's word comes from the head
            if (fact.field || fact.chips) await expect.soft(cell).not.toHaveAccessibleName(new RegExp(`^${fact.word}\\b`), { timeout: 500 })
            else await expect.soft(cell).toHaveAccessibleName(fact.value, { timeout: 500 })
          }
        }
      })
    }

    // K9: verbs that wrap to a second line keep their taps, and leave the
    // fact line's verb above and the row below theirs. No staged row wraps by
    // itself (four verbs take 253 of 254 px): the cell is narrowed
    if (width === 320) {
      test(`K9 set-milestones ${width}: wrapped verbs take no neighbour's tap`, async ({ page, clean }) => {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        await projectRuleRows(page)
        await coarse(page)
        await narrowVerbs(page)
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="ms-table"]', owed: [], pins: [] })
        const live = readings.filter((r) => !r.exempt)
        expect(live.length, 'the sweep read the table').toBeGreaterThan(10)
        expect.soft(live.filter(short).map(told), 'J1: under the floor').toEqual([])
        expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), 'J2: a neighbour takes a point of the paint').toEqual([])
        clean('wrapped verbs')
      })
    }

    // lot 2, the delta's "Two lines of small controls": a kind's offers wrap
    // (at 320 by themselves; the cell narrows their box until they do), the
    // fourth starts under the first, and every offer keeps its taps
    if (width <= 390) {
      test(`K10 set-labels ${width}: two lines of offers keep their taps`, async ({ page, clean }) => {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
        await coarse(page)
        await wrapOffers(page)
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="lk-row"]', owed: [], pins: [] })
        const live = readings.filter((r) => !r.exempt)
        expect(live.length, 'the sweep read the row').toBeGreaterThan(4)
        expect.soft(live.filter(short).map(told), 'J1: under the floor').toEqual([])
        expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), 'J2: a neighbour takes a point of the paint').toEqual([])
        clean('the offers wrapped')
      })
    }

    // lot 2, the delta's "Two verbs of one entry": a key's Confirm and Hide,
    // their cell narrowed at runtime until they wrap, keep their taps
    if (width === 390) {
      test(`K11 set-labels ${width}: a key's wrapped verbs take no neighbour's tap`, async ({ page, clean }) => {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
        await coarse(page)
        await narrowKeyVerbs(page)
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="pt-row-build"]', owed: [], pins: [] })
        const live = readings.filter((r) => !r.exempt)
        expect(live.length, 'the sweep read the two verbs').toBeGreaterThan(1)
        expect.soft(live.filter(short).map(told), 'J1: under the floor').toEqual([])
        expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), 'J2: a neighbour takes a point of the paint').toEqual([])
        clean('the verbs wrapped')
      })
    }

    // K4: at 820 the other tables keep their head row and do not scroll
    if (width === 820) {
      for (const { view } of ROWS_VIEWS.filter((r) => !r.early || SETTINGS_LOT2_LABELS.includes(r.view.name))) {
        test(`K4 ${view.name} 820: a table that fits stays a table`, async ({ page, clean }) => {
          await page.emulateMedia({ reducedMotion: 'reduce' })
          await view.open(page)
          await coarse(page)
          const read = await page.evaluate(() => {
            const main = document.getElementById('main')!
            // every table that is a table at this width (lot 2's labels views hold one that is rows beside two that stay)
            const tables = [...main.querySelectorAll('table')].filter((t) => getComputedStyle(t).display === 'table')
            const heads = tables.map((h) => h.querySelector('thead')!)
            return {
              over: Math.max(0, document.documentElement.scrollWidth - innerWidth),
              mainOver: main.scrollWidth - main.clientWidth,
              heads: heads.map((h) => `${getComputedStyle(h).display} ${h.getBoundingClientRect().height > 10 ? 'in view' : 'out of view'}`),
              // the hairline is the row's own: 44 and 1
              rows: tables.flatMap((t) => [...t.querySelectorAll('tbody tr')].map((tr) => Math.round(tr.getBoundingClientRect().height * 10) / 10)),
            }
          })
          clean(`${view.name} 820`)
          expect.soft(read.heads.length, 'the view holds a table').toBeGreaterThan(0)
          expect.soft(read.heads.filter((h) => h !== 'table-header-group in view'), 'every head row in view').toEqual([])
          expect.soft({ document: read.over, main: read.mainOver }, 'nothing scrolls sideways').toEqual({ document: 0, main: 0 })
          // R2: above the tier a table's rows stand at least 45 under a coarse pointer
          expect.soft(read.rows.filter((h) => h < 45), 'every row at least 45 tall under a coarse pointer').toEqual([])
        })
      }
    }
  })
}

// K5: a real tap 1 px inside the band's edge, outside the paint, acts
for (const size of WIDTHS) {
  test.describe(`settings rows at ${size.width}, the taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K5 ${size.width}: a tap in a runtime setting's Delete band asks`, async ({ page, clean }) => {
      await serverRows(page)
      await tapBand(page, page.getByTestId('global-del-retention.results.days'))
      await expect(page.getByTestId('global-confirm-retention.results.days')).toBeVisible()
      clean('the question')
    })

    test(`K5 ${size.width}: a tap in a milestone rule's On band turns it off`, async ({ page, clean }) => {
      await projectRuleRows(page)
      const toggle = page.getByTestId('ms-toggle-pr-train')
      await expect(toggle).toHaveText('On')
      await tapBand(page, toggle)
      await expect(toggle).toHaveText('Off')
      clean('the rule off')
    })

    // lot 2: an offer toggles, "all layers" opens
    test(`K5 ${size.width}: a tap in an offer's band toggles it`, async ({ page, clean }) => {
      await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
      const offer = page.getByTestId('lk-severity-useTree')
      await expect(offer).toHaveAttribute('aria-pressed', 'true')
      await tapBand(page, offer)
      await expect(offer).toHaveAttribute('aria-pressed', 'false')
      clean('the offer off')
    })

    test(`K5 ${size.width}: a tap in "all layers"'s band opens the chain`, async ({ page, clean }) => {
      await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
      await tapBand(page, page.getByTestId('inherit-chain-cases.version_label'))
      await expect(page.getByTestId('inherit-chainlist-cases.version_label')).toBeVisible()
      clean('the chain open')
    })
  })
}

// ── fix-touch-floors-settings, lot 2: the fix round ─────────────────────

/** KINDS with the long value types on the named kinds, the named hidden one
 *  holding the longest word ("commit hash") */
const TYPED_KINDS: LabelKind[] = KINDS.map((k) => ({
  ...k,
  type: (({ severity: 'int', epic: 'semver', component: 'commit' }) as Record<string, LabelKind['type']>)[k.kind] ?? k.type,
}))

/** a kind's row in Label kinds, by its status cell's test id */
const kindRow = (page: Page, kind: string): Locator => page.locator('[data-testid="lk-row"]').filter({ has: page.getByTestId(`lk-status-${kind}`) })
const KIND_TABLE = 'table:has([data-testid="lk-row"])'

/** J1 and J2 over one scope (the document when null) */
async function sweepWhole(page: Page, scope: string | null, least: number): Promise<void> {
  const readings = await page.evaluate(readControls, { sel: CONTROLS, scope, owed: [], pins: [] })
  const live = readings.filter((r) => !r.exempt)
  expect(live.length, 'the sweep read the controls').toBeGreaterThan(least)
  expect.soft(live.filter(short).map(told), 'J1: under the floor').toEqual([])
  expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), 'J2: a neighbour takes a point of the paint').toEqual([])
}

/** runs in the page: the open rename field, measured. Every one of 25 points
 *  inside its paint answers the field itself: a status over its end is no
 *  control, so J2 cannot see it */
function readNameField(input: Element): { width: number; misses: string[]; onStatus: boolean } {
  input.scrollIntoView({ block: 'center', inline: 'center' })
  const r = input.getBoundingClientRect()
  const misses: string[] = []
  for (const fx of [0.02, 0.25, 0.5, 0.75, 0.98]) {
    for (const fy of [0.08, 0.3, 0.5, 0.7, 0.92]) {
      const h = document.elementFromPoint(r.left + r.width * fx, r.top + r.height * fy)
      if (h !== input) misses.push(`${fx}/${fy}: ${h ? `${h.tagName.toLowerCase()}.${h.getAttribute('class')}` : 'nothing'}`)
    }
  }
  const s = input.closest('tr')!.querySelector('.status')!.getBoundingClientRect()
  return { width: Math.round(r.width), misses, onStatus: r.left < s.right && s.left < r.right && r.top < s.bottom && s.top < r.bottom }
}

for (const width of [320, 390]) {
  test.describe(`settings rows, the fix round at ${width}`, () => {
    test.use({ viewport: { width, height: 844 }, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    // K12: a kind's rename field lies in its own lane, at a usable width
    for (const [who, kind] of [['a default kind', 'epic'], ['the draft', 'layer']] as const) {
      test(`K12 set-labels-edit ${width}: ${who}'s name field is whole`, async ({ page, clean }) => {
        const field = page.getByLabel('Display name', { exact: true })
        if (kind === 'epic') {
          await SETTINGS_LOT2_VIEWS.find((v) => v.name === 'set-labels-edit')!.open(page)
        } else {
          await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
          await press(page, kindRow(page, kind).locator('button.rename'), field)
        }
        await coarse(page)
        const read = await field.evaluate(readNameField)
        expect.soft(read.misses, 'every point of the field answers the field').toEqual([])
        expect.soft(read.onStatus, 'the field and the status do not overlap').toBe(false)
        expect.soft(read.width, 'the field is at least 120 wide').toBeGreaterThanOrEqual(120)
        const past = await page.locator('[data-testid="lk-row"] td.kindcell').evaluateAll((cells) =>
          cells.flatMap((td) => {
            const box = td.getBoundingClientRect()
            return [...td.children].filter((c) => c.getBoundingClientRect().right > box.right + 0.5).map((c) => `${c.getAttribute('class')} by ${Math.round(c.getBoundingClientRect().right - box.right)}`)
          }),
        )
        expect.soft(past, 'no child of a name cell runs past it').toEqual([])
        await sweepWhole(page, null, 20)
        clean(`K12 ${width}`)
      })
    }

    // K13: a label value type's select says its type whole, closed and open (the
    // menu takes the select's width, so a narrow select cuts every option)
    test(`K13 set-labels ${width}: the label value types' select cuts no type`, async ({ page, clean }) => {
      // and a kind longer than its column gives way before the select does
      const longKind = TYPED_KINDS.map((k) => (k.kind === 'squad' ? { ...k, kind: 'acceptance_criteria_ownership' } : k))
      for (const [world, kinds] of [['every kind text', KINDS], ['the long types', TYPED_KINDS], ['a long kind', longKind]] as const) {
        await labelsPage(page, false, (q) => q.getByTestId('pt-labels'), kinds)
        await coarse(page)
        const selects = page.locator('table.labeltypes .n-base-selection')
        const closed = await selects.evaluateAll((els) =>
          els.map((el) => {
            const content = el.querySelector('.n-base-selection-input__content') ?? el.querySelector('.n-base-selection-input')!
            const range = document.createRange()
            range.selectNodeContents(content)
            const ink = range.getBoundingClientRect()
            let past = 0
            for (let a: Element | null = content; a && el.contains(a); a = a.parentElement) {
              const s = getComputedStyle(a)
              if (s.overflowX === 'visible') continue
              past = Math.max(past, ink.right - (a.getBoundingClientRect().right - parseFloat(s.paddingRight)))
            }
            return { type: content.textContent?.trim() ?? '', width: Math.round(el.getBoundingClientRect().width), cut: past > 0.5 ? Math.round(past) : 0 }
          }),
        )
        expect(closed.map((r) => r.type), `${world}: the staged types stand`).toEqual(kinds.map((k) => ({ text: 'text', int: 'integer', semver: 'semver', commit: 'commit hash' } as Record<string, string>)[k.type ?? 'text']))
        expect.soft(closed.filter((r) => r.cut).map((r) => `${r.type}: cut by ${r.cut} in ${r.width}`), `${world}: no chosen type is cut`).toEqual([])
        await selects.first().click()
        const options = page.locator('.n-base-select-menu .n-base-select-option__content')
        await expect(options).toHaveCount(7)
        await settle(page, 300)
        const open = await options.evaluateAll((els) => els.map((o) => ({ type: o.textContent?.trim() ?? '', over: o.scrollWidth - o.clientWidth })))
        console.log(`K13 ${width} ${world}: closed ${JSON.stringify(closed)} open ${JSON.stringify(open)}`)
        expect.soft(open.filter((o) => o.over > 0).map((o) => `${o.type}: cut by ${o.over}`), `${world}: no option of the open menu is cut`).toEqual([])
        expect.soft(await page.evaluate(() => document.getElementById('main')!.scrollWidth - document.getElementById('main')!.clientWidth), `${world}: nothing scrolls sideways`).toBe(0)
        await page.unrouteAll({ behavior: 'ignoreErrors' })
      }
      clean(`K13 ${width}`)
    })

    // K15: "Offered as" stands beside the FIRST line of its chips. The word is
    // generated content: its box is read from the engine (CDP)
    test(`K15 set-labels ${width}: the column's word stands beside the first line of offers`, async ({ page, clean }) => {
      await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
      await coarse(page)
      const chips = await page.locator('[data-testid="lk-row"] td.offers').evaluateAll((cells) =>
        cells.map((td) => {
          const buttons = [...td.querySelectorAll('button')]
          const range = document.createRange()
          range.selectNodeContents(buttons[0]!)
          const ink = range.getBoundingClientRect()
          return { lines: new Set(buttons.map((b) => Math.round(b.getBoundingClientRect().top))).size, mid: ink.top + ink.height / 2 + scrollY, cell: td.getBoundingClientRect().top + scrollY }
        }),
      )
      expect(Math.max(...chips.map((c) => c.lines)), 'some offers stand on two lines').toBeGreaterThan(1)
      const cdp = await page.context().newCDPSession(page)
      const { root } = await cdp.send('DOM.getDocument', { depth: -1, pierce: true })
      type Node = typeof root
      const words: Node[] = []
      const seek = (n: Node): void => {
        if (n.attributes?.includes('Offered as')) words.push(...(n.pseudoElements ?? []).filter((p) => p.pseudoType === 'before'))
        for (const c of n.children ?? []) seek(c)
      }
      seek(root)
      expect(words.length, "each cell's word was found").toBe(chips.length)
      const off: string[] = []
      for (const [i, w] of words.entries()) {
        const { model } = await cdp.send('DOM.getBoxModel', { nodeId: w.nodeId })
        const scrolled = await page.evaluate(() => scrollY)
        const mid = (model.content[1]! + model.content[5]!) / 2 + scrolled
        if (Math.abs(mid - chips[i]!.mid) > 2) off.push(`kind ${i}: the word ${Math.round(mid - chips[i]!.cell)} down, the first chip ${Math.round(chips[i]!.mid - chips[i]!.cell)}`)
      }
      expect.soft(off, "the word's line is the first chip's").toEqual([])
      clean(`K15 ${width}`)
    })
  })
}

// K16: a named kind's display name stands 8 from its kind, and at the cell's
// own edge when it wraps under it (its text, not its pulled box)
for (const width of [320, 390, 820]) {
  test.describe(`settings rows, the fix round at ${width}, the display name`, () => {
    test.use({ viewport: { width, height: width > 640 ? 1180 : 844 }, hasTouch: true, isMobile: true })

    test(`K16 set-labels ${width}: the display name keeps its edge and its one gap`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
      await coarse(page)
      const read = await page.locator('[data-testid="lk-row"] td.kindcell:has(.displayname)').evaluateAll((cells) =>
        cells.map((td) => {
          const ink = (el: Element): DOMRect => {
            const range = document.createRange()
            range.selectNodeContents(el)
            return range.getBoundingClientRect()
          }
          const kind = ink(td.querySelector('.kind')!)
          const name = ink(td.querySelector('.displayname')!)
          const wrapped = name.top >= kind.bottom - 1
          return { kind: td.querySelector('.kind')!.textContent ?? '', wrapped, gap: Math.round(wrapped ? name.left - td.getBoundingClientRect().left : name.left - kind.right) }
        }),
      )
      console.log(`K16 ${width}: ${JSON.stringify(read)}`)
      expect(read.length, 'the two named kinds').toBe(2)
      expect.soft(read.filter((r) => !r.wrapped && Math.abs(r.gap - 8) > 1), 'on its line, 8 from the kind').toEqual([])
      expect.soft(read.filter((r) => r.wrapped && Math.abs(r.gap) > 1), "wrapped, its text starts at the cell's edge").toEqual([])
      if (width === 320) expect(read.filter((r) => r.wrapped).length, 'one name wraps under its kind').toBeGreaterThan(0)
      clean(`K16 ${width}`)
    })
  })
}

// K14: from 1024 under touch the second rail is back and the pane narrower than
// at 820: the offers stand on lines that keep the chips' room, inside their row.
// At 1024 Label kinds follows its card's room (openspec
// fix-settings-small-defects, R4): 512 px, under the table's line (664), so the
// table is ROWS there and its four offers stand on one line inside the row;
// 1180 (668 of room) and 1366 stay tables, their offers on two lines or more
for (const size of [{ width: 1024, height: 768 }, { width: 1180, height: 820 }, { width: 1366, height: 1024 }]) {
  test.describe(`settings tables with touch at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    test(`K14 set-labels ${size.width}: the offers keep their room`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
      await coarse(page)
      const read = await page.locator('[data-testid="lk-row"]').evaluateAll((rows) =>
        rows.map((tr) => {
          const row = tr.getBoundingClientRect()
          const offers = [...tr.querySelectorAll('td.offers button')].map((b) => b.getBoundingClientRect())
          const tops = [...new Set(offers.map((b) => Math.round(b.top)))].sort((a, b) => a - b)
          return {
            row: Math.round(row.height),
            lines: tops.length,
            apart: tops.length > 1 ? Math.round(tops[1]! - tops[0]! - offers[0]!.height) : 0,
            tall: [...new Set(offers.map((b) => Math.round(b.height * 10) / 10))],
            out: offers.filter((b) => b.top < row.top - 0.5 || b.bottom > row.bottom + 0.5).length,
          }
        }),
      )
      const main = await page.evaluate(() => {
        const m = document.getElementById('main')!
        const table = document.querySelector('[data-testid="lk-row"]')!.closest('table')!
        return { pane: m.clientWidth, over: m.scrollWidth - m.clientWidth, table: Math.round(table.getBoundingClientRect().width), form: getComputedStyle(table).display }
      })
      console.log(`K14 ${size.width}: ${JSON.stringify(main)} ${JSON.stringify(read)}`)
      if (size.width === 1024) {
        expect(main.form, 'the table is rows at 1024, under the room\'s line').toBe('block')
        expect(read.map((r) => r.lines), 'the offers stand on one line, inside their rows').toEqual(read.map(() => 1))
      } else if (size.width < 1200) {
        expect(Math.max(...read.map((r) => r.lines)), 'the offers stand on two lines or more').toBeGreaterThan(1)
      }
      expect.soft(read.flatMap((r) => r.tall).filter((h) => Math.abs(h - 22) > 0.6), 'each offer painted 22 tall').toEqual([])
      expect.soft(read.map((r) => r.out), "every offer inside its own row's box").toEqual(read.map(() => 0))
      await sweepWhole(page, KIND_TABLE, 20)
      clean(`K14 ${size.width}`)
    })
  })
}

// ── E1: the shots the first pair did not reach (under TOR_TF_PAIRS alone) ──

for (const width of PAIRS ? [320, 390, 820] : []) {
  test.describe(`settings rows evidence at ${width}, the value types`, () => {
    // tall, so the whole section stands in view (the pair's 2,600 stopped inside it)
    test.use({ viewport: { width, height: 4800 }, hasTouch: true, isMobile: true })

    for (const theme of ['light', 'dark'] as const) {
      test(`E1 @pair value-types ${theme} ${width}`, async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await labelsPage(page, false, (q) => q.getByTestId('pt-registry'), TYPED_KINDS)
        const shoot = async (name: string, target: Locator): Promise<void> => {
          const write = await keep(page, `${name}-${theme}-${width}`, undefined, target)
          write([], await page.evaluate(readEvidence))
        }
        await shoot('e1-keys', page.getByTestId('pt-registry'))
        await shoot('e1-labeltypes', page.getByTestId('pt-labels'))
        await press(page, page.getByTestId('pt-edit-version'), page.getByTestId('pt-editor'))
        await shoot('e1-keys-editor', page.getByTestId('pt-registry'))
      })
    }
  })
}

/** the server's version is the one build stamp on these screens (About's
 *  line and the rail's foot): written over before a shot, so a pair's sums
 *  compare */
const maskStamp = (page: Page) =>
  page.evaluate(() => document.querySelectorAll('.about dd.tor-mono, .nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))

// the offers from 1024 under touch, shot (K14's sizes, tall)
for (const width of PAIRS ? [1024, 1180] : []) {
  test.describe(`settings rows evidence with touch at ${width}`, () => {
    test.use({ viewport: { width, height: 1500 }, hasTouch: true, isMobile: true })

    for (const theme of ['light', 'dark'] as const) {
      test(`E1 @pair offers ${theme} ${width}`, async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
        await maskStamp(page)
        const write = await keep(page, `offers-${theme}-${width}`)
        write(await page.evaluate(readControls, { sel: CONTROLS, scope: KIND_TABLE, owed: [], pins: [] }), await page.evaluate(readEvidence))
      })
    }
  })
}

// a ring reached by the keyboard on a row's verb, on an offer of the second
// line and on a segment: shot first, then read whole
for (const at of PAIRS ? ['verb', 'offer', 'segment'] : []) {
  test.describe(`settings rows evidence, the ${at}'s ring`, () => {
    test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })

    test(`E1 @pair focus-${at} light 390`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
      await pinClock(page)
      await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
      // the radio group is one tab stop: it is entered backwards from the chain verb after it
      const [from, to, key] =
        at === 'verb'
          ? [kindRow(page, 'layer').getByRole('button', { name: 'Move down' }), kindRow(page, 'layer').locator('button.rename'), 'Tab']
          : at === 'offer'
            ? [page.getByTestId('lk-story-useFacet'), page.getByTestId('lk-story-useCase'), 'Tab']
            : [page.getByTestId('inherit-chain-cases.version_label'), page.getByTestId('inherit-mode-cases.version_label'), 'Shift+Tab']
      await (from as Locator).focus()
      await page.keyboard.press(key as string)
      await expect(to as Locator).toBeFocused()
      await (to as Locator).evaluate((el) => el.scrollIntoView({ block: 'center' }))
      await keep(page, `focus-${at}-light-390`)
      expect(await (to as Locator).evaluate(ringRead), 'the ring stands whole').toBe('whole')
    })
  })
}

// D1: a mouse sees no difference at 1440, and no room of the floor anywhere

/** runs in the page: the lot's controls and table rows as boxes, each with
 *  the least height a rule gives it and its cell. Lot 1 reads its tables'
 *  cells and verbs; lot 2 reads every control of the section (the inherit
 *  row, the segmented controls, the chips, the types' rows) and its two
 *  tables' rows */
function readBoxes(lot: 1 | 2 = 1): { bands: string[]; rows: string[]; controls: string[]; roomed: string[]; heads: string[] } {
  const main = document.getElementById('main')!
  const size = (el: Element): string => {
    const r = el.getBoundingClientRect()
    return `${Math.round(r.width)}x${Math.round(r.height)}`
  }
  const tables = [...main.querySelectorAll(lot === 2 ? 'table.tor-tbl-rows' : 'table')]
  const controls = [...main.querySelectorAll<HTMLElement>(lot === 2 ? 'button, input, .n-base-selection, a.help' : 'table button, table input, .addrow button, .head button, header button, .unhide, .pin-auto, .tor-iff button')]
  const banded = [...document.querySelectorAll('.tor-hit,.tor-hit-square,.tor-btn,.tor-verb')].filter((el) => {
    const b = getComputedStyle(el, '::before')
    return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
  })
  return {
    bands: banded.map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    rows: tables.map((t) => [...t.querySelectorAll('tbody tr')].map((tr) => Math.round(tr.getBoundingClientRect().height)).join(' ')),
    controls: controls.map((c) => `${c.getAttribute('aria-label') ?? c.textContent?.trim() ?? ''} ${size(c)}`),
    roomed: [...main.querySelectorAll<HTMLElement>(lot === 2 ? 'table td, table button, .inheritable, .tor-cell-chips, .dp-row, .editor' : 'table td, table button, .hidden-chip')]
      .filter((el) => {
        const s = getComputedStyle(el)
        return (
          s.minHeight === '44px' ||
          s.minWidth === '44px' ||
          s.height === '45px' ||
          s.marginTop === '12px' ||
          (lot === 2 && (s.rowGap === '22px' || s.gap === '20px'))
        )
      })
      .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    heads: tables.map((t) => (t.querySelector('thead')!.getBoundingClientRect().height > 10 ? 'in view' : 'out of view')),
  }
}

/** the boxes read at the base (4e210892) with a mouse at 1440, every view
 *  of the lot at rest: each table row's height, then each control of the
 *  section by its name and size (TOR_TF_DUMP writes them). One figure moved
 *  since, set-labels-edit's regex field (281 wide, now 358): openspec
 *  fix-touch-rest, R11: Save type wraps with Cancel, and the growing field
 *  takes the room it leaves on the first line */
const BOXES_AT_1440: Record<string, { rows: string[]; controls: string[] }> = {
  'set-server': {
    rows: ['40 40 40'],
    controls: [
      'Delete mail.smtp_password 24x24',
      'Delete retention.results.days 24x24',
      'Delete share.base_url 24x24',
      'Save 76x28',
    ],
  },
  'set-server-asked': {
    rows: ['40 36 86 40'],
    controls: [
      'Delete mail.smtp_password 24x24',
      'Delete 68x28',
      'Cancel 69x28',
      'Delete share.base_url 24x24',
      'Save 76x28',
    ],
  },
  'set-variables': {
    rows: ['43 43 36'],
    controls: [
      'Value of tracker 177x28',
      'Note for tracker 180x28',
      'Delete tracker 24x24',
      'Value of docs 177x28',
      'Note for docs 180x28',
      'Delete docs 24x24',
      'Add 71x28',
    ],
  },
  'set-variables-asked': {
    rows: ['43 43 86 36'],
    controls: [
      'Value of tracker 177x28',
      'Note for tracker 180x28',
      'Delete tracker 24x24',
      'Value of docs 177x28',
      'Note for docs 180x28',
      'Delete 68x28',
      'Cancel 69x28',
      'Add 71x28',
    ],
  },
  'set-sources': {
    rows: ['39 40'],
    controls: [
      'Add source 117x28',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Hide 49x24',
      'Delete Stories 24x24',
      'unhide 38x18',
    ],
  },
  'set-sources-form': {
    rows: ['39 40'],
    controls: [
      'Add source 117x28',
      'Add source 97x28',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Hide 49x24',
      'Delete Stories 24x24',
      'unhide 38x18',
    ],
  },
  'set-sources-asked': {
    rows: ['39 39 86'],
    controls: [
      'Add source 117x28',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Hide 49x24',
      'Delete 68x28',
      'Cancel 69x28',
      'unhide 38x18',
    ],
  },
  'set-global-sources': {
    rows: ['39 39'],
    controls: [
      'Add source 117x28',
      'On 38x24',
      'Delete Global Tickets 24x24',
      'On 38x24',
      'Delete Global Specs 24x24',
    ],
  },
  'set-global-sources-form': {
    rows: ['39 39'],
    controls: [
      'Add source 117x28',
      'Add source 97x28',
      'On 38x24',
      'Delete Global Tickets 24x24',
      'On 38x24',
      'Delete Global Specs 24x24',
    ],
  },
  'set-global-sources-asked': {
    rows: ['39 105 39'],
    controls: [
      'Add source 117x28',
      'On 38x24',
      'Delete 68x28',
      'Cancel 69x28',
      'On 38x24',
      'Delete Global Specs 24x24',
    ],
  },
  'set-milestones': {
    rows: ['74 74 54 54'],
    controls: [
      'Add rule 99x28',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Edit 63x24',
      'Delete 78x24',
      ' 34x24',
      ' 34x24',
      'On 38x24',
      'Edit 63x24',
      'Delete 78x24',
      ' 34x24',
      ' 34x24',
      'unhide 38x18',
      'Pin auto explicitly 126x24',
    ],
  },
  'set-milestones-form': {
    rows: ['74 74 54 54'],
    controls: [
      'Close 82x28',
      'Add rule 79x28',
      'Cancel 69x28',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Hide 49x24',
      'On 38x24',
      'Edit 63x24',
      'Delete 78x24',
      ' 34x24',
      ' 34x24',
      'On 38x24',
      'Edit 63x24',
      'Delete 78x24',
      ' 34x24',
      ' 34x24',
      'unhide 38x18',
      'Pin auto explicitly 126x24',
    ],
  },
  'set-milestones-global': {
    rows: ['57 54'],
    controls: [
      'Add rule 99x28',
      'On 38x24',
      'Edit 63x24',
      'Delete 78x24',
      'On 38x24',
      'Edit 63x24',
      'Delete 78x24',
    ],
  },
  // fix-touch-floors-settings, lot 2: every control of the section read at the
  // base c66cd9a2 with a mouse at 1440 (the inherit row, the segmented
  // controls, the chips, the types' rows, the editors, lot 2's reader); a
  // control that now stands 44 wide pins its width (W) with the base's height.
  // The two marked tables' rows are read at the tip: at 1440 with a mouse the
  // marker lays nothing out (its blocks end at 1023), and the evidence pair
  // reads the same row heights on both sides at 1440 (READ.md, section 3)
  "set-labels": {
    rows: ["40 40 41 40 40 40", "63 63 63 95"],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Inherit from global 148x24",
      "Manual 63x24",
      "all layers 57x20",
      "Reload the registry 36x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Move up 24x24",
      "Move down 24x24",
      "Epic 37x23",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Confirm 67x24",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Component 84x23",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "hidden 58x22",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Rescan values 124x24",
      "Edit 64x24",
      "Hide 67x24",
      "Confirm 85x24",
      "Hide 67x24",
      "Edit 64x24",
      "Show 72x24",
      "Confirm 85x24",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Show 72x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
    ],
  },
  "set-labels-edit": {
    rows: ["40 41 41 40 40 40", "78 147 63 63 95"],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Inherit from global 146x24",
      "Manual 65x24",
      "hide layers 67x20",
      "Label kind 86x24",
      "Run property 100x24",
      "Off 41x24",
      "The label key 340x28",
      "Reload the registry 36x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Move up 24x24",
      "Move down 24x24",
      "Display name 160x26",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Confirm 67x24",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Component 84x23",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "hidden 58x22",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Rescan values 124x24",
      "Hide 67x24",
      "semver 128x34",
      " 13x13",
      " 358x31",
      "Use semver preset 130x24",
      "Save type 81x24",
      "Cancel 62x24",
      "Confirm 85x24",
      "Hide 67x24",
      "Edit 64x24",
      "Show 72x24",
      "Confirm 85x24",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Show 72x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
    ],
  },
  "set-labels-asked": {
    rows: ["40 40 40 86 40 40 40", "63 63 63 95"],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Inherit from global 148x24",
      "Manual 63x24",
      "all layers 57x20",
      "Reload the registry 36x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Move up 24x24",
      "Move down 24x24",
      "Epic 37x23",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Reset 63x28",
      "Cancel 69x28",
      "Move up 24x24",
      "Move down 24x24",
      "Component 84x23",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "hidden 58x22",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Reset to default 24x24",
      "Move up 24x24",
      "Move down 24x24",
      "Rename 24x24",
      "metadata 70x22",
      "tree 42x22",
      "filter facet 75x22",
      "case label 74x22",
      "visible 55x22",
      "Rescan values 124x24",
      "Edit 64x24",
      "Hide 67x24",
      "Confirm 85x24",
      "Hide 67x24",
      "Edit 64x24",
      "Show 72x24",
      "Confirm 85x24",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Show 72x24",
      "text 260x28",
      "Hide 67x24",
      "text 260x28",
      "Hide 67x24",
    ],
  },
  "set-labels-global": {
    rows: [],
    controls: [
      "Project 75x33",
      "Global 72x33",
      "Spaces 220x33",
      "Virtual projects 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Link types 220x33",
      "Template variables 220x33",
      "Server 220x33",
      "Label kind 86x24",
      "Run property 100x24",
      "Off 41x24",
      "The label key 340x28",
    ],
  },
  "set-defects": {
    rows: [],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Inherit from global 148x24",
      "Manual 63x24",
      "all layers 57x20",
    ],
  },
  "set-defects-manual": {
    rows: [],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Inherit from global 146x24",
      "Manual 65x24",
      "all layers 57x20",
      "Occurrence 92x24",
      "Manual 67x24",
      "Quiet window 105x24",
      " 320x28",
    ],
  },
  "set-defects-global": {
    rows: [],
    controls: [
      "Project 75x33",
      "Global 72x33",
      "Spaces 220x33",
      "Virtual projects 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Link types 220x33",
      "Template variables 220x33",
      "Server 220x33",
      "Occurrence 94x24",
      "Manual 67x24",
      "Quiet window 103x24",
      " 320x28",
      " 320x28",
    ],
  },
  "set-detection": {
    rows: [],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "How policies pick detectors 178x20",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
    ],
  },
  "set-detection-manual": {
    rows: [],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "How policies pick detectors 178x20",
      "Inherit 76x24",
      "Manual 65x24",
      "all layers 57x20",
      "top 13x13",
      "bottom 13x13",
      "case_top 13x13",
      "case_bottom 13x13",
      "assertion_strict 13x13",
      "js:p.checkout-shapes 13x13",
      "js:p.flaky-retries 13x13",
      "plugin:failing-file 13x13",
      " 248x28",
      "Add 51x28",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
    ],
  },
  "set-reports": {
    rows: [],
    controls: [
      "Project 76x33",
      "Global 71x33",
      "touchfloors 220x34",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      "Inherit 78x24",
      "Manual 63x24",
      "all layers 57x20",
      "+ New hierarchy 116x26",
      "Suites (parentSuite / suite / subSuite) 260x34",
      " 13x13",
      " 13x13",
      " 13x13",
      "Add column 133x30",
    ],
  },
}

test.describe('settings rows, a mouse', () => {
  const AT_REST = [...SETTINGS_VIEWS.filter((v) => v.name !== RULE_DIALOG), ...SETTINGS_LOT2_VIEWS, ...SETTINGS_LOT2_SHOTS]
  const lotOf = (view: View): 1 | 2 => (SETTINGS_LOT2_VIEWS.includes(view) || SETTINGS_LOT2_SHOTS.includes(view) ? 2 : 1)

  test('D1 settings 1440: no band is drawn and no box differs', async ({ page, clean }) => {
    test.setTimeout(180_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await pinClock(page)
    for (const view of AT_REST) {
      await view.open(page)
      const read = await page.evaluate(readBoxes, lotOf(view))
      if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1: view.name, rows: read.rows, controls: read.controls }) + '\n')
      expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
      expect.soft(read.roomed, `${view.name}: room of the floor under a fine pointer`).toEqual([])
      expect.soft({ rows: read.rows, controls: read.controls }, `${view.name}: the boxes are the base's`).toEqual(BOXES_AT_1440[view.name])
      await page.unrouteAll({ behavior: 'ignoreErrors' })
    }
    clean('D1 settings 1440')
  })

  test('D1 settings 820: the early table is rows, with no band and no room of the floor', async ({ page, clean }) => {
    test.setTimeout(180_000)
    await page.setViewportSize({ width: 820, height: 1180 })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    for (const view of AT_REST) {
      await view.open(page)
      const read = await page.evaluate(readBoxes, lotOf(view))
      // lot 2's labels views hold two marked tables: Label kinds is rows below 1024, the keys stay a table; Reports holds none
      const heads =
        lotOf(view) === 2
          ? SETTINGS_LOT2_LABELS.includes(view.name)
            ? ['out of view', 'in view']
            : []
          : [SERVER_VIEWS.includes(view.name) ? 'out of view' : 'in view']
      expect.soft(read.heads, `${view.name}: the head row`).toEqual(heads)
      expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
      expect.soft(read.roomed, `${view.name}: room of the floor under a fine pointer`).toEqual([])
      await page.unrouteAll({ behavior: 'ignoreErrors' })
    }
    clean('D1 settings 820')
  })
})

// ── E: the lot's evidence pair (under TOR_TF_PAIRS alone) ───────────────
// shot before anything is asserted, both themes, each width, into the
// side's manifest with the painted boxes, the hits, axe, the sizes and the
// computed ratios of every column word

const EVIDENCE = [
  { tag: '320', width: 320, height: 2600, touch: true },
  { tag: '390', width: 390, height: 2600, touch: true },
  { tag: '820', width: 820, height: 1900, touch: true },
  { tag: '820-mouse', width: 820, height: 1900, touch: false },
  { tag: '1440', width: 1440, height: 1400, touch: false },
] as const

/** runs in the page: sizes, and each column word's and value's contrast on
 *  its ground, the colours painted into one pixel as the browser mixes them */
function readEvidence(): unknown {
  const main = document.getElementById('main')!
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const g = canvas.getContext('2d', { willReadFrequently: true })!
  const paint = (layers: [string, number][]): number[] => {
    g.clearRect(0, 0, 1, 1)
    for (const [colour, alpha] of layers) {
      g.globalAlpha = alpha
      g.fillStyle = colour
      g.fillRect(0, 0, 1, 1)
    }
    return [...g.getImageData(0, 0, 1, 1).data].slice(0, 3)
  }
  const light = (rgb: number[]): number => {
    const [r, gr, b] = rgb.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * r! + 0.7152 * gr! + 0.0722 * b!
  }
  const ratio = (el: Element, ink: string): number => {
    const ground: [string, number][] = [[getComputedStyle(document.documentElement).backgroundColor, 1], [getComputedStyle(document.body).backgroundColor, 1]]
    const chain: Element[] = []
    for (let a: Element | null = el; a && a !== document.body; a = a.parentElement) chain.unshift(a)
    let opacity = 1
    for (const a of chain) {
      const s = getComputedStyle(a)
      opacity *= Number(s.opacity)
      ground.push([s.backgroundColor, 1])
    }
    const back = light(paint(ground))
    const fore = light(paint([...ground, [ink, opacity]]))
    return Math.round(((Math.max(back, fore) + 0.05) / (Math.min(back, fore) + 0.05)) * 100) / 100
  }
  const ratios = new Set<string>()
  for (const td of main.querySelectorAll('table td')) {
    const word = getComputedStyle(td, '::before')
    if (word.content !== 'none') ratios.add(`word ${word.content.split(' / ')[0]} ${word.color} ${ratio(td, word.color)}${td.closest('tr.off, tr.disabled') ? ' (row off)' : ''}`)
  }
  return {
    over: Math.max(0, document.documentElement.scrollWidth - innerWidth),
    mainOver: main.scrollWidth - main.clientWidth,
    sections: [...main.querySelectorAll('section, .sources')].map((e) => Math.round(e.getBoundingClientRect().height)),
    tables: [...main.querySelectorAll('table')].map((t) => ({
      width: Math.round(t.getBoundingClientRect().width),
      rows: [...t.querySelectorAll('tbody tr')].map((tr) => Math.round(tr.getBoundingClientRect().height)),
    })),
    ratios: [...ratios],
  }
}

for (const size of PAIRS ? EVIDENCE : []) {
  test.describe(`settings rows evidence at ${size.tag}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const theme of ['light', 'dark'] as const) {
      const round = size.touch ? [...SETTINGS_ROUND_VIEWS, FOCUS_VIEW, WRAPPED_VIEW].filter((v) => !v.widths || v.widths.includes(size.width)) : []
      for (const view of [...SETTINGS_VIEWS, ...SETTINGS_LOT2_VIEWS, ...SETTINGS_LOT2_SHOTS, ...round]) {
        test(`E @pair settings-rows ${view.name} ${theme} ${size.tag}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await view.open(page)
          await maskStamp(page)
          const axe: { axe?: string[] } = {}
          const table = await keep(page, `${view.name}-${theme}-${size.tag}`, axe)
          const extra = await page.evaluate(readEvidence)
          table(await page.evaluate(readControls, { sel: CONTROLS, scope: view.scope ?? null, owed: [], pins: [] }), extra)
          // R6 (lot 2): the heads under an h2 are h3 on the detection policy's screens; the manifest's axe names no heading out of order
          if (view.name.startsWith('set-detection')) {
            expect((axe.axe ?? []).filter((a) => /heading-order/.test(a)), `${view.name} ${size.tag}: axe's heading-order`).toEqual([])
          }
        })
      }
    }
  })
}

// ── fix-touch-floors-settings, lot 4: Preferences ───────────────────────

/** how far the document, the main region, the topic pane and the topic
 *  itself reach past themselves: the pane scrolls on its own, so the
 *  document hides it, and the pane reads 0 until a thing stands further out
 *  than its padding, so the topic is asked too */
const sideways = (page: Page) =>
  page.evaluate(() => {
    const past = (e: Element): number => e.scrollWidth - e.clientWidth
    return {
      document: Math.max(0, document.documentElement.scrollWidth - innerWidth),
      // a phone's layout viewport widens past the device when the page does
      // not fit (the base's 773 px table made it 769 at 390), and the
      // document reads 0 then: the device's own width is asked too
      viewport: Math.max(0, innerWidth - Math.round(visualViewport?.width ?? innerWidth)),
      main: past(document.getElementById('main')!),
      pane: past(document.querySelector('.prefs-pane')!),
      topic: past(document.querySelector('.topic-body')!),
    }
  })
const STILL = { document: 0, viewport: 0, main: 0, pane: 0, topic: 0 }

/** the views whose table is rows, and the widest width it is rows at
 *  (tokens takes the early tier too: read with its own rows the table
 *  needs 455 px at 820 even when it may wrap, in a topic of 428) */
const PREF_ROW_VIEWS = [
  { name: 'pref-notifications', upTo: 1023 },
  { name: 'pref-notifications-asked', upTo: 1023 },
  { name: 'pref-tokens', upTo: 1023 },
  { name: 'pref-tokens-asked', upTo: 1023 },
]
const PREF_TABLE_VIEWS = ['pref-sessions', 'pref-sessions-asked']
const prefView = (name: string): View => PREF_VIEWS.find((v) => v.name === name)!
/** a name equal to the value but for the spaces between its parts */
const only = (value: string): RegExp =>
  new RegExp(`^\\s*${[...value.replace(/\s/g, '')].map((c) => c.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('\\s*')}\\s*$`)

for (const width of [320, 390, 820]) {
  test.describe(`preferences at ${width}`, () => {
    test.use({ viewport: { width, height: width > 640 ? 1180 : 844 }, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    // K3: the tables that do not fit are rows
    for (const view of PREF_ROW_VIEWS.filter((v) => width <= v.upTo)) {
      test(`K3 ${view.name} ${width}: the table is rows`, async ({ page, clean }) => {
        await prefView(view.name).open(page)
        await coarse(page)
        const read = await page.evaluate(readRows)
        clean(`${view.name} ${width}`)
        expect.soft(await sideways(page), 'nothing scrolls sideways').toEqual(STILL)
        expect(read.tables.length, 'the view holds a table').toBe(1)
        expect.soft(read.faults, 'the rows').toEqual([])
        const table = read.tables[0]!
        const named = page.locator('#main').getByRole('table')
        await expect.soft(named.getByRole('columnheader'), 'the column heads by role').toHaveCount(table.heads.length, { timeout: 1_000 })
        await expect.soft(named.getByRole('row'), 'the rows by role').toHaveCount(table.rows + 1, { timeout: 1_000 })
        expect(table.facts.length, 'the rows hold facts').toBeGreaterThan(5)
        for (const fact of table.facts) {
          const cell = page.locator('#main table > tbody > tr').nth(fact.row).locator(':scope > td').nth(fact.col)
          // a cell's name is its value alone: the column's word comes from the head
          await expect.soft(cell, `row ${fact.row} ${fact.word}`).toHaveAccessibleName(only(fact.value), { timeout: 500 })
        }
      })
    }

    // K7: no section of the lot scrolls sideways
    if (width === 320) {
      for (const view of PREF_VIEWS.filter((v) => !v.scope)) {
        const debt = OWED_SIDEWAYS[view.name]
        const cell = debt ? test.fixme : test
        const owed = debt ? ` (owed to ${debt.owner}, ${debt.file}: ${debt.why})` : ''
        cell(`K7 ${view.name} ${width}: nothing scrolls sideways${owed}`, async ({ page, clean }) => {
          await view.open(page)
          await coarse(page)
          expect(await sideways(page)).toEqual(STILL)
          clean(`${view.name} ${width}`)
        })
      }
    }

    // K4: the table that stays a table (sessions, at every width)
    for (const name of PREF_TABLE_VIEWS) {
      test(`K4 ${name} ${width}: a table that fits stays a table`, async ({ page, clean }) => {
        await prefView(name).open(page)
        await coarse(page)
        const read = await page.evaluate(() => {
          const main = document.getElementById('main')!
          return {
            heads: [...main.querySelectorAll('table thead')].map((h) => `${getComputedStyle(h).display} ${h.getBoundingClientRect().height > 10 ? 'in view' : 'out of view'}`),
            rows: [...main.querySelectorAll('table tbody tr')].map((tr) => Math.round(tr.getBoundingClientRect().height * 10) / 10),
          }
        })
        clean(`${name} ${width}`)
        expect.soft(read.heads, 'the head row in view').toEqual(['table-header-group in view'])
        expect.soft(await sideways(page), 'nothing scrolls sideways').toEqual(STILL)
        expect.soft(read.rows.filter((h) => h < 45), 'every row at least 45 tall under a coarse pointer').toEqual([])
      })
    }

    // K6: the API key field stays in its pane
    if (width !== 320) {
      test(`K6 ${width}: the key field ends inside its pane`, async ({ page, clean }) => {
        await keySlot(page)
        await coarse(page)
        const read = await page.getByTestId('pref-api-key').evaluate((input) => {
          const pane = document.querySelector('.prefs-pane')!
          const edge = pane.getBoundingClientRect().right - parseFloat(getComputedStyle(pane).paddingRight)
          const r = input.getBoundingClientRect()
          return { past: Math.max(0, Math.round(r.right - edge)), wide: Math.round(r.width) }
        })
        clean(`key field ${width}`)
        expect(read.past, 'the field ends past the pane').toBe(0)
        expect(read.wide, 'the field is 260 at most').toBeLessThanOrEqual(260)
      })
    }
  })
}

/** runs in the page: each Defaults switch, on one line inside its row or not,
 *  and the painted width of each of its segments */
function readSwitches(): { switches: string[]; widths: string[] } {
  const switches = [...document.querySelectorAll<HTMLElement>('.defaults .segmented')]
  return {
    switches: switches.map((s) => {
      const r = s.getBoundingClientRect()
      const row = s.closest('.setting-row')!.getBoundingClientRect()
      const wraps = [...s.querySelectorAll('button')].filter((b) => {
        const range = document.createRange()
        range.selectNodeContents(b)
        return new Set([...range.getClientRects()].filter((q) => q.width > 1 && q.height > 1).map((q) => Math.round(q.top))).size > 1
      }).length
      const inside = r.left >= row.left - 0.5 && r.right <= row.right + 0.5
      return `${s.getAttribute('aria-label')}: ${wraps ? 'a segment wraps' : inside ? 'whole' : 'the switch leaves its row'}`
    }),
    widths: switches.flatMap((s) => [...s.querySelectorAll('button')].map((b) => `${b.textContent!.trim()} ${Math.round(b.getBoundingClientRect().width)}`)),
  }
}

/** the base's painted widths: a finger takes no width from a segment. At 320
 *  the grouping switch alone gives up padding, to keep its labels on one line */
const VIEW_SEGMENTS = ['Table 67', 'Cards 69', 'Cards 70', 'List 56']
const GROUPING_SEGMENTS = ['Project default 128', 'Remember my choice 170']

// the Defaults switches on one line inside their rows, as Appearance's; 1024
// is a tablet lying flat, the first width past the phone tiers
for (const [width, height] of [[320, 844], [390, 844], [820, 1180], [1024, 768]] as const) {
  test.describe(`preferences at ${width}, the switches`, () => {
    test.use({ viewport: { width, height }, hasTouch: true, isMobile: true })

    test(`J1 ${width}: the Defaults switches stay on one line inside their rows`, async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await defaultsPane(page)
      await coarse(page)
      const read = await page.evaluate(readSwitches)
      expect.soft(read.switches).toEqual(['Test runs view: whole', 'Projects view: whole', 'Report tree grouping: whole'])
      expect.soft(await sideways(page), 'nothing scrolls sideways').toEqual(STILL)
      if (width <= 390) expect.soft(read.widths.slice(0, 4), "the view switches keep the base's widths").toEqual(VIEW_SEGMENTS)
      if (width === 390) expect.soft(read.widths.slice(4), "the grouping switch keeps the base's widths").toEqual(GROUPING_SEGMENTS)
    })
  })
}

// K5: a real tap 1 px inside the band's edge, outside the paint, acts
for (const size of WIDTHS) {
  test.describe(`preferences at ${size.width}, the taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K5 ${size.width}: a tap in a Defaults segment's band chooses it`, async ({ page, clean }) => {
      await defaultsPane(page)
      const cards = page.getByTestId('pref-runs-view').getByRole('radio', { name: 'Cards' })
      await expect(cards).toHaveAttribute('aria-checked', 'false')
      await tapBand(page, cards)
      await expect(cards).toHaveAttribute('aria-checked', 'true')
      clean('the segment')
    })

    test(`K5 ${size.width}: a tap in a token's Revoke band asks`, async ({ page, clean }) => {
      await tokenRows(page)
      await tapBand(page, page.getByTestId('pat-revoke-pat-ci'))
      await expect(page.getByTestId('pat-confirm-pat-ci')).toBeVisible()
      clean('the question')
    })
  })
}

// D1: a mouse sees no difference at 1440, and no room of the floor anywhere

/** runs in the page: the topic's and the dialog's controls and the table's
 *  rows as boxes, the bands drawn and the room a floor rule gives */
function readPrefBoxes(): { bands: string[]; rows: string[]; controls: string[]; roomed: string[]; heads: string[] } {
  const roots = [...document.querySelectorAll<HTMLElement>('.prefs-pane, .tor-dlg')]
  const all = (sel: string): HTMLElement[] => roots.flatMap((r) => [...r.querySelectorAll<HTMLElement>(sel)])
  const size = (el: Element): string => {
    const r = el.getBoundingClientRect()
    return `${Math.round(r.width)}x${Math.round(r.height)}`
  }
  const tables = all('table')
  return {
    bands: [...document.querySelectorAll('.tor-hit,.tor-hit-square,.tor-btn,.tor-verb')]
      .filter((el) => {
        const b = getComputedStyle(el, '::before')
        return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
      })
      .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    rows: tables.map((t) => [...t.querySelectorAll('tbody tr')].map((tr) => Math.round(tr.getBoundingClientRect().height)).join(' ')),
    controls: all('button, a[href], input').filter((c) => c.getBoundingClientRect().width > 1).map((c) => `${c.getAttribute('aria-label') ?? c.textContent?.trim() ?? ''} ${size(c)}`),
    roomed: all('td, button, .mcp-hint')
      .filter((el) => {
        const s = getComputedStyle(el)
        return s.minHeight === '44px' || s.minWidth === '44px' || s.height === '45px' || (el.matches('.mcp-hint') && s.marginBottom !== '0px')
      })
      .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    heads: tables.map((t) => (t.querySelector('thead')!.getBoundingClientRect().height > 10 ? 'in view' : 'out of view')),
  }
}

/** the boxes read at the base (c66cd9a2) with a mouse at 1440, every view
 *  of the lot: each table row's height, then each control of the topic and
 *  of its dialog by its name and size (TOR_TF_DUMP writes them) */
const PREF_BOXES_AT_1440: Record<string, { rows: string[]; controls: string[] }> = {
  "pref-defaults": {
    rows: [],
    controls: [
      "Table 67x32",
      "Cards 69x32",
      "Cards 70x32",
      "List 56x32",
      "Project default 128x32",
      "Remember my choice 170x32",
      "Reset 63x28",
      "Reset 63x28",
    ],
  },
  "pref-notifications": {
    rows: ["40 40"],
    controls: [
      "Subscribe 109x28",
      "Mute 52x24",
      "Delete testrun.finished 24x24",
      "Unmute 68x24",
      "Delete defect.state_changed 24x24",
    ],
  },
  "pref-notifications-form": {
    rows: ["40 40"],
    controls: [
      "Subscribe 109x28",
      " 270x28",
      " 270x28",
      " 270x28",
      "Subscribe 89x28",
      "Mute 52x24",
      "Delete testrun.finished 24x24",
      "Unmute 68x24",
      "Delete defect.state_changed 24x24",
    ],
  },
  "pref-notifications-asked": {
    rows: ["39 86 40"],
    controls: [
      "Subscribe 109x28",
      "Mute 52x24",
      "Delete 68x28",
      "Cancel 69x28",
      "Unmute 68x24",
      "Delete defect.state_changed 24x24",
    ],
  },
  "pref-tokens": {
    rows: ["40 84"],
    controls: [
      "Mint token 118x30",
      "Copy MCP endpoint URL 74x24",
      "agent guide 68x20",
      "Revoke ci-laptop 24x24",
      "Revoke release agent of the payments team 24x24",
    ],
  },
  "pref-tokens-mint": {
    rows: ["40 84"],
    controls: [
      "Mint token 118x30",
      "Copy MCP endpoint URL 74x24",
      "agent guide 68x20",
      "Revoke ci-laptop 24x24",
      "Revoke release agent of the payments team 24x24",
      "Close Mint a personal token 28x28",
      " 454x30",
      " 454x30",
      " 454x30",
      "Cancel 73x30",
      "Mint 58x30",
    ],
  },
  "pref-tokens-reveal": {
    rows: ["40 40 84"],
    controls: [
      "Mint token 118x30",
      "Copy MCP endpoint URL 74x24",
      "agent guide 68x20",
      "Revoke nightly agent 24x24",
      "Revoke ci-laptop 24x24",
      "Revoke release agent of the payments team 24x24",
      "Close Token minted 28x28",
      "Copy the token 74x24",
      "Done 64x30",
    ],
  },
  "pref-tokens-asked": {
    rows: ["36 88 84"],
    controls: [
      "Mint token 118x30",
      "Copy MCP endpoint URL 74x24",
      "agent guide 68x20",
      "Revoke 73x28",
      "Cancel 69x28",
      "Revoke release agent of the payments team 24x24",
    ],
  },
  "pref-sessions": {
    rows: ["40 40"],
    controls: [
      "Revoke session Firefox on the build laptop 24x24",
      "Revoke session unnamed device 24x24",
    ],
  },
  "pref-sessions-asked": {
    rows: ["36 86 40"],
    controls: [
      "Revoke 73x28",
      "Cancel 69x28",
      "Revoke session unnamed device 24x24",
    ],
  },
  "pref-connection": {
    rows: [],
    controls: [
      " 260x32",
      "Show 61x28",
      "Test 53x28",
      "Save 56x28",
      "Reset preferences 143x28",
      "Reset layout 106x28",
      "Export 88x30",
      "Import… 102x30",
    ],
  },
  "pref-connection-asked": {
    rows: [],
    controls: [
      " 260x32",
      "Show 61x28",
      "Test 53x28",
      "Save 56x28",
      "Yes, reset 89x28",
      "Cancel 69x28",
      "Yes, reset 89x28",
      "Cancel 69x28",
      "Export 88x30",
      "Import… 102x30",
    ],
  },
}

test.describe('preferences, a mouse', () => {
  test('D1 preferences 1440: no band is drawn and no box differs', async ({ page, clean }) => {
    test.setTimeout(180_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    for (const view of PREF_VIEWS) {
      await view.open(page)
      const read = await page.evaluate(readPrefBoxes)
      if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1: view.name, rows: read.rows, controls: read.controls }) + '\n')
      expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
      expect.soft(read.roomed, `${view.name}: room of the floor under a fine pointer`).toEqual([])
      expect.soft({ rows: read.rows, controls: read.controls }, `${view.name}: the boxes are the base's`).toEqual(PREF_BOXES_AT_1440[view.name])
      await page.unrouteAll({ behavior: 'ignoreErrors' })
    }
    clean('D1 preferences 1440')
  })

  test('D1 preferences 820: the early table is rows, with no band and no room of the floor', async ({ page, clean }) => {
    test.setTimeout(180_000)
    await page.setViewportSize({ width: 820, height: 1180 })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    for (const view of PREF_VIEWS) {
      await view.open(page)
      const read = await page.evaluate(readPrefBoxes)
      const rows = view.name.startsWith('pref-notifications') || view.name.startsWith('pref-tokens')
      if (read.heads.length) expect.soft([...new Set(read.heads)], `${view.name}: the head row`).toEqual([rows ? 'out of view' : 'in view'])
      expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
      expect.soft(read.roomed, `${view.name}: room of the floor under a fine pointer`).toEqual([])
      await page.unrouteAll({ behavior: 'ignoreErrors' })
    }
    clean('D1 preferences 820')
  })
})

// ── E: lot 4's evidence pair (under TOR_TF_PAIRS alone) ─────────────────

/** reached by the keyboard, so the ring is drawn */
async function focusByKeys(page: Page, control: Locator, ring: 'outline' | 'inset'): Promise<void> {
  await control.focus()
  await page.keyboard.press('Shift+Tab')
  await page.keyboard.press('Tab')
  await expect(control).toBeFocused()
  if (ring === 'outline') expect(await control.evaluate(ringRead), 'the ring stands whole').toBe('whole')
  // an inset ring is a shadow inside the box: no ancestor can cut it
  else expect(await control.evaluate((el) => el.matches(':focus-visible') && getComputedStyle(el).boxShadow.includes('inset')), 'the inset ring is drawn').toBe(true)
}

/** shots alone, at 390 and 820 with touch: a row's verb and a segment
 *  focused. No J1 cell: the screens are pref-tokens' and pref-defaults' own */
const PREF_FOCUS_VIEWS: View[] = [
  {
    name: 'pref-tokens-focus',
    open: async (p) => {
      await tokenRows(p)
      await focusByKeys(p, p.getByTestId('pat-revoke-pat-ci'), 'outline')
    },
  },
  {
    name: 'pref-defaults-focus',
    open: async (p) => {
      await defaultsPane(p)
      await focusByKeys(p, p.getByTestId('pref-grouping').getByRole('radio', { name: 'Remember my choice' }), 'inset')
    },
  },
]

/** the Defaults switches' own extra size: a tablet lying flat, tall enough
 *  that the shot reaches the grouping switch */
const FLAT_TABLET = { tag: '1024', width: 1024, height: 1400, touch: true } as const

for (const size of PAIRS ? [...EVIDENCE, FLAT_TABLET] : []) {
  test.describe(`preferences evidence at ${size.tag}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const theme of ['light', 'dark'] as const) {
      const rings = size.tag === '390' || size.tag === '820' ? PREF_FOCUS_VIEWS : []
      const views = size.tag === '1024' ? [prefView('pref-defaults')] : [...PREF_VIEWS, ...rings]
      for (const view of views) {
        test(`E @pair preferences-lot4 ${view.name} ${theme} ${size.tag}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await view.open(page)
          await page.evaluate(() => document.querySelectorAll('.nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))
          const table = await keep(page, `${view.name}-${theme}-${size.tag}`)
          const read = (await page.evaluate(readEvidence)) as Record<string, unknown>
          const extra = {
            ...read,
            sideways: await sideways(page),
            topic: await page.evaluate(() => Math.round(document.querySelector('.topic-body')!.getBoundingClientRect().height)),
            axeNodes: (await new AxeBuilder({ page }).analyze()).violations.flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`)),
          }
          table(await page.evaluate(readControls, { sel: CONTROLS, scope: view.scope ?? null, owed: [], pins: [] }), extra)
        })
      }
    }
  })
}

// ── fix-touch-floors-settings, lot 3: K5, K7, D1 and the evidence ───────

// K5: a real tap 1 px inside the band's edge, outside the paint, acts
for (const size of WIDTHS) {
  test.describe(`settings lot 3 at ${size.width}, the taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K5 ${size.width}: a tap in the second arrow's band moves its row`, async ({ page, clean }) => {
      await linkPage(page)
      const rows = page.locator('[data-testid^="link-type-row-"]')
      await expect(rows.first()).toHaveAttribute('data-testid', 'link-type-row-issue')
      await tapBand(page, page.getByRole('button', { name: 'Move Issue down' }))
      await expect(rows.first()).toHaveAttribute('data-testid', 'link-type-row-requirement')
      clean('the row moved')
    })

    test(`K5 ${size.width}: a tap in Rename's band opens the space's field`, async ({ page, clean }) => {
      await spacesPage(page)
      await tapBand(page, page.getByTestId('space-rename').first())
      await expect(page.getByLabel('Rename Payments platform')).toBeVisible()
      clean('the field')
    })
  })
}

/** how far the document, the main region and each block of a section reach
 *  past themselves: a card that clips hides it from the two scrollers */
const reachesPast = (page: Page) =>
  page.evaluate(() => {
    const main = document.getElementById('main')!
    return {
      document: Math.max(0, document.documentElement.scrollWidth - innerWidth),
      viewport: Math.max(0, innerWidth - Math.round(visualViewport?.width ?? innerWidth)),
      main: main.scrollWidth - main.clientWidth,
      // the section strip above the body bleeds past its own box and scrolls
      // by itself: the body alone is read
      blocks: [...main.querySelectorAll<HTMLElement>('.settings-body, .settings-body :is(section, article, form, ol, ul, li, fieldset, table, .head, .row, .cgroup)')]
        .filter((e) => e.checkVisibility() && e.clientWidth > 1 && e.scrollWidth - e.clientWidth > 1)
        .map((e) => `${e.tagName.toLowerCase()}.${[...e.classList].join('.')} +${e.scrollWidth - e.clientWidth}`),
    }
  })

test.describe('settings lot 3 at 320', () => {
  test.use({ viewport: { width: 320, height: 844 }, hasTouch: true, isMobile: true })

  for (const view of LOT3S_VIEWS) {
    test(`K7 ${view.name} 320: nothing scrolls sideways`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await view.open(page)
      await coarse(page)
      expect(await reachesPast(page)).toEqual({ document: 0, viewport: 0, main: 0, blocks: [] })
      if (!view.staged) clean(`${view.name} 320`)
    })
  }
})

// ── lot 3, the fix round: between and above the sweep's two widths ──────

const lot3View = (name: string): View => LOT3S_VIEWS.find((v) => v.name === name)!
const lot3At = (width: number, height: number) => ({ viewport: { width, height }, hasTouch: true, isMobile: true })

/** runs in the page: every link type's row: its box, how far it reaches past
 *  itself, and how far its remove verb ends short of the row's content edge
 *  (negative: past it) */
function readLinkRows(): { row: string; w: number; h: number; past: number; removeShort: number }[] {
  return [...document.querySelectorAll<HTMLElement>('[data-testid^="link-type-row-"]')].map((row) => {
    const r = row.getBoundingClientRect()
    const s = getComputedStyle(row)
    const remove = row.querySelector('.mini.danger')!.getBoundingClientRect()
    return {
      row: row.dataset.testid!.replace('link-type-row-', ''),
      w: Math.round(r.width),
      h: Math.round(r.height),
      past: row.scrollWidth - row.clientWidth,
      removeShort: Math.round(r.right - parseFloat(s.borderRightWidth) - parseFloat(s.paddingRight) - remove.right),
    }
  })
}

/** every row ends inside its card, and each remove verb at its row's right edge */
async function expectRowsInside(page: Page, at: string): Promise<void> {
  const past = await reachesPast(page)
  const rows = await page.evaluate(readLinkRows)
  console.log(`K7 ${at}: ${JSON.stringify({ past, rows })}`)
  expect.soft(past, `K7 ${at}: nothing reaches past`).toEqual({ document: 0, viewport: 0, main: 0, blocks: [] })
  expect.soft(rows.filter((r) => Math.abs(r.removeShort) > 1), `K7 ${at}: each remove stands at its row's right edge`).toEqual([])
}

for (const [width, height] of [[744, 1133], [768, 1024], [1024, 768], [1180, 820]] as const) {
  test.describe(`settings lot 3 fix, a tablet at ${width}`, () => {
    test.use(lot3At(width, height))
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    for (const name of ['set-links', 'set-links-picker']) {
      test(`K7 ${name} ${width}: no link type's row is wider than its card`, async ({ page, clean }) => {
        await lot3View(name).open(page)
        await coarse(page)
        await expectRowsInside(page, `${name} ${width}`)
        clean(`${name} ${width}`)
      })
    }

    if (width === 768 || width === 1024) {
      test(`J1 J2 set-links rows ${width}: every control of a row meets the floor`, async ({ page, clean }) => {
        await linkPage(page)
        await coarse(page)
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '.rows', owed: [], pins: [] })
        const live = readings.filter((r) => !r.exempt)
        expect(live.length, 'the sweep read the rows').toBeGreaterThan(12)
        expect.soft(live.filter(short).map(told), `J1 set-links ${width}`).toEqual([])
        expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), `J2 set-links ${width}`).toEqual([])
        clean(`rows ${width}`)
      })
    }
  })
}

test.describe('settings lot 3 fix at 820', () => {
  test.use(lot3At(820, 1180))

  test("K7 set-links 820, a Label cleared: its error keeps the row inside its card", async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await linkPage(page)
    await coarse(page)
    await page.getByTestId('link-type-label-issue').fill('')
    await expect(page.getByTestId('link-type-error-issue')).toBeVisible()
    await expectRowsInside(page, 'set-links label cleared 820')
    clean('the cleared label')
  })
})

/** runs in the page: each link type's row height, and its key field against
 *  its icon trigger: the shared height and the cut */
function readKeys(): { row: string; h: number; shared: number; keyW: number; cut: number }[] {
  return [...document.querySelectorAll<HTMLElement>('[data-testid^="link-type-row-"]')].map((row) => {
    const key = row.querySelector<HTMLInputElement>('.key')!
    const k = key.getBoundingClientRect()
    const i = row.querySelector('.iconbtn')!.getBoundingClientRect()
    return {
      row: row.dataset.testid!.replace('link-type-row-', ''),
      h: Math.round(row.getBoundingClientRect().height),
      shared: Math.round(Math.min(k.bottom, i.bottom) - Math.max(k.top, i.top)),
      keyW: Math.round(k.width),
      cut: key.scrollWidth - key.clientWidth,
    }
  })
}

for (const width of [320, 360, 390]) {
  test.describe(`settings lot 3 fix, a phone at ${width}`, () => {
    test.use(lot3At(width, 844))

    test(`K17 set-links ${width}: the key field and its icon`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await linkPage(page)
      await coarse(page)
      const rows = await page.evaluate(readKeys)
      console.log(`K17 ${width}: ${JSON.stringify(rows)}`)
      expect(rows.map((r) => r.row)).toEqual(['issue', 'requirement', 'design'])
      expect.soft(rows.filter((r) => r.cut > 0), `K17 ${width}: no key is cut`).toEqual([])
      // at 320 the line has no room for both: the key keeps its own line
      if (width > 320) {
        expect.soft(rows.filter((r) => r.shared <= 0), `K17 ${width}: the key stands beside its icon`).toEqual([])
        expect.soft(rows.filter((r) => r.h > 170), `K17 ${width}: a row is three lines`).toEqual([])
      }
      clean(`K17 ${width}`)
    })
  })
}

// K8 (code review, F3): the pickers a space makes: the shared world has none,
// so settings-sections' axe reads the bucket's disabled ones alone
test.describe('settings lot 3 fix, the pickers by name', () => {
  test.use(lot3At(390, 844))

  /** the field that takes focus on a tap, its name, and that it is live */
  async function expectNamed(page: Page, testid: string, words: string): Promise<void> {
    await page.getByTestId(testid).click()
    const field = page.locator('input:focus')
    await expect.soft(field, `K8 ${testid}`).toHaveAccessibleName(words)
    await expect.soft(field, `K8 ${testid}: live`).toBeEnabled()
    await page.keyboard.press('Escape')
    // Escape may leave the focus on the picker's wrapper or on its field
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  }

  test('K8 set-spaces: a card picker and a bucket picker say what they assign', async ({ page, clean }) => {
    await spacesPage(page)
    await expectNamed(page, 'space-assign-select-spc_payments', 'Assign a project: Payments platform')
    await expectNamed(page, 'space-assign-select-spc_search', 'Assign a project: Search and discovery')
    await expectNamed(page, `ungrouped-assign-select-${PROJECT}`, `Assign to: ${PROJECT}`)
    await expectNamed(page, 'ungrouped-assign-select-ledger-reconciliation-nightly', 'Assign to: ledger-reconciliation-nightly')
    clean('the names')
  })

  test('K8 set-spaces-move: the move picker says its sentence', async ({ page, clean }) => {
    await lot3View('set-spaces-move').open(page)
    await expectNamed(page, 'space-move-select-checkout-service', 'Moves checkout-service out of Payments platform into:')
    clean('the move name')
  })
})

/** runs in the page: each bucket member's name and picker, top and foot */
function readBucket(): { name: number[]; picker: number[] }[] {
  const span = (e: Element): number[] => {
    const r = e.getBoundingClientRect()
    return [Math.round(r.top), Math.round(r.bottom)]
  }
  return [...document.querySelectorAll('[data-testid="ungrouped-bucket"] .member')].map((m) => ({
    name: span(m.querySelector('.member-name')!),
    picker: span(m.querySelector('.n-base-selection')!),
  }))
}

test.describe('settings lot 3 fix, the bucket at 390', () => {
  test.use(lot3At(390, 844))

  test('K18 set-spaces 390: a picker stands nearer its own project than the next', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await spacesPage(page)
    await coarse(page)
    const rows = await page.evaluate(readBucket)
    console.log(`K18 390: ${JSON.stringify(rows)}`)
    expect(rows.length).toBeGreaterThan(1)
    for (const [i, row] of rows.slice(0, -1).entries()) {
      const own = row.picker[0]! - row.name[1]!
      const next = rows[i + 1]!.name[0]! - row.picker[1]!
      expect(own, 'the picker stands under its name').toBeGreaterThanOrEqual(0)
      expect.soft(own, `K18 member ${i}: ${own} to its own name, ${next} to the next`).toBeLessThan(next)
    }
    clean('the bucket')
  })
})

test.describe('settings lot 3 fix, the move area at 320', () => {
  test.use(lot3At(320, 844))

  test("K19 set-spaces-move 320: Keep's band leaves the picker over it whole", async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await lot3View('set-spaces-move').open(page)
    await coarse(page)
    const read = await page.getByTestId('move-area-checkout-service').evaluate((area) => {
      const picker = area.querySelector('.n-base-selection')!
      const keep = [...area.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'Keep')!
      keep.scrollIntoView({ block: 'center' })
      const p = picker.getBoundingClientRect()
      const k = keep.getBoundingClientRect()
      const hit = document.elementFromPoint(k.left + k.width / 2, p.bottom - 1)
      return { gap: Math.round((k.top - p.bottom) * 10) / 10, answers: hit && picker.contains(hit) ? 'the picker' : (hit?.textContent?.trim().slice(0, 20) ?? 'nothing') }
    })
    console.log(`K19 320: ${JSON.stringify(read)}`)
    expect(read.gap, 'Keep wraps under the picker').toBeGreaterThan(0)
    expect(read.answers, 'the picker answers at its lower edge').toBe('the picker')
    clean('the move area')
  })
})

// D1: a mouse sees no difference, at 1440 and at 820

/** runs in the page: the lot's controls and blocks as boxes, and every band
 *  drawn in the section */
function readLot3Boxes(): { bands: string[]; controls: string[]; blocks: string[] } {
  const main = document.getElementById('main')!
  const size = (el: Element): string => {
    const r = el.getBoundingClientRect()
    return `${Math.round(r.width)}x${Math.round(r.height)}`
  }
  const seen = (sel: string): HTMLElement[] => [...main.querySelectorAll<HTMLElement>(sel)].filter((e) => e.checkVisibility())
  // a control is named by its test id where it has one: a name a lot
  // gives a control (the pickers' names, R6) is no box
  const name = (e: Element): string =>
    e.getAttribute('data-testid') ?? e.getAttribute('aria-label') ?? (e.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 32)
  return {
    bands: seen('*')
      .filter((el) => {
        const b = getComputedStyle(el, '::before')
        return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
      })
      .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    // a picker's inner input is the picker's (its box is the selection's,
    // and R6 names it: a name is no box)
    controls: seen('button, input:not([type=file]):not(.n-base-selection-input), .n-base-selection, label.mode, label.statetoggle').map((c) => `${name(c)} ${size(c)}`),
    blocks: seen('section, article, form, li, .row, .card-head, .picker, .icon-editor').map((b) => `${b.tagName.toLowerCase()}.${b.classList[0] ?? ''} ${size(b)}`),
  }
}

/** the boxes read at the base (bde9e1d4) with a mouse (TOR_TF_DUMP writes
 *  them) */
const LOT3_BOXES: Record<string, Record<string, { controls: string[]; blocks: string[] }>> = {
  1440: {
    'set-reports': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 220x33', 'settings-nav-reports 220x33', 'settings-nav-filters 220x33',
        'settings-nav-labels 220x33', 'settings-nav-defects 220x33', 'settings-nav-detection-policy 220x33',
        'settings-nav-detectors 220x33', 'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33',
        'inherit-mode-grouping_options 76x24', 'manual-mode-grouping_options 65x24',
        'inherit-chain-grouping_options 57x20', 'report-tab-suites-up 20x20', 'report-tab-suites-down 20x20',
        'report-tab-suites-rm 20x20', 'report-tab-custom:platform-up 20x20', 'report-tab-custom:platform-down 20x20',
        'report-tab-custom:platform-rm 20x20', 'report-tab-behaviors-up 20x20', 'report-tab-behaviors-down 20x20',
        'report-tab-behaviors-rm 20x20', 'report-tab-add-packages 91x25', 'report-tab-add-custom:team 226x25',
        'report-tab-add-custom:release 116x25', 'layers 128x28', 'custom-grouping-platform-name 487x28',
        'custom-grouping-platform-rm 22x31', 'Level 1 label key for Platform 619x28',
        'Level 2 label key for Platform 591x28', 'custom-grouping-platform-level-2-rm 20x20',
        'Level 3 label key for Platform 591x28', 'custom-grouping-platform-level-3-rm 20x20',
        'custom-grouping-platform-add-level 61x26', 'no icon 128x28', 'custom-grouping-team-name 487x28',
        'custom-grouping-team-rm 22x31', 'Level 1 label key for Team ownership of the service 619x28',
        'Level 2 label key for Team ownership of the service 591x28', 'custom-grouping-team-level-2-rm 20x20',
        'custom-grouping-team-add-level 61x26', 'no icon 128x28', 'custom-grouping-release-name 487x28',
        'custom-grouping-release-rm 22x31', 'Level 1 label key for Release train 619x28',
        'Level 2 label key for Release train 591x28', 'custom-grouping-release-level-2-rm 20x20',
        'custom-grouping-release-add-level 61x26', 'custom-grouping-add 116x26', 'Suite 260x34',
        'OffReads no metrics. 160x61', 'mx-mode-off 13x13', 'AutoFinds metrics in CSV and JSO 286x61',
        'mx-mode-auto 13x13', 'StrictLike Auto, but skips JSON  352x61', 'mx-mode-strict 13x13', 'Column 1 320x28',
        'Identity: a line per value 220x28', 'Remove column 24x24', 'Column 2 320x28',
        'Breakdown: a note per point 220x28', 'Remove column 24x24', 'mx-add-dim 133x30',
      ],
      blocks: [
        'section.settings 1080x1260', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x826', 'li.tabchip 139x27',
        'li.tabchip 155x27', 'li.tabchip 163x27', 'div.row 836x567', 'li.clevel 683x28', 'li.clevel 683x28',
        'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28',
        'div.row 836x34', 'section.card 836x291',
      ],
    },
    'set-reports-open': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 220x33', 'settings-nav-reports 220x33', 'settings-nav-filters 220x33',
        'settings-nav-labels 220x33', 'settings-nav-defects 220x33', 'settings-nav-detection-policy 220x33',
        'settings-nav-detectors 220x33', 'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33',
        'inherit-mode-grouping_options 76x24', 'manual-mode-grouping_options 65x24',
        'inherit-chain-grouping_options 67x20', 'report-tab-suites-up 20x20', 'report-tab-suites-down 20x20',
        'report-tab-suites-rm 20x20', 'report-tab-custom:platform-up 20x20', 'report-tab-custom:platform-down 20x20',
        'report-tab-custom:platform-rm 20x20', 'report-tab-behaviors-up 20x20', 'report-tab-behaviors-down 20x20',
        'report-tab-behaviors-rm 20x20', 'report-tab-add-packages 91x25', 'report-tab-add-custom:team 226x25',
        'report-tab-add-custom:release 116x25', 'report-tab-add-custom:hierarchy 92x25', 'layers 128x28',
        'custom-grouping-platform-name 487x28', 'custom-grouping-platform-rm 22x31',
        'Level 1 label key for Platform 619x28', 'Level 2 label key for Platform 591x28',
        'custom-grouping-platform-level-2-rm 20x20', 'Level 3 label key for Platform 591x28',
        'custom-grouping-platform-level-3-rm 20x20', 'custom-grouping-platform-add-level 61x26', 'no icon 128x28',
        'custom-grouping-team-name 487x28', 'custom-grouping-team-rm 22x31',
        'Level 1 label key for Team ownership of the service 619x28',
        'Level 2 label key for Team ownership of the service 591x28', 'custom-grouping-team-level-2-rm 20x20',
        'custom-grouping-team-add-level 61x26', 'no icon 128x28', 'custom-grouping-release-name 487x28',
        'custom-grouping-release-rm 22x31', 'Level 1 label key for Release train 619x28',
        'Level 2 label key for Release train 591x28', 'custom-grouping-release-level-2-rm 20x20',
        'custom-grouping-release-add-level 61x26', 'no icon 128x28', 'custom-grouping-hierarchy-name 487x28',
        'custom-grouping-hierarchy-rm 22x31', 'Level 1 label key for hierarchy 619x28',
        'Level 2 label key for hierarchy 591x28', 'custom-grouping-hierarchy-level-2-rm 20x20',
        'custom-grouping-hierarchy-add-level 61x26', 'custom-grouping-add 116x26', 'Suite 260x34',
        'OffReads no metrics. 160x61', 'mx-mode-off 13x13', 'AutoFinds metrics in CSV and JSO 286x61',
        'mx-mode-auto 13x13', 'StrictLike Auto, but skips JSON  352x61', 'mx-mode-strict 13x13', 'Column 1 320x28',
        'Identity: a line per value 220x28', 'Remove column 24x24', 'Column 2 320x28',
        'Breakdown: a note per point 220x28', 'Remove column 24x24', 'Column 3 320x28',
        'Identity: a line per value 220x28', 'Remove column 24x24', 'mx-add-dim 133x30',
      ],
      blocks: [
        'section.settings 1080x1579', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x1079', 'li.chain-row 446x21',
        'li.chain-row 446x21', 'li.tabchip 139x27', 'li.tabchip 155x27', 'li.tabchip 163x27', 'div.row 836x755',
        'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28',
        'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28', 'li.clevel 683x28', 'div.row 836x34',
        'section.card 836x356',
      ],
    },
    'set-filters': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 220x33', 'settings-nav-reports 220x33', 'settings-nav-filters 220x33',
        'settings-nav-labels 220x33', 'settings-nav-defects 220x33', 'settings-nav-detection-policy 220x33',
        'settings-nav-detectors 220x33', 'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33',
        'Browsers 70x23', 'Remove Chrome only from Browsers 12x14', 'Remove Firefox only from Browsers 12x14',
        'Move up 24x24', 'Move down 24x24', 'Delete group 24x24', 'Environments 98x23', 'Move up 24x24',
        'Move down 24x24', 'Delete group 24x24', 'Teams 51x23', 'Move up 24x24', 'Move down 24x24',
        'Delete group 24x24', 'Choose a group… 180x28', 'Choose a group… 180x28', 'New group name 280x28',
        'fg-create 71x28',
      ],
      blocks: [
        'section.settings 1080x487', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x360', 'li.grow 836x37',
        'li.grow 836x37', 'li.grow 836x37',
      ],
    },
    'set-filters-rename': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 220x33', 'settings-nav-reports 220x33', 'settings-nav-filters 220x33',
        'settings-nav-labels 220x33', 'settings-nav-defects 220x33', 'settings-nav-detection-policy 220x33',
        'settings-nav-detectors 220x33', 'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33',
        'Browsers 70x23', 'Remove Chrome only from Browsers 12x14', 'Remove Firefox only from Browsers 12x14',
        'Move up 24x24', 'Move down 24x24', 'Delete group 24x24', 'Group name 177x28', 'Move up 24x24',
        'Move down 24x24', 'Delete group 24x24', 'Teams 51x23', 'Move up 24x24', 'Move down 24x24',
        'Delete group 24x24', 'Choose a group… 180x28', 'Choose a group… 180x28', 'New group name 280x28',
        'fg-create 71x28',
      ],
      blocks: [
        'section.settings 1080x491', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x364', 'li.grow 836x37',
        'li.grow 836x41', 'li.grow 836x37',
      ],
    },
    'set-filters-asked': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 220x33', 'settings-nav-reports 220x33', 'settings-nav-filters 220x33',
        'settings-nav-labels 220x33', 'settings-nav-defects 220x33', 'settings-nav-detection-policy 220x33',
        'settings-nav-detectors 220x33', 'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33',
        'Browsers 70x23', 'Remove Chrome only from Browsers 12x14', 'Remove Firefox only from Browsers 12x14',
        'Move up 24x24', 'Move down 24x24', 'fg-confirm-verb-fg_browsers 68x28', 'Cancel 69x28', 'Environments 98x23',
        'Move up 24x24', 'Move down 24x24', 'Delete group 24x24', 'Teams 51x23', 'Move up 24x24', 'Move down 24x24',
        'Delete group 24x24', 'Choose a group… 180x28', 'Choose a group… 180x28', 'New group name 280x28',
        'fg-create 71x28',
      ],
      blocks: [
        'section.settings 1080x568', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x441', 'li.grow 836x118',
        'li.grow 836x37', 'li.grow 836x37',
      ],
    },
    'set-links': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'link-types-add 101x28', 'Move Issue up 22x14',
        'Move Issue down 22x14', 'link-type-icon-issue 30x28', 'link-type-key-issue 150x28',
        'link-type-label-issue 333x28', 'open/closed 104x21', 'link-type-state-issue 13x13',
        'link-type-remove-issue 22x20', 'Move Requirement up 22x14', 'Move Requirement down 22x14',
        'link-type-icon-requirement 30x28', 'link-type-key-requirement 150x28', 'link-type-label-requirement 394x28',
        'open/closed 104x21', 'link-type-state-requirement 13x13', 'link-type-remove-requirement 22x20',
        'Move Design document up 22x14', 'Move Design document down 22x14', 'link-type-icon-design 30x28',
        'link-type-key-design 150x28', 'link-type-label-design 394x28', 'open/closed 104x21',
        'link-type-state-design 13x13', 'link-type-remove-design 22x20',
      ],
      blocks: [
        'section.settings 1080x431', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x265', 'li.row 802x43',
        'li.row 802x43', 'li.row 802x43',
      ],
    },
    'set-links-picker': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'link-types-add 101x28', 'Move Issue up 22x14',
        'Move Issue down 22x14', 'link-type-icon-issue 30x28', 'link-type-key-issue 150x28',
        'link-type-label-issue 333x28', 'open/closed 104x21', 'link-type-state-issue 13x13',
        'link-type-remove-issue 22x20', 'Move Requirement up 22x14', 'Move Requirement down 22x14',
        'link-type-icon-requirement 30x28', 'Icon link 26x26', 'Icon bug 26x26', 'Icon clipboard-check 26x26',
        'Icon external 26x26', 'Icon git-branch 26x26', 'Icon git-pr 26x26', 'Icon github 26x26', 'Icon gitlab 26x26',
        'Icon file-text 26x26', 'Icon code 26x26', 'Icon book-open 26x26', 'Icon list-checks 26x26',
        'Icon message-square 26x26', 'Icon tag 26x26', 'Icon hash 26x26', 'Icon paperclip 26x26', 'Icon target 26x26',
        'Icon compass 26x26', 'Icon flask 26x26', 'Icon beaker 26x26', 'Icon package 26x26', 'Icon rocket 26x26',
        'Icon sitemap 26x26', 'Icon wrench 26x26', 'Icon video 26x26', 'Icon camera 26x26', 'Icon ruler 26x26',
        'Icon gauge 26x26', 'Icon zap 26x26', 'Icon database 26x26', 'link-type-key-requirement 150x28',
        'link-type-label-requirement 394x28', 'open/closed 104x21', 'link-type-state-requirement 13x13',
        'link-type-remove-requirement 22x20', 'Move Design document up 22x14', 'Move Design document down 22x14',
        'link-type-icon-design 30x28', 'link-type-key-design 150x28', 'link-type-label-design 394x28',
        'open/closed 104x21', 'link-type-state-design 13x13', 'link-type-remove-design 22x20',
      ],
      blocks: [
        'section.settings 1080x431', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x265', 'li.row 802x43',
        'li.row 802x43', 'div.picker 296x100', 'li.row 802x43',
      ],
    },
    'set-links-refused': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'link-types-add 101x28',
        'Dismiss the error 24x23', 'Move Issue up 22x14', 'Move Issue down 22x14', 'link-type-icon-issue 30x28',
        'link-type-key-issue 150x28', 'link-type-label-issue 333x28', 'open/closed 104x21',
        'link-type-state-issue 13x13', 'link-type-remove-issue 22x20', 'Move Requirement up 22x14',
        'Move Requirement down 22x14', 'link-type-icon-requirement 30x28', 'link-type-key-requirement 150x28',
        'link-type-label-requirement 394x28', 'open/closed 104x21', 'link-type-state-requirement 13x13',
        'link-type-remove-requirement 22x20', 'Move Design document up 22x14', 'Move Design document down 22x14',
        'link-type-icon-design 30x28', 'link-type-key-design 150x28', 'link-type-label-design 394x28',
        'open/closed 104x21', 'link-type-state-design 13x13', 'link-type-remove-design 22x20',
      ],
      blocks: [
        'section.settings 1080x431', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.card 836x300', 'li.row 802x43',
        'li.row 802x43', 'li.row 802x43',
      ],
    },
    'set-spaces': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-move-checkout-service 53x24',
        'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24', 'space-ungroup-wallet 74x24',
        'Pick a project… 240x28', 'space-rename 78x35', 'space-delete-spc_search 68x35',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 1080x844', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.spaces 836x718', 'form.row 836x35',
        'article.card 836x219', 'div.card-head 802x35', 'div.icon-editor 802x24', 'li.member 802x24',
        'li.member 802x24', 'div.row 802x28', 'article.card 836x186', 'div.card-head 802x35',
        'div.icon-editor 802x24', 'div.row 802x28', 'article.card 836x131', 'div.card-head 802x23',
        'li.member 802x28', 'li.member 802x28',
      ],
    },
    'set-spaces-rename': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'space-new-name 181x35', 'space-create 108x35',
        'Rename Payments platform 181x35', 'space-rename-save 56x35', 'Cancel 69x35',
        'space-icon-toggle-spc_payments 69x24', 'space-icon-remove-spc_payments 70x24',
        'space-move-checkout-service 53x24', 'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24',
        'space-ungroup-wallet 74x24', 'Pick a project… 240x28', 'space-rename 78x35', 'space-delete-spc_search 68x35',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 1080x844', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.spaces 836x718', 'form.row 836x35',
        'article.card 836x219', 'div.card-head 802x35', 'div.icon-editor 802x24', 'li.member 802x24',
        'li.member 802x24', 'div.row 802x28', 'article.card 836x186', 'div.card-head 802x35',
        'div.icon-editor 802x24', 'div.row 802x28', 'article.card 836x131', 'div.card-head 802x23',
        'li.member 802x28', 'li.member 802x28',
      ],
    },
    'set-spaces-asked': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-move-checkout-service 53x24',
        'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24', 'space-ungroup-wallet 74x24',
        'Pick a project… 240x28', 'space-rename 78x35', 'space-confirm-verb-spc_search 68x28', 'Cancel 69x28',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 1080x937', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.spaces 836x811', 'form.row 836x35',
        'article.card 836x219', 'div.card-head 802x35', 'div.icon-editor 802x24', 'li.member 802x24',
        'li.member 802x24', 'div.row 802x28', 'article.card 836x279', 'div.card-head 802x35',
        'div.icon-editor 802x24', 'div.row 802x28', 'article.card 836x131', 'div.card-head 802x23',
        'li.member 802x28', 'li.member 802x28',
      ],
    },
    'set-spaces-member': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-ungroup-confirm-verb-checkout-service 79x28', 'Cancel 69x28',
        'space-move-wallet 53x24', 'space-ungroup-wallet 74x24', 'Pick a project… 240x28', 'space-rename 78x35',
        'space-delete-spc_search 68x35', 'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28',
        'Pick a space… 200x28', 'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 1080x930', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.spaces 836x804', 'form.row 836x35',
        'article.card 836x305', 'div.card-head 802x35', 'div.icon-editor 802x24', 'li.member 802x110',
        'li.member 802x24', 'div.row 802x28', 'article.card 836x186', 'div.card-head 802x35',
        'div.icon-editor 802x24', 'div.row 802x28', 'article.card 836x131', 'div.card-head 802x23',
        'li.member 802x28', 'li.member 802x28',
      ],
    },
    'set-spaces-move': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-ungroup-checkout-service 74x24', 'Pick the new space… 240x28',
        'Keep 52x24', 'space-move-wallet 53x24', 'space-ungroup-wallet 74x24', 'Pick a project… 240x28',
        'space-rename 78x35', 'space-delete-spc_search 68x35', 'space-icon-toggle-spc_search 69x24',
        'Pick a project… 240x28', 'Pick a space… 200x28', 'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 1080x894', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.spaces 836x768', 'form.row 836x35',
        'article.card 836x269', 'div.card-head 802x35', 'div.icon-editor 802x24', 'li.member 802x74',
        'li.member 802x24', 'div.row 802x28', 'article.card 836x186', 'div.card-head 802x35',
        'div.icon-editor 802x24', 'div.row 802x28', 'article.card 836x131', 'div.card-head 802x23',
        'li.member 802x28', 'li.member 802x28',
      ],
    },
    'set-spaces-icon': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 81x24',
        'space-icon-remove-spc_payments 70x24', 'space-icon-apply 79x24', 'Clear pick 81x24',
        'space-move-checkout-service 53x24', 'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24',
        'space-ungroup-wallet 74x24', 'Pick a project… 240x28', 'space-rename 78x35', 'space-delete-spc_search 68x35',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 1080x1160', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.spaces 836x1034', 'form.row 836x35',
        'article.card 836x535', 'div.card-head 802x35', 'div.icon-editor 802x340', 'li.member 802x24',
        'li.member 802x24', 'div.row 802x28', 'article.card 836x186', 'div.card-head 802x35',
        'div.icon-editor 802x24', 'div.row 802x28', 'article.card 836x131', 'div.card-head 802x23',
        'li.member 802x28', 'li.member 802x28',
      ],
    },
    'set-virtual': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'vp-new 147x35', 'vp-edit-vp_payments 51x35',
        'vp-delete-vp_payments 68x35', 'vp-edit-vp_nightly 51x35', 'vp-delete-vp_nightly 68x35',
      ],
      blocks: [
        'section.settings 1080x509', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.vps 836x383', 'article.card 836x108',
        'div.card-head 802x35', 'article.card 836x108', 'div.card-head 802x35',
      ],
    },
    'set-virtual-new': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'vp-form-name 802x37',
        'Pick the space first… 802x34', 'Pick a space first 802x34', 'vp-form-predicate 802x37',
        'vp-form-cancel 69x35', 'vp-form-save 149x35', 'vp-edit-vp_payments 51x35', 'vp-delete-vp_payments 68x35',
        'vp-edit-vp_nightly 51x35', 'vp-delete-vp_nightly 68x35',
      ],
      blocks: [
        'section.settings 1080x861', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.vps 836x735', 'form.editor 836x388',
        'article.card 836x108', 'div.card-head 802x35', 'article.card 836x108', 'div.card-head 802x35',
      ],
    },
    'set-virtual-edit': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'vp-form-name 802x37',
        'Payments platform 802x34', 'checkout-servicewallet 802x34', 'vp-form-predicate 802x37',
        'vp-form-cancel 69x35', 'vp-form-save 149x35', 'vp-edit-vp_payments 51x35', 'vp-delete-vp_payments 68x35',
        'vp-edit-vp_nightly 51x35', 'vp-delete-vp_nightly 68x35',
      ],
      blocks: [
        'section.settings 1080x861', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.vps 836x735', 'form.editor 836x388',
        'article.card 836x108', 'div.card-head 802x35', 'article.card 836x108', 'div.card-head 802x35',
      ],
    },
    'set-virtual-asked': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 220x33',
        'settings-nav-virtual-projects 220x33', 'settings-nav-labels 220x33', 'settings-nav-defects 220x33',
        'settings-nav-requirements 220x33', 'settings-nav-milestones 220x33', 'settings-nav-links 220x33',
        'settings-nav-variables 220x33', 'settings-nav-server 220x33', 'vp-new 147x35', 'vp-edit-vp_payments 51x35',
        'vp-delete-vp_payments 68x35', 'vp-edit-vp_nightly 51x35', 'vp-confirm-verb-vp_nightly 68x28', 'Cancel 69x28',
      ],
      blocks: [
        'section.settings 1080x594', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33',
        'li. 220x33', 'li. 220x33', 'li. 220x33', 'li. 220x33', 'section.vps 836x468', 'article.card 836x108',
        'div.card-head 802x35', 'article.card 836x193', 'div.card-head 802x35',
      ],
    },
  },
  820: {
    'set-reports': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 70x33', 'settings-nav-reports 70x33', 'settings-nav-filters 100x33',
        'settings-nav-labels 156x33', 'settings-nav-defects 136x33', 'settings-nav-detection-policy 123x33',
        'settings-nav-detectors 99x33', 'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33',
        'inherit-mode-grouping_options 76x24', 'manual-mode-grouping_options 65x24',
        'inherit-chain-grouping_options 57x20', 'report-tab-suites-up 20x20', 'report-tab-suites-down 20x20',
        'report-tab-suites-rm 20x20', 'report-tab-custom:platform-up 20x20', 'report-tab-custom:platform-down 20x20',
        'report-tab-custom:platform-rm 20x20', 'report-tab-behaviors-up 20x20', 'report-tab-behaviors-down 20x20',
        'report-tab-behaviors-rm 20x20', 'report-tab-add-packages 91x25', 'report-tab-add-custom:team 226x25',
        'report-tab-add-custom:release 116x25', 'layers 128x28', 'custom-grouping-platform-name 383x28',
        'custom-grouping-platform-rm 22x31', 'Level 1 label key for Platform 515x28',
        'Level 2 label key for Platform 487x28', 'custom-grouping-platform-level-2-rm 20x20',
        'Level 3 label key for Platform 487x28', 'custom-grouping-platform-level-3-rm 20x20',
        'custom-grouping-platform-add-level 61x26', 'no icon 128x28', 'custom-grouping-team-name 383x28',
        'custom-grouping-team-rm 22x31', 'Level 1 label key for Team ownership of the service 515x28',
        'Level 2 label key for Team ownership of the service 487x28', 'custom-grouping-team-level-2-rm 20x20',
        'custom-grouping-team-add-level 61x26', 'no icon 128x28', 'custom-grouping-release-name 383x28',
        'custom-grouping-release-rm 22x31', 'Level 1 label key for Release train 515x28',
        'Level 2 label key for Release train 487x28', 'custom-grouping-release-level-2-rm 20x20',
        'custom-grouping-release-add-level 61x26', 'custom-grouping-add 116x26', 'Suite 260x34',
        'OffReads no metrics. 160x61', 'mx-mode-off 13x13', 'AutoFinds metrics in CSV and JSO 286x61',
        'mx-mode-auto 13x13', 'StrictLike Auto, but skips JSON  352x61', 'mx-mode-strict 13x13', 'Column 1 320x28',
        'Identity: a line per value 220x28', 'Remove column 24x24', 'Column 2 320x28',
        'Breakdown: a note per point 220x28', 'Remove column 24x24', 'mx-add-dim 133x30',
      ],
      blocks: [
        'section.settings 732x1385', 'li. 70x33', 'li. 70x33', 'li. 100x33', 'li. 156x33', 'li. 136x33', 'li. 123x33',
        'li. 99x33', 'li. 156x33', 'li. 136x33', 'section.card 732x826', 'li.tabchip 139x27', 'li.tabchip 155x27',
        'li.tabchip 163x27', 'div.row 732x567', 'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28',
        'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28', 'div.row 732x34',
        'section.card 732x359',
      ],
    },
    'set-reports-open': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 70x33', 'settings-nav-reports 70x33', 'settings-nav-filters 100x33',
        'settings-nav-labels 156x33', 'settings-nav-defects 136x33', 'settings-nav-detection-policy 123x33',
        'settings-nav-detectors 99x33', 'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33',
        'inherit-mode-grouping_options 76x24', 'manual-mode-grouping_options 65x24',
        'inherit-chain-grouping_options 67x20', 'report-tab-suites-up 20x20', 'report-tab-suites-down 20x20',
        'report-tab-suites-rm 20x20', 'report-tab-custom:platform-up 20x20', 'report-tab-custom:platform-down 20x20',
        'report-tab-custom:platform-rm 20x20', 'report-tab-behaviors-up 20x20', 'report-tab-behaviors-down 20x20',
        'report-tab-behaviors-rm 20x20', 'report-tab-add-packages 91x25', 'report-tab-add-custom:team 226x25',
        'report-tab-add-custom:release 116x25', 'report-tab-add-custom:hierarchy 92x25', 'layers 128x28',
        'custom-grouping-platform-name 383x28', 'custom-grouping-platform-rm 22x31',
        'Level 1 label key for Platform 515x28', 'Level 2 label key for Platform 487x28',
        'custom-grouping-platform-level-2-rm 20x20', 'Level 3 label key for Platform 487x28',
        'custom-grouping-platform-level-3-rm 20x20', 'custom-grouping-platform-add-level 61x26', 'no icon 128x28',
        'custom-grouping-team-name 383x28', 'custom-grouping-team-rm 22x31',
        'Level 1 label key for Team ownership of the service 515x28',
        'Level 2 label key for Team ownership of the service 487x28', 'custom-grouping-team-level-2-rm 20x20',
        'custom-grouping-team-add-level 61x26', 'no icon 128x28', 'custom-grouping-release-name 383x28',
        'custom-grouping-release-rm 22x31', 'Level 1 label key for Release train 515x28',
        'Level 2 label key for Release train 487x28', 'custom-grouping-release-level-2-rm 20x20',
        'custom-grouping-release-add-level 61x26', 'no icon 128x28', 'custom-grouping-hierarchy-name 383x28',
        'custom-grouping-hierarchy-rm 22x31', 'Level 1 label key for hierarchy 515x28',
        'Level 2 label key for hierarchy 487x28', 'custom-grouping-hierarchy-level-2-rm 20x20',
        'custom-grouping-hierarchy-add-level 61x26', 'custom-grouping-add 116x26', 'Suite 260x34',
        'OffReads no metrics. 160x61', 'mx-mode-off 13x13', 'AutoFinds metrics in CSV and JSO 286x61',
        'mx-mode-auto 13x13', 'StrictLike Auto, but skips JSON  352x61', 'mx-mode-strict 13x13', 'Column 1 320x28',
        'Identity: a line per value 220x28', 'Remove column 24x24', 'Column 2 320x28',
        'Breakdown: a note per point 220x28', 'Remove column 24x24', 'Column 3 320x28',
        'Identity: a line per value 220x28', 'Remove column 24x24', 'mx-add-dim 133x30',
      ],
      blocks: [
        'section.settings 732x1704', 'li. 70x33', 'li. 70x33', 'li. 100x33', 'li. 156x33', 'li. 136x33', 'li. 123x33',
        'li. 99x33', 'li. 156x33', 'li. 136x33', 'section.card 732x1079', 'li.chain-row 446x21',
        'li.chain-row 446x21', 'li.tabchip 139x27', 'li.tabchip 155x27', 'li.tabchip 163x27', 'div.row 732x755',
        'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28',
        'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28', 'li.clevel 579x28', 'div.row 732x34',
        'section.card 732x425',
      ],
    },
    'set-filters': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 70x33', 'settings-nav-reports 70x33', 'settings-nav-filters 101x33',
        'settings-nav-labels 156x33', 'settings-nav-defects 136x33', 'settings-nav-detection-policy 123x33',
        'settings-nav-detectors 99x33', 'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33',
        'Browsers 70x23', 'Remove Chrome only from Browsers 12x14', 'Remove Firefox only from Browsers 12x14',
        'Move up 24x24', 'Move down 24x24', 'Delete group 24x24', 'Environments 98x23', 'Move up 24x24',
        'Move down 24x24', 'Delete group 24x24', 'Teams 51x23', 'Move up 24x24', 'Move down 24x24',
        'Delete group 24x24', 'Choose a group… 180x28', 'Choose a group… 180x28', 'New group name 280x28',
        'fg-create 71x28',
      ],
      blocks: [
        'section.settings 732x544', 'li. 70x33', 'li. 70x33', 'li. 101x33', 'li. 156x33', 'li. 136x33', 'li. 123x33',
        'li. 99x33', 'li. 156x33', 'li. 136x33', 'section.card 732x360', 'li.grow 732x37', 'li.grow 732x37',
        'li.grow 732x37',
      ],
    },
    'set-filters-rename': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 70x33', 'settings-nav-reports 70x33', 'settings-nav-filters 101x33',
        'settings-nav-labels 156x33', 'settings-nav-defects 136x33', 'settings-nav-detection-policy 123x33',
        'settings-nav-detectors 99x33', 'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33',
        'Browsers 70x23', 'Remove Chrome only from Browsers 12x14', 'Remove Firefox only from Browsers 12x14',
        'Move up 24x24', 'Move down 24x24', 'Delete group 24x24', 'Group name 177x28', 'Move up 24x24',
        'Move down 24x24', 'Delete group 24x24', 'Teams 51x23', 'Move up 24x24', 'Move down 24x24',
        'Delete group 24x24', 'Choose a group… 180x28', 'Choose a group… 180x28', 'New group name 280x28',
        'fg-create 71x28',
      ],
      blocks: [
        'section.settings 732x548', 'li. 70x33', 'li. 70x33', 'li. 101x33', 'li. 156x33', 'li. 136x33', 'li. 123x33',
        'li. 99x33', 'li. 156x33', 'li. 136x33', 'section.card 732x364', 'li.grow 732x37', 'li.grow 732x41',
        'li.grow 732x37',
      ],
    },
    'set-filters-asked': {
      controls: [
        'settings-scope-project 76x33', 'settings-scope-global 71x33', 'touchfloors 220x34',
        'settings-nav-general 70x33', 'settings-nav-reports 70x33', 'settings-nav-filters 101x33',
        'settings-nav-labels 156x33', 'settings-nav-defects 136x33', 'settings-nav-detection-policy 123x33',
        'settings-nav-detectors 99x33', 'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33',
        'Browsers 70x23', 'Remove Chrome only from Browsers 12x14', 'Remove Firefox only from Browsers 12x14',
        'Move up 24x24', 'Move down 24x24', 'fg-confirm-verb-fg_browsers 68x28', 'Cancel 69x28', 'Environments 98x23',
        'Move up 24x24', 'Move down 24x24', 'Delete group 24x24', 'Teams 51x23', 'Move up 24x24', 'Move down 24x24',
        'Delete group 24x24', 'Choose a group… 180x28', 'Choose a group… 180x28', 'New group name 280x28',
        'fg-create 71x28',
      ],
      blocks: [
        'section.settings 732x625', 'li. 70x33', 'li. 70x33', 'li. 101x33', 'li. 156x33', 'li. 136x33', 'li. 123x33',
        'li. 99x33', 'li. 156x33', 'li. 136x33', 'section.card 732x441', 'li.grow 732x118', 'li.grow 732x37',
        'li.grow 732x37',
      ],
    },
    'set-links': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 85x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'link-types-add 101x28', 'Move Issue up 22x14',
        'Move Issue down 22x14', 'link-type-icon-issue 30x28', 'link-type-key-issue 150x28',
        'link-type-label-issue 229x28', 'open/closed 104x21', 'link-type-state-issue 13x13',
        'link-type-remove-issue 22x20', 'Move Requirement up 22x14', 'Move Requirement down 22x14',
        'link-type-icon-requirement 30x28', 'link-type-key-requirement 150x28', 'link-type-label-requirement 290x28',
        'open/closed 104x21', 'link-type-state-requirement 13x13', 'link-type-remove-requirement 22x20',
        'Move Design document up 22x14', 'Move Design document down 22x14', 'link-type-icon-design 30x28',
        'link-type-key-design 150x28', 'link-type-label-design 290x28', 'open/closed 104x21',
        'link-type-state-design 13x13', 'link-type-remove-design 22x20',
      ],
      blocks: [
        'section.settings 732x448', 'li. 65x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 85x33', 'li. 139x33', 'li. 61x33', 'section.card 732x265', 'li.row 698x43', 'li.row 698x43',
        'li.row 698x43',
      ],
    },
    'set-links-picker': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 85x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'link-types-add 101x28', 'Move Issue up 22x14',
        'Move Issue down 22x14', 'link-type-icon-issue 30x28', 'link-type-key-issue 150x28',
        'link-type-label-issue 229x28', 'open/closed 104x21', 'link-type-state-issue 13x13',
        'link-type-remove-issue 22x20', 'Move Requirement up 22x14', 'Move Requirement down 22x14',
        'link-type-icon-requirement 30x28', 'Icon link 26x26', 'Icon bug 26x26', 'Icon clipboard-check 26x26',
        'Icon external 26x26', 'Icon git-branch 26x26', 'Icon git-pr 26x26', 'Icon github 26x26', 'Icon gitlab 26x26',
        'Icon file-text 26x26', 'Icon code 26x26', 'Icon book-open 26x26', 'Icon list-checks 26x26',
        'Icon message-square 26x26', 'Icon tag 26x26', 'Icon hash 26x26', 'Icon paperclip 26x26', 'Icon target 26x26',
        'Icon compass 26x26', 'Icon flask 26x26', 'Icon beaker 26x26', 'Icon package 26x26', 'Icon rocket 26x26',
        'Icon sitemap 26x26', 'Icon wrench 26x26', 'Icon video 26x26', 'Icon camera 26x26', 'Icon ruler 26x26',
        'Icon gauge 26x26', 'Icon zap 26x26', 'Icon database 26x26', 'link-type-key-requirement 150x28',
        'link-type-label-requirement 290x28', 'open/closed 104x21', 'link-type-state-requirement 13x13',
        'link-type-remove-requirement 22x20', 'Move Design document up 22x14', 'Move Design document down 22x14',
        'link-type-icon-design 30x28', 'link-type-key-design 150x28', 'link-type-label-design 290x28',
        'open/closed 104x21', 'link-type-state-design 13x13', 'link-type-remove-design 22x20',
      ],
      blocks: [
        'section.settings 732x448', 'li. 65x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 85x33', 'li. 139x33', 'li. 61x33', 'section.card 732x265', 'li.row 698x43', 'li.row 698x43',
        'div.picker 296x100', 'li.row 698x43',
      ],
    },
    'set-links-refused': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 85x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'link-types-add 101x28',
        'Dismiss the error 24x23', 'Move Issue up 22x14', 'Move Issue down 22x14', 'link-type-icon-issue 30x28',
        'link-type-key-issue 150x28', 'link-type-label-issue 229x28', 'open/closed 104x21',
        'link-type-state-issue 13x13', 'link-type-remove-issue 22x20', 'Move Requirement up 22x14',
        'Move Requirement down 22x14', 'link-type-icon-requirement 30x28', 'link-type-key-requirement 150x28',
        'link-type-label-requirement 290x28', 'open/closed 104x21', 'link-type-state-requirement 13x13',
        'link-type-remove-requirement 22x20', 'Move Design document up 22x14', 'Move Design document down 22x14',
        'link-type-icon-design 30x28', 'link-type-key-design 150x28', 'link-type-label-design 290x28',
        'open/closed 104x21', 'link-type-state-design 13x13', 'link-type-remove-design 22x20',
      ],
      blocks: [
        'section.settings 732x483', 'li. 65x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 85x33', 'li. 139x33', 'li. 61x33', 'section.card 732x300', 'li.row 698x43', 'li.row 698x43',
        'li.row 698x43',
      ],
    },
    'set-spaces': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 66x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-move-checkout-service 53x24',
        'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24', 'space-ungroup-wallet 74x24',
        'Pick a project… 240x28', 'space-rename 78x35', 'space-delete-spc_search 68x35',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 732x901', 'li. 66x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.spaces 732x718', 'form.row 732x35', 'article.card 732x219',
        'div.card-head 698x35', 'div.icon-editor 698x24', 'li.member 698x24', 'li.member 698x24', 'div.row 698x28',
        'article.card 732x186', 'div.card-head 698x35', 'div.icon-editor 698x24', 'div.row 698x28',
        'article.card 732x131', 'div.card-head 698x23', 'li.member 698x28', 'li.member 698x28',
      ],
    },
    'set-spaces-rename': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 66x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'space-new-name 181x35', 'space-create 108x35',
        'Rename Payments platform 181x35', 'space-rename-save 56x35', 'Cancel 69x35',
        'space-icon-toggle-spc_payments 69x24', 'space-icon-remove-spc_payments 70x24',
        'space-move-checkout-service 53x24', 'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24',
        'space-ungroup-wallet 74x24', 'Pick a project… 240x28', 'space-rename 78x35', 'space-delete-spc_search 68x35',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 732x901', 'li. 66x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.spaces 732x718', 'form.row 732x35', 'article.card 732x219',
        'div.card-head 698x35', 'div.icon-editor 698x24', 'li.member 698x24', 'li.member 698x24', 'div.row 698x28',
        'article.card 732x186', 'div.card-head 698x35', 'div.icon-editor 698x24', 'div.row 698x28',
        'article.card 732x131', 'div.card-head 698x23', 'li.member 698x28', 'li.member 698x28',
      ],
    },
    'set-spaces-asked': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 66x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-move-checkout-service 53x24',
        'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24', 'space-ungroup-wallet 74x24',
        'Pick a project… 240x28', 'space-rename 78x35', 'space-confirm-verb-spc_search 68x28', 'Cancel 69x28',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 732x994', 'li. 66x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.spaces 732x811', 'form.row 732x35', 'article.card 732x219',
        'div.card-head 698x35', 'div.icon-editor 698x24', 'li.member 698x24', 'li.member 698x24', 'div.row 698x28',
        'article.card 732x279', 'div.card-head 698x35', 'div.icon-editor 698x24', 'div.row 698x28',
        'article.card 732x131', 'div.card-head 698x23', 'li.member 698x28', 'li.member 698x28',
      ],
    },
    'set-spaces-member': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 66x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-ungroup-confirm-verb-checkout-service 79x28', 'Cancel 69x28',
        'space-move-wallet 53x24', 'space-ungroup-wallet 74x24', 'Pick a project… 240x28', 'space-rename 78x35',
        'space-delete-spc_search 68x35', 'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28',
        'Pick a space… 200x28', 'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 732x987', 'li. 66x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.spaces 732x804', 'form.row 732x35', 'article.card 732x305',
        'div.card-head 698x35', 'div.icon-editor 698x24', 'li.member 698x110', 'li.member 698x24', 'div.row 698x28',
        'article.card 732x186', 'div.card-head 698x35', 'div.icon-editor 698x24', 'div.row 698x28',
        'article.card 732x131', 'div.card-head 698x23', 'li.member 698x28', 'li.member 698x28',
      ],
    },
    'set-spaces-move': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 66x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 69x24',
        'space-icon-remove-spc_payments 70x24', 'space-ungroup-checkout-service 74x24', 'Pick the new space… 240x28',
        'Keep 52x24', 'space-move-wallet 53x24', 'space-ungroup-wallet 74x24', 'Pick a project… 240x28',
        'space-rename 78x35', 'space-delete-spc_search 68x35', 'space-icon-toggle-spc_search 69x24',
        'Pick a project… 240x28', 'Pick a space… 200x28', 'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 732x951', 'li. 66x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.spaces 732x768', 'form.row 732x35', 'article.card 732x269',
        'div.card-head 698x35', 'div.icon-editor 698x24', 'li.member 698x74', 'li.member 698x24', 'div.row 698x28',
        'article.card 732x186', 'div.card-head 698x35', 'div.icon-editor 698x24', 'div.row 698x28',
        'article.card 732x131', 'div.card-head 698x23', 'li.member 698x28', 'li.member 698x28',
      ],
    },
    'set-spaces-icon': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 66x33',
        'settings-nav-virtual-projects 117x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'space-new-name 181x35', 'space-create 108x35',
        'space-rename 78x35', 'space-delete-spc_payments 68x35', 'space-icon-toggle-spc_payments 81x24',
        'space-icon-remove-spc_payments 70x24', 'space-icon-apply 79x24', 'Clear pick 81x24',
        'space-move-checkout-service 53x24', 'space-ungroup-checkout-service 74x24', 'space-move-wallet 53x24',
        'space-ungroup-wallet 74x24', 'Pick a project… 240x28', 'space-rename 78x35', 'space-delete-spc_search 68x35',
        'space-icon-toggle-spc_search 69x24', 'Pick a project… 240x28', 'Pick a space… 200x28',
        'Pick a space… 200x28',
      ],
      blocks: [
        'section.settings 732x1217', 'li. 66x33', 'li. 117x33', 'li. 156x33', 'li. 136x33', 'li. 156x33',
        'li. 136x33', 'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.spaces 732x1034', 'form.row 732x35',
        'article.card 732x535', 'div.card-head 698x35', 'div.icon-editor 698x340', 'li.member 698x24',
        'li.member 698x24', 'div.row 698x28', 'article.card 732x186', 'div.card-head 698x35',
        'div.icon-editor 698x24', 'div.row 698x28', 'article.card 732x131', 'div.card-head 698x23',
        'li.member 698x28', 'li.member 698x28',
      ],
    },
    'set-virtual': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 118x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'vp-new 147x35', 'vp-edit-vp_payments 51x35',
        'vp-delete-vp_payments 68x35', 'vp-edit-vp_nightly 51x35', 'vp-delete-vp_nightly 68x35',
      ],
      blocks: [
        'section.settings 732x566', 'li. 65x33', 'li. 118x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.vps 732x383', 'article.card 732x108', 'div.card-head 698x35',
        'article.card 732x108', 'div.card-head 698x35',
      ],
    },
    'set-virtual-new': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 118x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'vp-form-name 698x37',
        'Pick the space first… 698x34', 'Pick a space first 698x34', 'vp-form-predicate 698x37',
        'vp-form-cancel 69x35', 'vp-form-save 149x35', 'vp-edit-vp_payments 51x35', 'vp-delete-vp_payments 68x35',
        'vp-edit-vp_nightly 51x35', 'vp-delete-vp_nightly 68x35',
      ],
      blocks: [
        'section.settings 732x918', 'li. 65x33', 'li. 118x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.vps 732x735', 'form.editor 732x388', 'article.card 732x108',
        'div.card-head 698x35', 'article.card 732x108', 'div.card-head 698x35',
      ],
    },
    'set-virtual-edit': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 118x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'vp-form-name 698x37',
        'Payments platform 698x34', 'checkout-servicewallet 698x34', 'vp-form-predicate 698x37',
        'vp-form-cancel 69x35', 'vp-form-save 149x35', 'vp-edit-vp_payments 51x35', 'vp-delete-vp_payments 68x35',
        'vp-edit-vp_nightly 51x35', 'vp-delete-vp_nightly 68x35',
      ],
      blocks: [
        'section.settings 732x918', 'li. 65x33', 'li. 118x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.vps 732x735', 'form.editor 732x388', 'article.card 732x108',
        'div.card-head 698x35', 'article.card 732x108', 'div.card-head 698x35',
      ],
    },
    'set-virtual-asked': {
      controls: [
        'settings-scope-project 75x33', 'settings-scope-global 72x33', 'settings-nav-spaces 65x33',
        'settings-nav-virtual-projects 118x33', 'settings-nav-labels 156x33', 'settings-nav-defects 136x33',
        'settings-nav-requirements 156x33', 'settings-nav-milestones 136x33', 'settings-nav-links 84x33',
        'settings-nav-variables 139x33', 'settings-nav-server 61x33', 'vp-new 147x35', 'vp-edit-vp_payments 51x35',
        'vp-delete-vp_payments 68x35', 'vp-edit-vp_nightly 51x35', 'vp-confirm-verb-vp_nightly 68x28', 'Cancel 69x28',
      ],
      blocks: [
        'section.settings 732x651', 'li. 65x33', 'li. 118x33', 'li. 156x33', 'li. 136x33', 'li. 156x33', 'li. 136x33',
        'li. 84x33', 'li. 139x33', 'li. 61x33', 'section.vps 732x468', 'article.card 732x108', 'div.card-head 698x35',
        'article.card 732x193', 'div.card-head 698x35',
      ],
    },
  },
}

test.describe('settings lot 3, a mouse', () => {
  // every view of the lot: each component's screen at rest and each of its
  // own open forms and questions
  const atRest = LOT3S_VIEWS

  for (const [width, height] of [[1440, 900], [820, 1180]] as const) {
    test(`D1 settings lot 3 ${width}: no band is drawn and no box differs`, async ({ page, clean, fetchFailures }) => {
      test.setTimeout(240_000)
      await page.setViewportSize({ width, height })
      await page.emulateMedia({ reducedMotion: 'reduce' })
      for (const view of atRest) {
        await view.open(page)
        if (view.staged) {
          // the view's own refused write is the one failure its stage
          // answers (the link types' PUT): nothing else failed, and the
          // guard reads on from here
          expect(fetchFailures.filter((f) => !f.includes('/api/v1/config/link-types'))).toEqual([])
          fetchFailures.length = 0
        }
        const read = await page.evaluate(readLot3Boxes)
        if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1: view.name, width, controls: read.controls, blocks: read.blocks }) + '\n')
        expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
        expect.soft({ controls: read.controls, blocks: read.blocks }, `${view.name} ${width}: the boxes are the base's`).toEqual(LOT3_BOXES[width]?.[view.name])
        await page.unrouteAll({ behavior: 'ignoreErrors' })
      }
      clean(`D1 lot 3 ${width}`)
    })
  }
})

// ── E: lot 3's evidence pair (under TOR_TF_PAIRS alone) ─────────────────

/** shots alone, at 390 and 820 with touch: the new arrow pair and a tab
 *  chip's verb, focused. No J1 cell: the screens are the views' own */
const LOT3_FOCUS_VIEWS: View[] = [
  {
    name: 'set-links-focus',
    open: async (p) => {
      await linkPage(p)
      await focusByKeys(p, p.getByRole('button', { name: 'Move Requirement down' }), 'outline')
    },
  },
  {
    name: 'set-reports-focus',
    open: async (p) => {
      await reportsPage(p)
      await focusByKeys(p, p.getByTestId('report-tab-suites-down'), 'outline')
    },
  },
]

/** runs in the page: each control's own text against the ground under it,
 *  the colours painted into one pixel as the browser mixes them */
function readLot3Ratios(): string[] {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const g = canvas.getContext('2d', { willReadFrequently: true })!
  const paint = (layers: [string, number][]): number[] => {
    g.clearRect(0, 0, 1, 1)
    for (const [colour, alpha] of layers) {
      g.globalAlpha = alpha
      g.fillStyle = colour
      g.fillRect(0, 0, 1, 1)
    }
    return [...g.getImageData(0, 0, 1, 1).data].slice(0, 3)
  }
  const light = (rgb: number[]): number => {
    const [r, gr, b] = rgb.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * r! + 0.7152 * gr! + 0.0722 * b!
  }
  const out = new Set<string>()
  for (const el of document.querySelectorAll<HTMLElement>('#main button, #main label.statetoggle, #main label.mode')) {
    if (!el.checkVisibility() || el.matches(':disabled')) continue
    const ground: [string, number][] = [[getComputedStyle(document.documentElement).backgroundColor, 1], [getComputedStyle(document.body).backgroundColor, 1]]
    const chain: Element[] = []
    for (let a: Element | null = el; a && a !== document.body; a = a.parentElement) chain.unshift(a)
    let opacity = 1
    for (const a of chain) {
      const s = getComputedStyle(a)
      opacity *= Number(s.opacity)
      ground.push([s.backgroundColor, 1])
    }
    const ink = getComputedStyle(el).color
    const back = light(paint(ground))
    const fore = light(paint([...ground, [ink, opacity]]))
    const ratio = Math.round(((Math.max(back, fore) + 0.05) / (Math.min(back, fore) + 0.05)) * 100) / 100
    out.add(`${el.tagName.toLowerCase()}.${el.classList[0] ?? ''} ${ink} ${ratio}`)
  }
  return [...out].sort()
}

for (const size of PAIRS ? EVIDENCE : []) {
  test.describe(`settings lot 3 evidence at ${size.tag}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const theme of ['light', 'dark'] as const) {
      const rings = size.tag === '390' || size.tag === '820' ? LOT3_FOCUS_VIEWS : []
      for (const view of [...LOT3S_VIEWS, ...rings]) {
        test(`E @pair settings-lot3 ${view.name} ${theme} ${size.tag}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await view.open(page)
          await page.evaluate(() => document.querySelectorAll('.nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))
          const table = await keep(page, `${view.name}-${theme}-${size.tag}`)
          const boxes = await page.evaluate(readLot3Boxes)
          const extra = {
            sideways: await reachesPast(page),
            heights: await page.evaluate(() => [...document.querySelectorAll('#main section')].map((s) => Math.round(s.getBoundingClientRect().height))),
            blocks: boxes.blocks,
            bands: boxes.bands.length,
            ratios: await page.evaluate(readLot3Ratios),
            axeNodes: (await new AxeBuilder({ page }).analyze()).violations.flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`)),
          }
          table(await page.evaluate(readControls, { sel: CONTROLS, scope: view.scope ?? null, owed: [], pins: [] }), extra)
        })
      }
    }
  })
}

// the fix round's pair: the views whose layout it moves, at the widths where
// it moves them (touch, both themes)
const LOT3_FIX_SHOTS: { view: View; widths: number[] }[] = [
  { view: lot3View('set-links'), widths: [320, 360, 390, 744, 768, 820, 1024, 1180] },
  { view: lot3View('set-links-picker'), widths: [390, 768, 1024] },
  {
    view: {
      name: 'set-links-cleared',
      open: async (p) => {
        await linkPage(p)
        await p.getByTestId('link-type-label-issue').fill('')
        await expect(p.getByTestId('link-type-error-issue')).toBeVisible()
      },
    },
    widths: [820],
  },
  { view: lot3View('set-spaces'), widths: [320, 390, 820] },
  { view: lot3View('set-spaces-move'), widths: [320, 390] },
]

for (const { view, widths } of PAIRS ? LOT3_FIX_SHOTS : []) {
  for (const width of widths) {
    test.describe(`settings lot 3 fix evidence, ${view.name} at ${width}`, () => {
      test.use(lot3At(width, width <= 390 ? 2600 : 1400))

      for (const theme of ['light', 'dark'] as const) {
        test(`E @pair lot3-fix ${view.name} ${theme} ${width}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await view.open(page)
          await page.evaluate(() => document.querySelectorAll('.nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))
          const table = await keep(page, `${view.name}-${theme}-${width}`)
          const extra = {
            sideways: await reachesPast(page),
            linkRows: await page.evaluate(readLinkRows),
            keys: await page.evaluate(readKeys),
            bucket: await page.evaluate(readBucket),
            heights: await page.evaluate(() => [...document.querySelectorAll('#main section')].map((s) => Math.round(s.getBoundingClientRect().height))),
            axeNodes: (await new AxeBuilder({ page }).analyze()).violations.flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`)),
          }
          table(await page.evaluate(readControls, { sel: CONTROLS, scope: view.scope ?? null, owed: [], pins: [] }), extra)
        })
      }
    })
  }
}

// ── fix-touch-floors-settings, lot 5: the cells ─────────────────────────
// K1 to K3 (J1, J2, J3) ride the lot's views above. Here: the import
// preview as rows and as a table (K3, K4), the taps (K5), 320 (K7), a mouse
// (D1) and the evidence pair.

const lot5View = (name: string): View => LOT5_VIEWS.find((v) => v.name === name)!

/** how far the document, the layout viewport, the main region, the topic and
 *  an open dialog's body reach past themselves */
const lot5Sideways = (page: Page) =>
  page.evaluate(() => {
    const past = (e: Element | null | undefined): number => (e ? e.scrollWidth - e.clientWidth : 0)
    const dialog = [...document.querySelectorAll('[data-testid="tor-dialog-body"]')].pop()
    return {
      document: Math.max(0, document.documentElement.scrollWidth - innerWidth),
      viewport: Math.max(0, innerWidth - Math.round(visualViewport?.width ?? innerWidth)),
      main: past(document.getElementById('main')),
      topic: past(document.querySelector('#main .topic-body')),
      dialog: past(dialog),
    }
  })
const LOT5_STILL = { document: 0, viewport: 0, main: 0, topic: 0, dialog: 0 }

/** runs in the page: the import preview's list of changes read as rows: the
 *  key is the name and the op stands at its right; then a line for the
 *  section and one for before and after */
function readImportRows(): { faults: string[]; rows: number; facts: { row: number; col: number; word: string; value: string }[] } {
  const table = document.querySelector<HTMLElement>('[data-testid="import-changes"]')!
  const faults: string[] = []
  const facts: { row: number; col: number; word: string; value: string }[] = []
  const probe = document.body.appendChild(document.createElement('span'))
  probe.style.cssText = 'color: var(--color-text-muted); font-family: var(--tor-font-ui)'
  const muted = getComputedStyle(probe).color
  const sans = getComputedStyle(probe).fontFamily
  probe.remove()
  if (table.getAttribute('role') !== 'table') faults.push('the role table is not written')
  for (const [sel, role] of [['thead, tbody', 'rowgroup'], ['tr', 'row'], ['th', 'columnheader'], ['td', 'cell']] as const) {
    const bare = [...table.querySelectorAll(sel)].filter((el) => el.getAttribute('role') !== role).length
    if (bare) faults.push(`${bare} of ${sel} without the written role ${role}`)
  }
  const head = table.querySelector('thead')!.getBoundingClientRect()
  if (head.width > 1.5 || head.height > 1.5) faults.push(`the head row stands in view (${head.width}x${head.height})`)
  const rows = [...table.querySelectorAll<HTMLElement>(':scope > tbody > tr')]
  rows.forEach((tr, i) => {
    const row = tr.getBoundingClientRect()
    if (getComputedStyle(tr).borderBottomWidth !== '1px') faults.push(`row ${i}: the row draws no hairline`)
    const [section, key, op, values] = [...tr.querySelectorAll<HTMLElement>(':scope > td')] as [HTMLElement, HTMLElement, HTMLElement, HTMLElement]
    const name = key.getBoundingClientRect()
    const status = op.getBoundingClientRect()
    const mid = status.top + status.height / 2
    if (Math.abs(name.left - row.left) > 1) faults.push(`row ${i}: the key does not start the row`)
    if (mid < name.top - 1 || mid > name.bottom + 1 || Math.abs(status.right - row.right) > 1) faults.push(`row ${i}: the op is not at the key's right`)
    for (const [col, td, word] of [[0, section, 'Section'], [3, values, 'Before → after']] as const) {
      const box = td.getBoundingClientRect()
      const before = getComputedStyle(td, '::before')
      if (name.top > box.top) faults.push(`row ${i} ${word}: the key is not the first line`)
      if (box.right > row.right + 0.5) faults.push(`row ${i} ${word}: the cell ends past its row`)
      if (!before.content.startsWith(`"${word}"`)) faults.push(`row ${i} ${word}: no column word before the value (${before.content})`)
      else if (before.color !== muted || before.fontFamily !== sans) faults.push(`row ${i} ${word}: the word wears ${before.color}`)
      const range = document.createRange()
      range.selectNodeContents(td)
      const drawn = [...range.getClientRects()].filter((q) => q.width > 1 && q.height > 1)
      if (Math.min(...drawn.map((q) => q.left)) < box.left + 95) faults.push(`row ${i} ${word}: the value does not start past the word's lane`)
      if (Math.max(...drawn.map((q) => q.right)) > box.right + 0.5) faults.push(`row ${i} ${word}: the value ends past its cell`)
      facts.push({ row: i, col, word, value: (td.textContent ?? '').replace(/\s+/g, ' ').trim() })
    }
  })
  return { faults, rows: rows.length, facts }
}

/** runs in the page: the import preview's list of changes read as a TABLE:
 *  each row's height, its value's lines (one line box each) and the room
 *  under the GLYPH BOX of the value's last line to the row's bottom edge,
 *  where the hairline is drawn (above it: positive; past it, into the next
 *  row: negative), then the room from the row's bottom to the next row's
 *  first line. The glyph box sits inside its line box with the leading around
 *  it (21 px a line, 18 of glyphs), so a row that grew reads its 5 px of
 *  padding as 7.5 */
function readImportTable(): { head: string; rows: { h: number; lines: number; under: number; next: number | null }[] } {
  const table = document.querySelector<HTMLElement>('[data-testid="import-changes"]')!
  const lineBoxes = (el: Element): DOMRect[] => {
    const out: DOMRect[] = []
    const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
    for (let n = walker.nextNode(); n; n = walker.nextNode()) {
      const range = document.createRange()
      range.selectNodeContents(n)
      out.push(...range.getClientRects())
    }
    return out.filter((q) => q.width > 1 && q.height > 1)
  }
  const round = (v: number): number => Math.round(v * 10) / 10
  const rows = [...table.querySelectorAll<HTMLElement>(':scope > tbody > tr')]
  const boxes = rows.map((tr) => lineBoxes(tr.querySelector('.vals')!))
  const thead = table.querySelector('thead')!
  return {
    head: `${getComputedStyle(thead).display} ${thead.getBoundingClientRect().height > 10 ? 'in view' : 'out of view'}`,
    rows: rows.map((tr, i) => {
      const row = tr.getBoundingClientRect()
      return {
        h: round(row.height),
        lines: new Set(boxes[i]!.map((q) => Math.round(q.top))).size,
        under: round(row.bottom - Math.max(...boxes[i]!.map((q) => q.bottom))),
        next: boxes[i + 1] ? round(Math.min(...boxes[i + 1]!.map((q) => q.top)) - row.bottom) : null,
      }
    }),
  }
}

/** K7's lot 5 views: the sections and their dialogs at 320 */
const LOT5_NARROW = LOT5_VIEWS.map((v) => v.name)

for (const width of [320, 390, 820]) {
  test.describe(`lot 5 at ${width}`, () => {
    test.use({ viewport: { width, height: width > 640 ? 1180 : 844 }, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    // K3: the list of changes is rows on a phone
    if (width <= 640) {
      test(`K3 set-import-preview ${width}: the changes are rows`, async ({ page, clean }) => {
        await importPreview(page)
        await coarse(page)
        const read = await page.evaluate(readImportRows)
        clean(`import preview ${width}`)
        expect.soft(await lot5Sideways(page), 'nothing scrolls sideways').toEqual(LOT5_STILL)
        expect(read.rows, 'the two changes').toBe(2)
        expect.soft(read.faults, 'the rows').toEqual([])
        const named = page.locator('[data-testid="import-changes"]')
        await expect.soft(page.getByTestId('import-preview').getByRole('table', { includeHidden: false }).filter({ has: page.locator('tbody .op') })).toHaveCount(1, { timeout: 1_000 })
        await expect.soft(named.getByRole('columnheader'), 'the column heads by role').toHaveCount(4, { timeout: 1_000 })
        await expect.soft(named.getByRole('row'), 'the rows by role').toHaveCount(read.rows + 1, { timeout: 1_000 })
        for (const fact of read.facts) {
          const cell = named.locator(':scope > tbody > tr').nth(fact.row).locator(':scope > td').nth(fact.col)
          // a cell's name is its value alone: the column's word comes from the head
          await expect.soft(cell, `row ${fact.row} ${fact.word}`).toHaveAccessibleName(only(fact.value), { timeout: 500 })
        }
      })
    }

    // K7: no section of the lot, and no dialog of it, scrolls sideways
    if (width === 320) {
      for (const name of LOT5_NARROW) {
        test(`K7 ${name} 320: nothing scrolls sideways`, async ({ page, clean }) => {
          await lot5View(name).open(page)
          await coarse(page)
          expect(await lot5Sideways(page)).toEqual(LOT5_STILL)
          if (!lot5View(name).staged) clean(`${name} 320`)
        })
      }
    }
  })
}

// K4 (lot 5's review, F1): at 820 and at 1024 with touch the changes stay a
// table and its rows stand at 45 AT THE LEAST, growing with their lines. The
// shared rule's 45 is a HARD height on a td laid out as a flex box (lot 2's
// review, F1: the same mechanism): the value cell is a cell again under a
// finger above the tier and the pair's wrapper carries the flex line (M48)
for (const width of [820, 1024]) {
  test.describe(`lot 5 at ${width}, the import preview`, () => {
    test.use({ viewport: { width, height: width > 1000 ? 1400 : 1180 }, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K4 set-import-preview ${width}: a table that fits stays a table, its rows grow with their lines`, async ({ page, clean }) => {
      await importPreview(page, IMPORT_DIFF_LONG)
      await coarse(page)
      const read = await page.evaluate(readImportTable)
      clean(`import preview ${width}`)
      expect.soft(read.head, 'the head row in view').toBe('table-header-group in view')
      expect.soft(await lot5Sideways(page), 'nothing scrolls sideways').toEqual(LOT5_STILL)
      expect.soft(read.rows.map((r) => r.h), 'the rows: 45 at the least, grown with their lines (a line 21 and the padding 10)').toEqual([45, 74, 53])
      expect.soft(read.rows.map((r) => r.lines), 'the values take one, three and two lines').toEqual([1, 3, 2])
      expect.soft(read.rows.map((r) => r.under), 'the glyph box of each value\'s last line over its row\'s hairline: the padding kept (5 and the leading), the one-line row centred in its 45').toEqual([14, 7.5, 7.5])
      expect(read.rows[1]!.next, "the three-line row's next row begins below its hairline").toBeGreaterThanOrEqual(0)
    })
  })
}

// K5: a real tap 1 px inside the band's edge, outside the paint, acts
for (const size of WIDTHS) {
  test.describe(`lot 5 at ${size.width}, the taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K5 ${size.width}: a tap in Export's band downloads`, async ({ page, clean }) => {
      await lot5View('set-general').open(page)
      const download = page.waitForEvent('download', { timeout: 8_000 })
      await tapBand(page, page.getByTestId('settings-export'))
      expect((await download).suggestedFilename()).toBe(`${PROJECT}-settings.json`)
      clean('the export')
    })

    test(`K5 ${size.width}: a tap in the import preview's Cancel band closes it`, async ({ page, clean }) => {
      await importPreview(page)
      await tapBand(page, page.getByTestId('import-cancel'))
      await expect(page.getByTestId('import-preview')).toHaveCount(0)
      clean('the preview closed')
    })
  })
}

// D1: a mouse sees no difference at 1440, and no room of the floor anywhere

/** runs in the page: the section's and the dialog's controls and blocks as
 *  boxes, the bands drawn and the room a floor rule gives */
function readLot5Boxes(): { bands: string[]; controls: string[]; blocks: string[]; roomed: string[]; heads: string[] } {
  const dialog = [...document.querySelectorAll<HTMLElement>('.tor-dlg')].pop()
  const root = dialog ?? document.getElementById('main')!
  const all = (sel: string): HTMLElement[] => [...root.querySelectorAll<HTMLElement>(sel)]
  const size = (el: Element): string => {
    const r = el.getBoundingClientRect()
    return `${Math.round(r.width)}x${Math.round(r.height)}`
  }
  const eid = [...document.querySelectorAll('.tor-eid-btn')]
    .filter((el) => getComputedStyle(el, '::before').top !== '' && getComputedStyle(el).position === 'relative')
    .map((el) => `${el.classList.contains('tor-eid-chip') ? 'chip' : 'text'} ${getComputedStyle(el, '::before').top}`)
  return {
    bands: [...document.querySelectorAll('.tor-hit,.tor-hit-square,.tor-btn,.tor-verb,.csec-head')]
      .filter((el) => {
        const b = getComputedStyle(el, '::before')
        return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
      })
      .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    controls: all('button, a[href], input, textarea').filter((c) => c.getBoundingClientRect().width > 1).map((c) => `${c.getAttribute('aria-label') ?? c.textContent?.trim() ?? ''} ${size(c)}`),
    // the blocks the floor gives room to: their heights say a padding or a gap moved
    blocks: [
      ...all('.det, .det-row, .det-bar, .det-verbs, .det-field, .det-label-row, .det-diags, .det-trail, .det-trail-row, .det-view, .dpp, .dpp-samples, .expimp, .dac, .body, tbody tr').map(
        (e) => `${[...e.classList][0] ?? e.tagName.toLowerCase()} ${size(e)}`,
      ),
      ...[...new Set(eid)],
    ],
    roomed: all('button, td, .det-row, .det-verbs, .det-diags, .det-label-row, .det-trail-more')
      .filter((el) => {
        const s = getComputedStyle(el)
        return s.minHeight === '44px' || s.minWidth === '44px' || s.height === '45px'
      })
      .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
    heads: all('table').map((t) => (t.querySelector('thead')!.getBoundingClientRect().height > 10 ? 'in view' : 'out of view')),
  }
}

/** the boxes read at the base (bde9e1d4) with a mouse at 1440, every view
 *  of the lot (TOR_TF_DUMP writes them) */
const LOT5_BOXES_AT_1440: Record<string, { controls: string[]; blocks: string[] }> = {
  "set-detectors": {
    controls: [
      "Project 76x33",
      "Global 71x33",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      " 36x24",
      "All 3 58x33",
      "Space 1 79x33",
      "Project 2 86x33",
      "New detector 120x24",
      "Copy js detector id DET-JS7K3Y2 107x18",
      "Edit 46x24",
      "Preview 68x24",
      "Activate 70x24",
      "Delete 61x24",
      "Copy js detector id DET-PMB1VPF 107x18",
      "Edit 46x24",
      "Preview 68x24",
      "Activate 70x24",
      "Delete 61x24",
      "Copy js detector id DET-ORG4MEA 107x18",
      "Edit 46x24",
      "Delete 61x24",
    ],
    blocks: [
      "det 836x328",
      "det-bar 836x33",
      "det-row 836x66",
      "det-verbs 257x24",
      "det-row 836x66",
      "det-verbs 257x24",
      "det-row 836x66",
      "det-verbs 111x24",
      "chip -3px",
    ],
  },
  "set-detectors-asked": {
    controls: [
      "Project 76x33",
      "Global 71x33",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      " 36x24",
      "All 3 58x33",
      "Space 1 79x33",
      "Project 2 86x33",
      "New detector 120x24",
      "Copy js detector id DET-JS7K3Y2 107x18",
      "Edit 46x24",
      "Preview 68x24",
      "Activate 70x24",
      "Delete detector 125x28",
      "Cancel 69x28",
      "Copy js detector id DET-PMB1VPF 107x18",
      "Edit 46x24",
      "Preview 68x24",
      "Activate 70x24",
      "Delete 61x24",
      "Copy js detector id DET-ORG4MEA 107x18",
      "Edit 46x24",
      "Delete 61x24",
    ],
    blocks: [
      "det 836x424",
      "det-bar 836x33",
      "det-row 836x162",
      "det-verbs 192x24",
      "det-row 836x66",
      "det-verbs 257x24",
      "det-row 836x66",
      "det-verbs 111x24",
      "chip -3px",
    ],
  },
  "set-detectors-new": {
    controls: [
      "Close New detector 28x28",
      "Org 52x33",
      "Space 68x33",
      "Project 76x33",
      " 293x28",
      " 598x28",
      "Description and config schema 598x34",
      " 582x56",
      " 582x75",
      "Save and preview 136x28",
      "Save as draft 109x28",
      "Activate 78x28",
    ],
    blocks: [
      "det-row 598x108",
      "det-field 293x108",
      "det-field 293x108",
      "det-field 598x54",
      "det-field 582x82",
      "det-field 582x100",
      "det-field 598x256",
      "det-label-row 598x24",
      "dpp 340x61",
      "chip -3px",
    ],
  },
  "set-detectors-edit": {
    controls: [
      "Close Edit Checkout failures by shape 28x28",
      "Copy js detector id DET-JS7K3Y2 293x12",
      " 598x28",
      "Description and config schema 598x34",
      " 582x56",
      " 582x75",
      "View 50x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "Show 2 more versions 148x24",
      "Delete 61x24",
      "Preview 77x28",
      "Save as draft 109x28",
      "Activate 78x28",
    ],
    blocks: [
      "det-row 598x47",
      "det-field 293x47",
      "det-field 293x47",
      "det-field 598x54",
      "det-field 582x82",
      "det-field 582x100",
      "det-field 598x250",
      "det-label-row 598x24",
      "dpp 340x61",
      "det-trail 340x304",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "chip -3px",
      "text -6px",
    ],
  },
  "set-detectors-version": {
    controls: [
      "Close Edit Checkout failures by shape 28x28",
      "Copy js detector id DET-JS7K3Y2 293x12",
      " 598x28",
      "Description and config schema 598x34",
      " 582x56",
      " 582x75",
      "Back to the draft 120x24",
      "Load into editor 114x24",
      "View 50x24",
      "Back to the draft 120x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "Show 2 more versions 148x24",
    ],
    blocks: [
      "det-row 598x47",
      "det-field 293x47",
      "det-field 293x47",
      "det-field 598x54",
      "det-field 582x82",
      "det-field 582x100",
      "det-view 598x59",
      "det-field 598x250",
      "det-label-row 598x24",
      "det-trail 340x304",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "chip -3px",
      "text -6px",
    ],
  },
  "set-detectors-problems": {
    controls: [
      "Close Edit Checkout failures by shape 28x28",
      "Copy js detector id DET-JS7K3Y2 293x12",
      " 598x28",
      "Description and config schema 598x34",
      " 582x56",
      " 582x75",
      "2 problems 107x24",
      "Date is not available in a detector: the same input must always give the same key.line 2 539x23",
      "Math.random is not available in a detector: the same input must always give the same key.line 3 590x23",
      "Go to the problems 302x23",
      "View 50x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "Show 2 more versions 148x24",
      "Delete 61x24",
      "Preview 77x28",
      "Save as draft 109x28",
      "Activate 78x28",
    ],
    blocks: [
      "det-row 598x47",
      "det-field 293x47",
      "det-field 293x47",
      "det-field 598x54",
      "det-field 582x82",
      "det-field 582x100",
      "det-field 598x304",
      "det-label-row 598x24",
      "det-diags 598x48",
      "dpp 340x152",
      "det-trail 340x304",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "chip -3px",
      "text -6px",
    ],
  },
  "set-detectors-preview": {
    controls: [
      "Close Edit Checkout failures by shape 28x28",
      "Copy js detector id DET-JS7K3Y2 293x12",
      " 598x28",
      "Description and config schema 598x34",
      " 582x56",
      " 582x75",
      "RES-G0M0ABC 80x18",
      "RES-G0M1ABC 80x18",
      "RES-G0M2ABC 80x18",
      "RES-G1M0ABC 80x18",
      "RES-G1M1ABC 80x18",
      "RES-G1M2ABC 80x18",
      "RES-G2M0ABC 80x18",
      "RES-G2M1ABC 80x18",
      "RES-G2M2ABC 80x18",
      "RES-G3M0ABC 80x18",
      "RES-G3M1ABC 80x18",
      "RES-G3M2ABC 80x18",
      "RES-G4M0ABC 80x18",
      "RES-G4M1ABC 80x18",
      "RES-G4M2ABC 80x18",
      "RES-G5M0ABC 80x18",
      "RES-G5M1ABC 80x18",
      "RES-G5M2ABC 80x18",
      "Show 2 more groups 141x24",
      "View 50x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "Show 2 more versions 148x24",
      "Delete 61x24",
      "Preview 77x28",
      "Save as draft 109x28",
      "Activate 78x28",
    ],
    blocks: [
      "det-row 598x47",
      "det-field 293x47",
      "det-field 293x47",
      "det-field 598x54",
      "det-field 582x82",
      "det-field 582x100",
      "det-field 598x250",
      "det-label-row 598x24",
      "dpp 340x659",
      "dpp-samples 340x378",
      "det-trail 340x304",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "chip -3px",
      "text -6px",
    ],
  },
  "set-detectors-preview-failed": {
    controls: [
      "Close Edit Checkout failures by shape 28x28",
      "Copy js detector id DET-JS7K3Y2 293x12",
      " 598x28",
      "Description and config schema 598x34",
      " 582x56",
      " 582x75",
      "Go to line 3, column 17 302x23",
      "View 50x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "View 50x24",
      "Load into editor 114x24",
      "Show 2 more versions 148x24",
      "Delete 61x24",
      "Preview 77x28",
      "Save as draft 109x28",
      "Activate 78x28",
    ],
    blocks: [
      "det-row 598x47",
      "det-field 293x47",
      "det-field 293x47",
      "det-field 598x54",
      "det-field 582x82",
      "det-field 582x100",
      "det-field 598x250",
      "det-label-row 598x24",
      "dpp 340x138",
      "det-trail 340x304",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "det-trail-row 340x62",
      "chip -3px",
      "text -6px",
    ],
  },
  "set-detectors-activate": {
    controls: [
      "Close Activate detector 28x28",
      "Cancel 69x28",
      "Activate detector 136x28",
    ],
    blocks: [
      "dac 534x146",
      "chip -3px",
    ],
  },
  "set-detectors-activated": {
    controls: [
      "Close Activate detector 28x28",
      "Check this project's policy 512x38",
      "Close 62x28",
    ],
    blocks: [
      "dac 534x93",
      "chip -3px",
    ],
  },
  "set-general": {
    controls: [
      "Project 76x33",
      "Global 71x33",
      "General 220x33",
      "Reports 220x33",
      "Filter groups 220x33",
      "Labels and properties 220x33",
      "Defect verification 220x33",
      "Detection policy 220x33",
      "JS detectors 220x33",
      "Requirement sources 220x33",
      "Milestone sources 220x33",
      " 544x28",
      "Export 88x30",
      "Import… 102x30",
    ],
    blocks: [
      "expimp 836x103",
    ],
  },
  "set-import-preview": {
    controls: [
      "Close Import preview 28x28",
      "Cancel 73x30",
      "Apply 2 changes 134x30",
    ],
    blocks: [
      "body 654x284",
      "tr 654x29",
      "tr 654x28",
      "tr 654x33",
      "tr 654x53",
    ],
  },
}

test.describe('lot 5, a mouse', () => {
  test('D1 lot5 1440: no band is drawn and no box differs', async ({ page, clean }) => {
    test.setTimeout(240_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.clock.setFixedTime(PREF_CLOCK)
    for (const view of LOT5_VIEWS.filter((v) => !v.staged)) {
      await view.open(page)
      const read = await page.evaluate(readLot5Boxes)
      if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1: view.name, controls: read.controls, blocks: read.blocks }) + '\n')
      expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
      expect.soft(read.roomed, `${view.name}: room of the floor under a fine pointer`).toEqual([])
      expect.soft({ controls: read.controls, blocks: read.blocks }, `${view.name}: the boxes are the base's`).toEqual(LOT5_BOXES_AT_1440[view.name])
      await page.unrouteAll({ behavior: 'ignoreErrors' })
    }
    clean('D1 lot5 1440')
  })

  test('D1 lot5 820: the changes stay a table, with no band and no room of the floor', async ({ page, clean }) => {
    test.setTimeout(240_000)
    await page.setViewportSize({ width: 820, height: 1180 })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    for (const view of LOT5_VIEWS.filter((v) => !v.staged)) {
      await view.open(page)
      const read = await page.evaluate(readLot5Boxes)
      if (read.heads.length) expect.soft([...new Set(read.heads)], `${view.name}: the head row`).toEqual(['in view'])
      expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
      expect.soft(read.roomed, `${view.name}: room of the floor under a fine pointer`).toEqual([])
      await page.unrouteAll({ behavior: 'ignoreErrors' })
    }
    clean('D1 lot5 820')
  })
})

// ── E: lot 5's evidence pair (under TOR_TF_PAIRS alone) ─────────────────

/** shots alone, at 390 and 820 with touch: a row's verb, a tier and the
 *  export's verb focused. No J1 cell: the screens are the lot's own */
const LOT5_FOCUS_VIEWS: View[] = [
  {
    name: 'set-detectors-focus',
    open: async (p) => {
      await detectorSection(p)
      await focusByKeys(p, p.getByTestId(`detectors-preview-${LOT5_DETECTORS[0]!.id}`), 'inset')
    },
  },
  {
    name: 'set-detectors-new-focus',
    scope: EDITOR,
    open: async (p) => {
      await lot5View('set-detectors-new').open(p)
      await focusByKeys(p, p.getByTestId('detector-editor-tier-project'), 'inset')
    },
  },
  {
    name: 'set-general-focus',
    open: async (p) => {
      await lot5View('set-general').open(p)
      await focusByKeys(p, p.getByTestId('settings-export'), 'outline')
    },
  },
]

/** runs in the page: the import preview's column words and their contrast on
 *  the dialog's own ground */
function readImportRatios(): string[] {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const g = canvas.getContext('2d', { willReadFrequently: true })!
  const light = (layers: string[]): number => {
    g.clearRect(0, 0, 1, 1)
    for (const colour of layers) {
      g.fillStyle = colour
      g.fillRect(0, 0, 1, 1)
    }
    const [r, gr, b] = [...g.getImageData(0, 0, 1, 1).data].slice(0, 3).map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * r! + 0.7152 * gr! + 0.0722 * b!
  }
  const out = new Set<string>()
  for (const td of document.querySelectorAll('[data-testid="import-changes"] td')) {
    const word = getComputedStyle(td, '::before')
    if (word.content === 'none') continue
    const ground: string[] = []
    for (let a: Element | null = td; a; a = a.parentElement) ground.unshift(getComputedStyle(a).backgroundColor)
    const back = light(ground)
    const fore = light([...ground, word.color])
    out.add(`word ${word.content.split(' / ')[0]} ${word.color} ${Math.round(((Math.max(back, fore) + 0.05) / (Math.min(back, fore) + 0.05)) * 100) / 100}`)
  }
  return [...out]
}

/** the import preview with a value of three lines beside the pair's own of two
 *  (lot 5's review, F1): shot at 820 and at 1024 with touch alone, the sizes
 *  at which the changes stay a table and a row grows with its value */
const IMPORT_LONG_VIEW: View = { name: 'set-import-preview-long', scope: '[data-testid="import-preview"]', staged: true, open: (p) => importPreview(p, IMPORT_DIFF_LONG) }

for (const size of PAIRS ? [...EVIDENCE, FLAT_TABLET] : []) {
  test.describe(`lot 5 evidence at ${size.tag}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const theme of ['light', 'dark'] as const) {
      const rings = size.tag === '390' || size.tag === '820' ? LOT5_FOCUS_VIEWS : []
      // Server and Connection hold the export card too: their screens are shot
      const views =
        size.tag === '1024' ? [lot5View('set-import-preview'), IMPORT_LONG_VIEW] : [...LOT5_VIEWS, ...(size.tag === '820' ? [IMPORT_LONG_VIEW] : []), ...rings, prefView('pref-connection'), SETTINGS_VIEWS.find((v) => v.name === 'set-server')!]
      for (const view of views) {
        test(`E @pair detectors-lot5 ${view.name} ${theme} ${size.tag}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await page.clock.setFixedTime(Number(process.env.TOR_TF_CLOCK) || PREF_CLOCK)
          await view.open(page)
          await page.evaluate(() => document.querySelectorAll('.about dd.tor-mono, .nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))
          const table = await keep(page, `${view.name}-${theme}-${size.tag}`)
          const extra = {
            sideways: await lot5Sideways(page),
            ratios: await page.evaluate(readImportRatios),
            heights: await page.evaluate(() =>
              [...document.querySelectorAll('#main .det, #main .expimp, .tor-dlg .body, .tor-dlg .det-form, .tor-dlg .dac')].map((e) => `${[...e.classList][0]} ${Math.round(e.getBoundingClientRect().height)}`),
            ),
            axeNodes: (await new AxeBuilder({ page }).analyze()).violations.flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`)),
          }
          table(await page.evaluate(readControls, { sel: CONTROLS, scope: view.scope ?? null, owed: [], pins: [] }), extra)
        })
      }
    }
  })
}

// ── C9 (openspec fix-touch-rest, R11): the type's editor stands in ────

/** runs in the page: how far the editor's parts stand in from the tinted
 *  ground (its cell), whether its two verbs share a line, and how far the
 *  page reaches past itself */
function readTypeEditor(): { label: number; top: number; right: number; bottom: number; verbsApart: number; over: number } {
  const editor = document.querySelector<HTMLElement>('[data-testid="pt-editor"]')!
  const ground = editor.closest('td')!.getBoundingClientRect()
  const parts = [...editor.querySelectorAll<HTMLElement>('.lbl, .n-select, input, button')].map((e) => e.getBoundingClientRect()).filter((r) => r.width > 0 && r.height > 0)
  const box = (id: string) => editor.querySelector<HTMLElement>(`[data-testid="${id}"]`)!.getBoundingClientRect()
  const n = (v: number) => Math.round(v * 10) / 10
  const main = document.getElementById('main')!
  return {
    label: n(editor.querySelector('.lbl')!.getBoundingClientRect().left - ground.left),
    top: n(Math.min(...parts.map((r) => r.top)) - ground.top),
    right: n(ground.right - Math.max(...parts.map((r) => r.right))),
    bottom: n(ground.bottom - Math.max(...parts.map((r) => r.bottom))),
    verbsApart: n(Math.abs(box('pt-editor-save').top - box('pt-editor-cancel').top)),
    over: Math.max(main.scrollWidth - main.clientWidth, document.documentElement.scrollWidth - document.documentElement.clientWidth),
  }
}

for (const width of [390, 820, 1024, 1180, 1440]) {
  for (const touch of [false, true]) {
    const pointer = touch ? 'touch' : 'mouse'
    test.describe(`the type's editor at ${width}, ${pointer}`, () => {
      test.use({ viewport: { width, height: 1600 }, hasTouch: touch, isMobile: touch })

      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`C9 @pair type-editor ${theme} ${width} ${pointer}`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
          if (touch) await coarse(page)
          await press(page, page.getByTestId('pt-edit-version'), page.getByTestId('pt-editor'))
          const regex = page.getByTestId('pt-editor-regex-on')
          for (const on of [false, true]) {
            const at = `C9 ${width} ${pointer} regex ${on ? 'on' : 'off'}`
            // by its label, as a hand does (under a finger the label's band lies over the box)
            if ((await regex.isChecked()) !== on) await page.getByTestId('pt-editor').locator('label.check').click()
            await expect(regex).toBeChecked({ checked: on })
            await settle(page, 300)
            const read = await page.evaluate(readTypeEditor)
            console.log(`${at}: ${JSON.stringify(read)}`)
            const write = await keep(page, `type-editor-${on ? 'on' : 'off'}-${theme}-${width}-${pointer}`, undefined, page.getByTestId('pt-registry'))
            write([], read)
            expect.soft(read.label, `${at}: "Type" stands 8 px inside the ground`).toBeGreaterThanOrEqual(7.5)
            expect.soft(Math.min(read.top, read.right, read.bottom), `${at}: 8 px on every other side`).toBeGreaterThanOrEqual(7.5)
            expect.soft(read.verbsApart, `${at}: Save type and Cancel share a line`).toBeLessThanOrEqual(0.5)
            expect.soft(read.over, `${at}: no sideways scroll`).toBeLessThanOrEqual(0)
          }
          clean(`C9 ${width} ${pointer}`)
        })
      }
    })
  }
}
