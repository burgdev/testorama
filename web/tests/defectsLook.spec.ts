/**
 * The pins of openspec unify-defects-runs-look, the registry's waves (the
 * vitest leg: structure, behaviour and the source rules jsdom never
 * computes; the geometry rides the journey `ds-defects-look.e2e.ts`).
 *
 *  P1 (THE P0, DEF-1)  every registry row and group row wears the
 *      primitive's `separated` and the host's block inset (ONE mechanism on
 *      both rows); an open group's first row wears no top hairline
 *  P2  `ROW_LINES` keeps the owner's line order (OWNER RULING 2)
 *  P3  Q1 (a): the head is `size="xl"`; the report's host (no title)
 *      renders no h1
 *  P4  the count line: the count, "in N groups", "loading N of M"; never a
 *      lane breakdown
 *  P5  Q8: the quick row's order (Sort first, Group by, Category, Override;
 *      no spacer); the select-all's home (the quick row on a fine desktop,
 *      the Select bar's "All shown" below 1024 or on a coarse pointer)
 *  P6  the strips: nowrap, one line, scroll-snap only on touch, the wheel
 *      wired on both
 *  P7  Q2: one Group by control on the registry's own vocabulary; the URL
 *      grammar nests to three levels; unknown keys read None
 *  P8  Q2: the tree (levels, aria, defaults, the Status-level glyph law)
 *
 * The mutant of each pin, run red once (the lane's evidence log under
 * $HOME/.tmp-ci/udl-logs/): remove `separated` from the list form or the
 * group row; remove the block inset from either host rule; drop the
 * open-header rule; flip ROW_LINES to title first; and for P3 to P8 (the
 * log lists each): drop `size="xl"`, restore the breakdown, restore the
 * spacer and the old order, restore the quick-row box below 1024, restore
 * `flex-wrap: wrap`, remove the wheel, pass no `groups`, group by the
 * first level alone, synthesize an "Unknown" group.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { h, nextTick, ref, type Ref } from 'vue'
import { useWheelSideways } from '@/composables/useWheelSideways'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'
import type { RegistryChip, RegistryGroupBy, UnifiedRow } from '@/components/defects/registryRows'

const WEB = join(import.meta.dirname, '..')
const src = (p: string) => readFileSync(join(WEB, 'src', p), 'utf8')
const now = Date.now()

// --- the source readers: a rule's selector and body, comments stripped ----

const noComments = (css: string): string => css.replace(/\/\*[\s\S]*?\*\//g, '')
const styleOf = (vue: string): string =>
  noComments([...vue.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!).join('\n'))
function rules(css: string): { selector: string; body: string }[] {
  const out: { selector: string; body: string }[] = []
  const walk = (text: string, prelude: string): void => {
    let i = 0
    while (i < text.length) {
      const open = text.indexOf('{', i)
      if (open === -1) break
      const selector = text.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < text.length && depth > 0) {
        if (text[j] === '{') depth++
        else if (text[j] === '}') depth--
        j++
      }
      const body = text.slice(open + 1, j - 1)
      if (selector.startsWith('@')) walk(body, `${prelude}${selector} `)
      else out.push({ selector: `${prelude}${selector}`, body })
      i = j
    }
  }
  walk(css, '')
  return out
}
const bodyOf = (css: string, selector: string): string =>
  rules(css)
    .filter((r) => r.selector === selector)
    .map((r) => r.body)
    .join('\n')

// --- the fixtures --------------------------------------------------------

function defect(id: string, title: string, state: string, over: Partial<Defect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 2,
    lastOccurrenceAt: now - 20_000,
    caseCount: 1,
    ...over,
  }
}
function suggestion(id: string, category: string, over: Record<string, unknown> = {}): TriageSuggestion {
  return {
    id,
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: `case-${id}`,
    resultId: `r-${id}`,
    category,
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: `expected 200, got 500 (${id})`,
    occurrences: 9,
    firstSeenAt: now - 3_600_000,
    lastSeenAt: now - 60_000,
    ...over,
  } as unknown as TriageSuggestion
}
const mute = { id: 'mute-1', projectId: 'p1', caseId: 'case-3', caseName: 'Checkout flow', reason: 'flaky', createdAt: now - 60_000, createdBy: 'tester' } as unknown as Mute

const ROWS: UnifiedRow[] = [
  { kind: 'defect', id: 'd1', defect: defect('d1', 'expected 200, got 500', 'new') as Defect },
  { kind: 'defect', id: 'd2', defect: defect('d2', 'login 500s', 'known', { category: 'product' }) as Defect },
  { kind: 'queue', id: 'sug-a', suggestion: suggestion('sug-a', 'assert') },
  { kind: 'mute', id: 'mute-1', mute },
]

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
})

/** the lane alone, as the report's Defects tab mounts it */
async function mountLane(extra: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RegistryLane, {
    props: {
      project: 'p1',
      rows: ROWS,
      chips: new Set<RegistryChip>(),
      chipCounts: { open: 2, closed: 1, queue: 4, dismissed: 0, muted: 1 },
      totalCount: 8,
      pageTotals: { open: 2, closed: 1, queue: 4, muted: 1, shownOpen: 2, shownClosed: 1, shownQueue: 4, shownMuted: 1 },
      search: '',
      filter: '',
      filterError: '',
      cat: '',
      override: false,
      sortKey: 'updated',
      sortDir: 'desc',
      selectedIds: new Set<string>(),
      selectedRowId: '',
      cursorId: '',
      acting: '',
      allShownSelected: false,
      bulkMuteCases: null,
      bulkMuteLoading: false,
      view: 'list',
      timelines: {},
      ...extra,
    },
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await nextTick()
  return wrapper
}

// ── P1: THE P0, the row's boundary ───────────────────────────────────────

describe('P1: every registry row and group row carries the boundary', () => {
  it('flat: every defect row wears the primitive\'s hairline class', async () => {
    const w = await mountLane()
    const rows = w.findAll('[data-testid="registry-list"] > [role="treeitem"]')
    expect(rows.length).toBe(ROWS.length)
    for (const r of rows) expect(r.classes(), `row ${r.attributes('data-row-id')}`).toContain('tor-list-row-sep')
    w.unmount()
  })

  it('grouped: the group rows and their child rows all wear it, the open header is aria-expanded', async () => {
    const w = await mountLane({ groupBy: 'category' as RegistryGroupBy })
    const items = w.findAll('[data-testid="registry-list"] > [role="treeitem"]')
    expect(items.length).toBeGreaterThan(ROWS.length) // the heads and the rows
    const heads = items.filter((i) => i.classes().includes('group-row'))
    expect(heads.length).toBeGreaterThan(0)
    for (const i of items) expect(i.classes(), i.attributes('data-testid') ?? i.attributes('data-row-id')).toContain('tor-list-row-sep')
    for (const h of heads) expect(h.attributes('aria-expanded')).toBe('true')
    w.unmount()
  })

  it('the host rules: both rows read the chapter\'s block inset (one token), and an open group\'s first row drops its top rule', () => {
    const row = styleOf(src('components/defects/RegistryRow.vue'))
    const lane = styleOf(src('components/defects/RegistryLane.vue'))
    expect(bodyOf(row, '.tor-list-row.reg-row')).toContain('padding-block: var(--tor-space-1)')
    expect(bodyOf(lane, '.tor-list-row.group-row')).toContain('padding-block: var(--tor-space-1)')
    const open = bodyOf(lane, ".reg-list .group-row[aria-expanded='true'] + .tor-list-row.tor-list-row-sep")
    expect(open).toContain('border-top: 0')
  })

  it('the table form is untouched: no `separated` on the tr', () => {
    const t = src('components/defects/RegistryRow.vue')
    const tableForm = t.slice(t.indexOf('v-if="mode === \'table\'"'), t.indexOf('v-else'))
    expect(tableForm).not.toContain('separated')
  })
})

// ── P2: the owner's line order stands (OWNER RULING 2) ───────────────────

describe('P2: the row keeps the owner\'s line order', () => {
  it('ROW_LINES reads the id line first, the title second', () => {
    expect(src('components/defects/RegistryRow.vue')).toContain(
      "const ROW_LINES: readonly (readonly TorListRowSlot[])[] = [['status', 'id', 'meta', 'counts'], ['title']]",
    )
  })

  it('in the DOM the title part follows the id part, on its own line', async () => {
    const w = await mountLane()
    const row = w.find('[data-testid="registry-list"] [data-defect]')
    const lines = row.findAll('.tor-list-row-line')
    expect(lines).toHaveLength(2)
    expect(lines[0]!.find('.tor-list-row-id').exists()).toBe(true)
    expect(lines[1]!.find('.tor-list-row-title').exists()).toBe(true)
    w.unmount()
  })
})

// ── the viewport stub: the tier laws need compact, narrow and coarse ─────

function stubMedia(answers: Record<string, boolean>) {
  const original = window.matchMedia
  window.matchMedia = ((query: string) => ({
    matches: answers[query] ?? false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
  return () => {
    window.matchMedia = original
  }
}
const COMPACT = '(max-width: 640px)'
const NARROW = '(min-width: 641px) and (max-width: 1023px)'
const COARSE = '(pointer: coarse)'
const LANE = src('components/defects/RegistryLane.vue')
const LANE_CSS = styleOf(LANE)

// ── P3: the head (Q1 (a)) ────────────────────────────────────────────────

describe('P3: the head reads the List\'s own size', () => {
  it('the lane\'s head is size="xl" at every tier (the source of the one head)', () => {
    const head = /<TorPaneHeader[\s\S]*?>/.exec(LANE)?.[0] ?? ''
    expect(head).toContain('size="xl"')
    expect(head).toContain(":level=\"1\"")
  })

  it('the h1 renders as the xl title and reads "Defects"; the report\'s host (titled=false) renders no h1', async () => {
    const w = await mountLane()
    const h1 = w.get('h1')
    expect(h1.text()).toBe('Defects')
    expect(h1.classes()).toContain('tor-pane-header-title-xl')
    w.unmount()
    const report = await mountLane({ titled: false })
    expect(report.find('h1').exists()).toBe(false)
    expect(report.find('[data-testid="tor-pane-header-count"]').exists()).toBe(true)
    report.unmount()
  })

  it('the head keeps its single row at 390: the actions render in the head\'s top row (the BAND is the journey\'s measure — jsdom lays out nothing, so a rect pin here cannot bite; ds-defects-look P3 shares the band at 390 for real, the pre-review\'s F5a)', async () => {
    const restore = stubMedia({ [COMPACT]: true, [COARSE]: true })
    const w = await mountLane({ selecting: false, overviewVerb: true })
    expect(w.find('h1').exists(), 'the compact head renders its h1').toBe(true)
    const actions = [...w.find('.tor-pane-header-top').element.querySelectorAll<HTMLElement>('button')]
    expect(actions.length, 'the head row carries actions beside the h1').toBeGreaterThan(0)
    w.unmount()
    restore()
  })
})

// ── P4: the count line ───────────────────────────────────────────────────

describe('P4: the count line', () => {
  const line = (w: Awaited<ReturnType<typeof mountLane>>) => w.get('[data-testid="tor-pane-header-count"]').text()

  it('flat: the count alone, never a lane breakdown', async () => {
    const w = await mountLane({ totalCount: 904 })
    expect(line(w)).toBe('904 defects')
    expect(line(w)).not.toMatch(/open|suggested|muted|closed/)
    w.unmount()
  })

  it('grouped: the count, then "in N groups" through the line\'s own separator element', async () => {
    const w = await mountLane({ totalCount: 4, groupBy: 'category' })
    // TorMetaLine's separator is an element: the TEXT glues the parts
    // ("4 defects·in 2 groups"), the room is the CSS (P4)
    expect(line(w)).toMatch(/^4 defects·in \d+ groups?$/)
    w.unmount()
  })

  it('while the walk runs: the count, then "loading N of M" through the separator element', async () => {
    const w = await mountLane({ totalCount: 904, walk: { fetched: 100, total: 904 } })
    expect(line(w)).toBe('904 defects·loading 100 of 904')
    w.unmount()
  })
})

// ── P5: the bar's order and the select-all's home (Q8) ───────────────────

describe('P5: the quick row', () => {
  const parts = (w: Awaited<ReturnType<typeof mountLane>>): string[] =>
    [...w.get('.rl-quick').element.children].map((c) => {
      const t = c.getAttribute('data-testid')
      if (t) return t
      if (c.querySelector('[data-testid="bulk-all"]')) return 'bulk-all'
      if (c.querySelector('[data-testid="registry-sort"]')) return 'registry-sort'
      if (c.querySelector('[data-testid="registry-category"]')) return 'registry-category'
      return c.className
    })

  it('a fine desktop: the select-all leads the quick row, then Sort, Group by, Category, Override; no spacer', async () => {
    const w = await mountLane()
    const order = parts(w)
    const at = (id: string) => order.findIndex((x) => x === id)
    expect(at('bulk-all')).toBe(0)
    expect(at('registry-sort')).toBeGreaterThan(at('bulk-all'))
    expect(at('registry-group')).toBeGreaterThan(at('registry-sort'))
    expect(at('registry-category')).toBeGreaterThan(at('registry-group'))
    expect(at('registry-override')).toBeGreaterThan(at('registry-category'))
    expect(w.find('.rl-quick-spacer').exists()).toBe(false)
    w.unmount()
  })

  it('below 1024 with the Select mode offered: Sort leads the quick row; the box is absent until Select, then it rides the bar as "All shown"', async () => {
    const restore = stubMedia({ [NARROW]: true })
    const off = await mountLane({ selecting: false })
    expect(off.find('.rl-quick [data-testid="bulk-all"]').exists()).toBe(false)
    expect(off.find('[data-testid="bulk-bar"]').exists()).toBe(false)
    expect(parts(off)[0]).toBe('registry-sort')
    off.unmount()
    const on = await mountLane({ selecting: true })
    expect(on.find('.rl-quick [data-testid="bulk-all"]').exists()).toBe(false)
    const box = on.get('[data-testid="bulk-bar"] [data-testid="bulk-all"]')
    expect(box.element.closest('label')?.textContent).toContain('All shown')
    // the bar is the box\'s first part
    expect(on.get('[data-testid="bulk-bar"]').element.firstElementChild?.contains(box.element)).toBe(true)
    on.unmount()
    restore()
  })

  it('a coarse pointer at 1024 and up: the same (the Select verb\'s own condition)', async () => {
    const restore = stubMedia({ [COARSE]: true })
    const w = await mountLane({ selecting: true })
    expect(w.find('.rl-quick [data-testid="bulk-all"]').exists()).toBe(false)
    expect(w.find('[data-testid="bulk-bar"] [data-testid="bulk-all"]').exists()).toBe(true)
    w.unmount()
    restore()
  })

  it('a host with no Select mode (selecting absent) keeps the box in the quick row at every tier', async () => {
    const restore = stubMedia({ [COMPACT]: true, [COARSE]: true })
    const w = await mountLane()
    expect(w.find('.rl-quick [data-testid="bulk-all"]').exists()).toBe(true)
    w.unmount()
    restore()
  })

  it('the box fires toggle-all from either home', async () => {
    const w = await mountLane()
    await w.get('[data-testid="bulk-all"]').setValue(true)
    expect(w.emitted('toggle-all')?.[0]).toEqual([true])
    w.unmount()
    const restore = stubMedia({ [NARROW]: true })
    const bar = await mountLane({ selecting: true })
    await bar.get('[data-testid="bulk-bar"] [data-testid="bulk-all"]').setValue(true)
    expect(bar.emitted('toggle-all')?.[0]).toEqual([true])
    bar.unmount()
    restore()
  })
})

// ── P6: the strips ───────────────────────────────────────────────────────

describe('P6: the two strips', () => {
  it('both strips are one line at every tier: nowrap, no wrapping fallback', () => {
    for (const sel of ['.rl-quick', '.chiprow']) {
      const base = bodyOf(LANE_CSS, sel)
      expect(base, `${sel} base rule`).toContain('flex-wrap: nowrap')
      for (const r of rules(LANE_CSS).filter((x) => x.selector.includes(sel) && /flex-wrap:\s*wrap(?!-)/.test(x.body))) {
        throw new Error(`${r.selector} wraps: ${r.body}`)
      }
    }
  })

  it('scroll-snap rides touch alone: no snap rule outside the coarse media block (fix-grouping-control-and-defect-head F2: the compact tier is not a touch tier)', () => {
    const snaps = rules(LANE_CSS).filter((r) => /scroll-snap-type/.test(r.body) && (r.selector.includes('.rl-quick') || r.selector.includes('.chiprow')))
    expect(snaps.length).toBeGreaterThan(0)
    for (const r of snaps) expect(r.selector, 'scroll-snap-type outside touch').toMatch(/@media \(pointer: coarse\)/)
    // both strips carry their snap through the coarse block ALONE: the
    // media of each rule is the coarse one, with no compact alternative
    for (const sel of ['.rl-quick', '.chiprow']) {
      const media = rules(LANE_CSS).filter((r) => /scroll-snap-type/.test(r.body) && r.selector.includes(sel)).map((r) => r.selector)
      expect(media, `${sel}: one snap rule`).toHaveLength(1)
      expect(media[0], `${sel}: the snap's media is the coarse pointer alone`).not.toMatch(/max-width/)
    }
  })

  it('both strips have the wheel wired to the lane\'s scroller, and the fade rides data-scroll', () => {
    expect(LANE).toContain('useWheelSideways(rlQuickEl, laneScrollEl)')
    expect(LANE).toContain('useWheelSideways(chipRowEl, laneScrollEl)')
    expect(LANE).toContain(':data-scroll="rlQuickFade"')
    expect(LANE).toContain(':data-scroll="chipRowFade"')
  })

  it('the composable keeps its guardrails: fine pointer, an overflowing strip, a vertical-dominant wheel, no modifier; released at the end', () => {
    const c = src('composables/useWheelSideways.ts')
    expect(c.toLowerCase()).toContain('fine pointer')
    expect(c).toMatch(/ctrlKey|metaKey|altKey|shiftKey/)
    expect(c).toMatch(/scrollWidth/)
    expect(c).toMatch(/Math\.abs\(e\.deltaY\)/)
    expect(c).toMatch(/scrollLeft/)
  })

  it("the release forwards to the host's target only while it can scroll, clamped, never animated (the fix round's F-R1); a prevent follows a write that MOVED and the no-move branch never prevents (fix-grouping-control-and-defect-head F2)", () => {
    const c = src('composables/useWheelSideways.ts')
    // the target gate: a target that cannot scroll (no room, or at its own
    // end the wheel's way) is passed over
    expect(c).toMatch(/function canMove\(/)
    expect(c).toMatch(/if \(max <= 1\) return false/)
    // the forward is a clamped scrollTop write on its destination (the
    // host's target, else the container under the pointer), never animated
    expect(c).toMatch(/dest\.scrollTop = Math\.max\(0, Math\.min\(max, dest\.scrollTop \+ /)
    // THE WRITE FIRST, THEN THE READ-BACK (F2, the new law): the strip's
    // own preventDefault comes AFTER its scrollLeft write and the
    // read-back between them — the landed shape prevented BEFORE the
    // write and read `scrollLeft` before it, and that order is the mutant
    const body = c.slice(c.indexOf('function onWheel('), c.indexOf('\n  }\n', c.indexOf('function onWheel(')))
    const write = body.indexOf('node.scrollLeft = Math.max(0, Math.min(max,')
    expect(write, 'the strip writes its scrollLeft').toBeGreaterThan(-1)
    const readBack = body.indexOf('(node.scrollLeft - before) * (toEnd ? 1 : -1)', write)
    expect(readBack, 'the read-back follows the write').toBeGreaterThan(write)
    // moved at least half a pixel THE WHEEL'S WAY (the tolerance back at a
    // pixel is the mutant: a 1px step on a free strip moves the container too)
    expect(body, 'a half pixel is a move').toContain('if (moved < 0.5) {')
    expect(body, 'no absolute-value read-back').not.toContain('Math.abs(node.scrollLeft')
    const toForward = body.indexOf('forward(e, toEnd)', readBack)
    expect(toForward, 'a write that did not move the strip takes the at-end branch').toBeGreaterThan(readBack)
    const prevent = body.indexOf('e.preventDefault()', toForward)
    expect(prevent, 'the strip prevents only after a write that moved').toBeGreaterThan(toForward)
    expect(body.slice(0, write), 'nothing is prevented before the write').not.toContain('e.preventDefault()')
    // the at-end branch is its own function, and it prevents on the
    // TARGET's write alone (the fall-through release never cancels: the
    // page never traps)
    const fn = c.slice(c.indexOf('function forward('), c.indexOf('\n  }\n', c.indexOf('function forward(')))
    expect(fn).toContain('dest.scrollTop = Math.max(0, Math.min(max,')
    expect(fn.match(/e\.preventDefault\(\)/g), 'the forward prevents once, on its own write').toHaveLength(1)
    expect(fn, 'the forward never writes the strip').not.toContain('node.scrollLeft')
    // THE CONTAINER UNDER THE POINTER (F2's measure: a released wheel is
    // absorbed over a snap strip at a touch tier): the forward's fallback
    // is the strip's scroll chain, never a bare release while anything
    // under the pointer can move
    expect(fn).toContain('? target : containerUnder(node, toEnd)')
    const chain = c.slice(c.indexOf('function containerUnder('), c.indexOf('\n}\n', c.indexOf('function containerUnder(')))
    expect(chain, 'the chain reads overflow-y auto or scroll, in DOM order').toMatch(/getComputedStyle\(n\)\.overflowY/)
    expect(chain).toContain('document.scrollingElement')
  })

  it('F2 (fix-grouping-control-and-defect-head): the composable on a snap strip — a write the snap rounds back is the strip\'s end: forwarded, never prevented; a write that moves is the strip\'s own', async () => {
    // a host around a strip whose scrollLeft is a SETTER that re-snaps like
    // a snap container (a step under the first item's width rounds back to
    // 0: Chromium's own answer to a programmatic write at the touch tier);
    // jsdom lays nothing out, so the strip's and the target's metrics are
    // the probe's own numbers
    const host = mount({
      setup() {
        const el = ref<HTMLElement | null>(null)
        const rel = ref<HTMLElement | null>(null)
        useWheelSideways(el as Ref<HTMLElement | null>, rel as Ref<HTMLElement | null>)
        return () => h('div', [h('div', { ref: el }), h('div', { ref: rel })])
      },
      attachTo: document.body,
    })
    await flushPromises() // the listener rides the ref's own watcher (a job on the next tick)
    const strip = host.element.children[0] as HTMLElement
    const target = host.element.children[1] as HTMLElement
    let left = 0
    let snap = true
    let wrongWay = false
    Object.defineProperty(strip, 'scrollLeft', {
      get: () => left,
      set: (v: number) => { left = wrongWay ? v + 50 : snap && v < 60 ? 0 : v },
      configurable: true,
    })
    Object.defineProperty(strip, 'scrollWidth', { get: () => 500, configurable: true })
    Object.defineProperty(strip, 'clientWidth', { get: () => 371, configurable: true })
    Object.defineProperty(target, 'scrollHeight', { get: () => 2000, configurable: true })
    Object.defineProperty(target, 'clientHeight', { get: () => 600, configurable: true })
    let targetTop = 0
    Object.defineProperty(target, 'scrollTop', {
      get: () => targetTop,
      set: (v: number) => { targetTop = v },
    })
    const wheel = (dy: number, dx = 0) => {
      const e = new WheelEvent('wheel', { deltaY: dy, deltaX: dx, cancelable: true, bubbles: true })
      strip.dispatchEvent(e)
      return e
    }
    try {
      // a snap strip at its start: a 4px step the snap rounds back IS the end
      // — the wheel is forwarded to the release target (its own pixels),
      // never swallowed
      snap = true
      let e = wheel(4)
      expect(left, 'the snap rounded the write back').toBe(0)
      expect(e.defaultPrevented, 'the forward prevented (it writes the target)').toBe(true)
      expect(targetTop, 'the release target took the step by the wheel\'s own pixels').toBe(4)
      // a step the snap keeps: the strip's own wheel, prevented AFTER the move
      snap = false
      e = wheel(100)
      expect(left, 'the strip moved by its own pixels').toBe(100)
      expect(e.defaultPrevented, 'a write that moved is prevented').toBe(true)
      expect(targetTop, 'the target holds while the strip scrolls').toBe(4)
      // a fine pointer's 4px trackpad step on a free strip moves 4px
      e = wheel(4)
      expect(left).toBe(104)
      expect(e.defaultPrevented).toBe(true)
      // a 1px step on a free strip IS a move (the strip keeps the pixel): the
      // strip's own wheel, prevented, the target holds (the 1px mutant: the
      // tolerance back at 1 forwards it and the target scrolls with the strip)
      e = wheel(1)
      expect(left, 'a 1px step moved the strip by 1px').toBe(105)
      expect(e.defaultPrevented, 'a 1px move is the strip\'s own').toBe(true)
      expect(targetTop, 'the target holds under a 1px step').toBe(4)
      left = 104
      // a snap that rounds the write the WRONG way (up, past where it sat)
      // is not a move the wheel's way: a wheel up (-1px) that lands ahead of
      // the strip is forwarded, never swallowed
      wrongWay = true
      e = wheel(-1)
      expect(targetTop, 'the wheel up moved the target UP').toBe(3)
      expect(e.defaultPrevented, 'forwarded (a wrong-way round is not a move)').toBe(true)
      wrongWay = false
      // the forward keeps the wheel's DIRECTION: at the strip's start a wheel
      // UP moves the target UP (the signed form flipped it down)
      left = 0
      targetTop = 50
      e = wheel(-10)
      expect(e.defaultPrevented, 'a wheel up at the strip\'s start is forwarded').toBe(true)
      expect(targetTop, 'a wheel up moves the target UP by its own pixels').toBe(40)
      left = 129
      e = wheel(10)
      expect(targetTop, 'a wheel down at the strip\'s end moves the target DOWN').toBe(50)
      left = 104
      targetTop = 4
      // at the strip's end (129 of 129): forwarded, the strip never over-scrolls
      left = 129
      e = wheel(100)
      expect(left, 'at its end the strip holds').toBe(129)
      expect(e.defaultPrevented, 'forwarded (the target can still scroll)').toBe(true)
      expect(targetTop, 'the target took the released delta').toBe(104)
      // THE TARGET'S OWN END with a container under the pointer that can
      // still move (the phone tier: the list sits in the page's own
      // container): the wheel is forwarded THERE, by its own pixels — a
      // bare release is absorbed over a snap strip at a touch tier
      targetTop = 1400
      const container = host.element as HTMLElement // the strip's ancestor
      container.style.overflowY = 'auto'
      let pageTop = 0
      Object.defineProperty(container, 'scrollHeight', { get: () => 3000, configurable: true })
      Object.defineProperty(container, 'clientHeight', { get: () => 800, configurable: true })
      Object.defineProperty(container, 'scrollTop', { get: () => pageTop, set: (v: number) => { pageTop = v }, configurable: true })
      e = wheel(100)
      expect(e.defaultPrevented, 'forwarded to the container under the pointer').toBe(true)
      expect(pageTop, 'the container took the wheel by its own pixels').toBe(100)
      // the target's own end AND the container's own end: released, never
      // prevented (the page never traps)
      pageTop = 2200
      e = wheel(100)
      expect(e.defaultPrevented, 'nothing to forward to: released, never prevented').toBe(false)
      expect(targetTop, 'clamped at the target\'s end').toBe(1400)
      expect(pageTop, 'the container holds at its end').toBe(2200)
      // a horizontal wheel, a diagonal one and ctrl+wheel are never touched
      targetTop = 100
      left = 0
      const untouched: WheelEvent[] = []
      untouched.push(wheel(0, 40)) // a horizontal wheel (a trackpad's deltaX)
      untouched.push(wheel(40, 60)) // a diagonal one that leans sideways
      const pinch = new WheelEvent('wheel', { deltaY: 40, ctrlKey: true, cancelable: true })
      strip.dispatchEvent(pinch) // a pinch-zoom wheel
      untouched.push(pinch)
      for (const u of untouched) expect(u.defaultPrevented, 'never touched, never prevented').toBe(false)
      expect(left, 'none of the three wrote the strip').toBe(0)
      expect(targetTop, 'none of the three wrote the target').toBe(100)
    } finally {
      host.unmount()
    }
  })
})

// ── P7: the one Group by control (Q2) ────────────────────────────────────

describe('P7: Group by', () => {
  it('the quick slot holds one role=group reading "Group by: None" flat; the picker lists the registry\'s dimensions alone', async () => {
    const w = await mountLane()
    const g = w.get('[data-testid="registry-group"]')
    expect(g.attributes('role')).toBe('group')
    expect(g.text()).toContain('Group by')
    expect(g.get('[data-testid="group-levels-none"]').text()).toBe('None')
    expect(w.findAll('[data-testid="registry-group"]')).toHaveLength(1)
    await w.get('[data-testid="registry-group-add"]').trigger('click')
    await flushPromises()
    for (const k of ['status', 'category', 'case']) expect(document.querySelector(`[data-testid="registry-group-add-field-${k}"]`), k).not.toBeNull()
    expect(document.querySelector('[data-testid="registry-group-add-field-verdict"]')).toBeNull()
    expect(document.querySelector('[data-testid="registry-group-add-gallery"]')).toBeNull()
    w.unmount()
  })

  it('a pick emits the grammar (and the lane\'s own memory groups the rows when no host passes one)', async () => {
    const w = await mountLane()
    await w.get('[data-testid="registry-group-add"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="registry-group-add-field-category"]') as HTMLElement).click()
    await flushPromises()
    expect(w.findAll('[data-testid="registry-list"] > .group-row').length).toBeGreaterThan(0)
    expect(sessionStorage.length, 'no storage holds the grouping').toBe(0)
    expect(localStorage.length, 'no grouping_recent entry').toBe(0)
    w.unmount()
  })

  it('the URL grammar: status,category survives; an unknown key reads None, ungrouped', async () => {
    const two = await mountLane({ groupBy: 'status,category' })
    expect(two.findAll('[data-testid="registry-group"] .tgl-pick').map((b) => b.text())).toEqual(['Status', 'Category'])
    two.unmount()
    const bad = await mountLane({ groupBy: 'branch' })
    expect(bad.find('[data-testid="group-levels-none"]').exists()).toBe(true)
    expect(bad.findAll('.group-row')).toHaveLength(0)
    bad.unmount()
  })

  it('a third level is offered, a fourth is not (no add button at the ceiling)', async () => {
    const two = await mountLane({ groupBy: 'status,category' })
    expect(two.find('[data-testid="registry-group-add"]').exists()).toBe(true)
    two.unmount()
    const three = await mountLane({ groupBy: 'status,category,case' })
    expect(three.find('[data-testid="registry-group-add"]').exists()).toBe(false)
    three.unmount()
  })

  it('the lane passes the host vocabulary (the mutant: the control with no `groups`)', () => {
    expect(LANE).toMatch(/<TorGroupLevels[\s\S]*?:groups="DEFECT_GROUPS"[\s\S]*?:max-levels="REGISTRY_MAX_LEVELS"/)
  })
})

// ── P8: the tree ─────────────────────────────────────────────────────────

describe('P8: the grouping tree', () => {
  const TREE: UnifiedRow[] = [
    { kind: 'queue', id: 'sug-1', suggestion: suggestion('sug-1', 'ui') },
    { kind: 'queue', id: 'sug-2', suggestion: suggestion('sug-2', '') },
    { kind: 'defect', id: 'd-open', defect: defect('d-open', 'login 500s', 'new', { category: 'product' }) as Defect },
    { kind: 'defect', id: 'd-dis', defect: defect('d-dis', 'old noise', 'dismissed', { category: 'product' }) as Defect },
  ]

  it('status then category: a level-2 group nests under its level-1 group; a row with no category sits directly under the level-1 group (no Unknown)', async () => {
    const w = await mountLane({ rows: TREE, groupBy: 'status,category' })
    const items = w.findAll('[data-testid="registry-list"] > [role="treeitem"]')
    const heads = items.filter((i) => i.classes().includes('group-row'))
    const text = (i: (typeof items)[number]) => i.text()
    expect(heads.some((h) => h.find('.ghead-label').text() === 'Suggested' && h.attributes('aria-level') === '1')).toBe(true)
    const ui = heads.find((h) => h.find('.ghead-label').text().toLowerCase() === 'ui')
    expect(ui, 'a level-2 group "Ui"').toBeTruthy()
    expect(ui!.attributes('aria-level')).toBe('2')
    expect(heads.some((h) => /Unknown/i.test(text(h))), 'no synthesized Unknown group').toBe(false)
    // the visual order: Suggested, then Ui, then the rows (ui's first, the bare one after)
    const order = items.map((i) => i.attributes('data-row-id') ?? text(i))
    const iUi = items.indexOf(ui!)
    expect(items[iUi + 1]!.attributes('data-row-id')).toBe('sug-1')
    expect(items[iUi + 1]!.attributes('aria-level')).toBe('3')
    void order
    w.unmount()
  })

  it('every group root is a treeitem with aria-level, aria-expanded; an EXPANDED root names its children in aria-controls', async () => {
    const w = await mountLane({ rows: TREE, groupBy: 'status,category' })
    const heads = w.findAll('[data-testid="registry-list"] > .group-row')
    expect(heads.length).toBeGreaterThan(2)
    let expandedHeads = 0
    for (const h of heads) {
      expect(h.attributes('role')).toBe('treeitem')
      expect(h.attributes('aria-level')).toMatch(/^[12]$/)
      expect(['true', 'false']).toContain(h.attributes('aria-expanded'))
      if (h.attributes('aria-expanded') !== 'true') continue // collapsed: its children are not rendered, so there is nothing to name
      expandedHeads++
      const controls = (h.attributes('aria-controls') ?? '').split(/\s+/).filter(Boolean)
      expect(controls.length, `${h.find('.ghead-label').text()} names its children`).toBeGreaterThan(0)
      for (const id of controls) expect(document.getElementById(id), `controlled id ${id} exists`).not.toBeNull()
    }
    expect(expandedHeads, 'the defaults leave expanded heads to pin').toBeGreaterThan(0)
    w.unmount()
  })

  it("the treeitem's accessible name carries its visible count text EXACTLY ONCE, reading title, space, count (the fix round's F-R2)", async () => {
    const w = await mountLane({ rows: TREE, groupBy: 'status,category' })
    for (const h of w.findAll('[data-testid="registry-list"] > .group-row')) {
      const count = h.find('[data-testid="registry-group-count"]').text()
      expect(count, 'the visible count text').toMatch(/^\d+ defects?$/)
      // the name is the labelledby parts' text, the accname join between
      // the references a space: it reads title, space, count. Each part's
      // text is read as the accessibility tree reads it, its edges
      // trimmed: a whitespace-only text node at a part's edge has no box
      // (fix-registry-row-name-mismatch R4 leaves one after the toggle,
      // the separator the label-in-name rule's reader counts; Chromium's
      // own name of the head is unchanged: ds-defects-look's P8/F-R2)
      const parts = (h.attributes('aria-labelledby') ?? '')
        .split(/\s+/).filter(Boolean)
        .map((id) => (document.getElementById(id)?.textContent ?? '').trim())
      const name = parts.join(' ')
      expect(name, `${count}: the name reads title, space, count exactly once`).toBe(`${h.find('.ghead-label').text()} ${count}`)
      expect(name.split(count).length - 1, 'the count appears EXACTLY ONCE (never the hidden copy beside the visible part)').toBe(1)
      // ONE source: the title part carries the label alone, never the count
      const titleId = (h.attributes('aria-labelledby') ?? '').split(/\s+/).find((id) => id.endsWith('-title'))
      expect(document.getElementById(titleId!)?.textContent, 'the title part carries no count copy').not.toContain(count)
    }
    w.unmount()
  })

  it('Suggested and Open start expanded; every other Status group starts collapsed; under Category every group starts expanded', async () => {
    // the defaults need groups on BOTH sides of the law: a Suggested, an
    // Open (a 'known' defect maps there), a New, a Dismissed (a
    // 'dismissed' suggestion maps there) and a Closed (a 'verified'
    // defect maps there) — statusGroupOf's mapping
    const BOTH: UnifiedRow[] = [
      { kind: 'queue', id: 'sug-1', suggestion: suggestion('sug-1', 'ui') },
      { kind: 'queue', id: 'sug-2', suggestion: suggestion('sug-2', 'ui', { state: 'dismissed' }) },
      { kind: 'defect', id: 'd-known', defect: defect('d-known', 'flaky retry', 'known') as Defect },
      { kind: 'defect', id: 'd-new', defect: defect('d-new', 'login 500s', 'new') as Defect },
      { kind: 'defect', id: 'd-ver', defect: defect('d-ver', 'old noise', 'verified') as Defect },
    ]
    const w = await mountLane({ rows: BOTH, groupBy: 'status' })
    const heads = w.findAll('[data-testid="registry-list"] > .group-row')
    const expOf = (label: string): string | undefined =>
      heads.find((h) => h.find('.ghead-label').text() === label)?.attributes('aria-expanded')
    expect(expOf('Suggested')).toBe('true')
    expect(expOf('Open')).toBe('true')
    expect(expOf('New'), 'every Status group but Suggested and Open starts collapsed').toBe('false')
    expect(expOf('Closed')).toBe('false')
    expect(expOf('Dismissed')).toBe('false')
    w.unmount()
    const cat = await mountLane({ rows: BOTH, groupBy: 'category' })
    for (const h of cat.findAll('[data-testid="registry-list"] > .group-row')) expect(h.attributes('aria-expanded')).toBe('true')
    cat.unmount()
  })

  it('with Status a level the rows drop the state glyph; flat they keep it', async () => {
    // the glyph is DefectStatusGlyph's .glyph inside the row's status
    // part (the part span itself renders whether or not it is filled)
    const flat = await mountLane({ rows: TREE })
    expect(flat.find('[data-testid="registry-list"] .tor-list-row-status .glyph').exists()).toBe(true)
    flat.unmount()
    const grouped = await mountLane({ rows: TREE, groupBy: 'status' })
    const rowsOnly = grouped.findAll('[data-testid="registry-list"] > [role="treeitem"]:not(.group-row)')
    expect(rowsOnly.length).toBeGreaterThan(0)
    for (const r of rowsOnly) expect(r.find('.tor-list-row-status .glyph').exists(), r.attributes('data-row-id')).toBe(false)
    grouped.unmount()
  })

  it('the count line reads the level-1 groups rendered', async () => {
    const w = await mountLane({ rows: TREE, groupBy: 'status,category' })
    expect(w.get('[data-testid="tor-pane-header-count"]').text()).toMatch(/in 3 groups$/)
    w.unmount()
  })
})
