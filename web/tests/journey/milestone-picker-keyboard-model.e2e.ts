/**
 * milestone-picker-keyboard-model (openspec fix-milestone-picker-keyboard-model,
 * design 5: pins 1 to 8; tasks 1.1, 4.1 to 4.4): the milestone picker's
 * keyboard model, read on the BUILT tree against the lane's own server.
 *
 * THE OPEN LANDS ON THE FILTER FIELD (pin 1), by a click (a tap at 390), by
 * Enter and by Space: focus rests on the field, and after the keyboard's open
 * the field wears the house ring (its `.tor-ring-inset` layer). THE OPTIONS
 * ARE NO TAB STOPS (pin 2): Tab from the field closes the panel and lands on
 * the first tabbable control after the trigger (a FACT read while the panel
 * is open), Shift+Tab closes on the trigger, Tab from the trigger enters the
 * field, and the engine's reader finds one tabbable control in the panel. THE
 * FIELD IS THE COMBOBOX THAT NAMES ITS CURSOR (pin 3): its
 * `aria-activedescendant` is the id of the ONE option reading
 * `aria-selected="true"`, and the arrows and the pointer's hover move the two
 * together; with the cursor nowhere the attribute is ABSENT and nothing is
 * selected. THE CURSOR BELONGS TO AN OPTION (pins 4, 5): the open hands it
 * the run's own row (at once when the rows are cached, once the lazy list
 * answers), a run that shows no assignment rests it nowhere, and a search
 * typed and cleared a letter at a time keeps it on its option while that
 * option is listed, else on the first milestone matched, else on the create
 * option: never the clear option. THE ARROWS (pin 6) walk every listed option
 * and wrap; from nowhere ArrowDown takes the first and ArrowUp the last; the
 * cursor's row is scrolled into view; a keydown Enter whose `repeat` is set
 * commits nothing. THE PRESS (pin 7) on the list's own box and on the
 * content's own padding beside it keeps the field's focus; a row's press
 * commits. THE LIST ABSENT (pin 8) reads expanded false on the journey's own
 * empty project, and the create row raised on its empty note by a typed name
 * is named, the one selected, and Enter creates and assigns.
 *
 * THE WORLD is the spec lane's (design, THE MEASURE), made here through the
 * public API in a beforeAll and removed in an afterAll (hazard 5): two
 * testruns with two results, eight open milestones by the stamp (with the
 * seed's two the list overflows its 264px box at both widths), the assigned
 * run written to the fourth by the API, and a fixture project of the
 * journey's own without a milestone. The milestones are named by Greek
 * letters after the stamp: no short search can match through the stamp. EVERY
 * FACT IS READ BEFORE A CELL ACTS (hazard 5): the listed options and their
 * order, the run's assignment, the list's overflow (`scrollHeight` over
 * `clientHeight`); the search cells check THE LAW against the facts read at
 * each letter (its option while listed, else the first milestone matched,
 * else the create option). The reads compare the descendant's VALUE with the
 * selected option's id (a relation), never a literal index (hazard 4). Every
 * read settles past Vue's flush and the exit fade (hazard 6). The gap pressed
 * is read from the first two rows' boxes (hazard 7). The repeated Enter is
 * DISPATCHED with `repeat: true` (hazard 8: Chromium's auto-repeat cannot be
 * timed). The Enter cells write on the journey's own runs, read the write
 * back through the API, and reset it through the API (hazard 9).
 *
 * ON THE TIP (task 1.1), RED: every open lands focus on the engine's panel;
 * Tab from the field stands on the first option instead of leaving; nothing
 * names the cursor; an assigned run's first open rests the fill on the clear
 * row and Enter on the field clears the assignment; an unassigned run's Enter
 * on the field assigns the first milestone; a search drops the fill off the
 * list; a press on the gap moves focus off the field. GREEN on the tip and
 * staying green (the guards): Escape returns the trigger, Tab from the
 * trigger enters the field, the arrow walk's wrap, the pick and the create by
 * a row's press, and axe over the panel (it read zero before this change).
 *
 * THE PAIRS (tasks 1.3 and 6.6): MPK_PAIRS_DIR=<dir> keeps each theme and
 * width's shots (the picker closed, open by the pointer, open by the
 * keyboard), clipped round the panel, for the BEFORE (the tip's build) and
 * the AFTER (this change's): the ring on the field is the one difference.
 *
 * fix-narrow-tier-overflow (item 2, design 1.2 and design 5, P2.2) ADDS THE
 * LONG NAME's CELL at 1440 and 390 touch, both themes: the cell's own
 * 97-character milestone (found or created through the public API, removed
 * after: the world's count of ten stands for every other cell) lists with its
 * name span ELLIPSIZED (scrollWidth over clientWidth) and the ROW's `title`
 * the whole name (the house's pattern for an ellipsis: the trigger's, the
 * table's name cell), the span carrying none; the row stands a short name's
 * height. ON THE TIP no title rides the row or the span (a 97-character name
 * showed 236 of 614 px). THE MUTANTS: m2-a the title dropped; m2-b the title
 * bound on the name span.
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Locator, Page } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const PROJECT = 'demo'
const PANEL = '.tor-pop'
const POP = '[data-testid="milestone-pop"]'
const TRIGGER = '[data-testid="milestone-trigger"]'
const FIELD = '[data-testid="milestone-search"]'
const LIST = '[role="listbox"]'
const OPTION = `${POP} [role="option"]`
/** the engine's tabbable reader's selector (TorPopover's TABBABLE_SELECTOR),
 *  mirrored here to read the Tab order as a fact; never imported */
const TABBABLE = 'a[href], button, input, select, textarea, [tabindex], audio[controls], video[controls], summary'
/** the exit fade of the panel's close (the engine), plus a margin (hazard 6) */
const FADE = 450
const SIZES = [
  { width: 1440, height: 900, touch: false },
  { width: 390, height: 844, touch: true },
] as const
/** the world's eight milestones, named after the stamp: the assigned run's own is the fourth */
const LETTERS = ['alpha', 'beta', 'gamma', 'delta', 'epsilon', 'zeta', 'eta', 'theta']
const PAIRS = process.env.MPK_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })

// ── the world: the journey's own runs, milestones and empty project ──────

/** A LEFTOVER OF AN EARLIER RUN OF THIS FILE goes (Playwright restarts the
 *  worker after a failing test, so beforeAll and afterAll run once per
 *  restart; a run that died left its world standing): the public API refuses
 *  to delete an assigned milestone (409 milestone-assigned), so the runs the
 *  file names (visible or hidden) are cleared FIRST, then the milestones
 *  carry the prefix out. Unassigning is a clear (the server re-derives: no
 *  source rule names a run of this file, so it stays unassigned). */
async function sweep(request: APIRequestContext): Promise<void> {
  for (const show of ['', 'hidden']) {
    const runs = (await (await request.get(`${api(PROJECT)}/testruns`, { params: { limit: 200, ...(show ? { show } : {}) } })).json()) as { data: { id: string; title: string }[] }
    for (const r of runs.data) {
      if (r.title.startsWith('mpk-')) await request.post(milestoneUrl(PROJECT, r.id), { data: { milestoneId: '' } })
    }
  }
  const list = (await (await request.get(`${api(PROJECT)}/milestones?includeArchived=1`)).json()) as { data: Milestone[] }
  for (const m of list.data) {
    if (m.name.startsWith(CLEAN_PREFIX)) {
      const d = await request.delete(`${api(PROJECT)}/milestones/${encodeURIComponent(m.id)}`)
      expect(d.ok(), `the leftover milestone "${m.name}" is removed through the public API`).toBe(true)
    }
  }
}


const STAMP = Date.now().toString(36)
/** a leftover of an earlier run of this file (its afterAll never ran) carries the prefix without the stamp */
const CLEAN_PREFIX = 'mpk impl '
const PREFIX = `${CLEAN_PREFIX}${STAMP}`
const EMPTY_PROJECT = `zz mpk empty ${STAMP}`
type Milestone = { id: string; name: string }
type ListedMilestone = Milestone & { kind: string; status: string }
const world: { milestones: Milestone[]; assigned: string; free: string; emptyProject: string; emptyRun: string } = {
  milestones: [],
  assigned: '',
  free: '',
  emptyProject: '',
  emptyRun: '',
}
const own = (n: number): Milestone => world.milestones[n - 1]!

const api = (project: string) => `/api/v1/projects/${encodeURIComponent(project)}`
const milestoneUrl = (project: string, run: string) => `${api(project)}/testruns/${encodeURIComponent(run)}/milestone`

/** one testrun with two results (one failed), through the public API */
async function makeRun(request: APIRequestContext, project: string, ref: string): Promise<string> {
  const c = await request.post(`${api(project)}/testruns`, { data: { external_ref: ref, title: ref } })
  expect([200, 201], `the testrun ${ref} is created through the public API`).toContain(c.status())
  const body = (await c.json()) as { data?: { id: string } | null; id?: string }
  const id = (body.data?.id ?? body.id)!
  expect(id, `the testrun ${ref} has an id`).toBeTruthy()
  const start = Date.now() - 60_000
  const r = await request.post(`${api(project)}/testruns/${id}/results`, {
    data: [
      { uuid: `${ref}-ok`, name: 'checkout', status: 'passed', stage: 'finished', start, stop: start + 900 },
      { uuid: `${ref}-bad`, name: 'api/login', status: 'failed', stage: 'finished', start: start + 2000, stop: start + 3300 },
    ],
  })
  expect(r.status(), `the testrun ${ref} receives its results`).toBe(200)
  return id
}

/** the assigned run's truth, written by the API alone (hazard 9): its own milestone, or none */
async function resetAssigned(request: APIRequestContext, milestoneId: string = own(4).id): Promise<void> {
  const r = await request.post(milestoneUrl(PROJECT, world.assigned), { data: { milestoneId } })
  expect(r.ok(), `the assigned run's assignment is reset through the API (${milestoneId || 'cleared'})`).toBe(true)
}

test.beforeAll(async ({ request }) => {
  await sweep(request)
  // eight open milestones by the stamp: with the seed's two the list overflows
  for (const letter of LETTERS) {
    const name = `${PREFIX} ${letter}`
    const res = await request.post(`${api(PROJECT)}/milestones`, {
      data: { name, kind: 'milestone', description: 'journey-created (milestone-picker-keyboard-model)' },
    })
    expect(res.ok(), `the milestone ${letter} is created through the public API`).toBe(true)
    world.milestones.push({ id: ((await res.json()) as { data: { id: string } }).data.id, name })
  }
  world.assigned = await makeRun(request, PROJECT, `mpk-assigned-${STAMP}`)
  world.free = await makeRun(request, PROJECT, `mpk-free-${STAMP}`)
  // the fixture project of the journey's own (its id sorts after demo: no rail link of a later journey opens it)
  const p = await request.post('/api/v1/projects', { data: { name: EMPTY_PROJECT, description: 'journey-created (milestone-picker-keyboard-model): the empty project' } })
  expect([200, 201], 'the empty project is created through the public API').toContain(p.status())
  world.emptyProject = ((await p.json()) as { data: { id: string } }).data.id
  world.emptyRun = await makeRun(request, world.emptyProject, `mpk-empty-${STAMP}`)
  await resetAssigned(request)
  console.log(`world: assigned run ${world.assigned} (its own milestone ${own(4).name}), free run ${world.free}, empty project ${world.emptyProject} (run ${world.emptyRun}), stamp ${STAMP}`)
})

/** the project's assignable milestones, read through the API, in the server's own order (the order the list carries): the seed's stand in it too, so an id is looked up here, never among the world's alone */
async function assignableOf(request: APIRequestContext, project = PROJECT): Promise<ListedMilestone[]> {
  const all = ((await (await request.get(`${api(project)}/milestones?includeArchived=1`)).json()) as { data: ListedMilestone[] }).data
  return all.filter((m) => m.kind === 'milestone' && m.status !== 'archived')
}
const assignableNames = async (request: APIRequestContext, project = PROJECT): Promise<string[]> => (await assignableOf(request, project)).map((m) => m.name)

/** the run's assignment, read back through the API */
async function assignmentOf(request: APIRequestContext, project: string, run: string): Promise<Milestone | null> {
  const d = (await (await request.get(`${api(project)}/testruns/${encodeURIComponent(run)}`)).json()) as { data?: { milestone?: Milestone | null } | null; milestone?: Milestone | null }
  return d.data?.milestone ?? d.milestone ?? null
}

test.afterAll(async ({ request }) => {
  // the world's writes go first (a cell that created a milestone left its run assigned to it), then the milestones (the sweep reads the prefix: a milestone a cell created goes too)
  for (const run of [world.assigned, world.free]) {
    if (run) await request.post(milestoneUrl(PROJECT, run), { data: { milestoneId: '' } })
  }
  await sweep(request)
  // the runs are removed through the public API; the fixture project stays on the lane's scratch server (no route removes a project)
  for (const [project, run] of [[PROJECT, world.assigned], [PROJECT, world.free], [world.emptyProject, world.emptyRun]] as const) {
    if (project && run) await request.delete(`${api(project)}/testruns/${encodeURIComponent(run)}`)
  }
  world.milestones.length = 0
})

// ── the reads ─────────────────────────────────────────────────────────────

type OptFact = { id: string; kind: string; name: string; selected: boolean; tabindex: string | null; cur: boolean }
type FocusFact = {
  tag: string
  testid: string | null
  label: string | null
  text: string
  inPanel: boolean
  isPanel: boolean
  onTrigger: boolean
  focusVisible: boolean
  /** the inset ring: `.tor-ring-inset` turns the outline off and paints the ring as an inset box-shadow layer */
  outlined: boolean
  inset: boolean
  shadow: string
}
type Facts = {
  panel: boolean
  closing: boolean
  layers: number
  field: {
    role: string | null
    autocomplete: string | null
    expanded: string | null
    descendant: string | null
    hasDescendant: boolean
    focused: boolean
    value: string
  } | null
  list: { present: boolean; controlsIsList: boolean; rows: number; overflow: number; scrollTop: number }
  options: OptFact[]
  /** the descendant's reference resolves, under the listbox, to the selected option (a relation read in the page) */
  relation: boolean
  /** the selected option's box lies inside the listbox's box (the scroller's) */
  selInView: boolean
  /** the engine's reader, mirrored: the tabbable controls under the panel */
  tabbablesInPanel: string[]
  triggerExpanded: string | null
  triggerText: string
  focus: FocusFact
}

/** the picker's state as facts, read from the open panel; `at` is the trigger's index among the page's milestone triggers (the lane mounts one per row) */
async function readFacts(page: Page, at = 0): Promise<Facts> {
  return page.evaluate(
    ({ TABBABLE, POP, FIELD, TRIGGER, at }) => {
      const tabbable = (el: HTMLElement): boolean => {
        if (el.getAttribute('tabindex') === '-1') return false
        if (el.matches(':disabled') || el.closest('[inert], [hidden]')) return false
        if (el instanceof HTMLInputElement && el.type === 'hidden') return false
        for (let a: HTMLElement | null = el; a; a = a.parentElement) {
          if (a.style.display === 'none' || (a === el && a.style.visibility === 'hidden')) return false
        }
        return el.getClientRects().length > 0
      }
      const ring = (el: HTMLElement | null): { focusVisible: boolean; outlined: boolean; inset: boolean; shadow: string } => {
        if (!el) return { focusVisible: false, outlined: false, inset: false, shadow: '' }
        const cs = getComputedStyle(el)
        return { focusVisible: el.matches(':focus-visible'), outlined: cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) > 0, inset: /inset/.test(cs.boxShadow), shadow: cs.boxShadow }
      }
      const panel = Array.from(document.querySelectorAll<HTMLElement>('.tor-pop')).find((p) => p.querySelector(POP)) ?? null
      const f = document.querySelector<HTMLInputElement>(`${POP} ${FIELD}`)
      const list = document.querySelector<HTMLElement>(`${POP} [role="listbox"]`)
      const trig = document.querySelectorAll<HTMLElement>(TRIGGER)[at] ?? null
      const options: OptFact[] = Array.from(document.querySelectorAll<HTMLElement>(`${POP} [role="option"]`)).map((o) => ({
        id: o.id,
        kind: o.dataset.testid ?? '',
        name: (o.querySelector('.mst-opt-name')?.textContent ?? '').trim(),
        selected: o.getAttribute('aria-selected') === 'true',
        tabindex: o.getAttribute('tabindex'),
        cur: o.classList.contains('cur'),
      }))
      const a = document.activeElement as HTMLElement | null
      const desc = f?.getAttribute('aria-activedescendant') ?? null
      const descEl = desc ? document.getElementById(desc) : null
      const sel = options.find((o) => o.selected)
      const selEl = sel ? document.getElementById(sel.id) : null
      const lr = list?.getBoundingClientRect() ?? null
      const sr = selEl?.getBoundingClientRect() ?? null
      return {
        panel: !!panel,
        closing: panel?.classList.contains('tor-pop-closing') ?? false,
        layers: document.querySelectorAll('[data-tor-layer]').length,
        field: f
          ? {
              role: f.getAttribute('role'),
              autocomplete: f.getAttribute('aria-autocomplete'),
              expanded: f.getAttribute('aria-expanded'),
              descendant: desc,
              hasDescendant: f.hasAttribute('aria-activedescendant'),
              focused: document.activeElement === f,
              value: f.value,
            }
          : null,
        list: {
          present: !!list,
          controlsIsList: !!f && !!list && f.getAttribute('aria-controls') === list.id,
          rows: list?.children.length ?? 0,
          overflow: list ? list.scrollHeight - list.clientHeight : 0,
          scrollTop: list?.scrollTop ?? 0,
        },
        options,
        relation: !!desc && !!descEl && descEl.getAttribute('aria-selected') === 'true' && !!list?.contains(descEl),
        selInView: !!(lr && sr) && sr.top >= lr.top - 0.5 && sr.bottom <= lr.bottom + 0.5,
        tabbablesInPanel: panel ? Array.from(panel.querySelectorAll<HTMLElement>(TABBABLE)).filter(tabbable).map((el) => el.dataset.testid ?? el.tagName.toLowerCase()) : [],
        triggerExpanded: trig?.getAttribute('aria-expanded') ?? null,
        triggerText: (trig?.textContent ?? '').replace(/\s+/g, ' ').trim(),
        focus: a
          ? {
              tag: a.tagName.toLowerCase(),
              testid: (a.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null,
              label: a.getAttribute('aria-label'),
              text: (a.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 50),
              inPanel: !!panel?.contains(a),
              isPanel: a === panel,
              onTrigger: a === trig,
              ...ring(a),
            }
          : { tag: 'none', testid: null, label: null, text: '', inPanel: false, isPanel: false, onTrigger: false, ...ring(null) },
      }
    },
    { TABBABLE, POP, FIELD, TRIGGER, at },
  )
}

/** the landing read as the OUTCOME (hazard 1: the outcome, never the order), after a frame and the enter motion (reduced) */
async function readLanding(page: Page, at = 0): Promise<Facts> {
  await frame(page)
  await page.waitForTimeout(200)
  return readFacts(page, at)
}

const desc = (p: Facts): string =>
  `rows [${p.options.map((o) => `${o.name}${o.selected ? '*' : ''}`).join(' | ')}] descendant ${JSON.stringify(p.field?.descendant)} selected ${JSON.stringify(p.options.filter((o) => o.selected).map((o) => o.name))} expanded ${JSON.stringify(p.field?.expanded)} list ${p.list.present} overflow ${p.list.overflow}; focus ${JSON.stringify(p.focus)}`
const selectedName = (p: Facts): string | null => p.options.find((o) => o.selected)?.name ?? null
const focusName = (p: Facts): string => (p.focus.tag === 'none' ? 'nothing' : `${p.focus.tag}${p.focus.testid ? `[${p.focus.testid}]` : ''}${p.focus.isPanel ? ' (the engine panel)' : ''}`)

/** THE RELATION (hazard 4): with the cursor on an option, exactly one option reads selected and the field names THAT option */
function expectNamed(p: Facts, at: string): void {
  const sel = p.options.filter((o) => o.selected)
  expect.soft(sel.length, `${at}: exactly one option reads aria-selected="true" (${desc(p)})`).toBe(1)
  expect.soft(p.field?.descendant, `${at}: the field's aria-activedescendant is the selected option's id (${desc(p)})`).toBe(sel[0]?.id ?? null)
  expect.soft(p.relation, `${at}: the descendant resolves, under the listbox, to the selected option`).toBe(true)
  expect.soft(p.field?.expanded, `${at}: the field reads aria-expanded="true"`).toBe('true')
  expect.soft(p.field?.role, `${at}: the field reads role="combobox"`).toBe('combobox')
  expect.soft(p.field?.autocomplete, `${at}: the field reads aria-autocomplete="list"`).toBe('list')
  expect.soft(p.list.controlsIsList, `${at}: aria-controls names the listbox`).toBe(true)
}

/** with the cursor nowhere: the field names nothing and nothing reads selected */
function expectNowhere(p: Facts, at: string): void {
  expect.soft(p.field?.hasDescendant, `${at}: the field carries no aria-activedescendant (${desc(p)})`).toBe(false)
  expect.soft(p.options.filter((o) => o.selected).length, `${at}: no option reads selected (${desc(p)})`).toBe(0)
}

/** THE SETTLE's LAW against the facts: the cursor rests on the option it rested on (`before`) while that option is still listed; else, under a search, on the first milestone option listed and, with none, on the create option */
function expectSettled(before: Facts, now: Facts, at: string): void {
  expectNamed(now, at)
  const was = selectedName(before)
  if (was !== null && now.options.some((o) => o.name === was)) {
    expect.soft(selectedName(now), `${at}: its option while it is listed (${desc(now)})`).toBe(was)
    return
  }
  const firstMilestone = now.options.find((o) => o.kind === 'mst-opt-milestone')
  const create = now.options.find((o) => o.kind === 'mst-opt-create')
  expect.soft(selectedName(now), `${at}: its option left the list: the first milestone matched${create ? ', else the create option' : ''} (${desc(now)})`).toBe((firstMilestone ?? create)?.name ?? null)
  expect.soft(now.options.find((o) => o.selected)?.kind ?? '', `${at}: never the clear option by the search's own hand`).not.toBe('mst-opt-clear')
}

/** one animation frame: Vue's flush and the landing's tick are done by then */
async function frame(page: Page): Promise<void> {
  await page.evaluate(() => new Promise<void>((resolve) => requestAnimationFrame(() => resolve())))
}

/** the report page of a run of the world, its picker's trigger up */
async function gotoRun(page: Page, project: string, run: string): Promise<Locator> {
  await page.goto(`/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(run)}/report`)
  await appReady(page)
  const trigger = page.locator(TRIGGER).first()
  await expect(trigger, 'the milestone picker stands on the report head').toBeVisible()
  return trigger
}

/** the field focused: by the landing (the model), or, where the landing is the engine's (the tip: the BEFORE record's only road to the field), by a Tab from the trigger (the engine's K5). A no-op once the landing is the field's */
async function fieldFocused(page: Page, trigger: Locator): Promise<void> {
  if ((await readFacts(page)).field?.focused) return
  await trigger.focus()
  await page.keyboard.press('Tab')
  await frame(page)
}

/** open by the pointer (a tap under touch), the lazy list answered, the panel at rest */
async function openByPointer(page: Page, trigger: Locator, touch: boolean): Promise<void> {
  if (touch) await trigger.tap()
  else await trigger.click()
  await expect(page.locator(PANEL)).toBeVisible()
  await expect(page.locator(OPTION).first(), 'the lazy list answers: an option stands under the panel').toBeVisible()
  await page.waitForTimeout(450)
}

/** closed: the panel gone after the fade, no layer left */
async function expectClosed(page: Page, at: string): Promise<void> {
  await expect.soft(page.locator(PANEL), `${at}: the panel is gone after the fade`).toHaveCount(0, { timeout: FADE + 2_000 })
  await page.waitForTimeout(120)
  const p = await readFacts(page)
  console.log(`closed ${at}: focus ${focusName(p)} layers ${p.layers} trigger expanded ${p.triggerExpanded}`)
  expect.soft(p.panel || p.layers > 0, `${at}: the panel and its layer are gone`).toBe(false)
}

/** past a leg that left the panel up (the tip's Tab walk stands on an option): the layer stack's own close, then the fade */
async function ensureClosed(page: Page): Promise<void> {
  if (await page.locator(PANEL).count()) await page.keyboard.press('Escape')
  await page.locator(PANEL).waitFor({ state: 'detached', timeout: FADE + 2_000 }).catch(() => undefined)
}

/** the first tabbable control after the trigger (index `at` among the page's milestone triggers) in document order, outside every layer container (the engine's K3 landing), read while the panel is open */
async function tabbableAfterTrigger(page: Page, at = 0): Promise<{ tag: string; testid: string | null; text: string } | null> {
  return page.evaluate(
    ({ TABBABLE, TRIGGER, at }) => {
      const trig = document.querySelectorAll<HTMLElement>(TRIGGER)[at]
      if (!trig) return null
      const tabbable = (el: HTMLElement): boolean => {
        if (el.getAttribute('tabindex') === '-1') return false
        if (el.matches(':disabled') || el.closest('[inert], [hidden]')) return false
        for (let a: HTMLElement | null = el; a; a = a.parentElement) {
          if (a.style.display === 'none' || (a === el && a.style.visibility === 'hidden')) return false
        }
        return el.getClientRects().length > 0
      }
      const cands = Array.from(document.body.querySelectorAll<HTMLElement>(TABBABLE)).filter((el) => !el.closest('[data-tor-layer]') && tabbable(el))
      const next = cands.find((el) => !trig.contains(el) && Boolean(trig.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING))
      if (!next) return null
      return { tag: next.tagName.toLowerCase(), testid: (next.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null, text: (next.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40) }
    },
    { TABBABLE, TRIGGER, at },
  )
}

/** the focused element's identity, as the fact above names one */
async function focusedFact(page: Page): Promise<{ tag: string; testid: string | null; text: string } | null> {
  return page.evaluate(() => {
    const a = document.activeElement as HTMLElement | null
    if (!a || a === document.body) return null
    return { tag: a.tagName.toLowerCase(), testid: (a.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null, text: (a.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40) }
  })
}

/** put the cursor on the listed option `name` by the arrows alone: read where it rests, walk round the list */
async function cursorTo(page: Page, name: string, cell: string): Promise<void> {
  for (let attempt = 0; attempt < 3; attempt++) {
    const p = await readFacts(page)
    const n = p.options.length
    expect(n, `${cell}: options are listed for the cursor to walk`).toBeGreaterThan(0)
    const cur = p.options.findIndex((o) => o.selected)
    const want = p.options.findIndex((o) => o.name === name)
    expect(want, `${cell}: "${name}" is listed`).toBeGreaterThanOrEqual(0)
    const presses = cur < 0 ? want + 1 : (want - cur + n) % n
    for (let i = 0; i < presses; i++) await page.keyboard.press('ArrowDown')
    if (presses) {
      await frame(page)
      await page.waitForTimeout(80)
    }
    const after = await readFacts(page)
    if (after.options.findIndex((o) => o.selected) === want) return
  }
  throw new Error(`${cell}: the cursor did not reach "${name}"`)
}

/** type a search ONE LETTER AT A TIME (hazard 5), the law checked against the facts read after each letter */
async function typeLetters(page: Page, text: string, after: (typed: string, now: Facts, before: Facts) => void): Promise<void> {
  let typed = ''
  let before = await readFacts(page)
  for (const ch of text) {
    await page.keyboard.type(ch)
    typed += ch
    await frame(page)
    const now = await readFacts(page)
    after(typed, now, before)
    before = now
  }
}

/** the writes the page makes while a cell acts (every POST to a milestone route) */
function watchWrites(page: Page): () => { url: string; body: unknown }[] {
  const writes: { url: string; body: unknown }[] = []
  const onReq = (r: { method(): string; url(): string; postDataJSON(): unknown }): void => {
    if (r.method() === 'POST' && /\/milestones?(\/|$|\?)/.test(r.url())) writes.push({ url: r.url(), body: r.postDataJSON() })
  }
  page.on('request', onReq)
  return () => writes
}
const isAssign = (run: string) => (r: { request(): { method(): string }; url(): string }): boolean => r.request().method() === 'POST' && r.url().endsWith(`/testruns/${run}/milestone`)
const isCreate = (r: { request(): { method(): string }; url(): string }): boolean => r.request().method() === 'POST' && /\/milestones$/.test(r.url())

/** the panel's scan: axe over the open milestone panel at every impact level, gated at ZERO violations (design 4: C1 read zero with the overflowing list, with the create row alone and with the cursor nowhere) */
async function scanPanel(page: Page, theme: string, cell: string): Promise<void> {
  await expect(page.locator('html'), `${cell}: the theme before the scan`).toHaveAttribute('data-theme', theme)
  const results = await new AxeBuilder({ page }).include(PANEL).analyze()
  const ran = new Set<string>()
  for (const bucket of [results.passes, results.violations, results.incomplete, results.inapplicable]) for (const v of bucket) ran.add(v.id)
  const violations = results.violations.map((v) => `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`)
  const incomplete = results.incomplete.map((v) => `${v.id} x${v.nodes.length}`)
  console.log(`axe ${cell}: ${ran.size} rules ran; violations ${JSON.stringify(violations)}; incomplete (reported, not gated) ${JSON.stringify(incomplete)}`)
  expect(violations, `${cell}: axe reads ZERO violations over the panel at every impact level`).toEqual([])
}

/** the pair shot (tasks 1.3, 6.6): the panel and a 12px margin; closed, the trigger and its row's height */
async function pair(page: Page, name: string, target: 'panel' | 'trigger'): Promise<void> {
  if (!PAIRS) return
  const el = page.locator(target === 'panel' ? PANEL : TRIGGER).first()
  const b = (await el.boundingBox())!
  const vw = page.viewportSize()!.width
  const x = Math.max(0, b.x - 12)
  const y = Math.max(0, b.y - 12)
  const path = join(PAIRS, `${name}.png`)
  await page.screenshot({ path, clip: { x, y, width: Math.min(vw - x, b.width + 24), height: b.height + 24 } })
  console.log(`pair ${name}: ${path} (${target} at ${Math.round(b.x)},${Math.round(b.y)} ${Math.round(b.width)}x${Math.round(b.height)})`)
}

// ── the cells: pins 1 to 3, both themes, 1440 and 390 touch ──────────────

for (const theme of ['light', 'dark'] as const) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`${theme} at ${size.width}${size.touch ? ' touch' : ''}`, () => {
      test.use({
        viewport: { width: size.width, height: size.height },
        hasTouch: size.touch,
        isMobile: size.touch,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test(`pins 1 to 3: the landing, the Tab order, the named cursor`, async ({ page, request, clean }) => {
        test.setTimeout(150_000)
        const cell = `${tier} pins 1-3`
        const listed = await assignableNames(request)
        expect(listed.length, `${cell}: the world's eight with the seed's two stand in the project`).toBe(10)
        const trigger = await gotoRun(page, PROJECT, world.free)
        await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
        await pair(page, `${tier}-0-closed`, 'trigger')

        // PIN 1: the landing by the pointer (a tap under touch)
        await openByPointer(page, trigger, size.touch)
        let l = await readLanding(page)
        console.log(`landing ${cell} by the pointer: focus ${focusName(l)}; field ${JSON.stringify(l.field)}`)
        expect.soft(l.panel, `${cell}: the panel is up after the pointer's open`).toBe(true)
        expect.soft(l.field?.focused, `${cell}: the pointer's open lands on the field (focus reads ${focusName(l)})`).toBe(true)
        await pair(page, `${tier}-1-open-pointer`, 'panel')
        // the facts of the world, read before the cells act on it (hazard 5): the milestones listed, the list overflowing
        let p = await readFacts(page)
        expect(p.options.map((o) => o.name), `${cell}: the assignable milestones are listed in the server's order, no clear row (the run shows no assignment)`).toEqual(listed)
        expect(p.list.overflow, `${cell}: the list overflows its box (scrollHeight over clientHeight)`).toBeGreaterThan(0)
        expect(p.triggerText, `${cell}: the free run shows no assignment`).toContain('Unassigned')
        await page.keyboard.press('Escape')
        await expectClosed(page, `${cell}: Escape`)

        // PIN 1: the landing by Enter and by Space, the ring after the keyboard's open
        for (const key of ['Enter', 'Space']) {
          await trigger.focus()
          await page.keyboard.press(key)
          await expect(page.locator(PANEL)).toBeVisible()
          l = await readLanding(page)
          console.log(`landing ${cell} by ${key}: focus ${focusName(l)}; focus-visible ${l.focus.focusVisible}, inset ${l.focus.inset}, outlined ${l.focus.outlined}, shadow ${l.focus.shadow}`)
          expect.soft(l.panel, `${cell}: the panel is up after the ${key} open`).toBe(true)
          expect.soft(l.field?.focused, `${cell}: the ${key} open lands on the field (focus reads ${focusName(l)})`).toBe(true)
          expect.soft(l.focus.focusVisible && l.focus.inset && !l.focus.outlined, `${cell}: the field wears the house ring after the ${key} open (focus-visible ${l.focus.focusVisible}, inset ${l.focus.inset}, outlined ${l.focus.outlined})`).toBe(true)
          if (key === 'Enter') await pair(page, `${tier}-2-open-keyboard`, 'panel')
          await page.keyboard.press('Escape')
          await expectClosed(page, `${cell}: Escape after ${key}`)
        }
        expect.soft((await readFacts(page)).focus.onTrigger, `${cell}: Escape returns focus to the trigger (a guard, green on the tip)`).toBe(true)

        // PIN 2: Tab from the trigger of the OPEN panel enters the field (K5; a guard, green on the tip)
        await openByPointer(page, trigger, size.touch)
        await trigger.focus()
        await page.keyboard.press('Tab')
        await expect(page.locator(PANEL)).toBeVisible()
        await frame(page)
        p = await readFacts(page)
        console.log(`tab ${cell}: from the trigger landed on ${focusName(p)}; tabbables in the panel ${JSON.stringify(p.tabbablesInPanel)}`)
        expect.soft(p.field?.focused, `${cell}: a Tab from the trigger enters the field (K5)`).toBe(true)
        await page.keyboard.press('Escape')
        await expectClosed(page, `${cell}: Escape`)

        // PIN 2: the Tab order, read as facts while the panel is open
        await openByPointer(page, trigger, size.touch)
        const after = await tabbableAfterTrigger(page)
        p = await readFacts(page)
        console.log(`tab ${cell}: the first tabbable after the trigger (read while open) ${JSON.stringify(after)}; tabbables in the panel ${JSON.stringify(p.tabbablesInPanel)}; options' tabindex ${JSON.stringify([...new Set(p.options.map((o) => o.tabindex))])}`)
        expect(after, `${cell}: a tabbable control follows the trigger`).not.toBeNull()
        expect.soft(p.tabbablesInPanel, `${cell}: the engine's reader finds ONE tabbable control in the panel, the field`).toEqual(['milestone-search'])
        for (const o of p.options) expect.soft(o.tabindex, `${cell}: the option "${o.name}" is no tab stop`).toBe('-1')
        // the walk needs the field focused: on the tip only Tab from the trigger reaches it (the landing is the panel's)
        await page.locator(FIELD).focus()
        await page.keyboard.press('Tab')
        await expectClosed(page, `${cell}: Tab from the field`)
        const landed = await focusedFact(page)
        console.log(`tab ${cell}: from the field landed on ${JSON.stringify(landed)}`)
        expect.soft(landed?.tag ?? null, `${cell}: Tab from the field lands on the first tabbable after the trigger (${after!.tag}${after!.testid ? `[${after!.testid}]` : ''} "${after!.text}")`).toBe(after!.tag)
        expect.soft(landed?.testid ?? null, `${cell}: ... on ${after!.testid ?? after!.tag}`).toBe(after!.testid)
        expect.soft((await readFacts(page)).triggerExpanded, `${cell}: the trigger reads collapsed`).toBe('false')
        await ensureClosed(page)

        // PIN 2: Shift+Tab from the field closes on the trigger (K4)
        await openByPointer(page, trigger, size.touch)
        await page.locator(FIELD).focus()
        await page.keyboard.press('Shift+Tab')
        await expectClosed(page, `${cell}: Shift+Tab from the field`)
        expect.soft((await readFacts(page)).focus.onTrigger, `${cell}: Shift+Tab from the field closes on the trigger`).toBe(true)

        // PIN 3: with the cursor nowhere (a run that shows no assignment) the attribute is absent; the combobox's set
        await openByPointer(page, trigger, size.touch)
        p = await readFacts(page)
        expectNowhere(p, `${cell}: at open, the cursor nowhere`)
        expect.soft(p.field?.expanded, `${cell}: aria-expanded reads true with the listbox under the panel`).toBe('true')
        expect.soft(p.field?.role, `${cell}: the field reads role="combobox"`).toBe('combobox')
        expect.soft(p.field?.autocomplete, `${cell}: the field reads aria-autocomplete="list"`).toBe('list')
        expect.soft(p.list.controlsIsList, `${cell}: aria-controls names the listbox`).toBe(true)
        if (!size.touch) await scanPanel(page, theme, `${cell}: the cursor nowhere`)

        // PIN 3: the named cursor under the arrows, in the overflowing list (the scroll read)
        await page.locator(FIELD).focus()
        const names = p.options.map((o) => o.name)
        await page.keyboard.press('ArrowDown')
        await frame(page)
        await page.waitForTimeout(120)
        p = await readFacts(page)
        console.log(`cursor ${cell}: after ArrowDown from nowhere ${desc(p)}`)
        expectNamed(p, `${cell}: ArrowDown from nowhere`)
        expect.soft(selectedName(p), `${cell}: ArrowDown from nowhere takes the first listed option`).toBe(names[0] ?? null)
        if (!size.touch) {
          for (const name of [names[1]!, names[2]!]) {
            await cursorTo(page, name, cell)
            expectNamed(await readFacts(page), `${cell}: the cursor on "${name}"`)
          }
          // the pointer hovers a later row: the two move together
          await page.locator(OPTION).nth(3).hover()
          await frame(page)
          await page.mouse.move(2, 2)
          await frame(page)
          p = await readFacts(page)
          console.log(`cursor ${cell}: after the hover over the fourth row ${desc(p)}`)
          expectNamed(p, `${cell}: after the hover`)
          expect.soft(selectedName(p), `${cell}: the hover moved the cursor to the fourth row`).toBe(names[3] ?? null)
          await scanPanel(page, theme, `${cell}: the cursor on a row after the arrows and the hover`)
          await pair(page, `${tier}-3-cursor`, 'panel')
        }
        await page.keyboard.press('Escape')
        await expectClosed(page, `${cell}: Escape`)
        await clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

// ── pin 1's lane cell (task 4.3): the unassigned runs lane ────────────────

test('pin 1, the lane: the unassigned runs lane picker lands on the field; Tab closes onto the next control after the trigger', async ({ page, clean }) => {
  test.setTimeout(90_000)
  const cell = 'the lane'
  await page.emulateMedia({ colorScheme: 'light' })
  await page.addInitScript(() => localStorage.clear())
  await page.goto(`/projects/${PROJECT}/milestones?tab=unassigned`)
  await appReady(page)
  const row = page.locator(`[data-testid="unassigned-${world.free}"]`)
  await expect(row, `${cell}: the free run stands in the lane`).toBeVisible()
  const at = await row.locator(TRIGGER).evaluate((el) => [...document.querySelectorAll<HTMLElement>('[data-testid="milestone-trigger"]')].indexOf(el as HTMLElement))
  expect(at, `${cell}: the free run's picker is found among the lane's`).toBeGreaterThanOrEqual(0)
  await row.locator(TRIGGER).click()
  await expect(page.locator(OPTION).first(), `${cell}: the lazy list answers`).toBeVisible()
  await page.waitForTimeout(450)
  const l = await readLanding(page, at)
  console.log(`landing ${cell} by the click: focus ${focusName(l)}; field ${JSON.stringify(l.field)}`)
  expect.soft(l.field?.focused, `${cell}: the click lands on the field (focus reads ${focusName(l)})`).toBe(true)
  expect.soft(l.field?.expanded, `${cell}: aria-expanded reads true`).toBe('true')
  const after = await tabbableAfterTrigger(page, at)
  console.log(`tab ${cell}: the first tabbable after the lane's trigger (read while open) ${JSON.stringify(after)}`)
  expect(after, `${cell}: a tabbable control follows the trigger`).not.toBeNull()
  await page.keyboard.press('Tab')
  await expectClosed(page, `${cell}: Tab from the field`)
  const landed = await focusedFact(page)
  console.log(`tab ${cell}: from the field landed on ${JSON.stringify(landed)}`)
  expect.soft(landed?.tag ?? null, `${cell}: Tab closes onto the first tabbable after the trigger (${after!.tag}${after!.testid ? `[${after!.testid}]` : ''} "${after!.text}")`).toBe(after!.tag)
  expect.soft(landed?.testid ?? null, `${cell}: ... on ${after!.testid ?? after!.tag}`).toBe(after!.testid)
  await ensureClosed(page)
  // THE LANE MOUNTS ONE PICKER PER ROW, and a closing panel stays mounted through its 120ms exit fade beside the next picker's open one: two panels share the document, and no two ids among them are alike (every row's id carries its picker's own prefix; axe's duplicate-id)
  const triggers = page.locator('[data-testid^="unassigned-run_"] [data-testid="milestone-trigger"]')
  const n = await triggers.count()
  expect(n, `${cell}: the lane lists several runs`).toBeGreaterThan(1)
  await triggers.nth(at).click()
  await expect(page.locator(OPTION).first(), `${cell}: the first picker's list answers`).toBeVisible()
  await triggers.nth((at + 1) % n).click()
  const shared = await page.evaluate(() => {
    const panels = [...document.querySelectorAll<HTMLElement>('.tor-pop')]
    const ids = panels.flatMap((p) => [p.id, ...[...p.querySelectorAll<HTMLElement>('[id]')].map((el) => el.id)])
    const counts = new Map<string, number>()
    for (const id of ids) counts.set(id, (counts.get(id) ?? 0) + 1)
    return { panels: panels.length, ids: ids.length, duplicates: [...counts].filter(([, c]) => c > 1).map(([id]) => id), fields: panels.map((p) => (p.querySelector<HTMLInputElement>('[data-testid="milestone-search"]')?.getAttribute('aria-controls') ?? 'none')) }
  })
  console.log(`lane ${cell}: through the exit fade ${shared.panels} panel(s) in the document, ${shared.ids} ids among them, duplicates ${JSON.stringify(shared.duplicates)}; the fields control ${JSON.stringify(shared.fields)}`)
  expect.soft(shared.duplicates, `${cell}: no two ids alike while two panels share the document`).toEqual([])
  expect.soft(new Set(shared.fields).size, `${cell}: each field controls a listbox of its own`).toBe(shared.fields.length)
  await page.keyboard.press('Escape')
  await ensureClosed(page)
  await clean(`${cell}: zero failed fetches`)
})

// ── pins 4 to 8 at 1440, in both themes ───────────────────────────────────

for (const theme of ['light', 'dark'] as const) {
  test.describe(`${theme} at 1440: pins 4 to 8`, () => {
    test.use({ viewport: { width: 1440, height: 900 }, colorScheme: theme, reducedMotion: 'reduce' })

    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: theme })
      await page.addInitScript(() => localStorage.clear())
    })

    test('pin 4: the open hands the cursor the run own row: an assigned run first open (the lazy answer), a cached open, and an unassigned run', async ({ page, request, clean }) => {
      test.setTimeout(120_000)
      const cell = `${theme} pin 4`
      await resetAssigned(request)
      expect((await assignmentOf(request, PROJECT, world.assigned))?.id, `${cell}: the assigned run's truth, read through the API`).toBe(own(4).id)
      // the assignable milestones, read through the API: the order the list carries is the server's own
      const listed = await assignableNames(request)
      expect(listed.length, `${cell}: ten assignable milestones stand in the project (the world's eight and the seed's two)`).toBe(10)
      const trigger = await gotoRun(page, PROJECT, world.assigned)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      expect((await readFacts(page)).triggerText, `${cell}: the trigger names the run's milestone`).toContain(own(4).name)
      const writes = watchWrites(page)

      // FIRST open: the list still to load
      await trigger.click()
      await expect(page.locator(OPTION).first(), `${cell}: the lazy answer lands`).toBeVisible()
      await frame(page)
      await page.waitForTimeout(450)
      let p = await readFacts(page)
      console.log(`${cell}: the first open ${desc(p)}; focus ${focusName(p)}`)
      expect(p.options.map((o) => o.name), `${cell}: the clear row stands first, then the assignable milestones in the server's order`).toEqual(['Unassigned', ...listed])
      expectNamed(p, `${cell}: the first open hands the cursor the run's own row`)
      expect(selectedName(p), `${cell}: the cursor rests on the current assignment's option`).toBe(own(4).name)
      expect.soft(p.options.find((o) => o.selected)?.cur ?? false, `${cell}: the current row keeps its own style`).toBe(true)
      expect.soft(p.field?.focused, `${cell}: the open landed on the field`).toBe(true)
      await scanPanel(page, theme, `${cell}: the cursor on the run's own row`)
      // Enter writes that same milestone and closes
      await fieldFocused(page, trigger)
      const wrote = page.waitForResponse(isAssign(world.assigned))
      await page.keyboard.press('Enter')
      expect((await wrote).request().postDataJSON(), `${cell}: Enter writes the current milestone (the manual source)`).toEqual({ milestoneId: own(4).id })
      await expectClosed(page, `${cell}: Enter`)
      expect((await assignmentOf(request, PROJECT, world.assigned))?.id, `${cell}: the write read back through the API`).toBe(own(4).id)

      // a CACHED open (the master's ruling on round 3's second gap): the run's own row named at once, though the cursor stood elsewhere at the close
      await trigger.click()
      await expect(page.locator(PANEL)).toBeVisible()
      await frame(page)
      p = await readFacts(page)
      console.log(`${cell}: the cached open ${desc(p)}`)
      expectNamed(p, `${cell}: the cached open names the run's own row at once`)
      expect(selectedName(p), `${cell}: ... the current assignment's option, at once`).toBe(own(4).name)
      await fieldFocused(page, trigger)
      await page.keyboard.press('ArrowDown')
      await frame(page)
      expect(selectedName(await readFacts(page)), `${cell}: the cursor walked off the run's own row`).not.toBe(own(4).name)
      await page.keyboard.press('Escape')
      await expectClosed(page, `${cell}: Escape`)
      await trigger.click()
      await expect(page.locator(PANEL)).toBeVisible()
      await frame(page)
      p = await readFacts(page)
      console.log(`${cell}: the cached open again ${desc(p)}`)
      expectNamed(p, `${cell}: the cached open again`)
      expect(selectedName(p), `${cell}: the run's own row, not the row the cursor stood on at the close`).toBe(own(4).name)
      await page.keyboard.press('Escape')
      await expectClosed(page, `${cell}: Escape`)
      expect(writes(), `${cell}: nothing else was written`).toHaveLength(1)
      await clean(`${cell}: zero failed fetches (the assigned run)`)

      // an unassigned run: the open with its rows cached; nothing named, Enter quiet, the run stays unassigned
      const freeTrigger = await gotoRun(page, PROJECT, world.free)
      expect((await readFacts(page)).triggerText, `${cell}: the free run shows no assignment`).toContain('Unassigned')
      await openByPointer(page, freeTrigger, false)
      p = await readFacts(page)
      expectNowhere(p, `${cell}: the unassigned run's first open`)
      await page.keyboard.press('Escape')
      await expectClosed(page, `${cell}: Escape`)
      let lists = 0
      const onList = (r: { method(): string; url(): string }): void => {
        if (r.method() === 'GET' && /\/milestones\?/.test(r.url())) lists++
      }
      page.on('request', onList)
      const freeWrites = watchWrites(page)
      await openByPointer(page, freeTrigger, false)
      await frame(page)
      p = await readFacts(page)
      console.log(`${cell}: the unassigned run's cached open ${desc(p)}; list fetches ${lists}`)
      expect(lists, `${cell}: the second open reads the cached rows (no second fetch)`).toBe(0)
      expectNowhere(p, `${cell}: the unassigned run's cached open`)
      await fieldFocused(page, freeTrigger)
      await page.keyboard.press('Enter')
      await page.waitForTimeout(300)
      expect(freeWrites(), `${cell}: Enter is quiet with the cursor nowhere`).toEqual([])
      expect.soft((await readFacts(page)).panel, `${cell}: the picker stays open`).toBe(true)
      expect(await assignmentOf(request, PROJECT, world.free), `${cell}: the run stays unassigned, read through the API`).toBeNull()
      await page.keyboard.press('Escape')
      await expectClosed(page, `${cell}: Escape`)
      await clean(`${cell}: zero failed fetches (the free run)`)
    })

    test('pin 5: the cursor belongs to an option across a search, typed and cleared a letter at a time; the create option creates and assigns', async ({ page, request, clean }) => {
      test.setTimeout(150_000)
      const cell = `${theme} pin 5`
      await resetAssigned(request)
      const trigger = await gotoRun(page, PROJECT, world.assigned)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      await openByPointer(page, trigger, false)
      let p = await readFacts(page)
      expectNamed(p, `${cell}: at open`)
      expect(selectedName(p), `${cell}: the cursor rests on the run's own row`).toBe(own(4).name)
      const rest = p.options.map((o) => o.name)
      expect(rest[0], `${cell}: the clear row stands first at rest`).toBe('Unassigned')
      await page.locator(FIELD).focus()
      // "alpha" a letter at a time: while delta is matched the cursor stays on it; once it has left the list, the first milestone matched
      await typeLetters(page, 'alpha', (typed, now, before) => {
        console.log(`${cell}: "${typed}" ${desc(now)}`)
        expectSettled(before, now, `${cell}: "${typed}"`)
      })
      p = await readFacts(page)
      expect(p.options.map((o) => o.name), `${cell}: "alpha" lists its match and the create option`).toEqual([own(1).name, 'alpha'])
      expect(selectedName(p), `${cell}: its option left the list: the first milestone matched, not the create option`).toBe(own(1).name)
      // cleared a letter at a time to nothing: the cursor stays on its option while it is listed; never the clear row
      for (let i = 0; i < 'alpha'.length; i++) {
        await page.keyboard.press('Backspace')
        await frame(page)
        const now = await readFacts(page)
        console.log(`${cell}: cleared to "${'alpha'.slice(0, 'alpha'.length - 1 - i)}" ${desc(now)}`)
        expectSettled(p, now, `${cell}: cleared a letter`)
        expect.soft(now.options.find((o) => o.selected)?.kind ?? '', `${cell}: cleared: never the clear option`).not.toBe('mst-opt-clear')
        p = now
      }
      expect(p.field?.value, `${cell}: the search is cleared`).toBe('')
      expect(p.options.map((o) => o.name), `${cell}: cleared, the list is at rest again`).toEqual(rest)
      expect(selectedName(p), `${cell}: cleared: the cursor is still on its option, the one it kept while listed`).toBe(own(1).name)
      if (theme === 'light') await scanPanel(page, theme, `${cell}: the search cleared`)
      // a name matching no milestone, a letter at a time: the prefix matches the world's milestones (its option stays), the fresh name rests the cursor on the create option, a new one at each letter
      const fresh = `${PREFIX} omega`
      const created = page.waitForResponse(isCreate)
      const assigned = page.waitForResponse(isAssign(world.assigned))
      await typeLetters(page, fresh, (typed, now, before) => {
        console.log(`${cell}: typed "${typed.slice(-7)}" rows [${now.options.map((o) => o.name.slice(-7)).join(' | ')}] selected ${JSON.stringify(now.options.filter((o) => o.selected).map((o) => o.name.slice(-7)))}`)
        expectSettled(before, now, `${cell}: typed "${typed.slice(-7)}"`)
        if (!now.options.some((o) => o.kind === 'mst-opt-milestone')) {
          expect(now.options.map((o) => o.kind), `${cell}: a name matching no milestone lists the create option alone`).toEqual(['mst-opt-create'])
          expect.soft(selectedName(now), `${cell}: the cursor rests on the create option`).toBe(typed)
          expect.soft(now.field?.expanded, `${cell}: the create row alone keeps the field expanded`).toBe('true')
        }
      })
      p = await readFacts(page)
      expect(p.field?.value, `${cell}: the field holds the fresh name`).toBe(fresh)
      expect(p.options.map((o) => o.kind), `${cell}: the fresh name matches no milestone: the create option alone`).toEqual(['mst-opt-create'])
      expectNamed(p, `${cell}: the create option, named`)
      await scanPanel(page, theme, `${cell}: the create row alone`)
      await page.keyboard.press('Enter')
      const createdBody = (await (await created).json()) as { data?: { id: string } }
      await assigned
      const newId = createdBody.data?.id
      expect(newId, `${cell}: Enter on the create option creates the milestone`).toBeTruthy()
      await expectClosed(page, `${cell}: Enter`)
      const back = await assignmentOf(request, PROJECT, world.assigned)
      expect(back?.id, `${cell}: ... and assigns it, read back through the API`).toBe(newId)
      expect(back?.name).toBe(fresh)
      // the write is reset through the API (hazard 9); the created milestone is the journey's own and goes
      await resetAssigned(request)
      await request.delete(`${api(PROJECT)}/milestones/${encodeURIComponent(newId!)}`)
      await clean(`${cell}: zero failed fetches`)
    })

    test('pin 6: from nowhere the first and the last, the walk wraps, the cursor row scrolls into view; a held Enter is quiet', async ({ page, request, clean }) => {
      test.setTimeout(120_000)
      const cell = `${theme} pin 6`
      const listed = await assignableOf(request)
      expect(listed.length, `${cell}: the world's milestones stand in the project`).toBe(10)
      const listedNames = listed.map((m) => m.name)
      const trigger = await gotoRun(page, PROJECT, world.free)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      const writes = watchWrites(page)
      await openByPointer(page, trigger, false)
      let p = await readFacts(page)
      const names = p.options.map((o) => o.name)
      expect(names, `${cell}: the assignable milestones are listed in the server's order`).toEqual(listedNames)
      expect(p.list.overflow, `${cell}: the list overflows its box`).toBeGreaterThan(0)
      expectNowhere(p, `${cell}: at open, the cursor nowhere`)
      await page.locator(FIELD).focus()
      await page.keyboard.press('ArrowDown')
      await frame(page)
      p = await readFacts(page)
      expectNamed(p, `${cell}: ArrowDown from nowhere`)
      expect(selectedName(p), `${cell}: ArrowDown from nowhere takes the first listed option`).toBe(names[0] ?? null)
      await page.keyboard.press('Escape')
      await expectClosed(page, `${cell}: Escape`)
      // a fresh open: nowhere again; ArrowUp takes the LAST (the run switcher's shape), scrolled into view
      await openByPointer(page, trigger, false)
      await page.locator(FIELD).focus()
      p = await readFacts(page)
      expectNowhere(p, `${cell}: the cached open, the cursor nowhere`)
      expect(p.list.scrollTop, `${cell}: the list stands at its top at open`).toBe(0)
      await page.keyboard.press('ArrowUp')
      await frame(page)
      await page.waitForTimeout(150)
      p = await readFacts(page)
      console.log(`${cell}: after ArrowUp from nowhere ${desc(p)}; scrollTop ${p.list.scrollTop} selInView ${p.selInView}`)
      expectNamed(p, `${cell}: ArrowUp from nowhere`)
      const last = names[names.length - 1]!
      expect(selectedName(p), `${cell}: ArrowUp from nowhere takes the last listed option`).toBe(last)
      expect(p.list.scrollTop, `${cell}: the list scrolled to reach the cursor's row`).toBeGreaterThan(0)
      expect(p.selInView, `${cell}: the cursor's row is scrolled into view`).toBe(true)
      await scanPanel(page, theme, `${cell}: the cursor on the last row`)
      // the walk wraps: past the last to the first, back before the first to the last
      await page.keyboard.press('ArrowDown')
      await frame(page)
      p = await readFacts(page)
      expectNamed(p, `${cell}: the walk wraps`)
      expect(selectedName(p), `${cell}: the walk wraps from the last to the first`).toBe(names[0] ?? null)
      await page.keyboard.press('ArrowUp')
      await frame(page)
      expect(selectedName(await readFacts(page)), `${cell}: the walk wraps from the first to the last`).toBe(last)
      // a REPEATED arrow keydown (the key held), DISPATCHED on the field: the arrows keep their repeat (the guard reads Enter alone)
      await page.evaluate((sel) => {
        document.querySelector(sel)!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp', repeat: true, bubbles: true, cancelable: true }))
      }, FIELD)
      await frame(page)
      p = await readFacts(page)
      expectNamed(p, `${cell}: a repeated ArrowUp`)
      expect(selectedName(p), `${cell}: a repeated ArrowUp still walks`).toBe(names[names.length - 2] ?? null)
      await page.keyboard.press('ArrowDown')
      await frame(page)
      expect(selectedName(await readFacts(page)), `${cell}: back on the last`).toBe(last)
      // a REPEATED Enter keydown (Enter held from the trigger's own activation), DISPATCHED on the field: it commits nothing
      await page.evaluate((sel) => {
        document.querySelector(sel)!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', repeat: true, bubbles: true, cancelable: true }))
      }, FIELD)
      await page.waitForTimeout(350)
      expect(writes(), `${cell}: the held Enter commits nothing`).toEqual([])
      expect((await readFacts(page)).panel, `${cell}: the picker stays open`).toBe(true)
      expect(await assignmentOf(request, PROJECT, world.free), `${cell}: the run stays unassigned, read through the API`).toBeNull()
      // the Enter that follows commits the cursor's option
      await page.keyboard.press('Enter')
      await expectClosed(page, `${cell}: Enter`)
      const lastId = listed.find((m) => m.name === last)!.id
      expect(writes().map((w) => w.body), `${cell}: Enter commits the cursor's option (the last)`).toEqual([{ milestoneId: lastId }])
      expect((await assignmentOf(request, PROJECT, world.free))?.id, `${cell}: the write read back through the API`).toBe(lastId)
      // reset through the API (hazard 9): cleared, the run is unassigned again (no source rule names it)
      const clear = await request.post(milestoneUrl(PROJECT, world.free), { data: { milestoneId: '' } })
      expect(clear.ok(), `${cell}: the free run's assignment is reset through the API`).toBe(true)
      expect(await assignmentOf(request, PROJECT, world.free), `${cell}: the free run is unassigned again`).toBeNull()
      await clean(`${cell}: zero failed fetches`)
    })

    test('pin 7: a pointer press keeps the field focus: the gap between two rows, the content own padding beside the list; a row press commits', async ({ page, request, clean }) => {
      test.setTimeout(120_000)
      const cell = `${theme} pin 7`
      const listed = await assignableOf(request)
      expect(listed.length, `${cell}: the world's milestones stand in the project`).toBe(10)
      const trigger = await gotoRun(page, PROJECT, world.free)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      await openByPointer(page, trigger, false)
      const p0 = await readFacts(page)
      expect(p0.options.map((o) => o.name), `${cell}: the assignable milestones are listed in the server's order`).toEqual(listed.map((m) => m.name))
      await page.locator(FIELD).focus()
      expect((await readFacts(page)).field?.focused, `${cell}: the field holds focus before the presses`).toBe(true)
      const classAt = (x: number, y: number): Promise<string | null> => page.evaluate(([px, py]) => document.elementFromPoint(px, py)?.getAttribute('class') ?? null, [x, y])
      // the gap pressed is READ from the first two rows' boxes (hazard 7)
      const r0 = (await page.locator(OPTION).nth(0).boundingBox())!
      const r1 = (await page.locator(OPTION).nth(1).boundingBox())!
      const gap = r1.y - (r0.y + r0.height)
      console.log(`${cell}: the first two rows' boxes ${JSON.stringify(r0)} ${JSON.stringify(r1)}: the gap ${gap}px`)
      expect(gap, `${cell}: a gap stands between two rows`).toBeGreaterThan(0)
      const gx = r0.x + r0.width / 2
      const gy = r0.y + r0.height + gap / 2
      // the content's own padding beside the list (`.mst-pop`: 8px round its content), NOT the engine panel's ring round it
      const panelBox = (await page.locator(PANEL).boundingBox())!
      const popBox = (await page.locator(POP).boundingBox())!
      const listBox = (await page.locator(LIST).boundingBox())!
      const px = popBox.x + 4
      const py = Math.min(listBox.y + 20, popBox.y + popBox.height - 4)
      // the engine panel's own ring (`.tor-pop`: 12px round the content): the engine's, not the host's
      const ex = panelBox.x + 6
      const ey = panelBox.y + panelBox.height / 2
      console.log(`${cell}: panel ${JSON.stringify(panelBox)} content ${JSON.stringify(popBox)} list ${JSON.stringify(listBox)}; the gap's element "${await classAt(gx, gy)}", the padding's "${await classAt(px, py)}", the engine ring's "${await classAt(ex, ey)}"`)
      expect(await classAt(gx, gy), `${cell}: the gap is the list's own box`).toContain('mst-list')
      expect(await classAt(px, py), `${cell}: the padding beside the list is the content root's own`).toContain('mst-pop')
      expect(await classAt(ex, ey), `${cell}: the ring round the content is the engine panel's own`).toContain('tor-pop')
      const writes = watchWrites(page)
      for (const [where, x, y] of [['the gap between two rows', gx, gy], ['the content own padding beside the list', px, py]] as const) {
        await page.mouse.click(x, y)
        await frame(page)
        await page.waitForTimeout(120)
        const p = await readFacts(page)
        console.log(`press ${cell}: on ${where}: focus ${focusName(p)} panel ${p.panel} closing ${p.closing}`)
        expect.soft(p.field?.focused, `${cell}: a press on ${where} keeps the field's focus (focus reads ${focusName(p)})`).toBe(true)
        expect.soft(p.panel && !p.closing, `${cell}: the picker stays open after a press on ${where}`).toBe(true)
      }
      expect(writes(), `${cell}: the two presses write nothing`).toEqual([])
      // THE BOUNDARY: the engine panel's own ring is the engine's: a press there rests focus on the panel, and one Tab returns to the field (untouched by this change)
      await page.mouse.click(ex, ey)
      await frame(page)
      await page.waitForTimeout(120)
      let p = await readFacts(page)
      console.log(`press ${cell}: on the engine panel's own ring: focus ${focusName(p)} panel ${p.panel}`)
      expect.soft(p.focus.isPanel, `${cell}: a press on the engine's own ring rests focus on the engine panel (the host's guard stops at the content)`).toBe(true)
      await page.keyboard.press('Tab')
      await frame(page)
      p = await readFacts(page)
      expect.soft(p.field?.focused, `${cell}: one Tab from the panel returns to the field`).toBe(true)
      expect(writes(), `${cell}: the ring's press writes nothing`).toEqual([])
      // a row's press commits it and closes the picker
      const rowName = p0.options[2]!.name
      const wrote = page.waitForResponse(isAssign(world.free))
      await page.locator(OPTION).nth(2).click()
      expect((await wrote).request().postDataJSON(), `${cell}: the row's press commits it as Enter does`).toEqual({ milestoneId: listed.find((m) => m.name === rowName)!.id })
      await expectClosed(page, `${cell}: the row's press`)
      expect((await assignmentOf(request, PROJECT, world.free))?.name, `${cell}: the write read back through the API`).toBe(rowName)
      const clear = await request.post(milestoneUrl(PROJECT, world.free), { data: { milestoneId: '' } })
      expect(clear.ok(), `${cell}: the free run's assignment is reset through the API`).toBe(true)
      await clean(`${cell}: zero failed fetches`)
    })

    test('pin 8, the load: an assigned run first open with the lazy answer HELD: no listbox, expanded false, nothing named; ArrowDown, Enter and a typed letter quiet, the assignment untouched; the answer lands and hands the cursor home', async ({ page, request, clean }) => {
      test.setTimeout(120_000)
      const cell = `${theme} pin 8 (the load)`
      await resetAssigned(request)
      expect((await assignmentOf(request, PROJECT, world.assigned))?.id, `${cell}: the assigned run's truth, read through the API`).toBe(own(4).id)
      // the lazy answer is HELD (the route lets it through 3s late: still a 200, so the battery's zero-failed-fetches guard holds; a failed load stays the unit tier's cell, a deliberate 5xx being a failed fetch)
      let held = true
      await page.route(/\/api\/v1\/projects\/[^/]+\/milestones\?/, async (route) => {
        if (held) await new Promise((r) => setTimeout(r, 3000))
        await route.continue()
      })
      const trigger = await gotoRun(page, PROJECT, world.assigned)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      const writes = watchWrites(page)
      await trigger.click()
      await expect(page.locator(POP)).toBeVisible()
      await expect(page.locator(`${POP} .mst-note`).first(), `${cell}: the loading note stands while the answer is held`).toBeVisible()
      await fieldFocused(page, trigger)
      let p = await readFacts(page)
      console.log(`${cell}: the answer held ${desc(p)}`)
      expect(p.list.present, `${cell}: no listbox is under the panel while the answer is held`).toBe(false)
      expect(p.field?.expanded, `${cell}: the field reads aria-expanded="false"`).toBe('false')
      expectNowhere(p, `${cell}: the answer held (the clear option held, no row)`)
      // the cursor bound to the options alone rests it on the unrendered clear option here, and Enter CLEARS the assignment (the unit tier's cell reads the same)
      await page.keyboard.press('ArrowDown')
      expectNowhere(await readFacts(page), `${cell}: ArrowDown during the load`)
      await page.keyboard.press('Enter')
      await page.keyboard.type('m')
      await frame(page)
      p = await readFacts(page)
      console.log(`${cell}: a letter typed during the load ${desc(p)}`)
      expect(p.field?.expanded, `${cell}: a letter typed during the load: the field reads aria-expanded="false"`).toBe('false')
      expectNowhere(p, `${cell}: a letter typed during the load (the create option held, no row)`)
      await page.keyboard.press('Backspace')
      await frame(page)
      await page.waitForTimeout(250)
      expect(writes(), `${cell}: the arrow, Enter and the letter during the load write nothing`).toEqual([])
      expect((await assignmentOf(request, PROJECT, world.assigned))?.id, `${cell}: the assignment untouched, read through the API`).toBe(own(4).id)
      expect((await readFacts(page)).panel, `${cell}: the picker stays open`).toBe(true)
      // the answer lands: the listbox appears and the settle hands the cursor home
      await expect(page.locator(OPTION).first(), `${cell}: the answer lands`).toBeVisible({ timeout: 10_000 })
      held = false
      await frame(page)
      await page.waitForTimeout(250)
      p = await readFacts(page)
      console.log(`${cell}: the answer landed ${desc(p)}`)
      expectNamed(p, `${cell}: the answer landed`)
      expect(selectedName(p), `${cell}: the answer hands the cursor home`).toBe(own(4).name)
      await scanPanel(page, theme, `${cell}: the answer landed`)
      await page.keyboard.press('Escape')
      await expectClosed(page, `${cell}: Escape`)
      await clean(`${cell}: zero failed fetches`)
    })

    test('pin 8: the empty state on the journey own project: expanded false, nothing named, Enter quiet; the create row raised on the empty note is named, the one selected, and Enter creates and assigns', async ({ page, request, clean }) => {
      test.setTimeout(120_000)
      const cell = `${theme} pin 8`
      const trigger = await gotoRun(page, world.emptyProject, world.emptyRun)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      await trigger.click()
      await expect(page.locator(POP)).toBeVisible()
      await expect(page.locator(`${POP} .mst-note`).first(), 'the list answers: a note stands under the panel').toBeVisible()
      await page.waitForTimeout(450)
      let p = await readFacts(page)
      console.log(`${cell}: the empty note ${desc(p)}`)
      expect(p.list.present, `${cell}: no listbox is under the panel`).toBe(false)
      expect(p.field?.expanded, `${cell}: the field reads aria-expanded="false"`).toBe('false')
      expectNowhere(p, `${cell}: the empty note`)
      const writes = watchWrites(page)
      await fieldFocused(page, trigger)
      await page.keyboard.press('ArrowDown')
      await page.keyboard.press('ArrowUp')
      await page.keyboard.press('Enter')
      await page.waitForTimeout(300)
      expect(writes(), `${cell}: the arrows and Enter are quiet on the empty note`).toEqual([])
      expect((await readFacts(page)).panel, `${cell}: the picker stays open`).toBe(true)
      expect(await assignmentOf(request, world.emptyProject, world.emptyRun), `${cell}: the run stays unassigned, read through the API`).toBeNull()
      await scanPanel(page, theme, `${cell}: the empty note`)
      // a name typed on the empty note raises the listbox with the create option alone
      const created = page.waitForResponse(isCreate)
      const assigned = page.waitForResponse(isAssign(world.emptyRun))
      await typeLetters(page, 'first', (typed, now) => {
        console.log(`${cell}: "${typed}" ${desc(now)}`)
        expect(now.options.map((o) => o.kind), `${cell}: "${typed}": the create row alone stands under the listbox`).toEqual(['mst-opt-create'])
        expect.soft(now.field?.expanded, `${cell}: "${typed}": the field reads aria-expanded="true"`).toBe('true')
        expectNamed(now, `${cell}: "${typed}"`)
        expect.soft(selectedName(now), `${cell}: "${typed}": the create option is the one selected`).toBe(typed)
      })
      p = await readFacts(page)
      expectNamed(p, `${cell}: the create row raised`)
      expect(p.list.overflow, `${cell}: one row does not overflow`).toBe(0)
      await scanPanel(page, theme, `${cell}: the create row alone`)
      // THE REVERSE EDGE ("an option is listed exactly while its row is rendered"): the name cleared a letter at a time, the create option is a new one at each letter and the cursor follows it; the last letter gone, the listbox falls with the create row: the field names nothing, reads expanded false, and axe reads zero (a descendant left naming the absent row reds aria-valid-attr-value, critical)
      for (let i = 'first'.length - 1; i >= 0; i--) {
        await page.keyboard.press('Backspace')
        await frame(page)
        const now = await readFacts(page)
        const typed = 'first'.slice(0, i)
        console.log(`${cell}: cleared to "${typed}" ${desc(now)}`)
        if (typed) {
          expect(now.options.map((o) => o.kind), `${cell}: cleared to "${typed}": the create row alone still stands`).toEqual(['mst-opt-create'])
          expectNamed(now, `${cell}: cleared to "${typed}"`)
          expect(selectedName(now), `${cell}: cleared to "${typed}": the cursor follows the create option, a new one at each letter`).toBe(typed)
        } else {
          expect(now.list.present, `${cell}: the last letter gone: no listbox is under the panel`).toBe(false)
          expect(now.field?.expanded, `${cell}: the last letter gone: the field reads aria-expanded="false"`).toBe('false')
          expectNowhere(now, `${cell}: the last letter gone`)
        }
      }
      await scanPanel(page, theme, `${cell}: the listbox fallen`)
      // the name typed again: the create row raised again, named, the one selected
      await typeLetters(page, 'first', (typed, now) => {
        expect(now.options.map((o) => o.kind), `${cell}: "${typed}" again: the create row alone stands under the listbox`).toEqual(['mst-opt-create'])
        expectNamed(now, `${cell}: "${typed}" again`)
        expect(selectedName(now), `${cell}: "${typed}" again: the create option is the one selected`).toBe(typed)
      })
      p = await readFacts(page)
      expectNamed(p, `${cell}: the create row raised again`)
      await page.keyboard.press('Enter')
      const createdBody = (await (await created).json()) as { data?: { id: string } }
      await assigned
      expect(createdBody.data?.id, `${cell}: Enter creates the milestone`).toBeTruthy()
      await expectClosed(page, `${cell}: Enter`)
      expect((await assignmentOf(request, world.emptyProject, world.emptyRun))?.name, `${cell}: ... and assigns it, read back through the API`).toBe('first')
      // the write is reset through the API (hazard 9): the run is unassigned FIRST (the public API refuses to delete an assigned milestone: 409), then the journey's milestone goes
      const cleared = await request.post(milestoneUrl(world.emptyProject, world.emptyRun), { data: { milestoneId: '' } })
      expect(cleared.ok(), `${cell}: the run's assignment is reset through the API`).toBe(true)
      const gone = await request.delete(`${api(world.emptyProject)}/milestones/${encodeURIComponent(createdBody.data!.id)}`)
      expect(gone.ok(), `${cell}: the created milestone is removed through the API`).toBe(true)
      await clean(`${cell}: zero failed fetches`)
    })
  })
}

// ── fix-narrow-tier-overflow, item 2: the long name's title (design 1.2, P2.2) ──

/** the journey's long milestone: the spec lane's 97 characters (design 0) */
const LONG_NAME = 'Release 2.0 the platform migration with the rebuilt ingestion pipeline and the new report anatomy'

for (const theme of ['light', 'dark'] as const) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`${theme} at ${size.width}${size.touch ? ' touch' : ''}: fix-narrow-tier-overflow P2.2`, () => {
      test.use({
        viewport: { width: size.width, height: size.height },
        hasTouch: size.touch,
        isMobile: size.touch,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test('P2.2: a 97-character milestone lists with its name span ellipsized and the ROW\'s title the whole name, the span carrying none; the row stands a short name\'s height', async ({ page, request, clean }) => {
        test.setTimeout(90_000)
        const cell = `${tier} P2.2`
        expect(LONG_NAME.length, 'the fixture\'s long name is 97 characters').toBe(97)
        // the cell's own row: a leftover of a dead run is reused, else it is created; removed after when this cell made it
        const leftover = (await assignableOf(request)).find((m) => m.name === LONG_NAME)
        let made = ''
        if (!leftover) {
          const res = await request.post(`${api(PROJECT)}/milestones`, { data: { name: LONG_NAME, kind: 'milestone', description: 'journey-created (fix-narrow-tier-overflow P2.2)' } })
          expect(res.ok(), `${cell}: the long milestone is created through the public API (${res.status()}: ${(await res.text()).slice(0, 120)})`).toBe(true)
          made = ((await res.json()) as { data: { id: string } }).data.id
        }
        try {
          const short = own(1)
          const trigger = await gotoRun(page, PROJECT, world.free)
          await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
          await openByPointer(page, trigger, size.touch)
          const longRow = page.locator(OPTION).filter({ hasText: LONG_NAME })
          const shortRow = page.locator(OPTION).filter({ hasText: short.name })
          await expect(longRow, `${cell}: the long milestone is listed`).toHaveCount(1)
          await expect(shortRow, `${cell}: a short milestone is listed beside it`).toHaveCount(1)
          const read = await longRow.evaluate((row) => {
            const span = row.querySelector<HTMLElement>('.mst-opt-name')!
            const r = row.getBoundingClientRect()
            const cs = getComputedStyle(span)
            return {
              title: row.getAttribute('title'),
              spanTitle: span.hasAttribute('title'),
              text: span.textContent?.trim() ?? '',
              scrollWidth: span.scrollWidth,
              clientWidth: span.clientWidth,
              textOverflow: cs.textOverflow,
              overflow: cs.overflow,
              height: r.height,
              accessible: (row.textContent ?? '').replace(/\s+/g, ' ').trim(),
            }
          })
          const shortHeight = (await shortRow.boundingBox())!.height
          console.log(`${cell}: the long row "${read.text.slice(0, 40)}…" (${read.text.length} characters): title ${JSON.stringify(read.title)}; the span ${read.clientWidth} of ${read.scrollWidth} px (${read.textOverflow}, ${read.overflow}), a title of its own: ${read.spanTitle ? 'yes' : 'none'}; the row ${read.height} tall, a short row ${shortHeight}`)
          expect(read.text, `${cell}: the row's text is the whole name`).toBe(LONG_NAME)
          // ELLIPSIZED (the measure: the span's content overflows its box)
          expect(read.scrollWidth, `${cell}: the name span's content overflows its box`).toBeGreaterThan(read.clientWidth)
          expect(read.textOverflow, `${cell}: the span ellipsizes`).toBe('ellipsis')
          // THE ROW's TITLE is the whole name (m2-a drops it; m2-b binds it on the span instead)
          expect(read.title, `${cell}: the ROW's title is the whole name`).toBe(LONG_NAME)
          expect(read.spanTitle, `${cell}: the name span carries no title of its own (one tooltip: the row's)`).toBe(false)
          expect(read.accessible, `${cell}: the row's accessible text carries the whole name`).toContain(LONG_NAME)
          // THE ROW's HEIGHT a short name's (one line: the ellipsis holds it)
          expect(Math.abs(read.height - shortHeight), `${cell}: the long row's height (${read.height}) is a short row's (${shortHeight})`).toBeLessThanOrEqual(0.5)
          await clean(`${cell}: zero failed fetches`)
        } finally {
          if (made) {
            const del = await request.delete(`${api(PROJECT)}/milestones/${encodeURIComponent(made)}`)
            expect([200, 204], `${cell}: the long milestone is removed through the API`).toContain(del.status())
          }
        }
      })
    })
  }
}
