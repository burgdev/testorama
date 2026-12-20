/**
 * The error copy by failure kind (openspec fix-alpha3-key-and-error-contract,
 * P10; extended by fix-error-copy-by-kind-everywhere, P9): the error states in a
 * real browser read their failure BY KIND — "server error (500)" in the title
 * under the host's `what`, the correlation id WHOLE between the title and the
 * hint (its `title` the same string), the hint says to quote it, and no API key
 * hint renders (the user's item 7).
 *
 * THE PROJECTS LIST (the landed cell): the one request both routes make for the
 * list, `/api/v1/projects`, is routed to a 500 carrying the three writers'
 * shared sentence with a FIXED id, on BOTH routes that render it — the overview
 * (`/projects`) and the space landing (`/spaces/general`, a space with members)
 * — at 390 and 1440, light and dark.
 *
 * THE EIGHT VIEW FAMILIES (fix-error-copy-by-kind-everywhere, design §7): one
 * cell per family, each reading EVERY state the family hosts under its own
 * `what`, the family's own request staged to the same 500:
 *   F1 Test runs (`TestRunsView`), F2 Test cases (`CasesView`),
 *   F3 Defects — (a) the registry (`DefectsView`), (b) the custom patterns
 *      section, the disclosure opened (`CustomPatternsSection`'s list), (c) the
 *      plugin switches, the rules list answered with one plugin-origin row and
 *      the opt-in read staged (its second state),
 *   F4 Milestones — (a) the list tab (`MilestonesView`), (b) the Unassigned tab
 *      (`UnassignedRunsLane`),
 *   F5 Storage (`StorageView`), F6 Settings — (a) the detection policy
 *      (`DetectionPolicyForm`), (b) the detectors registry (`DetectorsSection`),
 *   F7 the report's Defects tab (`ResultDefectLinks`), F8 the metric history
 *      panel (`MetricHistoryPanel`).
 * The legs of a family share a viewport cell; every leg retires its staged
 * entries after its read.
 *
 * THE LOGIN DOOR (the jit change's deferred sentence): `/login?local=1&sso=err&reason=no-account`
 * with the three auth probes staged (the journey server is auth=none; the
 * refusal rides the redirect's query, so no IdP is needed) reads "No Testorama
 * account is available for your single sign-on identity. Ask an admin." under
 * the single sign-on door.
 *
 * THE GUARD: the staged 500 (and the login door's staged 401s) are failures by
 * the guard's law (>= 400), so each leg retires the guard's list after its read
 * (the fetchGuard controls' pattern): the battery's zero-failures law holds for
 * the rest of the page's life.
 *
 * THE EVIDENCE (A18, design §7): the screenshots are the pin's by-product (the
 * review's pair is the lane's capture script on both builds). Mutants (M1 to
 * M3): the kind test inverted reds every cell on the title (an inverted test
 * maps 500 to the client kind: the opaque sentence becomes the title, no id
 * line); the hint restored on 5xx reds every cell on the hint; a host
 * flattening its message reds its family's id read.
 */
import type { Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'

const ID = '4895250ed57b'
const SENTENCE = `internal error; quote correlation id ${ID} when reporting this`
const PROJECT = 'demo'
/** the error state (TorErrorState's alert) */
const ALERT = '[role="alert"]'
/** the three writers' shared sentence as a 500 answer */
const THE_500 = {
  status: 500,
  contentType: 'application/json',
  body: JSON.stringify({ status: 500, error: 'internal', message: SENTENCE }),
}
const p = (path: string) => `/api/v1/projects/${PROJECT}${path}`

/** one error state of a family: its what, the request staged to the 500, the steps to it */
interface Leg {
  name: string
  what: string
  /** the requests routed to the 500 */
  on: (url: URL) => boolean
  /** the steps from the page to the state (a tab, a disclosure, a pick) */
  reach?: (page: Page) => Promise<void>
  /** the state's alert; the page's first alert by default */
  alert?: string
  /** reads answered with a fixture instead of the server (the plugin-origin row
   *  and its idle backfill status) */
  fixtures?: Array<{ on: (url: URL) => boolean; body: unknown }>
}

interface Family {
  name: string
  /** the page (ids resolved against the seeded server) */
  path: (page: Page) => Promise<string>
  legs: Leg[]
  /** the shell's readiness wait before the first leg; `appReady` by default (the report
   *  at 390 shows neither the rail nor the bottom bar: its own tablist is the wait) */
  ready?: (page: Page) => Promise<void>
}

/** a plugin's proposal as the rules list answers it (the switches' block renders over plugin rows) */
const PLUGIN_ROW = {
  id: 'cpt_01JOURNEY0000000000000000',
  projectId: PROJECT,
  messageRe: '^timeout in step 1$',
  traceRe: 'at step-1',
  targetDefectId: '',
  targetTitle: '',
  targetState: '',
  priority: 0,
  mode: 'supplement',
  autoMerge: false,
  standalone: true,
  matchCount: 0,
  createdBy: 'testorama.journey.rules',
  createdAt: 1_700_000_000_000,
  updatedAt: 1_700_000_000_000,
  active: false,
  lifecycle: 'proposed',
  proposedBy: 'testorama.journey.rules',
  ruleKey: 'journey.rules/timeout-step-1',
  contentHash: 'journey',
}
const BACKFILL_IDLE = { data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } }

/** the first test run of the seeded project with a failed result, and that result's id */
async function failedResult(page: Page): Promise<{ run: string; result: string }> {
  const runs = ((await (await page.request.get(`${p('/testruns')}?limit=5&order=created:desc`)).json()) as { data?: Array<{ id: string }> }).data ?? []
  for (const run of runs) {
    const results = (
      (await (await page.request.get(`${p(`/testruns/${run.id}/results`)}?limit=50`)).json()) as { data?: Array<{ id: string; status: string }> }
    ).data ?? []
    const failed = results.find((r) => r.status === 'failed')
    if (failed) return { run: run.id, result: failed.id }
  }
  throw new Error('the seeded project holds no failed result for the report Defects tab')
}

const exact =
  (path: string) =>
  (url: URL): boolean =>
    url.pathname === path

const FAMILIES: Family[] = [
  {
    name: 'testruns',
    path: async () => `/projects/${PROJECT}/testruns`,
    legs: [{ name: 'testruns', what: 'Test runs unavailable', on: exact(p('/testruns')) }],
  },
  {
    name: 'testcases',
    path: async () => `/projects/${PROJECT}/testcases`,
    legs: [{ name: 'testcases', what: 'Test cases unavailable', on: exact(p('/testcases')) }],
  },
  {
    name: 'defects',
    path: async () => `/projects/${PROJECT}/defects`,
    legs: [
      { name: 'defects', what: 'Defects unavailable', on: (url) => url.pathname === p('/triage/queue') },
      {
        name: 'custom-patterns',
        what: 'Custom patterns unavailable',
        on: exact(p('/custom-patterns')),
        reach: async (page) => {
          await page.getByTestId('custom-patterns-toggle').click()
        },
      },
      {
        name: 'plugin-switches',
        what: 'Plugin switches unavailable',
        on: exact(p('/custom-patterns/plugin-opt-ins')),
        reach: async (page) => {
          await page.getByTestId('custom-patterns-toggle').click()
        },
        fixtures: [
          { on: exact(p('/custom-patterns')), body: { data: [PLUGIN_ROW] } },
          { on: exact(p(`/custom-patterns/${PLUGIN_ROW.id}/backfill`)), body: BACKFILL_IDLE },
        ],
      },
    ],
  },
  {
    name: 'milestones',
    path: async () => `/projects/${PROJECT}/milestones`,
    legs: [
      { name: 'milestones', what: 'Milestones unavailable', on: (url) => url.pathname === p('/milestones') },
      {
        name: 'unassigned',
        what: 'Unassigned runs unavailable',
        on: (url) => url.pathname === p('/testruns') && url.searchParams.get('filter') === 'milestone=isnull=true',
        reach: async (page) => {
          await page.getByTestId('milestones-tab-unassigned').click()
        },
      },
    ],
  },
  {
    name: 'storage',
    path: async () => '/storage',
    legs: [{ name: 'storage', what: 'Storage analytics unavailable', on: exact('/api/v1/admin/usage') }],
  },
  {
    name: 'settings',
    path: async () => `/settings?scope=project&project=${PROJECT}&section=detection-policy`,
    legs: [
      { name: 'detection-policy', what: 'Detection policy unavailable', on: exact(p('/detection-policy')) },
      {
        name: 'detectors',
        what: 'Detectors unavailable',
        on: exact(p('/detectors')),
        reach: async (page) => {
          await page.goto(`/settings?scope=project&project=${PROJECT}&section=detectors`)
          await appReady(page)
        },
      },
    ],
  },
  {
    name: 'report-defects-tab',
    path: async (page) => {
      const { run, result } = await failedResult(page)
      return `/projects/${PROJECT}/testruns/${run}/report#${result}&tab=defects`
    },
    ready: async (page) => {
      await page.getByRole('tablist', { name: 'Test detail sections' }).waitFor({ state: 'visible', timeout: 20000 })
    },
    legs: [
      {
        name: 'defect-links',
        what: 'Defect links unavailable',
        on: (url) => /\/results\/[^/]+\/defects$/.test(url.pathname),
        // the hash opens the RESULT with the run's Defects tab; the links are the
        // TEST detail's own Defects tab, one click further
        reach: async (page) => {
          await page.getByRole('tablist', { name: 'Test detail sections' }).getByRole('tab', { name: /^Defects/ }).click()
        },
        alert: '[data-testid="result-defects-tab"] [role="alert"]',
      },
    ],
  },
  {
    name: 'metric-history',
    path: async (page) => {
      const cases = ((await (await page.request.get(`${p('/testcases')}?limit=1`)).json()) as { data?: Array<{ id: string }> }).data ?? []
      if (!cases[0]) throw new Error('the seeded project holds no test case for the metrics route')
      return `/projects/${PROJECT}/testcases/${cases[0].id}/metrics`
    },
    legs: [{ name: 'metrics', what: 'Metrics unavailable', on: exact(p('/metrics')), alert: '[data-testid="metric-history-panel"] [role="alert"]' }],
  },
]

/** stage the 500 (and a leg's fixture) on the page */
async function stage(page: Page, leg: Leg): Promise<void> {
  await page.route(
    (url) => leg.on(url),
    (route) => route.fulfill(THE_500),
  )
  for (const fixture of leg.fixtures ?? []) {
    const body = JSON.stringify(fixture.body)
    await page.route(
      (url) => fixture.on(url),
      (route) => route.fulfill({ status: 200, contentType: 'application/json', body }),
    )
  }
}

async function unstage(page: Page): Promise<void> {
  await page.unrouteAll({ behavior: 'ignoreErrors' })
}

/** the whole copy, read by kind: the title, the id whole, the hint, no key hint, the verb */
async function readTheState(where: string, what: string, alert: import('@playwright/test').Locator): Promise<void> {
  await expect(alert, `${where}: the error state`).toBeVisible()
  await expect(alert.locator('.state-title'), `${where}: the title`).toHaveText(`${what}: server error (500)`)
  const id = alert.locator('code.state-id')
  await expect(id, `${where}: the id line, whole as sent`).toHaveText(ID)
  await expect(id, `${where}: the full id in the title`).toHaveAttribute('title', ID)
  await expect(alert.locator('.state-ref'), `${where}: the label`).toContainText('Correlation id')
  await expect(alert.locator('.state-hint'), `${where}: the hint`).toHaveText('Quote the correlation id when reporting this.')
  await expect(alert, `${where}: no API key hint`).not.toContainText('API key')
  await expect(alert, `${where}: the opaque sentence is not echoed`).not.toContainText('internal error;')
  await expect(alert.getByRole('button', { name: 'Retry' }), `${where}: the retry verb`).toBeVisible()
}

/** retire the guard's list of a leg's staged entries; nothing else may have failed */
function retire(fetchFailures: string[], where: string, on: (url: URL) => boolean, status: RegExp = /^500 /): void {
  const matches = (entry: string) => {
    const m = /^\d{3} [A-Z]+ (\S+)$/.exec(entry)
    return m ? on(new URL(m[1]!)) : false
  }
  const staged = fetchFailures.filter(matches)
  const other = fetchFailures.filter((f) => !matches(f))
  expect(other, `${where}: nothing else failed`).toEqual([])
  fetchFailures.length = 0
  expect(staged.length, `${where}: the guard recorded the staged failures`).toBeGreaterThan(0)
  for (const entry of staged) expect(entry, `${where}: the record names the staged status`).toMatch(status)
}

// ── the projects list (the landed cell) ───────────────────────────────────────

/** the list answers 500 with the shared sentence: exact, on the one request both routes make */
async function stageThe500(page: Page): Promise<void> {
  await page.route(
    (url) => url.pathname === '/api/v1/projects',
    (route) => route.fulfill(THE_500),
  )
}

async function readTheProjectsList(page: Page, where: string): Promise<void> {
  await readTheState(where, 'Projects unavailable', page.locator(ALERT).first())
}

const ROUTES: { name: string; path: string }[] = [
  { name: 'projects', path: '/projects' },
  { name: 'space', path: '/spaces/general' },
]

const CELLS: { name: string; theme: 'light' | 'dark'; touch: boolean; w: number; h: number }[] = [
  { name: '1440 light', theme: 'light', touch: false, w: 1440, h: 900 },
  { name: '1440 dark', theme: 'dark', touch: false, w: 1440, h: 900 },
  { name: '390 touch light', theme: 'light', touch: true, w: 390, h: 844 },
  { name: '390 touch dark', theme: 'dark', touch: true, w: 390, h: 844 },
]

// ── the login door ────────────────────────────────────────────────────────────

const NO_ACCOUNT = 'No Testorama account is available for your single sign-on identity. Ask an admin.'
/** the three auth probes `auth.spec.ts`'s mockPlane stages, in a browser: the journey server is auth=none.
 *  THE SHELL's 401 HANDLER IS LIVE for these cells (fix-login-door-next-lost removed the mute it
 *  used to carry — a capture-phase listener that stopped the `tor:unauthorized` event before
 *  App.vue's): the staged 401 reaches the handler before the shell's first navigation settles,
 *  and the handler reads the address the browser was given — the login door's own — so it never
 *  bounces: this address keeps its `?sso=err&reason=`, and the door is never sent through the
 *  login guard's front-door pass-through (which, with the staged `configured: true` against an
 *  auth=none server, loaded `/login` again without the hatch: the loop the mute used to dodge,
 *  and the product's own loss of the door's address). The sentence under test is the view's own. */
async function stageTheLoginDoor(page: Page): Promise<void> {
  const refused = (message: string) => ({ status: 401, contentType: 'application/json', body: JSON.stringify({ status: 401, error: 'unauthorized', message }) })
  await page.route((url) => url.pathname === '/api/v1/me', (route) => route.fulfill(refused('login required')))
  await page.route((url) => url.pathname === '/api/v1/auth/sessions', (route) => route.fulfill(refused('unauthorized')))
  await page.route(
    (url) => url.pathname === '/api/v1/auth/oidc/status',
    (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ configured: true, issuer: 'https://sso.example.com' }) }),
  )
}

const onLoginProbes = (url: URL) => url.pathname === '/api/v1/me' || url.pathname === '/api/v1/auth/sessions'

async function readTheLoginDoor(page: Page, where: string): Promise<void> {
  const line = page.getByTestId('login-sso-error')
  await expect(line, `${where}: the single sign-on error`).toBeVisible()
  await expect(line, `${where}: the no-account sentence`).toHaveText(NO_ACCOUNT)
  await expect(line, `${where}: never the old text`).not.toContainText('Ask an admin to create one')
  await expect(page.getByTestId('login-oidc-button'), `${where}: the single sign-on door`).toBeVisible()
}

for (const c of CELLS) {
  test.describe(c.name, () => {
    test.use({ viewport: { width: c.w, height: c.h }, hasTouch: c.touch, isMobile: c.touch, colorScheme: c.theme, reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), c.theme)
    })

    for (const r of ROUTES) {
      test(`the error copy by kind on ${r.path} (${c.name})`, async ({ page, fetchFailures }) => {
        await stageThe500(page)
        await page.goto(r.path)
        await appReady(page)
        await readTheProjectsList(page, r.path)
        await page.screenshot({ path: test.info().outputPath(`error-copy-${r.name}-${c.theme}-${c.w}.png`), fullPage: true })
        // this page's 500 was staged on purpose: the guard recorded it, and
        // only it; retire the list so the battery's zero-failures law holds
        // for the rest of the page's life (the fetchGuard controls' pattern)
        const staged = fetchFailures.filter((f) => f.includes('/api/v1/projects'))
        expect(staged.length, `${r.path}: the guard recorded the staged 500`).toBeGreaterThan(0)
        for (const entry of staged) expect(entry, `${r.path}: the record names the 500`).toMatch(/^500 GET .*\/api\/v1\/projects$/)
        expect(fetchFailures.filter((f) => !f.includes('/api/v1/projects')), `${r.path}: nothing else failed`).toEqual([])
        fetchFailures.length = 0
      })
    }

    for (const family of FAMILIES) {
      test(`the error copy by kind: the ${family.name} family (${c.name})`, async ({ page, fetchFailures }) => {
        const path = await family.path(page)
        for (const leg of family.legs) {
          await stage(page, leg)
          await page.goto(path)
          await (family.ready ?? appReady)(page)
          await leg.reach?.(page)
          const alert = leg.alert ? page.locator(leg.alert).first() : page.locator(ALERT).first()
          await readTheState(`${family.name}/${leg.name}`, leg.what, alert)
          await page.screenshot({ path: test.info().outputPath(`error-copy-${leg.name}-${c.theme}-${c.w}.png`), fullPage: true })
          // this leg's 500s were staged on purpose: retire them (and only them)
          retire(fetchFailures, `${family.name}/${leg.name}`, leg.on)
          await unstage(page)
        }
      })
    }

    test(`the login door's no-account sentence (${c.name})`, async ({ page, fetchFailures }) => {
      await stageTheLoginDoor(page)
      // the login door is a bare route (no nav): appReady has nothing to wait for here
      await page.goto('/login?local=1&sso=err&reason=no-account')
      await readTheLoginDoor(page, 'login')
      await page.screenshot({ path: test.info().outputPath(`login-no-account-${c.theme}-${c.w}.png`), fullPage: true })
      // the two staged 401s (the probes) are the only failures this page made
      retire(fetchFailures, 'login', onLoginProbes, /^401 /)
    })
  })
}
