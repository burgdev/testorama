/**
 * The runs tab's owner round 3 asks (openspec
 * add-defect-view-refactoring, items 7+8, 2026-11-10):
 *
 *   group-by      "I also want it grouped by test with the runs below.
 *                 Actually both version could make sense, make it
 *                 toggle (grouped by test runs or tests)" — the tab's
 *                 Group-by toggle (Test runs | Tests), the same rows
 *                 regrouped client-side (NO new fetch), remembered in
 *                 sessionStorage under tor.defects.runsGroupBy
 *   run props     "Give also more information for the test run.
 *                 Similar to the history I want to see test run
 *                 properties" — the run group headers carry the run's
 *                 properties (the wire's runProperties: the run
 *                 detail's own fold), a compact line under the title
 *                 (the history view's chosen subset first, ad-hoc keys
 *                 after, branch never duplicated) and the FULL set one
 *                 popover away (values never tooltip-only)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'
import { useHistoryPrefs } from '@/stores/historyPrefs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const now = Date.now()

const RUN_B = 'run_01M6VZA2NM02VB4BP69STV7QT7' // newest
const RUN_A = 'run_01M6VZA2NM02VB4BP69AAAAAAA'

function runsRow(over: Record<string, unknown>) {
  return {
    resultId: '',
    testrunId: RUN_B,
    caseId: 'case-1',
    caseName: 'test_login_fails',
    caseFullName: 'tests.LoginTests.test_login_fails',
    runTitle: 'Python demo suite #31',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: false,
    durationMs: 900,
    createdAt: now - 10_000,
    runTotal: 412,
    matchState: 'matched',
    retries: 0,
    attempts: [],
    ...over,
  }
}

/** run B (newest): case-1 matched + case-2 ran; run A: case-1 passed +
 *  case-3 matched. run B carries 6 properties (chosen key first, ad-hoc
 *  keys after, branch excluded from the line); run A carries branch
 *  only (no line: the branch chip already says it). */
const RUN_B_PROPS = {
  'env.stage': 'production',
  'build.order': '31',
  'executor': 'testo watch',
  'env.region': 'eu-1',
  'priority': 'high',
  'branch': 'main',
}

const PAGE = {
  data: [
    runsRow({
      resultId: 'res_b1matched000000000000000',
      runProperties: RUN_B_PROPS,
    }),
    runsRow({
      resultId: 'res_b2ran0000000000000000000',
      caseId: 'case-2',
      caseName: 'test_checkout_total',
      caseFullName: 'tests.CheckoutTests.test_checkout_total',
      matchState: 'ran',
      messageFirstLine: 'timeout waiting for the card form',
      runProperties: RUN_B_PROPS,
    }),
    runsRow({
      resultId: 'res_a1passed00000000000000000',
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      status: 'passed',
      matchState: 'passed',
      messageFirstLine: '',
      createdAt: now - 300_000,
      runProperties: { branch: 'release' },
    }),
    runsRow({
      resultId: 'res_a3matched00000000000000000',
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      caseId: 'case-3',
      caseName: 'test_refund',
      caseFullName: 'tests.RefundTests.test_refund',
      matchState: 'matched',
      createdAt: now - 290_000,
      runProperties: { branch: 'release' },
    }),
  ],
  links: { next: '' },
}

function mountTab(page: unknown = PAGE, chosen: string[] = []) {
  apiMock.mockReset()
  apiMock.mockImplementation(() => Promise.resolve(page))
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RunsSurface, {
    props: { project: 'p1', subjectKind: 'defect', subjectId: 'd1' },
    global: {
      plugins: [pinia],
      components: {
        RouterLink: {
          props: ['to'],
          template:
            '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>',
        },
      },
    },
    attachTo: document.body,
  })
  if (chosen.length) {
    const prefs = useHistoryPrefs()
    prefs.setColumns('p1', chosen)
  }
  return flushPromises().then(() => wrapper)
}

beforeEach(() => {
  vi.clearAllMocks()
  sessionStorage.clear()
})

afterEach(() => {
  document.body.innerHTML = ''
})

const byTid = (w: Awaited<ReturnType<typeof mountTab>>, tid: string) =>
  w.find(`[data-testid="${tid}"]`)

// ── item 7: the Group-by toggle (runs | tests) ───────────────────────────────

describe('the Group-by toggle (owner round 3, item 7)', () => {
  it('renders the two options with Test runs the landing posture', async () => {
    const w = await mountTab()
    expect(byTid(w, 'runs-groupby-runs').attributes('aria-checked')).toBe('true')
    expect(byTid(w, 'runs-groupby-tests').attributes('aria-checked')).toBe('false')
    // the landing grouping: run group headers with the RUN- link
    expect(byTid(w, `runs-group-${RUN_B}`).exists()).toBe(true)
    expect(byTid(w, `runs-case-case-1`).exists()).toBe(false)
    w.unmount()
  })

  it('Tests regroups the SAME rows by case: full name + match summary headers, the runs under with their per-run badges, NO refetch', async () => {
    const w = await mountTab()
    const callsBefore = apiMock.mock.calls.length
    await byTid(w, 'runs-groupby-tests').trigger('click')
    await flushPromises()
    // the same feed, regrouped client-side: no occurrence refetch
    expect(apiMock.mock.calls.length).toBe(callsBefore)
    // case groups carry the case's FULL NAME and the match summary
    const c1 = byTid(w, 'runs-case-case-1')
    expect(c1.exists()).toBe(true)
    expect(c1.text()).toContain('tests.LoginTests.test_login_fails')
    expect(byTid(w, 'runs-count-case-1').attributes('aria-label')).toBe('1 of 2 runs matched')
    expect(c1.text()).toContain('of 2 runs matched')
    const c3 = byTid(w, 'runs-case-case-3')
    expect(c3.text()).toContain('of 1 runs matched')
    // the rows under a case carry their per-run matchState badges and
    // the RUN identity as context (the case is the group now)
    expect(byTid(w, 'runs-match-res_b1matched000000000000000').classes()).toContain('matched')
    expect(byTid(w, 'runs-match-res_a1passed00000000000000000').classes()).toContain('passed')
    const row = byTid(w, 'runs-row-res_a1passed00000000000000000')
    expect(row.text()).toContain('RUN-AAAAAAA') // the RUN- short id context
    expect(row.text()).toContain('#25') // the run tail (runNameTail's grammar)
    // the full run title rides the tail span's title attribute
    expect(row.find('.r-case').attributes('title')).toBe('Python demo suite #25')
    // the case full name is NOT repeated inside its own group's rows
    expect(row.text()).not.toContain('tests.LoginTests.test_login_fails')
    // the disclosure anatomy follows the grouping (the M8 nesting law)
    expect(byTid(w, 'runs-case-toggle-case-1').attributes('aria-controls')).toBe(
      'runs-group-rows-case-1',
    )
    w.unmount()
  })

  it('the toggle is session-remembered (tor.defects.runsGroupBy); a fresh mount restores Tests', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-groupby-tests').trigger('click')
    expect(sessionStorage.getItem('tor.defects.runsGroupBy')).toBe('tests')
    w.unmount()
    const w2 = await mountTab()
    expect(byTid(w2, 'runs-groupby-tests').attributes('aria-checked')).toBe('true')
    expect(byTid(w2, 'runs-case-case-1').exists()).toBe(true)
    w2.unmount()
  })

  it('toggling back to Test runs restores the run grouping and its headers', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-groupby-tests').trigger('click')
    await byTid(w, 'runs-groupby-runs').trigger('click')
    await flushPromises()
    expect(byTid(w, `runs-group-${RUN_B}`).exists()).toBe(true)
    expect(byTid(w, `runs-case-case-1`).exists()).toBe(false)
    w.unmount()
  })

  it('the in-tab filters keep working under the tests grouping (chips + text over the regrouped view)', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-groupby-tests').trigger('click')
    // the Match chip narrows the regrouped rows: case-2 (ran only)
    // empties its group, case-1 keeps its matched run
    await byTid(w, 'runs-chip-match').trigger('click')
    expect(byTid(w, 'runs-case-case-1').exists()).toBe(true)
    expect(byTid(w, 'runs-case-case-2').exists()).toBe(false)
    await byTid(w, 'runs-chip-match').trigger('click')
    // the text needle over the run identity: the case-1 group keeps
    // only the run A row
    const input = w.find('[data-testid="compare-filter-input"]')
    await input.setValue('suite #25')
    await flushPromises()
    const c1rows = byTid(w, 'runs-case-case-1').findAll('[data-testid^="runs-row-"]')
    expect(c1rows).toHaveLength(1)
    w.unmount()
  })
})

// ── item 8: the run properties on the group headers ─────────────────────────

describe('the run properties surface (owner round 3, item 8)', () => {
  it('a compact props line rides under the run title: chosen subset first, ad-hoc keys after, branch never duplicated', async () => {
    const w = await mountTab(PAGE, ['prop.env.stage', 'prop.priority'])
    const line = byTid(w, `runs-props-${RUN_B}`)
    expect(line.exists()).toBe(true)
    const chips = line.findAll('.r-prop')
    const texts = chips.map((c) => c.text())
    // the history view's CHOSEN subset leads (chosen order), then the
    // ad-hoc keys key-ASC, capped at 4; branch rides its own chip in
    // the header row, never duplicated in the line
    expect(texts).toEqual([
      'env.stage=production',
      'priority=high',
      'build.order=31',
      'env.region=eu-1',
    ])
    // values are visible text, never tooltip-only (the popover law)
    expect(line.text()).toContain('production')
    w.unmount()
  })

  it('without chosen columns the line falls back to the ad-hoc keys in key order', async () => {
    const w = await mountTab()
    const texts = byTid(w, `runs-props-${RUN_B}`)
      .findAll('.r-prop')
      .map((c) => c.text())
    expect(texts).toEqual([
      'build.order=31',
      'env.region=eu-1',
      'env.stage=production',
      'executor=testo watch',
    ])
    w.unmount()
  })

  it('a run with only the branch property renders NO line (the branch chip already says it)', async () => {
    const w = await mountTab()
    expect(byTid(w, `runs-props-${RUN_A}`).exists()).toBe(false)
    w.unmount()
  })

  it('the +N overflow opens the popover with the FULL set (branch included); Esc closes it', async () => {
    const w = await mountTab(PAGE, ['prop.env.stage'])
    const more = byTid(w, `runs-props-more-${RUN_B}`)
    expect(more.exists()).toBe(true)
    // the line holds 4 (the chosen key + three ad-hoc ASC); the one
    // ad-hoc key past the cap rides the overflow
    expect(more.text()).toBe('+1')
    expect(more.attributes('aria-expanded')).toBe('false')
    await more.trigger('click')
    await flushPromises()
    // S4: the popover rides TorPopover — the panel renders in its layer
    // container at body level
    const pop = document.querySelector(`[data-testid="runs-propop-${RUN_B}"]`)
    expect(pop).toBeTruthy()
    expect(more.attributes('aria-expanded')).toBe('true')
    // the Labels-grid grammar: EVERY property incl. branch, dt/dd pairs
    const dts = [...pop!.querySelectorAll('dt')].map((d) => d.textContent)
    const dds = [...pop!.querySelectorAll('dd')].map((d) => d.textContent)
    expect(dts).toEqual([
      'env.stage',
      'build.order',
      'env.region',
      'executor',
      'priority',
      'branch',
    ])
    expect(dds[0]).toBe('production')
    expect(dds[4]).toBe('high')
    expect(dds[5]).toBe('main')
    // Esc closes through the layer stack (§7.3's one owner); the
    // panel rides its exit fade
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await new Promise((r) => setTimeout(r, 170))
    expect(document.querySelector(`[data-testid="runs-propop-${RUN_B}"]`)).toBeNull()
    w.unmount()
  })

  it('the line stays visible when the group is collapsed (header metadata, not row content)', async () => {
    const w = await mountTab()
    expect(byTid(w, `runs-props-${RUN_B}`).exists()).toBe(true)
    await byTid(w, `runs-toggle-${RUN_B}`).trigger('click')
    await flushPromises()
    expect(byTid(w, `runs-row-res_b1matched000000000000000`).exists()).toBe(false)
    expect(byTid(w, `runs-props-${RUN_B}`).exists()).toBe(true)
    w.unmount()
  })

  it('the Tests grouping n-of-m denominator NEVER shrinks under a filter (the review must)', async () => {
    // case 1 runs in RUN_A (passed) and RUN_B (matched): 1 of 2.
    // Pressing the Match chip hides RUN_A's row - the header must STILL
    // read '1 of 2 runs matched' (the denominator counts the unfiltered
    // loaded rows; only the visible rows below it narrow).
    const w = await mountTab()
    await byTid(w, 'runs-groupby-tests').trigger('click')
    const c1 = byTid(w, 'runs-case-case-1')
    expect(c1.exists()).toBe(true)
    expect(byTid(w, 'runs-count-case-1').attributes('aria-label')).toBe('1 of 2 runs matched')
    expect(c1.text()).toContain('of 2 runs matched')
    await byTid(w, 'runs-chip-match').trigger('click')
    await flushPromises()
    const c1f = byTid(w, 'runs-case-case-1')
    expect(c1f.exists()).toBe(true)
    expect(c1f.text()).toContain('of 2 runs matched')
    w.unmount()
  })

  it("under the Tests grouping each row carries its run's CHOSEN prop chips (the history row grammar)", async () => {
    const w = await mountTab(PAGE, ['prop.env.stage', 'prop.executor'])
    await byTid(w, 'runs-groupby-tests').trigger('click')
    const row = byTid(w, 'runs-row-res_b1matched000000000000000')
    const chips = row.findAll('.r-prop').map((c) => c.text())
    expect(chips).toEqual(['env.stage=production', 'executor=testo watch'])
    // run A's rows carry none (branch only — never duplicated)
    expect(byTid(w, 'runs-row-res_a1passed00000000000000000').findAll('.r-prop')).toHaveLength(0)
    w.unmount()
  })
})
