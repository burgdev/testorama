/**
 * The mobile defects-page layout laws (openspec
 * fix-mobile-defects-comments, tasks 1 + 4 — the vitest leg):
 *
 *  - THE SEPARATOR LAW: the overview's facts line ends in a dangling
 *    "·" at mobile width (the owner's screenshot) — every separator
 *    now rides INSIDE its fact's wrapper, so a wrapped line starts
 *    with its dot and can never end on an orphan.
 *  - THE VALUE-LABEL LAW: the occurrences chart rendered no
 *    axis/value labels (no hover on touch) — the interactive plot
 *    renders in measured pixel space and a bar carries its value only
 *    when its slot fits BOTH the 24px floor and the widest value's
 *    DIGITS (~7px/digit + breathing — must-fix 3: a 4-digit count
 *    overruns, collides and clips); the sparkline stays decorative.
 *  - THE FADE EDGE LAW: the touch-scroll fades paint the edge that
 *    holds more ('start' → the gradient points `to left`, the
 *    listsMobile §2.3 gate) — the landed pair painted the wrong edge,
 *    so the overflow read as a hard mid-word cut with no affordance.
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import DefectsOverview from '@/components/defects/overview/DefectsOverview.vue'
import DefectBars from '@/components/defects/overview/DefectBars.vue'
import { plotBars } from '@/components/defects/overview/defectBarsGeometry'

const src = (rel: string) => readFileSync(`src/${rel}`, 'utf8')

function mountOverview(over: Record<string, unknown> = {}) {
  return mount(DefectsOverview, {
    props: {
      rows: [],
      openRows: [],
      lifecycle: 'open',
      openTotal: 1,
      closedTotal: 0,
      queueTotal: 8,
      mutesTotal: 0,
      timelines: {},
      ...over,
    },
  })
}

// ── the separator law ─────────────────────────────────────────────────

describe('the overview facts line: the separator never dangles', () => {
  it('renders exactly N-1 separators, each glued inside its fact wrapper (none after the last fact)', () => {
    const w = mountOverview()
    const facts = w.findAll('.fact')
    const seps = w.findAll('.fsep')
    expect(facts.length).toBe(5) // Open · Closed · Suggested · Mutes · Oldest open
    expect(seps.length).toBe(4)
    // every separator's wrapper ENDS with a fact: the dot travels WITH
    // the fact it introduces when the line wraps — a line can never
    // end on an orphan separator
    for (const wrap of w.findAll('.factwrap')) {
      const kids = wrap.element.children
      expect(kids.length).toBe(2)
      expect(kids[0]!.classList.contains('fsep')).toBe(true)
      expect(kids[1]!.classList.contains('fact')).toBe(true)
    }
    // the first fact rides bare (no leading dot on the line start)
    const factsLine = w.find('.ov-facts')
    expect(factsLine.element.firstElementChild!.classList.contains('fact')).toBe(true)
    // …and the LAST fact rides inside the last wrapper, so nothing
    // follows it that could wrap alone onto a dangling line end
    const wraps = w.findAll('.factwrap')
    expect(wraps[wraps.length - 1]!.element.lastElementChild!.classList.contains('fact')).toBe(true)
    w.unmount()
  })

  it('the wrapper is an unbreakable inline unit (the wrap unit is dot+fact)', () => {
    const css = src('components/defects/overview/DefectsOverview.vue')
    const i = css.indexOf('.factwrap {')
    expect(i).toBeGreaterThan(-1)
    const block = css.slice(i, css.indexOf('}', i))
    expect(block).toContain('display: inline-flex')
    // the facts line still wraps (whole units), never overflows
    const f = css.indexOf('.ov-facts {')
    expect(css.slice(f, css.indexOf('}', f))).toContain('flex-wrap: wrap')
  })

  it('keeps the landed dot count law the polish suite pinned (4 dots, 5 facts)', () => {
    const w = mountOverview({ openTotal: 3, closedTotal: 2, queueTotal: 5, mutesTotal: 7 })
    expect(w.findAll('.fsep').length).toBe(4)
    w.unmount()
  })
})

// ── the value-label law ───────────────────────────────────────────────

describe('the occurrences plot: value labels on the bars', () => {
  it('wide slots (≥24px) carry values in a 14px band above the bars', () => {
    // 2 bars across 56px measured → 28px slots: labels on
    const { bars, values } = plotBars(
      [
        { v: 4, label: 'run one: 4×' },
        { v: 2, label: 'run two: 2×' },
      ],
      56,
      56,
    )
    expect(values).toBe(true)
    expect(bars).toHaveLength(2)
    // the label band: bars live in height-14, the label sits above
    expect(bars[0]!.h).toBeCloseTo(42, 0) // (4/4) * (56-14)
    expect(bars[0]!.valueY).toBeCloseTo(56 - 42 - 3, 0)
    expect(bars[1]!.h).toBeCloseTo(21, 0) // (2/4) * 42
    // every firing bar's label sits clear of its own bar top
    for (const b of bars) expect(b.valueY).toBeLessThan(b.y)
  })

  it('narrow slots (many runs) keep the full bar height and no labels', () => {
    const points = Array.from({ length: 30 }, (_, i) => ({ v: i + 1 }))
    const { bars, values } = plotBars(points, 330, 56)
    expect(values).toBe(false) // 11px slots cannot fit a 12px label
    expect(bars[29]!.h).toBeCloseTo(56, 0) // the max bar owns the full height
    expect(bars[0]!.valueY).toBeGreaterThanOrEqual(0) // never read when off
  })

  it('a 4-digit count needs a slot that fits its DIGITS (must-fix 3: no collision, no svg-edge clip)', () => {
    // 12 runs across 330px: slot 27.5 passes the 24px floor but cannot
    // fit "1234" (~34px at 7px/digit + breathing) — labels stay OFF
    const points = Array.from({ length: 12 }, (_, i) => ({ v: i === 0 ? 1234 : i }))
    const off = plotBars(points, 330, 56)
    expect(off.values).toBe(false)
    // the same plot on a 420px pane (35px slots) fits its widest label
    const on = plotBars(points, 420, 56)
    expect(on.values).toBe(true)
    expect(on.bars[0]!.valueY).toBeLessThan(on.bars[0]!.y)
    // and small counts never trip the digit rule (1 digit fits 24px+)
    expect(plotBars([{ v: 9 }, { v: 3 }], 56, 56).values).toBe(true)
  })

  it('the component renders labels in the measured path and stays on the unit path before measuring', () => {
    const vue = src('components/defects/overview/DefectBars.vue')
    expect(vue).toContain('data-testid="defect-bar-value"')
    expect(vue).toContain('plotBars(props.points, measuredW.value, props.height)')
    // the sparkline keeps the landed 60×14 unit path, label-free
    const w = mount(DefectBars, {
      props: { points: [{ v: 1 }, { v: 3 }], aria: 'spark' },
    })
    const svg = w.find('svg.bars')
    expect(svg.attributes('viewBox')).toBe('0 0 60 14')
    expect(w.find('[data-testid="defect-bar-value"]').exists()).toBe(false)
    w.unmount()
    // the label font is the 12px floor token (never a raw px)
    const css = vue
    expect(css).toContain('.bval {')
    const i = css.indexOf('.bval {')
    expect(css.slice(i, css.indexOf('}', i))).toContain('var(--tor-text-min)')
  })

  // S-C7 (audit cluster 2, the ruling): the INTERACTIVE plot is a
  // GROUP — role=img makes its children presentational under ARIA,
  // hiding the focusable bar links from screen readers while they
  // still take Tab stops (a real defect, not just an axe rule); the
  // sparkline KEEPS role=img (no focusable children). Focus lives on
  // the bars, never on the svg.
  it('the plot role follows interactivity: group when interactive, img for the sparkline (S-C7)', () => {
    const interactive = mount(DefectBars, {
      props: { points: [{ v: 2, label: 'run A: 2 occurrences' }, { v: 5, label: 'run B: 5 occurrences' }], aria: 'occurrences over runs', interactive: true },
    })
    const iSvg = interactive.find('svg.bars')
    expect(iSvg.attributes('role')).toBe('group')
    expect(iSvg.attributes('aria-label')).toBe('occurrences over runs')
    // the bars stay named links under the group
    const bars = interactive.findAll('[data-testid="defect-bar"]')
    expect(bars.length).toBe(2)
    for (const b of bars) {
      expect(b.attributes('role')).toBe('link')
      expect(b.attributes('aria-label')).toBeTruthy()
    }
    // focus NEVER lives on the svg itself (the fix-candidates rule)
    expect(iSvg.attributes('tabindex')).toBeUndefined()
    interactive.unmount()

    const spark = mount(DefectBars, {
      props: { points: [{ v: 1 }, { v: 3 }], aria: 'spark', interactive: false },
    })
    const sSvg = spark.find('svg.bars')
    expect(sSvg.attributes('role')).toBe('img')
    // NO focusable descendant under role=img
    expect(spark.find('[tabindex="0"]').exists()).toBe(false)
    expect(spark.find('[role="link"]').exists()).toBe(false)
    spark.unmount()
  })

  // E3 (fix-ux-escalations, the owner-greenlit roving tabindex): the
  // interactive plot is ONE Tab stop — the report's own roving law
  // (TreeNodeRow / PaneTabStrip): exactly one bar tabindex=0, the rest
  // -1; ←/→ wrap, Home/End jump, Enter opens; a click moves the stop.
  it('E3: the plot is ONE Tab stop with roving arrows between the bars', async () => {
    const w = mount(DefectBars, {
      props: {
        points: [
          { v: 0, label: 'run 0: 0 occurrences' },
          { v: 2, label: 'run A: 2 occurrences' },
          { v: 0, label: 'run 1: 0 occurrences' },
          { v: 5, label: 'run B: 5 occurrences' },
        ],
        aria: 'occurrences over runs',
        interactive: true,
      },
      attachTo: document.body,
    })
    // zero bars render NOTHING (v-if) — the focusable set is the
    // rendered bars only: ranks 0..1 over raw indices 1 and 3
    const bars = () => w.findAll('[data-testid="defect-bar"]')
    expect(bars().length).toBe(2)
    const tabOf = (i: number) => bars()[i]!.attributes('tabindex')
    expect(tabOf(0)).toBe('0') // rank 0 holds the ONE Tab stop
    expect(tabOf(1)).toBe('-1') // every other bar is -1

    // ←/→ walk the RENDERED set, wrapping (the pane tabs' own law)
    await bars()[0]!.trigger('keydown', { key: 'ArrowRight' })
    expect(tabOf(1)).toBe('0') // the stop roved to rank 1
    expect(tabOf(0)).toBe('-1')
    await bars()[1]!.trigger('keydown', { key: 'ArrowRight' })
    expect(tabOf(0)).toBe('0') // wrapped back to rank 0
    await bars()[0]!.trigger('keydown', { key: 'End' })
    expect(tabOf(1)).toBe('0')
    await bars()[1]!.trigger('keydown', { key: 'Home' })
    expect(tabOf(0)).toBe('0')

    // Enter opens the FOCUSED bar (raw index, the pick payload)
    await bars()[0]!.trigger('keydown', { key: 'Enter' })
    // a click moves the roving stop with the activation
    await bars()[1]!.trigger('click')
    expect(tabOf(1)).toBe('0')
    await bars()[1]!.trigger('keydown', { key: ' ' })
    const picks = w.emitted('pick')
    expect(picks?.map((p) => p[0])).toEqual([1, 3, 3])
    w.unmount()
  })
})

// ── the fade edge law (the touch-scroll affordance) ───────────────────

describe('the registry strips fade the edge that holds more', () => {
  it("every data-scroll mask paints 'start' on the RIGHT edge (the gradient points to left)", () => {
    const css = src('components/defects/RegistryLane.vue')
    for (const row of ['.rl-quick', '.chiprow']) {
      const start = css.slice(css.indexOf(`${row}[data-scroll='start']`))
      expect(start.slice(0, 200)).toContain('to left')
      const end = css.slice(css.indexOf(`${row}[data-scroll='end']`))
      expect(end.slice(0, 200)).toContain('to right')
    }
    // the detail's tab strip carries the same corrected law
    const dv = src('components/defects/DefectView.vue')
    const start = dv.slice(dv.indexOf(".tabs[data-scroll='start']"))
    expect(start.slice(0, 200)).toContain('to left')
  })
})

// ── the stacked column (the clipped-row seam) ─────────────────────────

/** extract the balanced-brace block for the first rule whose selector
 *  text contains `sel` (must-fix 4: the landed test sliced to EOF and
 *  grepped loose strings — its 'overflow-y: visible' match lived in
 *  the unrelated .def-scroll rule, so the stack release could vanish
 *  with the test green; the assertions now bind selector→block) */
function ruleBlock(css: string, sel: string): string {
  const i = css.indexOf(sel)
  expect(i, `${sel}: the selector exists`).toBeGreaterThan(-1)
  const open = css.indexOf('{', i)
  let depth = 0
  for (let j = open; j < css.length; j++) {
    if (css[j] === '{') depth++
    else if (css[j] === '}') {
      depth--
      if (depth === 0) return css.slice(open, j)
    }
  }
  throw new Error(`${sel}: unbalanced braces`)
}

describe('the defects page at the narrow tier: the list is the page, nothing stacks under it (openspec unify-defects-runs-anatomy, M8)', () => {
  // RETIRED PIN: "the defects page stacks at the narrow tier" (the list
  // above the Overview) is replaced by this: the Overview is a verb and
  // its sheet, the detail is the sheet, and the lane alone owns the page
  // column (its natural height, its scroll released into the page)
  it('the lane takes natural height and its scroll releases into the page column; no right pane rule stacks under it', () => {
    const css = src('views/DefectsView.vue')
    const m = css.indexOf('@media (max-width: 1023px)')
    expect(m).toBeGreaterThan(-1)
    // scoped to the @media BLOCK itself (balanced braces), never a
    // slice-to-EOF that could match rules from later blocks
    const narrow = ruleBlock(css, '@media (max-width: 1023px)')
    // the stack law: natural heights, never shrink
    expect(ruleBlock(narrow, '.defects > .def-body {')).toContain('flex: none')
    // nothing stacks under the list: the right pane has no rule here
    expect(narrow).not.toContain('.def-right {')
    // the lane's pane releases into the page column — BOTH deep rules
    expect(ruleBlock(narrow, ':deep(.lane)'), '.lane releases its clip').toContain('overflow: visible')
    expect(ruleBlock(narrow, ':deep(.lane-scroll)'), '.lane-scroll releases BOTH axes').toContain('overflow: visible')
    // the release belongs to THIS shell only — RegistryLane itself
    // keeps its internal pane scroll (the report's Defects tab)
    const lane = src('components/defects/RegistryLane.vue')
    expect(lane).not.toContain('@media (max-width: 1023px)')
  })
})
