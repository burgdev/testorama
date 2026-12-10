/**
 * TorFilterPicker's combobox laws in the unit tier (openspec
 * fix-pickers-combobox-laws, design 4 pin 7; tasks 1.2 and 4.1 to 4.3).
 * Four laws, seven cells (the cursor's law has four legs):
 * - THE SEARCH NAMES ITS CURSOR: the search's `aria-activedescendant`
 *   equals the one selected option's id while the cursor rests on a row (the
 *   arrows and a row's mouse event move the two together) and is absent with
 *   none (the Saved pane, a search that matches nothing);
 * - THE CURSOR BELONGS TO A ROW: kept while listed at its new place, parked
 *   on the first listed row once its row has left (and Enter opens THAT
 *   row's step), remembered while the list is empty, handed on a group
 *   switch;
 * - THE VALUE STEP LANDS: `document.activeElement` is the value step's Back
 *   button (found by its accessible name, "Back to the field list: <field
 *   key>") after Enter and after a row's click, the field list's search after
 *   the landing's own back, the bar's input after an Escape dispatched on the
 *   landing;
 * - THE PICKER SPEAKS: the three words read from `#tor-live` at their
 *   moments, no other word.
 *
 * jsdom lays nothing out and walks no Tab (design 4, hazard 1): the cells
 * dispatch the keys ON the search and read `document.activeElement` after
 * the flush (the landing is the component's own focus(), which jsdom
 * honours). The reads compare the descendant's VALUE with the selected
 * option's id (a relation), never a literal index (hazard 12); the cursor's
 * row, the rows a search lists and their order are facts read from the DOM
 * before a cell acts (hazard 4); the searches are typed and cleared a letter
 * at a time (hazard 5).
 *
 * THE MOUNT copies the P3 describe's helpers by name from torFilter.spec.ts
 * (`mountFilter`, `openPicker`, with their router, SAVED fixtures and api
 * mock; task 4.2): that file is the named card's zone while that change
 * runs, so nothing is imported from it and it is not edited. The api mock
 * answers the property-keys registry with ONE key (build.name), so a
 * one-field group stands for the singular word.
 *
 * ON THE TIP (task 1.2): RED on the landing cells (after Enter and after a
 * row's click the search is gone and nothing focused), the descendant cells
 * and the kept-row cell; GREEN on the tip and staying green: the group
 * switch's hand, the Saved pane's nothing, the one selected option.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import TorFilter from '@/components/filter/TorFilter.vue'
import { openLayers, popLayer } from '@/components/ui/layers'
import type { FieldRegistries } from '@/lib/filterContexts'
import type { SavedFilter } from '@/api/types'

/** the card rides the popover engine: its panels live in a layer container on the body, read through the document */
const doc = () => new DOMWrapper(document.body)

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

function router() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'root', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/testruns', name: 'testruns', component: { template: '<div />' } },
    ],
  })
}

/** the property-keys registry the mock answers: ONE key, so the Build group holds one field (the singular word) */
const PROPERTY_KEYS = [
  { key: 'build.name', type: 'text', status: 'confirmed', valuesSeen: 9, valuesMatching: 9, distinctValues: 2, enumSuggested: false, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
] as FieldRegistries['propertyKeys']

const SAVED: SavedFilter[] = [
  { id: 'sf-1', projectId: 'p1', name: 'Linux', filter: 'os==linux', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 },
  { id: 'sf-2', projectId: 'p1', name: 'Windows', filter: 'os==windows', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 },
  { id: 'sf-3', projectId: 'p1', name: 'Nightly', filter: 'build.name==nightly', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 },
  { id: 'sf-4', projectId: 'p1', name: 'Old dead one', filter: 'removed==yes', favorite: false, scope: 'personal', createdAt: 1, updatedAt: 1 },
]

async function mountFilter(filter = '', props: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const r = router()
  r.push('/spaces/general/projects/p1/testruns')
  await r.isReady()
  const wrapper = mount(TorFilter, {
    props: { filter, context: 'testruns', ...props },
    attachTo: document.body,
    global: { plugins: [pinia, r] },
  })
  await flushPromises()
  return wrapper
}

async function openPicker(w: Awaited<ReturnType<typeof mountFilter>>) {
  await w.get('[data-testid="filter-add"]').trigger('click')
  await flushPromises()
  return doc().get('[data-testid="filter-picker"]')
}

beforeEach(() => {
  // jsdom lays nothing out: the cursor's walk scrolls its row into view
  Element.prototype.scrollTo = () => {}
  Element.prototype.scrollIntoView = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { params?: { q?: string } }) => {
    if (path === '/api/v1/query/suggest') {
      const q = opts?.params?.q ?? ''
      if (q === 'verdict==') {
        return Promise.resolve({ data: { suggestions: [
          { kind: 'value', value: 'failed', count: 3 },
          { kind: 'value', value: 'broken', count: 2 },
        ] } })
      }
      return Promise.resolve({ data: { suggestions: [] } })
    }
    if (path.endsWith('/property-keys')) return Promise.resolve({ data: PROPERTY_KEYS })
    if (path.endsWith('/filters')) return Promise.resolve({ data: SAVED })
    if (path.includes('/settings')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: {} })
  })
  vi.resetModules()
})

afterEach(() => {
  document.body.innerHTML = ''
})

// ── the reads ─────────────────────────────────────────────────────────────

type Row = { id: string; testid: string; el: HTMLElement; name: string }

/** the listed rows as facts: their id, their testid (the field's key), their shown name */
const rows = (): Row[] =>
  doc()
    .findAll<HTMLElement>('[data-testid="filter-picker"] [role="option"]')
    .map((o) => ({ id: o.attributes('id') ?? '', testid: o.attributes('data-testid') ?? '', el: o.element, name: (o.element.querySelector('.tfp-name')?.textContent ?? '').trim() }))
const selected = (): Row[] => rows().filter((r) => r.el.getAttribute('aria-selected') === 'true')
const search = () => doc().get('[data-testid="filter-picker-search"]')
const live = () => document.querySelector<HTMLElement>('#tor-live')?.textContent ?? null
const keyOf = (testid: string): string => testid.replace(/^filter-picker-field-/, '')
const backName = (key: string): string => `Back to the field list: ${key}`

/** THE RELATION (hazard 12): with a row listed, exactly one option reads
 *  selected and the search names THAT option; with none, the search names
 *  nothing and nothing reads selected */
function expectNamed(msg: string): void {
  const s = search()
  const sel = selected()
  const all = rows()
  const ad = s.attributes('aria-activedescendant')
  if (all.length) {
    expect(sel.length, `${msg}: exactly one option reads aria-selected="true" (of ${all.length})`).toBe(1)
    expect(ad, `${msg}: the search's aria-activedescendant is the selected option's id`).toBe(sel[0]!.id)
    expect(ad ? document.getElementById(ad) : null, `${msg}: the reference resolves to that option`).toBe(sel[0]!.el)
    expect(s.attributes('aria-expanded'), `${msg}: the search reads expanded`).toBe('true')
  } else {
    expect(sel.length, `${msg}: no option reads selected`).toBe(0)
    expect(ad, `${msg}: no row listed: the search carries no aria-activedescendant`).toBeUndefined()
    expect(s.attributes('aria-expanded'), `${msg}: the search reads collapsed`).toBe('false')
  }
}

async function press(key: string): Promise<void> {
  await search().trigger('keydown', { key })
  await flushPromises()
}

/** type a search ONE LETTER AT A TIME (hazard 5), reading after each letter */
async function type(text: string, after?: (typed: string) => Promise<void>): Promise<void> {
  let typed = (search().element as HTMLInputElement).value
  for (const ch of text) {
    await search().setValue(typed + ch)
    typed += ch
    await flushPromises()
    await after?.(typed)
  }
}

/** clear a search ONE LETTER AT A TIME, reading after each removal */
async function clear(after?: () => Promise<void>): Promise<void> {
  let v = (search().element as HTMLInputElement).value
  while (v) {
    v = v.slice(0, -1)
    await search().setValue(v)
    await flushPromises()
    await after?.()
  }
}

/** the cursor on the list's row `index` by the arrows alone (the row it rests on is read first); the row is returned */
async function cursorTo(index: number): Promise<Row> {
  const all = rows()
  const cur = all.findIndex((r) => r.el.getAttribute('aria-selected') === 'true')
  const n = all.length
  const presses = cur < 0 ? index + 1 : (index - cur + n) % n
  for (let i = 0; i < presses; i++) await press('ArrowDown')
  const now = rows()
  expect(now.findIndex((r) => r.el.getAttribute('aria-selected') === 'true'), `the cursor on the list's row ${index}`).toBe(index)
  return now[index]!
}

/** the value step's Back button FOUND BY ITS ACCESSIBLE NAME (hazard 3): a button's name from its author (aria-label), else its text */
function buttonNamed(name: string): DOMWrapper<HTMLButtonElement> | undefined {
  return doc().findAll<HTMLButtonElement>('[data-testid="filter-value-step"] button').find((b) => (b.attributes('aria-label') ?? b.text()) === name)
}

/** the listed rows by their section (the section head's text), in list order */
function sections(): { label: string; rows: Row[] }[] {
  const out: { label: string; rows: Row[] }[] = []
  for (const li of doc().findAll('#tfp-list > li')) {
    const head = li.find('.tfp-sechead')
    if (li.classes().includes('tfp-sec')) {
      out.push({ label: head.exists() ? head.text() : '', rows: [] })
      continue
    }
    const opt = li.find('[role="option"]')
    if (opt.exists()) {
      const row = rows().find((r) => r.el === opt.element)
      if (row) {
        if (!out.length) out.push({ label: '', rows: [] })
        out.at(-1)!.rows.push(row)
      }
    }
  }
  return out
}

// ── the cells ─────────────────────────────────────────────────────────────

describe("the filter picker's combobox laws (fix-pickers-combobox-laws)", () => {
  const mounted: Awaited<ReturnType<typeof mountFilter>>[] = []
  // earlier cells of the file leave their layers in the module's stack: every count here starts from none
  beforeEach(() => {
    for (const l of [...openLayers()]) popLayer(l)
  })
  afterEach(() => {
    while (mounted.length) mounted.pop()!.unmount()
  })
  const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms))
  /** past the exit fade (120 ms) and the landings' task */
  async function settle(ms = 220) {
    await flushPromises()
    await sleep(ms)
    await flushPromises()
  }
  /** the picker open, a group's list showing (PageDown from the Saved pane) */
  async function openList() {
    const w = await mountFilter()
    mounted.push(w)
    await openPicker(w)
    await press('PageDown')
    expect(rows().length, "a group's list shows").toBeGreaterThan(2)
    return w
  }
  /** the cursor on a row that is not the first (the list's third), its facts read */
  async function openOnThirdRow() {
    const w = await openList()
    const row = await cursorTo(2)
    expect(row.testid, 'the cursor rests on a row that is not the first').not.toBe(rows()[0]!.testid)
    return { w, row }
  }

  // THE DESCENDANT'S RELATION AND ITS ABSENCE
  it("the search names its cursor: aria-activedescendant equals the one selected option's id while the cursor rests on a row, and is absent with none", async () => {
    const w = await mountFilter()
    mounted.push(w)
    const picker = await openPicker(w)
    // the Saved pane: no row of the walk, no attribute, nothing selected, collapsed
    expect(picker.find('[data-testid="filter-picker-saved"]').exists(), 'the Saved pane shows at open').toBe(true)
    expect(document.getElementById('tfp-list'), 'the Saved pane has no list').toBeNull()
    expectNamed('at open (the Saved pane)')
    // PageDown: a group's list, the cursor handed its first row
    await press('PageDown')
    expect(rows().length).toBeGreaterThan(2)
    expectNamed('after PageDown')
    expect(selected()[0]!.el, 'PageDown hands the cursor the group\'s first row').toBe(rows()[0]!.el)
    // the arrows move the two together: down, down, up rests on the second row
    for (const k of ['ArrowDown', 'ArrowDown', 'ArrowUp']) {
      await press(k)
      expectNamed(`after ${k}`)
    }
    expect(selected()[0]!.el, 'the cursor on the second row after down, down, up').toBe(rows()[1]!.el)
    // a row's mouse event moves the cursor: the two together on that row
    const hovered = rows()[3]!
    await doc().get(`[data-testid="${hovered.testid}"]`).trigger('mousemove')
    await flushPromises()
    expectNamed("after a row's mousemove")
    expect(selected()[0]!.el, 'the cursor on the row the pointer moved over').toBe(hovered.el)
    // a search that matches nothing, a letter at a time: absent, nothing selected, collapsed
    await type('zzz', () => {
      // a fact per letter (the fold f2043ee9): a prefix that listed a row would park the cursor
      expect(rows(), 'the no-match search lists nothing from its first letter').toHaveLength(0)
      expectNamed('a search that matches nothing')
      return Promise.resolve()
    })
    expect((search().element as HTMLInputElement).value).toBe('zzz')
    expect(doc().find('#tfp-list [role="option"]').exists(), 'no option is listed').toBe(false)
    expectNamed('a search that matches nothing')
    // cleared: the two agree on a row again
    await clear()
    expectNamed('cleared')
    // (the list was unmounted and rebuilt while it was empty: the row is read by its testid, not its node)
    expect(selected()[0]?.testid, 'cleared: the cursor on the row the pointer left it on').toBe(hovered.testid)
  })

  // THE CURSOR BELONGS TO A ROW: four legs, each from a fresh mount with the cursor on the list's
  // third row (its facts read). The cells read the cursor's ROW alone (the descendant's relation is
  // the first cell's law). On the tip: (a), (b) and (c) red (the cursor keeps its position number),
  // (d) is green (the hand was already the tip's)
  // (a) KEPT: a search that keeps the row, a letter at a time: the cursor rests on it at its new place
  it('the cursor is KEPT: a search that keeps its row leaves the cursor on it at its new place, and the cleared search returns it to its old place', async () => {
    const { row } = await openOnThirdRow()
    const k = keyOf(row.testid)
    expect(k, "the cursor's row has a key").not.toBe('')
    await type('fail', (typed) => {
      const listed = rows()
      expect(listed.some((r) => r.testid === row.testid), `"${typed}" keeps the row listed`).toBe(true)
      expect(selected()[0]?.testid, `"${typed}": the cursor rests on its row at its new place (read ${selected().map((r) => keyOf(r.testid)).join(', ')})`).toBe(row.testid)
      return Promise.resolve()
    })
    expect(rows().length, '"fail" narrowed the list').toBeLessThan(11)
    // cleared, a letter at a time: the same row, at its old place
    await clear(() => {
      if (rows().some((r) => r.testid === row.testid)) expect(selected()[0]?.testid, 'clearing: the cursor stays on its row').toBe(row.testid)
      return Promise.resolve()
    })
    expect(selected()[0]?.testid, 'cleared: the cursor rests on the row it rested on before the search').toBe(row.testid)
    expect(selected()[0]?.el, 'cleared: at its old place (the list\'s third row)').toBe(rows()[2]?.el)
  })

  // (b) LEFT OUT: a search that leaves the row out: the FIRST listed row, and Enter opens that row's step
  it('the cursor is PARKED: a search that leaves its row out rests it on the FIRST listed row, and Enter opens that row\'s value step', async () => {
    const { row } = await openOnThirdRow()
    await type('r', () => Promise.resolve())
    const listed = rows()
    expect(listed.some((r) => r.testid === row.testid), '"r" leaves the cursor\'s row out').toBe(false)
    expect(listed.length, '"r" lists more rows than the cursor\'s old place: a kept position would not be the first').toBeGreaterThan(2)
    expect(selected()[0]?.testid, `its row gone: the cursor rests on the FIRST listed row, ${keyOf(listed[0]!.testid)} (read ${selected().map((r) => keyOf(r.testid)).join(', ')})`).toBe(listed[0]?.testid)
    await press('Enter')
    const stepBack = buttonNamed(backName(keyOf(listed[0]!.testid)))
    expect(stepBack, 'Enter opens the FIRST listed row\'s value step (its Back button carries that row\'s key)').toBeTruthy()
    expect(doc().find('[data-testid="filter-picker-search"]').exists(), 'the field list gave way to the value step').toBe(false)
  })

  // (c) REMEMBERED: a search that matches nothing, then cleared: the row the cursor rested on
  it('the cursor is REMEMBERED: while the list is empty it rests nowhere, and the cleared search returns it to its row', async () => {
    const { row } = await openOnThirdRow()
    await type('zzz', () => {
      expect(rows(), '"zzz" matches nothing from its first letter (the fold f2043ee9)').toHaveLength(0)
      expect(selected(), '"zzz" matches nothing: no option reads selected').toHaveLength(0)
      return Promise.resolve()
    })
    expect(rows(), '"zzz" matches nothing').toHaveLength(0)
    expect(selected(), 'while the list is empty the cursor rests nowhere').toHaveLength(0)
    await clear(() => {
      if (rows().length) expect(selected()[0]?.testid, 'clearing "zzz": the cursor returns to the row it rested on').toBe(row.testid)
      return Promise.resolve()
    })
    expect(selected()[0]?.testid, 'the list emptied and refilled: the cursor rests on the row it rested on before').toBe(row.testid)
  })

  // (d) HANDED: a search listing more than one group's rows, the cursor on a row that is not its group's
  //     first listed one, that group's nav row clicked: the group's first row
  it('the cursor is HANDED: a group switch hands it the group\'s first row, never the searched row it kept', async () => {
    await openOnThirdRow()
    await type('a', () => Promise.resolve())
    const bySection = sections().filter((x) => x.rows.length)
    expect(bySection.length, '"a" lists more than one group\'s rows').toBeGreaterThan(1)
    // the group with the most listed rows; the cursor on its LAST listed row (never that group's first listed one)
    const biggest = [...bySection].sort((x, y) => y.rows.length - x.rows.length)[0]!
    const group = biggest.label
    const itsRows = biggest.rows
    expect(itsRows.length, `the group "${group}" lists two rows at least`).toBeGreaterThan(1)
    const target = itsRows.at(-1)!
    expect(target.testid, 'the target is not its group\'s first listed row').not.toBe(itsRows[0]!.testid)
    await cursorTo(rows().findIndex((r) => r.el === target.el))
    expect(selected()[0]?.el, 'the cursor on the target row').toBe(target.el)
    const nav = doc().findAll('[data-testid="filter-picker"] .tfp-navrow').find((n) => n.find('.tfp-navlabel').text() === group)
    expect(nav, `the nav row of "${group}"`).toBeTruthy()
    await nav!.trigger('click')
    await flushPromises()
    expect((search().element as HTMLInputElement).value, 'the switch cleared the search').toBe('')
    expect(selected()[0]?.testid, `the group switch hands the cursor the group's FIRST row, ${keyOf(rows()[0]?.testid ?? '')} (read ${selected().map((r) => keyOf(r.testid)).join(', ')})`).toBe(rows()[0]?.testid)
    expect(rows()[0]?.testid, '... the group\'s first row, never the searched row (a fact the cell can tell)').not.toBe(target.testid)
    expect(rows().some((r) => r.testid === target.testid), '... though the searched row is still listed (a kept row would have stayed)').toBe(true)
  })

  // THE LANDING
  it("the value step lands focus on its Back button, named with its field key, and speaks its field; the landing's own back and an Escape dispatched on it", async () => {
    const w = await mountFilter()
    mounted.push(w)
    await openPicker(w)
    await press('PageDown')
    // a row that is not the first: its key and its name differ (the word carries the NAME)
    const row = await cursorTo(2)
    const k = keyOf(row.testid)
    expect(row.name, "the row's name, read as a fact").not.toBe('')
    expect(row.name, "the row's name is not its key (the word would be a tautology)").not.toBe(k)
    ;(search().element as HTMLInputElement).focus()
    expect(document.activeElement, 'the search holds focus before Enter').toBe(search().element)

    // AFTER ENTER: focus on the Back button, found by its name; the word
    await press('Enter')
    const step = doc().find('[data-testid="filter-value-step"]')
    expect(step.exists(), 'the value step is up').toBe(true)
    expect.soft(step.element.contains(document.activeElement), `after Enter: focus is inside the value step (document.activeElement reads ${document.activeElement?.tagName.toLowerCase()})`).toBe(true)
    const back = buttonNamed(backName(k))
    expect(back, `the Back button is found by its accessible name "${backName(k)}"`).toBeTruthy()
    expect.soft(document.activeElement, 'after Enter: focus lands on the Back button').toBe(back?.element)
    expect(back?.text(), 'its visible text (the key) is in its name').toContain(k)
    expect(live(), 'the word on the step\'s entry').toBe(`Values for ${row.name}.`)
    expect(doc().find('[data-testid="filter-picker-search"]').exists(), 'the field list gave way to the step').toBe(false)

    // THE LANDING'S OWN BACK: the field list's search focused, the cursor's row kept
    await back!.trigger('click')
    await flushPromises()
    expect(doc().find('[data-testid="filter-value-step"]').exists(), 'Back returns to the field list').toBe(false)
    expect(document.activeElement, "after the landing's own back: the field list's search").toBe(search().element)
    expectNamed('after Back')
    expect(selected()[0]!.testid, 'the cursor rests on the row it rested on').toBe(row.testid)

    // A ROW'S CLICK: the landing again, for that row
    const other = rows()[1]!
    const k2 = keyOf(other.testid)
    await doc().get(`[data-testid="${other.testid}"]`).trigger('click')
    await flushPromises()
    const back2 = buttonNamed(backName(k2))
    expect(back2, `after a row's click: the Back button is found by its name "${backName(k2)}"`).toBeTruthy()
    expect.soft(document.activeElement, "after a row's click: focus lands on the Back button").toBe(back2?.element)
    expect(live(), 'the word for the clicked row').toBe(`Values for ${other.name}.`)

    // AN ESCAPE DISPATCHED ON THE LANDING: the card closes whole, focus on the bar's input, the overlay open
    back2!.element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle(260)
    expect(doc().find('[data-testid="filter-popover"]').exists(), 'the card closed').toBe(false)
    expect.soft(document.activeElement, 'after the Escape: the bar\'s input').toBe(w.get('[data-testid="filter-input"]').element)
    expect(w.get('[data-testid="tor-filter-bar"]').classes(), 'the editing overlay stays open').toContain('editing')
  })

  // THE WORDS
  it('the picker speaks: "No matching field." when a search comes to match nothing, "<group label>, <n> fields" on the keyboard\'s group switch (singular at one), no other word', async () => {
    const w = await mountFilter()
    mounted.push(w)
    await openPicker(w)
    expect(doc().find('[data-testid="filter-picker-saved"]').exists(), 'the Saved pane shows at open').toBe(true)
    expect(live(), 'at open: nothing is spoken').toBeNull()
    /** the shown group's label and count, read from its nav row (facts) */
    const shown = () => {
      const n = doc().get('[data-testid="filter-picker"] .tfp-navrow[aria-current="true"]')
      return { label: n.find('.tfp-navlabel').text(), count: Number(n.find('.tfp-navcount').text()), testid: n.attributes('data-testid') }
    }
    const word = (g: { label: string; count: number }): string => `${g.label}, ${g.count} field${g.count === 1 ? '' : 's'}`

    // PageDown from the Saved pane: a field group's word
    await press('PageDown')
    let g = shown()
    expect(g.label, 'a group is shown').not.toBe('Saved')
    expect(g.count, 'its count is read').toBeGreaterThan(1)
    const first = word(g)
    expect(live(), 'a group switch by the keyboard speaks the label and the count').toBe(first)
    // the region is the polite status, its node replaced at each word
    const region = document.querySelector<HTMLElement>('#tor-live')!
    expect([region.getAttribute('role'), region.getAttribute('aria-live')], 'the region is polite role=status').toEqual(['status', 'polite'])
    const node = region.firstElementChild
    // the arrows move the cursor: no word
    await press('ArrowDown')
    expect(live(), 'an arrow speaks nothing').toBe(first)
    // a search that matches nothing, a letter at a time: the word on its arrival
    await type('zzz', (typed) => {
      expect(live(), `"${typed}": the word of an empty search`).toBe('No matching field.')
      return Promise.resolve()
    })
    expect(rows(), '"zzz" matches nothing').toHaveLength(0)
    expect(region.firstElementChild, "the region's node was replaced at the word").not.toBe(node)
    const emptyNode = region.firstElementChild
    // cleared: no other word
    await clear()
    expect(live(), 'clearing speaks nothing').toBe('No matching field.')
    expect(region.firstElementChild, 'no new node without a word').toBe(emptyNode)
    // the keyboard's switches: Run, then the one-field group (the singular)
    await press('PageDown')
    g = shown()
    expect(g.testid, 'PageDown switched the group').not.toBe('filter-picker-nav-saved')
    const second = word(g)
    expect(live(), 'the second group switch speaks its label and count').toBe(second)
    expect(region.firstElementChild, "the node replaced at the word").not.toBe(emptyNode)
    // a nav row's CLICK is no keyboard switch: no word
    await doc().findAll('[data-testid="filter-picker"] .tfp-navrow').find((n) => n.attributes('data-testid') !== g.testid && n.attributes('data-testid') !== 'filter-picker-nav-saved')!.trigger('click')
    await flushPromises()
    expect(live(), "a nav row's click speaks nothing").toBe(second)
    // on to the one-field group by the keyboard alone: the singular
    let singular: string | null = null
    for (let i = 0; i < 6 && singular === null; i++) {
      await press('PageDown')
      const cur = shown()
      if (cur.testid === 'filter-picker-nav-saved') continue
      expect(live(), `PageDown onto "${cur.label}" speaks its label and count`).toBe(word(cur))
      if (cur.count === 1) singular = live()
    }
    expect(singular, 'the one-field group was reached (the registry answers one key)').not.toBeNull()
    expect(singular, 'the singular at one').toMatch(/, 1 field$/)
    // the Saved pane by the keyboard: its own word for what it lists
    for (let i = 0; i < 6 && shown().testid !== 'filter-picker-nav-saved'; i++) await press('PageUp')
    expect(live(), "the Saved pane's switch names what it lists").toBe(`Saved, ${SAVED.length} saved filters`)
  })
})

// ── THE PLUS VERB BY POINTER (openspec fix-phone-tier-report-and-picker-defects,
//    item 3 / design 3) ──────────────────────────────────────────────────────
//
// THE FINDING (measured on the tip, cont/item3-filter-plus-verb, four tiers
// in both themes): the pointer click's target was the BAR (`.torf-bar`,
// editing) — the picker never mounted (8 of 8); Enter opened (8 of 8); a
// typed query then the plus opened (8 of 8). THE CAUSE: the root's @focusin
// sets `inputFocused`, so the pointer press's focus move on the verb flipped
// the bar into its ABSOLUTE editing overlay under the cursor mid-click, and
// the click landed on the bar. THE GUARD: `@pointerdown.prevent` on the verb,
// the +N overflow counter's own landed class.
//
// jsdom performs none of a press's default actions, so the cell MODELS the
// one that matters: after the pointerdown dispatches, unless the handler
// prevented it, the verb takes focus (a browser's focus move on the press;
// focusin bubbles to the root). On the tip the modelled press flips the bar
// (RED); with the guard the event reads default-prevented, no focus moves,
// the bar stays unflipped, and the click lands on the verb (GREEN).
describe('the plus verb opens by POINTER as by Enter (the pointerdown focus guard)', () => {
  const bar = (w: Awaited<ReturnType<typeof mountFilter>>) => w.get('[data-testid="tor-filter-bar"]')
  const pickerOpen = () => !!document.querySelector('[data-testid="filter-picker"]')

  /** a pointer press on `verb`, its default action (the focus move) modelled */
  async function pointerPress(w: Awaited<ReturnType<typeof mountFilter>>, verb: HTMLElement): Promise<{ prevented: boolean; flipped: boolean }> {
    const down = new PointerEvent('pointerdown', { bubbles: true, cancelable: true, pointerType: 'mouse', button: 0 })
    verb.dispatchEvent(down)
    if (!down.defaultPrevented) verb.focus() // the default action jsdom leaves undone
    await flushPromises()
    return { prevented: down.defaultPrevented, flipped: bar(w).classes().includes('editing') }
  }

  it('a POINTER press on the verb keeps the bar unflipped (the pointerdown prevented, no focus move); the click lands on the verb: the picker mounts, its search focused', async () => {
    const w = await mountFilter()
    const verb = w.get('[data-testid="filter-add"]').element as HTMLButtonElement
    const press = await pointerPress(w, verb)
    expect(press.prevented, 'the verb prevents its pointerdown (the +N counter\'s own guard)').toBe(true)
    expect(press.flipped, 'the bar stays unflipped through the press: the overlay never re-renders under the cursor').toBe(false)
    expect(document.activeElement, 'no focus moved').not.toBe(verb)
    // the click lands on the verb, as the cursor still rests on it
    verb.click()
    await flushPromises()
    expect(pickerOpen(), 'the picker mounts').toBe(true)
    expect(document.activeElement).toBe(search().element)
  })

  it('ON THE TIP\'s SHAPE the same modelled press flips the bar and the picker never opens (the guard is what the cell pins: with the verb\'s pointerdown left cancelable by a listener of its own, the flip returns)', async () => {
    const w = await mountFilter()
    const verb = w.get('[data-testid="filter-add"]').element as HTMLButtonElement
    // a listener that un-prevents nothing but stands AFTER the guard would read the guard's
    // effect; here the model runs the DEFAULT action by force, as a browser without the guard would
    const down = new PointerEvent('pointerdown', { bubbles: true, cancelable: true, pointerType: 'mouse', button: 0 })
    verb.dispatchEvent(down)
    verb.focus() // forced: the tip's press
    await flushPromises()
    expect(bar(w).classes().includes('editing'), 'the focus move flips the bar (the tip\'s defect, modelled)').toBe(true)
    // the click lands on the BAR now (the overlay under the cursor): the bar's own handler focuses the input
    bar(w).element.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
    await flushPromises()
    expect(pickerOpen(), 'no picker from a click that landed on the bar').toBe(false)
  })

  it('Enter on the verb still opens the picker with its search focused (the keyboard path untouched: a canceled pointerdown prevents the focus move alone)', async () => {
    const w = await mountFilter()
    const verb = w.get('[data-testid="filter-add"]').element as HTMLButtonElement
    verb.focus()
    // a button's Enter: the keydown, then the browser's own click on it (modelled)
    verb.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))
    verb.click()
    await flushPromises()
    expect(pickerOpen(), 'Enter opens the picker').toBe(true)
    expect(document.activeElement).toBe(search().element)
  })

  it('the typed-then-plus road still opens: a query typed in the field (the bar already editing), then the verb pressed by pointer (green on the tip too: the road the tip never broke, kept green by the guard)', async () => {
    const w = await mountFilter()
    const field = w.get('[data-testid="filter-input"]')
    await field.trigger('click')
    ;(field.element as HTMLInputElement).focus() // the click's default action (jsdom focuses nothing by itself)
    await field.setValue('sta')
    expect(bar(w).classes().includes('editing'), 'the field is focused: the bar edits').toBe(true)
    const verb = w.get('[data-testid="filter-add"]').element as HTMLButtonElement
    await pointerPress(w, verb)
    verb.click()
    await flushPromises()
    expect(pickerOpen(), 'the picker mounts over the typed query').toBe(true)
    expect(document.activeElement).toBe(search().element)
  })
})
