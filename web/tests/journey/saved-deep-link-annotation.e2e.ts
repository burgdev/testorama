/**
 * fix-saved-deep-link-annotation-race (design 4; pins 8 to 11): THE
 * ANNOTATION IS THE LINK'S. A `?saved=` deep link on the Test runs list
 * keeps its id in either landing order. The host resolves the id to its
 * RSQL in its own setup; the filter bar loads the project's saved list
 * in its mount; on the tip the bar's annotation watch, run on the newly
 * landed RSQL with its list still empty, dropped the id and then wrote
 * the first same-text filter's id in its place, so the named card's
 * Rename, scope and favorite reached that filter.
 *
 * On the tip, and with the list-answered guard dropped, every cell below
 * reads the URL without its annotation; with the annotated-first order
 * dropped, the token names the other filter and the id leaves.
 *
 * THE WORLD (design 1.1): two saved filters made through the public API
 * with ONE expression, A first and B second (the server lists A before B:
 * a fact the file reads), and the link targets B. The URL's history is
 * read through a replaceState hook installed before the page's scripts:
 * every URL the page wore, from the link itself on.
 *
 *   pin 8   THE LOSING ORDER FORCED: the page's SECOND list GET (the
 *           bar's own) is held; a guard reads, while the hold is on, that
 *           the host's RSQL is in the route and the bar still shows
 *           plain terms (its list not in memory), else the cell is
 *           INCONCLUSIVE and fails saying so, never a pass.
 *   pin 9   THE SAVE FROM THE CARD: on pin 8's world, a Rename: the PUT
 *           carries B's id; through the API B is renamed and A is not.
 *   pin 10  THE LINK WITH ITS QUERY: `?filter=<expr>&saved=<B>` (on the
 *           tip the id is dropped in the bar's own setup).
 *   pin 11  THE NATURAL ORDER: no hold (red on loopback on the tip).
 *
 * Each pin at 1440 and at 390 (a phone: isMobile, hasTouch) in both
 * themes. At 390 a named token with a long name rests behind the bar's
 * `+N` chip (design 1.3): the cell taps it out and states the fact.
 *
 * THE UI PAIR (tasks 1.3 and 4.2): pin 8 shoots the token at rest and
 * the open card in each cell; the same cells run on the tree before
 * (the card on A's name) and after the fix (on B's).
 */
import { test, expect, appReady } from './helpers'
import type { APIRequestContext, Page, Request } from '@playwright/test'

const PROJECT = 'demo'
const LIST_PATH = `/api/v1/projects/${PROJECT}/filters`
const TOKEN = 'filter-named-token'
const OVERFLOW = 'filter-overflow'
const CARD = '[data-testid="filter-named-card"]'
/** the one expression A and B share (the spec's measure used the same) */
const EXPRESSION = 'status==failed'
/** the hold on the page's second list GET (design 4, pin 8): at least
 *  this long, and until the cell has read its guard */
const HOLD_MS = 400
/** after the bar's list landed, the time the tip's two queued
 *  navigations and their refetches take (the spec's measure: the drop 18
 *  to 59 ms after the RSQL, the re-annotation 6 to 306 ms after that) */
const SETTLE_MS = 1200
const THEMES = ['light', 'dark'] as const
const SIZES = [
  { width: 1440, height: 900, at: '1440', phone: false },
  { width: 390, height: 844, at: '390', phone: true },
] as const

const STAMP = Date.now().toString(36)
/** the journey's own prefix: a run that died before its afterAll leaves
 *  its pair behind, swept here through the API before the world is built */
const PREFIX = 'sdl '
const NAME = {
  A: `sdl ${STAMP} A same text`,
  B: `sdl ${STAMP} B same text (the deep link)`,
} as const
const world: Record<'A' | 'B', string> = { A: '', B: '' }

type Saved = { id: string; name: string; filter: string }

async function listThroughApi(request: APIRequestContext): Promise<Saved[]> {
  const r = await request.get(LIST_PATH)
  expect(r.ok(), 'the saved list reads through the public API').toBe(true)
  return ((await r.json()) as { data: Saved[] }).data
}

test.beforeAll(async ({ request }) => {
  for (const f of (await listThroughApi(request)).filter((x) => x.name.startsWith(PREFIX))) {
    const r = await request.delete(`${LIST_PATH}/${f.id}`)
    expect(r.ok(), `a dead run's filter ${f.id} is swept through the API`).toBe(true)
  }
  for (const tag of ['A', 'B'] as const) {
    const r = await request.post(LIST_PATH, {
      data: { name: NAME[tag], filter: EXPRESSION, favorite: false, group: '', scope: 'project' },
    })
    expect(r.ok(), `the journey makes its own filter ${tag} through the public API`).toBe(true)
    world[tag] = ((await r.json()) as { data: { id: string } }).data.id
  }
  const list = await listThroughApi(request)
  const sameText = list.filter((f) => f.filter === EXPRESSION).map((f) => f.id)
  expect(
    sameText,
    'the world: the API lists A before B, and no other filter shares their text (the link targets the one listed SECOND)',
  ).toEqual([world.A, world.B])
  console.log(`world: A ${world.A} ("${NAME.A}"), B ${world.B} ("${NAME.B}"), one expression ${EXPRESSION}; the API lists the same-text filters A, B; the project's list carries ${list.length} filter(s)`)
})

test.afterAll(async ({ request }) => {
  for (const [tag, id] of Object.entries(world)) {
    if (!id) continue
    const r = await request.delete(`${LIST_PATH}/${id}`)
    expect(r.ok(), `the journey removes its filter ${tag} (${id}) through the API`).toBe(true)
  }
})

// ── the readers ────────────────────────────────────────────────────────

declare global {
  interface Window {
    __sdl?: { urls: string[] }
  }
}

/** IN THE PAGE, before the app's scripts (the top frame alone): every
 *  URL the page wears, from the link itself through each replaceState,
 *  pushState and popstate */
function installUrlLog() {
  if (window.top !== window) return
  const urls: string[] = [location.href]
  window.__sdl = { urls }
  const wrap = (k: 'replaceState' | 'pushState') => {
    const orig = history[k]
    history[k] = (data: unknown, unused: string, url?: string | URL | null) => {
      orig.call(history, data, unused, url)
      urls.push(location.href)
    }
  }
  wrap('replaceState')
  wrap('pushState')
  window.addEventListener('popstate', () => {
    urls.push(location.href)
  })
}

const urlsWorn = (page: Page) => page.evaluate(() => window.__sdl!.urls.slice())
const paramOf = (href: string, key: string) => new URL(href).searchParams.get(key)
const tagOf = (id: string | null) => (id === world.A ? 'A' : id === world.B ? 'B' : id ? 'other' : 'none')
/** the URL trail as a cell prints it: each URL's ?filter= presence and
 *  ?saved= (the ids as A / B) */
const trailOf = (hrefs: string[]) =>
  hrefs.map((h) => `${paramOf(h, 'filter') ? 'filter' : '-'}:saved=${tagOf(paramOf(h, 'saved'))}`).join(' > ')

type Rest = { name: string; behind: boolean; theme: string | null }
/** the token AT REST: its name and where it rests. In the bar, or (at
 *  390, a long name: design 1.3) behind the bar's `+N` chip, which is
 *  tapped here to read it; the fact returns with the name */
async function tokenAtRest(page: Page): Promise<Rest> {
  const names = page.locator(`[data-testid="${TOKEN}"] .named-name`)
  const read = async () => ((await names.first().textContent()) ?? '').trim()
  const theme = await page.locator('html').getAttribute('data-theme')
  if (await names.count()) return { name: await read(), behind: false, theme }
  const overflow = page.getByTestId(OVERFLOW)
  if (!(await overflow.count())) return { name: '', behind: false, theme }
  await overflow.click()
  await expect(page.locator(`[data-testid="${TOKEN}"]`).first(), 'the +N chip reveals the named token').toBeVisible()
  return { name: await read(), behind: true, theme }
}

/** the bar's list has landed (a named token, or the +N chip that holds
 *  it) and the page has had its settle */
async function settled(page: Page) {
  await page.waitForSelector(`[data-testid="${TOKEN}"], [data-testid="${OVERFLOW}"]`, { timeout: 15_000 })
  await page.waitForTimeout(SETTLE_MS)
}

/** the named card, opened from the token as a user does; its title */
async function openCard(page: Page, cell: string) {
  await page.locator(`[data-testid="${TOKEN}"]`).first().click()
  await expect(page.locator(CARD), `${cell}: a click on the token opens the named card`).toBeVisible()
  await page.waitForTimeout(300)
  return ((await page.locator(`${CARD} .named-title`).textContent()) ?? '').trim()
}

/** the card's own shot: the engine's panel and a margin for the ring */
async function shootCard(page: Page, path: string) {
  const box = await page.locator(CARD).evaluate((card) => {
    const r = (card.closest('.tor-pop') ?? card).getBoundingClientRect()
    return { x: r.left, y: r.top, width: r.width, height: r.height }
  })
  await page.screenshot({
    path,
    clip: { x: Math.max(0, box.x - 12), y: Math.max(0, box.y - 12), width: box.width + 24, height: box.height + 24 },
  })
}

/** THE LOSING ORDER FORCED (pins 8 and 9): the page's SECOND list GET
 *  (the bar's own, issued in its mount after the host's resolver) is
 *  held for at least HOLD_MS and until the cell releases it */
async function holdTheBarsList(page: Page) {
  const state = { issued: 0, held: false }
  let began!: () => void
  let release!: () => void
  const holding = new Promise<void>((r) => {
    began = r
  })
  const released = new Promise<void>((r) => {
    release = r
  })
  await page.route(`**${LIST_PATH}`, async (route) => {
    // the ordinal is read BEFORE any await: three list GETs arrive within
    // milliseconds of each other (the host's, the bar's, the chips')
    const nth = (state.issued += 1)
    const response = await route.fetch()
    if (nth === 2) {
      state.held = true
      began()
      await new Promise((r) => setTimeout(r, HOLD_MS))
      await released
    }
    await route.fulfill({ response })
  })
  return { state, holding, release }
}

type Guard = { issued: number; held: boolean; rsqlInRoute: boolean; namedTokens: number }

/** pins 8 and 9 load the filterless link under the forced losing order.
 *  THE GUARD is read while the hold is on: the page's second list GET is
 *  the one held, the host's RSQL is in the route already and the bar
 *  still shows no named token (its list not in memory). Any other fact
 *  and the cell is INCONCLUSIVE: it fails saying so, never a pass. */
async function loadLosingOrder(page: Page, cell: string): Promise<Guard> {
  const hold = await holdTheBarsList(page)
  await page.goto(`/projects/${PROJECT}/testruns?saved=${world.B}`)
  await appReady(page)
  await hold.holding
  const rsqlLanded = await page
    .waitForFunction(() => new URL(location.href).searchParams.has('filter'), undefined, { timeout: HOLD_MS * 5 })
    .then(
      () => true,
      () => false,
    )
  const guard: Guard = {
    issued: hold.state.issued,
    held: hold.state.held,
    rsqlInRoute: rsqlLanded && new URL(page.url()).searchParams.has('filter'),
    namedTokens: await page.locator(`[data-testid="${TOKEN}"]`).count(),
  }
  console.log(`${cell}: the guard, read while the bar's list is held: ${JSON.stringify(guard)}; the URLs worn so far: ${trailOf(await urlsWorn(page))}`)
  hold.release()
  if (!guard.held || !guard.rsqlInRoute || guard.namedTokens !== 0) {
    throw new Error(
      `${cell}: INCONCLUSIVE, the losing order was not forced: ${JSON.stringify(guard)} (held: the page's second list GET was the one held; rsqlInRoute: the host's RSQL landed in the route during the hold; namedTokens: 0, the bar's list not in memory). The cell fails as inconclusive, never a pass.`,
    )
  }
  await settled(page)
  return guard
}

type Load = {
  /** every URL the page wore, as the tag of its ?saved= (the link's filter is B) */
  savedTags: string[]
  /** the last URL's ?filter= and ?saved= */
  final: { filter: string | null; saved: string }
  rest: Rest
  /** the open card's title */
  card: string
}

/** what a cell reads on a load: every URL's annotation, the token at
 *  rest (tapped out from behind `+N` where it rests there), the card.
 *  With `pair` (pin 8: THE UI PAIR) the shots are taken as the reads are
 *  made: the token at rest before the `+N` tap, tapped out where it
 *  rested there, the open card and the card's own clip */
async function readLoad(page: Page, cell: string, pair?: { stem: string }): Promise<Load> {
  const urls = await urlsWorn(page)
  if (pair) await page.screenshot({ path: test.info().outputPath(`${pair.stem}-token-at-rest.png`) })
  const rest = await tokenAtRest(page)
  if (pair && rest.behind) await page.screenshot({ path: test.info().outputPath(`${pair.stem}-token-tapped-out.png`) })
  const card = await openCard(page, cell)
  if (pair) {
    const clip = test.info().outputPath(`${pair.stem}-card-clip.png`)
    await shootCard(page, clip)
    await page.screenshot({ path: test.info().outputPath(`${pair.stem}-card.png`) })
    console.log(`${cell}: pair shots ${pair.stem}-token-at-rest${rest.behind ? `, ${pair.stem}-token-tapped-out` : ''}, ${pair.stem}-card, ${clip}`)
  }
  console.log(
    `${cell}: the URL trail ${trailOf(urls)} (${urls.length} URL(s)); the token ${rest.behind ? 'RESTS BEHIND THE +N CHIP at this width, tapped out to read: ' : 'in the bar: '}"${rest.name}" (the ${rest.theme} theme); the card "${card}"`,
  )
  const last = urls.at(-1) ?? ''
  return {
    savedTags: urls.map((h) => tagOf(paramOf(h, 'saved'))),
    final: { filter: paramOf(last, 'filter'), saved: tagOf(paramOf(last, 'saved')) },
    rest,
    card,
  }
}

const idOfPut = (url: string) => url.slice(url.indexOf(`${LIST_PATH}/`) + LIST_PATH.length + 1).split('?')[0] ?? ''

for (const theme of THEMES) {
  for (const size of SIZES) {
    const where = `${theme} at ${size.at}${size.phone ? ' (a phone)' : ''}`
    test.describe(where, () => {
      test.use({
        viewport: { width: size.width, height: size.height },
        hasTouch: size.phone,
        isMobile: size.phone,
        colorScheme: theme,
        deviceScaleFactor: 2,
      })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
        await page.addInitScript(installUrlLog)
      })

      test("pin 8, the losing order forced: the bar's saved list held past the host's RSQL, every URL keeps the link's annotation, and the token and the card name the link's filter", async ({ page, clean }) => {
        const cell = `${where}: pin 8`
        const guard = await loadLosingOrder(page, cell)
        expect(guard.held && guard.rsqlInRoute, `${cell}: the losing order was forced`).toBe(true)
        const load = await readLoad(page, cell, { stem: `pin8-${theme}-${size.at}` })
        expect(load.savedTags, `${cell}: every URL the page wore carries the link's ?saved= id`).toEqual(load.savedTags.map(() => 'B'))
        expect(load.final, `${cell}: the page rests on the link, its RSQL resolved`).toEqual({ filter: EXPRESSION, saved: 'B' })
        expect(load.rest.theme, `${cell}: the theme`).toBe(theme)
        expect(load.rest.name, `${cell}: the token names the link's filter${load.rest.behind ? ' (read behind the +N chip)' : ''}`).toBe(NAME.B)
        expect(load.card, `${cell}: the card names the link's filter`).toBe(NAME.B)
        await clean(cell)
      })

      test("pin 9, the save from the card: on the forced losing order, Rename writes to the link's filter: the PUT carries its id, and through the API that filter alone is renamed", async ({ page, request, clean }) => {
        const cell = `${where}: pin 9`
        const puts: Array<{ id: string; body: unknown }> = []
        page.on('request', (r: Request) => {
          if (r.method() === 'PUT' && r.url().includes(`${LIST_PATH}/`)) puts.push({ id: idOfPut(r.url()), body: r.postDataJSON() })
        })
        await loadLosingOrder(page, cell)
        const load = await readLoad(page, cell)
        // Rename as a user does: the card's Rename button, the input, Enter
        const renamedTo = `${NAME.B} (renamed ${STAMP})`
        const waitForPut = page.waitForRequest((r) => r.method() === 'PUT' && r.url().includes(`${LIST_PATH}/`))
        await page.locator(CARD).getByRole('button', { name: 'Rename', exact: true }).click()
        const input = page.getByTestId('filter-named-rename')
        await input.fill(renamedTo)
        await input.press('Enter')
        const put = await waitForPut
        await expect
          .poll(async () => (await listThroughApi(request)).find((f) => f.id === idOfPut(put.url()))?.name, {
            message: `${cell}: the rename lands through the API`,
          })
          .toBe(renamedTo)
        const names = Object.fromEntries((await listThroughApi(request)).map((f) => [f.id, f.name]))
        console.log(
          `${cell}: the Rename PUT carries ${tagOf(idOfPut(put.url()))} ${JSON.stringify(puts.map((p) => ({ id: tagOf(p.id), body: p.body })))}; through the API: A "${names[world.A] ?? ''}", B "${names[world.B] ?? ''}"`,
        )
        // the world is restored BEFORE the reads are judged: whatever the card wrote goes back through the API
        for (const tag of ['A', 'B'] as const) {
          const r = await request.put(`${LIST_PATH}/${world[tag]}`, { data: { name: NAME[tag] } })
          expect(r.ok(), `${cell}: ${tag}'s name restored through the API`).toBe(true)
        }
        expect(tagOf(idOfPut(put.url())), `${cell}: the Rename PUT carries the link's filter's id`).toBe('B')
        expect(names[world.B], `${cell}: through the API B is renamed`).toBe(renamedTo)
        expect(names[world.A], `${cell}: through the API A is not renamed`).toBe(NAME.A)
        expect(load.savedTags, `${cell}: every URL the page wore carries the link's ?saved= id`).toEqual(load.savedTags.map(() => 'B'))
        expect(load.rest.name, `${cell}: the token names the link's filter${load.rest.behind ? ' (read behind the +N chip)' : ''}`).toBe(NAME.B)
        expect(load.card, `${cell}: the card names the link's filter`).toBe(NAME.B)
        await clean(cell)
      })

      test("pin 10, the link with its query: ?filter=<expr>&saved=<B> keeps its id; the token and the card name the link's filter", async ({ page, clean }) => {
        const cell = `${where}: pin 10`
        await page.goto(`/projects/${PROJECT}/testruns?filter=${encodeURIComponent(EXPRESSION)}&saved=${world.B}`)
        await appReady(page)
        await settled(page)
        const load = await readLoad(page, cell)
        expect(load.savedTags, `${cell}: every URL the page wore carries the link's ?saved= id`).toEqual(load.savedTags.map(() => 'B'))
        expect(load.final).toEqual({ filter: EXPRESSION, saved: 'B' })
        expect(load.rest.name, `${cell}: the token names the link's filter${load.rest.behind ? ' (read behind the +N chip)' : ''}`).toBe(NAME.B)
        expect(load.card, `${cell}: the card names the link's filter`).toBe(NAME.B)
        await clean(cell)
      })

      test("pin 11, the natural order: no hold, the URL keeps the link's annotation; the token and the card name the link's filter", async ({ page, clean }) => {
        const cell = `${where}: pin 11`
        await page.goto(`/projects/${PROJECT}/testruns?saved=${world.B}`)
        await appReady(page)
        await settled(page)
        const load = await readLoad(page, cell)
        expect(load.savedTags, `${cell}: every URL the page wore carries the link's ?saved= id`).toEqual(load.savedTags.map(() => 'B'))
        expect(load.final).toEqual({ filter: EXPRESSION, saved: 'B' })
        expect(load.rest.name, `${cell}: the token names the link's filter${load.rest.behind ? ' (read behind the +N chip)' : ''}`).toBe(NAME.B)
        expect(load.card, `${cell}: the card names the link's filter`).toBe(NAME.B)
        await clean(cell)
      })
    })
  }
}
