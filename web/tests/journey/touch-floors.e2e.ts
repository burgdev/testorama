/**
 * Journey: every control answers a finger over 44 px (openspec
 * fix-touch-floors; design "Acceptance" J1 to J7 and D1, "Evidence").
 *
 * THE MEASURE IS WHERE A TAP LANDS, never a computed style: from a
 * control's centre, four walks of 1 px while `document.elementFromPoint`
 * answers with the control (a control nested in it does not count), and 25
 * points spread inside its own painted box. J4 proves the measure.
 *
 * THE OWED LIST (`OWED`): what a later lot or a named change still owes,
 * by class and view, each with its owner. An entry with no short control
 * left on its view reds J1 too, so the list only shrinks.
 *
 * THE `@pair` CELLS ARE THE EVIDENCE PAIR (A18, the full form): the J1
 * cells shoot BEFORE they assert (the base's cell reds on the assertions).
 * Under TOR_TF_PAIRS=<dir> every shot is kept there, in both themes, and
 * the side's manifest.json names the side (TOR_TF_SIDE), the commit the
 * server was built at (TOR_TF_COMMIT), each shot's sha256, what axe read
 * on that screen and the sweep's table. Both sides run against ONE
 * database, so the rows are the same rows. Under TOR_TF_DUMP=<file> every
 * reading is appended to the file, one JSON line per view and width.
 *
 * THE FIXTURE is made here, in a project of its own (`touchfloors`), so no
 * other journey's data and no visual baseline reads it. The labels view is the
 * one exception: it reads the recipe's `demo` project, whose property kinds the
 * demo seed (`just journey`) scans from results.
 */
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { appendFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Locator, Page, Route } from '@playwright/test'
import { test, expect } from './helpers'
import type { DetectionCandidatesRead, DetectionPolicyRead, EffectiveResolution, LabelKind, PropertyKeyItem, ResolutionPolicy } from '@/api/types'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const PROJECT = 'touchfloors'
const API = `/api/v1/projects/${PROJECT}`
const HOME = `/spaces/general/projects/${PROJECT}`
const RUNS = `${HOME}/testruns`
const FAILING = 'refuses an expired card and keeps the basket'
/** long on purpose: the board's trail wraps at 820 with it */
const BOARD = 'Payments nightly release readiness board'
const DEFECT_A = 'The payment sandbox answers 500 for an expired card'
const DEFECT_B = 'The basket is emptied by a declined card'

const WIDTHS = [
  { width: 390, height: 844 },
  { width: 820, height: 1180 },
] as const

// ── the fixture ─────────────────────────────────────────────────────────

interface World {
  run: string
  prior: string
  rid: string
  caseId: string
  board: string
}

async function ok<T>(res: Awaited<ReturnType<APIRequestContext['get']>>, what: string): Promise<T> {
  expect(res.ok(), `${what}: ${res.status()}`).toBe(true)
  return (await res.json()) as T
}

interface Attempt {
  name: string
  historyId: string
  status: 'passed' | 'failed' | 'broken'
  start: number
}

/** one finished run; an existing ref is left as it is */
async function upload(request: APIRequestContext, ref: string, attempts: Attempt[]): Promise<string> {
  const res = await request.post(`${API}/testruns`, { data: { external_ref: ref, title: ref } })
  const body = await ok<{ data?: { id: string }; id?: string }>(res, `create ${ref}`)
  const id = body.data?.id ?? body.id ?? ''
  if (res.status() !== 201) return id
  await ok(
    await request.post(`${API}/testruns/${id}/results`, {
      data: attempts.map((a, i) => ({
        uuid: `${ref}-${a.historyId}-${i}`,
        historyId: a.historyId,
        name: a.name,
        fullName: `shop.${a.historyId.replaceAll('-', '.')}`,
        status: a.status,
        stage: 'finished',
        start: a.start,
        stop: a.start + 1200,
        labels: [{ name: 'squad', value: 'checkout' }],
        ...(a.status === 'passed' ? {} : { statusDetails: { message: 'AssertionError: expected 402, got 500' } }),
      })),
    }),
    `results of ${ref}`,
  )
  await ok(await request.post(`${API}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } }), `finish ${ref}`)
  return id
}

interface ResultRow {
  id: string
  name: string
  caseId: string
  isLatest: boolean
}

async function seed(request: APIRequestContext): Promise<World> {
  const made = await request.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([200, 201, 409], `create the project: ${made.status()}`).toContain(made.status())
  const at = Date.now() - 6 * 86_400_000
  let run = ''
  let prior = ''
  for (let n = 1; n <= 4; n++) {
    const start = at + n * 86_400_000
    const one = (status: Attempt['status'], offset = 0): Attempt => ({ name: FAILING, historyId: 'tf-card', status, start: start + offset })
    prior = run
    run = await upload(request, `checkout#${n}`, [
      ...(n === 4 ? [one('broken'), one('failed', 30_000)] : [one('passed')]),
      { name: 'keeps the session over a reload', historyId: 'tf-session', status: 'passed', start: start + 2_000 },
      { name: 'prints the receipt', historyId: 'tf-receipt', status: n === 2 ? 'failed' : 'passed', start: start + 4_000 },
    ])
  }
  const rows = (await ok<{ data: ResultRow[] }>(await request.get(`${API}/testruns/${run}/results?limit=50`), 'results')).data
  const latest = rows.find((r) => r.name === FAILING && r.isLatest)!
  // the case page reads its latest failure from the history: the newest
  // failed or broken row, its own pick
  const history = (await ok<{ data: { id: string; status: string }[] }>(await request.get(`${API}/testcases/${latest.caseId}/results?limit=100&order=created:desc`), 'history')).data
  const failing = history.find((h) => h.status === 'failed' || h.status === 'broken')!

  // two defects attached by hand: two Detach rows, one under the other
  const links = (await ok<{ data: unknown[] }>(await request.get(`${API}/results/${failing.id}/defects`), 'links')).data
  if (links.length < 2) {
    for (const title of [DEFECT_A, DEFECT_B]) {
      const d = await ok<{ data: { id: string } }>(await request.post(`${API}/defects`, { data: { title } }), 'create a defect')
      await ok(await request.post(`${API}/results/${failing.id}/defects`, { data: { defectId: d.data.id } }), 'attach a defect')
    }
  }

  const ms = await ok<{ data: unknown[] }>(await request.get(`${API}/milestones`), 'milestones')
  if (!ms.data.length) await ok(await request.post(`${API}/milestones`, { data: { name: 'Autumn release' } }), 'milestone')

  const boards = (await ok<{ data: { id: string; name: string }[] }>(await request.get(`${API}/dashboards`), 'boards')).data
  let board = boards.find((b) => b.name === BOARD)?.id ?? ''
  if (!board) {
    const templates = (await ok<{ data: { key: string; doc: Record<string, unknown> }[] }>(await request.get(`${API}/dashboards/templates`), 'templates')).data
    const doc = templates.find((t) => t.key === 'last-test-runs')!.doc
    for (const name of [BOARD, 'Smoke']) {
      const created = await ok<{ data?: { id: string }; id?: string }>(await request.post(`${API}/dashboards`, { data: { name, doc: { ...doc, name } } }), `board ${name}`)
      if (name === BOARD) board = created.data?.id ?? created.id ?? ''
    }
  }
  return { run, prior, rid: latest.id, caseId: latest.caseId, board }
}

// ── lot 2's fixtures: the seed script's own blocks, read only ───────────
// `--testview` holds one result with fixtures, retries, parameters,
// attachments and a history; `--runview` holds a failing run with a
// pending suggestion, a confirmed defect and an external report; the long
// trace is the demo seed's journey-v3.

interface Lot2 {
  /** runview#2, the failing run */
  run: string
  /** its result with a pending suggestion */
  sugRid: string
  /** testview#2, its rich result, the run before it */
  tvRun: string
  tvRid: string
  tvPrior: string
  tvPriorRid: string
  /** journey-v3#1 */
  traceRun: string
  traceRid: string
  /** an earlier attempt of the rich result, in the same run */
  tvPriorTry: string
  /** one of the touchfloors defects */
  defect: string
}

const ROOT = resolve(import.meta.dirname, '../../..')

async function seedLot2(request: APIRequestContext): Promise<Lot2> {
  for (const block of ['--runview', '--testview']) {
    execFileSync('bash', [join(ROOT, 'web/tests/journey/seed-journey.sh'), BASE, block], { cwd: ROOT, stdio: 'inherit' })
  }
  const runs = async (project: string) =>
    (await ok<{ data: { id: string; externalRef: string }[] }>(await request.get(`/api/v1/projects/${project}/testruns?limit=40`), `runs of ${project}`)).data
  const results = async (project: string, run: string) =>
    (await ok<{ data: ResultRow[] }>(await request.get(`/api/v1/projects/${project}/testruns/${run}/results?limit=100`), `results of ${project}`)).data
  const id = (rows: { id: string; externalRef: string }[], ref: string): string => rows.find((r) => r.externalRef === ref)!.id
  const rid = (rows: ResultRow[], name: string): string => rows.find((r) => r.name === name && r.isLatest)!.id

  const rv = await runs('runview')
  const run = id(rv, 'journey-runview#2')
  const tv = await runs('testview')
  const tvRun = id(tv, 'journey-testview#2')
  const tvPrior = id(tv, 'journey-testview#1')
  const traceRun = id(await runs('demo'), 'journey-v3#1')
  return {
    run,
    sugRid: rid(await results('runview', run), 'upload/large'),
    tvRun,
    tvRid: rid(await results('testview', tvRun), 'applies the discount'),
    tvPrior,
    tvPriorRid: rid(await results('testview', tvPrior), 'applies the discount'),
    traceRun,
    traceRid: (await results('demo', traceRun))[0]!.id,
    tvPriorTry: (await results('testview', tvRun)).find((r) => r.name === 'applies the discount' && !r.isLatest)!.id,
    defect: (await ok<{ data: { id: string; title: string }[] }>(await request.get(`${API}/defects?state=all&limit=100`), 'defects')).data.find((d) => d.title === DEFECT_A)!.id,
  }
}

// ── lot 3's fixtures: on the touchfloors project, idempotent ────────────
// a milestone with a finished run (its census, "1 run"), a case with a
// description, a comment and a reply and a link, and a defect with a
// linked case and two links of its own (two chips that wrap at 390). A
// case member needs a user, which auth=none has none of: the members are
// staged on the wire.
//
// THE SECOND MILESTONE and THE ALIAS (the fix round, D-1 and D-2): the
// list orders the newest milestone first, so a second one, with a run of
// its own, stands OVER "Autumn release" and takes the lower half of its
// "1 run" band where the band is centred; and a third, merged into
// "Autumn release", leaves its name there as the alias the census draws
// as an inert chip under the filter chips.

interface Lot3 {
  /** the second defect: the one the live cell edits */
  other: string
  /** a pending suggestion of the runview project */
  suggestion: string
  /** the runview project's confirmed defect: the one with occurrences,
   *  the only subject whose Test runs tab is enabled */
  runs: string
  /** a pending suggestion with two occurrences: Confirm opens the strip */
  confirmable: string
}

const SECOND_MS = 'Spring release'
const ALIAS_MS = 'Winter release'

async function seedLot3(request: APIRequestContext): Promise<Lot3> {
  const ms = (await ok<{ data: { id: string; name: string; runCount: number }[] }>(await request.get(`${API}/milestones`), 'milestones')).data.find((m) => m.name === 'Autumn release')!
  if (!ms.runCount) {
    const runs = (await ok<{ data: { id: string; externalRef: string }[] }>(await request.get(`${API}/testruns?limit=40`), 'runs')).data
    const first = runs.find((r) => r.externalRef === 'checkout#2')!.id
    const set = await request.post(`${API}/testruns/${first}/milestone`, { data: { milestoneId: ms.id } })
    expect(set.ok(), `assign the milestone: ${set.status()}`).toBe(true)
  }

  const testcase = `${API}/testcases/${world.caseId}`
  const text = 'An expired card is refused and the basket is kept.'
  const described = await ok<{ data?: { description?: string } }>(await request.get(`${testcase}/description`), 'description')
  if (!described.data?.description) {
    await ok(await request.put(`${testcase}/description`, { data: { description: text } }), 'describe')
  }
  // the changelog's "Load more" is drawn from a second page on (30 a page):
  // every written description is one audit row, the last one the text again
  const log = await ok<{ page?: { total: number } }>(await request.get(`${testcase}/changelog?limit=1`), 'changelog')
  const rows = log.page?.total ?? 0
  if (rows <= 30) {
    for (let n = rows; n <= 30; n++) await ok(await request.put(`${testcase}/description`, { data: { description: `${text} (${n})` } }), 'history')
    await ok(await request.put(`${testcase}/description`, { data: { description: text } }), 'history')
  }
  const thread = await ok<{ data: unknown[] }>(await request.get(`${testcase}/comments`), 'comments')
  if (!thread.data.length) {
    const root = await ok<{ data: { id: string } }>(await request.post(`${testcase}/comments`, { data: { body: 'Seen twice this week, on the sandbox only.' } }), 'comment')
    await ok(await request.post(`${testcase}/comments`, { data: { body: 'The provider knows about it.', parentId: root.data.id } }), 'reply')
  }
  const links = await ok<{ data: unknown[] }>(await request.get(`${testcase}/extlinks`), 'case links')
  if (!links.data.length) await ok(await request.post(`${testcase}/extlinks`, { data: { url: 'https://example.com/shop/issues/118' } }), 'case link')

  const defects = (await ok<{ data: { id: string; title: string }[] }>(await request.get(`${API}/defects?state=all&limit=100`), 'defects')).data
  const main = defects.find((d) => d.title === DEFECT_A)!.id
  const other = defects.find((d) => d.title === DEFECT_B)!.id
  const own = await ok<{ data: { links: unknown[] } }>(await request.get(`${API}/defects/${main}/extlinks`), 'defect links')
  for (const n of [204, 206].slice(own.data.links.length)) await ok(await request.post(`${API}/defects/${main}/extlinks`, { data: { url: `https://example.com/shop/issues/${n}` } }), 'defect link')
  await ok(await request.post(`${API}/defects/${main}/links`, { data: { caseIds: [world.caseId] } }), 'link the case')

  // the alias: one merge leaves a name resolving as "Autumn release"'s
  const detail = await ok<{ aliases?: string[] }>(await request.get(`${API}/milestones/${ms.id}`), 'the milestone')
  if (!detail.aliases?.length) {
    const alias = await ok<{ data: { id: string } }>(await request.post(`${API}/milestones`, { data: { name: ALIAS_MS } }), 'the alias milestone')
    await ok(await request.post(`${API}/milestones/${alias.data.id}/merge`, { data: { into: ms.id } }), 'merge it')
  }
  // the second milestone, with a run: a "1 run" that is not the last row
  const all = (await ok<{ data: { id: string; name: string; runCount: number }[] }>(await request.get(`${API}/milestones`), 'milestones')).data
  let second = all.find((m) => m.name === SECOND_MS)
  if (!second) second = (await ok<{ data: { id: string; name: string; runCount: number } }>(await request.post(`${API}/milestones`, { data: { name: SECOND_MS } }), 'the second milestone')).data
  if (!second.runCount) {
    const runs = (await ok<{ data: { id: string; externalRef: string }[] }>(await request.get(`${API}/testruns?limit=40`), 'runs')).data
    const third = runs.find((r) => r.externalRef === 'checkout#3')
    expect(third, 'the seed holds checkout#3, the second milestone\'s run').toBeTruthy()
    // the assignment answers 204 with no body: `ok` would parse it
    const assigned = await request.post(`${API}/testruns/${third!.id}/milestone`, { data: { milestoneId: second.id } })
    expect(assigned.ok(), `assign the second milestone: ${assigned.status()}`).toBe(true)
  }

  const queue = await ok<{ data: { id: string; occurrences: number }[] }>(await request.get('/api/v1/projects/runview/triage/queue?state=open&limit=20'), 'suggestions')
  const confirmed = (await ok<{ data: { id: string; occurrences: number }[] }>(await request.get('/api/v1/projects/runview/defects?state=all&limit=20'), 'the runview defects')).data.find((d) => d.occurrences > 0)
  expect(confirmed, 'the runview project holds a defect with occurrences').toBeTruthy()
  const confirmable = queue.data.find((s) => s.occurrences > 1)
  expect(confirmable, 'the runview queue holds a suggestion with two occurrences').toBeTruthy()
  return { other, suggestion: queue.data[0]!.id, runs: confirmed!.id, confirmable: confirmable!.id }
}

let world: World
let two: Lot2
let three: Lot3
test.beforeAll(async ({ playwright }) => {
  test.setTimeout(180_000)
  const request = await playwright.request.newContext({ baseURL: BASE })
  world = await seed(request)
  two = await seedLot2(request)
  three = await seedLot3(request)
  dash = await seedDash(request)
  await request.dispose()
})

// ── fix-touch-floors-rest, lot 1: two more boards ───────────────────────
// one that declares a pinned filter and two quick filters, one empty

interface Dash {
  filtered: string
  empty: string
}
let dash: Dash

async function seedDash(request: APIRequestContext): Promise<Dash> {
  const boards = (await ok<{ data: { id: string; name: string }[] }>(await request.get(`${API}/dashboards`), 'boards')).data
  const templates = (await ok<{ data: { key: string; doc: Record<string, unknown> }[] }>(await request.get(`${API}/dashboards/templates`), 'templates')).data
  const doc = templates.find((t) => t.key === 'last-test-runs')!.doc
  const make = async (name: string, over: Record<string, unknown>): Promise<string> => {
    const have = boards.find((b) => b.name === name)?.id
    if (have) return have
    const created = await ok<{ data?: { id: string }; id?: string }>(await request.post(`${API}/dashboards`, { data: { name, doc: { ...doc, name, ...over } } }), `board ${name}`)
    return created.data?.id ?? created.id ?? ''
  }
  const filters = { pinned: 'verdict!=unstable', vars: [{ key: 'verdict', label: 'Verdict', multi: true }, { key: 'milestone', label: 'Milestone' }] }
  return { filtered: await make('Release filters', { filters }), empty: await make('Nothing yet', { widgets: [] }) }
}

// ── the measure ─────────────────────────────────────────────────────────

const CONTROLS = [
  'button',
  'a[href]',
  'input',
  'select',
  'textarea',
  'summary',
  '[role=button]',
  '[role=tab]',
  '[role=menuitem]',
  '[role=menuitemradio]',
  '[role=menuitemcheckbox]',
  '[role=switch]',
  '[role=checkbox]',
  '[role=option]',
  '[role=combobox]',
  '[role=slider]',
  '[role=treeitem]',
  '.n-base-selection',
  // a Test runs row opens the report by its own click: the row is the target
  'li[data-testrun]',
  // a dropdown menu's row carries no role (openspec fix-touch-floors-rest, K2)
  '.n-dropdown-option',
].join(',')

interface Reading {
  /** which OWED selectors the control matches */
  owed: string[]
  /** which PINS selectors it matches (J3) */
  pins: string[]
  name: string
  /** the painted box */
  w: number
  h: number
  /** where a tap lands: the walks' span from the centre */
  hitW: number
  hitH: number
  up: number
  cx: number
  cy: number
  icon: boolean
  exempt: '' | 'disabled' | 'link in a sentence' | 'its row opens the same page'
  /** of the 25 points inside the paint: how many answer another control, and whose */
  stolen: number
  by: string
  /** what answers one step past the hit's upper and lower edge */
  above: string
  below: string
}

/** runs in the page; `scope` a selector (the topmost match) or the document */
function readControls(arg: { sel: string; scope: string | null; owed: string[]; pins: string[] }): Reading[] {
  const root: ParentNode | undefined = arg.scope
    ? [...document.querySelectorAll(arg.scope)].filter((e) => e.getBoundingClientRect().width > 1).pop()
    : document
  if (!root) return []
  const found = [...root.querySelectorAll<HTMLElement>(arg.sel)]
  if (root instanceof HTMLElement && root.matches(arg.sel)) found.unshift(root)
  const nameOf = (e: Element): string => {
    const label = e.getAttribute('aria-label') || (e.textContent ?? '').replace(/\s+/g, ' ').trim() || e.getAttribute('title') || ''
    const cls = [...e.classList].filter((c) => !/^(is-|active$|on$)/.test(c)).slice(0, 3).join('.')
    return `${e.tagName.toLowerCase()}${cls ? '.' + cls : ''} "${label.slice(0, 32)}"`
  }
  /** a word a reader sees: not an off-screen or clipped-away label, and not
   *  a lone glyph (the pair pager's ‹ and › are icons, held 44 wide) */
  const seenWords = (el: Element): boolean => {
    const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
    for (let t = walker.nextNode(); t; t = walker.nextNode()) {
      const host = t.parentElement
      if (!host || !/[\p{L}\p{N}]/u.test(t.textContent ?? '')) continue
      const r = host.getBoundingClientRect()
      const s = getComputedStyle(host)
      if (r.width > 2 && r.height > 2 && s.visibility !== 'hidden' && s.clipPath === 'none') return true
    }
    return false
  }
  const out: Reading[] = []
  for (const el of found) {
    if (el instanceof HTMLInputElement && (el.type === 'hidden' || el.type === 'file')) continue
    if (el.parentElement?.closest('.n-base-selection')) continue
    if (el.closest('[inert],[aria-hidden=true]') && !el.matches('.n-base-selection')) continue
    const style = getComputedStyle(el)
    if (style.visibility === 'hidden' || style.pointerEvents === 'none') continue
    // inside a closed <details> a control keeps its boxes and is not drawn
    if (!el.checkVisibility()) continue
    // a keyboard fallback hidden by clip is no tap target
    let clipped = false
    for (let a: Element | null = el; a && !clipped; a = a.parentElement) clipped = getComputedStyle(a).clipPath === 'inset(50%)'
    if (clipped) continue
    // a checkbox's target is its label
    const label = el.matches('input[type=checkbox],input[type=radio]') ? el.closest('label') : null
    const target: HTMLElement = label ?? el
    if (target.getBoundingClientRect().width < 2 || target.getBoundingClientRect().height < 2) continue
    target.scrollIntoView({ block: 'center', inline: 'center' })
    const r = target.getBoundingClientRect()
    if (r.right <= 0 || r.bottom <= 0 || r.left >= innerWidth || r.top >= innerHeight) continue
    // a row's container covered by its own stretched child: the child speaks for it
    const covered = [...el.querySelectorAll(arg.sel)].some((c) => {
      const b = c.getBoundingClientRect()
      return b.width * b.height >= 0.9 * r.width * r.height
    })
    if (covered) continue
    // under an open layer (a sheet, a dialog): the reader cannot tap it
    const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
    const layer = top?.closest('[data-tor-layer]')
    if (layer && !layer.contains(el)) continue
    const own = (x: number, y: number): boolean => {
      const h = document.elementFromPoint(x, y)
      if (!h) return false
      if (h === el || (label && label.contains(h))) return true
      if (!el.contains(h)) return false
      const inner = h.closest(arg.sel)
      return !inner || inner === el || !el.contains(inner)
    }
    let cx = Math.round(r.left + r.width / 2)
    let cy = Math.round(r.top + r.height / 2)
    if (!own(cx, cy)) {
      // a wrapped link, or a control nested in the middle: the first owned point
      search: for (const q of [...target.getClientRects()]) {
        for (const f of [0.5, 0.1, 0.9]) {
          const x = Math.round(q.left + q.width * f)
          const y = Math.round(q.top + q.height / 2)
          if (own(x, y)) {
            ;[cx, cy] = [x, y]
            break search
          }
        }
      }
    }
    const reaches = own(cx, cy)
    const walk = (dx: number, dy: number): number => {
      let n = 0
      while (n < 60 && own(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    const up = reaches ? walk(0, -1) : 0
    const hitH = reaches ? up + walk(0, 1) + 1 : 0
    const hitW = reaches ? walk(-1, 0) + walk(1, 0) + 1 : 0
    // a link whose whole row opens the same page
    const href = el.getAttribute('href')
    let sameRow = false
    if (el.tagName === 'A' && href) {
      for (let a = el.parentElement; a && a !== document.body && !sameRow; a = a.parentElement) {
        if (!a.matches('li,tr')) continue
        const row = a.querySelector<HTMLElement>(':scope > a.tor-list-row-link')
        sameRow = !!row && row !== el && row.getAttribute('href') === href
      }
    }
    const prose =
      el.tagName === 'A' &&
      style.display === 'inline' &&
      [...(el.parentElement?.childNodes ?? [])].some((n) => n.nodeType === 3 && (n.textContent?.trim().length ?? 0) > 3)
    // the run's name in Test runs: the row's own click opens the same report
    sameRow ||= el.matches('li[data-testrun] a.ref')
    const exempt: Reading['exempt'] = el.matches(':disabled,[aria-disabled=true]')
      ? 'disabled'
      : prose
        ? 'link in a sentence'
        : sameRow
          ? 'its row opens the same page'
          : ''
    // 25 points inside the paint: none may answer a control that does not stand on this one
    let stolen = 0
    let by = ''
    for (const fx of [0.08, 0.3, 0.5, 0.7, 0.92]) {
      for (const fy of [0.08, 0.3, 0.5, 0.7, 0.92]) {
        const h = document.elementFromPoint(r.left + r.width * fx, r.top + r.height * fy)
        if (!h || h === el || el.contains(h) || (label && label.contains(h))) continue
        // a tap on a label is its control's tap: that control's box is what
        // stands on this one, or does not
        const other = (h.closest('label')?.control as HTMLElement | null | undefined) ?? h.closest<HTMLElement>(arg.sel)
        if (!other || other === el || other.contains(el)) continue
        const o = other.getBoundingClientRect()
        const nested = o.left >= r.left - 1 && o.right <= r.right + 1 && o.top >= r.top - 1 && o.bottom <= r.bottom + 1
        if (nested) continue
        stolen++
        by = nameOf(other)
      }
    }
    // the rail's labels are there, hidden for the eye: a rail item keeps its own width
    const box = el.matches('input[type=checkbox],input[type=radio]')
    const words = box ? !!label && seenWords(label) : el.matches('input,select,textarea,.n-base-selection,.nav-item') || seenWords(el)
    const past = (y: number): string => {
      const h = document.elementFromPoint(cx, y)
      return h ? nameOf(h) : 'nothing'
    }
    out.push({
      above: reaches ? past(cy - up - 1) : past(cy),
      below: reaches ? past(cy - up + hitH) : '',
      owed: arg.owed.filter((s) => el.matches(s)),
      pins: arg.pins.filter((s) => el.matches(s)),
      name: nameOf(el),
      w: Math.round(r.width * 10) / 10,
      h: Math.round(r.height * 10) / 10,
      hitW,
      hitH,
      up,
      cx,
      cy,
      icon: !words,
      exempt,
      stolen,
      by,
    })
  }
  return out
}

/** runs in the page: every drawn band sits on a control, on a control's
 *  label, or on an element that holds a control (R3: a band belongs to a
 *  control; an inert span's band takes its neighbours' taps, and the 25
 *  points of J2 cannot see it, for a point taken by an element outside
 *  `sel` is nobody's theft) */
function inertBands(arg: { sel: string }): string[] {
  const name = (e: Element): string => `${e.tagName.toLowerCase()}.${[...e.classList].join('.')}`
  const out: string[] = []
  for (const el of document.querySelectorAll<HTMLElement>('.tor-hit,.tor-hit-square')) {
    if (!el.checkVisibility()) continue
    const r = el.getBoundingClientRect()
    if (r.width < 2 || r.height < 2) continue
    const label = el.closest('label')
    if (el.matches(arg.sel) || (label && label.control) || el.querySelector(arg.sel)) continue
    out.push(name(el))
  }
  return out
}
// ── the owed list ───────────────────────────────────────────────────────

/** what this change does not cure, each with its owner (design: "Returned").
 *  A selector that matches a control that passes reds J1 */
const OWED: { sel: string; owner: string; at: string[] }[] = [
  // the conditions on the board's filter sheet, their + and their input:
  // the filter's own lot (openspec fix-touch-floors-rest, lot 3)
  ...['.tok-grip', '.tok.field', '.tok-editbtn', '.tok-xbtn'].map((sel) => ({
    sel,
    owner: 'fix-touch-floors-rest lot 3',
    at: ['dash-filter-sheet'],
  })),
  // at 390 the sheet's + and input answer 44 already
  ...['.tok.add', 'input.torf-input'].map((sel) => ({ sel, owner: 'fix-touch-floors-rest lot 3', at: ['dash-filter-sheet@820'] })),
  // returned: the defect's Test runs tab, its rows holding several small
  // controls that want a layout of their own. NOT DRAWN by the sweep's
  // state, so not listed though the same change owes them: the failed
  // feed's Retry (`.r-retry`), a row's attempts, retry count and
  // properties (`.r-attempt`, `.r-retrycount`, `.r-props-more`); and, on the
  // defect page's other surfaces, the split strip's cross (`.split-x`), the
  // confidence link (`.next-link`) and the driving defect's (`button.m-link`)
  ...['.r-seg-btn', '.r-quiet', '.r-gtoggle', '.r-run', '.r-expand', '.r-main'].map((sel) => ({
    sel,
    owner: 'fix-touch-floors-defect-runs',
    at: ['defect-testruns'],
  })),
]

/** J3 (R2): the painted boxes read at the base (88258110). `w` is pinned on
 *  the icon-only controls alone: a text control's width is the font's */
const PINS: { view: string; sel: string; h: number; w?: number; width?: number }[] = [
  { view: 'testruns', sel: '.theme-toggle', w: 30, h: 30, width: 820 },
  { view: 'testruns', sel: '.user-chip.anon', w: 32, h: 28, width: 820 },
  { view: 'testruns', sel: '.nav-info-btn', w: 32, h: 32, width: 820 },
  { view: 'testruns', sel: 'a.brand', w: 40, h: 36, width: 820 },
  { view: 'projects', sel: '.tor-btn.primary', h: 28 },
  { view: 'milestones', sel: '.tor-page-header-more', w: 26, h: 26, width: 390 },
  { view: 'board', sel: '.crumb-section.link', h: 27 },
  // fix-touch-floors-rest, lot 1, read at b89e212c: a banded control keeps
  // its paint, one that stands 44 wide keeps its height
  { view: 'board', sel: '.dtab-menu', h: 24, width: 820 },
  { view: 'board', sel: 'button.ctl', h: 28, width: 820 },
  { view: 'board', sel: '[data-testid="dashboard-edit"]', h: 28, width: 820 },
  { view: 'dash-more', sel: '.more-pin', h: 24 },
  { view: 'dash-filters', sel: 'button.chip', h: 28 },
  { view: 'dash-filter-sheet', sel: '[data-testid="filter-apply"]', h: 28 },
  { view: 'dash-manage', sel: '.dashboards .iconbtn', h: 26 },
  { view: 'dash-manage', sel: '.tpl-chip', h: 26 },
  { view: 'dash-manage-new', sel: '.new-pop .ghost', h: 30 },
  { view: 'dash-manage-new', sel: '.new-pop .primary', h: 30 },
  { view: 'dash-manage-delete', sel: '.confirm .danger', h: 24 },
  { view: 'dash-manage-delete', sel: '.confirm .ghost', h: 24 },
  { view: 'dash-zen', sel: '[data-testid="board-bare-fullscreen"]', h: 26 },
  { view: 'dash-focus', sel: '.focus-exit', h: 26 },
  // a phone draws no editor, so no verb
  { view: 'dash-empty', sel: '[data-testid="board-empty-edit"]', h: 21, width: 820 },
  { view: 'compare', sel: '.crumb-run-link', h: 27, width: 820 },
  { view: 'new-project', sel: '.tor-dlg-x', w: 28, h: 28 },
  { view: 'new-project', sel: '.dialog-actions .tor-btn', h: 28 },
  { view: 'testcase', sel: '[data-testid^="result-defect-links-detach-dfc"]', w: 34, h: 24 },
  { view: 'testcase-asked', sel: '.rdl-confirm .tor-btn', h: 24 },
  { view: 'history', sel: '.row-toggle', h: 20 },
  { view: 'history', sel: '.info-copy', w: 24, h: 24 },
  { view: 'failed-list', sel: '.state .retry', h: 34.5 },
  { view: 'failed-page', sel: '.rstate .retry', h: 33 },
  { view: 'signin', sel: '.login .primary', h: 34 },
  { view: 'signin-off', sel: '.login a.ghost', h: 30 },
  { view: 'toast', sel: '.toast-close', w: 16, h: 25 },
  { view: 'zen', sel: '.tor-zen-pill', h: 32 },
  // lot 2, read at c42c8784; a control that now stands 44 wide pins its height
  { view: 'report', sel: '.rp-search-tags', h: 24 },
  { view: 'report', sel: '.tree-menu-btn', h: 30, width: 820 },
  { view: 'report', sel: '.tree-rail-btn', h: 24, width: 820 },
  { view: 'report', sel: '.rp-sortbtn', h: 24, width: 820 },
  { view: 'report-defects', sel: '.rp-defects-all', h: 22.5 },
  { view: 'report-hide', sel: '.rp-btn', h: 30 },
  { view: 'report-switcher', sel: '.rs-scope', h: 20 },
  { view: 'report-switcher-filtered', sel: '.rs-mini:not(.rs-scope)', h: 20 },
  { view: 'report-switcher-filtered', sel: '.rs-filter-x', w: 22, h: 22 },
  { view: 'report-switcher-failed', sel: '.rs-mini:not(.rs-scope)', h: 20 },
  { view: 'history', sel: 'button.fchip', h: 24.8 },
  { view: 'history', sel: '.hkp-btn', h: 24.8 },
  { view: 'history', sel: '.cmp-btn', w: 24, h: 24 },
  { view: 'history', sel: 'a.row-link', h: 18 },
  { view: 'history-many-defects', sel: '.row-defects-more', h: 18 },
  { view: 'history-many-defects', sel: '.tor-eid-chip', h: 18 },
  { view: 'id-card', sel: '.tor-ec-open', h: 21 },
  { view: 'result', sel: '.shared-toggle', h: 24 },
  { view: 'external', sel: '.ext-open', h: 18 },
  { view: 'compare', sel: '.cv-zen', h: 26 },
  { view: 'compare', sel: '.cv-mode-btn', h: 24 },
  { view: 'compare', sel: '.cfb-chip', h: 24 },
  { view: 'compare', sel: '.rs-trigger', h: 24 },
  { view: 'compare-history', sel: '.cmv-zen', h: 26 },
  { view: 'compare-history', sel: '.msw-btn', h: 28 },
  { view: 'compare-history', sel: '.bt-trigger', h: 28 },
  { view: 'compare-history', sel: '.cmv-viewmode-btn', h: 24 },
  { view: 'compare-history', sel: '.cmv-hist-run', h: 19.5 },
  { view: 'compare-history', sel: '.ph-pager-btn', h: 24 },
  // lot 3, read at 561b6a24; a row that stands 44 tall of its own is not
  // pinned, and an icon that now stands 44 wide pins its height
  { view: 'milestones', sel: '.runlink', h: 16.2 },
  { view: 'milestones', sel: '.iconbtn.exp', h: 24 },
  { view: 'milestones', sel: '.menu-trigger', h: 24 },
  { view: 'milestones-census', sel: 'button.chip', h: 19 },
  { view: 'milestones-census', sel: '.casename', h: 18 },
  { view: 'milestones-census', sel: '.tor-eid-link', h: 12 },
  { view: 'case-metadata', sel: 'button.action', h: 28 },
  { view: 'case-metadata-edit', sel: 'button.action', h: 28 },
  { view: 'case-metrics', sel: '.ctab-open', h: 17 },
  { view: 'case-mute', sel: 'button.action', h: 32 },
  { view: 'case-activity', sel: '.ghost.more', h: 23, width: 820 },
  { view: 'case-comments', sel: '.reply-btn', h: 22 },
  { view: 'case-comments', sel: '.caction', h: 28 },
  { view: 'case-comments', sel: '.chev', w: 28, h: 28 },
  { view: 'case-comments', sel: '.cact', h: 18 },
  { view: 'case-comments', sel: '.mremove', h: 16 },
  { view: 'case-comments', sel: '.madd-btn', h: 28 },
  { view: 'case-links', sel: '.lt-typebtn', h: 22 },
  { view: 'case-links', sel: '.lt-btn', h: 28 },
  { view: 'case-links', sel: '.lt-iconbtn', h: 26 },
  { view: 'defect-overview', sel: '.ov-signature-link', h: 22.4 },
  { view: 'defect-overview', sel: '.ov-issue-link', h: 23.2 },
  { view: 'defect-overview', sel: '.info-history-item', h: 24, width: 820 },
  { view: 'defect-testcases', sel: '.dunlink', h: 20 },
  { view: 'defect-testcases', sel: '[data-testid="cases-mute-cases"]', h: 28 },
  { view: 'defect-testcases', sel: '[data-testid="link-case-open"]', h: 28 },
  { view: 'defect-links', sel: '.lks-typebtn', h: 22 },
  { view: 'defect-links', sel: '.lks-iconbtn', h: 26 },
  { view: 'defect-composer', sel: '.c-fmt', h: 25.5 },
  { view: 'defect-composer', sel: 'button.btn', h: 30 },
  { view: 'defect-pattern', sel: '.rxh-toggle', h: 24 },
  { view: 'defect-pattern', sel: '.crc-segbtn', h: 26 },
  { view: 'suggestion', sel: '.s-open', h: 22.4 },
  { view: 'testruns', sel: '.vt-btn', h: 26, width: 820 },
  { view: 'testruns', sel: 'button.csv', h: 32, width: 820 },
  { view: 'testcases', sel: '.quiet-toggle', h: 32, width: 820 },
  { view: 'testcases', sel: '.tor-pane-header-verb', w: 73, h: 28, width: 390 },
  { view: 'labels', sel: '.scopebtn', h: 33 },
  // About's health link: a block of Server since simplify-settings-sections
  { view: 'about', sel: '.about a', h: 21 },
  { view: 'preferences', sel: '.segmented button', h: 32 },
  { view: 'zen-defects', sel: '.bc-crumb', h: 21.5 },
  // the fix round, read at the reviewed tip 926e1f90 (none of these wore a
  // coarse rule before): the lot's single verbs, their boxes unchanged
  { view: 'defect-twins', sel: '.tverb', h: 24 },
  { view: 'defect-twins', sel: '.kcopy', h: 22 },
  { view: 'defect-twins', sel: '.tcheck input', w: 13, h: 13 },
  { view: 'defect-pattern-checked', sel: '.svp-merge', h: 24 },
  { view: 'defect-activity-failed', sel: '.a-more', h: 24.8 },
  { view: 'defect-notice', sel: '.notice-x', w: 26, h: 18 },
  { view: 'suggestion-confirm', sel: '.strip-link', h: 20.8 },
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

// ── the reads of a view ─────────────────────────────────────────────────

const short = (r: Reading): boolean => r.hitH < 44 || (r.icon && r.hitW < 44)
const told = (r: Reading): string => `${r.name}: paints ${r.w}x${r.h}, answers ${r.hitW}x${r.hitH}${r.icon ? ' (icon only)' : ''}, above ${r.above}, below ${r.below}`

const PAIRS = process.env.TOR_TF_PAIRS ?? ''
const DUMP = process.env.TOR_TF_DUMP ?? ''
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

interface Manifest {
  side: string
  commit: string
  shots: { name: string; sha256: string; axe: string[]; controls: string[]; extra?: unknown }[]
}

/** one shot, its axe read and its sweep table, into the side's manifest */
/** both sides of the pair read one instant, so a relative time is one text */
async function pinClock(page: Page): Promise<void> {
  if (process.env.TOR_TF_CLOCK) await page.clock.setFixedTime(Number(process.env.TOR_TF_CLOCK))
}

/** the shot and axe's reading of the screen as it was opened; the returned
 *  function writes the side's manifest once the sweep's table is known */
async function keep(page: Page, name: string, read?: { axe?: string[] }, target?: Locator): Promise<(readings: Reading[], extra?: unknown) => void> {
  if (!PAIRS) return () => {}
  mkdirSync(PAIRS, { recursive: true })
  await page.mouse.move(0, 0)
  const buf = await (target ?? page).screenshot({ animations: 'disabled', caret: 'hide' })
  writeFileSync(join(PAIRS, `${name}.png`), buf)
  // each finding names its rule, its count and its nodes' selectors (lot 1's UI review asked
  // the manifest for the node, not the count alone)
  const axe = (await new AxeBuilder({ page }).analyze()).violations.map(
    (v) => `${v.impact}:${v.id}(${v.nodes.length}) ${v.nodes.map((n) => n.target.join(' ')).join(' | ')}`,
  )
  if (read) read.axe = axe
  const write = (readings: Reading[], extra?: unknown): void => {
    const file = join(PAIRS, 'manifest.json')
    const manifest: Manifest = existsSync(file)
      ? (JSON.parse(readFileSync(file, 'utf8')) as Manifest)
      : { side: process.env.TOR_TF_SIDE ?? '', commit: process.env.TOR_TF_COMMIT ?? '', shots: [] }
    manifest.shots = manifest.shots.filter((s) => s.name !== name)
    manifest.shots.push({
      name,
      sha256: sha256(buf),
      axe,
      controls: readings.map((r) => `${r.name} box ${r.w}x${r.h} hit ${r.hitW}x${r.hitH}${r.exempt ? ` exempt: ${r.exempt}` : ''}`),
      extra,
    })
    writeFileSync(file, JSON.stringify(manifest, null, 1))
  }
  write([])
  return write
}

/** J3: the pinned boxes that moved, or a pin that read nothing */
function moved(readings: Reading[], pins: typeof PINS): string[] {
  const out: string[] = []
  for (const p of pins) {
    const hit = readings.filter((r) => r.pins.includes(p.sel))
    if (!hit.length) out.push(`${p.sel}: read nothing`)
    for (const r of hit) {
      if (Math.abs(r.h - p.h) > 0.6 || (p.w !== undefined && Math.abs(r.w - p.w) > 0.6)) out.push(`${r.name}: paints ${r.w}x${r.h}, the base ${p.w ?? '*'}x${p.h}`)
    }
  }
  return out
}

// ── the views ───────────────────────────────────────────────────────────

const settle = async (page: Page, ms = 500): Promise<void> => {
  await page.waitForLoadState('networkidle', { timeout: 3_000 }).catch(() => {})
  await page.waitForTimeout(ms)
}

async function visit(page: Page, url: string, ready: Locator): Promise<void> {
  await page.goto(url)
  await expect(ready.first()).toBeVisible()
  await settle(page)
}

const boom = { status: 500, contentType: 'application/json', body: '{"error":{"code":"internal","message":"boom"}}' }

/** the login plane, staged: the server here has none (auth=none) */
async function signInPlane(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/(me|auth\/sessions|auth\/login)$/, (route) =>
    route.fulfill({ status: 401, contentType: 'application/json', body: '{"error":{"code":"unauthorized","message":"sign in"}}' }),
  )
}

interface View {
  name: string
  open: (page: Page) => Promise<void>
  /** sweep this layer alone, not the document */
  scope?: string
  widths?: number[]
  /** this view stages a failure: no fetch guard */
  staged?: boolean
  /** a dropdown menu alone: its rows are controls by K2's reading, which
   *  its own cell pins (the sweep may read none without it) */
  menu?: boolean
}

const openCase = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/testcases/${world.caseId}`, page.locator('[data-testid^="result-defect-links-detach-"]'))
}

const openHistory = async (page: Page): Promise<void> => {
  await visit(page, `${RUNS}/${world.run}/report?tab=history#${world.rid}`, page.locator('[data-testid^="history-run-toggle-"]'))
}

const openNewProject = async (page: Page): Promise<void> => {
  await visit(page, '/projects', page.locator('.tor-list-row'))
  await page.getByRole('button', { name: 'New project' }).click()
  await expect(page.getByTestId('project-create-dialog')).toBeVisible()
  // a name, so Create is live
  await page.getByTestId('project-create-dialog').locator('input').first().fill('touch-floors-unmade')
  await settle(page, 300)
}

const openSignIn = async (page: Page): Promise<void> => {
  await signInPlane(page)
  await visit(page, '/login', page.getByRole('button', { name: 'Sign in' }))
  // filled, so Sign in is live
  for (const [i, field] of (await page.locator('.login input').all()).entries()) await field.fill(i ? 'a-password' : 'a-reader')
}

const openRunSort = async (page: Page): Promise<void> => {
  await visit(page, RUNS, page.getByTestId('testrun-sort-trigger'))
  await page.getByTestId('testrun-sort-trigger').click()
  await expect(page.getByTestId('testrun-sort-menu')).toBeVisible()
  await settle(page, 300)
}

const openDefectSort = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/defects`, page.getByTestId('registry-sort'))
  await page.getByTestId('registry-sort').click()
  await expect(page.getByTestId('registry-sort-dir-asc')).toBeVisible()
  await settle(page, 300)
}

const openFailedList = async (page: Page): Promise<void> => {
  await page.route(/\/api\/v1\/projects\/touchfloors\/testruns(\?|$)/, (route) => route.fulfill(boom))
  await visit(page, RUNS, page.getByRole('button', { name: 'Retry' }))
}

const openFailedPage = async (page: Page): Promise<void> => {
  await page.route(new RegExp(`/api/v1/projects/touchfloors/testcases/${world.caseId}/results(\\?|$)`), (route) => route.fulfill(boom))
  await visit(page, `${HOME}/testcases/${world.caseId}`, page.getByTestId('rstate-retry'))
}

/** a detach the server refuses: the toast, with its cross */
const openToast = async (page: Page): Promise<void> => {
  await page.route(/\/results\/[^/]+\/defects\/[^/]+$/, (route) => (route.request().method() === 'DELETE' ? route.fulfill(boom) : route.fallback()))
  await openCase(page)
  await page.locator('[data-testid^="result-defect-links-detach-dfc"]').first().click()
  await page.locator('[data-testid^="result-defect-links-detach-ok-"]').click()
  await expect(page.getByTestId('toast')).toBeVisible()
  await page.waitForTimeout(400)
}

/** the Milestones page with its two rows. The list shows the newest
 *  milestone first, so "Autumn release" is the LAST row and the row over
 *  it carries a "1 run" whose centred band the next row takes (D-1); the
 *  cell proves that order, or it proves nothing */
const openMilestones = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/milestones`, page.getByTestId(`milestone-row-${SECOND_MS}`))
  await expect(page.getByTestId(`milestone-row-${SECOND_MS}`).locator('.runlink'), 'a "1 run" stands in a row that is not the last').toBeVisible()
  await expect(page.locator('[data-testid^="milestone-row-"]').last(), 'the second milestone stands over "Autumn release"').toHaveAttribute('data-testid', 'milestone-row-Autumn release')
}

const VIEWS: View[] = [
  { name: 'projects', open: (p) => visit(p, '/projects', p.locator('.tor-list-row')) },
  { name: 'storage', open: (p) => visit(p, '/storage', p.locator('.tor-list-row')) },
  { name: 'space', open: (p) => visit(p, '/spaces/general', p.locator('.tor-list-row')) },
  { name: 'boards-manage', open: (p) => visit(p, `${HOME}/dashboards/manage`, p.getByText(BOARD)) },
  { name: 'board', open: (p) => visit(p, `${HOME}/dashboards/${world.board}`, p.locator('.crumb-section.link')) },
  { name: 'testruns', open: (p) => visit(p, RUNS, p.locator('.tor-list-row')) },
  { name: 'testcases', open: (p) => visit(p, `${HOME}/testcases`, p.locator('.tor-list-row')) },
  { name: 'defects', open: (p) => visit(p, `${HOME}/defects`, p.getByTestId('registry-sort')) },
  { name: 'milestones', open: openMilestones },
  { name: 'labels', open: (p) => visit(p, '/settings?scope=project&project=demo&section=labels', p.locator('[data-testid^="pk-"]')) },
  // About alone: the rest of Server is fix-touch-floors-settings'
  { name: 'about', open: (p) => visit(p, '/settings?scope=global&section=server', p.locator('.about a')), scope: '.about' },
  { name: 'testcase', open: openCase },
  {
    name: 'testcase-asked',
    open: async (p) => {
      await openCase(p)
      await p.locator('[data-testid^="result-defect-links-detach-dfc"]').first().click()
      await expect(p.locator('[data-testid="result-defect-links-detach-cancel"]')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'history', open: openHistory },
  { name: 'failed-list', open: openFailedList, staged: true },
  { name: 'failed-page', open: openFailedPage, staged: true },
  {
    name: 'signin',
    staged: true,
    open: openSignIn,
  },
  { name: 'signin-off', open: (p) => visit(p, '/login', p.getByText('Continue as anonymous')) },
  { name: 'new-project', open: openNewProject, scope: '[data-testid="project-create-dialog"]' },
  { name: 'sort-testruns', open: openRunSort, scope: '[data-tor-layer]' },
  { name: 'sort-defects', open: openDefectSort, scope: '[data-tor-layer]' },
  { name: 'toast', open: openToast, scope: '.toast-region', staged: true },
  { name: 'zen', open: (p) => visit(p, `${HOME}/dashboards/${world.board}?zen=1`, p.getByTestId('tor-zen-exit')), scope: '[data-testid="tor-zen-exit"]' },
  {
    name: 'compare',
    open: (p) => visit(p, `${RUNS}/${world.run}/compare?base=${world.prior}`, p.locator('nav[aria-label="Breadcrumb"]')),
  },
  {
    name: 'more-sheet',
    widths: [390],
    scope: '[data-tor-layer]',
    open: async (p) => {
      await visit(p, RUNS, p.getByTestId('bottom-bar'))
      await p.getByTestId('bottom-bar').getByRole('button', { name: /more/i }).click()
      await settle(p, 400)
    },
  },
]

// ── lot 2: the report, the result view, compare ─────────────────────────

const RV = '/spaces/general/projects/runview/testruns'
const TV = '/spaces/general/projects/testview/testruns'

const openReport = async (page: Page): Promise<void> => {
  await visit(page, `${RV}/${two.run}/report/`, page.getByTestId('quick-failures'))
  await expect(page.locator('[data-testid="results-tree-sidebar"] [role="treeitem"]').first()).toBeVisible()
  await settle(page, 300)
}

/** the switcher over a failed runs read: its rows kept, Retry offered over
 *  them (the J2 seam cell reads the first option's top rows here) */
const openSwitcherFailed = async (page: Page): Promise<void> => {
  await page.route(/\/testruns(\?|$)/, (route) => (route.request().resourceType() === 'fetch' ? route.fulfill(boom) : route.fallback()))
  await openReport(page)
  await page.getByTestId('run-switcher').first().click()
  await expect(page.getByTestId('run-switcher-retry')).toBeVisible()
  await settle(page, 400)
}

const openResult = async (page: Page, query = ''): Promise<void> => {
  await visit(page, `${TV}/${two.tvRun}/report/${query}#${two.tvRid}`, page.getByTestId('report-next'))
}

const layer = '[data-tor-layer]'

const openCompareHistory = async (page: Page): Promise<void> => {
  await visit(page, `/spaces/general/projects/testview/compare/history?run=${two.tvRun}&result=${two.tvRid}#${two.tvPriorRid}`, page.getByTestId('cmp-mode-switch'))
}

/** four defects on the failing run's attempts and on the run before it,
 *  staged on the wire (the world keeps its two): three chips and the "+1". On
 *  a phone the chips take a line of their own: the current run's ×2 stands
 *  under them, the prior run's compare square and run link over them */
const openManyDefects = async (page: Page): Promise<void> => {
  const defects = ['A', 'B', 'C', 'D'].map((c) => ({ id: `dfc_01J0000000000000000000000${c}`, state: 'open' }))
  await page.route(/\/api\/v1\/projects\/touchfloors\/testcases\/[^/]+\/results\?/, async (route) => {
    const res = await route.fetch()
    const body = (await res.json()) as { data: { testrun?: { id: string } }[] }
    await route.fulfill({ response: res, json: { ...body, data: body.data.map((h) => (h.testrun?.id === world.run || h.testrun?.id === world.prior ? { ...h, defects } : h)) } })
  })
  await openHistory(page)
  const row = page.getByTestId(`history-run-${world.run}`)
  await expect(row.getByTestId(`history-run-defects-more-${world.run}`)).toHaveText('+1')
  await settle(page, 300)
  if (page.viewportSize()!.width > 640) return
  // the wrap the cell is about is there, or the cell proves nothing
  const chip = (await row.locator('.tor-eid-btn').first().boundingBox())!
  const toggle = (await row.locator('.row-toggle').boundingBox())!
  expect(toggle.y, 'the ×2 stands under the chips').toBeGreaterThanOrEqual(chip.y + chip.height)
  const before = page.getByTestId(`history-run-${world.prior}`)
  const link = (await before.locator('a.row-link').boundingBox())!
  const under = (await before.locator('.tor-eid-btn').first().boundingBox())!
  expect(under.y, 'the prior run\'s chips stand under its link').toBeGreaterThanOrEqual(link.y + link.height)
  // the gap parts lines that are drawn: the empty dims' line takes none
  for (const r of [row, before]) {
    const box = (await r.boundingBox())!
    const meta = (await r.locator('.row-meta').boundingBox())!
    expect(box.y + box.height - (meta.y + meta.height), 'no blank line under the date').toBeLessThanOrEqual(4)
  }
}

const LOT2_VIEWS: View[] = [
  { name: 'report', open: openReport },
  {
    name: 'report-filtered',
    open: async (p) => {
      await openReport(p)
      // the defect filter: the flat list, its own sort trigger and Clear
      await p.getByTestId('quick-defect').click()
      await expect(p.getByTestId('quick-clear')).toBeVisible()
      await settle(p, 400)
    },
  },
  {
    name: 'report-menu',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('report-menu').click()
      await settle(p, 300)
    },
  },
  {
    name: 'report-hide',
    scope: '[data-testid="hide-confirm-dialog"]',
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('report-menu').click()
      await p.getByTestId('menu-hide').click()
      await expect(p.getByTestId('hide-cancel')).toBeVisible()
      await settle(p, 300)
    },
  },
  {
    name: 'report-tags',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('report-tags-btn').click()
      await settle(p, 400)
    },
  },
  {
    name: 'report-switcher',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('run-switcher').first().click()
      await expect(p.locator('.rs-scope')).toBeVisible()
      await settle(p, 400)
    },
  },
  {
    // a typed filter nothing matches: the state line's Clear filter, the
    // field's cross, and Only ref under them
    name: 'report-switcher-filtered',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('run-switcher').first().click()
      await p.getByTestId('run-switcher-filter').fill('nothing-matches-this')
      await expect(p.getByTestId('run-switcher-clear')).toBeVisible()
      await settle(p, 400)
    },
  },
  {
    // the runs list answers 500: the switcher keeps its rows and offers Retry
    name: 'report-switcher-failed',
    scope: layer,
    staged: true,
    open: openSwitcherFailed,
  },
  {
    name: 'report-defects',
    open: (p) => visit(p, `${RV}/${two.run}/report/#tab=defects`, p.getByTestId('run-defects-all')),
  },
  { name: 'result', open: (p) => openResult(p) },
  { name: 'result-retries', open: (p) => visit(p, `${TV}/${two.tvRun}/report?tab=retries#${two.tvRid}`, p.locator('[data-testid^="history-run-"], .rows .row')) },
  {
    name: 'id-card',
    scope: layer,
    open: async (p) => {
      await openHistory(p)
      await p.locator('.rows .tor-eid-btn:visible').first().click()
      await expect(p.locator(layer).getByText('Open in Defects').last()).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'result-history', open: (p) => visit(p, `${TV}/${two.tvRun}/report?tab=history#${two.tvRid}`, p.locator('.cmp-btn')) },
  {
    name: 'result-trace',
    open: (p) => visit(p, `/spaces/general/projects/demo/testruns/${two.traceRun}/report/#${two.traceRid}`, p.getByText(/more lines/)),
  },
  {
    name: 'result-defects',
    open: async (p) => {
      await visit(p, `${RV}/${two.run}/report/?tab=defects#${two.sugRid}`, p.locator('.rdt-sug .rdt-row:visible'))
      await p.locator('.rdt-sug .rdt-row:visible').click()
      await expect(p.getByTestId('result-defects-suggestion-detail')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'external', open: (p) => visit(p, `${TV}/${two.tvRun}/report/external/${two.tvRid}`, p.locator('.ext-open')) },
  { name: 'compare-run', open: (p) => visit(p, `${TV}/${two.tvRun}/compare?base=${two.tvPrior}`, p.locator('.clist-row')) },
  { name: 'compare-history', open: openCompareHistory },
  {
    name: 'compare-base',
    scope: layer,
    open: async (p) => {
      await openCompareHistory(p)
      await p.getByTestId('cmp-base-trigger').click()
      await settle(p, 400)
    },
  },
  {
    name: 'compare-attachments',
    open: async (p) => {
      await openCompareHistory(p)
      await p.locator('.attsec-toggle').click()
      await expect(p.locator('.pair-toggle').first()).toBeVisible()
      await settle(p, 500)
    },
  },
  {
    name: 'compare-defect',
    open: (p) => visit(p, `${HOME}/defects/${two.defect}/compare`, p.getByTestId('cmp-mode-switch')),
  },
  {
    name: 'compare-matrix',
    open: (p) => visit(p, `/spaces/general/projects/testview/compare/matrix?run=${two.tvRun}&result=${two.tvRid}`, p.getByTestId('cmp-mode-switch')),
  },
  { name: 'history-many-defects', open: openManyDefects },
]

VIEWS.push(...LOT2_VIEWS)

// ── lot 3: Milestones, the test case, a defect, the heads, the strips ───

const CASE = (): string => `${HOME}/testcases/${world.caseId}`
const DEFECT = (): string => `${HOME}/defects/${two.defect}`

const openCensus = async (page: Page): Promise<void> => {
  await openMilestones(page)
  await page.getByTestId('milestone-expand-Autumn release').click()
  await expect(page.locator('.census-table a.casename').first()).toBeVisible()
  // the alias chip stands under the filter chips (D-2), or the cell proves nothing
  await expect(page.locator('.census-aliases .chip'), 'the census draws its alias').toHaveText(ALIAS_MS)
  await settle(page, 300)
}

/** a defect page opened on one of its tabs. The tab is ASSERTED: a disabled
 *  tab falls back to Overview in silence, and a sweep of the Overview under
 *  the tab's name measures the wrong verbs (D-4). Below 1024 the tab sits
 *  in the strip or in its More menu */
async function openDefectTab(page: Page, href: string, tab: string, label: string, ready: Locator): Promise<void> {
  await visit(page, `${href}?tab=${tab}`, ready)
  const strip = page.locator(`[data-testid="detail-tab-${tab}"][aria-selected="true"]`)
  // the active tab inside the More menu: the menu's items render when it
  // opens, so the closed menu is read by its trigger, which shows their label
  const more = page.locator('[data-testid="detail-tabs-more"].is-active .tab-label')
  if (await strip.count()) await expect(strip, `${tab} is the tab the page shows`).toHaveCount(1)
  else await expect(more, `${tab} sits in the More menu and is the tab the page shows`).toHaveText(label)
}

/** the defect's Overview: its two issue chips. At 390 they wrap, so the one
 *  stands under the other's band (D-3); the cell proves the wrap */
const openDefectOverview = async (page: Page): Promise<void> => {
  await visit(page, DEFECT(), page.getByTestId('defect-title'))
  await expect(page.locator('.ov-issues .ov-issue-link')).toHaveCount(2)
  if (page.viewportSize()!.width > 640) return
  const tops = await page.locator('.ov-issues .ov-issue-link').evaluateAll((els) => els.map((e) => e.getBoundingClientRect().top))
  expect(tops[1], 'the second issue chip wraps under the first').toBeGreaterThanOrEqual(tops[0]! + 20)
}

/** two members, staged (the server here has no users): their rows carry the
 *  role select and the remove cross */
const stageMembers = async (page: Page): Promise<void> => {
  const member = (userId: string, role: string) => ({ userId, role, displayName: userId, login: userId, addedAt: Date.now() })
  await page.route(/\/testcases\/[^/]+\/members(\?|$)/, (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [member('ada', 'reviewer'), member('lin', 'watcher')] }) }),
  )
}

const openComments = async (page: Page): Promise<void> => {
  await stageMembers(page)
  await visit(page, `${CASE()}?tab=comments`, page.locator('[data-comment]'))
  await expect(page.locator('[data-member]').first()).toBeVisible()
  // a draft, so Comment is live
  await page.getByTestId('comment-composer-input').fill('seen again')
}

/** the defect's quiet line: a change made elsewhere lands while the page is
 *  open. It dwells 6 s, so nothing waits long after it. The shot waits for
 *  the ONE pill and the category the second edit wrote: the state pill
 *  crossfades on each change heard, and a shot in flight reads two pills
 *  and the facts line shoved aside (the UI review's F-7) */
const openDefectChanged = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/defects/${three.other}`, page.getByTestId('defect-title'))
  await page.waitForTimeout(500)
  // there and back: two changes to hear, and the defect stays as it was
  for (const category of ['env', 'product']) {
    const res = await page.request.patch(`${API}/defects/${three.other}`, { data: { category } })
    expect(res.ok(), `edit the defect: ${res.status()}`).toBe(true)
  }
  await expect(page.getByTestId('defect-updated-line')).toBeVisible()
  await expect(page.getByTestId('state-pill')).toHaveCount(1)
  await expect(page.locator('.dhead-info')).toContainText('product')
}

/** the pattern editor open with a draft, so its verbs are live (the lot's
 *  `defect-pattern` view; the server check rides on it) */
const openPatternEditor = async (page: Page): Promise<void> => {
  await openDefectTab(page, DEFECT(), 'signature', 'Signature', page.locator('.pat-toggle'))
  // the disclosure remembers its state in the session: on a page that opened
  // it before, a click would close it
  if ((await page.locator('.pat-toggle').getAttribute('aria-expanded')) !== 'true') await page.locator('.pat-toggle').click()
  await expect(page.getByTestId('pattern-helper-toggle')).toBeVisible()
  await page.getByTestId('pattern-helper-toggle').click()
  // a draft in the message field: an empty one leaves the editor's verbs
  // disabled, which the walk exempts
  await page.getByTestId('pattern-editor').locator('textarea.rxf-ta').first().fill('declined')
  await settle(page, 800)
}

/** the signature tab's twins and claims, staged on the wire (the runview
 *  project's confirmed defect: it has a signature, so the key facts and
 *  their claimed shapes draw; a defect made by hand has none): the detail
 *  answer gains a root-cause group of two defects, and the fingerprint
 *  registry two claims beside the defect's own shape */
const RUNVIEW_DEFECT = (): string => `/spaces/general/projects/runview/defects/${three.runs}`
const stageSignature = async (page: Page): Promise<void> => {
  const twin = (n: number): Record<string, unknown> => ({
    id: `dfc_01J0000000000000000000000T${n}`,
    title: `AssertionError: expected 200 but was 40${n}`,
    state: 'known',
    occurrences: 2,
    caseCount: 1,
  })
  const defect = three.runs
  await page.route(new RegExp(`/defects/${defect}(\\?|$)`), async (route) => {
    // the page's own address ends the same way: the detail read alone is answered
    if (!['fetch', 'xhr'].includes(route.request().resourceType())) return route.fallback()
    const res = await route.fetch()
    const body = (await res.json()) as { data: Record<string, unknown> }
    await route.fulfill({
      response: res,
      json: { ...body, data: { ...body.data, rootCauseGroup: { key: 'staged', defects: [twin(1), twin(2)], defectTotal: 2, openSuggestions: 0, openSuggestionOccurrences: 0 } } },
    })
  })
  await page.route(new RegExp(`/defects/${defect}/fingerprints(\\?|$)`), (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        data: [
          { fingerprint: 'a'.repeat(64), defectId: three.runs, source: 'confirm-into', createdBy: 'anonymous', createdAt: Date.now(), seedResultId: world.rid, sampleMessage: 'AssertionError: expected 402, got 500' },
          { fingerprint: 'b'.repeat(64), defectId: three.runs, source: 'defect-merge', createdBy: 'anonymous', createdAt: Date.now(), sampleMessage: 'AssertionError: the card was declined twice' },
          { fingerprint: 'c'.repeat(64), defectId: three.runs, source: 'confirm-into', createdBy: 'anonymous', createdAt: Date.now(), own: true },
        ],
      }),
    }),
  )
}

const LOT3_VIEWS: View[] = [
  { name: 'milestones-census', open: openCensus },
  {
    name: 'milestones-menu',
    scope: layer,
    open: async (p) => {
      await openMilestones(p)
      await p.getByTestId('milestone-menu-Autumn release').click()
      await expect(p.getByRole('menuitem', { name: 'Rename…' })).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'case-metadata', open: (p) => visit(p, `${CASE()}?tab=metadata`, p.getByTestId('case-description-edit')) },
  {
    name: 'case-metadata-edit',
    open: async (p) => {
      await visit(p, `${CASE()}?tab=metadata`, p.getByTestId('case-description-edit'))
      await p.getByTestId('case-description-edit').click()
      await expect(p.getByTestId('case-description-md-write')).toBeVisible()
      // changed, so Save is live
      await p.getByTestId('case-description-md-input').fill('An expired card is refused; the basket is kept.')
      await settle(p, 300)
    },
  },
  { name: 'case-metrics', open: (p) => visit(p, `${CASE()}?tab=metrics`, p.locator('.ctab-open')) },
  {
    name: 'case-mute',
    open: async (p) => {
      await visit(p, CASE(), p.getByTestId('case-head'))
      await p.getByTestId('case-actions').click()
      await p.getByRole('menuitem', { name: /^Mute/ }).click()
      await expect(p.getByTestId('mute-form')).toBeVisible()
      await p.getByTestId('mute-reason').fill('the sandbox is down')
      await settle(p, 300)
    },
  },
  { name: 'case-activity', open: (p) => visit(p, `${CASE()}?tab=activity`, p.getByTestId('case-activity-tab')) },
  { name: 'case-requirements', open: (p) => visit(p, `${CASE()}?tab=requirements`, p.getByTestId('case-requirements-panel')) },
  { name: 'case-comments', open: openComments },
  {
    name: 'case-comments-reply',
    open: async (p) => {
      await openComments(p)
      await p.locator('[data-testid^="thread-reply-"]').first().click()
      await expect(p.locator('[data-testid^="reply-post-"]')).toBeVisible()
      await p.locator('[data-testid^="reply-editor-"][data-testid$="-input"]').fill('seen')
      await settle(p, 300)
    },
  },
  {
    name: 'case-links',
    open: async (p) => {
      await visit(p, `${CASE()}?tab=links`, p.locator('.lt-row'))
      // a URL, so Link is live
      await p.getByTestId('case-links-url').fill('https://example.com/shop/issues/119')
    },
  },
  { name: 'defect-overview', open: openDefectOverview },
  {
    name: 'defect-more',
    scope: '.dmenu-list',
    open: async (p) => {
      await visit(p, DEFECT(), p.getByTestId('defect-title'))
      await p.getByTestId('defect-more-menu').locator('summary').first().click()
      await settle(p, 300)
    },
  },
  // THE TAB IS THE ONE SWEPT: the runview project's confirmed defect has
  // occurrences, so its Test runs tab is enabled (the touchfloors defect's
  // is not: its page fell back to Overview, and the sweep under this name
  // read the Overview's verbs, D-4). The tab's own verbs stand on OWED with
  // their owner; this view measures the page's verbs around them
  {
    name: 'defect-testruns',
    open: (p) => openDefectTab(p, `/spaces/general/projects/runview/defects/${three.runs}`, 'testruns', 'Test runs', p.getByTestId('runs-tab')),
  },
  { name: 'defect-testcases', open: (p) => openDefectTab(p, DEFECT(), 'testcases', 'Test cases', p.locator('.dcase-link')) },
  {
    name: 'defect-link-case',
    open: async (p) => {
      await visit(p, `${DEFECT()}?tab=testcases`, p.getByTestId('link-case-open'))
      await p.getByTestId('link-case-open').click()
      await p.locator('.dlink-search').fill('session')
      await expect(p.locator('.dlink-row').first()).toBeVisible()
      await settle(p, 300)
    },
  },
  {
    name: 'defect-links',
    open: async (p) => {
      await openDefectTab(p, DEFECT(), 'links', 'Links', p.locator('.lks-row'))
      await p.getByTestId('links-url-input').fill('https://example.com/shop/issues/205')
    },
  },
  {
    name: 'defect-composer',
    scope: '[data-testid="issue-composer"]',
    open: async (p) => {
      await visit(p, `${DEFECT()}?tab=links`, p.getByTestId('links-compose'))
      await p.getByTestId('links-compose').click()
      await expect(p.getByTestId('composer-format-markdown')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'defect-signature', open: (p) => openDefectTab(p, DEFECT(), 'signature', 'Signature', p.locator('.pat-toggle')) },
  {
    name: 'defect-pattern',
    open: openPatternEditor,
  },
  // the same editor after "Check on server", its answer staged on the wire:
  // two failures of another defect would also match, so the preview draws
  // its Merge verb (D-5: no seed makes the server say so)
  {
    name: 'defect-pattern-checked',
    open: async (p) => {
      await p.route(new RegExp(`/defects/${two.defect}/pattern/preview$`), (route) =>
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              wouldDetach: { count: 0, sampleRids: [] },
              wouldAbsorb: { count: 0, sampleRids: [] },
              wouldAlsoMatch: { count: 2, defects: 1, sampleRids: [world.rid] },
            },
          }),
        }),
      )
      await openPatternEditor(p)
      await p.getByTestId('pattern-check-server').click()
      await expect(p.getByTestId('pattern-nudge-merge')).toBeVisible()
      await settle(p, 500)
    },
  },
  // the signature tab's own verbs, staged on the wire (no seed makes them):
  // two root-cause twins (the 36 px rows: the checkbox, "Merge here"), a
  // claimed shape (its Remove), and the rows' bar once one twin is picked
  {
    name: 'defect-twins',
    open: async (p) => {
      await stageSignature(p)
      await openDefectTab(p, RUNVIEW_DEFECT(), 'signature', 'Signature', p.getByTestId('signature-fingerprint-claim-remove'))
      await expect(p.locator('.trow')).toHaveCount(2)
      // one twin picked: the rows' bar draws its two verbs
      await p.locator('.trow .tcheck label').first().click()
      await expect(p.getByTestId('root-cause-fast-merge')).toBeVisible()
      await settle(p, 300)
    },
  },
  // the activity feed fails: its line offers Retry (D-5)
  {
    name: 'defect-activity-failed',
    scope: '[data-testid="activity-tab"]',
    staged: true,
    open: async (p) => {
      await p.route(new RegExp(`/defects/${two.defect}/activity\\?`), (route) => route.fulfill(boom))
      await openDefectTab(p, DEFECT(), 'activity', 'Activity', p.getByRole('button', { name: 'Retry' }))
      await settle(p, 300)
    },
  },
  // a tracker's refusal (staged: this server has no tracker): the issue
  // notice and its cross (D-5)
  {
    name: 'defect-notice',
    scope: '[data-testid="issue-create-notice"]',
    staged: true,
    open: async (p) => {
      await p.route(new RegExp(`/projects/touchfloors/trackers$`), (route) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: { trackers: [{ name: 'Staged', enabled: true }] } }) }),
      )
      await p.route(new RegExp(`/defects/${two.defect}/issues/create$`), (route) =>
        route.fulfill({
          status: 409,
          contentType: 'application/json',
          body: JSON.stringify({ error: { code: 'tracker-refused', message: 'The tracker refused the issue.', guidance: 'File it by hand, then link it here.' } }),
        }),
      )
      await visit(p, DEFECT(), p.getByTestId('defect-title'))
      await expect(p.getByRole('menuitem', { name: 'Create in Staged' })).toHaveCount(0)
      await p.getByTestId('defect-more-menu').locator('summary').first().click()
      await p.getByTestId('create-issue-menu').click()
      await p.getByTestId('create-issue-Staged').click()
      await expect(p.getByTestId('issue-create-notice')).toBeVisible()
      await settle(p, 300)
    },
  },
  // a suggestion with two occurrences confirms through the strip, whose
  // quiet link opens the pattern editor (D-5)
  {
    name: 'suggestion-confirm',
    open: async (p) => {
      await visit(p, `/spaces/general/projects/runview/defects?s=${three.confirmable}`, p.getByTestId('defect-view'))
      await p.getByRole('button', { name: 'Confirm', exact: true }).click()
      await expect(p.getByTestId('queue-confirm-strip')).toBeVisible()
      await expect(p.getByTestId('queue-confirm-strip-edit-pattern')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'defect-activity', open: (p) => openDefectTab(p, DEFECT(), 'activity', 'Activity', p.getByTestId('activity-tab')) },
  { name: 'defect-changed', open: openDefectChanged },
  { name: 'suggestion', open: (p) => visit(p, `/spaces/general/projects/runview/defects?s=${three.suggestion}`, p.getByTestId('defect-view')) },
  {
    name: 'defects-select',
    open: async (p) => {
      await visit(p, `${HOME}/defects`, p.getByTestId('registry-select'))
      await p.getByTestId('registry-select').click()
      await expect(p.locator('.reg-row .checkbox, .reg .checkbox').first()).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'preferences', open: (p) => visit(p, '/preferences/appearance', p.getByTestId('pref-theme')) },
  // zen draws the registry's own crumb row (the shell's top bar is hidden)
  { name: 'zen-defects', open: (p) => visit(p, `${HOME}/defects?zen=1`, p.locator('.rl-crumbbar a').first()) },
]

VIEWS.push(...LOT3_VIEWS)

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

VIEWS.push(...SETTINGS_VIEWS)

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

VIEWS.push(...SETTINGS_ROUND_VIEWS)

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

/** the labels section's wires: the version label's two planes (the global
 *  runtime list carries the key: lot 1's stage of that list stands under),
 *  the kinds (two tables read them; a PUT answers the merged row, so a tap
 *  in an offer's band shows), the property keys */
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

VIEWS.push(...SETTINGS_LOT2_VIEWS)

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

VIEWS.push(...PREF_VIEWS)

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

VIEWS.push(...LOT3S_VIEWS)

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

VIEWS.push(...LOT5_VIEWS)

// ── fix-touch-floors-rest, lot 1: the boards, read ──────────────────────
// the board with its sheets, menus and questions open, Manage, the new
// popover, the delete question, the filter bar and its sheets, the bare
// header, zen, focus and the empty board

const BOARDS = (): string => `${HOME}/dashboards`
const openBoard = async (page: Page, query = '', id = world.board): Promise<void> => {
  await visit(page, `${BOARDS()}/${id}${query}`, page.getByTestId('board-header').or(page.getByTestId('tor-zen-exit')))
  // the grid's widgets arrive after the header
  await settle(page, 300)
}
/** the board that declares filters, one condition and a time range applied */
const openFiltered = (page: Page): Promise<void> => openBoard(page, '?filter=verdict%3D%3Dfailed&from=1798000000000', dash.filtered)
const openManage = (page: Page): Promise<void> => visit(page, `${BOARDS()}/manage`, page.locator('.tpl-chip'))
const act = async (page: Page, control: Locator, opens: Locator): Promise<void> => {
  await control.click()
  await expect(opens.first()).toBeVisible()
  await settle(page, 400)
}
const layerOf = (page: Page): Locator => page.locator('[data-tor-layer]')
const menuRows = (page: Page): Locator => page.locator('.n-dropdown-menu .n-dropdown-option')
const MENU = '.n-dropdown-menu'

const DASH_VIEWS: View[] = [
  {
    name: 'dash-more',
    scope: layer,
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId('dashboard-more-trigger'), p.getByTestId('more-search'))
      await p.getByTestId('more-search').fill('e')
      await expect(p.getByTestId('more-search-clear')).toBeVisible()
    },
  },
  {
    name: 'dash-tab-menu',
    widths: [820],
    scope: MENU,
    menu: true,
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId(`tab-menu-${world.board}`), menuRows(p))
    },
  },
  {
    name: 'dash-refresh-menu',
    widths: [820],
    scope: MENU,
    menu: true,
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId('board-refresh'), menuRows(p))
    },
  },
  {
    name: 'dash-widget-menu',
    scope: MENU,
    menu: true,
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId('widget-menu-w5'), menuRows(p))
    },
  },
  { name: 'dash-filters', open: openFiltered },
  {
    name: 'dash-filter-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-adhoc-trigger'), p.getByTestId('filter-apply'))
    },
  },
  {
    name: 'dash-time-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-time-trigger'), p.getByTestId('filter-time-24h'))
    },
  },
  {
    name: 'dash-var-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-var-verdict'), layerOf(p).locator('.var-opt'))
    },
  },
  {
    name: 'dash-token-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-var-milestone'), p.getByTestId('filter-var-pop-milestone'))
    },
  },
  {
    name: 'dash-group-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('board-group-by-add'), p.getByRole('dialog', { name: 'Pick a grouping field' }))
    },
  },
  { name: 'dash-manage', open: openManage },
  {
    name: 'dash-manage-menu',
    scope: MENU,
    menu: true,
    open: async (p) => {
      await openManage(p)
      await act(p, p.getByTestId(`row-menu-${world.board}`), menuRows(p))
    },
  },
  {
    name: 'dash-manage-new',
    scope: layer,
    open: async (p) => {
      await openManage(p)
      await act(p, p.getByTestId('new-dashboard'), p.getByTestId('new-dashboard-popover'))
      await p.getByTestId('new-dashboard-name').fill('Nightly health')
    },
  },
  {
    name: 'dash-manage-delete',
    open: async (p) => {
      await openManage(p)
      await act(p, p.getByTestId(`row-menu-${world.board}`), menuRows(p))
      await act(p, menuRows(p).filter({ hasText: 'Delete' }), p.getByTestId(`confirm-delete-${world.board}`))
    },
  },
  { name: 'dash-zen', open: async (p) => visit(p, `${BOARDS()}/${world.board}?zen=1`, p.getByTestId('board-bare-fullscreen')) },
  { name: 'dash-focus', open: async (p) => openBoard(p, '?focus=w5') },
  { name: 'dash-focus-missing', open: async (p) => openBoard(p, '?focus=nothing') },
  { name: 'dash-empty', open: async (p) => openBoard(p, '', dash.empty) },
  {
    // the unsaved question: a dirty draft left by a tab
    name: 'dash-leave',
    widths: [820],
    scope: '[data-testid="unsaved-confirm"]',
    open: async (p) => {
      await visit(p, `${BOARDS()}/${world.board}/edit`, p.getByTestId('settings-var-add'))
      await p.getByTestId('settings-var-add').click()
      await act(p, p.getByTestId(`tab-${dash.empty}`), p.getByTestId('unsaved-confirm'))
    },
  },
]

VIEWS.push(...DASH_VIEWS)

// ── J1 and J2 ───────────────────────────────────────────────────────────

async function coarse(page: Page): Promise<void> {
  expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the pointer is coarse').toBe(true)
}

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const view of VIEWS) {
      if (view.widths && !view.widths.includes(size.width)) continue
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`J1 J2 @pair ${view.name} ${theme} ${size.width}`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await view.open(page)
          await coarse(page)
          const pinned = PINS.filter((p) => p.view === view.name && (p.width ?? size.width) === size.width)
          const owedHere = OWED.filter((o) => o.at.includes(view.name) || o.at.includes(`${view.name}@${size.width}`))
          const arg = { sel: CONTROLS, scope: view.scope ?? null, owed: owedHere.map((o) => o.sel), pins: pinned.map((p) => p.sel) }
          // THE SHOT COMES FIRST: the base's cell reds, and a walk scrolls
          if (PAIRS && BOARD_VIEW.test(view.name)) await page.evaluate(pinStamp)
          const table = await keep(page, `${view.name}-${theme}-${size.width}`)
          const readings = await page.evaluate(readControls, arg)
          if (DUMP && theme === 'light') appendFileSync(DUMP, JSON.stringify({ view: view.name, width: size.width, readings }) + '\n')
          table(readings, PAIRS && BOARD_VIEW.test(view.name) ? await page.evaluate(readInk, CONTROLS) : undefined)
          if (!view.staged) clean(`${view.name} ${size.width}`)
          // one theme asserts: the geometry is the same in both
          if (theme === 'dark') return
          // R6 (lot 2): the heads under an h2 are h3 on the detection policy's screens, and axe's heading-order is gone
          if (view.name.startsWith('set-detection')) {
            const rules = (await new AxeBuilder({ page }).analyze()).violations.map((v) => v.id)
            expect(rules, `${view.name} ${size.width}: no heading out of order`).not.toContain('heading-order')
          }
          if (!view.menu) expect(readings.length, `${view.name}: the sweep read controls`).toBeGreaterThan(0)
          const live = readings.filter((r) => !r.exempt)
          expect
            .soft(
              live.filter((r) => short(r) && !r.owed.length).map(told),
              `J1 ${view.name} ${size.width}: under the floor and on nobody's list`,
            )
            .toEqual([])
          // an entry whose every match here passes (or matches nothing) is stale
          const stale = owedHere.filter((o) => !live.some((r) => r.owed.includes(o.sel) && short(r))).map((o) => `${o.sel} (${o.owner})`)
          expect.soft(stale, `J1 ${view.name} ${size.width}: listed as owed, but it passes`).toEqual([])
          expect
            .soft(
              live.filter((r) => r.stolen && !r.owed.length).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`),
              `J2 ${view.name} ${size.width}: a neighbour takes a point of the paint`,
            )
            .toEqual([])
          expect.soft(await page.evaluate(inertBands, { sel: CONTROLS }), `J1 ${view.name} ${size.width}: a band on something that is no control`).toEqual([])
          expect.soft(moved(readings, pinned), `J3 ${view.name} ${size.width}: the painted box is the base's`).toEqual([])
        })
      }
    }

    // F-1 (the UI review of lot 3): the segmented switch on ONE line and
    // inside its row. At 820 "Follow system" wrapped in its 32 px segment
    // and, the clip box let go, painted over the border and past the row
    test(`J1 ${size.width}: the segmented switch stays on one line inside its row`, async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await visit(page, '/preferences/appearance', page.getByTestId('pref-theme'))
      await coarse(page)
      // a label's lines: one client rect per line of its text (the band's
      // ::before reaches below the button and would feed scrollHeight)
      const read = await page.evaluate(() => {
        const lines = (b: HTMLElement): number => {
          const range = document.createRange()
          range.selectNodeContents(b)
          return new Set([...range.getClientRects()].filter((q) => q.width > 1 && q.height > 1).map((q) => Math.round(q.top))).size
        }
        return [...document.querySelectorAll<HTMLElement>('.segmented')].map((s) => {
          const r = s.getBoundingClientRect()
          const row = s.closest('.setting-row')!.getBoundingClientRect()
          return {
            label: s.getAttribute('aria-label') ?? '',
            wraps: [...s.querySelectorAll('button')].filter((b) => lines(b) > 1).length,
            inside: r.left >= row.left - 0.5 && r.right <= row.right + 0.5 && r.top >= row.top - 0.5 && r.bottom <= row.bottom + 0.5,
          }
        })
      })
      expect(read.length).toBeGreaterThan(0)
      expect(
        read.filter((s) => s.wraps || !s.inside).map((s) => `${s.label}: ${s.wraps ? 'a segment wraps' : 'the switch leaves its row'}`),
        'a segment wraps, or the switch leaves its row',
      ).toEqual([])
    })
  })
}

// ── the rail's space button (R6): drawn only with a second space ────────

/** the server holds one space, so the reader's project list is staged: one
 *  more project, in a second space, at the end of the real list */
async function secondSpace(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/projects(\?|$)/, async (route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const res = await route.fetch()
    const body = (await res.json()) as { data: Record<string, unknown>[] }
    body.data.push({ ...body.data[0], id: 'tf-elsewhere', name: 'tf-elsewhere', spaceId: 'spc_tf_elsewhere', spaceName: 'Elsewhere', spaceIcon: '' })
    await route.fulfill({ response: res, json: body })
  })
}

/** the four corners of the 44 px square round a control's centre, half a
 *  pixel inside: which of them answer the control */
function corners(el: Element): boolean[] {
  const r = el.getBoundingClientRect()
  return [[-1, -1], [1, -1], [-1, 1], [1, 1]].map(([dx, dy]) => {
    const h = document.elementFromPoint(r.left + r.width / 2 + dx! * 21.5, r.top + r.height / 2 + dy! * 21.5)
    return !!h && (h === el || el.contains(h))
  })
}

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}, a second space`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`J1 J2 @pair rail-space ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await secondSpace(page)
        await visit(page, RUNS, page.locator('li[data-testrun]'))
        await coarse(page)
        const button = page.getByTestId('space-switcher-mini')
        if (size.width === 390) {
          // a phone draws no rail: the More sheet carries the spaces
          await expect(button).toBeHidden()
          await page.getByTestId('bottom-bar').getByRole('button', { name: /more/i }).click()
          await expect(page.getByTestId('bottombar-space-switcher')).toBeVisible()
          // the phone's space switching is this selector: it answers the floor
          const selectorHit = await page.getByTestId('bottombar-space-switcher').evaluate((el) => {
            const r = el.getBoundingClientRect()
            const own = (dy: number): boolean => {
              const h = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2 + dy)
              return !!h && (h === el || el.contains(h))
            }
            let up = 0
            let down = 0
            while (up < 40 && own(-up)) up++
            while (down < 40 && own(down)) down++
            return up + down - 1
          })
          expect.soft(selectorHit, 'the More sheet\'s space selector answers the floor').toBeGreaterThanOrEqual(44)
          await settle(page, 400)
          await keep(page, `rail-space-${theme}-${size.width}`)
          clean('the second space on a phone')
          return
        }
        await expect(button).toBeVisible()
        // THE SHOT COMES FIRST, as in the sweep
        const table = await keep(page, `rail-space-${theme}-${size.width}`)
        const at = await button.evaluate(corners)
        const pins = [{ view: 'rail-space', sel: '.space-mini-btn', w: 32, h: 32 }]
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: 'nav.sidenav', owed: [], pins: pins.map((p) => p.sel) })
        table(readings)
        clean('the second space in the rail')
        if (theme === 'dark') return
        const live = readings.filter((r) => !r.exempt)
        expect.soft(at, 'the corners of the 44 px square answer the space button').toEqual([true, true, true, true])
        expect.soft(live.filter(short).map(told), 'J1: every control of the rail').toEqual([])
        expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), 'J2: no neighbour takes a point of a paint').toEqual([])
        expect.soft(moved(readings, pins), 'J3: the painted box is the base\'s').toEqual([])
      })
    }
  })
}

/** a sheet opens clear of its own trigger's band */
const DASH_TRIGGERS: { name: string; widths?: number[]; page: (p: Page) => Promise<void>; trigger: string; opens: (p: Page) => Locator }[] = [
  { name: 'Filter', page: openFiltered, trigger: '[data-testid="filter-adhoc-trigger"]', opens: (p) => p.getByTestId('filter-apply') },
  { name: 'Time range', page: openFiltered, trigger: '[data-testid="filter-time-trigger"]', opens: (p) => p.getByTestId('filter-time-24h') },
  { name: 'a variable', page: openFiltered, trigger: '[data-testid="filter-var-verdict"]', opens: (p) => layerOf(p).locator('.var-opt') },
  { name: 'the token variable', page: openFiltered, trigger: '[data-testid="filter-var-milestone"]', opens: (p) => p.getByTestId('filter-var-pop-milestone') },
  { name: 'More', widths: [820], page: (p) => openBoard(p), trigger: '[data-testid="dashboard-more-trigger"]', opens: (p) => p.getByTestId('more-search') },
  { name: 'New dashboard', page: openManage, trigger: '[data-testid="new-dashboard"]', opens: (p) => p.getByTestId('new-dashboard-popover') },
]

for (const size of WIDTHS) {
  test.describe(`boards at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    for (const t of DASH_TRIGGERS) {
      if (t.widths && !t.widths.includes(size.width)) continue
      test(`K1 ${size.width}: ${t.name} answers 44 with its sheet open`, async ({ page, clean }) => {
        await t.page(page)
        await coarse(page)
        await act(page, page.locator(t.trigger), t.opens(page))
        const [read] = await page.evaluate(readControls, { sel: CONTROLS, scope: t.trigger, owed: [], pins: [] })
        expect({ tall: read!.hitH >= 44, stolen: read!.stolen }, told(read!)).toEqual({ tall: true, stolen: 0 })
        clean(t.name)
      })
    }

    test(`K1 ${size.width}: the filter row stands 44 and the templates keep their line`, async ({ page, clean }) => {
      await openBoard(page)
      await coarse(page)
      expect((await page.locator('.fbar').boundingBox())!.height, 'the filter row').toBe(44)
      await openManage(page)
      expect((await page.locator('.tpl-row').boundingBox())!.height, 'the templates on one line, as before').toBe(26)
      clean('heights')
    })

    // the sweep reads no radio button (its input takes no pointer)
    test(`K1 ${size.width}: the new popover's two scopes answer 44`, async ({ page, clean }) => {
      await openManage(page)
      await coarse(page)
      await act(page, page.getByTestId('new-dashboard'), page.getByTestId('new-dashboard-popover'))
      const scopes = await page.evaluate(readControls, { sel: '.n-radio-button', scope: '[data-testid="new-dashboard-popover"]', owed: [], pins: [] })
      expect(scopes.map((r) => r.hitH >= 44), scopes.map(told).join(' | ')).toEqual([true, true])
      expect(scopes.map((r) => r.h), 'the painted box is the base\'s').toEqual([34, 34])
      clean('scopes')
    })

    test(`K1 ${size.width}: a tap in Manage dashboards' band opens Manage`, async ({ page, clean }) => {
      await openBoard(page)
      await act(page, page.getByTestId('dashboard-more-trigger'), page.getByTestId('more-manage'))
      await tapBand(page, page.getByTestId('more-manage'))
      await expect(page.getByTestId('dashboards-manage')).toBeVisible()
      clean('manage')
    })

    test(`K1 ${size.width}: a tap in Apply's band applies`, async ({ page, clean }) => {
      await openFiltered(page)
      await act(page, page.getByTestId('filter-adhoc-trigger'), page.getByTestId('filter-apply'))
      await tapBand(page, page.getByTestId('filter-apply'), 'foot')
      await expect(page.getByTestId('filter-apply')).toHaveCount(0)
      clean('applied')
    })

    test(`K2 ${size.width}: a dropdown's row is a control, 44 tall, and a tap at its top edge chooses it`, async ({ page, clean }) => {
      await openManage(page)
      await coarse(page)
      await act(page, page.getByTestId(`row-menu-${world.board}`), menuRows(page))
      const rows = await page.evaluate(readControls, { sel: CONTROLS, scope: MENU, owed: [], pins: [] })
      expect(rows.length, 'every row of the menu is read').toBe(await menuRows(page).count())
      expect(rows.map((r) => r.hitH >= 44), rows.map(told).join(' | ')).toEqual(rows.map(() => true))
      const row = menuRows(page).filter({ hasText: 'Delete' })
      const box = (await row.boundingBox())!
      await page.touchscreen.tap(box.x + box.width / 2, box.y + 1)
      await expect(page.getByTestId(`confirm-delete-${world.board}`)).toBeVisible()
      clean('a row chosen')
    })
  })
}

test.describe('boards at 820, the strip under a finger', () => {
  test.use({ viewport: { width: 820, height: 1180 }, hasTouch: true, isMobile: true })
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
  })

  test('K1 820: a tap in the band of Auto-refresh opens its menu', async ({ page, clean }) => {
    await openBoard(page)
    await tapBand(page, page.getByTestId('board-refresh'))
    await expect(menuRows(page).first()).toBeVisible()
    clean('refresh')
  })

  test('K1 820: a tap in the band of Edit opens the editor', async ({ page, clean }) => {
    await openBoard(page)
    await tapBand(page, page.getByTestId('dashboard-edit'))
    await expect(page.getByTestId('builder-grid')).toBeVisible()
    clean('edit')
  })
})

test.describe('boards at 1024, a finger on the wide strip', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test('K1 1024: the active tab and its menu are whole in the strip', async ({ page, clean, request }) => {
    test.setTimeout(120_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    // boards of this cell's own, deleted after it: enough that the strip
    // overflows, so the prefix has to yield to the active tab and to its
    // 44 wide menu; the widths step past every place the last tab can fall
    const doc = (await ok<{ data: { id: string; doc: Record<string, unknown> }[] }>(await request.get(`${API}/dashboards`), 'boards')).data.find((b) => b.id === dash.empty)!.doc
    const made: string[] = []
    try {
      for (const name of ['Filler', 'Filler of a longer name', 'Filler two', 'Filler of the middle', 'Fill', 'Filler the last']) {
        const created = await ok<{ data?: { id: string }; id?: string }>(await request.post(`${API}/dashboards`, { data: { name, doc: { ...doc, name } } }), `board ${name}`)
        made.push(created.data?.id ?? created.id ?? '')
      }
      await openBoard(page, '', made[made.length - 1]!)
      await coarse(page)
      await expect(page.getByTestId('dashboard-more-trigger'), 'the strip overflows').toContainText(/\d/)
      for (let width = 1024; width <= 1216; width += 8) {
        await page.setViewportSize({ width, height: 768 })
        await settle(page, 200)
        const fit = await page.evaluate(() => {
          const list = document.querySelector('.dtabs-list')!.getBoundingClientRect()
          const menu = document.querySelector('.dtab-menu')!.getBoundingClientRect()
          const tab = document.querySelector('.dtabs-list [aria-selected="true"]')!.getBoundingClientRect()
          return { tab: tab.right <= list.right + 0.5, menu: menu.right <= list.right + 0.5, w: menu.width }
        })
        expect.soft(fit, `at ${width}`).toEqual({ tab: true, menu: true, w: 44 })
      }
    } finally {
      for (const id of made) await request.delete(`${API}/dashboards/${id}`)
    }
    await page.setViewportSize({ width: 1024, height: 768 })
    await openBoard(page, '', dash.empty)
    await coarse(page)
    const [read] = await page.evaluate(readControls, { sel: CONTROLS, scope: '.dtab-menu', owed: [], pins: [] })
    expect({ w: read!.hitW >= 44, h: read!.hitH >= 44 }, told(read!)).toEqual({ w: true, h: true })
    await act(page, page.getByTestId(`tab-menu-${dash.empty}`), menuRows(page))
    for (const h of await menuRows(page).evaluateAll((els) => els.map((e) => e.getBoundingClientRect().height))) expect(h).toBe(44)
    clean('1024')
  })
})

test.describe('boards at 320, a finger on wrapped templates', () => {
  test.use({ viewport: { width: 320, height: 700 }, hasTouch: true, isMobile: true })

  test("K1 320: the templates' lines stand 18 apart and each answers 44", async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openManage(page)
    await coarse(page)
    const lines = await page.locator('.tpl-chip').evaluateAll((els) => {
      const boxes = els.map((e) => e.getBoundingClientRect())
      const tops = [...new Set(boxes.map((b) => b.top))].sort((a, b) => a - b)
      return { count: tops.length, gap: tops.length > 1 ? tops[1]! - tops[0]! - boxes[0]!.height : 0 }
    })
    expect(lines).toEqual({ count: 2, gap: 18 })
    const reads = await page.evaluate(readControls, { sel: CONTROLS, scope: '.tpl-row', owed: [], pins: [] })
    expect(reads.length, 'the templates').toBe(3)
    expect(reads.filter((r) => short(r) || r.stolen).map(told)).toEqual([])
    clean('320')
  })
})

test.describe('boards, a short screen with a finger', () => {
  // a phone held sideways: the tab menu's six rows run past the room under it
  test.use({ viewport: { width: 820, height: 360 }, hasTouch: true, isMobile: true })

  test('K1 820: a menu taller than the screen scrolls, and its last row is reached', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openBoard(page)
    await act(page, page.getByTestId(`tab-menu-${world.board}`), menuRows(page))
    const last = menuRows(page).last()
    await last.scrollIntoViewIfNeeded()
    const read = await page.locator(MENU).evaluate((menu) => {
      const m = menu.getBoundingClientRect()
      const rows = menu.querySelectorAll('.n-dropdown-option')
      const r = rows[rows.length - 1]!.getBoundingClientRect()
      const h = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
      return {
        scrolls: menu.scrollHeight > menu.clientHeight,
        inside: m.top >= 0 && m.bottom <= innerHeight,
        last: r.top >= m.top - 0.5 && r.bottom <= m.bottom + 0.5,
        reached: rows[rows.length - 1]!.contains(h),
        height: r.height,
      }
    })
    expect(read).toEqual({ scrolls: true, inside: true, last: true, reached: true, height: 44 })
    clean('short screen')
  })
})

// D1: with a mouse no band is drawn and no box differs on the lot's views

/** runs in the page: every control and every row, line or panel the lot's
 *  rules size, as boxes; a popover's distance from its trigger, which no box
 *  shows; and every band drawn */
function readDashBoxes(sel: string): { bands: string[]; boxes: string[] } {
  const rows = '.fbar,.tpl-row,.nf,.nf-actions,.tor-list-row,.dtabs,.focus-bar,.time-pop,.var-list li,.adhoc-actions,.more-row,.more-foot,.leave-bar,.bare-head,.n-radio-button,.n-dropdown-menu,.tor-pop'
  // the page and its layers: the shell's rail and bar are not the lot's, and
  // the rail's names count what other cells file
  const seen = (q: string): HTMLElement[] =>
    [...document.querySelectorAll<HTMLElement>(q)].filter((e) => e.checkVisibility() && e.getBoundingClientRect().width > 1 && !e.closest('.sidenav,.topbar,.skip-link'))
  // by test id, accessible name or class: never by text, which holds ages;
  // a board's id differs from world to world
  const name = (e: Element): string =>
    (e.getAttribute('data-testid') ?? e.getAttribute('aria-label') ?? [...e.classList][0] ?? e.tagName.toLowerCase()).replace(/dsh_[0-9a-f]+/g, '#')
  const boxes = seen(`${sel},${rows}`).map((e) => {
    const r = e.getBoundingClientRect()
    return `${name(e)} ${Math.round(r.width)}x${Math.round(r.height)}`
  })
  for (const pop of seen('.tor-pop')) {
    const trigger = document.getElementById(`${pop.id}-t`)
    if (trigger) boxes.push(`gap ${name(trigger)} ${Math.round(pop.getBoundingClientRect().top - trigger.getBoundingClientRect().bottom)}`)
  }
  const bands = seen('*')
    .filter((el) => {
      const b = getComputedStyle(el, '::before')
      return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
    })
    .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`)
  return { bands, boxes }
}

/** the views of this lot, whose pair carries the computed ratios too */
const BOARD_VIEW = /^(dash-|board$|boards-manage$)/

/** runs in the page: the rail's build stamp as one text, so two sides of the
 *  pair built at two times shoot the same pixels */
function pinStamp(): void {
  document.querySelectorAll('.nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair'))
}

/** runs in the page: each worded control's ink on its ground, the colours
 *  painted into one pixel as the browser mixes them (the pair's manifest) */
function readInk(sel: string): string[] {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const g = canvas.getContext('2d', { willReadFrequently: true })!
  const light = (layers: [string, number][]): number => {
    g.clearRect(0, 0, 1, 1)
    for (const [colour, alpha] of layers) {
      g.globalAlpha = alpha
      g.fillStyle = colour
      g.fillRect(0, 0, 1, 1)
    }
    const [r, gr, b] = [...g.getImageData(0, 0, 1, 1).data].slice(0, 3).map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * r! + 0.7152 * gr! + 0.0722 * b!
  }
  const out = new Set<string>()
  for (const el of document.querySelectorAll<HTMLElement>(sel)) {
    const words = (el.textContent ?? '').replace(/\s+/g, ' ').trim()
    if (!words || !el.checkVisibility() || el.closest('.sidenav,.topbar,.skip-link')) continue
    const ground: [string, number][] = [[getComputedStyle(document.documentElement).backgroundColor, 1]]
    const chain: Element[] = []
    for (let a: Element | null = el; a && a !== document.documentElement; a = a.parentElement) chain.unshift(a)
    let opacity = 1
    for (const a of chain) {
      const s = getComputedStyle(a)
      opacity *= Number(s.opacity)
      ground.push([s.backgroundColor, 1])
    }
    const ink = getComputedStyle(el).color
    const back = light(ground)
    const fore = light([...ground, [ink, opacity]])
    out.add(`${words.slice(0, 32)} ${ink} ${Math.round(((Math.max(back, fore) + 0.05) / (Math.min(back, fore) + 0.05)) * 100) / 100}`)
  }
  return [...out]
}

/** the boxes read at the base (b89e212c) with a mouse at 1440 (TOR_TF_DUMP
 *  writes them) */
const BOARD_BOXES_AT_1440: Record<string, string[]> = {
  'dash-board': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18',
  ],
  'dash-more': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'More dashboards 322x249', 'more-search 278x30',
    'more-search-clear 22x22', 'more-row 304x31', 'more-open-# 278x31', 'more-pin-# 24x24', 'more-row 304x31', 'more-open-# 278x31',
    'more-pin-# 24x24', 'more-row 304x31', 'more-open-# 278x31', 'more-pin-# 24x24', 'more-row 304x31', 'more-open-# 278x31', 'more-pin-# 24x24',
    'more-foot 304x37', 'new-dashboard 144x28', 'more-manage 124x21', 'gap dashboard-more-trigger 6',
  ],
  'dash-tab-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'n-dropdown-menu 141x230', 'n-dropdown-option 141x34',
    'n-dropdown-option 141x34', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34',
  ],
  'dash-refresh-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'n-dropdown-menu 140x178', 'n-dropdown-option 140x34',
    'n-dropdown-option 140x34', 'n-dropdown-option 140x34', 'n-dropdown-option 140x34', 'n-dropdown-option 140x34',
  ],
  'dash-widget-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'n-dropdown-menu 143x76', 'n-dropdown-option 143x34',
    'n-dropdown-option 143x34',
  ],
  'dash-filters': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18',
  ],
  'dash-filter-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Add a filter 466x96', 'Move verdict = failed 20x20', 'Edit condition verdict = 68x24',
    'Edit value failed of verdict 33x20', 'Remove value failed from verdict 20x20', 'filter-add 24x24', 'filter-input 24x24', 'filter-save 24x24',
    'filter-expand 24x24', 'adhoc-actions 440x28', 'filter-apply 62x28', 'gap filter-adhoc-trigger 6',
  ],
  'dash-time-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Time range 315x217', 'time-pop 289x191', 'filter-time-24h 289x30', 'filter-time-7d 289x30', 'filter-time-30d 289x30',
    'filter-time-90d 289x30', 'filter-time-all 289x30', 'From date 118x24', 'To date 118x24', 'gap filter-time-trigger 6',
  ],
  'dash-var-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Values for Verdict 266x113', 'li 240x30', 'input 13x13', 'li 240x30', 'input 13x13', 'gap filter-var-verdict 6',
  ],
  'dash-token-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Values for Milestone 813x189', 'li 787x52', 'filter-var-opt-@current 13x13', 'li 787x52', 'filter-var-opt-@previous 13x13',
    'gap filter-var-milestone 6',
  ],
  'dash-group-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Pick a grouping field 480x279', 'board-group-by-add-search 478x32', 'board-group-by-add-builtin-by-verdict 462x32',
    'board-group-by-add-nav-run 152x32', 'board-group-by-add-nav-label 152x32', 'board-group-by-add-field- 318x32',
    'board-group-by-add-field-verdict 318x32', 'board-group-by-add-field-lifecycle 318x32', 'board-group-by-add-field-external_ref 318x32',
    'gap board-group-by-add 6',
  ],
  'dash-manage': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34',
    'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26', 'template-trends 85x26',
    'template-quality 87x26',
  ],
  'dash-manage-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34',
    'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26', 'template-trends 85x26',
    'template-quality 87x26', 'n-dropdown-menu 141x85', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34',
  ],
  'dash-manage-new': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34',
    'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26', 'template-trends 85x26',
    'template-quality 87x26', 'New dashboard 326x289', 'nf 300x54', 'new-dashboard-name 300x30', 'nf 300x52', 'n-base-selection 300x28', 'nf 300x58',
    'n-radio-button 81x34', 'n-radio-input 72x30', 'n-radio-button 179x34', 'n-radio-input 170x30', 'nf-actions 300x30', 'ghost 73x30',
    'new-dashboard-create 73x30', 'gap new-dashboard 6',
  ],
  'dash-manage-delete': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'confirm-delete-yes-# 61x24', 'ghost 52x24', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26',
    'template-trends 85x26', 'template-quality 87x26',
  ],
  'dash-zen': [
    'dashboard-tabs 1392x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'board-bare-header 1392x40',
    'board-bare-fullscreen 26x26', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'tor-zen-exit 83x32',
  ],
  'dash-focus': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'focus-bar 1172x28', 'focus-exit 121x26', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18',
  ],
  'dash-focus-missing': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'focus-exit 121x26',
  ],
  'dash-empty': [
    'dashboard-tabs 1172x36', 'tab-# 130x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'board-empty-edit 78x21',
  ],
  'dash-leave': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'unsaved-confirm 1172x46', 'unsaved-keep 106x28', 'unsaved-discard 73x28', 'unsaved-save 57x28', 'add-widget 117x30', 'builder-settings 171x30',
    'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30', 'fbar 1172x32', 'filter-var- 68x28', 'filter-adhoc-trigger 72x28',
    'filter-time-trigger 104x28', 'board-group-by-add 153x24', 'builder-config-w1 24x24', 'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24',
    'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24', 'builder-config-w3 24x24', 'builder-duplicate-w3 24x24',
    'builder-rm-w3 24x24', 'builder-config-w4 24x24', 'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'builder-config-w5 24x24',
    'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24', 'settings-name 266x28', 'filter-add 24x24', 'filter-input 224x24',
    'settings-group-levels-add 153x24', 'settings-var-key-0 18x28', 'settings-var-label-0 80x28', 'settings-var-default-0 90x28',
    'settings-var-multi-0 13x28', 'settings-var-rm-0 22x22', 'settings-var-add 131x26', 'n-base-selection 266x28', 'n-base-selection 266x28',
    'settings-set-default 152x28', 'settings-delete 85x28',
  ],
}

test.describe('boards, a mouse', () => {
  // the pair shoots both themes; the boxes are the same in both
  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`D1 @pair boards 1440${theme === 'dark' ? ' dark' : ''}: no band is drawn and no box differs`, async ({ page, clean }) => {
      test.setTimeout(240_000)
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      for (const view of [{ name: 'dash-board', open: (p: Page) => openBoard(p) }, ...DASH_VIEWS]) {
        await view.open(page)
        expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
        if (PAIRS) await page.evaluate(pinStamp)
        const table = await keep(page, `d1-${view.name}-${theme}-1440`)
        if (PAIRS) table([], await page.evaluate(readInk, CONTROLS))
        const read = await page.evaluate(readDashBoxes, CONTROLS)
        if (DUMP && theme === 'light') appendFileSync(DUMP, JSON.stringify({ boards: view.name, boxes: read.boxes }) + '\n')
        expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
        expect.soft(read.boxes, `${view.name}: the boxes are the base's`).toEqual(BOARD_BOXES_AT_1440[view.name])
        await page.keyboard.press('Escape')
      }
      clean('D1 boards')
    })
  }
})

// ── J4 to J7 ────────────────────────────────────────────────────────────

/** 1 px inside the band's upper edge, which must lie outside the paint */
async function bandPoint(control: Locator, edge: 'top' | 'foot' = 'top'): Promise<{ x: number; y: number }> {
  await control.scrollIntoViewIfNeeded()
  const p = await control.evaluate((el, dir) => {
    el.scrollIntoView({ block: 'center', inline: 'center' })
    const r = el.getBoundingClientRect()
    const x = Math.round(r.left + r.width / 2)
    const cy = Math.round(r.top + r.height / 2)
    const own = (y: number) => {
      const h = document.elementFromPoint(x, y)
      return !!h && (h === el || el.contains(h))
    }
    let reach = 0
    while (reach < 60 && own(cy + dir * (reach + 1))) reach++
    return { x, y: cy + dir * (reach - 1), paint: dir < 0 ? r.top : r.bottom }
  }, edge === 'top' ? -1 : 1)
  if (edge === 'top') expect(p.y, 'the band answers outside the paint').toBeLessThan(p.paint)
  else expect(p.y, 'the band answers outside the paint').toBeGreaterThan(p.paint)
  return p
}

async function tapBand(page: Page, control: Locator, edge: 'top' | 'foot' = 'top'): Promise<void> {
  const p = await bandPoint(control, edge)
  await page.touchscreen.tap(p.x, p.y)
}

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}, the taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`J4 ${size.width}: a control clipped at runtime reads short, and whole again`, async ({ page }) => {
      await visit(page, RUNS, page.getByTestId('testrun-sort-trigger'))
      await coarse(page)
      const read = async (): Promise<number> =>
        (await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="testrun-sort"]', owed: [], pins: [] }))[0]!.hitH
      expect(await read(), 'whole').toBeGreaterThanOrEqual(44)
      const host = page.getByTestId('testrun-sort')
      await host.evaluate((el) => {
        const h = el.firstElementChild!.getBoundingClientRect().height
        el.setAttribute('style', `overflow: hidden; height: ${h}px`)
      })
      expect(await read(), 'clipped').toBeLessThan(44)
      await host.evaluate((el) => el.removeAttribute('style'))
      expect(await read(), 'whole again').toBeGreaterThanOrEqual(44)
    })

    test(`J5 ${size.width}: a tap in Detach's band asks`, async ({ page, clean }) => {
      await openCase(page)
      await tapBand(page, page.locator('[data-testid^="result-defect-links-detach-dfc"]').first())
      await expect(page.getByTestId('result-defect-links-detach-cancel')).toBeVisible()
      clean('detach asks')
    })

    test(`J5 ${size.width}: a tap in the theme switch's band changes the theme`, async ({ page, clean }) => {
      await visit(page, RUNS, page.locator('li[data-testrun]'))
      // on a phone the switch stands in the More sheet
      if (size.width === 390) {
        await page.getByTestId('bottom-bar').getByRole('button', { name: /more/i }).click()
        await settle(page, 400)
      }
      const toggle = page.locator('.theme-toggle:visible')
      const before = await toggle.getAttribute('aria-label')
      await tapBand(page, toggle)
      await expect(toggle).not.toHaveAttribute('aria-label', before!)
      clean('theme changes')
    })

    test(`J5 ${size.width}: a tap in Retry's band asks again`, async ({ page }) => {
      let asked = 0
      await page.route(/\/api\/v1\/projects\/touchfloors\/testruns(\?|$)/, (route) => {
        asked++
        return route.fulfill(boom)
      })
      await visit(page, RUNS, page.getByRole('button', { name: 'Retry' }))
      const before = asked
      await tapBand(page, page.getByRole('button', { name: 'Retry' }))
      await expect.poll(() => asked).toBeGreaterThan(before)
    })

    test(`J5 ${size.width}: a tap in the run toggle's band opens the earlier attempts`, async ({ page, clean }) => {
      await openHistory(page)
      const toggle = page.locator('[data-testid^="history-run-toggle-"]').first()
      await expect(toggle).toHaveAttribute('aria-expanded', 'false')
      await tapBand(page, toggle)
      await expect(toggle).toHaveAttribute('aria-expanded', 'true')
      clean('the run toggle opens')
    })

    test(`J5 ${size.width}: a tap in Sign in's band submits`, async ({ page }) => {
      let sent = 0
      page.on('request', (r) => {
        if (r.method() === 'POST' && r.url().endsWith('/api/v1/auth/login')) sent++
      })
      await openSignIn(page)
      await tapBand(page, page.getByRole('button', { name: 'Sign in' }))
      await expect.poll(() => sent).toBe(1)
    })

    test(`J5 ${size.width}: a tap in Cancel's band closes the dialog`, async ({ page, clean }) => {
      await openNewProject(page)
      // a named draft is dirty: the empty form closes without the ask
      await page.getByTestId('project-create-dialog').locator('input').first().fill('')
      await tapBand(page, page.getByTestId('project-create-dialog').getByRole('button', { name: 'Cancel' }))
      await expect(page.getByTestId('project-create-dialog')).toHaveCount(0)
      clean('the dialog closes')
    })

    // the Defect chip: Failures and Retry walk open tree nodes their filter
    // drops, which the server answers 404 (the base does the same)
    test(`J5 ${size.width}: a tap in the report's Defect filter band filters`, async ({ page, clean }) => {
      await openReport(page)
      await tapBand(page, page.getByTestId('quick-defect'))
      await expect(page.getByTestId('quick-clear')).toBeVisible()
      clean('the filter chip filters')
    })

    test(`J5 ${size.width}: a tap in the hide dialog's Cancel band closes it`, async ({ page, clean }) => {
      await openReport(page)
      await page.getByTestId('report-menu').click()
      await page.getByTestId('menu-hide').click()
      await tapBand(page, page.getByTestId('hide-cancel'))
      await expect(page.getByTestId('hide-confirm-dialog')).toHaveCount(0)
      clean('the hide dialog closes')
    })

    test(`J5 ${size.width}: a tap in the compare square's band compares`, async ({ page, clean }) => {
      await visit(page, `${TV}/${two.tvRun}/report?tab=history#${two.tvRid}`, page.locator('.cmp-btn'))
      await coarse(page)
      await tapBand(page, page.locator('a.cmp-btn:visible').first())
      await expect(page).toHaveURL(/\/compare/)
      clean('the square opens compare')
    })

    test(`J5 ${size.width}: a tap in the full report's band opens it`, async ({ page, clean }) => {
      await visit(page, `${TV}/${two.tvRun}/report/external/${two.tvRid}`, page.locator('.ext-open'))
      await tapBand(page, page.locator('.ext-open'))
      await expect(page).not.toHaveURL(/\/external\//)
      clean('the full report opens')
    })

    test(`J5 ${size.width}: a tap in Side by side's band switches the presentation`, async ({ page, clean }) => {
      await visit(page, `${TV}/${two.tvRun}/compare?base=${two.tvPrior}`, page.locator('.clist-row'))
      const side = page.getByRole('button', { name: 'Side by side' })
      await tapBand(page, side)
      await expect(side).toHaveAttribute('aria-pressed', 'true')
      clean('side by side')
    })

    test(`J5 ${size.width}: a tap in Matrix's band switches the mode`, async ({ page, clean }) => {
      await openCompareHistory(page)
      await tapBand(page, page.getByRole('button', { name: /^Matrix/ }))
      await expect(page).toHaveURL(/\/compare\/matrix/)
      clean('the matrix mode')
    })

    // J2's 25 points are 8 percent apart: a band that takes a 2 px strip of a
    // tall neighbour's paint stands between them. The switcher's Retry band
    // reaches below its line, over the seam, into the first option: the
    // option's top rows are read point by point (R3)
    test(`J2 ${size.width}: the switcher's Retry band takes no point of the first option's paint`, async ({ page }) => {
      await openSwitcherFailed(page)
      await coarse(page)
      const taken = await page.locator('.rs-opt').first().evaluate((el) => {
        const r = el.getBoundingClientRect()
        let n = 0
        for (let y = r.top + 0.5; y < r.top + 4; y += 0.5) {
          for (let x = r.left + 1; x < r.right - 1; x += 2) {
            const h = document.elementFromPoint(x, y)
            if (h && !el.contains(h) && h.closest('.tor-hit')) n++
          }
        }
        return n
      })
      expect(taken, 'points of the first option\'s top rows answer a band').toBe(0)
    })

    test(`J5 ${size.width}: a tap at a run row's foot opens its report`, async ({ page }) => {
      await visit(page, RUNS, page.locator('li[data-testrun]'))
      const row = page.locator('li[data-testrun]').first()
      const box = (await row.boundingBox())!
      const run = await row.getAttribute('data-testrun')
      await page.touchscreen.tap(box.x + box.width - 40, box.y + box.height - 4)
      await expect(page).toHaveURL(new RegExp(`/testruns/${run}/report`))
    })

    // lot 3: a row's chevron, a verb in the body, the head's More under "Show
    // changes", a crumb and a segmented switch
    test(`J5 ${size.width}: a tap in a milestone chevron's band opens its census`, async ({ page, clean }) => {
      await visit(page, `${HOME}/milestones`, page.getByText('Autumn release'))
      // the chevron's band hangs: under its paint, inside its row
      await tapBand(page, page.getByTestId('milestone-expand-Autumn release'), 'foot')
      await expect(page.getByTestId('milestone-census')).toBeVisible()
      clean('the census')
    })

    test(`J5 ${size.width}: a tap in Open signature's band opens the tab`, async ({ page, clean }) => {
      await visit(page, DEFECT(), page.getByTestId('overview-open-signature'))
      await tapBand(page, page.getByTestId('overview-open-signature'))
      await expect(page).toHaveURL(/tab=signature/)
      clean('the signature')
    })

    test(`J5 ${size.width}: More answers at its foot while "Show changes" stands under it`, async ({ page, clean }) => {
      await openDefectChanged(page)
      const more = page.locator('.more-btn')
      const box = (await more.boundingBox())!
      await page.touchscreen.tap(box.x + box.width / 2, box.y + box.height - 2)
      await expect(page.locator('.dmenu-list').first()).toBeVisible()
      clean('the menu')
    })

    test(`J5 ${size.width}: a tap in a zen crumb's band goes up`, async ({ page, clean }) => {
      await visit(page, `${HOME}/defects?zen=1`, page.locator('.rl-crumbbar a'))
      await tapBand(page, page.locator('.rl-crumbbar a.root'))
      await expect(page).toHaveURL(/\/projects(\?|$)/)
      clean('the projects')
    })

    // D-1 (the code review of lot 3): the "1 run" band hangs UPWARD from the
    // link, so the row under it takes none of it; with the rename field open
    // over it (the row's first line grows to the input's 44) nothing
    // pressable stands over the band, and a tap at its top edge opens the runs
    test(`J5 ${size.width}: a tap in a milestone's "1 run" band opens its runs, the rename field open`, async ({ page, clean }) => {
      await openMilestones(page)
      const link = page.getByTestId(`milestone-row-${SECOND_MS}`).locator('.runlink')
      await expect(link, 'the second milestone holds its one run').toHaveText('1 run')
      await page.getByTestId(`milestone-menu-${SECOND_MS}`).click()
      await page.getByRole('menuitem', { name: 'Rename…' }).click()
      await expect(page.getByLabel('Milestone name')).toBeVisible()
      // the row's first line grows to the input's 44: let it settle
      await settle(page, 400)
      await tapBand(page, link, 'top')
      await expect(page).toHaveURL(/\/testruns(\?|$)/)
      clean('the runs')
    })

    if (size.width === 820) {
      test(`J5 ${size.width}: a tap in the Cards view's band switches to cards`, async ({ page, clean }) => {
        await visit(page, RUNS, page.locator('li[data-testrun]'))
        const cards = page.getByRole('button', { name: 'Card view' })
        await tapBand(page, cards)
        await expect(cards).toHaveAttribute('aria-pressed', 'true')
        clean('the cards')
      })
    }

    test(`J6 ${size.width}: the top bar keeps its 48 px and the first run stays high`, async ({ page, clean }) => {
      const bar = async (): Promise<number> => (await page.locator('header.topbar').boundingBox())!.height
      await visit(page, RUNS, page.locator('li[data-testrun]'))
      await coarse(page)
      expect.soft(await bar(), 'the bar on a list').toBe(48)
      expect.soft((await page.locator('li[data-testrun]').first().boundingBox())!.y, 'the first test run').toBeLessThanOrEqual(250)
      if (size.width === 390) {
        await visit(page, `${HOME}/dashboards/${world.board}`, page.locator('.crumb-section.link'))
        expect.soft(await bar(), 'the bar on a board').toBe(48)
      }
      clean('the bar')
    })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`J7 @pair the direction is a menu choice, Test runs ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openRunSort(page)
        await coarse(page)
        await keep(page, `sort-testruns-open-${theme}-${size.width}`)
        await sortByKeys(page, 'testrun-sort-trigger', 'sort-', 'sort-dir-')
        await expect(page).toHaveURL(/order=created(%3A|:)asc/)
        clean('the Test runs sort menu')
      })

      test(`J7 @pair the direction is a menu choice, Defects ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openDefectSort(page)
        await coarse(page)
        await keep(page, `sort-defects-open-${theme}-${size.width}`)
        await sortByKeys(page, 'registry-sort', 'registry-sort-', 'registry-sort-dir-')
        await expect(page.getByTestId('registry-sort')).toHaveAttribute('aria-label', /ascending$/)
        clean('the Defects sort menu')
      })
    }
  })
}

/** J7 on an open menu: the focus on the checked key, the walk from the last
 *  key into the pair and back to the first, then Enter on Ascending */
async function sortByKeys(page: Page, trigger: string, key: string, pair: string): Promise<void> {
  const menu = page.locator('[data-tor-layer] [role="menu"]').last()
  const items = menu.getByRole('menuitemradio')
  const ids = await items.evaluateAll((els) => els.map((e) => e.getAttribute('data-testid') ?? ''))
  const keys = ids.filter((i) => !i.startsWith(pair))
  expect.soft(ids.slice(keys.length), 'the pair, two menu choices').toEqual([`${pair}desc`, `${pair}asc`])
  const checked = await menu.locator(`[role="menuitemradio"][aria-checked="true"]:not([data-testid^="${pair}"])`).getAttribute('data-testid')
  expect(checked, 'a key is checked').toContain(key)
  await expect(page.getByTestId(checked!), 'focus opens on the checked key').toBeFocused()
  const axe = await new AxeBuilder({ page }).include('[data-tor-layer]').analyze()
  expect.soft(axe.violations.map((v) => v.id), 'axe on the open menu').not.toContain('aria-required-children')
  for (let i = keys.indexOf(checked!); i < keys.length - 1; i++) await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(keys[keys.length - 1]!)).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(`${pair}desc`)).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(`${pair}asc`)).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(keys[0]!)).toBeFocused()
  await page.keyboard.press('ArrowUp')
  await expect(page.getByTestId(`${pair}asc`)).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(menu).toHaveCount(0)
  await expect(page.getByTestId(trigger)).toBeFocused()
}

// ── D1 and the sideways scroll ──────────────────────────────────────────

test.describe('touch floors, the narrow page', () => {
  for (const width of [320, 390]) {
    test(`J6 ${width}: no page scrolls sideways`, async ({ browser }) => {
      test.setTimeout(240_000)
      const context = await browser.newContext({ viewport: { width, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })
      const page = await context.newPage()
      const wide: string[] = []
      // one view for each surface lot 3 moves
      // zen-defects stays LAST: its ?zen=1 outlives the navigation on one page
      const lot3 = ['milestones-census', 'case-metadata', 'case-comments', 'case-links', 'defect-overview', 'defect-testcases', 'defect-links', 'defect-composer', 'defect-pattern', 'defect-twins', 'defect-pattern-checked', 'suggestion-confirm', 'defect-notice', 'suggestion', 'preferences', 'zen-defects']
      for (const view of VIEWS.filter((v) => ['projects', 'testruns', 'board', 'labels', 'testcase', 'history', ...lot3].includes(v.name))) {
        await view.open(page)
        const over = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
        if (over > 0) wide.push(`${view.name}: ${over}px`)
      }
      expect(wide).toEqual([])
      await context.close()
    })
  }
})

test.describe('touch floors, a mouse at 1440', () => {
  test('D1 @pair: no band is drawn and no box differs', async ({ page, clean }) => {
    // lots 2 and 3 add their views; under TOR_TF_PAIRS each one's 1440 shot is kept,
    // so the pair shows the wide tier unmoved (a staged failure is not
    // opened here: its 500 would fail the one fetch guard at the end)
    test.setTimeout(420_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await pinClock(page)
    const bands: string[] = []
    const boxes: string[] = []
    const lot2 = LOT2_VIEWS.filter((v) => !v.staged).map((v) => v.name)
    const lot3 = ['milestones-census', 'case-metadata', 'case-metrics', 'case-comments', 'case-links', 'defect-overview', 'defect-links', 'defect-signature', 'suggestion', 'preferences', 'zen-defects', 'defect-twins', 'defect-pattern-checked', 'suggestion-confirm']
    for (const view of VIEWS.filter((v) => ['projects', 'testruns', 'testcase', 'labels', 'about', 'history', ...lot2, ...lot3].includes(v.name))) {
      await view.open(page)
      if (lot2.includes(view.name) || lot3.includes(view.name)) await keep(page, `d1-${view.name}-1440`)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const found = await page.evaluate(() =>
        [...document.querySelectorAll('.tor-hit,.tor-hit-square,.tor-btn,.tor-verb,.tor-copy,.theme-toggle,.user-chip,.brand,.row-toggle')]
          .filter((el) => {
            const b = getComputedStyle(el, '::before')
            return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
          })
          .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
      )
      bands.push(...found.map((f) => `${view.name}: ${f}`))
    }
    await visit(page, RUNS, page.locator('.theme-toggle'))
    for (const [sel, w, h] of [['.theme-toggle', 30, 30], ['.user-chip.anon', 32, 28]] as const) {
      const box = (await page.locator(sel).boundingBox())!
      if (box.width !== w || box.height !== h) boxes.push(`${sel}: ${box.width}x${box.height}`)
    }
    expect.soft(bands, 'a 44 px band under a fine pointer').toEqual([])
    expect.soft(boxes, 'a box that moved under a mouse').toEqual([])
    clean('D1')
  })
})

// ── the History row holds its words (openspec
// fix-small-2026-12-28-late-answers-and-rows, item 4) ────────────────
//
// With three chips and the "+1": nothing of a row stands past its right
// edge, and the row's run label (the current run's "this testrun", the
// prior run's link) is drawn on one line, inside its own box.

for (const size of WIDTHS) {
  test.describe(`the History row at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`H @pair history-row ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openManyDefects(page)
        await coarse(page)
        // THE SHOT COMES FIRST: the base's cell reds
        await keep(page, `history-row-${theme}-${size.width}`)
        for (const [who, run] of [['current', world.run], ['prior', world.prior]] as const) {
          const read = await page.getByTestId(`history-run-${run}`).evaluate((row) => {
            const edge = Math.min(row.getBoundingClientRect().right, row.parentElement!.getBoundingClientRect().right)
            const past = [...row.querySelectorAll('*')]
              .map((el) => ({ el, r: el.getBoundingClientRect() }))
              .filter(({ r }) => r.width > 0 && r.right > edge + 0.5)
              .map(({ el, r }) => `${el.tagName.toLowerCase()}.${el.getAttribute('class')} by ${Math.round(r.right - edge)}`)
            const label = row.querySelector('.row-link')!
            const range = document.createRange()
            range.selectNodeContents(label)
            const lines = new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size
            // a label squeezed under its words would draw over its neighbour
            const spill = Math.max(0, Math.round(label.getBoundingClientRect().right - row.querySelector('.row-main')!.getBoundingClientRect().right))
            return { past, lines, spill, label: Math.round(label.getBoundingClientRect().width) }
          })
          console.log(`history row ${size.width} ${who}: ${JSON.stringify(read)}`)
          expect.soft(read.past, `the ${who} run's row: past its right edge`).toEqual([])
          expect.soft(read.lines, `the ${who} run's row: the lines of its run label`).toBe(1)
          expect.soft(read.spill, `the ${who} run's row: its run label past its own box`).toBe(0)
        }
        // a run name longer than the pane wraps beside its status icon,
        // never on a line under the compare square and the icon
        const beside = await page.getByTestId(`history-run-${world.prior}`).evaluate((row) => {
          row.querySelector('.row-link')!.textContent = 'a nightly run with a long name '.repeat(8)
          return row.querySelector('.row-main')!.getBoundingClientRect().left >= row.querySelector('.row-icon')!.getBoundingClientRect().right
        })
        expect.soft(beside, "the prior run's row: a long run name stands beside its icon").toBe(true)
        clean(`the History row ${size.width}`)
      })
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
// at 820: the offers stand on lines that keep the chips' room, inside their row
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
        return { pane: m.clientWidth, over: m.scrollWidth - m.clientWidth, table: Math.round(document.querySelector('[data-testid="lk-row"]')!.closest('table')!.getBoundingClientRect().width) }
      })
      console.log(`K14 ${size.width}: ${JSON.stringify(main)} ${JSON.stringify(read)}`)
      if (size.width < 1200) expect(Math.max(...read.map((r) => r.lines)), 'the offers stand on two lines or more').toBeGreaterThan(1)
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

// the offers from 1024 under touch, shot (K14's sizes, tall)
for (const width of PAIRS ? [1024, 1180] : []) {
  test.describe(`settings rows evidence with touch at ${width}`, () => {
    test.use({ viewport: { width, height: 1500 }, hasTouch: true, isMobile: true })

    for (const theme of ['light', 'dark'] as const) {
      test(`E1 @pair offers ${theme} ${width}`, async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await labelsPage(page, false, (q) => q.getByTestId('pt-registry'))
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
 *  section by its name and size (TOR_TF_DUMP writes them) */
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
      " 281x31",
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
          // the server's version is the one build stamp on these screens: About's
          // line and the rail's foot (both masked, so the sums compare at 1440)
          await page.evaluate(() => document.querySelectorAll('.about dd.tor-mono, .nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))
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
/** K7's debts: a view whose sideways scroll is another lot's file. Its cell
 *  is `fixme` until the owner cures the file and takes the entry off; the
 *  list only shrinks */
const OWED_SIDEWAYS: Record<string, { owner: string; file: string; why: string }> = {}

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
