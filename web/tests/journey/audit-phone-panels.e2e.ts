/**
 * THE PHONE PANEL SWEEP (openspec fix-phone-tier-report-and-picker-defects,
 * item 5 / design 5; the design-system mobile panel widths law's standing
 * scenario "The phone sweep holds"; the queued audit-phone-panel-widths).
 *
 * THE LAW: every panel that opens from a trigger on a phone lies wholly
 * inside the viewport at the house's 8px gutter on both sides and widens no
 * page. THE FINDINGS on the tip (measured by the spec lane,
 * phn-spec-logs/cont/item5-audit-panels: 24 surface runs, 124 engine panels):
 * the report head's milestone combobox's panel [72, 422] — 32px past the RIGHT
 * edge, the document widened to 422 (three report surfaces, both themes); the
 * page header's description popover [-12, 378] (the Milestones page): 12px
 * past the LEFT edge, as wide as the viewport. None clipped by the bottom.
 * THE FIXES: both hosts pass the popover engine's `shift-into-view` (the prop
 * is the host's to pass); the description popover's content is first capped to
 * the card grammar at the phone tier (the shift alone moves the overhang to
 * the other edge: emulated [8, 398]).
 *
 * THE CELL: at 390 with touch, in each theme, every VISIBLE trigger carrying
 * `aria-haspopup` on the key surfaces, plus the known test ids the sweep
 * learned (the run switcher, the attach picker's verb, the filter's plus, the
 * description's "?", the milestone trigger), is opened and the engine panel
 * of record (`.tor-pop`: the host's content plus the card's chrome) is read:
 * its box against the gutter, its bottom against the viewport, the document's
 * width against the viewport's. THE SURFACES (design 5's list): the runs list,
 * the Defects registry and a defect's detail, the dashboards landing and a
 * created board, the Milestones, the Settings, the report's Tests, Defects and
 * Attachments tabs, the report detail and its own tabs, the compare page, the
 * Test cases and a case's detail, the styleguide.
 *
 * THE LAWS OF THE SWEEP (the delta's letter): a trigger under an open layer
 * is no trigger of the surface (the report detail's head under its sheet: the
 * sweep's first run skipped `report-menu` there; re-measured, no defect) — a
 * trigger inside an inert set is not opened; a LIVE trigger that opens no
 * panel within the cell's wait FAILS the cell naming it, never a skip (a
 * trigger that opens a sheet or a dialog is no engine panel: logged, not a
 * finding); a panel past an edge fails the cell naming its trigger. Every
 * finding is collected and the cell fails once, naming them all.
 *
 * THE CELL SEEDS ITS OWN WORLD through the public API, idempotent, and hides
 * nothing: a board of the demo project (the template "last-test-runs") and,
 * for the Settings' Filters section, one filter group with saved filters.
 * Both themes by the H1 recipe (ds-defects-floors.e2e.ts). The fetch guard
 * (`clean`) reads at each step.
 */
import { test, expect } from './helpers'
import type { Locator, Page } from '@playwright/test'

// the battery's config records a trace of every action and keeps it on
// failure; the sweep takes ~150 actions a theme over the app's largest pages,
// and a DOM snapshot per action ran the cell at ten times its time (15 minutes
// a theme, measured on the tip). The cell names every finding in its own
// message and keeps the failure screenshot; the trace is the one thing it
// goes without.
test.use({ trace: 'off' })

const PROJECT = 'demo'
const VW = 390
const VH = 844
/** the house gutter, less half a pixel each side (the helpers' own tolerance) */
const GUTTER = 8 - 0.5
/** the triggers the sweep learned by test id (not every host carries aria-haspopup on its verb) */
const KNOWN = ['run-switcher', 'result-defect-links-attach', 'filter-add', 'tor-page-header-desc-more', 'milestone-trigger', 'report-menu']

interface World {
  nightly: string
  failedResult: string
  caseId: string
  defectId: string
  boardId: string
}

async function json<T>(res: Response | { json(): Promise<unknown> }): Promise<T> {
  return (await res.json()) as T
}

/** the sweep's world: ids read through the public API, a board created if the project has none (idempotent) */
async function world(page: Page): Promise<World> {
  const base = `/api/v1/projects/${PROJECT}`
  const runs = (await json<{ data: { id: string; externalRef?: string }[] }>(await page.request.get(`${base}/testruns?limit=50`))).data
  const nightly = runs.find((r) => r.externalRef === 'ci-nightly#1')?.id
  expect(nightly, 'the demo seed\'s ci-nightly#1').toBeTruthy()
  const results = (await json<{ data: { id: string; status: string; caseId?: string }[] }>(await page.request.get(`${base}/testruns/${nightly}/results?limit=100`))).data ?? []
  const failed = results.find((r) => r.status === 'failed' || r.status === 'errored') ?? results[0]
  expect(failed, 'the nightly\'s failed result').toBeTruthy()
  const defects = (await json<{ data: { id: string }[] }>(await page.request.get(`${base}/defects?filter=testrun==${nightly}&state=all&limit=5`))).data ?? []
  const anyDefect = defects[0]?.id ?? ((await json<{ data: { id: string }[] }>(await page.request.get(`${base}/defects?state=all&limit=1`))).data ?? [])[0]?.id ?? ''
  const boards = (await json<{ data: { id: string }[] }>(await page.request.get(`${base}/dashboards`))).data ?? []
  let boardId = boards[0]?.id ?? ''
  if (!boardId) {
    const templates = await json<{ data: { key: string; doc: unknown; name?: string }[] }>(await page.request.get(`${base}/dashboards/templates`))
    const tpl = templates.data.find((t) => t.key === 'last-test-runs')
    expect(tpl, 'the last-test-runs template').toBeTruthy()
    const made = await page.request.post(`${base}/dashboards`, { data: { name: 'Sweep board', doc: tpl!.doc } })
    expect(made.ok(), 'the sweep creates its board').toBe(true)
    const body = (await made.json()) as { data?: { id: string }; id?: string }
    boardId = body.data?.id ?? body.id ?? ''
  }
  expect(boardId, 'a board of the demo project').toBeTruthy()
  return { nightly: nightly!, failedResult: failed!.id, caseId: failed!.caseId ?? '', defectId: anyDefect, boardId }
}

/** ONE SURFACE: where it opens, the tab clicks that expose its stateful hosts, what it is named */
interface Surface {
  name: string
  url: (w: World) => string
  /** tabs to click once the page is up (the detail's own tabs carry their own hosts) */
  tabs?: string[]
}

const report = (w: World) => `/projects/${PROJECT}/testruns/${w.nightly}/report`
const SURFACES: Surface[] = [
  { name: 'runs-list', url: () => `/projects/${PROJECT}/testruns` },
  { name: 'defects-registry', url: () => `/projects/${PROJECT}/defects` },
  { name: 'defect-detail', url: (w) => `/projects/${PROJECT}/defects/${w.defectId}` },
  { name: 'dashboards', url: () => `/projects/${PROJECT}/dashboards` },
  { name: 'board', url: (w) => `/projects/${PROJECT}/dashboards/${w.boardId}` },
  { name: 'milestones', url: () => `/projects/${PROJECT}/milestones` },
  { name: 'settings', url: () => `/projects/${PROJECT}/settings` },
  { name: 'report-tests', url: (w) => `${report(w)}` },
  { name: 'report-defects-tab', url: (w) => `${report(w)}#tab=defects` },
  { name: 'report-attachments-tab', url: (w) => `${report(w)}#tab=attachments` },
  { name: 'report-detail', url: (w) => `${report(w)}#${w.failedResult}`, tabs: ['detail-tab-defects', 'detail-tab-history', 'detail-tab-attachments', 'detail-tab-metadata'] },
  { name: 'compare', url: (w) => `${report(w).replace('/report', '/compare')}` },
  { name: 'testcases', url: () => `/projects/${PROJECT}/testcases` },
  { name: 'case-detail', url: (w) => `/projects/${PROJECT}/testcases/${w.caseId}` },
  // the living styleguide (the router's `/_styleguide`: the bare `/styleguide` is a 404 with no trigger — the spec lane's sweep read that)
  { name: 'styleguide', url: () => `/_styleguide` },
]

/** a panel read: its box against the viewport (found), or the layers a trigger opened instead */
interface PanelBox {
  found: true
  x: number
  right: number
  y: number
  bottom: number
  w: number
  vw: number
  vh: number
  docW: number
  openLayers: number
  dialogs: number
}
interface PanelNone {
  found: false
  openLayers: number
  dialogs: number
}
type PanelRead = PanelBox | PanelNone

/** the panel of record: the LAST visible engine card, with the document's width */
function readPanel(): PanelRead {
  const vis = (el: Element | null): el is HTMLElement => !!el && el.getClientRects().length > 0 && getComputedStyle(el).visibility !== 'hidden'
  const cards = Array.from(document.querySelectorAll<HTMLElement>('.tor-pop')).filter(vis)
  const card = cards[cards.length - 1]
  const openLayers = document.querySelectorAll('[data-tor-layer]').length
  const dialogs = Array.from(document.querySelectorAll('[role="dialog"]')).filter(vis).length
  if (!card) return { found: false, openLayers, dialogs }
  const r = card.getBoundingClientRect()
  const box: PanelBox = {
    found: true,
    x: r.left,
    right: r.right,
    y: r.top,
    bottom: r.bottom,
    w: r.width,
    vw: document.documentElement.clientWidth,
    vh: window.innerHeight,
    docW: document.documentElement.scrollWidth,
    openLayers,
    dialogs,
  }
  return box
}

/** a timestamped line: printed and kept for the record */
const say = (line: string): void => {
  const t = new Date().toTimeString().slice(0, 8)
  console.log(`${t} ${line}`)
}

interface Trigger { key: string; label: string }

/** the surface's live triggers: every visible, un-inerted aria-haspopup, plus the known test ids */
async function triggersOf(page: Page): Promise<Trigger[]> {
  return page.evaluate(
    ([known]) => {
      const vis = (el: Element): boolean => el.getClientRects().length > 0 && getComputedStyle(el).visibility !== 'hidden'
      // live: not under an inert set (the page beneath an open sheet is no trigger of the surface; the sheet's OWN hosts, inside the layer, are)
      const live = (el: Element): boolean => !el.closest('[inert]')
      const out: { key: string; label: string }[] = []
      Array.from(document.querySelectorAll('[aria-haspopup]')).filter((el) => vis(el) && live(el)).forEach((el, i) => {
        const tid = el.getAttribute('data-testid')
        out.push({ key: tid ? `tid:${tid}` : `idx:${i}`, label: `${tid ?? (el.getAttribute('aria-label') || el.textContent || '').trim().slice(0, 36)} [${el.getAttribute('aria-haspopup')}]` })
      })
      for (const tid of known) {
        const el = document.querySelector(`[data-testid="${tid}"]`)
        if (el && vis(el) && live(el) && !out.some((t) => t.key === `tid:${tid}`)) out.push({ key: `tid:${tid}`, label: tid })
      }
      return out
    },
    [KNOWN] as const,
  )
}

/** a bounded step: an await that never resolves is named, never a hang (a first sweep run sat minutes on one surface) */
async function step<T>(what: string, body: () => Promise<T>, ms = 20_000): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined
  const guard = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(`${what}: the step did not settle within ${ms}ms`)), ms)
  })
  try {
    return await Promise.race([body(), guard])
  } finally {
    clearTimeout(timer)
  }
}

/** open one trigger and read its panel: a sheet or a dialog is no engine panel (logged); nothing at all is a dead trigger */
async function openAndRead(page: Page, trigger: Trigger, where: string): Promise<{ panel: PanelRead | null; dead: boolean; sheet: boolean }> {
  let loc: Locator
  if (trigger.key.startsWith('tid:')) loc = page.locator(`[data-testid="${trigger.key.slice(4)}"]`).first()
  else loc = page.locator('[aria-haspopup]').nth(Number(trigger.key.slice(4)))
  await step(`${where}: scroll`, () => loc.scrollIntoViewIfNeeded({ timeout: 5000 }).catch(() => {}))
  // the filter's plus by POINTER (item 3 landed the guard); every other trigger by a click
  await step(`${where}: click ${trigger.label}`, () => loc.click({ timeout: 5000 }))
  let panel = await step(`${where}: read`, () => page.evaluate(readPanel))
  const until = Date.now() + 1500
  while (!panel.found && Date.now() < until) {
    await page.waitForTimeout(100)
    panel = await page.evaluate(readPanel)
  }
  // the panel's box SETTLES (its web font and its rows land a frame or two later: a first read saw the milestone panel 306 wide, its settled 350): two reads 150ms apart that agree
  if (panel.found) {
    let last: PanelBox = panel
    let stable = 0
    for (let i = 0; i < 8 && stable < 1; i++) {
      const again = await page.evaluate(readPanel)
      if (again.found && Math.abs(again.x - last.x) < 0.5 && Math.abs(again.right - last.right) < 0.5) stable += 1
      else stable = 0
      if (again.found) last = again
      panel = again
      await page.waitForTimeout(150)
    }
  }
  const sheet = !panel.found && panel.openLayers + panel.dialogs > 0
  say(`${where}: ${trigger.label} -> ${panel.found ? `PANEL [${panel.x.toFixed(1)}, ${panel.right.toFixed(1)}] w=${panel.w.toFixed(1)} bottom=${panel.bottom.toFixed(1)}/${panel.vh} docW=${panel.docW}/${panel.vw}` : sheet ? 'a sheet or a dialog (no engine panel)' : 'NOTHING opened'}`)
  return { panel, dead: !panel.found && !sheet, sheet }
}

async function closeAll(page: Page, where: string): Promise<void> {
  for (let i = 0; i < 3; i++) {
    await step(`${where}: escape`, () => page.keyboard.press('Escape').catch(() => {}), 8000)
    await page.waitForTimeout(250)
    const open = await step(`${where}: count after escape`, async () => (await page.locator('.tor-pop').count()) + (await page.locator('[data-tor-layer]').count()))
    if (open === 0) return
  }
}

/** one panel's verdict against the law: past an edge, clipped by the bottom, widening the page — named by the surface, the theme and the trigger */
function judge(panel: PanelBox, at: string, failures: string[]): void {
  if (panel.x < GUTTER) failures.push(`${at} past the LEFT edge`)
  if (panel.right > panel.vw - GUTTER) failures.push(`${at} past the RIGHT edge of ${panel.vw}`)
  if (panel.bottom > panel.vh + 0.5) failures.push(`${at} clipped by the bottom (${panel.bottom.toFixed(1)} > ${panel.vh})`)
  if (panel.docW > panel.vw) failures.push(`${at} widened the page (${panel.docW} > ${panel.vw})`)
}

/** ONE surface's sweep (its own function: a step's failure names the surface, and the sweep goes on to the next) */
async function sweepSurface(page: Page, surface: Surface, w: World, theme: 'light' | 'dark', failures: string[]): Promise<void> {
  if (surface.name === 'case-detail' && !w.caseId) { say(`${surface.name}: no case id on the failed result: skipped by data`); return }
  if (surface.name === 'defect-detail' && !w.defectId) { say(`${surface.name}: no defect in the registry: skipped by data`); return }
  const S = `${surface.name} ${theme}`
  say(`${S}: goto`)
  await step(`${S}: goto`, () => page.goto(surface.url(w)))
  // the surface is up when its shell is (a page that opens with a sheet at the phone tier — the defect detail, the report detail — hides the nav under it: the layer is the readiness there)
  await step(`${S}: ready`, () => page.locator('nav.sidenav:visible, [data-testid="bottom-bar"]:visible, [data-tor-layer], main:visible').first().waitFor({ state: 'visible', timeout: 15000 }))
  await page.waitForTimeout(1200)
  for (const tab of surface.tabs ?? []) {
    const t = page.locator(`[data-testid="${tab}"]`)
    if (await t.count() && await t.first().isVisible().catch(() => false)) {
      say(`${S}: tab ${tab}`)
      await step(`${S}: tab ${tab}`, () => t.first().click({ timeout: 5000 }).catch(() => {}))
      await page.waitForTimeout(700)
    }
  }
  await step(`${S}: theme`, () => expect(page.locator('html')).toHaveAttribute('data-theme', theme))
  const open = async (trigger: Trigger, where: string): Promise<void> => {
    const { panel, dead } = await openAndRead(page, trigger, where)
    if (dead) failures.push(`${where}: ${trigger.label} opened NO panel`)
    else if (panel?.found) judge(panel, `${where}: ${trigger.label} [${panel.x.toFixed(1)}, ${panel.right.toFixed(1)}]`, failures)
    await closeAll(page, where)
  }
  // the base state's triggers
  let triggers = await step(`${S}: triggers`, () => triggersOf(page))
  say(`--- ${S}: ${triggers.length} trigger(s): ${triggers.map((t) => t.label).join(' | ')}`)
  for (const trigger of triggers) await open(trigger, S)
  // the detail's own tabs expose their stateful hosts once a tab is clicked: a second pass over the surface
  for (const tab of surface.tabs ?? []) {
    const t = page.locator(`[data-testid="${tab}"]`)
    if (!(await t.count()) || !(await t.first().isVisible().catch(() => false))) continue
    await step(`${S}: tab ${tab} again`, () => t.first().click({ timeout: 5000 }).catch(() => {}))
    await page.waitForTimeout(700)
    const more = (await triggersOf(page)).filter((tr) => !triggers.some((seen) => seen.key === tr.key))
    for (const trigger of more) {
      triggers = [...triggers, trigger]
      await open(trigger, `${surface.name}/${tab} ${theme}`)
    }
  }
}

for (const theme of ['light', 'dark'] as const) {
  test(`the phone sweep holds at 390 touch, ${theme}: every panel inside at the gutter, the page no wider, none clipped, no dead trigger`, async ({ browser, clean }) => {
    test.setTimeout(900_000)
    const ctx = await browser.newContext({ viewport: { width: VW, height: VH }, hasTouch: true, isMobile: true, reducedMotion: 'reduce', colorScheme: theme })
    // the theme by the H1 recipe: the stored mode, written from a page of the origin
    await ctx.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode */ } }, theme)
    const page = await ctx.newPage()
    const failures: string[] = []
    try {
      const w = await step('the sweep\'s world', () => world(page))
      clean('the sweep\'s world')
      for (const surface of SURFACES) {
        await sweepSurface(page, surface, w, theme, failures).catch((e: Error) => {
          failures.push(`${surface.name} ${theme}: ${String(e.message).slice(0, 160)}`)
          say(`!!! ${surface.name} ${theme}: ${String(e.message).slice(0, 160)}`)
        })
        clean(`${surface.name} ${theme}`)
      }
      expect(failures, 'the phone sweep\'s findings').toEqual([])
    } finally {
      await ctx.close()
    }
  })
}
