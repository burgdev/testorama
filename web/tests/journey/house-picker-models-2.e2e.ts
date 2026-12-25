/**
 * house-picker-models-2 (openspec fix-house-picker-models-2, design 1 to 7; the product pins 1, 2, 6, 7, 8,
 * 10 to 14, 16, 17, 20 and the guard 18): the keyboard models of the house's search-first pickers, read on
 * the BUILT tree against the lane's own server (port 8983, a clean seed: the demo seed and the journey seed,
 * then this file's own world through the public API).
 *
 * ITEM 1, THE OPTIONS ARE NO TAB STOPS (pins 1, 2, 4): the grouping picker's and the filter picker's option
 * buttons carry `tabindex="-1"` and none is among the panel's tabbable controls (the engine's reader's selector
 * mirrored); the search is the first stop, the gallery's rows, the star and the nav (the grouping picker), the
 * nav's rows (the filter picker) the rest; Tab from the search rests on each in turn and the NEXT Tab closes the
 * panel on the first tabbable control after the trigger (a fact read while the panel is open), never on an option;
 * Shift+Tab from the search closes on the trigger (the bar's input for the filter picker); Tab from the trigger
 * enters the search (from the add verb the bar's controls come first); the arrows walk every row and Enter picks
 * the cursor's row; a row's press picks; axe reads zero over each panel in each state. The filter picker on the
 * page surface and once inline in the expand dialog (the walk passes to the dialog's next control).
 *
 * ITEM 3, THE FIRST-ESCAPE LAW (pins 6, 7, 8): AN IME's ESCAPE (a REAL composition through the CDP,
 * `Input.imeSetComposition`, then the browser's own Escape: its keydown carries `isComposing` true, read by a
 * capture-phase listener as a fact) LEAVES EVERY PICKER OPEN with its typed text kept and its cursor unmoved, in
 * the grouping, filter, run switcher and defect pickers, and the grouping picker's star form open with its name
 * kept, and the expand dialog's save form and named card standing under the same key with their typed values
 * kept, in the dialog and on the page; the milestone picker the model. THE FIRST REAL ESCAPE closes each picker
 * on its trigger with the URL unmoved, with a scope typed in the grouping and filter pickers ONE key, never two;
 * ON THE PAGE at 1440 the named card's or the save form's popover open and the bar's input focused by a REAL
 * click on its exposed right end (the exposed run COMPUTED by hit tests along the input's centre line, never
 * hard-coded): the first Escape closes the popover and the input keeps focus with the editing overlay standing;
 * the second blurs and collapses (the spec'd road). THE DIRTY ASK (pin 8, 1440 and 390 touch, both themes): a
 * DIRTY dialog (the save form's name typed; the named card's rename typed over a drifted draft; the draft
 * drifted, no panel open): the first Escape shows the inline ask naming what is lost, the dialog and its form
 * stay, the typed value kept, focus on Keep editing; Keep editing keeps all and returns to the field; the
 * Escape again asks again; Discard closes the dialog with its panels, no layer left, focus on the expand verb;
 * the dialog reopened shows no stale panel; a CLEAN dialog's first Escape (the picker open, no draft) closes as
 * today (the guard).
 *
 * ITEM 4, THE SETTLE SCROLL (pins 10 to 14): wherever the cursor comes to rest by the picker's own hand its row
 * lies whole inside the list's box: the milestone picker at its open (lazy and cached; the PAGE's scrollX and
 * scrollY unmoved beside the list's scrollTop: `scrollIntoView` climbs every scrollable ancestor on both axes);
 * the run switcher after its scope toggle and after a cleared search; the filter picker at 390 after a cleared
 * search; the grouping picker at 390 after a narrowed search; the HOVER moves the cursor and never the list's
 * scroll in three hosts (the guard), the arrows keeping theirs.
 *
 * ITEM 5, THE PARK (pins 16, 17): the defect picker's fresh answer with a linked row first parks the cursor on
 * the FIRST PICKABLE row (the second; the sixth with five linked first), named and the one selected, never the
 * linked one; Enter on it attaches that defect; at 390 the sixth row lies whole inside the box.
 *
 * ITEM 6, THE GROUP SCOPE (pin 20): the save form's `group` button disabled, its `title` the reason,
 * `aria-pressed` false; a save with `personal` answers 201; no request carries `scope: "group"`.
 *
 * THE WORLD is the spec lane's (design, THE MEASURE), made here through the public API in a beforeAll and
 * removed in an afterAll: ten open milestones by the stamp (with the seed's the list overflows the picker's
 * 264px box at both widths), the probe run assigned the LAST-listed one (read through the API: the picker
 * lists the API's order); twelve testruns of one ref, each created, given its result and FINISHED before the
 * next (a live run merges every later post of its ref into itself: measured by the spec lane), so the oldest
 * testrun of the project sits last under "All runs"; a run with two failed results and defects under two words
 * with linked rows first (the list answers a search newest first, limit 8: the linked ones are created LAST;
 * word 1: three candidates, the linked row first; word 2: eight candidates, five linked first); one saved
 * filter. EVERY FACT IS READ BEFORE A CELL ACTS: the registries landed (the nav rows' counts), the list's
 * overflow, the links, the answer's rows and their disabled flags. Every read settles past Vue's flush and the
 * exit fade; the Enter cells write on the journey's own world and reset through the API (never on a linked
 * row). A LEFTOVER of an earlier run of this file is swept by prefix (Playwright restarts the worker after a
 * failing test, so beforeAll and afterAll run once per restart). The defects carry the stamp and stay on the
 * lane's scratch server (no route removes a defect).
 *
 * ON THE TIP (task 0.1), RED where design 1 to 6 measured: Tab stands on option rows; the IME's Escape closes
 * four pickers and collapses the star form, and closes the save form and the named card with their typed values
 * in both mounts; the milestone picker's home row under the fold; the run switcher's cursor under the fold
 * after its toggle; the defect picker's cursor nowhere with pickable rows after a linked one; the `group` scope
 * enabled with no reason; the first Escape on a DIRTY dialog closes it, no ask. GREEN on the tip and staying
 * green (the guards): the first real Escape closes every picker; a clean dialog's first Escape closes it; the
 * arrows' walk and scroll; the hover moves the cursor only; axe zero over every panel.
 *
 * THE PAIRS (task 0.3 and 9.6): PKM2_PAIRS_DIR=<dir> keeps the BEFORE (the tip's build) and AFTER shots.
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, CDPSession, Locator, Page } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const PROJECT = 'demo'
const RUNS = `/projects/${PROJECT}/testruns`
const PANEL = '.tor-pop'
const DLG = '[data-testid="filter-dialog"]'
/** the engine's tabbable reader's selector (TorPopover's TABBABLE_SELECTOR), mirrored to read the Tab order as a fact; never imported */
const TABBABLE = 'a[href], button, input, select, textarea, [tabindex], audio[controls], video[controls], summary'
/** the exit fade of the engine's close, plus a margin */
const FADE = 450
const SIZES = [
  { width: 1440, height: 900, touch: false },
  { width: 390, height: 844, touch: true },
] as const
const THEMES = ['light', 'dark'] as const
const PAIRS = process.env.PKM2_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })
/** a missing element is a red cell, never a hang: the config sets no action timeout (the recipe's own choice), and a cell that waits forever on the tip would cost its whole test timeout per step */
test.use({ actionTimeout: 15_000, navigationTimeout: 30_000 })

// ── the world, through the public API ──────────────────────────────────────

const STAMP = Date.now().toString(36)
/** a leftover of an earlier run of this file (its afterAll never ran) carries the prefix without the stamp */
const CLEAN_PREFIX = 'pkm2 impl '
const PREFIX = `${CLEAN_PREFIX}${STAMP}`
const api = (p = PROJECT) => `/api/v1/projects/${encodeURIComponent(p)}`
type Id = { id: string; title?: string; name?: string }
/** the created entity's id off a POST's body: bare (`{ id }`: a testrun) or enveloped (`{ data: { id } }`: a milestone, a defect, a filter) */
const idOf = (body: unknown): string => ((body as { data?: { id?: string } | null; id?: string }).data?.id ?? (body as { id?: string }).id)!
type Milestone = { id: string; name: string }
const world: { milestones: Milestone[]; probe: string; runsRef: string; defRun: string; rFirst: string; rSecond: string; w1: string; w2: string; saved: string } = {
  milestones: [], probe: '', runsRef: '', defRun: '', rFirst: '', rSecond: '', w1: '', w2: '', saved: '',
}

/** one testrun with one passed result, finished at once (a live run merges every later post of its ref into itself) */
async function makeRun(request: APIRequestContext, ref: string, title: string, results: Record<string, unknown>[] = []): Promise<string> {
  const c = await request.post(`${api()}/testruns`, { data: { external_ref: ref, title } })
  expect([200, 201], `the testrun ${title} is created through the public API: ${c.status()}`).toContain(c.status())
  const id = idOf(await c.json())
  const start = Date.now() - 60_000
  const rows = results.length ? results : [{ uuid: `${title}-ok`, name: 'checkout', status: 'passed', stage: 'finished', start, stop: start + 900 }]
  const r = await request.post(`${api()}/testruns/${id}/results`, { data: rows })
  expect(r.status(), `the testrun ${title} receives its results`).toBe(200)
  if (c.status() === 201) {
    const f = await request.post(`${api()}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
    expect(f.status(), `the testrun ${title} finishes`).toBe(200)
  }
  return id
}

async function sweep(request: APIRequestContext): Promise<void> {
  // the runs first (unassigned, then removed), then the milestones (an assigned one is refused: 409)
  const runs = ((await (await request.get(`${api()}/testruns`, { params: { limit: 200 } })).json()) as { data: Id[] }).data
  for (const r of runs) {
    if (!r.title?.startsWith(CLEAN_PREFIX)) continue
    await request.post(`${api()}/testruns/${encodeURIComponent(r.id)}/milestone`, { data: { milestoneId: '' } })
    await request.delete(`${api()}/testruns/${encodeURIComponent(r.id)}`)
  }
  for (const show of ['hidden']) {
    const hidden = ((await (await request.get(`${api()}/testruns`, { params: { limit: 200, show } })).json()) as { data: Id[] }).data
    for (const r of hidden) if (r.title?.startsWith(CLEAN_PREFIX)) await request.delete(`${api()}/testruns/${encodeURIComponent(r.id)}`)
  }
  const list = ((await (await request.get(`${api()}/milestones?includeArchived=1`)).json()) as { data: Milestone[] }).data
  for (const m of list) if (m.name.startsWith(CLEAN_PREFIX)) await request.delete(`${api()}/milestones/${encodeURIComponent(m.id)}`)
  const filters = ((await (await request.get(`${api()}/filters`)).json()) as { data: Id[] }).data
  for (const f of filters) if (f.name?.startsWith(CLEAN_PREFIX)) await request.delete(`${api()}/filters/${encodeURIComponent(f.id)}`)
}

test.beforeAll(async ({ request }) => {
  await sweep(request)
  // ten open milestones by the stamp: with the seed's the list overflows the picker's box at both widths
  for (let i = 1; i <= 10; i++) {
    const name = `${PREFIX} m${String(i).padStart(2, '0')}`
    const res = await request.post(`${api()}/milestones`, { data: { name, kind: 'milestone', description: 'journey-created (house-picker-models-2)' } })
    expect(res.ok(), `the milestone ${i} is created through the public API`).toBe(true)
    world.milestones.push({ id: idOf(await res.json()), name })
  }
  // the probe run (newest of its ref): assigned the LAST-listed milestone of the API's order (the picker lists that order)
  world.runsRef = `${PREFIX} ref`
  for (let i = 1; i <= 12; i++) await makeRun(request, world.runsRef, `${PREFIX} run ${String(i).padStart(2, '0')}`)
  world.probe = await makeRun(request, `${PREFIX} probe`, `${PREFIX} probe`)
  const order = ((await (await request.get(`${api()}/milestones?includeArchived=1`)).json()) as { data: Milestone[] }).data
  const last = order.filter((m) => m.name.startsWith(PREFIX)).at(-1)!
  const a = await request.post(`${api()}/testruns/${world.probe}/milestone`, { data: { milestoneId: last.id } })
  expect(a.ok(), 'the probe run is assigned the last-listed milestone through the API').toBe(true)
  world.milestones = order.filter((m) => m.name.startsWith(PREFIX))
  // the defects world: a run with two failed results
  const now = Date.now() - 60_000
  world.defRun = await makeRun(request, `${PREFIX} defects`, `${PREFIX} defects`, [
    { uuid: `${PREFIX}-def-a`, name: 'pkm2 picker first', fullName: 'com.pkm2.PickerFirst', status: 'failed', stage: 'finished', start: now, stop: now + 900, statusDetails: { message: 'AssertionError: expected four items, got three' } },
    { uuid: `${PREFIX}-def-b`, name: 'pkm2 picker second', fullName: 'com.pkm2.PickerSecond', status: 'failed', stage: 'finished', start: now + 2000, stop: now + 2900, statusDetails: { message: 'AssertionError: expected a label, got none' } },
  ])
  await new Promise((r) => setTimeout(r, 800))
  const results = ((await (await request.get(`${api()}/testruns/${world.defRun}/results`, { params: { limit: 100 } })).json()) as { data: { id: string; name: string }[] }).data
  world.rFirst = results.find((r) => r.name === 'pkm2 picker first')!.id
  world.rSecond = results.find((r) => r.name === 'pkm2 picker second')!.id
  const mk = async (title: string): Promise<string> => idOf(await (await request.post(`${api()}/defects`, { data: { title, category: 'test', note: 'journey-created (house-picker-models-2)' } })).json())
  // word 1: C, B, then A; A linked to the first result (newest first: the linked row FIRST, two pickable after)
  world.w1 = `pkm2one${STAMP}`
  await mk(`${world.w1} C`)
  await mk(`${world.w1} B`)
  const A = await mk(`${world.w1} A`)
  expect((await request.post(`${api()}/results/${world.rFirst}/defects`, { data: { defectId: A } })).ok(), 'A is linked to the first result').toBe(true)
  // word 2: P3, P2, P1, then L1..L5, the five linked to the second result (eight candidates, five linked first)
  world.w2 = `pkm2two${STAMP}`
  await mk(`${world.w2} P3`)
  await mk(`${world.w2} P2`)
  await mk(`${world.w2} P1`)
  for (let i = 1; i <= 5; i++) {
    const L = await mk(`${world.w2} L${i}`)
    expect((await request.post(`${api()}/results/${world.rSecond}/defects`, { data: { defectId: L } })).ok(), `L${i} is linked to the second result`).toBe(true)
  }
  // one saved filter: the filter picker's Saved pane, the named card
  const sf = await request.post(`${api()}/filters`, { data: { name: `${PREFIX} saved`, filter: 'verdict == failed', favorite: true } })
  expect(sf.ok(), 'the saved filter is created through the public API').toBe(true)
  world.saved = idOf(await sf.json())
  console.log(`world: probe run ${world.probe} (its milestone ${last.name}, the last-listed), def run ${world.defRun} (first ${world.rFirst}, second ${world.rSecond}), words ${world.w1} / ${world.w2}, saved ${world.saved}, stamp ${STAMP}`)
})

test.afterAll(async ({ request }) => {
  await sweep(request)
  world.milestones.length = 0
})

// ── the reads ──────────────────────────────────────────────────────────────

type RowFact = { id: string; testid: string; name: string; selected: boolean; tabindex: string | null; disabled: boolean }
type Facts = {
  panel: boolean
  closing: boolean
  layers: number
  field: { value: string; descendant: string | null; focused: boolean; expanded: string | null } | null
  list: { scrollTop: number; scrollHeight: number; clientHeight: number; overflows: boolean } | null
  rows: RowFact[]
  /** the cursor's row against the list's box */
  cursor: { index: number; testid: string; name: string; inside: boolean; clippedAbove: number; clippedBelow: number; edgeAbove: number; edgeBelow: number; hitMiddle: boolean; hitTop: boolean } | null
  /** the page's own scroll, read beside the list's (the page guard of pin 10) */
  page: { scrollX: number; scrollY: number }
  tabbables: string[]
  focus: { tag: string; testid: string | null; text: string; inPanel: boolean; isPanel: boolean }
}

/** a picker's facts, read from the SHOWN engine panel (or the inline panel under the dialog when `inline`) */
async function readPicker(page: Page, inline = false): Promise<Facts> {
  return page.evaluate(
    ({ TABBABLE, PANEL, DLG, inline }) => {
      const isTabbable = (el: HTMLElement): boolean => {
        if (el.getAttribute('tabindex') === '-1') return false
        if (el.matches(':disabled') || el.closest('[inert], [hidden]')) return false
        if (el instanceof HTMLInputElement && el.type === 'hidden') return false
        for (let a: HTMLElement | null = el; a; a = a.parentElement) {
          if (a.style.display === 'none' || (a === el && a.style.visibility === 'hidden')) return false
        }
        return el.getClientRects().length > 0
      }
      const panels = Array.from(document.querySelectorAll<HTMLElement>(PANEL))
      const panel = inline ? (document.querySelector<HTMLElement>(`${DLG} [data-testid="filter-popover"]`) ?? null) : (panels.find((p) => !p.classList.contains('tor-pop-closing')) ?? null)
      const a = document.activeElement as HTMLElement | null
      const name = (el: HTMLElement | null): string => (el ? (el.dataset.testid ?? el.className.split(' ')[0] ?? el.tagName.toLowerCase()) : '')
      const focus = a
        ? { tag: a.tagName.toLowerCase(), testid: (a.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null, text: (a.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 50), inPanel: !!panel?.contains(a), isPanel: a === panel }
        : { tag: 'none', testid: null, text: '', inPanel: false, isPanel: false }
      if (!panel) return { panel: false, closing: panels.some((p) => p.classList.contains('tor-pop-closing')), layers: document.querySelectorAll('[data-tor-layer]').length, field: null, list: null, rows: [], cursor: null, page: { scrollX: window.scrollX, scrollY: window.scrollY }, tabbables: [], focus }
      const field = panel.querySelector<HTMLInputElement>('input[role="combobox"]')
      const list = panel.querySelector<HTMLElement>('[role="listbox"]')
      const opts = list ? Array.from(list.querySelectorAll<HTMLElement>('[role="option"]')) : []
      const desc = field?.getAttribute('aria-activedescendant') ?? null
      const rows: RowFact[] = opts.map((o) => ({ id: o.id, testid: o.dataset.testid ?? '', name: (o.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40), selected: o.getAttribute('aria-selected') === 'true', tabindex: o.getAttribute('tabindex'), disabled: o.getAttribute('aria-disabled') === 'true' }))
      const idx = rows.findIndex((r) => r.selected)
      const rowEl = idx >= 0 ? opts[idx] : null
      const lb = list?.getBoundingClientRect() ?? null
      const rb = rowEl?.getBoundingClientRect() ?? null
      return {
        panel: true,
        closing: panel.classList.contains('tor-pop-closing'),
        layers: document.querySelectorAll('[data-tor-layer]').length,
        field: field ? { value: field.value, descendant: desc, focused: document.activeElement === field, expanded: field.getAttribute('aria-expanded') } : null,
        list: list ? { scrollTop: list.scrollTop, scrollHeight: list.scrollHeight, clientHeight: list.clientHeight, overflows: list.scrollHeight > list.clientHeight } : null,
        rows,
        cursor: rowEl && rb && lb
          ? {
              index: idx, testid: rows[idx]!.testid, name: rows[idx]!.name,
              inside: rb.top >= lb.top - 0.5 && rb.bottom <= lb.bottom + 0.5,
              clippedAbove: Math.max(0, Math.round(lb.top - rb.top)), clippedBelow: Math.max(0, Math.round(rb.bottom - lb.bottom)),
              edgeAbove: Math.round(rb.top - lb.top), edgeBelow: Math.round(rb.bottom - lb.bottom),
              // THE HIT TEST (the UI review's UI-F3): a row parked flush under a STICKY section head is inside the box and hidden; the element at the row's middle (and at its top edge) must be the row's own
              hitMiddle: (() => { const h = document.elementFromPoint(rb.left + rb.width / 2, rb.top + rb.height / 2); return !!h && (h === rowEl || rowEl.contains(h)) })(),
              hitTop: (() => { const h = document.elementFromPoint(rb.left + rb.width / 2, rb.top + 1); return !!h && (h === rowEl || rowEl.contains(h)) })(),
            }
          : idx >= 0 ? { index: idx, testid: rows[idx]!.testid, name: rows[idx]!.name, inside: false, clippedAbove: -1, clippedBelow: -1, edgeAbove: -1, edgeBelow: -1, hitMiddle: false, hitTop: false } : null,
        page: { scrollX: window.scrollX, scrollY: window.scrollY },
        tabbables: Array.from(panel.querySelectorAll<HTMLElement>(TABBABLE)).filter(isTabbable).map(name),
        focus,
      }
    },
    { TABBABLE, PANEL, DLG, inline },
  )
}

/** IN THE PAGE: the expand dialog's state */
type DialogFacts = { dialog: boolean; ask: boolean; askLabel: string | null; panels: string[]; layers: number; saveName: string | null; renameOpen: boolean; renameValue: string | null; focus: string }
async function readDialog(page: Page): Promise<DialogFacts> {
  return page.evaluate((DLG) => {
    const dlg = document.querySelector<HTMLElement>(DLG)
    const ask = dlg?.querySelector<HTMLElement>('[data-testid="tor-dialog-ask"]')
    const a = document.activeElement as HTMLElement | null
    return {
      dialog: !!dlg && dlg.getClientRects().length > 0,
      ask: !!ask,
      askLabel: ask?.getAttribute('aria-label') ?? null,
      panels: Array.from(dlg?.querySelectorAll<HTMLElement>('[data-testid="filter-popover"], [data-testid="filter-save-popover"], [data-testid="filter-named-card"]') ?? []).filter((p) => p.getClientRects().length > 0).map((p) => p.dataset.testid ?? ''),
      layers: document.querySelectorAll('[data-tor-layer]').length,
      saveName: dlg?.querySelector<HTMLInputElement>('[data-testid="filter-save-name"]')?.value ?? null,
      renameOpen: !!dlg?.querySelector('[data-testid="filter-named-rename"]'),
      renameValue: dlg?.querySelector<HTMLInputElement>('[data-testid="filter-named-rename"]')?.value ?? null,
      focus: a ? `${a.tagName.toLowerCase()}${a.dataset.testid ? `[${a.dataset.testid}]` : ''}${a.hasAttribute('data-ask-keep') ? '[keep]' : ''}${a.hasAttribute('data-ask-discard') ? '[discard]' : ''}` : 'none',
    }
  }, DLG)
}

async function frame(page: Page): Promise<void> {
  await page.evaluate(() => new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))))
}
/** one animation frame and a breath: Vue's flush, the landings' task and the engine's enter motion are done */
const settle = (page: Page, ms = 350) => page.waitForTimeout(ms)
/** past a leg that left a panel up (the tip's Tab walk stands on an option; an IME leg leaves its composition in the field, whose first Escape is still the IME's): the stack's own key until the page is bare, each round's state read; an outside press is the engine's road where a third key closes nothing */
async function ensureClosed(page: Page): Promise<void> {
  for (let i = 0; i < 8; i++) {
    const st = await page.evaluate(() => ({ pop: document.querySelectorAll('.tor-pop').length, dlg: document.querySelectorAll('[data-testid="filter-dialog"]').length, layers: document.querySelectorAll('[data-tor-layer]').length }))
    if (!st.pop && !st.dlg && !st.layers) return
    if (i === 3) {
      // the engine's outside-pointerdown close: a press on the page's own top-left corner, outside every layer
      await page.mouse.click(4, 4)
    } else {
      await page.keyboard.press('Escape')
    }
    await page.waitForTimeout(500)
  }
  const st = await page.evaluate(() => ({ pop: document.querySelectorAll('.tor-pop').length, dlg: document.querySelectorAll('[data-testid="filter-dialog"]').length, layers: document.querySelectorAll('[data-tor-layer]').length }))
  console.log(`ensureClosed: the page is not bare after eight rounds: ${JSON.stringify(st)}`)
}
/** every layer gone: the stack's own key until the page is bare (a dirty dialog's ask answered with Discard) */
async function ensureBare(page: Page): Promise<void> {
  for (let i = 0; i < 6; i++) {
    const p = await page.evaluate(() => ({ pop: document.querySelectorAll('.tor-pop').length, dlg: document.querySelectorAll('[data-testid="filter-dialog"]').length, ask: document.querySelectorAll('[data-ask-discard]').length }))
    if (!p.pop && !p.dlg) return
    if (p.ask) await page.locator('[data-ask-discard]').first().click()
    else await page.keyboard.press('Escape')
    await page.waitForTimeout(450)
  }
}

/** the first tabbable control after a trigger element in document order, outside every layer container (the engine's K3 landing), read while the panel is open */
async function tabbableAfter(page: Page, triggerSel: string, afterSel?: string): Promise<{ tag: string; testid: string | null; text: string } | null> {
  return page.evaluate(
    ({ TABBABLE, triggerSel, afterSel }) => {
      const trig = afterSel ? document.querySelector(afterSel) : document.querySelector(triggerSel)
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
      const next = cands.find((el) => !trig!.contains(el) && Boolean(trig!.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING))
      if (!next) return null
      return { tag: next.tagName.toLowerCase(), testid: (next.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null, text: (next.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40) }
    },
    { TABBABLE, triggerSel, afterSel },
  )
}
async function focused(page: Page): Promise<{ tag: string; testid: string | null; text: string }> {
  return page.evaluate(() => {
    const a = document.activeElement as HTMLElement | null
    return a && a !== document.body ? { tag: a.tagName.toLowerCase(), testid: (a.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null, text: (a.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40) } : { tag: 'body', testid: null, text: '' }
  })
}

/** THE TAB WALK through an open panel from its focused landing: every stop read with the panel's state after that Tab; the walk ends on the Tab that closes the panel (its landing recorded) */
async function tabWalk(page: Page, cell: string, inline = false): Promise<{ inside: string[]; closing: string; out: string }> {
  const inside: string[] = []
  let closing = ''
  let out = ''
  for (let i = 0; i < 40; i++) {
    await page.keyboard.press('Tab')
    await page.waitForTimeout(120)
    const f = await readPicker(page, inline)
    const who = `${f.focus.tag}${f.focus.testid ? `[${f.focus.testid}]` : ''}`
    if (inline) {
      // the inline picker has no engine to close it: the walk ends where the focus LEAVES the in-flow panel for the dialog's next control
      const inPicker = await page.evaluate(() => {
        const pop = document.querySelector('[data-testid="filter-dialog"] [data-testid="filter-popover"]')
        const a = document.activeElement
        return !!(pop && a && pop.contains(a))
      })
      if (!inPicker) return { inside, closing: who, out: who }
      inside.push(who)
      continue
    }
    if (!f.panel && f.layers === 0) {
      if (!closing) closing = who
      out = who
      return { inside, closing, out }
    }
    if (!f.panel || f.closing) {
      closing = who
      continue
    }
    if (closing) {
      out = who
      return { inside, closing, out }
    }
    inside.push(who)
  }
  console.log(`${cell}: the Tab walk did not leave the panel in 40 Tabs`)
  return { inside, closing, out }
}

/** axe over the open panel at every impact level (serious to minor), gated at ZERO violations; the incomplete channel reported */
async function scanPanel(page: Page, include: string, cell: string): Promise<void> {
  const results = await new AxeBuilder({ page }).include(include).analyze()
  const violations = results.violations.map((v) => `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`)
  const incomplete = results.incomplete.map((v) => `${v.id} x${v.nodes.length}`)
  console.log(`axe ${cell}: ${results.passes.length + results.violations.length + results.incomplete.length + results.inapplicable.length} rules ran; violations ${JSON.stringify(violations)}; incomplete (reported, not gated) ${JSON.stringify(incomplete)}`)
  expect(violations, `${cell}: axe reads ZERO violations over the panel at every impact level`).toEqual([])
}

/** a REAL composition through the CDP, then the browser's own Escape: the keydown's `isComposing` read by a capture-phase listener as a fact */
async function imeEscape(page: Page, cdp: CDPSession, sel: string): Promise<{ before: string; after: string; keys: string[] }> {
  await page.locator(sel).first().focus()
  await page.evaluate(() => {
    const w = window as unknown as { __pkmKeys?: string[] }
    w.__pkmKeys = []
    document.addEventListener('keydown', (e) => w.__pkmKeys?.push(`${e.key} composing=${e.isComposing} prevented=${e.defaultPrevented}`), true)
  })
  await cdp.send('Input.imeSetComposition', { text: 'ka', selectionStart: 0, selectionEnd: 2 })
  await page.waitForTimeout(250)
  const before = await page.locator(sel).first().inputValue()
  await page.keyboard.press('Escape')
  await page.waitForTimeout(700)
  const keys = await page.evaluate(() => (window as unknown as { __pkmKeys?: string[] }).__pkmKeys ?? [])
  const after = await page.locator(sel).first().inputValue().catch(() => '<gone>')
  return { before, after, keys }
}

const shot = async (page: Page, name: string, target?: Locator) => {
  if (!PAIRS) return
  const path = join(PAIRS, `${name}.png`)
  if (target) {
    // a panel the tip already closed (no ask on a clean close: the dialog gone) is no shot: recorded, not waited for
    const b = await target.boundingBox({ timeout: 2_000 }).catch(() => null)
    if (!b) {
      console.log(`shot ${name}: its target is gone on this build; no shot`)
      return
    }
    const vw = page.viewportSize()!.width
    const x = Math.max(0, b.x - 12)
    const y = Math.max(0, b.y - 12)
    await page.screenshot({ path, clip: { x, y, width: Math.min(vw - x, b.width + 24), height: b.height + 24 } })
  } else await page.screenshot({ path })
  console.log(`shot ${name}: ${path}`)
}

// ── the roads ──────────────────────────────────────────────────────────────

/** the grouping picker's add-level trigger on the Test runs list; its registries landed (the nav rows' counts read as facts) */
async function openGrouping(page: Page, url = RUNS): Promise<Locator> {
  await page.goto(url)
  await appReady(page)
  const trig = page.getByTestId('group-by-add').first()
  await trig.waitFor({ timeout: 15_000 })
  // the registries land after open: wait for the nav rows' counts (a stable fact), never a sleep
  await page.waitForFunction(() => {
    const rows = Array.from(document.querySelectorAll('[data-testid^="group-by-add-nav-"]'))
    return rows.length === 0 || rows.every((r) => /\d/.test(r.textContent ?? ''))
  }, null, { timeout: 15_000 })
  return trig
}
async function openGroupingPicker(page: Page, touch: boolean): Promise<void> {
  const trig = page.getByTestId('group-by-add').first()
  if (touch) await trig.tap()
  else await trig.click()
  await page.waitForSelector(`${PANEL} [data-testid="group-by-add-search"]`, { timeout: 8_000 })
  await page.waitForFunction(() => {
    const rows = Array.from(document.querySelectorAll('[data-testid^="group-by-add-nav-"]'))
    return rows.length >= 2 && rows.every((r) => /\d/.test(r.textContent ?? ''))
  }, null, { timeout: 15_000 })
  await settle(page, 500)
}
/** the filter picker by Enter on the add verb (the keyboard road, the same at both tiers); a group's list showing */
async function openFilterPicker(page: Page, url = RUNS, inline = false): Promise<void> {
  const root = inline ? DLG : ''
  const verb = page.locator(`${root} [data-testid="filter-add"]`).first()
  if (inline) {
    await openDialog(page, url)
  } else {
    await page.goto(url)
    await appReady(page)
    await verb.waitFor({ timeout: 15_000 })
  }
  await verb.focus()
  await frame(page)
  await page.keyboard.press('Enter')
  await page.waitForSelector(`${root} [data-testid="filter-picker-search"]`, { timeout: 8_000 })
  await settle(page, 500)
  let f = await readPicker(page, inline)
  if (f.rows.length === 0) {
    await page.keyboard.press('PageDown')
    await settle(page, 500)
    f = await readPicker(page, inline)
  }
  expect(f.rows.length, `${inline ? 'the inline' : 'the'} filter picker lists a group's rows (a fact)`).toBeGreaterThan(2)
}
/** the expand dialog, its nested bar up */
async function openDialog(page: Page, url = RUNS): Promise<void> {
  await page.goto(url)
  await appReady(page)
  await page.getByTestId('filter-input').first().click()
  await settle(page, 400)
  // the Expand verb stands only with an applied filter (openspec simplify-filter-field, R7); on an
  // empty one the shortcut opens the dialog, and its opener is the input
  if (await page.getByTestId('filter-expand').count()) await page.getByTestId('filter-expand').first().click()
  else await page.keyboard.press('Control+Shift+F')
  await page.waitForSelector(`${DLG}:visible`, { timeout: 8_000 })
  await settle(page, 600)
}
/** a chip typed into the dialog's nested bar (the draft drifts) */
async function typeChip(page: Page, text: string): Promise<void> {
  const inp = page.locator(`${DLG} [data-testid="filter-input"]`).first()
  await inp.click()
  await inp.fill(text)
  await page.keyboard.press('Enter')
  await settle(page, 400)
}
/** the nested bar's verb pressed by the keyboard (focus, Enter) */
async function verbEnter(page: Page, tid: string): Promise<void> {
  const v = page.locator(`${DLG} [data-testid="${tid}"]`).first()
  await v.focus()
  await frame(page)
  await settle(page, 200)
  await v.focus()
  await frame(page)
  await page.keyboard.press('Enter')
  await page.waitForSelector(`${DLG} [data-testid="${tid === 'filter-save' ? 'filter-save-popover' : 'filter-popover'}"]`, { timeout: 8_000 })
  await settle(page, 400)
}
/** the report page of a run, its head up */
async function gotoRun(page: Page, run: string): Promise<void> {
  await page.goto(`/projects/${PROJECT}/testruns/${encodeURIComponent(run)}/report`)
  await appReady(page)
  await page.waitForSelector('[data-testid="run-switcher"]', { timeout: 15_000 })
  await settle(page, 500)
}
async function openSwitcher(page: Page): Promise<void> {
  await page.getByTestId('run-switcher').first().click()
  await page.waitForSelector(`${PANEL} [data-testid="run-switcher-filter"]`, { timeout: 8_000 })
  await settle(page, 700)
}
/** the defect picker on a result's Defects tab, the search answered and stable */
async function openDefectPicker(page: Page, resultId: string, word: string): Promise<void> {
  await page.goto(`/projects/${PROJECT}/testruns/${encodeURIComponent(world.defRun)}/report#${encodeURIComponent(resultId)}`)
  await page.waitForSelector('[data-testid="detail-tab-defects"]', { timeout: 15_000 })
  await page.getByTestId('detail-tab-defects').first().click()
  const verb = page.getByTestId('result-defect-links-attach').first()
  await verb.waitFor({ state: 'visible', timeout: 15_000 })
  await verb.click()
  await page.waitForSelector(`${PANEL} [data-testid="result-defect-links-picker-input"]`, { timeout: 8_000 })
  await settle(page, 400)
  await page.getByTestId('result-defect-links-picker-input').fill(word)
  await page.waitForSelector(`${PANEL} [data-testid="result-defect-links-picker-rows"] [role="option"]`, { timeout: 8_000 })
  let prev = -1
  for (let i = 0; i < 20; i++) {
    const n = await page.locator(`${PANEL} [data-testid="result-defect-links-picker-rows"] [role="option"]`).count()
    if (n === prev && n > 0) break
    prev = n
    await settle(page, 250)
  }
  await settle(page, 300)
}
const linksOf = async (request: APIRequestContext, r: string) => (((await (await request.get(`${api()}/results/${r}/defects`)).json()) as { data: unknown[] }).data ?? []).length

// ══ ITEM 1: the grouping picker's rows are no tab stops (pins 1 and 4) ══════════════════════════════════════

for (const theme of THEMES) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the grouping picker, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, deviceScaleFactor: size.touch ? 3 : 2, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test(`pin 1 and 4: the options are no tab stops; Tab from the search walks the gallery, the star and the nav, the next Tab closes after the trigger; Shift+Tab closes on the trigger; Tab from the trigger enters the search; the arrows walk, Enter picks, a row's press picks; axe zero`, async ({ page, clean }) => {
        test.setTimeout(150_000)
        const cell = `${tier} pin 1`
        await openGrouping(page)
        // a level set: the gallery (the built-ins) and the star show beside the field list
        await page.goto(`${RUNS}?group_by=verdict`)
        await appReady(page)
        await openGroupingPicker(page, size.touch)
        let f = await readPicker(page)
        expect(f.rows.length, `${cell}: options are listed (facts)`).toBeGreaterThan(2)
        for (const r of f.rows) {
          expect.soft(r.tabindex, `${cell}: ${r.testid} carries tabindex="-1" (on the tip the option buttons are tab stops: 4 of 10)`).toBe('-1')
          expect.soft(f.tabbables.includes(r.testid), `${cell}: ${r.testid} is no tabbable of the panel`).toBe(false)
        }
        const optStops = f.tabbables.filter((t) => t.startsWith('group-by-add-field-'))
        expect.soft(optStops, `${cell}: no option among the panel's tabbable controls`).toEqual([])
        expect.soft(f.tabbables[0], `${cell}: the search is the panel's first tabbable control`).toBe('group-by-add-search')
        for (const t of f.tabbables) expect.soft(t.startsWith('group-by-add-field-'), `${cell}: ${t} is no option`).toBe(false)
        console.log(`${cell}: the panel's tabbables ${JSON.stringify(f.tabbables)}; options ${f.rows.length}`)
        await shot(page, `item1-grouping-${cell}`, page.locator(PANEL))
        // Tab from the search: each stop inside, the closing Tab, the landing (the tabbable after the trigger: a fact read now)
        const after = await tabbableAfter(page, '[data-testid="group-by-add"]')
        await page.getByTestId('group-by-add-search').focus()
        const walk = await tabWalk(page, cell)
        console.log(`${cell}: the Tab walk from the search: ${walk.inside.length} stops inside ${JSON.stringify(walk.inside)}; the closing Tab lands on ${walk.closing}; the next on ${walk.out}; the tabbable after the trigger ${JSON.stringify(after)}`)
        expect.soft(walk.inside.some((s) => s.includes('group-by-add-field-')), `${cell}: the walk never stands on an option (on the tip it stands on four)`).toBe(false)
        expect.soft(walk.inside.length, `${cell}: the walk's count: the gallery's rows, the star and the nav's four rows alone (6 on this world: the search left out; on the tip 9)`).toBe(f.tabbables.length - 1)
        expect.soft(walk.closing.includes('group-by-add-field-'), `${cell}: the closing Tab lands on no option`).toBe(false)
        expect.soft(walk.closing, `${cell}: the closing Tab lands on the first tabbable control after the trigger`).toBe(`${after?.tag}${after?.testid ? `[${after.testid}]` : ''}`)
        await ensureClosed(page)
        // Shift+Tab from the search closes on the trigger; Tab from the trigger enters the search
        await page.goto(`${RUNS}?group_by=verdict`)
        await appReady(page)
        await openGroupingPicker(page, size.touch)
        await page.keyboard.press('Shift+Tab')
        await settle(page, FADE + 200)
        let who = await focused(page)
        console.log(`${cell}: Shift+Tab from the search: focus ${JSON.stringify(who)}`)
        expect.soft(who.testid, `${cell}: Shift+Tab from the search closes the picker on the trigger`).toBe('group-by-add')
        await page.getByTestId('group-by-add').first().focus()
        await page.keyboard.press('Tab')
        await settle(page, 150)
        who = await focused(page)
        console.log(`${cell}: Tab from the open trigger: focus ${JSON.stringify(who)}`)
        // the trigger's Tab enters the panel's first stop (the search) through the engine's K5
        expect.soft(who.testid === 'group-by-add-search' || (await page.locator(PANEL).count()) === 0, `${cell}: Tab from the trigger enters the search`).toBe(true)
        await ensureClosed(page)
        // the arrows walk every row; Enter picks the cursor's row (the URL carries the level)
        await page.goto(RUNS)
        await appReady(page)
        await openGroupingPicker(page, size.touch)
        await page.getByTestId('group-by-add-search').fill('lifecycle')
        await settle(page, 500)
        f = await readPicker(page)
        expect(f.rows.some((r) => r.name.startsWith('Lifecycle')), `${cell}: "lifecycle" lists the Lifecycle row with the none row (facts: ${JSON.stringify(f.rows.map((r) => r.name))})`).toBe(true)
        // the arrows walk EVERY row: ArrowDown wraps through the none row, ArrowUp returns to Lifecycle (the walk read, never assumed)
        await page.keyboard.press('ArrowDown')
        await settle(page, 200)
        let g = await readPicker(page)
        expect.soft(g.cursor?.index, `${cell}: ArrowDown walks on (the none row wraps in)`).not.toBe(f.cursor?.index)
        await page.keyboard.press('ArrowUp')
        await settle(page, 200)
        g = await readPicker(page)
        expect.soft(g.cursor?.name.startsWith('Lifecycle'), `${cell}: ArrowUp returns the cursor to the Lifecycle row`).toBe(true)
        await page.keyboard.press('Enter')
        await expect(page, `${cell}: Enter on the search picks the cursor's row`).toHaveURL(/group_by=lifecycle/, { timeout: 5_000 })
        await expect(page.getByTestId('group-by-0').first(), `${cell}: the chip reads the picked level`).toContainText('Lifecycle')
        // a row's press picks (a tap under touch, a click under a fine pointer)
        await page.goto(RUNS)
        await appReady(page)
        await openGroupingPicker(page, size.touch)
        const row = page.getByTestId('group-by-add-field-verdict').first()
        if (size.touch) await row.tap()
        else await row.click()
        await expect(page, `${cell}: a row's press picks it`).toHaveURL(/group_by=verdict/, { timeout: 5_000 })
        // axe over the panel in each state: at rest, under a search that matches nothing
        await page.goto(RUNS)
        await appReady(page)
        await openGroupingPicker(page, size.touch)
        await scanPanel(page, PANEL, `${cell} at rest`)
        await page.getByTestId('group-by-add-search').fill('zzzz')
        await settle(page, 500)
        await scanPanel(page, PANEL, `${cell} no match`)
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

test(`pin 1: the chip's picker at 1440: the options are no tab stops, the walk the nav's rows alone, the next Tab closes after the trigger`, async ({ page, clean }) => {
  test.setTimeout(90_000)
  const cell = 'chip 1440 pin 1'
  await openGrouping(page, `${RUNS}?group_by=verdict`)
  await page.getByTestId('group-by-0').first().click()
  await page.waitForSelector(`${PANEL} [data-testid="group-by-0-search"]`, { timeout: 8_000 })
  await settle(page, 800)
  const f = await readPicker(page)
  for (const r of f.rows) {
    expect.soft(r.tabindex, `${cell}: ${r.testid} carries tabindex="-1"`).toBe('-1')
    expect.soft(f.tabbables.includes(r.testid), `${cell}: ${r.testid} is no tabbable of the panel`).toBe(false)
  }
  console.log(`${cell}: the panel's tabbables ${JSON.stringify(f.tabbables)}; options ${f.rows.length}`)
  const walk = await tabWalk(page, cell)
  console.log(`${cell}: the Tab walk from the search: ${walk.inside.length} stops inside ${JSON.stringify(walk.inside)}; the closing Tab lands on ${walk.closing}`)
  expect.soft(walk.inside.some((s) => s.includes('group-by-0-field-')), `${cell}: the walk stands on no option (on the tip it stands on four)`).toBe(false)
  await ensureClosed(page)
  clean(`${cell}: zero failed fetches`)
})

// ══ ITEM 1: the filter picker's rows are no tab stops (pins 2 and 3) ═════════════════════════════════════════

for (const theme of THEMES) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the filter picker, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, deviceScaleFactor: size.touch ? 3 : 2, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test(`pin 2 and 3: the options are no tab stops; the search, the nav's rows and the foot's verb its stops; Tab closes after the root; Shift+Tab closes on the bar's input; Tab from the add verb enters the search; the arrows walk, Enter opens the value step, a row's press opens it; axe zero`, async ({ page, clean }) => {
        test.setTimeout(150_000)
        const cell = `${tier} pin 2`
        await openFilterPicker(page)
        let f = await readPicker(page)
        for (const r of f.rows) {
          expect.soft(r.tabindex, `${cell}: ${r.testid} carries tabindex="-1" (on the tip 11 of 17 tabbables were option buttons)`).toBe('-1')
          expect.soft(f.tabbables.includes(r.testid), `${cell}: ${r.testid} is no tabbable of the panel`).toBe(false)
        }
        const navs = f.tabbables.filter((t) => t.startsWith('filter-picker-nav-'))
        expect.soft(navs.length, `${cell}: the nav's rows are tab stops (the nav made untabbable too: over-reach)`).toBeGreaterThan(1)
        expect.soft(f.tabbables[0], `${cell}: the search is the panel's first tabbable control`).toBe('filter-picker-search')
        console.log(`${cell}: the panel's tabbables ${JSON.stringify(f.tabbables)}; options ${f.rows.length}`)
        await shot(page, `item1-filter-${cell}`, page.locator(PANEL))
        const after = await tabbableAfter(page, '', '[data-testid="tor-filter"]')
        await page.getByTestId('filter-picker-search').focus()
        const walk = await tabWalk(page, cell)
        console.log(`${cell}: the Tab walk from the search: ${walk.inside.length} stops inside ${JSON.stringify(walk.inside)}; the closing Tab lands on ${walk.closing}; the next on ${walk.out}; the tabbable after the root ${JSON.stringify(after)}`)
        expect.soft(walk.inside.some((s) => s.includes('filter-picker-field-')), `${cell}: the walk never stands on an option (on the tip it stands on eleven)`).toBe(false)
        for (const n of navs) expect.soft(walk.inside.some((s) => s.includes(n)), `${cell}: the walk rests on the nav row ${n}`).toBe(true)
        expect.soft(walk.inside.length, `${cell}: the walk's count: the nav's rows and the foot's syntax verb (on the tip sixteen)`).toBe(navs.length + 1)
        expect.soft(walk.inside.at(-1), `${cell}: the syntax verb is the walk's last stop (openspec simplify-filter-field, R7)`).toContain('filter-picker-help')
        expect.soft(walk.closing.includes('filter-picker-field-'), `${cell}: the closing Tab lands on no option`).toBe(false)
        expect.soft(walk.closing, `${cell}: the closing Tab lands on the first tabbable control after the filter's root`).toBe(`${after?.tag}${after?.testid ? `[${after.testid}]` : ''}`)
        await ensureClosed(page)
        // Shift+Tab from the search closes on the bar's input
        await openFilterPicker(page)
        await page.keyboard.press('Shift+Tab')
        await settle(page, FADE + 200)
        const who = await focused(page)
        console.log(`${cell}: Shift+Tab from the search: focus ${JSON.stringify(who)}`)
        expect.soft(who.testid, `${cell}: Shift+Tab from the search closes the picker on the bar's input`).toBe('filter-input')
        // Tab from the add verb: the bar's controls first, then the search
        await page.goto(RUNS)
        await appReady(page)
        await page.getByTestId('filter-add').first().focus()
        await frame(page)
        await page.keyboard.press('Enter')
        await page.waitForSelector(`${PANEL} [data-testid="filter-picker-search"]`, { timeout: 8_000 })
        await settle(page, 600)
        await page.getByTestId('filter-add').first().focus()
        const walk2 = await tabWalk(page, cell)
        console.log(`${cell}: the Tab walk from the add verb: ${walk2.inside.length} stops ${JSON.stringify(walk2.inside)}`)
        expect.soft(walk2.inside.some((s) => s.includes('filter-picker-search')), `${cell}: the walk from the add verb reaches the search`).toBe(true)
        expect.soft(walk2.inside.some((s) => s.includes('filter-picker-field-')), `${cell}: and stands on no option`).toBe(false)
        await ensureClosed(page)
        // the arrows walk every row; Enter opens the cursor's value step; a row's press opens it
        await openFilterPicker(page)
        await page.keyboard.press('ArrowDown')
        await settle(page, 200)
        f = await readPicker(page)
        const cursor = f.rows.find((r) => r.selected)!
        expect(cursor, `${cell}: the cursor rests on a row`).toBeTruthy()
        await page.keyboard.press('Enter')
        await page.waitForSelector(`${PANEL} [data-testid="filter-value-step"]`, { timeout: 8_000 })
        console.log(`${cell}: Enter on the search opened the value step of ${cursor.testid}`)
        await ensureClosed(page)
        await openFilterPicker(page)
        const row = page.getByTestId('filter-picker-field-verdict').first()
        if (await row.count()) {
          if (size.touch) await row.tap()
          else await row.click()
          await page.waitForSelector(`${PANEL} [data-testid="filter-value-step"]`, { timeout: 8_000 })
          console.log(`${cell}: a row's press opened its value step`)
        }
        await ensureClosed(page)
        // axe in each state
        await openFilterPicker(page)
        await scanPanel(page, PANEL, `${cell} a group's list`)
        await page.getByTestId('filter-picker-search').fill('zzzz')
        await settle(page, 500)
        await scanPanel(page, PANEL, `${cell} no match`)
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

/** THE FIX ROUND (the UI review's UI-F1): the inline picker's Tab walk read at an OVERFLOWING list. With every option at
 *  `tabindex="-1"` the list (a scroll container with no keyboard-focusable child) became a sequential focus stop in
 *  Chromium wherever it overflows (keyboard-focusable scrollers), and the in-flow panel has no engine K3 to close at the
 *  last tabbable: on the landing the seventh Tab rested on the listbox itself (1440 under "e": 748 over 420; 390 with
 *  the Status group's rows open: 525 over 420), where ArrowDown moves no cursor and Enter is quiet. A fitting list
 *  (393 of 393: the first cut's world) shows nothing. THE FIX: `tabindex="-1"` on the listbox: from the search the walk
 *  passes to the dialog's next control with no stop between. */
for (const size of SIZES) {
  const tier = `light@${size.width}${size.touch ? ' touch' : ''}`
  test.describe(`the filter picker inline at an overflowing list, ${tier}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: 'light', reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'light' })
      await page.addInitScript(() => localStorage.clear())
    })
    test(`pin 2 (the fix round, UI-F1): the options are no tab stops and NOR IS THE LISTBOX: at an overflowing list the walk from the search passes the nav's rows to the dialog's next control, resting on nothing between`, async ({ page, clean }) => {
      test.setTimeout(120_000)
      const cell = `${tier} pin 2 (inline, overflowing)`
      await openFilterPicker(page, RUNS, true)
      // the list made to OVERFLOW (a fact read before the walk): under "e" at 1440, the Status group's rows at 390
      let f = await readPicker(page, true)
      if (!f.list?.overflows) {
        await page.getByTestId('filter-picker-search').fill('e')
        await settle(page, 600)
        f = await readPicker(page, true)
      }
      console.log(`${cell}: rows ${f.rows.length} list ${JSON.stringify(f.list)}; the listbox's tabindex ${await page.locator('#tfp-list').getAttribute('tabindex')}`)
      expect(f.list?.overflows, `${cell}: the list overflows its box (a fact)`).toBe(true)
      for (const r of f.rows) expect.soft(r.tabindex, `${cell}: ${r.testid} carries tabindex="-1"`).toBe('-1')
      expect.soft(await page.locator('#tfp-list').getAttribute('tabindex'), `${cell}: the listbox itself is no tab stop (on the landing: no attribute, the scroller a focus stop)`).toBe('-1')
      await page.getByTestId('filter-picker-search').first().focus()
      const walk = await tabWalk(page, cell, true)
      const who = await focused(page)
      console.log(`${cell}: the walk inside the picker: ${walk.inside.length} stops ${JSON.stringify(walk.inside)}; then focus ${JSON.stringify(who)}`)
      expect.soft(walk.inside.some((s) => s.includes('filter-picker-field-')), `${cell}: the walk stands on no option`).toBe(false)
      expect.soft(walk.inside.some((s) => s.includes('tfp-list') || s.startsWith('ul')), `${cell}: the walk rests on NO listbox (on the landing the seventh Tab rested on the list)`).toBe(false)
      expect.soft(walk.inside.every((s) => s.includes('filter-picker-nav-')), `${cell}: the nav's rows alone are the stops inside`).toBe(true)
      // the dialog's next control after the in-flow panel is the Expert mode switch (the UI review's measure: "the walk passes to the dialog's Expert mode input")
      expect.soft(who.testid, `${cell}: the walk passes from the nav's last row to the dialog's next control, the Expert mode switch`).toBe('filter-dialog-expert')
      expect.soft(walk.inside.length, `${cell}: the walk's count inside: the nav's rows alone`).toBeGreaterThan(0)
      await ensureBare(page)
      clean(`${cell}: zero failed fetches`)
    })
  })
}

// ══ ITEM 3: the first-Escape law (pins 6 and 7) ═════════════════════════════════════════════════════════════

/** the IME's Escape on each picker of the page mount: the panel stands, the typed text kept, the cursor unmoved */
for (const theme of ['light'] as const) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the IME's Escape, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test(`pin 6: a REAL composition's Escape leaves the grouping picker, its star form, the filter picker, the run switcher and the defect picker OPEN, their typed text kept and their cursors unmoved; the milestone picker the model; pin 7: the first REAL Escape closes each on its trigger, the URL unmoved, one key under a typed scope`, async ({ page, context, clean }) => {
        test.setTimeout(240_000)
        const cell = `${tier} pin 6`
        const cdp = await context.newCDPSession(page)
        // the grouping picker
        await openGrouping(page)
        await openGroupingPicker(page, size.touch)
        await page.getByTestId('group-by-add-search').fill('ver')
        await settle(page, 300)
        let f = await readPicker(page)
        const g0 = { cursor: f.rows.findIndex((r) => r.selected), url: page.url() }
        let ime = await imeEscape(page, cdp, '[data-testid="group-by-add-search"]')
        f = await readPicker(page)
        console.log(`${cell}: grouping: composition ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)} keys ${JSON.stringify(ime.keys)}; panel ${f.panel} closing ${f.closing} cursor ${f.rows.findIndex((r) => r.selected)}`)
        expect(ime.keys.some((k) => k.startsWith('Escape composing=true')), `${cell}: the browser's own keydown carried isComposing true (a REAL composition)`).toBe(true)
        expect.soft(f.panel && !f.closing, `${cell}: the grouping picker stands under the IME's Escape (on the tip it closes)`).toBe(true)
        expect.soft(f.field?.value, `${cell}: its typed text kept`).toBe(ime.before)
        expect.soft(f.rows.findIndex((r) => r.selected), `${cell}: its cursor unmoved`).toBe(g0.cursor)
        // the star form
        await ensureClosed(page)
        await page.goto(`${RUNS}?group_by=verdict`)
        await appReady(page)
        await openGroupingPicker(page, size.touch)
        await page.getByTestId('group-by-add-star').first().click()
        await page.getByTestId('group-by-add-star-name').fill('my grouping')
        await settle(page, 200)
        ime = await imeEscape(page, cdp, '[data-testid="group-by-add-star-name"]')
        f = await readPicker(page)
        const star = await page.getByTestId('group-by-add-star-name').count()
        console.log(`${cell}: star form: composition ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)} keys ${JSON.stringify(ime.keys)}; the name field stands ${star}; focus ${JSON.stringify(f.focus)}`)
        expect.soft(star, `${cell}: the star form stands under the IME's Escape (on the tip it collapses and the focus falls to the body)`).toBe(1)
        expect.soft(ime.after, `${cell}: its name kept`).toBe(ime.before)
        expect.soft(f.panel && !f.closing, `${cell}: the panel stands`).toBe(true)
        // the filter picker, with a scope typed
        await ensureClosed(page)
        await openFilterPicker(page)
        await page.getByTestId('filter-picker-search').fill('label.')
        await settle(page, 300)
        f = await readPicker(page)
        const p0 = f.rows.findIndex((r) => r.selected)
        ime = await imeEscape(page, cdp, '[data-testid="filter-picker-search"]')
        f = await readPicker(page)
        console.log(`${cell}: filter: composition ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)}; panel ${f.panel} closing ${f.closing} cursor ${f.rows.findIndex((r) => r.selected)}`)
        expect.soft(f.panel && !f.closing, `${cell}: the filter picker stands under the IME's Escape with a scope typed (on the tip the scope arm clears it and the branch closes it)`).toBe(true)
        expect.soft(f.field?.value, `${cell}: the typed scope kept`).toBe(ime.before)
        expect.soft(f.rows.findIndex((r) => r.selected), `${cell}: its cursor unmoved`).toBe(p0)
        // the run switcher
        await ensureClosed(page)
        await gotoRun(page, world.probe)
        await openSwitcher(page)
        await page.getByTestId('run-switcher-filter').fill('impl')
        await settle(page, 500)
        f = await readPicker(page)
        const s0 = f.rows.findIndex((r) => r.selected)
        ime = await imeEscape(page, cdp, '[data-testid="run-switcher-filter"]')
        f = await readPicker(page)
        console.log(`${cell}: run switcher: composition ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)}; panel ${f.panel} closing ${f.closing} cursor ${f.rows.findIndex((r) => r.selected)}`)
        expect.soft(f.panel && !f.closing, `${cell}: the run switcher stands under the IME's Escape (on the tip it closes)`).toBe(true)
        expect.soft(f.field?.value, `${cell}: its typed text kept`).toBe(ime.before)
        expect.soft(f.rows.findIndex((r) => r.selected), `${cell}: its cursor unmoved`).toBe(s0)
        // the milestone picker: the model (tip-green)
        await ensureClosed(page)
        await page.getByTestId('milestone-trigger').first().click()
        await page.waitForSelector(`${PANEL} [role="option"]`, { timeout: 8_000 })
        await settle(page, 800)
        await page.getByTestId('milestone-search').fill('pkm2')
        await settle(page, 300)
        ime = await imeEscape(page, cdp, '[data-testid="milestone-search"]')
        f = await readPicker(page)
        console.log(`${cell}: milestone (the model): keys ${JSON.stringify(ime.keys)}; panel ${f.panel}`)
        expect.soft(f.panel && !f.closing, `${cell}: the milestone picker stands under the IME's Escape (the model)`).toBe(true)
        // the defect picker
        await ensureClosed(page)
        await openDefectPicker(page, world.rSecond, world.w2)
        f = await readPicker(page)
        const d0 = f.rows.findIndex((r) => r.selected)
        ime = await imeEscape(page, cdp, '[data-testid="result-defect-links-picker-input"]')
        f = await readPicker(page)
        console.log(`${cell}: defect picker: composition ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)}; panel ${f.panel} closing ${f.closing} cursor ${f.rows.findIndex((r) => r.selected)} (before ${d0})`)
        expect.soft(f.panel && !f.closing, `${cell}: the defect picker stands under the IME's Escape (on the tip it closes)`).toBe(true)
        expect.soft(f.rows.findIndex((r) => r.selected), `${cell}: its cursor unmoved`).toBe(d0)
        // THE TYPED TEXT KEPT (the UI review's UI-F2): the input was a search box, whose native Escape-clear fired on the composing key too
        expect.soft(ime.after, `${cell}: the defects picker keeps its typed search under the IME's Escape (on the landing: a type=search input, cleared)`).toBe(ime.before)
        await ensureClosed(page)
        // PIN 7 (the guards, tip-green): the first REAL Escape closes each picker on its trigger, the URL unmoved
        await openGrouping(page)
        const url0 = page.url()
        await openGroupingPicker(page, size.touch)
        await page.getByTestId('group-by-add-search').fill('label.')
        await settle(page, 300)
        await page.keyboard.press('Escape')
        await settle(page, FADE + 250)
        f = await readPicker(page)
        let who1 = await focused(page)
        console.log(`${cell}: the REAL Escape on the grouping picker with "label." typed: panel ${f.panel} layers ${f.layers}; focus ${JSON.stringify(who1)}; url moved ${page.url() !== url0}`)
        expect.soft(f.panel || f.layers > 0, `${cell}: ONE real Escape closes the grouping picker under a typed scope (never two)`).toBe(false)
        expect.soft(who1.testid, `${cell}: focus returns to the trigger`).toBe('group-by-add')
        expect.soft(page.url(), `${cell}: the URL unmoved`).toBe(url0)
        await openFilterPicker(page)
        const url1 = page.url()
        await page.getByTestId('filter-picker-search').fill('label.')
        await settle(page, 300)
        await page.keyboard.press('Escape')
        await settle(page, FADE + 250)
        f = await readPicker(page)
        who1 = await focused(page)
        console.log(`${cell}: the REAL Escape on the filter picker with "label." typed: panel ${f.panel} layers ${f.layers}; focus ${JSON.stringify(who1)}`)
        expect.soft(f.panel || f.layers > 0, `${cell}: ONE real Escape closes the filter picker under a typed scope`).toBe(false)
        expect.soft(who1.testid, `${cell}: focus returns to the bar's input`).toBe('filter-input')
        expect.soft(page.url(), `${cell}: the URL unmoved`).toBe(url1)
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}
/** the IME's Escape on the bar's own panels, in both mounts: the save form and the named card stand with their typed values */
for (const theme of ['light'] as const) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the IME's Escape on the bar's panels, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })
      const savedUrl = `/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}&saved=${world.saved}`

      test(`pin 6: in the DIALOG and ON THE PAGE, the save form and the named card stand under a REAL composition's Escape with their typed values kept`, async ({ page, context, clean }) => {
        test.setTimeout(240_000)
        const cell = `${tier} pin 6 (the bar's panels)`
        const cdp = await context.newCDPSession(page)
        // THE DIALOG: the save form
        await openDialog(page, `/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}`)
        await verbEnter(page, 'filter-save')
        await page.getByTestId('filter-save-name').first().fill('my saved query')
        await settle(page, 200)
        let ime = await imeEscape(page, cdp, `${DLG} [data-testid="filter-save-name"]`)
        let d = await readDialog(page)
        console.log(`${cell}: the save form IN THE DIALOG: ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)} keys ${JSON.stringify(ime.keys)}; dialog ${d.dialog} panels ${JSON.stringify(d.panels)} focus ${d.focus}`)
        expect(ime.keys.some((k) => k.startsWith('Escape composing=true')), `${cell}: a REAL composition`).toBe(true)
        expect.soft(d.dialog, `${cell}: the dialog stands (on the tip the root's handler emptied the form and the key fell through to nothing)`).toBe(true)
        expect.soft(d.panels.includes('filter-save-popover'), `${cell}: the save form stands under the IME's Escape (on the tip it closes with its typed name)`).toBe(true)
        expect.soft(d.saveName, `${cell}: the typed name kept`).toBe(ime.before)
        // THE DIALOG: the named card's rename
        await ensureBare(page)
        await openDialog(page, savedUrl)
        await page.locator(`${DLG} [data-testid="filter-named-token"]`).first().click()
        await page.waitForSelector(`${DLG} [data-testid="filter-named-card"]`, { timeout: 8_000 })
        await settle(page, 500)
        await page.locator(`${DLG} [data-testid="filter-named-card"] button`, { hasText: 'Rename' }).first().click()
        await page.getByTestId('filter-named-rename').first().fill('my rename')
        await settle(page, 200)
        ime = await imeEscape(page, cdp, `${DLG} [data-testid="filter-named-rename"]`)
        d = await readDialog(page)
        console.log(`${cell}: the named card IN THE DIALOG: ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)} keys ${JSON.stringify(ime.keys)}; dialog ${d.dialog} panels ${JSON.stringify(d.panels)} renameOpen ${d.renameOpen} focus ${d.focus}`)
        expect.soft(d.panels.includes('filter-named-card'), `${cell}: the named card stands under the IME's Escape (on the tip it closes)`).toBe(true)
        expect.soft(d.renameOpen && d.renameValue === ime.before, `${cell}: the rename form stands with its typed name (on the tip it collapses)`).toBe(true)
        // ON THE PAGE: the save form's popover
        await ensureBare(page)
        await page.goto(`/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}`)
        await appReady(page)
        await page.getByTestId('filter-save').first().focus()
        await frame(page)
        await settle(page, 200)
        await page.getByTestId('filter-save').first().focus()
        await frame(page)
        await page.keyboard.press('Enter')
        await page.waitForSelector('[data-testid="filter-save-popover"] [data-testid="filter-save-name"]', { timeout: 8_000 })
        await settle(page, 400)
        await page.getByTestId('filter-save-name').first().fill('my saved query')
        ime = await imeEscape(page, cdp, '[data-testid="filter-save-name"]')
        const f = await readPicker(page)
        const nameStand = await page.locator('[data-testid="filter-save-name"]').count()
        console.log(`${cell}: the save form ON THE PAGE: ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)}; layers ${f.layers}; the name field stands ${nameStand}`)
        expect.soft(nameStand, `${cell}: the save form's popover stands under the IME's Escape (on the tip it closes)`).toBe(1)
        // ON THE PAGE: the named card's popover
        await ensureBare(page)
        await page.goto(savedUrl)
        await appReady(page)
        await page.getByTestId('filter-input').first().click()
        await settle(page, 400)
        await page.getByTestId('filter-named-token').first().click()
        await page.waitForSelector('[data-testid="filter-named-card"]', { timeout: 8_000 })
        await settle(page, 500)
        await page.locator('[data-testid="filter-named-card"] button', { hasText: 'Rename' }).first().click()
        await page.getByTestId('filter-named-rename').first().fill('my rename')
        ime = await imeEscape(page, cdp, '[data-testid="filter-named-rename"]')
        const card = await page.locator('[data-testid="filter-named-card"]').count()
        const rename = await page.locator('[data-testid="filter-named-rename"]').count()
        console.log(`${cell}: the named card ON THE PAGE: ${JSON.stringify(ime.before)} -> ${JSON.stringify(ime.after)}; the card stands ${card}, the rename field ${rename}`)
        expect.soft(card === 1 && rename === 1, `${cell}: the named card's popover and its rename form stand under the IME's Escape (on the tip the card closes)`).toBe(true)
        await ensureBare(page)
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

for (const theme of THEMES) {
  test(`pin 7: at 1440 ${theme}, ON THE PAGE: the named card's and the save form's popover open and the bar's input focused by a REAL click on its exposed right end: the first real Escape closes the popover and keeps the input and the overlay; the second blurs and collapses`, async ({ page, clean }) => {
    test.setTimeout(150_000)
    const cell = `1440 ${theme} pin 7 (the page)`
    await page.emulateMedia({ colorScheme: theme })
    await page.addInitScript(() => localStorage.clear())
    await page.setViewportSize({ width: 1440, height: 900 })
    for (const kind of ['named', 'save'] as const) {
      if (kind === 'named') {
        await page.goto(`/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}&saved=${world.saved}`)
        await appReady(page)
        await page.getByTestId('filter-input').first().click()
        await settle(page, 400)
        await page.getByTestId('filter-named-token').first().click()
        await page.waitForSelector('[data-testid="filter-named-card"]', { timeout: 8_000 })
      } else {
        await page.goto(`/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}`)
        await appReady(page)
        await page.getByTestId('filter-save').first().focus()
        await frame(page)
        await settle(page, 200)
        await page.getByTestId('filter-save').first().focus()
        await frame(page)
        await page.keyboard.press('Enter')
        await page.waitForSelector('[data-testid="filter-save-popover"]', { timeout: 8_000 })
      }
      await settle(page, 500)
      // the exposed right end of the input, COMPUTED by hit tests along its centre line (the panels' widths are fixed; the boxes are layout)
      const exposed = await page.evaluate(() => {
        const input = document.querySelector('[data-testid="filter-input"]')!
        const b = input.getBoundingClientRect()
        const y = b.top + b.height / 2
        const run: number[] = []
        for (let x = b.right - 2; x > b.left; x -= 2) {
          const hit = document.elementFromPoint(x, y)
          if (hit === input) run.push(x)
          else break
        }
        return { input: { left: b.left, right: b.right, top: b.top, bottom: b.bottom, height: b.height }, run: run.length ? { from: Math.min(...run), to: Math.max(...run) } : null }
      })
      console.log(`${cell} ${kind}: the input ${JSON.stringify(exposed.input)}; its exposed right end ${JSON.stringify(exposed.run)}`)
      if (!exposed.run) {
        console.log(`${cell} ${kind}: the panel covers the input at this layout: UNREACHABLE, not claimed`)
        await ensureBare(page)
        continue
      }
      await page.mouse.click(exposed.run.to - 1, exposed.input.top + exposed.input.height / 2)
      await settle(page, 300)
      const state = async () => page.evaluate(() => ({ layers: document.querySelectorAll('[data-tor-layer]').length, panel: document.querySelectorAll('.tor-pop:not(.tor-pop-closing)').length, focus: document.activeElement?.getAttribute('data-testid') ?? document.activeElement?.tagName.toLowerCase(), editing: document.querySelector('[data-testid="tor-filter-bar"]')?.classList.contains('editing') ?? false }))
      let s = await state()
      console.log(`${cell} ${kind}: after the real click: ${JSON.stringify(s)}`)
      expect(s.panel, `${cell} ${kind}: the popover stands after the click (a tap on the bar is never outside)`).toBe(1)
      expect(s.focus, `${cell} ${kind}: the click focused the input`).toBe('filter-input')
      await page.keyboard.press('Escape')
      await settle(page, FADE + 250)
      s = await state()
      console.log(`${cell} ${kind}: after the FIRST real Escape: ${JSON.stringify(s)}`)
      expect.soft(s.panel, `${cell} ${kind}: the first Escape closes the popover`).toBe(0)
      expect.soft(s.focus, `${cell} ${kind}: the input KEEPS focus (the blur behind isComposing alone drops it to the body: the round-3 review's measure)`).toBe('filter-input')
      expect.soft(s.editing, `${cell} ${kind}: the editing overlay stands`).toBe(true)
      await page.keyboard.press('Escape')
      await settle(page, 500)
      s = await state()
      console.log(`${cell} ${kind}: after the SECOND real Escape: ${JSON.stringify(s)}`)
      expect.soft(s.focus, `${cell} ${kind}: the second Escape blurs the input (the spec'd road)`).not.toBe('filter-input')
      expect.soft(s.editing, `${cell} ${kind}: and collapses the overlay`).toBe(false)
      await ensureBare(page)
    }
    clean(`${cell}: zero failed fetches`)
  })
}

// ══ ITEM 3b: the dirty ask (pin 8) ═══════════════════════════════════════════════════════════════════════════

for (const theme of THEMES) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the dirty ask, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })
      const savedUrl = `/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}&saved=${world.saved}`
      const askRoad = async (page: Page, cell: string, dir: string, shotName: string) => {
        await page.keyboard.press('Escape')
        await settle(page, 700)
        const d = await readDialog(page)
        console.log(`${cell}: the FIRST real Escape -> ask ${d.ask} "${d.askLabel}" dialog ${d.dialog} panels ${JSON.stringify(d.panels)} saveName ${JSON.stringify(d.saveName)} rename ${d.renameOpen}/${JSON.stringify(d.renameValue)} focus ${d.focus}`)
        await shot(page, shotName, dir ? page.locator(DLG) : undefined)
        expect.soft(d.ask, `${cell}: the first Escape shows the inline ask (on the tip the dialog closes with its draft: no ask)`).toBe(true)
        expect.soft(d.askLabel ?? '', `${cell}: the ask names what is lost`).toMatch(/unsaved filter/i)
        expect.soft(d.dialog, `${cell}: the dialog stays`).toBe(true)
        return d
      }

      test(`pin 8: the save form's NAME typed: the first Escape asks, the form and its name stay, focus on Keep editing; Keep editing returns to the field; the Escape again asks again; Discard closes all, focus on the expand verb; the dialog reopened shows no stale panel`, async ({ page, clean }) => {
        test.setTimeout(150_000)
        const cell = `${tier} pin 8 (the save form)`
        await openDialog(page, `/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}`)
        await verbEnter(page, 'filter-save')
        await page.getByTestId('filter-save-name').first().fill('my saved query')
        await settle(page, 200)
        let d = await askRoad(page, cell, DLG, `item3-ask-save-form-${cell}`)
        expect.soft(d.panels.includes('filter-save-popover'), `${cell}: the form stays`).toBe(true)
        expect.soft(d.saveName, `${cell}: the typed name kept`).toBe('my saved query')
        expect.soft(d.focus.includes('[keep]'), `${cell}: focus on Keep editing`).toBe(true)
        if (d.ask) {
          await page.locator(`${DLG} [data-ask-keep]`).first().click()
          await settle(page, 500)
          d = await readDialog(page)
          console.log(`${cell}: Keep editing -> ask ${d.ask} panels ${JSON.stringify(d.panels)} saveName ${JSON.stringify(d.saveName)} focus ${d.focus}`)
          expect.soft(d.ask, `${cell}: the ask gone`).toBe(false)
          expect.soft(d.panels.includes('filter-save-popover') && d.saveName === 'my saved query', `${cell}: Keep editing keeps all`).toBe(true)
          expect.soft(d.focus, `${cell}: focus back in the name field`).toBe('input[filter-save-name]')
          d = await askRoad(page, cell, DLG, '')
          expect.soft(d.ask, `${cell}: the Escape again asks again`).toBe(true)
        }
        if ((await readDialog(page)).ask) {
          await page.locator(`${DLG} [data-ask-discard]`).first().click()
          await settle(page, 800)
          d = await readDialog(page)
          const who = await focused(page)
          console.log(`${cell}: Discard -> dialog ${d.dialog} layers ${d.layers} panels ${JSON.stringify(d.panels)}; focus ${JSON.stringify(who)}`)
          expect.soft(d.dialog || d.layers > 0, `${cell}: Discard closes the dialog with its panels, no layer left`).toBe(false)
          expect.soft(who.testid, `${cell}: focus on the expand verb`).toBe('filter-expand')
        }
        // the reopen: no stale panel
        await page.getByTestId('filter-input').first().click()
        await settle(page, 300)
        await page.getByTestId('filter-expand').first().click()
        await page.waitForSelector(`${DLG}:visible`, { timeout: 8_000 })
        await settle(page, 600)
        d = await readDialog(page)
        console.log(`${cell}: the dialog reopened: panels ${JSON.stringify(d.panels)} saveName ${JSON.stringify(d.saveName)}`)
        expect.soft(d.panels, `${cell}: the dialog reopened shows no stale panel`).toEqual([])
        await ensureBare(page)
        clean(`${cell}: zero failed fetches`)
      })

      test(`pin 8: the named card's RENAME typed over a drifted draft: the first Escape asks over the rename form, the typed rename kept; Keep editing returns to the field; Discard closes all; and the draft drifted with NO panel open asks alike; a CLEAN dialog's first Escape closes as today`, async ({ page, clean }) => {
        test.setTimeout(180_000)
        const cell = `${tier} pin 8 (the rename)`
        await openDialog(page, savedUrl)
        await typeChip(page, 'env == prod')
        await page.locator(`${DLG} [data-testid="filter-named-token"]`).first().click()
        await page.waitForSelector(`${DLG} [data-testid="filter-named-card"]`, { timeout: 8_000 })
        await settle(page, 500)
        await page.locator(`${DLG} [data-testid="filter-named-card"] button`, { hasText: 'Rename' }).first().click()
        await page.getByTestId('filter-named-rename').first().fill('my rename')
        await settle(page, 200)
        let d = await askRoad(page, cell, DLG, `item3-ask-rename-${cell}`)
        expect.soft(d.panels.includes('filter-named-card'), `${cell}: the card stays`).toBe(true)
        expect.soft(d.renameOpen && d.renameValue === 'my rename', `${cell}: the rename form stands with its typed name (a rename field's handler restored collapses it under the ask)`).toBe(true)
        expect.soft(d.focus.includes('[keep]'), `${cell}: focus on Keep editing`).toBe(true)
        if (d.ask) {
          await page.locator(`${DLG} [data-ask-keep]`).first().click()
          await settle(page, 500)
          d = await readDialog(page)
          console.log(`${cell}: Keep editing -> ask ${d.ask} rename ${d.renameOpen}/${JSON.stringify(d.renameValue)} focus ${d.focus}`)
          expect.soft(d.renameOpen && d.renameValue === 'my rename', `${cell}: Keep editing keeps the typed rename`).toBe(true)
          expect.soft(d.focus, `${cell}: focus back in the rename field`).toBe('input[filter-named-rename]')
          await page.keyboard.press('Escape')
          await settle(page, 700)
          d = await readDialog(page)
          expect.soft(d.ask, `${cell}: the Escape again asks again`).toBe(true)
          await page.locator(`${DLG} [data-ask-discard]`).first().click()
          await settle(page, 800)
          d = await readDialog(page)
          const who = await focused(page)
          console.log(`${cell}: Discard -> dialog ${d.dialog} layers ${d.layers}; focus ${JSON.stringify(who)}`)
          expect.soft(d.dialog || d.layers > 0, `${cell}: Discard closes all`).toBe(false)
          expect.soft(who.testid, `${cell}: focus on the expand verb`).toBe('filter-expand')
        }
        // the draft drifted, NO panel open
        await openDialog(page)
        await typeChip(page, 'env == prod')
        await page.locator(`${DLG} .torf-bar`).first().focus()
        await settle(page, 200)
        d = await askRoad(page, `${cell} (the draft alone)`, DLG, '')
        expect.soft(d.panels, `${cell}: no panel was open`).toEqual([])
        await ensureBare(page)
        // the CLEAN close (tip-green): the picker open, no draft (over an applied filter, so the
        // dialog's opener is the Expand verb)
        await openDialog(page, `/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}`)
        await verbEnter(page, 'filter-add')
        await page.keyboard.type('label.', { delay: 30 })
        await settle(page, 300)
        await page.keyboard.press('Escape')
        await settle(page, 800)
        d = await readDialog(page)
        const who = await focused(page)
        console.log(`${cell}: a CLEAN dialog with the picker open, the first Escape -> ask ${d.ask} dialog ${d.dialog} layers ${d.layers}; focus ${JSON.stringify(who)}`)
        expect.soft(d.ask, `${cell}: no ask on a clean dialog`).toBe(false)
        expect.soft(d.dialog || d.layers > 0, `${cell}: the clean dialog's first Escape closes it`).toBe(false)
        expect.soft(who.testid, `${cell}: focus on the expand verb`).toBe('filter-expand')
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

// ══ ITEM 4: the settle scroll (pins 10 to 14) ═══════════════════════════════════════════════════════════════

for (const theme of THEMES) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the settle scroll, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test(`pin 10: the milestone picker opens on a row it shows, the first (lazy) time and the second (cached); the page's own scroll unmoved; ArrowDown wraps to the first row, shown`, async ({ page, clean }) => {
        test.setTimeout(120_000)
        const cell = `${tier} pin 10`
        await gotoRun(page, world.probe)
        const own = world.milestones.at(-1)!.name
        for (const openNo of [1, 2]) {
          await page.goto(`/projects/${PROJECT}/testruns/${encodeURIComponent(world.probe)}/report`)
          await appReady(page)
          await page.waitForSelector('[data-testid="milestone-trigger"]', { timeout: 15_000 })
          await settle(page, 700)
          const pageBefore = await page.evaluate(() => ({ x: window.scrollX, y: window.scrollY }))
          if (size.touch) await page.getByTestId('milestone-trigger').first().tap()
          else await page.getByTestId('milestone-trigger').first().click()
          await page.waitForSelector(`${PANEL} [role="option"]`, { timeout: 8_000 })
          await settle(page, 900)
          const f = await readPicker(page)
          console.log(`${cell} open ${openNo}: rows ${f.rows.length} list ${JSON.stringify(f.list)} cursor ${JSON.stringify(f.cursor)} page ${JSON.stringify(f.page)} (before ${JSON.stringify(pageBefore)})`)
          expect(f.rows.length, `${cell}: the list holds the world's milestones (a fact)`).toBeGreaterThanOrEqual(10)
          expect(f.list?.overflows, `${cell}: the list overflows its box (a fact)`).toBe(true)
          expect.soft(f.cursor?.name ?? '', `${cell} open ${openNo}: the cursor rests on the run's own row "${own}"`).toContain(own)
          expect.soft(f.cursor?.inside, `${cell} open ${openNo}: the run's own row lies WHOLE inside the list's box (on the tip: under the fold, 163 px at 1440 and 332 at 390 on the spec lane's world)`).toBe(true)
          expect.soft([f.page.scrollX, f.page.scrollY], `${cell} open ${openNo}: the PAGE's scrollX and scrollY unmoved (the scroll a jump moves the page where the page can scroll)`).toEqual([pageBefore.x, pageBefore.y])
          // THE SCROLL IS THE MINIMAL ONE: the row was under the fold at scroll top 0, and `nearest` rests its BOTTOM flush with
          // the list's bottom edge; a jump (`block: 'start'`, a bare scrollIntoView()) aligns it to the TOP instead (the page
          // guard above is vacuous where the report page cannot scroll at this size: this guard reads the list alone)
          expect.soft(f.cursor?.edgeBelow, `${cell} open ${openNo}: the run's own row rests flush with the list's BOTTOM edge (the minimal scroll; a jump aligns it to the top: ${f.cursor?.edgeAbove} px from the top)`).toBeGreaterThanOrEqual(-1.5)
          expect.soft(f.cursor?.edgeBelow, `${cell} open ${openNo}: ... and no further than the edge`).toBeLessThanOrEqual(0.5)
          console.log(`${cell} open ${openNo}: the cursor's row edges against the list: above ${f.cursor?.edgeAbove} px, below ${f.cursor?.edgeBelow} px (nearest: flush below; the page scrollable: ${await page.evaluate(() => document.documentElement.scrollHeight > window.innerHeight)})`)
          if (openNo === 2) await shot(page, `item4-milestone-${cell}`, page.locator(PANEL))
          await page.keyboard.press('ArrowDown')
          await settle(page, 400)
          const g = await readPicker(page)
          console.log(`${cell} open ${openNo}: ArrowDown -> cursor ${JSON.stringify(g.cursor)}`)
          // ArrowDown takes the next listed option, wrapping at the end (the spec lane's world had the run's own row last: the first row; here the seed's two follow it)
          expect.soft(g.cursor?.index, `${cell}: ArrowDown takes the next listed option, wrapping at the end`).toBe((f.cursor!.index + 1) % f.rows.length)
          expect.soft(g.cursor?.inside, `${cell}: that row shown as before (the arrows' own scroll)`).toBe(true)
          await ensureClosed(page)
        }
        clean(`${cell}: zero failed fetches`)
      })

      test(`pin 11: the run switcher after its scope toggle: the cursor rests on the current testrun (a fact: the project's oldest, the last row) and its row lies inside the box; after a cleared search the cursor's row lies inside the box`, async ({ page, request, clean }) => {
        test.setTimeout(120_000)
        const cell = `${tier} pin 11`
        const oldest = ((await (await request.get(`${api()}/testruns`, { params: { limit: 1, order: 'created:asc' } })).json()) as { data: Id[] }).data[0]!.id
        await gotoRun(page, oldest)
        const pageBefore = await page.evaluate(() => ({ x: window.scrollX, y: window.scrollY }))
        await openSwitcher(page)
        const scoped = await readPicker(page)
        await page.locator(`${PANEL} [data-testid="run-switcher-scope"]`).first().click()
        await page.waitForFunction((n) => document.querySelectorAll('[role="option"]').length > n, scoped.rows.length, { timeout: 8_000 })
        await settle(page, 1_100)
        let f = await readPicker(page)
        console.log(`${cell}: the scope widened: rows ${f.rows.length} list ${JSON.stringify(f.list)} cursor ${JSON.stringify(f.cursor)} (the current testrun ${oldest}); page ${JSON.stringify(f.page)} (before ${JSON.stringify(pageBefore)})`)
        expect(f.rows.length, `${cell}: the widened list holds more testruns than the scoped one (a fact)`).toBeGreaterThan(scoped.rows.length)
        expect(f.list?.overflows, `${cell}: the list overflows its box (a fact)`).toBe(true)
        expect.soft(f.rows.at(-1)?.testid, `${cell}: the current testrun (the oldest) is the LAST row`).toBe(`run-switcher-opt-${oldest}`)
        expect.soft(f.cursor?.index, `${cell}: the cursor rests on the current testrun after the toggle (on the tip: 900 px and 644 px under the fold)`).toBe(f.rows.length - 1)
        expect.soft(f.cursor?.inside, `${cell}: its row lies inside the list's box`).toBe(true)
        expect.soft([f.page.scrollX, f.page.scrollY], `${cell}: the page's own scroll unmoved`).toEqual([pageBefore.x, pageBefore.y])
        await shot(page, `item4-switcher-${cell}`, page.locator(PANEL))
        // THE OPEN's OWN READ (the code review's F2): a close through the fade, a REOPEN on the cached rows (the widened scope kept): the cursor's row inside the box at the open
        await page.keyboard.press('Escape')
        await expect(page.locator(PANEL), `${cell}: the switcher closed through the fade`).toHaveCount(0, { timeout: FADE + 2_000 })
        await page.getByTestId('run-switcher').first().click()
        await page.waitForSelector(`${PANEL} [role="option"]`, { timeout: 8_000 })
        await settle(page, 700)
        const reopen = await readPicker(page)
        console.log(`${cell}: the REOPEN on the cached rows: rows ${reopen.rows.length} cursor ${JSON.stringify(reopen.cursor)} scrollTop ${reopen.list?.scrollTop}`)
        expect.soft(reopen.cursor?.testid, `${cell}: at the reopen the cursor rests on the current testrun (its home)`).toBe(`run-switcher-opt-${oldest}`)
        expect.soft(reopen.cursor?.inside, `${cell}: and its row lies inside the list's box at the open (on the landing: 607 px under the fold, no scroll at the cached open)`).toBe(true)
        // a search typed, four ArrowDowns, cleared a letter at a time: the cursor's row inside the box
        await page.getByTestId('run-switcher-filter').click()
        await settle(page, 200)
        await page.keyboard.type(PREFIX, { delay: 20 })
        await settle(page, 700)
        for (let i = 0; i < 4; i++) {
          await page.keyboard.press('ArrowDown')
          await settle(page, 120)
        }
        await settle(page, 300)
        const q = await readPicker(page)
        console.log(`${cell}: "${PREFIX}" typed, four ArrowDowns: rows ${q.rows.length} cursor ${JSON.stringify(q.cursor)} scrollTop ${q.list?.scrollTop}`)
        for (let i = 0; i < PREFIX.length; i++) {
          await page.keyboard.press('Backspace')
          await settle(page, 120)
        }
        await settle(page, 700)
        f = await readPicker(page)
        console.log(`${cell}: the search cleared: rows ${f.rows.length} cursor ${JSON.stringify(f.cursor)} scrollTop ${f.list?.scrollTop}`)
        expect.soft(f.cursor?.testid, `${cell}: the cursor rests on the testrun it walked onto`).toBe(q.cursor?.testid)
        expect.soft(f.cursor?.inside, `${cell}: and its row lies inside the list's box (on the tip: 262 px and 138 px under the fold)`).toBe(true)
        await ensureClosed(page)
        clean(`${cell}: zero failed fetches`)
      })

      test(`pin 12 and 13: at 390 the filter picker after a cleared search shows the first row with the list back at its top; the grouping picker after a narrowed search shows the cursor's row whole inside the box`, async ({ page, clean }) => {
        test.setTimeout(150_000)
        if (!size.touch) {
          console.log(`${tier} pins 12 and 13: measured at 390 touch alone (at 1440 the lists fit): recorded, not claimed`)
          return
        }
        const cell = `${tier} pin 12`
        await openFilterPicker(page)
        let f = await readPicker(page)
        console.log(`${cell}: at open: rows ${f.rows.length} list ${JSON.stringify(f.list)}`)
        expect(f.list?.overflows, `${cell}: the group's list overflows its box (a fact)`).toBe(true)
        await page.getByTestId('filter-picker-search').fill('s')
        await settle(page, 500)
        for (let i = 0; i < 9; i++) {
          await page.keyboard.press('ArrowDown')
          await settle(page, 100)
        }
        await settle(page, 300)
        const q = await readPicker(page)
        console.log(`${cell}: "s" typed, nine ArrowDowns: rows ${q.rows.length} cursor ${JSON.stringify(q.cursor)} scrollTop ${q.list?.scrollTop}`)
        // the arrows' own scroll keeps the row clear of the head too (the UI review measured the arrows hiding a section's first row on both builds: the same cure)
        expect.soft(q.cursor?.hitMiddle, `${cell}: after the arrows' walk the element at the cursor's row's middle is the row (not the sticky head)`).toBe(true)
        await page.keyboard.press('Backspace')
        await settle(page, 800)
        f = await readPicker(page)
        console.log(`${cell}: cleared: rows ${f.rows.length} cursor ${JSON.stringify(f.cursor)} scrollTop ${f.list?.scrollTop}`)
        expect.soft(f.cursor?.index, `${cell}: the cursor rests on the first listed row`).toBe(0)
        expect.soft(f.cursor?.inside, `${cell}: the first row lies whole inside the box (on the tip: 74 px above the edge, the list keeping its scroll)`).toBe(true)
        // the list's own scroll is the recorded fact: `nearest` rests the row at the list's top edge; the head above it is STICKY and covers it unless the rows keep its height (the UI review's UI-F3: 14 px of a 44 px row visible on the landing)
        console.log(`${cell}: the list's scroll top after the cleared search ${f.list?.scrollTop}; the hit at the row's middle ${f.cursor?.hitMiddle}, at its top ${f.cursor?.hitTop}`)
        expect.soft(f.cursor?.hitMiddle, `${cell}: the element at the cursor's row's MIDDLE is the row itself, not the sticky section head (on the landing: the head, 14 px of the row visible)`).toBe(true)
        await shot(page, `item4-filter-${cell}`, page.locator(PANEL))
        await ensureClosed(page)
        // pin 13: the grouping picker's narrowed search
        const c13 = `${tier} pin 13`
        await openGroupingPicker(page, size.touch)
        await page.getByTestId('group-by-add-search').fill('label.')
        await settle(page, 600)
        f = await readPicker(page)
        console.log(`${c13}: "label." typed: rows ${f.rows.length} list ${JSON.stringify(f.list)} cursor ${JSON.stringify(f.cursor)}`)
        expect(f.list?.overflows, `${c13}: the Label group's list overflows its box (a fact)`).toBe(true)
        for (let i = 0; i < 15; i++) {
          await page.keyboard.press('ArrowDown')
          await settle(page, 80)
        }
        await settle(page, 300)
        const q13 = await readPicker(page)
        console.log(`${c13}: fifteen ArrowDowns: cursor ${JSON.stringify(q13.cursor)} scrollTop ${q13.list?.scrollTop}`)
        expect.soft(q13.cursor?.hitMiddle, `${c13}: after the arrows' walk the element at the cursor's row's middle is the row`).toBe(true)
        await page.keyboard.type('t', { delay: 40 })
        await settle(page, 800)
        f = await readPicker(page)
        console.log(`${c13}: "t" typed: rows ${f.rows.length} cursor ${JSON.stringify(f.cursor)} scrollTop ${f.list?.scrollTop}`)
        expect.soft(f.rows.length, `${c13}: the narrowed list still overflows (a fact)`).toBeGreaterThan(3)
        expect.soft(f.cursor?.inside, `${c13}: the cursor's row (the third match on the spec lane's world) lies whole inside the box (on the tip: 29 px above the edge)`).toBe(true)
        expect.soft(f.cursor?.hitMiddle, `${c13}: the element at the cursor's row's MIDDLE is the row itself, not the sticky head (on the landing: the head, 14 px of the row visible)`).toBe(true)
        console.log(`${c13}: the hit at the row's middle ${f.cursor?.hitMiddle}, at its top ${f.cursor?.hitTop}`)
        await shot(page, `item4-grouping-${cell}`, page.locator(PANEL))
        await ensureClosed(page)
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

test(`pin 14 (the guard): the hover moves the cursor and never the list's scroll, in the grouping picker, the filter picker and the run switcher; the arrows keep their scroll`, async ({ page, request, clean }) => {
  test.setTimeout(150_000)
  const cell = '1440 pin 14'
  await page.emulateMedia({ colorScheme: 'light' })
  await page.addInitScript(() => localStorage.clear())
  const hoverCell = async (name: string, open: () => Promise<void>): Promise<void> => {
    await open()
    let f = await readPicker(page)
    expect(f.list?.overflows, `${cell} ${name}: the list overflows (a fact)`).toBe(true)
    // the arrows scroll the list until it moves
    let presses = 0
    while ((await readPicker(page)).list!.scrollTop === 0 && presses < 40) {
      await page.keyboard.press('ArrowDown')
      presses++
      await settle(page, 60)
    }
    f = await readPicker(page)
    const scrolledTo = f.list!.scrollTop
    expect(scrolledTo, `${cell} ${name}: the arrows scrolled the list`).toBeGreaterThan(0)
    // a row PARTIALLY clipped at the list's bottom edge (its top inside, its bottom beyond it) and not the cursor's: the
    // pointer on its VISIBLE part. A fully visible row needs no scroll, hover-bound or not; this one does: a scroll bound
    // to the cursor's state would reveal it and the list would jump under the pointer
    let target: { i: number; x: number; y: number } | null = null
    let key = 'ArrowDown'
    for (let round = 0; round < 40 && !target; round++) {
      target = await page.evaluate(
        ({ PANEL }) => {
          const panel = Array.from(document.querySelectorAll<HTMLElement>(PANEL)).find((p) => !p.classList.contains('tor-pop-closing'))!
          const list = panel.querySelector<HTMLElement>('[role="listbox"]')!
          const lb = list.getBoundingClientRect()
          const opts = Array.from(list.querySelectorAll<HTMLElement>('[role="option"]'))
          const cur = opts.findIndex((o) => o.getAttribute('aria-selected') === 'true')
          for (let i = 0; i < opts.length; i++) {
            if (i === cur) continue
            const b = opts[i]!.getBoundingClientRect()
            // its top inside the list, at least 6 px of it showing, its bottom beyond the edge
            if (b.top >= lb.top && lb.bottom - b.top >= 6 && b.bottom > lb.bottom) return { i, x: b.left + b.width / 2, y: (b.top + lb.bottom) / 2 }
          }
          return null
        },
        { PANEL },
      )
      if (!target) {
        // walk on by the arrows (the run switcher's are clamped at the end: where ArrowDown moves nothing, ArrowUp does)
        const at = (await readPicker(page)).cursor?.index
        await page.keyboard.press(key)
        await settle(page, 80)
        if ((await readPicker(page)).cursor?.index === at) key = key === 'ArrowDown' ? 'ArrowUp' : 'ArrowDown'
      }
    }
    if (!target) {
      console.log(`${cell} ${name}: no row clipped at the list's edge to hover: not reached`)
      return
    }
    const before2 = await readPicker(page)
    const scrolledTo2 = before2.list!.scrollTop
    await page.mouse.move(target.x, target.y)
    await settle(page, 400)
    f = await readPicker(page)
    console.log(`${cell} ${name}: the hover on row ${target.i}, clipped at the bottom edge (the cursor was ${before2.cursor?.index}): cursor ${f.cursor?.index}, scrollTop ${f.list?.scrollTop} (was ${scrolledTo2}); the row now ${JSON.stringify(f.cursor ? { edgeBelow: f.cursor.edgeBelow, inside: f.cursor.inside } : null)}`)
    expect.soft(f.cursor?.index, `${cell} ${name}: the pointer's hover moved the cursor`).toBe(target.i)
    expect.soft(f.list?.scrollTop, `${cell} ${name}: the list's scroll top does not move (the scroll bound to the cursor's state reveals the clipped row and jumps the list under the pointer)`).toBe(scrolledTo2)
    expect.soft(f.cursor?.inside, `${cell} ${name}: the hovered row stays clipped (seen by construction, never scrolled to)`).toBe(false)
    // the arrows walk on from the hovered row (the run switcher's are clamped at the end: ArrowUp from the last row)
    await page.keyboard.press(f.cursor?.index === f.rows.length - 1 ? 'ArrowUp' : 'ArrowDown')
    await settle(page, 300)
    const g = await readPicker(page)
    expect.soft(g.cursor?.index !== f.cursor?.index, `${cell} ${name}: the arrow walks on from the hovered row`).toBe(true)
    await ensureClosed(page)
  }
  await hoverCell('the grouping picker', async () => {
    await openGrouping(page)
    await openGroupingPicker(page, false)
    await page.getByTestId('group-by-add-search').fill('label.')
    await settle(page, 600)
  })
  await hoverCell('the filter picker', async () => {
    await openFilterPicker(page)
    await page.getByTestId('filter-picker-search').fill('s')
    await settle(page, 600)
  })
  const oldest = ((await (await request.get(`${api()}/testruns`, { params: { limit: 1, order: 'created:asc' } })).json()) as { data: Id[] }).data[0]!.id
  await hoverCell('the run switcher', async () => {
    await gotoRun(page, oldest)
    await openSwitcher(page)
    await page.locator(`${PANEL} [data-testid="run-switcher-scope"]`).first().click()
    await settle(page, 1_100)
    // the toggle's pointer press leaves the focus on its button, where the arrows are dead (a returned defect of
    // the switcher's, not this change's): the quick filter clicked again is the road the spec lane took
    await page.getByTestId('run-switcher-filter').click()
    await settle(page, 200)
  })
  clean(`${cell}: zero failed fetches`)
})

// ══ ITEM 5: the defect picker parks on a pickable row (pins 16, 17, 18) ═══════════════════════════════════════

for (const theme of THEMES) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`the defect picker's park, ${tier}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: theme, reducedMotion: 'reduce' })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript(() => localStorage.clear())
      })

      test(`pin 16 and 17: one linked row first: the cursor parks on the SECOND row (the first pickable), named and selected; Enter attaches it; five linked first: the cursor parks on the SIXTH row, at 390 shown whole inside the box`, async ({ page, request, clean }) => {
        test.setTimeout(150_000)
        const cell = `${tier} pin 16`
        // A. one linked row first: three candidates
        const before = await linksOf(request, world.rFirst)
        await openDefectPicker(page, world.rFirst, world.w1)
        let f = await readPicker(page)
        console.log(`${cell} A: rows ${f.rows.length} disabled ${JSON.stringify(f.rows.map((r) => r.disabled))} cursor ${JSON.stringify(f.cursor)} list ${JSON.stringify(f.list)}`)
        expect(f.rows.map((r) => r.disabled), `${cell} A: the answer (a fact): the linked row first, two pickable after`).toEqual([true, false, false])
        expect.soft(f.cursor?.index, `${cell} A: the cursor rests on the FIRST PICKABLE row, the second (on the tip: nowhere)`).toBe(1)
        expect.soft(f.rows.filter((r) => r.selected).length, `${cell} A: the one selected option`).toBe(1)
        expect.soft(f.field?.descendant, `${cell} A: the search names the parked row`).toBe(f.rows[1]?.id)
        await shot(page, `item5-first-linked-${cell}`, page.locator(PANEL))
        // Enter attaches the parked defect (the write read back, then detached through the API)
        const attached = page.waitForResponse((r) => r.request().method() === 'POST' && /\/results\/[^/]+\/defects$/.test(r.url()))
        await page.keyboard.press('Enter')
        const res = await attached
        const link = ((await res.json()) as { data?: { defectId: string } }).data?.defectId
        console.log(`${cell} A: Enter on the parked row -> POST ${res.status()}; links ${before} -> ${await linksOf(request, world.rFirst)}; detaching ${link}`)
        expect(res.ok(), `${cell} A: Enter attaches THAT defect`).toBe(true)
        expect(await linksOf(request, world.rFirst), `${cell} A: the link landed`).toBe(before + 1)
        if (link) await request.delete(`${api()}/results/${world.rFirst}/defects/${encodeURIComponent(link)}`)
        await ensureClosed(page)
        // B. five linked rows first: eight candidates
        await openDefectPicker(page, world.rSecond, world.w2)
        f = await readPicker(page)
        console.log(`${cell} B: rows ${f.rows.length} disabled ${JSON.stringify(f.rows.map((r) => r.disabled))} cursor ${JSON.stringify(f.cursor)} list ${JSON.stringify(f.list)}`)
        expect(f.rows.length, `${cell} B: eight candidates (a fact)`).toBe(8)
        expect(f.rows.map((r) => r.disabled), `${cell} B: five linked rows first, three pickable after (a fact)`).toEqual([true, true, true, true, true, false, false, false])
        expect.soft(f.cursor?.index, `${cell} B: the cursor rests on the sixth row, the first pickable one (on the tip: nowhere)`).toBe(5)
        expect.soft(f.rows[5]?.selected, `${cell} B: the sixth row is the one selected`).toBe(true)
        if (size.touch) {
          expect(f.list?.overflows, `${cell} B: the list overflows its box at 390 (a fact)`).toBe(true)
          expect.soft(f.cursor?.inside, `${cell} B: the sixth row lies whole inside the list's box (on the tip: the first row under the fold)`).toBe(true)
        }
        await shot(page, `item5-five-linked-${cell}`, page.locator(PANEL))
        await ensureClosed(page)
        clean(`${cell}: zero failed fetches`)
      })
    })
  }
}

// ══ ITEM 6: the group scope waits for its chooser (pin 20) ════════════════════════════════════════════════════

for (const size of SIZES) {
  const tier = `light@${size.width}${size.touch ? ' touch' : ''}`
  test.describe(`the group scope, ${tier}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, colorScheme: 'light', reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'light' })
      await page.addInitScript(() => localStorage.clear())
    })
    test(`pin 20: the save form's group button disabled with its reason as its title, aria-pressed false; a save with personal answers 201; no request carries scope "group"; the named card's group button alike`, async ({ page, request, clean }) => {
      test.setTimeout(150_000)
      const cell = `${tier} pin 20`
      await page.goto(`/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}`)
      await appReady(page)
      await page.getByTestId('filter-save').first().focus()
      await frame(page)
      await settle(page, 200)
      await page.getByTestId('filter-save').first().focus()
      await frame(page)
      await page.keyboard.press('Enter')
      await page.waitForSelector('[data-testid="filter-save-popover"] [data-testid="filter-save-name"]', { timeout: 8_000 })
      await settle(page, 500)
      const seg = await page.evaluate(() => Array.from(document.querySelectorAll<HTMLButtonElement>('[data-testid="filter-save-popover"] .pop-segbtn')).map((b) => ({ text: b.textContent?.trim(), disabled: b.disabled, title: b.getAttribute('title'), pressed: b.getAttribute('aria-pressed') })))
      console.log(`${cell}: the save form's scope buttons ${JSON.stringify(seg)}`)
      const group = seg.find((s) => s.text === 'group')!
      expect.soft(group.disabled, `${cell}: the group button is disabled (on the tip: enabled with no reason)`).toBe(true)
      expect.soft(group.title, `${cell}: its title is the reason`).toMatch(/owning group/)
      expect.soft(group.pressed, `${cell}: aria-pressed false`).toBe('false')
      expect.soft(seg.find((s) => s.text === 'personal'), `${cell}: personal unchanged`).toEqual({ text: 'personal', disabled: false, title: null, pressed: 'true' })
      await shot(page, `item6-save-form-${cell}`, page.locator(PANEL))
      // a save with personal: 201, no request carries scope group
      const bodies: unknown[] = []
      page.on('request', (r) => {
        if (r.method() === 'POST' && /\/filters$/.test(r.url())) bodies.push(r.postDataJSON())
      })
      await page.getByTestId('filter-save-name').fill(`${PREFIX} scope probe`)
      const saved = page.waitForResponse((r) => r.request().method() === 'POST' && /\/filters$/.test(r.url()))
      await page.getByTestId('filter-save-commit').click()
      const res = await saved
      const created = ((await res.json()) as { data?: { id: string } }).data?.id
      console.log(`${cell}: "Save filter" with personal -> ${res.status()}; the bodies ${JSON.stringify(bodies)}`)
      expect(res.status(), `${cell}: a save with personal answers 201`).toBe(201)
      expect(bodies.some((b) => (b as { scope?: string }).scope === 'group'), `${cell}: no request carries scope "group" from the form`).toBe(false)
      if (created) await request.delete(`${api()}/filters/${encodeURIComponent(created)}`)
      await ensureBare(page)
      // the named card: the same list
      await page.goto(`/projects/${PROJECT}/testruns?filter=${encodeURIComponent('verdict == failed')}&saved=${world.saved}`)
      await appReady(page)
      await page.getByTestId('filter-input').first().click()
      await settle(page, 400)
      await page.getByTestId('filter-named-token').first().click()
      await page.waitForSelector('[data-testid="filter-named-card"]', { timeout: 8_000 })
      await settle(page, 500)
      const seg2 = await page.evaluate(() => Array.from(document.querySelectorAll<HTMLButtonElement>('[data-testid="filter-named-card"] .pop-segbtn')).map((b) => ({ text: b.textContent?.trim(), disabled: b.disabled, title: b.getAttribute('title') })))
      console.log(`${cell}: the named card's scope buttons ${JSON.stringify(seg2)}`)
      expect.soft(seg2.find((s) => s.text === 'group'), `${cell}: the card's group button disabled with its reason`).toEqual({ text: 'group', disabled: true, title: group.title })
      await shot(page, `item6-named-card-${cell}`, page.locator(PANEL))
      await ensureBare(page)
      clean(`${cell}: zero failed fetches`)
    })
  })
}
