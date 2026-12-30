/**
 * Journey helpers (openspec add-test-strategy, layer 1).
 *
 * THE assertion of the battery: zero failed fetches on every page. A
 * page can render from cache/optimistic state while its API calls die
 * (auth, 500s, wrong paths) — the user sees a lying page. Every journey
 * therefore walks with a fetch guard attached from page creation and
 * asserts `clean` at each step that matters.
 *
 * Failed = HTTP >= 400 on any fetch the page made (XHR/fetch/document),
 * EXCEPT the designed probes below, OR a request that failed for a
 * network reason. A CANCELLED request (`net::ERR_ABORTED`) is not a
 * failure — the law by failure kind, `isDesignedAbort` below. Redirects
 * and long-lived SSE streams are fine (200 + streaming).
 */
import { test as base, expect, type Locator, type Page } from '@playwright/test'

export type FetchAssert = (where: string) => void

/**
 * Designed non-2xx answers — the product's own contract, not failures:
 * - GET /api/v1/auth/sessions → 503 login-unavailable: the login door
 *   probes whether login is active; on an auth=none server this IS the
 *   answer (openapi: "login is not active in auth mode none" with
 *   guidance). The LoginView renders its honest notice off it.
 */
const DESIGNED_PROBES: Array<{ method: string; url: RegExp; status: number }> = [
  { method: 'GET', url: /\/api\/v1\/auth\/sessions$/, status: 503 },
]

function isDesignedProbe(method: string, url: string, status: number): boolean {
  return DESIGNED_PROBES.some(
    (p) => p.method === method && p.url.test(url) && p.status === status,
  )
}

/** A CANCELLED request is not a failed fetch — the law by failure KIND.
 *  `net::ERR_ABORTED` is, by Chromium's construction, a client-side
 *  cancellation: the navigation's cancel of what was still in flight, an
 *  `AbortController`, a teardown — any method, any URL. It is not a server
 *  or network failure: those arrive as a status through `response` (a 5xx)
 *  or under their own text (`net::ERR_CONNECTION_REFUSED`, `net::ERR_FAILED`,
 *  …) and count. The harness fact (fix-deps-npm-web-2026-12-16, the probes
 *  `nav-abort-probe-*.txt` under the lane's logs): under Chromium 1248
 *  (Playwright 1.64) a navigation's cancels never reached requestfailed — 0
 *  on the probe's goto — so the guard's effective law was always this one,
 *  kept then by exempting the one URL the old harness did report (the live
 *  events stream's own close); Chromium 160 (Playwright 1.66) reports them —
 *  5 on the same goto — so the law is stated by kind instead of by URL.
 *  `fetchGuard.e2e.ts` pins the teeth: a refused and a failed request red. */
export function isDesignedAbort(errorText: string): boolean {
  return errorText === 'net::ERR_ABORTED'
}

/** The fetch guard's collector: the three listeners and the two
 *  exemptions, ONE law for every cell — the shared `clean` fixture and
 *  the cells that open their own context (a mobile viewport) alike.
 *  Returns the live list the listeners push to. */
export function collectFetchFailures(page: Page): string[] {
  const failures: string[] = []
  page.on('response', (r) => {
    if (r.status() >= 400 && !isDesignedProbe(r.request().method(), r.url(), r.status())) {
      failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
    }
  })
  // network-failed fetches and page errors count too — a zero-failed-
  // fetches guard that ignores them is half a guard (a cancellation does
  // not count: isDesignedAbort above)
  page.on('requestfailed', (r) => {
    if (isDesignedAbort(r.failure()?.errorText ?? '')) return
    failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`)
  })
  page.on('pageerror', (e) => {
    failures.push(`PAGEERROR ${String(e).slice(0, 200)}`)
  })
  return failures
}

/** the journey test: a Playwright test with the fetch guard wired in —
 *  `fetchFailures` is the guard's live list (a negative-control cell
 *  stages a real failure and reads it by name), `clean` asserts it empty */
export const test = base.extend<{ fetchFailures: string[]; clean: FetchAssert }>({
  fetchFailures: [
    async ({ page }, use) => {
      await use(collectFetchFailures(page))
    },
    { auto: true },
  ],
  clean: [
    async ({ fetchFailures }, use) => {
      await use((where) => {
        expect(fetchFailures, `${where}: zero failed fetches (no >=400, no network failures, no page errors)`).toEqual([])
      })
    },
    { auto: true },
  ],
})

export { expect }

/** waits for the filter bar to rest, before a list's letter (j, k, x) that
 *  follows the bar's focus, by a Tab walk or a blur. The wait is the journey's
 *  own discipline (journey-battery, "A letter after a Tab walk waits for the
 *  letters to be live"): the bar at rest is a stable fact, its overlay, its +N
 *  and its class settling together after TorFilter's 160ms collapse grace. The
 *  product does not need it: the letters are live the moment the focus leaves
 *  the bar (web-ui-defects, fix-registry-key-race) */
export const filterAtRest = (page: Page) =>
  expect(page.getByTestId('tor-filter-bar'), 'the filter bar rests: its overlay, +N and class have settled').not.toHaveClass(/\bediting\b/)

/** wait for the SPA to be alive: the nav rendered (app boot done) —
 *  the sidenav at narrow/wide, the bottom tab bar at compact (Block 0
 *  R2, owner decision D1: at ≤640 the rail unmounts from view and the
 *  bar IS the primary nav; appReady must not assert the wide posture
 *  on a phone viewport). It waits for the app SHELL — App.vue's own nav,
 *  outside <router-view> — and NOT for the routed view: the shell shows
 *  while a resolver's redirect is still pending (the flat project URLs'
 *  page reads "Opening…"), so a navigation issued right after appReady
 *  can land inside that window (fix-report-deeplink-selection-race).
 *  On a phone a full-screen detail hides the bar (App.vue,
 *  html.tor-detail-open): a deep link to one SETTLES with no nav, and the
 *  shell standing under that class is its ready state. Waiting for the bar
 *  there caught only the moment before the view's code arrived, which the
 *  early request made shorter than the page's load. */
export async function appReady(page: Page): Promise<void> {
  await expect(page.locator('nav.sidenav:visible, [data-testid="bottom-bar"]:visible, html.tor-detail-open .shell').first()).toBeVisible()
}

/**
 * Enter a project by URL and land on its landing section: THE WAY A
 * JOURNEY STATES ITS WORLD when it assumes a project (openspec
 * add-test-strategy design 7.2, the shared-state class; settled by
 * task 5.1's isolated run).
 *
 * Why the global overview cannot be that world: on `/projects` the
 * rail's section links open the shell's ONE project (`App.vue`,
 * `useShellProject` in `lib/shellProject.ts`: the route's :project,
 * else Settings' `?project=`, else the device's last project, else
 * `projects.items[0]`), and the server lists ungrouped projects by id
 * (`internal/query/service.go`, `Projects`: `ORDER BY ... p.id`). A
 * dedicated fixture project whose id sorts before `demo`
 * (`audit-cells`' audit-pills) therefore takes every rail link of every
 * later journey, with NO preference involved: the auth=none server keeps
 * no server prefs (`GET /api/v1/me/prefs` answers `200 {"data":[]}`)
 * and each journey runs in a fresh context (an empty device bucket).
 *
 * So a journey that means `demo` enters it by URL first; from inside the
 * project the rail's links open the CURRENT project. Lands on the
 * landing section (Dashboards), never Test runs, so a journey's click on
 * the Test runs item is a real navigation.
 */
export async function enterProject(page: Page, id: string): Promise<void> {
  await page.goto(`/projects/${id}/dashboards`)
  await appReady(page)
  await expect(page, `entered project ${id}`).toHaveURL((u) => u.pathname.includes(`/projects/${id}/`))
}

/** A testrun as the runs listing carries it — the fields the anchor
 *  choice reads. */
export interface AnchorRun {
  id: string
  title?: string
}

/** THE NAMED ERROR of `firstRunWithResults`: no listed run served the
 *  need it was given (and no stated precondition was offered). `tried`
 *  carries the walk's order. */
export class NoRunWithResultsError extends Error {
  constructor(readonly tried: readonly string[]) {
    super(
      `none of the ${tried.length} listed testruns has a usable result (tried, the preferred first and each group in listing order: ${tried.join('; ') || 'none listed'})`,
    )
    this.name = 'NoRunWithResultsError'
  }
}

/** What a result must BE for the cells that read it, and the road taken
 *  when no listed run offers one. */
export interface AnchorNeed<T extends AnchorRun, R> {
  /** whether `result` of `run` serves the cells' need; absent, any result
   *  does. Read once per result, in listing order, until the first that
   *  serves. */
  serves?: (run: T, result: R) => boolean | Promise<boolean>
  /** THE STATED PRECONDITION (the journey-battery law: "state the world
   *  it needs in its own setup … and set it"): called when NO listed run
   *  serves the need — the setup makes the world it needs itself and
   *  answers the anchor. Absent, the walk throws instead. */
  state?: () => Promise<{ run: T; results: readonly R[]; result: R }>
}

/** THE ANCHOR CHOICE of a setup that needs a testrun WITH results
 *  (openspec fix-micro-2026-12-15-c): choose by what the cells NEED,
 *  never by position. The runs listing is newest-first over the SHARED
 *  scratch server, and a long serial battery fills its window with the
 *  runs earlier journeys made — the seeded "nightly" lanes leave it,
 *  and the newest run is whatever the last journey left, often one that
 *  never received a result. The setup of `product-follow-ups-batch-3.e2e.ts`
 *  read position 0 whenever no "nightly" title was in its window and
 *  failed on 0 results (the push CI of main `8d772194`: 1 failed, 6 did
 *  not run; alone and in a short run the "nightly" preference hid it).
 *
 *  The choice: the runs `prefer` names first, then the rest, each group
 *  in listing order (the preference never reorders inside a group and
 *  never reaches past the window it is given); within a run its results
 *  in listing order; the first result that serves `need.serves` wins
 *  ("has results" when the need names nothing more), returned with its
 *  run, that result and the results it was read by (`listResults` runs
 *  once per run whatever the walk asks). No run serving: `need.state`
 *  when the setup states its own precondition, else
 *  `NoRunWithResultsError` — never a silent empty pick.
 *
 *  Mutant (the change's M2): a return of the first run regardless of its
 *  results reds `tests/journeyAnchorRun.spec.ts` and, with the newest
 *  run empty, the journey's setup. Mutant (M4): the acceptance back to
 *  "has results" reds the spec's need cells and the journey's compare
 *  cell where the newest runs hold first attempts only. */
export async function firstRunWithResults<T extends AnchorRun, R>(
  runs: readonly T[],
  listResults: (run: T) => Promise<readonly R[]>,
  prefer: (run: T) => boolean = (run) => /nightly/i.test(run.title ?? ''),
  need: AnchorNeed<T, R> = {},
): Promise<{ run: T; results: readonly R[]; result: R }> {
  const cache = new Map<string, readonly R[]>()
  const resultsOf = async (run: T): Promise<readonly R[]> => {
    let results = cache.get(run.id)
    if (results === undefined) {
      results = await listResults(run)
      cache.set(run.id, results)
    }
    return results
  }
  const tried: string[] = []
  for (const run of [...runs.filter(prefer), ...runs.filter((r) => !prefer(r))]) {
    const results = await resultsOf(run)
    for (const result of results) {
      if (!need.serves || (await need.serves(run, result))) return { run, results, result }
    }
    tried.push(run.title ?? run.id)
  }
  if (need.state) return need.state()
  throw new NoRunWithResultsError(tried)
}

/**
 * Open a result in the report tree: expand until the leaf name is
 * clickable, then click it. Tree rows are [data-testid^="tree-node-"] —
 * the leaf testid is the node NAME, so behavior-based lookup by text is
 * the stable contract (names are seeded data; testid attribute values
 * change with grouping).
 */
export async function selectResultByName(page: Page, name: string): Promise<void> {
  const leaf = page.locator(`[data-testid="tree-node-${name}"]`).first()
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
}

/**
 * Expand a tree group WITHOUT collapsing it: the tree may already be
 * expanded (initial expansion opens the first failure / level 1), so a
 * blind click toggles it shut. Branch rows carry aria-expanded — trust
 * it, then click only when collapsed.
 */
export async function expandGroup(page: Page, name: string): Promise<void> {
  const row = page.locator(`[data-testid="tree-node-${name}"]`).first()
  await expect(row).toBeVisible()
  const state = await row.getAttribute('aria-expanded')
  if (state !== 'true') await row.click()
}

/** A popover card's own box, frame by frame (improve-dashboards-2 fix
 *  round 3, the final review's F3): TorPopover's `shiftIntoView` must
 *  bind BEFORE the card's first paint and hold through its exit fade, so
 *  a settled read (300ms in) proves nothing about either. The sampler
 *  records `.tor-pop`'s rect, inline `translate`, opacity and closing
 *  class once per frame — read in a task AFTER the frame's animation
 *  callbacks (the primitive's own measure rides one), so each entry is
 *  what that frame PAINTED. `gone` marks a frame without the card. */
export type PopoverFrame = {
  t: number
  gone?: boolean
  end?: boolean
  left?: number
  right?: number
  width?: number
  /** the WRAPPER's inline translate (`.tor-pop`'s `.v-binder-follower-content`
   *  ancestor, where the shift lives: fix-popover-wrapper-overhang) */
  translate?: string
  /** the card's own inline translate (the card rides the wrapper: '') */
  cardTranslate?: string
  /** the wrapper's box */
  wLeft?: number
  wRight?: number
  /** `document.documentElement.scrollWidth` / `clientWidth`, read in the
   *  same callback as the box (a frame that widens the page cannot hide) */
  docWidth?: number
  vw?: number
  opacity?: number
  closing?: boolean
}

export async function samplePopoverFrames(page: Page, ms = 1500): Promise<() => Promise<PopoverFrame[]>> {
  await page.evaluate((duration) => {
    const w = window as unknown as { __torPopFrames: PopoverFrame[]; __torPopT0: number }
    w.__torPopFrames = []
    w.__torPopT0 = performance.now()
    const tick = () => {
      requestAnimationFrame(() => {
        setTimeout(() => {
          const now = Math.round(performance.now() - w.__torPopT0)
          const el = document.querySelector<HTMLElement>('.tor-pop')
          if (el) {
            const r = el.getBoundingClientRect()
            const wrap = el.closest<HTMLElement>('.v-binder-follower-content')
            const wr = wrap?.getBoundingClientRect()
            w.__torPopFrames.push({
              t: now, left: r.left, right: r.right, width: r.width,
              translate: wrap?.style.translate ?? '', cardTranslate: el.style.translate,
              wLeft: wr?.left, wRight: wr?.right,
              docWidth: document.documentElement.scrollWidth, vw: document.documentElement.clientWidth,
              opacity: Number(getComputedStyle(el).opacity), closing: el.classList.contains('tor-pop-closing'),
            })
          } else {
            w.__torPopFrames.push({ t: now, gone: true, docWidth: document.documentElement.scrollWidth })
          }
          if (performance.now() - w.__torPopT0 < duration) tick()
          else w.__torPopFrames.push({ t: now, end: true })
        }, 0)
      })
    }
    tick()
  }, ms)
  return () => page.evaluate(() => (window as unknown as { __torPopFrames: PopoverFrame[] }).__torPopFrames)
}

/** THE PAGE STAYS INSIDE ITS VIEWPORT WITH A GROUP-BY PICKER OPEN
 *  (fix-popover-wrapper-overhang, design 6's P4): open the picker at
 *  `trigger` (by testid), sample every frame from before the open to the
 *  end of its exit fade, and assert in each one that the document is no
 *  wider than the CONTEXT's viewport (`page.viewportSize().width`, never
 *  `innerWidth`: that grows with the page on a phone), the wrapper's box
 *  and the card's inside it lie inside the viewport, the wrapper carries
 *  the shift and the card none, and the tab bar's box equals its rest box. */
export async function assertPickerKeepsPageInside(page: Page, trigger: string, label: string): Promise<void> {
  const vw = page.viewportSize()!.width
  const barBox = () => page.evaluate(() => {
    const b = document.querySelector('.shell-bottombar')?.getBoundingClientRect()
    return b ? { left: b.left, top: b.top, width: b.width, height: b.height } : null
  })
  const rest = await barBox()
  expect(rest, `${label}: the tab bar is on the page`).toBeTruthy()
  const frames = await samplePopoverFrames(page, 2600)
  await page.getByTestId(trigger).click()
  await expect(page.locator('.tor-pop').first()).toBeVisible()
  await page.waitForTimeout(700)
  const during = await barBox()
  for (const k of ['left', 'top', 'width', 'height'] as const) {
    expect(Math.abs(during![k] - rest![k]), `${label}: the tab bar's ${k} equals its rest box (${rest![k]} vs ${during![k]})`).toBeLessThanOrEqual(0.5)
  }
  await page.keyboard.press('Escape')
  await page.waitForTimeout(500)
  await expect(page.locator('.tor-pop')).toHaveCount(0)
  const all = (await frames()).filter((f) => !f.end)
  const placed = all.filter((f) => !f.gone && (f.width ?? 0) > 0)
  expect(placed.length, `${label}: the card rendered`).toBeGreaterThan(0)
  const sawClosing = all.some((f) => f.closing)
  expect(sawClosing, `${label}: the exit fade was sampled`).toBe(true)
  for (const f of all) {
    expect(f.docWidth, `${label}: t=${f.t}ms the document is ${f.docWidth} wide in a ${vw} viewport`).toBeLessThanOrEqual(vw)
  }
  for (const f of placed) {
    const at = `${label}: t=${f.t}ms${f.closing ? ' (closing)' : ''}`
    expect(f.translate, `${at}: the wrapper carries the shift`).not.toBe('')
    expect(f.cardTranslate, `${at}: the card carries none`).toBe('')
    expect(f.wLeft!, `${at}: the wrapper's left inside`).toBeGreaterThanOrEqual(-0.5)
    expect(f.wRight!, `${at}: the wrapper's right (${f.wRight}) inside ${vw}`).toBeLessThanOrEqual(vw + 0.5)
    expect(f.left!, `${at}: the card's left inside the wrapper`).toBeGreaterThanOrEqual(f.wLeft! - 0.5)
    expect(f.right!, `${at}: the card's right inside the wrapper`).toBeLessThanOrEqual(f.wRight! + 0.5)
  }
  console.log(`${label}: ${placed.length} placed frames; max docWidth ${Math.max(...all.map((f) => f.docWidth ?? 0))} in ${vw}; bar ${JSON.stringify(rest)} -> ${JSON.stringify(during)}`)
}

/** THE PANEL LIES INSIDE THE VIEWPORT AT THE GUTTER (fix-run-switcher-
 *  popover-390): the sibling of `assertPickerKeepsPageInside` that reads
 *  the 8px gutter (less half a pixel each side) instead of the edges,
 *  and does not demand a non-empty translate (a panel the follower
 *  already placed inside carries none). Opens `trigger` (a locator), samples
 *  every frame from before the open to the end of the exit fade, and
 *  asserts in each: the document no wider than the CONTEXT's viewport,
 *  the wrapper's and the card's boxes inside the gutter, the card's own
 *  translate empty; with `scroll`, a page scroll with the panel open
 *  keeps the box inside (Law L38's carrier scenario). The tab bar's rest
 *  box is read when the page has one. Logs the trigger's rect and the
 *  wrapper's placement (evidence, never an assertion). */
export async function assertPanelInsideGutter(
  page: Page,
  trigger: Locator,
  label: string,
  opts: { scroll?: boolean } = {},
): Promise<PopoverFrame[]> {
  const vw = page.viewportSize()!.width
  const GUTTER = 8 - 0.5
  const barBox = () => page.evaluate(() => {
    const b = document.querySelector('.shell-bottombar')?.getBoundingClientRect()
    return b ? { left: b.left, top: b.top, width: b.width, height: b.height } : null
  })
  const rest = await barBox()
  const frames = await samplePopoverFrames(page, 2600)
  const trig = await trigger.boundingBox()
  await trigger.click()
  await expect(page.locator('.tor-pop').first()).toBeVisible()
  await page.waitForTimeout(700)
  const placement = await page.evaluate(() => document.querySelector('.v-binder-follower-content')?.getAttribute('v-placement') ?? null)
  const during = await barBox()
  if (rest && during) {
    for (const k of ['left', 'top', 'width', 'height'] as const) {
      expect(Math.abs(during[k] - rest[k]), `${label}: the tab bar's ${k} equals its rest box (${rest[k]} vs ${during[k]})`).toBeLessThanOrEqual(0.5)
    }
  }
  if (opts.scroll) {
    await page.mouse.move(vw / 2, 700)
    await page.mouse.wheel(0, 200)
    await page.waitForTimeout(400)
    const afterScroll = await page.evaluate(() => {
      const r = document.querySelector('.tor-pop')?.getBoundingClientRect()
      return r ? { left: r.left, right: r.right, docWidth: document.documentElement.scrollWidth } : null
    })
    if (afterScroll) {
      expect(afterScroll.left, `${label}: after a page scroll the panel's left (${afterScroll.left}) holds the gutter`).toBeGreaterThanOrEqual(GUTTER)
      expect(afterScroll.right, `${label}: after a page scroll the panel's right (${afterScroll.right}) holds the gutter`).toBeLessThanOrEqual(vw - GUTTER)
      expect(afterScroll.docWidth).toBeLessThanOrEqual(vw)
    }
    const barScrolled = await barBox()
    if (rest && barScrolled) {
      expect(Math.abs(barScrolled.top - rest.top), `${label}: the tab bar keeps its rest box through the scroll`).toBeLessThanOrEqual(0.5)
    }
  }
  await page.keyboard.press('Escape')
  await page.waitForTimeout(500)
  await expect(page.locator('.tor-pop')).toHaveCount(0)
  const all = (await frames()).filter((f) => !f.end)
  const placed = all.filter((f) => !f.gone && (f.width ?? 0) > 0)
  expect(placed.length, `${label}: the card rendered`).toBeGreaterThan(0)
  expect(all.some((f) => f.closing), `${label}: the exit fade was sampled`).toBe(true)
  for (const f of all) {
    expect(f.docWidth, `${label}: t=${f.t}ms the document is ${f.docWidth} wide in a ${vw} viewport`).toBe(vw)
  }
  for (const f of placed) {
    const at = `${label}: t=${f.t}ms${f.closing ? ' (closing)' : ''}`
    expect(f.cardTranslate, `${at}: the card carries no translate of its own`).toBe('')
    expect(f.wLeft!, `${at}: the wrapper's left (${f.wLeft}) at the gutter`).toBeGreaterThanOrEqual(GUTTER)
    expect(f.wRight!, `${at}: the wrapper's right (${f.wRight}) at the gutter of ${vw}`).toBeLessThanOrEqual(vw - GUTTER)
    expect(f.left!, `${at}: the card's left (${f.left}) at the gutter`).toBeGreaterThanOrEqual(GUTTER)
    expect(f.right!, `${at}: the card's right (${f.right}) at the gutter of ${vw}`).toBeLessThanOrEqual(vw - GUTTER)
  }
  const first = placed[0]!
  console.log(`${label}: trigger ${JSON.stringify(trig)} placement ${placement}; first placed frame [${first.left}, ${first.right}] wrapper translate '${first.translate}'; ${placed.length} placed frames; max docWidth ${Math.max(...all.map((f) => f.docWidth ?? 0))} in ${vw}`)
  return placed
}
