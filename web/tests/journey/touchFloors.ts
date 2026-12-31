/**
 * The touch floors' shared half (openspec fix-touch-floors), read by
 * `touch-floors.e2e.ts` and `touch-floors-settings.e2e.ts`.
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
import type { APIRequestContext, Locator, Page } from '@playwright/test'
import { expect } from './helpers'
import type { FetchAssert } from './helpers'

export const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
export const PROJECT = 'touchfloors'
export const API = `/api/v1/projects/${PROJECT}`
export const HOME = `/spaces/general/projects/${PROJECT}`
export const RUNS = `${HOME}/testruns`
const FAILING = 'refuses an expired card and keeps the basket'
/** long on purpose: the board's trail wraps at 820 with it */
export const BOARD = 'Payments nightly release readiness board'
const DEFECT_A = 'The payment sandbox answers 500 for an expired card'
const DEFECT_B = 'The basket is emptied by a declined card'

export const WIDTHS = [
  { width: 390, height: 844 },
  { width: 820, height: 1180 },
] as const

/** one viewport the sweeps read at */
export type Size = { width: number; height: number }

// ── the fixture ─────────────────────────────────────────────────────────

export interface World {
  run: string
  prior: string
  rid: string
  caseId: string
  board: string
}

export async function ok<T>(res: Awaited<ReturnType<APIRequestContext['get']>>, what: string): Promise<T> {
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

export interface Lot2 {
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

export interface Lot3 {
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

export const SECOND_MS = 'Spring release'
export const ALIAS_MS = 'Winter release'

async function seedLot3(request: APIRequestContext, world: World): Promise<Lot3> {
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

// ── fix-touch-floors-rest, lot 1: two more boards ───────────────────────
// one that declares a pinned filter and two quick filters, one empty

export interface Dash {
  filtered: string
  empty: string
}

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

/** the whole fixture, idempotent: each journey file seeds it in its own
 *  `beforeAll`, so either file stands alone on a shard */
export async function seedFixture(request: APIRequestContext): Promise<{ world: World; two: Lot2; three: Lot3; dash: Dash }> {
  const world = await seed(request)
  const two = await seedLot2(request)
  const three = await seedLot3(request, world)
  const dash = await seedDash(request)
  return { world, two, three, dash }
}

// ── the measure ─────────────────────────────────────────────────────────

export const CONTROLS = [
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
export function readControls(arg: { sel: string; scope: string | null; owed: string[]; pins: string[] }): Reading[] {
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
    // a filterable picker's own field lies over its whole selection: a part of
    // the picker, never a child that speaks for it (the field is not read
    // alone, so the picker would be read by nobody)
    const part = (c: Element): boolean => el.matches('.n-base-selection') && c instanceof HTMLInputElement
    // a row's container covered by its own stretched child: the child speaks for it
    const covered = [...el.querySelectorAll(arg.sel)].some((c) => {
      if (part(c)) return false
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
      return !inner || inner === el || part(inner) || !el.contains(inner)
    }
    let cx = Math.round(r.left + r.width / 2)
    let cy = Math.round(r.top + r.height / 2)
    if (!own(cx, cy)) {
      // a wrapped link, or a control nested in the middle: the first owned point
      // (K2, openspec fix-touch-floors-rest: a card's stretched link is walked
      // from a point no other control holds: its middle line lies over the
      // trend link, its lines above and under are its own. Every other
      // control keeps the middle line: a row's bare padding is no target)
      const lines = target.matches('.tor-list-row-link') ? [0.5, 0.25, 0.75, 0.1, 0.9] : [0.5]
      search: for (const q of [...target.getClientRects()]) {
        for (const fy of lines) {
          for (const fx of [0.5, 0.1, 0.9]) {
            const x = Math.round(q.left + q.width * fx)
            const y = Math.round(q.top + q.height * fy)
            if (own(x, y)) {
              ;[cx, cy] = [x, y]
              break search
            }
          }
        }
      }
    }
    const reaches = own(cx, cy)
    // a row its own controls cover at every point the walk tried is left to
    // them (openspec fix-touch-floors-rest, K2): a tap there is theirs
    const theirs = (f: number): boolean => {
      const c = document.elementFromPoint(r.left + r.width * f, r.top + r.height / 2)?.closest(arg.sel)
      return !!c && c !== el && el.contains(c)
    }
    if (!reaches && el.matches('li,tr,[role=treeitem]') && [0.5, 0.1, 0.9].every(theirs)) continue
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
    // (the two-line rows, and the wide tier's table rows: openspec
    // fix-touch-floors-rest, lot 5)
    sameRow ||= el.matches('li[data-testrun] a.ref, tr[data-testrun] a.ref')
    // K2 (openspec fix-touch-floors-rest): a link is exempt by its row only
    // where a tap on the row opens the same page AND the row stands 44 px
    // tall or more; a shorter row leaves its link a finding
    const rowBox = el.closest('li,tr')?.getBoundingClientRect()
    if (sameRow && (!rowBox || rowBox.height < 44)) sameRow = false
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
/** the wide tier's reads (openspec fix-touch-floors-rest, lot 5): a view at
 *  each width it is read at with touch from 1024 up; `rail` "mini" or
 *  "expanded" names one state of the rail alone, else both */
const at = (views: string[], widths: number[] = [1024, 1180, 1440], rail?: 'mini' | 'expanded'): string[] =>
  views.flatMap((v) => widths.map((w) => `${rail ? `${rail} ` : ''}${v}@${w}`))

const OWED: { sel: string; owner: string; at: string[]; either?: true }[] = [
  // NOT READ by the `split-strip` view (its scope is the strip), and owed by
  // the queue: with the strip open the pattern editor's "Regex helper"
  // (`.rxh-toggle`) answers 34 px tall at 390 and 42 at 820, as at b89e212c
  // lot 3's: the text search's clear, drawn where the runs tab's filter holds words
  { owner: 'fix-touch-floors-rest lot 3', sel: '.torf-clear', at: ['runs-nomatch'] },
  // the conditions on the board's filter sheet, their + and their input:
  // the filter's own lot (openspec fix-touch-floors-rest, lot 3)
  ...['.tok-grip', '.tok.field', '.tok-editbtn', '.tok-xbtn'].map((sel) => ({
    sel,
    owner: 'fix-touch-floors-rest lot 3',
    at: ['dash-filter-sheet'],
  })),
  // at 390 the sheet's + and input answer 44 already
  ...['.tok.add', 'input.torf-input'].map((sel) => ({ sel, owner: 'fix-touch-floors-rest lot 3', at: ['dash-filter-sheet@820'] })),
  // FROM 1024 UP WITH TOUCH (openspec fix-touch-floors-rest, lot 5, which
  // reads the wide tier before lots 3 and 6 land): what those lots still owe
  // there, by class, view, width and state of the rail, each with its owner;
  // each lot deletes its own. Owed by the queue, standing in none of the
  // design's tables and named in lot 5's handoff: the compare views' header
  // verbs, the comment editor's tool (21 wide), the History row's ×2 toggle
  // under three chips, the suggestion drawer's Save draft, the Twins tab's
  // Copy fingerprint and the wide census's chips, case names and run ids
  { sel: '.rl-iconbtn', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defects', 'defects-select', 'zen-defects', 'defects-table', 'report-defects', 'defect-overview', 'defect-testruns', 'defect-testcases', 'defect-link-case', 'defect-links', 'defect-signature', 'defect-pattern', 'defect-pattern-checked', 'defect-twins', 'suggestion-confirm', 'defect-activity', 'defect-changed', 'suggestion', 'runs-byrun', 'runs-attempts', 'runs-bytest', 'runs-props', 'runs-nomatch', 'runs-failed', 'runs-more', 'runs-suggestion', 'runs-mute', 'mute-driven'])] },
  { sel: '.ov-table', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defects', 'defects-select', 'zen-defects'])] },
  { sel: '.rp-iconbtn', owner: 'fix-touch-floors-rest lot 6', at: [...at(['history', 'result', 'result-retries', 'result-history', 'result-trace', 'result-defects', 'history-many-defects', 'report-defects', 'defect-overview', 'defect-testruns', 'defect-testcases', 'defect-link-case', 'defect-links', 'defect-signature', 'defect-pattern', 'defect-pattern-checked', 'defect-twins', 'suggestion-confirm', 'defect-activity', 'defect-changed', 'suggestion', 'runs-byrun', 'runs-attempts', 'runs-bytest', 'runs-props', 'runs-nomatch', 'runs-failed', 'runs-more', 'runs-suggestion', 'runs-mute', 'mute-driven'])] },
  { sel: '.crumb-back', owner: 'fix-touch-floors-rest lot 6', at: [...at(['report-defects', 'defect-overview', 'defect-testruns', 'defect-testcases', 'defect-link-case', 'defect-links', 'defect-signature', 'defect-pattern', 'defect-pattern-checked', 'defect-twins', 'suggestion-confirm', 'defect-activity', 'defect-changed', 'suggestion', 'runs-byrun', 'runs-attempts', 'runs-bytest', 'runs-props', 'runs-nomatch', 'runs-failed', 'runs-more', 'runs-suggestion', 'runs-mute', 'confidence', 'mute-driven'])] },
  { sel: '.menu-btn', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defect-changed'])] },
  { sel: '.compare-caret', owner: 'fix-touch-floors-rest lot 6', at: [...at(['report-defects', 'defect-overview', 'defect-testruns', 'defect-testcases', 'defect-link-case', 'defect-links', 'defect-signature', 'defect-pattern', 'defect-pattern-checked', 'defect-twins', 'defect-activity', 'defect-changed', 'runs-byrun', 'runs-attempts', 'runs-bytest', 'runs-props', 'runs-nomatch', 'runs-failed', 'runs-more'])] },
  { sel: '.ov-case', owner: 'fix-touch-floors-rest lot 6', at: [...at(['report-defects'])] },
  { sel: '.tor-copy', owner: 'fix-touch-floors-rest — the queue', at: [...at(['defect-twins'], [1440], 'expanded')] },
  { sel: 'button.tab', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defect-testruns', 'defect-twins', 'runs-byrun', 'runs-attempts', 'runs-bytest', 'runs-props', 'runs-nomatch', 'runs-failed', 'runs-more']), ...at(['defect-overview', 'defect-testcases', 'defect-link-case', 'defect-links', 'defect-signature', 'defect-pattern', 'defect-pattern-checked', 'defect-activity'], [1180, 1440]), ...at(['defect-overview', 'defect-testcases', 'defect-link-case', 'defect-links', 'defect-signature', 'defect-pattern', 'defect-pattern-checked', 'defect-activity'], [1024], 'mini')] },
  { sel: '.dtitle-rename', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defect-testruns', 'defect-twins', 'runs-byrun', 'runs-attempts', 'runs-bytest', 'runs-props', 'runs-nomatch', 'runs-failed', 'runs-more'], [1024], 'mini')] },
  // EITHER WAY on this one view: it keeps the quiet line up (its subject), and
  // the pencil loses its point to "0×" on some loads and keeps it on others, by
  // a fraction of a pixel; so this entry is not checked for staleness. It goes
  // with lot 6's 4 px between the two
  { sel: '.dtitle-rename', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defect-changed'], [1024], 'expanded')], either: true },
  { sel: '.reg input.checkbox', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defects-table'])] },
  { sel: '.th-sort', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defects-table'])] },
  { sel: '.dopen', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defects-table'])] },
  { sel: 'button.verb', owner: 'fix-touch-floors-rest lot 6', at: [...at(['defects-table'])] },
  { sel: '[data-testid="pattern-draft-save"]', owner: 'fix-touch-floors-rest — the queue', at: [...at(['result-defects'])] },
  { sel: '.tor-pane-header-verb', owner: 'fix-touch-floors-rest — the queue', at: [...at(['compare-history', 'compare-attachments'], [1024]), ...at(['compare-history', 'compare-attachments'], [1180], 'expanded'), ...at(['compare-matrix'], [1024], 'expanded')] },
  { sel: '.row-toggle', owner: 'fix-touch-floors-rest — the queue', at: [...at(['history-many-defects'], [1024]), ...at(['history-many-defects'], [1180], 'expanded')] },
  { sel: '.census-filter button.chip', owner: 'fix-touch-floors-rest — the queue', at: [...at(['milestones-census'])] },
  { sel: '.census-table a.casename', owner: 'fix-touch-floors-rest — the queue', at: [...at(['milestones-census'])] },
  { sel: '.census-table .tor-eid-link', owner: 'fix-touch-floors-rest — the queue', at: [...at(['milestones-census'])] },
  { sel: '.tme-tool', owner: 'fix-touch-floors-rest — the queue', at: [...at(['case-comments', 'case-comments-reply'], [1024], 'expanded')] },
  { sel: '.tok-grip', owner: 'fix-touch-floors-rest lot 3', at: [...at(['dash-filter-sheet'])] },
  { sel: '.tok.field', owner: 'fix-touch-floors-rest lot 3', at: [...at(['dash-filter-sheet'])] },
  { sel: '.tok-editbtn', owner: 'fix-touch-floors-rest lot 3', at: [...at(['dash-filter-sheet'])] },
  { sel: '.tok-xbtn', owner: 'fix-touch-floors-rest lot 3', at: [...at(['dash-filter-sheet'])] },
  { sel: '.tok.add', owner: 'fix-touch-floors-rest lot 3', at: [...at(['dash-filter-sheet'])] },
  { sel: 'input.torf-input', owner: 'fix-touch-floors-rest lot 3', at: [...at(['dash-filter-sheet'])] },
  { sel: '.torf-clear', owner: 'fix-touch-floors-rest lot 3', at: [...at(['runs-nomatch'])] },
]

/** K7's debts: a view whose sideways scroll is another lot's file. Its cell
 *  is `fixme` until the owner cures the file and takes the entry off; the
 *  list only shrinks */
export const OWED_SIDEWAYS: Record<string, { owner: string; file: string; why: string }> = {}

/** J3 (R2): a painted box read at a change's base */
export interface Pin {
  view: string
  sel: string
  h: number
  w?: number
  width?: number
}

// ── the reads of a view ─────────────────────────────────────────────────

export const short = (r: Reading): boolean => r.hitH < 44 || (r.icon && r.hitW < 44)
export const told = (r: Reading): string => `${r.name}: paints ${r.w}x${r.h}, answers ${r.hitW}x${r.hitH}${r.icon ? ' (icon only)' : ''}, above ${r.above}, below ${r.below}`

export const PAIRS = process.env.TOR_TF_PAIRS ?? ''
export const DUMP = process.env.TOR_TF_DUMP ?? ''
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

interface Manifest {
  side: string
  commit: string
  shots: { name: string; sha256: string; axe: string[]; controls: string[]; extra?: unknown }[]
}

/** both sides of the pair read one instant, so a relative time is one text */
export async function pinClock(page: Page): Promise<void> {
  if (process.env.TOR_TF_CLOCK) await page.clock.setFixedTime(Number(process.env.TOR_TF_CLOCK))
}

/** the shot and axe's reading of the screen as it was opened; the returned
 *  function writes the side's manifest once the sweep's table is known */
export async function keep(page: Page, name: string, read?: { axe?: string[] }, target?: Locator): Promise<(readings: Reading[], extra?: unknown) => void> {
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
export function moved(readings: Reading[], pins: Pin[]): string[] {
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

export const settle = async (page: Page, ms = 500): Promise<void> => {
  await page.waitForLoadState('networkidle', { timeout: 3_000 }).catch(() => {})
  await page.waitForTimeout(ms)
}

export async function visit(page: Page, url: string, ready: Locator): Promise<void> {
  await page.goto(url)
  await expect(ready.first()).toBeVisible()
  await settle(page)
}

export const boom = { status: 500, contentType: 'application/json', body: '{"error":{"code":"internal","message":"boom"}}' }

/** the login plane, staged: the server here has none (auth=none) */
export async function signInPlane(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/(me|auth\/sessions|auth\/login)$/, (route) =>
    route.fulfill({ status: 401, contentType: 'application/json', body: '{"error":{"code":"unauthorized","message":"sign in"}}' }),
  )
}

export interface View {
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
  /** the trigger of the view's own open menu (openspec fix-touch-floors-rest,
   *  R2: a control under an open layer, the menu opening where the engine
   *  places it): while the menu is open its hit area is at least its paint's
   *  height. At rest the floor is the sweep's own reading */
  trigger?: { sel: () => string; h: number }
  /** an open layer that holds no control: the view is shot and the layer
   *  proven bare; what it lies over is read by the views that are closed */
  bare?: string
  /** the rail collapsed by its preference before the app boots (openspec
   *  fix-touch-floors-rest, lot 5: the wide pages are read with the rail
   *  expanded and collapsed): the shot and the labels carry "mini" */
  rail?: 'mini'
  /** under PAIRS, the manifest's `extra` for this view's table: a page-side
   *  read the sweep runs once the readings are in (a lot's own; the helper
   *  names none of them) */
  extra?: (page: Page) => Promise<unknown>
}

export async function coarse(page: Page): Promise<void> {
  expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the pointer is coarse').toBe(true)
}

/** the rail collapsed by its DEVICE preference before the app boots: a
 *  fresh context starts expanded (`nav_collapsed` lives in the device
 *  bucket of `testorama.prefs.v1`, never synced; the auth=none server
 *  keeps no prefs) */
export async function collapsedRail(page: Page): Promise<void> {
  await page.addInitScript(() => {
    localStorage.setItem('testorama.prefs.v1:device', JSON.stringify({ v: 1, values: { nav_collapsed: true }, pending: {} }))
  })
}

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

export async function tapBand(page: Page, control: Locator, edge: 'top' | 'foot' = 'top'): Promise<void> {
  const p = await bandPoint(control, edge)
  await page.touchscreen.tap(p.x, p.y)
}

// ── the sweep cell (J1, J2, J3) ─────────────────────────────────────────

/** the views of fix-touch-floors-rest, lot 1, whose pair carries the
 *  computed ratios too */
const BOARD_VIEW = /^(dash-|board$|boards-manage$)/

/** runs in the page: the rail's build stamp as one text, so two sides of the
 *  pair built at two times shoot the same pixels */
export function pinStamp(): void {
  document.querySelectorAll('.nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair'))
}

/** runs in the page: each worded control's ink on its ground, the colours
 *  painted into one pixel as the browser mixes them (the pair's manifest) */
export function readInk(sel: string): string[] {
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
    if (!words || !el.checkVisibility() || el.closest('.sidenav,.topbar,.skip-link,.tor-zen-pill.is-idle')) continue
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

/** one view's J1, J2 and J3 cell at one width and theme: both journey files
 *  declare it (`J1 J2 @pair <view> <theme> <width>`), each over its own
 *  views and pins */
export async function sweepCell(page: Page, clean: FetchAssert, view: View, theme: 'light' | 'dark', size: Size, pins: Pin[]): Promise<void> {
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await pinClock(page)
  if (view.rail === 'mini') await collapsedRail(page)
  await view.open(page)
  await coarse(page)
  // the shot's name and the cell's label: the mini rail's views are their own
  const shot = view.rail === 'mini' ? `mini-${view.name}` : view.name
  const label = view.rail === 'mini' ? `mini ${view.name}` : view.name
  const pinned = pins.filter((p) => p.view === view.name && (p.width ?? size.width) === size.width)
  // an entry names a view plain (both states of the rail), or with "mini "
  // or "expanded " before it (one state alone: a control may hang short only
  // where the rail leaves the page less room, or only where it hangs over it)
  const rail = view.rail === 'mini' ? 'mini' : 'expanded'
  const names = [view.name, `${view.name}@${size.width}`, `${rail} ${view.name}`, `${rail} ${view.name}@${size.width}`]
  const owedHere = OWED.filter((o) => o.at.some((a) => names.includes(a)))
  const arg = { sel: CONTROLS, scope: view.scope ?? null, owed: owedHere.map((o) => o.sel), pins: pinned.map((p) => p.sel) }
  // THE SHOT COMES FIRST: the base's cell reds, and a walk scrolls
  if (PAIRS && BOARD_VIEW.test(view.name)) await page.evaluate(pinStamp)
  const table = await keep(page, `${shot}-${theme}-${size.width}`)
  const readings = await page.evaluate(readControls, arg)
  if (DUMP && theme === 'light') appendFileSync(DUMP, JSON.stringify({ view: view.name, width: size.width, readings }) + '\n')
  // under PAIRS the manifest's `extra`: the view's own read where it declares
  // one (lot 2), else a board view's ink ratios (lot 1)
  const extra = !PAIRS ? undefined : view.extra ? await view.extra(page) : BOARD_VIEW.test(view.name) ? await page.evaluate(readInk, CONTROLS) : undefined
  table(readings, extra)
  if (!view.staged) clean(`${label} ${size.width}`)
  if (view.bare) {
    await expect(page.locator(view.bare).first()).toBeVisible()
    expect(await page.locator(view.bare).locator(CONTROLS).count(), `${view.name}: the open layer holds no control`).toBe(0)
    return
  }
  // one theme asserts: the geometry is the same in both
  if (theme === 'dark') return
  // R6 (lot 2): the heads under an h2 are h3 on the detection policy's screens, and axe's heading-order is gone
  if (view.name.startsWith('set-detection')) {
    const rules = (await new AxeBuilder({ page }).analyze()).violations.map((v) => v.id)
    expect(rules, `${view.name} ${size.width}: no heading out of order`).not.toContain('heading-order')
  }
  // R2: a menu's own trigger, while its menu is open, is a control under an
  // open layer: its hit area keeps at least its paint's height
  if (view.trigger) {
    const [own] = await page.evaluate(readControls, { sel: CONTROLS, scope: view.trigger.sel(), owed: [], pins: [] })
    expect
      .soft(own?.hitH ?? 0, `${label} ${size.width}: the trigger of an open menu answers at least its paint's height: ${own ? told(own) : 'read nothing'}`)
      .toBeGreaterThanOrEqual(view.trigger.h)
  }
  if (!view.menu) expect(readings.length, `${view.name}: the sweep read controls`).toBeGreaterThan(0)
  const live = readings.filter((r) => !r.exempt)
  expect
    .soft(
      live.filter((r) => short(r) && !r.owed.length).map(told),
      `J1 ${label} ${size.width}: under the floor and on nobody's list`,
    )
    .toEqual([])
  // an entry whose every match here passes (or matches nothing) is stale; a
  // control that only loses a point of its paint does not pass (J2 skips it
  // by the same entry)
  const stale = owedHere.filter((o) => !o.either && !live.some((r) => r.owed.includes(o.sel) && (short(r) || r.stolen))).map((o) => `${o.sel} (${o.owner})`)
  expect.soft(stale, `J1 ${label} ${size.width}: listed as owed, but it passes`).toEqual([])
  expect
    .soft(
      live.filter((r) => r.stolen && !r.owed.length).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`),
      `J2 ${label} ${size.width}: a neighbour takes a point of the paint`,
    )
    .toEqual([])
  expect.soft(await page.evaluate(inertBands, { sel: CONTROLS }), `J1 ${label} ${size.width}: a band on something that is no control`).toEqual([])
  expect.soft(moved(readings, pinned), `J3 ${label} ${size.width}: the painted box is the base's`).toEqual([])
}
