/**
 * TorGroupByPicker's row law and placement (improve-dashboards-2 R6.2,
 * R6.3; design 10's PINS 20 and 21): a row says a thing once — the
 * name, then the key in mono ONLY for a registry field (a property path
 * a viewer may type: `env.os`), then the kind; a built-in's key column
 * goes ("Verdict", never "verdict verdict"). The picker opens under its
 * trigger (`bottom-start`), never over the sidebar.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const TorGroupByPicker = (await import('@/components/filter/TorGroupByPicker.vue')).default
const src = (p: string): string => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string) => {
    if (String(url).includes('label-kinds')) {
      return { data: [{ kind: 'env', displayName: 'Env', type: 'text', status: 'confirmed', hidden: false }] }
    }
    if (String(url).includes('property-keys')) {
      return {
        data: [
          { key: 'os', type: 'text', status: 'confirmed', enumSuggested: false, valuesSeen: 3, valuesMatching: 3, distinctValues: 2, firstSeenAt: 1, updatedAt: 1, updatedBy: 'u', hidden: false },
          { key: 'build.id', type: 'text', status: 'confirmed', enumSuggested: false, valuesSeen: 3, valuesMatching: 3, distinctValues: 2, firstSeenAt: 1, updatedAt: 1, updatedBy: 'u', hidden: false },
        ],
      }
    }
    return { data: [] }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountPicker(modelValue = '') {
  const w = mount(TorGroupByPicker, {
    attachTo: document.body,
    props: { modelValue, project: 'demo', context: 'testruns', testid: 'gbp' },
  })
  await flushPromises()
  return w
}

type PickerWrapper = Awaited<ReturnType<typeof mountPicker>>

async function open(w: PickerWrapper) {
  await w.find('[data-testid="gbp"]').trigger('click')
  await flushPromises()
}

/** the picker shows one group at rest; a registry group's rows render
 *  through its nav row (the two-pane body's group nav). The popover
 *  body teleports to document.body: query globally, click natively. */
async function showGroup(_w: PickerWrapper, key: string) {
  document.querySelector<HTMLButtonElement>(`[data-testid="gbp-nav-${key}"]`)!.click()
  await flushPromises()
}

describe('pin 20 — a row prints its name, its key only for a registry field, its kind (R6.2)', () => {
  it('a built-in row prints no key column: the sentence-case name, then the kind ("Verdict", never "verdict verdict")', async () => {
    const w = await mountPicker()
    await open(w)
    const verdict = document.querySelector<HTMLElement>('[data-testid="gbp-field-verdict"]')!
    expect(verdict).toBeTruthy()
    expect(verdict.querySelector('.tgp-name')?.textContent?.trim()).toBe('Verdict')
    expect(verdict.querySelector('.tgp-key')).toBeNull()
    expect(verdict.querySelector('.tgp-type')?.textContent?.trim()).toBe('enum')
    w.unmount()
  })

  it('a registry row prints its key in mono (a property path a viewer may type), after the name; the dotted prefix rides dimmed', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'build')
    const buildId = document.querySelector<HTMLElement>('[data-testid="gbp-field-build.id"]')!
    expect(buildId).toBeTruthy()
    expect(buildId.querySelector('.tgp-name')?.textContent?.trim()).toBe('id')
    const key = buildId.querySelector('.tgp-key')!
    expect(key).toBeTruthy()
    expect(key.classList.contains('tor-mono')).toBe(true)
    expect(key.textContent?.trim()).toBe('build.id')
    expect(key.querySelector('.tgp-prefix')?.textContent?.trim()).toBe('build.')
    w.unmount()
  })

  it('a bare registry key (an env property) prints its mono key with no prefix span', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'env')
    const os = document.querySelector<HTMLElement>('[data-testid="gbp-field-os"]')!
    expect(os).toBeTruthy()
    expect(os.querySelector('.tgp-name')?.textContent?.trim()).toBe('os')
    expect(os.querySelector('.tgp-key')?.textContent?.trim()).toBe('os')
    expect(os.querySelector('.tgp-prefix')).toBeNull()
    w.unmount()
  })

  it('the row reads name, then key, then kind — one of each, in that order', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'build')
    const buildId = document.querySelector<HTMLElement>('[data-testid="gbp-field-build.id"]')!
    const order = [...buildId.querySelectorAll('.tgp-name, .tgp-key, .tgp-type')].map((el) => el.className.split(' ')[0])
    expect(order).toEqual(['tgp-name', 'tgp-key', 'tgp-type'])
    w.unmount()
  })
})

describe('pin 21 — the picker opens under its trigger (R6.3: placement bottom-start)', () => {
  it('the popover placement is bottom-start, and the old bottom-end is gone', () => {
    const s = src('src/components/filter/TorGroupByPicker.vue')
    expect(s).toContain('placement="bottom-start"')
    expect(s).not.toContain('placement="bottom-end"')
  })
})

// ── fix-group-by-picker-a11y (design 3 / 4's P4): the listbox's options ARE
// the row buttons ──────────────────────────────────────────────────────────
// The DOM after open, by testid and role: an option is its row's own
// `button` (`role="option"`, its row id for the keyboard walk's scroll,
// `aria-selected`, the inset ring, no focusable child); the `li` round it, a
// section head and the no-match note's `li` carry `role="presentation"` (a
// list item takes no role of its own: a `listitem` or a `group` inside a
// listbox reds axe's aria-required-children, aria-allowed-role and
// nested-interactive). The journey (`ds-runs-narrow.e2e.ts`) reads the same
// shape with axe itself, on a real layout; this pin reads it without a server.

/** the popover body teleports to document.body: query globally */
function must<T extends Element>(sel: string, what = sel): T {
  const el = document.querySelector<T>(sel)
  expect(el, `${what} renders (${sel})`).toBeTruthy()
  return el!
}
function all<T extends Element>(sel: string): T[] {
  return [...document.querySelectorAll<T>(sel)]
}

describe('P4 (fix-group-by-picker-a11y): one listbox whose options are the row buttons', () => {
  it('the list keeps its id and its name: `#tgp-list`, the combobox\'s aria-controls, named "Grouping fields"', async () => {
    const w = await mountPicker()
    await open(w)
    const list = must<HTMLUListElement>('[data-testid="gbp-list"]')
    expect(list.tagName).toBe('UL')
    expect(list.id, 'the id the combobox controls').toBe('tgp-list')
    expect(list.getAttribute('role')).toBe('listbox')
    expect(list.getAttribute('aria-label')).toBe('Grouping fields')
    const search = must<HTMLInputElement>('[data-testid="gbp-search"]')
    expect(search.getAttribute('role')).toBe('combobox')
    expect(search.getAttribute('aria-controls')).toBe('tgp-list')
    w.unmount()
  })

  it('every `-field-` testid sits on a BUTTON[role="option"] carrying aria-selected, its row id and the inset ring, inside an li[role="presentation"]', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'build') // a registry group: its row prints a key
    const rows = all<HTMLElement>('#tgp-list [data-testid^="gbp-field-"]')
    // DOM order is the keyboard walk's: the none row first, then the section's rows
    expect(rows.map((r) => r.dataset.testid)).toEqual(['gbp-field-', 'gbp-field-build.id'])
    for (const [i, row] of rows.entries()) {
      const at = row.dataset.testid
      expect(row.tagName, `${at}: an option is its row's own button`).toBe('BUTTON')
      expect(row.getAttribute('role'), `${at}: the role sits on the button`).toBe('option')
      expect(row.id, `${at}: the row id the keyboard walk scrolls to`).toBe(`gbp-row-${i}`)
      expect(row.getAttribute('aria-selected'), `${at}: aria-selected on the option (the none row is the cursor at open)`).toBe(i === 0 ? 'true' : 'false')
      expect((row as HTMLButtonElement).disabled, `${at}: enabled`).toBe(false)
      // RE-PINNED (openspec fix-house-picker-models-2, item 1): the OLD LAW read `a Tab stop (focusable)`, 0 here;
      // the milestone picker's landed model is carried: an option is NO TAB STOP (the arrows and the pointer the
      // road to every row, the search the panel's first tabbable control). An option's `tabindex` dropped reds here.
      expect(row.tabIndex, `${at}: no tab stop (tabindex -1; the old law's "a Tab stop (focusable)" retired by fix-house-picker-models-2)`).toBe(-1)
      expect(row.getAttribute('tabindex'), `${at}: the attribute names -1 (the milestone picker's own form)`).toBe('-1')
      expect(row.classList.contains('tor-ring-inset'), `${at}: the inset ring (L14)`).toBe(true)
      const li = row.parentElement!
      expect(li.tagName, `${at}: the row sits in a list item`).toBe('LI')
      expect(li.getAttribute('role'), `${at}: its list item is presentational`).toBe('presentation')
      expect(li.id, `${at}: the list item carries no row id`).toBe('')
      expect(li.hasAttribute('aria-selected'), `${at}: the list item carries no aria-selected`).toBe(false)
      expect(
        row.querySelector('button, a[href], input, select, textarea, iframe, [tabindex], [role="button"], [role="link"]'),
        `${at}: an option holds no focusable child (it is named by its own content)`,
      ).toBeNull()
    }
    // NAMED BY ITS CONTENT, space-joined in DOM order: the button carries
    // no aria-label and no aria-labelledby, and its parts read in order
    // (the name, then the note: the none row; the name, then the key, then
    // the kind: a registry row). The join itself is the accessible name's
    // (jsdom computes none: the DOM's textContent runs the spans together);
    // Chromium's is the journey's read (P1)
    const parts = (row: HTMLElement): string[] => [...row.children].filter((el) => el.tagName === 'SPAN').map((el) => el.textContent?.trim() ?? '')
    expect(rows.some((r) => r.hasAttribute('aria-label') || r.hasAttribute('aria-labelledby')), 'an option is named by its content alone').toBe(false)
    expect(parts(rows[0]!).join(' ')).toBe('No grouping One flat list, no groups')
    expect(parts(rows[1]!).join(' ')).toBe('id build.id text')
    w.unmount()
  })

  it('no list item under the listbox carries a role of its own: the section head is presentational and names no group', async () => {
    const w = await mountPicker()
    await open(w)
    const lis = all<HTMLLIElement>('#tgp-list li')
    expect(lis.length, 'the none row, the head and the section\'s rows').toBeGreaterThan(2)
    for (const li of lis) {
      expect(li.getAttribute('role'), `an li under the listbox takes no role of its own (${li.className || 'row'})`).toBe('presentation')
    }
    const head = must<HTMLLIElement>('#tgp-list li.tgp-sec', 'the section head')
    expect(head.getAttribute('role'), 'the head is presentational').toBe('presentation')
    expect(head.hasAttribute('aria-labelledby'), 'the head\'s group is gone (it wrapped the head alone and named no option)').toBe(false)
    expect(head.getAttribute('role') === 'group', 'no li[role=group]: aria-allowed-role').toBe(false)
    expect(must<HTMLElement>('#tgp-list .tgp-sechead', 'the head\'s text').textContent?.trim().length, 'the head keeps its text').toBeGreaterThan(0)
    w.unmount()
  })

  it('no option wraps a button and no list item is an option or a group: the roles sit on the buttons alone', async () => {
    const w = await mountPicker()
    await open(w)
    const options = all('#tgp-list [role="option"]')
    expect(options.length).toBeGreaterThan(0)
    expect(all('#tgp-list [role="option"] button').length, 'no [role=option] contains a button (nested-interactive)').toBe(0)
    expect(all('#tgp-list li[role="option"], #tgp-list li[role="group"]').length, 'no list item is an option or a group').toBe(0)
    for (const o of options) expect(o.tagName, 'every option is a button (focusable by itself)').toBe('BUTTON')
    expect(options.length, 'one option per `-field-` testid').toBe(all('#tgp-list [data-testid^="gbp-field-"]').length)
    w.unmount()
  })

  it('a search that matches nothing renders "No matching field." as no option: its note inside an li[role="presentation"]', async () => {
    const w = await mountPicker()
    await open(w)
    const search = must<HTMLInputElement>('[data-testid="gbp-search"]')
    search.value = 'zzzz-no-such-field'
    search.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
    const note = must<HTMLElement>('#tgp-list .tgp-note', 'the no-match note')
    expect(note.textContent?.trim()).toBe('No matching field.')
    const li = note.parentElement!
    expect(li.tagName).toBe('LI')
    expect(li.getAttribute('role'), "the note's list item is presentational (a bare li is a listitem in a listbox: aria-required-children)").toBe('presentation')
    expect(note.closest('[role="option"]'), 'the note is no option').toBeNull()
    expect(all<HTMLElement>('#tgp-list [data-testid^="gbp-field-"]').map((r) => r.dataset.testid), 'the none row alone remains').toEqual(['gbp-field-'])
    w.unmount()
  })
})

// ── fix-grouping-picker-combobox-laws (design 3 / 4's pin 8): the combobox
// laws in the unit tier ──────────────────────────────────────────────────────
// THE SEARCH NAMES ITS CURSOR; THE CURSOR BELONGS TO A ROW AND A SEARCH RESTS
// IT ON NO NONE ROW; `aria-selected` IS THE CURSOR's; THE PICKER SPEAKS. jsdom
// lays nothing out (design 4, hazard 1): the keys are dispatched ON the search
// and the attributes and `emitted('apply')` are read after the flush; the typed
// road is an input event a letter (hazard 2); the cells reuse `mountPicker` and
// its mocked registries by name (hazard 10): the Run group's three built-ins
// (Verdict, Lifecycle, Run ref), a Build row (`build.id`), an Env row (`os`),
// a Label row (`label.env`). Every listed row is a FACT read before a cell
// acts, and the descendant's VALUE is compared with the selected option's id
// (a relation, hazard 7). Each cell names the mutants that red it; the
// standing describes above are not edited.
describe('the combobox laws (fix-grouping-picker-combobox-laws, pin 8)', () => {
  const NONE = 'gbp-field-'
  type URow = { id: string; testid: string; name: string; selected: boolean; active: boolean; picked: boolean }
  type UState = {
    open: boolean
    value: string
    ad: string | null
    rows: URow[]
    selected: URow[]
    live: { text: string; role: string | null; ariaLive: string | null; marked: boolean } | null
    currentNav: string | null
  }
  /** every picker this describe mounts, unmounted after each cell (a failed assertion leaves none open) */
  const mounted: PickerWrapper[] = []
  /** the keyboard walk scrolls the cursor's row into view: jsdom lays nothing out and defines no scrollIntoView */
  const scrollIntoView = Element.prototype.scrollIntoView
  beforeEach(() => {
    Element.prototype.scrollIntoView = vi.fn()
  })
  afterEach(() => {
    for (const w of mounted.splice(0)) w.unmount()
    Element.prototype.scrollIntoView = scrollIntoView
  })

  /** the cell's next picker mounts alone: the one before is unmounted first (two open pickers would read as one list) */
  function dismiss(w: PickerWrapper): void {
    w.unmount()
    const at = mounted.indexOf(w)
    if (at >= 0) mounted.splice(at, 1)
  }
  async function mountAdd(): Promise<PickerWrapper> {
    const w = await mountPicker()
    mounted.push(w)
    return w
  }
  /** a level chip's picker (`mode="replace"`): `mountPicker`'s shape with the mode */
  async function mountReplace(modelValue: string): Promise<PickerWrapper> {
    const w = mount(TorGroupByPicker, {
      attachTo: document.body,
      props: { modelValue, project: 'demo', context: 'testruns', testid: 'gbp', mode: 'replace' as const },
    })
    await flushPromises()
    mounted.push(w)
    return w
  }

  const read = (): UState => {
    const s = document.querySelector<HTMLInputElement>('[data-testid="gbp-search"]')
    const rows: URow[] = all<HTMLElement>('#tgp-list [role="option"]').map((b) => ({
      id: b.id,
      testid: b.dataset.testid ?? '',
      name: (b.querySelector('.tgp-name')?.textContent ?? '').trim(),
      selected: b.getAttribute('aria-selected') === 'true',
      active: b.classList.contains('active'),
      picked: b.classList.contains('picked'),
    }))
    const liveEl = document.querySelector<HTMLElement>('#tor-live')
    return {
      open: !!s,
      value: s?.value ?? '',
      ad: s?.getAttribute('aria-activedescendant') ?? null,
      rows,
      selected: rows.filter((r) => r.selected),
      live: liveEl
        ? { text: liveEl.textContent ?? '', role: liveEl.getAttribute('role'), ariaLive: liveEl.getAttribute('aria-live'), marked: liveEl.firstElementChild?.hasAttribute('data-gpl-mark') ?? false }
        : null,
      currentNav: document.querySelector<HTMLElement>('[data-testid^="gbp-nav-"][aria-current="true"]')?.dataset.testid ?? null,
    }
  }
  const listing = (p: UState): string =>
    `listed [${p.rows.map((r) => `${r.testid.slice('gbp-field-'.length) || '∅'}${r.selected ? '*' : ''}`).join(' ')}] ad ${JSON.stringify(p.ad)} value ${JSON.stringify(p.value)}`
  const selectedIds = (p: UState): string[] => p.selected.map((r) => r.testid)
  const applies = (w: PickerWrapper): string[][] => (w.emitted('apply') ?? []).map((a) => [String(a[0]), String(a[1])])
  const rowOf = (p: UState, testid: string): URow | undefined => p.rows.find((r) => r.testid === testid)

  /** the cursor rests on `row`: the listbox's ONE selected option, its fill on it, and the search naming
   *  THAT option (the descendant's VALUE equals its id: a relation, never a literal index) */
  function expectCursor(p: UState, row: URow | undefined, msg: string, reds: string): void {
    expect(row, `${msg}: the row is listed (${listing(p)})`).toBeTruthy()
    expect(selectedIds(p), `${msg}: exactly one option reads aria-selected="true", "${row?.name}" (${reds}; ${listing(p)})`).toEqual([row?.testid])
    expect(p.selected[0]?.active, `${msg}: the cursor's fill sits on it`).toBe(true)
    expect(p.ad, `${msg}: the search names it (aria-activedescendant = the SELECTED option's id, wherever the refilter moved the row: the ids are by index; the binding dropped reds here)`).toBe(p.selected[0]?.id ?? null)
  }
  /** the cursor rests NOWHERE: no option selected, the search naming nothing */
  function expectNowhere(p: UState, msg: string): void {
    expect(selectedIds(p), `${msg}: no option reads aria-selected="true" (on the tip the none row stays selected; left on with the cursor nowhere, the attribute reds here too)`).toEqual([])
    expect(p.ad, `${msg}: the search carries no aria-activedescendant (left on with the cursor nowhere it reds axe's aria-valid-attr-value critical)`).toBeNull()
  }

  const search = (): HTMLInputElement => must<HTMLInputElement>('[data-testid="gbp-search"]', 'the search')
  /** a key ON the search (hazard 1), the flush after it */
  async function key(k: string): Promise<void> {
    search().dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }))
    await flushPromises()
  }
  async function arrows(n: number): Promise<void> {
    for (let i = 0; i < n; i++) await key('ArrowDown')
  }
  /** the typed road: an input event a letter (hazard 2) */
  async function type(text: string): Promise<void> {
    for (const ch of text) {
      const s = search()
      s.value += ch
      s.dispatchEvent(new Event('input', { bubbles: true }))
      await flushPromises()
    }
  }
  async function clearSearch(): Promise<void> {
    const s = search()
    s.value = ''
    s.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
  }
  /** mark the region's node: the next word must replace it (announce's law) */
  async function markLive(): Promise<void> {
    await flushPromises()
    document.querySelector('#tor-live')?.firstElementChild?.setAttribute('data-gpl-mark', '1')
  }
  /** the shown group's nav row: its label and its count, read as facts */
  const navFacts = (testid: string): { label: string; count: number } => {
    const row = document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)
    return { label: (row?.querySelector('.tgp-navlabel')?.textContent ?? '').trim(), count: Number((row?.querySelector('.tgp-navcount')?.textContent ?? '').trim()) }
  }

  // ── GREEN on the tip and staying green (task 1.2's oracle) ──

  it("the open's home, the hover, and Enter's apply with a row under the cursor", async () => {
    const w = await mountAdd()
    await open(w)
    let p = read()
    expect(p.rows.map((r) => r.testid), 'the Run view at open (facts)').toEqual([NONE, 'gbp-field-verdict', 'gbp-field-lifecycle', 'gbp-field-external_ref'])
    expect(selectedIds(p), 'the open rests the cursor on the none row (home)').toEqual([NONE])
    must<HTMLElement>('[data-testid="gbp-field-external_ref"]', 'Run ref').dispatchEvent(new MouseEvent('mousemove', { bubbles: true }))
    await flushPromises()
    p = read()
    expect(selectedIds(p), "a row's mousemove rests the cursor on that row").toEqual(['gbp-field-external_ref'])
    expect(p.selected[0]?.active, "... with its fill").toBe(true)
    await key('Enter')
    expect(applies(w), "Enter with a row under the cursor applies it (the cursor's row and the dimension source)").toEqual([['external_ref', 'dimension']])
    // the engine's exit fade is a real 120 ms timer (TorPopover's EXIT_MS): the panel leaves when it ends
    await vi.waitFor(() => expect(read().open, 'the pick closes the picker (after the exit fade)').toBe(false), { timeout: 2_000, interval: 25 })
  })

  it("a group switch homes the cursor: PageDown, PageUp, and the shown group's nav row clicked", async () => {
    const w = await mountAdd()
    await open(w)
    await key('ArrowDown')
    expect(selectedIds(read()), 'the cursor on Verdict before the switch').toEqual(['gbp-field-verdict'])
    await key('PageDown')
    let p = read()
    expect(p.currentNav, 'PageDown switched to the Build group').toBe('gbp-nav-build')
    expect(p.rows.map((r) => r.testid), 'the Build view (facts)').toEqual([NONE, 'gbp-field-build.id'])
    expect(selectedIds(p), 'the switch rests the cursor on the none row').toEqual([NONE])
    await key('ArrowDown')
    expect(selectedIds(read()), 'the cursor on the Build row').toEqual(['gbp-field-build.id'])
    must<HTMLButtonElement>('[data-testid="gbp-nav-build"]', "the shown group's nav row").click()
    await flushPromises()
    expect(selectedIds(read()), "the shown group's nav row clicked: home").toEqual([NONE])
    await key('ArrowDown')
    await key('PageUp')
    p = read()
    expect(p.currentNav, 'PageUp switched back to the Run group').toBe('gbp-nav-run')
    expect(selectedIds(p), 'PageUp rests the cursor on the none row').toEqual([NONE])
  })

  // ── RED on the tip (task 1.2's oracle: the names, the hand, the kept, the quiet, the memory, the words) ──

  it("THE SEARCH NAMES ITS CURSOR: the attribute equals the selected option's id and is absent with the cursor nowhere", async () => {
    const w = await mountAdd()
    await open(w)
    let p = read()
    expectCursor(p, p.rows[0], 'at open (the none row)', 'the binding dropped reds here')
    await arrows(2)
    p = read()
    expectCursor(p, p.rows[2], 'after two arrows (the third option)', 'the binding dropped, or bound to one row, reds here')
    await type('zzzz')
    p = read()
    expect(p.rows.map((r) => r.testid), 'a search that matches nothing lists the none row alone').toEqual([NONE])
    expectNowhere(p, 'a search that matches nothing')
    expect(must<HTMLElement>('#tgp-list .tgp-note', 'the note').textContent?.trim()).toBe('No matching field.')
    await key('ArrowDown')
    p = read()
    expectCursor(p, p.rows[0], 'the arrow from nowhere rests the cursor on the list\'s first row', 'the arrow from nowhere dropped reds here')
  })

  it('THE FINDING: from home a search hands the cursor the FIRST field row matched, and Enter applies it', async () => {
    const w = await mountAdd()
    await open(w)
    await type('e')
    const p = read()
    expect(p.rows.slice(1).map((r) => r.name), '"e" lists (facts: the Run group first, each group ranked)').toEqual(['Run ref', 'Verdict', 'Lifecycle', 'Env'])
    expectCursor(p, p.rows[1], '"e" from home', 'on the tip, and with the settle leaving the cursor on the none row, the none row stays selected; the hand to the LAST field row matched rests it on "Env"')
    await key('Enter')
    expect(applies(w), 'Enter applies the first match (on the tip: the none row, ["", "none"])').toEqual([['external_ref', 'dimension']])
    dismiss(w)

    // "ver" a letter at a time: the first field row matched at each letter
    const w2 = await mountAdd()
    await open(w2)
    let typed = ''
    for (const ch of 'ver') {
      await type(ch)
      typed += ch
      const q = read()
      expect(q.rows.slice(1).map((r) => r.name), `"${typed}" lists (facts)`).toEqual(typed === 'v' ? ['Verdict', 'Env'] : ['Verdict'])
      expectCursor(q, q.rows[1], `"${typed}" from home`, 'on the tip, and with the settle leaving the cursor on the none row, the none row stays selected')
    }
    await key('Enter')
    expect(applies(w2), 'Enter applies "Verdict"').toEqual([['verdict', 'dimension']])
  })

  it("KEPT: the cursor's field row still matched stays under the cursor, at its new place", async () => {
    // Run ref (the fourth option) under "e": listed first of the fields
    const w = await mountAdd()
    await open(w)
    await arrows(3)
    const row = read().selected[0]
    expect(row?.testid, 'the cursor rests on Run ref (the fourth option)').toBe('gbp-field-external_ref')
    await type('e')
    let p = read()
    expectCursor(p, row, '"e" with the cursor on Run ref', "the tip's clamp (the position kept: the fourth option) reds here")
    expect(p.rows.indexOf(p.selected[0]!), 'at its new place: the second option').toBe(1)
    await key('Enter')
    expect(applies(w), "Enter applies the cursor's row (on the tip: the row at its old position)").toEqual([['external_ref', 'dimension']])
    dismiss(w)

    // Lifecycle (the third option) under "e": listed fourth
    const w2 = await mountAdd()
    await open(w2)
    await arrows(2)
    const life = read().selected[0]
    expect(life?.testid, 'the cursor rests on Lifecycle (the third option)').toBe('gbp-field-lifecycle')
    await type('e')
    p = read()
    expectCursor(p, life, '"e" with the cursor on Lifecycle', "the tip's clamp (the position kept) and every change to the first row red here")
    expect(p.rows.indexOf(p.selected[0]!), 'at its new place: the fourth option').toBe(3)
  })

  it('RE-PARKED: once its row has left the list the cursor rests on the first field row matched, and Enter applies it', async () => {
    const w = await mountAdd()
    await open(w)
    await arrows(3)
    expect(selectedIds(read())).toEqual(['gbp-field-external_ref'])
    await type('v')
    const p = read()
    expect(p.rows.some((r) => r.testid === 'gbp-field-external_ref'), '"v" leaves Run ref out (a fact)').toBe(false)
    expect(p.rows.slice(1).map((r) => r.name), '"v" lists (facts)').toEqual(['Verdict', 'Env'])
    expectCursor(p, p.rows[1], '"v" with the cursor on Run ref', "the tip's clamp reds here (the position kept: the LAST row, Env)")
    await key('Enter')
    expect(applies(w), 'Enter applies the first field row matched (on the tip: label.env)').toEqual([['verdict', 'dimension']])
  })

  it("THE WALK: a walk to the none row mid-search stays while the search stands; the search's next letter rests the cursor on the first field row matched", async () => {
    const w = await mountAdd()
    await open(w)
    await type('ver')
    expectCursor(read(), rowOf(read(), 'gbp-field-verdict'), '"ver" from home', 'on the tip, and with the settle leaving the cursor on the none row, the none row stays selected')
    await key('ArrowUp')
    expect(selectedIds(read()), 'the walk rests the cursor on the none row while the search stands').toEqual([NONE])
    await type('d')
    expectCursor(read(), rowOf(read(), 'gbp-field-verdict'), '"verd" after the walk', "a walk kept across the search's next letter reds here")
    await key('Enter')
    expect(applies(w), 'Enter applies "Verdict"').toEqual([['verdict', 'dimension']])
  })

  it("NOWHERE AND QUIET: a search matching nothing rests the cursor nowhere, Enter emits nothing and leaves the picker open; an arrow rests the cursor on the list's first row", async () => {
    const w = await mountAdd()
    await open(w)
    await arrows(2)
    expect(selectedIds(read())).toEqual(['gbp-field-lifecycle'])
    await type('z')
    let p = read()
    expect(p.rows.map((r) => r.testid), '"z" lists the none row alone').toEqual([NONE])
    expectNowhere(p, '"z" from a field row')
    await key('Enter')
    expect(applies(w), "Enter with the cursor nowhere emits nothing (the tip's Enter, taken with the cursor nowhere, reds here: it emits the none row)").toEqual([])
    // the exit fade is a real 120 ms timer: a pick would have closed the picker once it ended (bound: 500 ms)
    const closed = await vi
      .waitFor(() => {
        if (read().open) throw new Error('the picker is open')
      }, { timeout: 500, interval: 25 })
      .then(() => true, () => false)
    expect(closed, 'the picker stays open').toBe(false)
    p = read()
    expect(p.open, 'the picker stays open').toBe(true)
    expect(p.value, 'the search stands').toBe('z')
    expectNowhere(p, 'after the quiet Enter')
    await key('ArrowDown')
    expectCursor(read(), read().rows[0], 'the arrow from nowhere', 'the arrow from nowhere dropped reds here')
  })

  it('RETURNED AND HOMED: the search cleared rests the cursor on its row where the shown group lists it, else on the none row; a group switch homes it', async () => {
    // the return
    const w = await mountAdd()
    await open(w)
    await arrows(2)
    expect(selectedIds(read())).toEqual(['gbp-field-lifecycle'])
    await type('zzzz')
    expectNowhere(read(), '"zzzz" from Lifecycle')
    await clearSearch()
    let p = read()
    expectCursor(p, rowOf(p, 'gbp-field-lifecycle'), 'cleared: the row it rested on returns', 'the memory dropped reds here (home)')
    expect(p.rows.indexOf(p.selected[0]!), 'at its old place (the third option)').toBe(2)
    dismiss(w)

    // else home: a row the shown group (Run) does not list
    const w2 = await mountAdd()
    await open(w2)
    await type('build')
    p = read()
    expect(p.rows.slice(1).map((r) => r.name), '"build" lists (facts)').toEqual(['id'])
    expectCursor(p, rowOf(p, 'gbp-field-build.id'), '"build" from home', 'on the tip, and with the settle leaving the cursor on the none row, the none row stays selected')
    await clearSearch()
    p = read()
    expect(p.currentNav, 'the Run view is shown at rest').toBe('gbp-nav-run')
    expectCursor(p, p.rows[0], 'cleared: the shown group does not list the row, so home', 'the tip reds here too (the none row was its only cursor)')

    // a group switch homes: PageDown mid-search (the search cleared, the hand stays)
    await type('e')
    expect(selectedIds(read()), '"e" rests the cursor on a field row').toEqual(['gbp-field-external_ref'])
    await key('PageDown')
    p = read()
    expect(p.value, 'the switch cleared the search').toBe('')
    // under "e" the groups with a match are Run and Label alone (a fact of this world): PageDown lands on Label
    expect(p.currentNav, 'the Label group is shown (the next one with a match)').toBe('gbp-nav-label')
    expectCursor(p, p.rows[0], 'PageDown mid-search', 'the home dropped reds here')
  })

  it("`aria-selected` is the cursor's beside the picked fill, at a replace mount", async () => {
    const w = await mountReplace('verdict')
    await open(w)
    let p = read()
    const verdict = rowOf(p, 'gbp-field-verdict')
    expect(verdict?.picked, 'the Verdict row reads picked (its fill)').toBe(true)
    expect(verdict?.selected, 'the Verdict row reads aria-selected="false" (aria-selected bound to the pick reds here)').toBe(false)
    expect(selectedIds(p), "the none row is the listbox's one selected option (the cursor's home at open)").toEqual([NONE])
    await key('ArrowDown')
    p = read()
    expect(selectedIds(p), 'ArrowDown selects Verdict (aria-selected bound to the pick reds here)').toEqual(['gbp-field-verdict'])
    expect(rowOf(p, 'gbp-field-verdict')?.picked, 'the picked fill stays').toBe(true)
    expect(p.selected[0]?.active, "the cursor's fill sits on it").toBe(true)
  })

  it('THE WORDS: "No matching field." when a search comes to match nothing; "<group label>, <n> fields" when the keyboard switches group', async () => {
    const w = await mountAdd()
    await open(w)
    await markLive()
    await type('z')
    let p = read()
    expect(p.live?.text, '"z": the region speaks "No matching field." (the word dropped reds here; on the tip the region stays empty)').toBe('No matching field.')
    expect([p.live?.role, p.live?.ariaLive], 'the region is polite role=status').toEqual(['status', 'polite'])
    expect(p.live?.marked, "the region's node was replaced at the word").toBe(false)
    // the letters typed on inside the state repeat nothing
    await markLive()
    await type('zzz')
    p = read()
    expect(p.live?.text, 'a further letter inside the state').toBe('No matching field.')
    expect(p.live?.marked, 'a further letter inside the state repeats nothing (the node stands)').toBe(true)
    // cleared: no other word
    await markLive()
    await clearSearch()
    p = read()
    expect(p.live?.text, 'cleared: no other word').toBe('No matching field.')
    expect(p.live?.marked, 'cleared: the node stands').toBe(true)
    // the keyboard's group switch: the shown group's label and count, read from its nav row
    for (const [k, nav] of [['PageDown', 'gbp-nav-build'], ['PageUp', 'gbp-nav-run']] as const) {
      await markLive()
      await key(k)
      p = read()
      const { label, count } = navFacts(nav)
      expect(p.currentNav, `${k}: the shown group`).toBe(nav)
      expect([label, count], `${k}: the nav row's label and count are read (facts)`).toEqual(k === 'PageDown' ? ['Build', 1] : ['Run', 3])
      expect(p.live?.text, `${k}: the region speaks the shown group's label and its count (the word dropped reds here)`).toBe(`${label}, ${count} field${count === 1 ? '' : 's'}`)
      expect(p.live?.marked, `${k}: the region's node was replaced at the word`).toBe(false)
    }
    // a nav row's click is no keyboard switch: it names itself and speaks nothing
    await markLive()
    must<HTMLButtonElement>('[data-testid="gbp-nav-build"]').click()
    await flushPromises()
    p = read()
    expect(p.currentNav, "the clicked nav row's group is shown").toBe('gbp-nav-build')
    expect(p.live?.text, 'a clicked nav row speaks nothing').toBe('Run, 3 fields')
    expect(p.live?.marked, 'the node stands').toBe(true)
  })
})

// ── fix-house-picker-models-2 (design 1, 3 and 4; pins 1, 3, 6, 9, 14, 15): THE OPTIONS ARE NO
// TAB STOPS, ESCAPE IS THE ENGINE's ALONE, and THE CURSOR's ROW IS SEEN WHEREVER IT SETTLES, in
// the unit tier ──────────────────────────────────────────────────────────────────────────────────
// THE MODEL CARRIED is the milestone picker's (archived fix-milestone-picker-keyboard-model): each option
// keeps its button, its role, its id, its `aria-selected`, its inset ring and its click, and takes `tabindex="-1"`;
// the search stays the combobox naming its cursor; the gallery's rows, the star and the nav keep the Tab order.
// jsdom walks no Tab (design 10, hazard 1): the cells read an option's `tabIndex` and the engine's reader's
// count (its selector mirrored, as the milestone spec mirrors it; never imported). ESCAPE IS THE ENGINE's
// ALONE (design 3): the popover contract's "never a local Escape handler"; the local branch that stood in
// `onSearchKeydown` and the star-name field's `@keydown.esc` closed this picker under an IME's key (a real
// composition's Escape carries `isComposing`, which the stack's own guard leaves to the IME: measured on the
// tip, RED there), so the cells dispatch the key with `isComposing` set and read the picker standing. THE
// SETTLE's SCROLL (design 4): jsdom lays nothing out (hazard 2), so the scroll is read as the stubbed
// `scrollIntoView`'s call on the cursor's row, once per settle, AFTER its row renders; the hover never scrolls
// (the scroll hangs on the settle's watcher, never on a cursor watcher: hazard 3). Each cell names the mutants
// that red it.
describe('fix-house-picker-models-2: the options are no tab stops; Escape is the engine\'s alone; the settle scrolls (pins 1, 3, 6, 9, 14, 15)', () => {
  const NONE = 'gbp-field-'
  const mounted: PickerWrapper[] = []
  /** the keyboard walk and the settle scroll the cursor's row into view: jsdom defines no scrollIntoView; the spy records each call's element */
  const scrollIntoView0 = Element.prototype.scrollIntoView
  let scrolled: Element[]
  beforeEach(() => {
    scrolled = []
    Element.prototype.scrollIntoView = function (this: Element) {
      scrolled.push(this)
    }
  })
  afterEach(() => {
    for (const w of mounted.splice(0)) w.unmount()
    Element.prototype.scrollIntoView = scrollIntoView0
  })
  /** the engine's tabbable reader (TorPopover's TABBABLE_SELECTOR and `isTabbable`), mirrored: jsdom has no layout, so no rect check (as the engine itself skips it there) */
  const TABBABLE = 'a[href], button, input, select, textarea, [tabindex], audio[controls], video[controls], summary'
  const tabbablesIn = (root: ParentNode): HTMLElement[] =>
    Array.from(root.querySelectorAll<HTMLElement>(TABBABLE)).filter(
      (el) => el.getAttribute('tabindex') !== '-1' && !el.matches(':disabled') && !el.closest('[inert], [hidden]') && !(el instanceof HTMLInputElement && el.type === 'hidden'),
    )
  async function mountAdd(modelValue = ''): Promise<PickerWrapper> {
    const w = await mountPicker(modelValue)
    mounted.push(w)
    return w
  }
  const q = <T extends Element>(sel: string): T => document.querySelector<T>(sel)!
  const panel = (): HTMLElement => q<HTMLElement>('.tor-pop')
  const options = (): HTMLElement[] => all<HTMLElement>('#tgp-list [role="option"]')
  const selectedRow = (): HTMLElement | undefined => options().find((o) => o.getAttribute('aria-selected') === 'true')
  const imeEsc = (el: Element) => el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true }))
  const gone = async (msg: string) => vi.waitFor(() => expect(!!document.querySelector('[data-testid="gbp-search"]'), msg).toBe(false), { timeout: 2_000, interval: 25 })
  const appliesOf = (w: PickerWrapper): string[][] => (w.emitted('apply') ?? []).map((a) => [String(a[0]), String(a[1])])
  /** the keys and the typed road, as the combobox-laws describe's (a key ON the search; an input event a letter) */
  const search = (): HTMLInputElement => q<HTMLInputElement>('[data-testid="gbp-search"]')
  async function key(k: string): Promise<void> {
    search().dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }))
    await flushPromises()
  }
  async function type(text: string): Promise<void> {
    for (const ch of text) {
      search().value += ch
      search().dispatchEvent(new Event('input', { bubbles: true }))
      await flushPromises()
    }
  }
  async function clearSearch(): Promise<void> {
    search().value = ''
    search().dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
  }
  /** the picker STANDS past the engine's exit fade (120 ms) and Vue's flush: its search in the document on a panel that is not closing (a panel read at once would still stand through the fade on the tip) */
  async function stands(): Promise<boolean> {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 260))
    await flushPromises()
    const s = document.querySelector('[data-testid="gbp-search"]')
    return !!s && !s.closest('.tor-pop')?.classList.contains('tor-pop-closing')
  }

  it('PIN 1 (unit): every option carries tabindex="-1" and none is among the panel\'s tabbable controls; the search, the gallery\'s rows, the star and the nav\'s rows are its stops (the milestone picker\'s model carried; RED on the tip: the options were 4 of the 10)', async () => {
    // a level set: the gallery (the built-in "by verdict") and the star show beside the Run view's three rows
    const w = await mountAdd('verdict')
    await open(w)
    const opts = options()
    expect(opts.map((o) => o.dataset.testid), 'the none row and the Run view\'s three rows are listed (facts)').toEqual([NONE, 'gbp-field-verdict', 'gbp-field-lifecycle', 'gbp-field-external_ref'])
    for (const o of opts) {
      expect(o.tagName, `${o.dataset.testid}: each option keeps its button`).toBe('BUTTON')
      expect(o.getAttribute('role'), `${o.dataset.testid}: its role`).toBe('option')
      expect(o.getAttribute('tabindex'), `${o.dataset.testid}: no tab stop (the option's tabindex dropped reds here: the Tab walk would stand on that row)`).toBe('-1')
      expect(o.tabIndex, `${o.dataset.testid}: tabIndex reads -1`).toBe(-1)
      expect(o.classList.contains('tor-ring-inset'), `${o.dataset.testid}: the inset ring stays`).toBe(true)
      expect(o.id, `${o.dataset.testid}: the row id stays`).toMatch(/^gbp-row-\d+$/)
      expect(o.hasAttribute('aria-selected'), `${o.dataset.testid}: aria-selected stays`).toBe(true)
    }
    const stops = tabbablesIn(panel()).map((el) => el.dataset.testid ?? el.tagName.toLowerCase())
    const optsAmong = tabbablesIn(panel()).filter((el) => el.getAttribute('role') === 'option')
    expect(optsAmong.length, 'no option is among the panel\'s tabbable controls').toBe(0)
    expect(stops, 'the search is the panel\'s first tabbable control').toContain('gbp-search')
    expect(stops[0], 'the search comes first').toBe('gbp-search')
    for (const g of ['run', 'label', 'env', 'build']) expect(stops, `the nav row of the ${g} group stays a tab stop (the nav made untabbable too: over-reach, reds here)`).toContain(`gbp-nav-${g}`)
    expect(stops, 'the gallery\'s built-in row stays a tab stop').toContain('gbp-builtin-by-verdict')
    expect(stops, 'the star stays a tab stop').toContain('gbp-star')
    expect(stops.length, 'the walk\'s count: the search, one gallery row, the star and four nav rows (an option\'s tabindex dropped adds four; the nav made untabbable subtracts four)').toBe(7)
    w.unmount()
  })

  it('PIN 3 (unit guards): a row\'s click still picks, the none row and a field row alike (the click dropped with the tabindex reds here); Enter on the search picks the cursor\'s row', async () => {
    const w = await mountAdd()
    await open(w)
    q<HTMLElement>('[data-testid="gbp-field-verdict"]').click()
    await flushPromises()
    expect(appliesOf(w), 'a field row\'s click applies it').toEqual([['verdict', 'dimension']])
    await vi.waitFor(() => expect(!!document.querySelector('[data-testid="gbp-search"]'), 'the pick closed the picker').toBe(false), { timeout: 2_000, interval: 25 })
    const w2 = await mountAdd()
    await open(w2)
    q<HTMLElement>('[data-testid="gbp-field-"]').click()
    await flushPromises()
    expect(appliesOf(w2), 'the none row\'s click removes the level').toEqual([['', 'none']])
    await vi.waitFor(() => expect(!!document.querySelector('[data-testid="gbp-search"]'), 'the pick closed the picker').toBe(false), { timeout: 2_000, interval: 25 })
    const w3 = await mountAdd()
    await open(w3)
    await type('lif')
    const before = selectedRow()
    expect(before?.dataset.testid, 'the cursor rests on the first field row matched (a fact)').toBe('gbp-field-lifecycle')
    await key('Enter')
    expect(appliesOf(w3), 'Enter on the search picks the cursor\'s row').toEqual([['lifecycle', 'dimension']])
  })

  it('PIN 6 (unit): an isComposing Escape dispatched on the search leaves the picker OPEN, its typed text kept and its cursor unmoved (RED on the tip: the local branch closed it under the IME\'s key); a REAL Escape still closes it, with a scope typed in ONE key', async () => {
    const w = await mountAdd()
    await open(w)
    await type('ver')
    const before = { value: q<HTMLInputElement>('[data-testid="gbp-search"]').value, selected: selectedRow()?.dataset.testid }
    expect(before, 'the facts before the key: the search typed, the cursor on a row').toEqual({ value: 'ver', selected: 'gbp-field-verdict' })
    imeEsc(q('[data-testid="gbp-search"]'))
    expect(await stands(), 'the picker stands under the IME\'s Escape, past the fade (a local Escape handler restored here reds it)').toBe(true)
    expect(q<HTMLInputElement>('[data-testid="gbp-search"]').value, 'its typed text kept').toBe('ver')
    expect(selectedRow()?.dataset.testid, 'its cursor unmoved').toBe('gbp-field-verdict')
    // the scope arm struck with it: under a typed scope the IME's key clears nothing
    await clearSearch()
    await type('label.')
    imeEsc(q('[data-testid="gbp-search"]'))
    expect(await stands(), 'the picker still stands under the IME\'s key with a scope typed').toBe(true)
    expect(q<HTMLInputElement>('[data-testid="gbp-search"]').value, 'the typed scope kept under the IME\'s key (the scope arm restored reds here)').toBe('label.')
    // the guard (tip-green): a REAL Escape closes on the stack's one key, never two
    await key('Escape')
    await gone('a REAL Escape closes the picker (the stack\'s own listener)')
  })

  it('PIN 6 (unit, the fifth site): an isComposing Escape dispatched on the STAR-NAME field leaves the star form standing with its name kept (RED on the tip: the field\'s @keydown.esc collapsed it); a REAL Escape closes the panel as before', async () => {
    const w = await mountAdd('verdict')
    await open(w)
    q<HTMLElement>('[data-testid="gbp-star"]').click()
    await flushPromises()
    const name = q<HTMLInputElement>('[data-testid="gbp-star-name"]')
    name.value = 'my grouping'
    name.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
    imeEsc(name)
    expect(await stands(), 'the panel stands under the IME\'s Escape, past the fade').toBe(true)
    expect(document.querySelector('[data-testid="gbp-star-name"]'), 'the star form stands under the IME\'s Escape (the field\'s handler restored reds here)').toBeTruthy()
    expect(document.querySelector<HTMLInputElement>('[data-testid="gbp-star-name"]')?.value, 'its name kept').toBe('my grouping')
    await key('Escape')
    await gone('a REAL Escape closes the panel (the stack\'s own listener; the star form goes with it)')
  })

  it('PIN 15 (unit): the settle\'s scroll: scrollIntoView is called on the cursor\'s row ONCE per settle, after its row renders (a search typed, a letter added, the search cleared); RED on the tip: the settle never scrolled', async () => {
    const w = await mountAdd()
    await open(w)
    expect(selectedRow()?.dataset.testid, 'at open the cursor rests on the none row (home)').toBe(NONE)
    scrolled.length = 0
    await type('v')
    expect(selectedRow()?.dataset.testid, 'the settle handed the cursor to Verdict').toBe('gbp-field-verdict')
    expect(scrolled.length, 'one call for the settle').toBe(1)
    expect(scrolled[0], 'on the cursor\'s row, rendered (the call moved ahead of the rows reads no element or a stale one)').toBe(selectedRow())
    expect(scrolled[0]?.isConnected, 'the row is in the document').toBe(true)
    await type('e')
    expect(selectedRow()?.dataset.testid, 'the cursor kept on Verdict under "ve"').toBe('gbp-field-verdict')
    expect(scrolled.length, 'one call for that settle too (a letter added re-settles: the combobox\'s own convention)').toBe(2)
    expect(scrolled[1], 'on the cursor\'s row').toBe(selectedRow())
    await clearSearch()
    expect(selectedRow()?.dataset.testid, 'the search cleared: the cursor rests on its row where the shown group lists it (Verdict), never a position').toBe('gbp-field-verdict')
    expect(scrolled.length, 'one call for the cleared search').toBe(3)
    expect(scrolled[2], 'on the cursor\'s row (the settle\'s scroll dropped reds here)').toBe(selectedRow())
    w.unmount()
  })

  it('PIN 14 (unit guard): the hover moves the cursor and never scrolls (the scroll bound to a cursor watcher reds here); the arrows keep their scroll', async () => {
    const w = await mountAdd()
    await open(w)
    await type('e')
    expect(options().length, '"e" lists several rows, among them Run ref (facts)').toBeGreaterThan(2)
    expect(options().some((o) => o.dataset.testid === 'gbp-field-external_ref'), 'Run ref is listed under "e"').toBe(true)
    scrolled.length = 0
    q<HTMLElement>('[data-testid="gbp-field-external_ref"]').dispatchEvent(new MouseEvent('mousemove', { bubbles: true }))
    await flushPromises()
    expect(selectedRow()?.dataset.testid, 'the pointer\'s hover moved the cursor').toBe('gbp-field-external_ref')
    expect(scrolled.length, 'the hover never scrolls').toBe(0)
    await key('ArrowDown')
    expect(scrolled.length, 'an arrow keeps its scroll').toBe(1)
    expect(scrolled[0], 'on the row the arrow reached').toBe(selectedRow())
  })
})

// ── THE FIX ROUND (the UI review's UI-F1 and UI-F3, the grouping picker's parity): the listbox `#tgp-list` takes
// `tabindex="-1"` alike (it never mounts in flow today: parity with its sibling, and the same keyboard-focusable-scroller
// hazard if it ever does), and its option rows keep the sticky head's height above them (`--tor-filter-picker-sec-h`).
describe('the fix round: the grouping picker\'s listbox is no tab stop; its rows keep the sticky head\'s height (UI-F1, UI-F3)', () => {
  const src = (p: string): string => readFileSync(join(import.meta.dirname, '..', p), 'utf8')
  const ruleOf = (css: string, selector: string): string => {
    const i = css.indexOf(`\n${selector} {`)
    return i >= 0 ? css.slice(i, css.indexOf('\n}', i) + 2) : ''
  }
  const mounted: PickerWrapper[] = []
  afterEach(() => {
    for (const w of mounted.splice(0)) w.unmount()
  })

  it('UI-F1 (parity): #tgp-list carries tabindex="-1" (RED on the landing: no attribute)', async () => {
    const w = await mountPicker()
    mounted.push(w)
    await open(w)
    const list = document.querySelector<HTMLElement>('#tgp-list')
    expect(list?.getAttribute('role'), 'the list is the listbox').toBe('listbox')
    expect(list?.getAttribute('tabindex'), 'the listbox is no tab stop').toBe('-1')
  })

  it('UI-F3 (source, parity): the option rows carry scroll-margin-top naming the head\'s height token (RED on the landing)', () => {
    const css = src('src/components/filter/TorGroupByPicker.vue')
    const rowRule = ruleOf(css, '.tgp-row')
    expect(rowRule, 'the option row\'s rule').toBeTruthy()
    expect(rowRule, 'the rows keep the head\'s height above them').toMatch(/scroll-margin-top:\s*var\(--tor-filter-picker-sec-h\)/)
    expect(ruleOf(css, '.tgp-sec'), 'the head is sticky at the top').toMatch(/position:\s*sticky/)
  })
})
