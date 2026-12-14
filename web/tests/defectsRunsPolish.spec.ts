/**
 * The runs-surface SHOULD items (openspec fix-ui-polish, half B — the
 * opus review's list, owner approved): the summary line with its
 * 'loaded so far' state, the Expand all / Collapse all quiet verbs,
 * the accent 'attached' mark, the dead-vs AA fix, the branch chip as
 * the first chip under By test name, and the roving keyboard tree
 * (↑/↓ walk the stops, →/← expand/collapse, Enter opens).
 *
 * The status-word drop and the res_-id move into the expanded panel
 * ride defectsRunsTabMatch.spec.ts (the row anatomy contracts); the
 * type-floor ledger for the new classes rides defectsFloorsFx.spec.ts.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

/** THE MOUNT INSTALLS A ROUTER (fix-web-red-set design 3, error 7):
 *  RunsSurface renders TracebackView, whose setup calls useOverlayRoute
 *  and reads route.query at once; useRoute() is undefined under a mount
 *  with no router. A memory router with one catch-all route is the
 *  product's truth (the app always installs a router); the product is
 *  untouched. The RouterLink stub stays the test's own (its data-to). */
function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', name: 'test', component: { template: '<i />' } }],
  })
}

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
    runProperties: { env: 'prod' },
    ...over,
  }
}

const RID_B1 = 'res_b1matched000000000000000'
const RID_A1 = 'res_a1passed00000000000000000'

/** two runs, three cases; run A's row carries NO branch (the chip's
 *  honest absence) */
const PAGE = {
  data: [
    runsRow({ resultId: RID_B1, runProperties: { env: 'prod', branch: 'main' } }),
    runsRow({
      resultId: 'res_b2ran0000000000000000000',
      caseId: 'case-2',
      caseName: 'test_checkout_total',
      caseFullName: 'tests.CheckoutTests.test_checkout_total',
      matchState: 'ran',
      messageFirstLine: 'timeout waiting for the card form',
    }),
    runsRow({
      resultId: RID_A1,
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      status: 'passed',
      matchState: 'passed',
      messageFirstLine: '',
      branch: '',
      createdAt: now - 300_000,
    }),
  ],
  links: { next: '' },
}

function mountTab(page: unknown = PAGE, extraProps: Record<string, unknown> = {}) {
  apiMock.mockReset()
  apiMock.mockImplementation(() => Promise.resolve(page))
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RunsSurface, {
    props: { project: 'p1', subjectKind: 'defect', subjectId: 'd1', ...extraProps },
    global: {
      plugins: [pinia, testRouter()],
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

// ── item 5: the summary line + 'loaded so far' ──────────────────────────────

describe('the loaded summary (item 5)', () => {
  it('reads the honest universe line: N test runs · N tests', async () => {
    const w = await mountTab()
    expect(byTid(w, 'runs-summary').text()).toBe('2 test runs · 2 tests')
    w.unmount()
  })

  it('a paginated feed states it is only what loaded so far', async () => {
    const w = await mountTab({
      data: PAGE.data,
      links: { next: '/api/v1/projects/p1/defects/d1/occurrences?cursor=more' },
    })
    expect(byTid(w, 'runs-summary').text()).toBe('2 test runs · 2 tests loaded so far')
    w.unmount()
  })
})

// ── item 6: Expand all / Collapse all ───────────────────────────────────────

describe('the Expand all / Collapse all quiet verbs (item 6)', () => {
  it('both render quiet and honest: disabled exactly when there is nothing left to do', async () => {
    const w = await mountTab()
    const expand = byTid(w, 'runs-expand-all')
    const collapse = byTid(w, 'runs-collapse-all')
    expect(expand.text()).toBe('Expand all')
    expect(collapse.text()).toBe('Collapse all')
    // both groups seeded expanded: nothing to expand, plenty to collapse
    expect(expand.attributes('disabled')).toBeDefined()
    expect(collapse.attributes('disabled')).toBeUndefined()
    w.unmount()
  })

  it('Collapse all closes every group; Expand all reopens every group (both groupings)', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-collapse-all').trigger('click')
    await flushPromises()
    expect(byTid(w, `runs-toggle-${RUN_B}`).attributes('aria-expanded')).toBe('false')
    expect(byTid(w, `runs-toggle-${RUN_A}`).attributes('aria-expanded')).toBe('false')
    await byTid(w, 'runs-expand-all').trigger('click')
    await flushPromises()
    expect(byTid(w, `runs-toggle-${RUN_B}`).attributes('aria-expanded')).toBe('true')
    expect(byTid(w, `runs-toggle-${RUN_A}`).attributes('aria-expanded')).toBe('true')
    // the verbs ride the regrouped view too (case groups under By test name)
    await byTid(w, 'runs-groupby-tests').trigger('click')
    await byTid(w, 'runs-collapse-all').trigger('click')
    await flushPromises()
    expect(byTid(w, 'runs-case-toggle-case-1').attributes('aria-expanded')).toBe('false')
    await byTid(w, 'runs-expand-all').trigger('click')
    await flushPromises()
    expect(byTid(w, 'runs-case-toggle-case-1').attributes('aria-expanded')).toBe('true')
    w.unmount()
  })
})

// ── item 3: the accent 'attached' mark ──────────────────────────────────────

const ROW_SRC = readFileSync(
  join(import.meta.dirname, '..', 'src', 'components', 'defects', 'runs', 'RunsRow.vue'),
  'utf8',
)
/** fix-compare-unified M6: the compare affordance (and its unavailable
 * variant's muted-no-opacity law) moved into the shared CompareButton */
const CMP_SRC = readFileSync(
  join(import.meta.dirname, '..', 'src', 'components', 'report', 'compare', 'CompareButton.vue'),
  'utf8',
)

function cssBlock(sel: string): string {
  const i = ROW_SRC.indexOf(sel)
  expect(i, `${sel} not found`).toBeGreaterThan(-1)
  return ROW_SRC.slice(i, ROW_SRC.indexOf('}', i))
}

describe("the transient 'attached' mark (item 3)", () => {
  it('the just-attached row wears the ACCENT class, never the amber diff mark', async () => {
    const w = await mountTab(PAGE, { attachedResultId: RID_B1 })
    const mark = byTid(w, 'runs-row-attached')
    expect(mark.exists()).toBe(true)
    expect(mark.text()).toBe('attached')
    expect(mark.classes()).toContain('r-attached')
    expect(mark.classes()).not.toContain('r-changed')
    // exactly the attached row carries it
    expect(w.findAll('[data-testid="runs-row-attached"]')).toHaveLength(1)
    w.unmount()
  })

  it("'attached' and 'changed' are different marks: accent vs the amber diff token set", () => {
    const attached = cssBlock('.r-attached {')
    expect(attached).toContain('var(--color-accent-bg-subtle)')
    expect(attached).toContain('var(--color-accent-border)')
    expect(attached).not.toContain('--tor-diff')
    const changed = cssBlock('.r-changed {')
    expect(changed).toContain('--tor-diff')
    expect(changed).not.toContain('color-accent')
  })
})

// ── item 7: the dead vs keeps AA ────────────────────────────────────────────

describe('the unavailable compare glyph (item 7, now the shared CompareButton)', () => {
  it('muted with NO opacity: the AA-passing token alone says unavailable', () => {
    const i = CMP_SRC.indexOf('.cmp-off {')
    expect(i, '.cmp-off not found').toBeGreaterThan(-1)
    const off = CMP_SRC.slice(i, CMP_SRC.indexOf('}', i))
    expect(off).toContain('var(--color-text-muted)')
    expect(off).not.toContain('opacity')
  })

  it('the unavailable glyph still renders with its honest reason (never a silent gap)', async () => {
    const w = await mountTab()
    expect(byTid(w, 'runs-compare-dead-res_b2ran0000000000000000000').exists()).toBe(true)
    w.unmount()
  })
})

// ── item 4: the branch chip leads the chips under By test name ─────────────

describe('the branch chip under By test name (item 4)', () => {
  it('rides FIRST among the run chips, before the property chips', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-groupby-tests').trigger('click')
    await flushPromises()
    const row = byTid(w, `runs-row-${RID_B1}`)
    const branch = row.find('.r-branch')
    expect(branch.exists()).toBe(true)
    expect(branch.text()).toBe('main')
    expect(branch.attributes('title')).toBe('branch main')
    // DOM order: the branch chip precedes every prop chip
    const firstProp = row.find('.r-prop')
    if (firstProp.exists()) {
      expect(branch.element.compareDocumentPosition(firstProp.element)).toBe(
        Node.DOCUMENT_POSITION_FOLLOWING,
      )
    }
    // a row without a branch carries no chip (honest absence)
    expect(byTid(w, `runs-row-${RID_A1}`).find('.r-branch').exists()).toBe(false)
    w.unmount()
  })
})

// ── item 8: the roving keyboard tree ────────────────────────────────────────

describe('the roving keyboard tree (item 8)', () => {
  it('the list is a tree: bands at level 1, rows at level 2, ONE tab stop', async () => {
    const w = await mountTab()
    const tree = byTid(w, 'runs-tree')
    expect(tree.exists()).toBe(true)
    expect(tree.attributes('role')).toBe('tree')
    expect(tree.attributes('aria-label')).toBe('Test runs of this defect')
    const stops = w.findAll('[data-tree-key]')
    expect(stops.length).toBe(5) // 2 bands + 3 rows
    const tabStops = stops.filter((s) => s.attributes('tabindex') === '0')
    expect(tabStops).toHaveLength(1)
    expect(tabStops[0]!.attributes('data-tree-key')).toBe(RUN_B)
    const bands = stops.filter((s) => s.attributes('aria-level') === '1')
    const rows = stops.filter((s) => s.attributes('aria-level') === '2')
    expect(bands).toHaveLength(2)
    expect(rows).toHaveLength(3)
    expect(bands[0]!.attributes('role')).toBe('treeitem')
    expect(rows[0]!.attributes('role')).toBe('treeitem')
    // the strip's own controls ride the band/row stop, never their own
    expect(w.find(`[data-testid="runs-toggle-${RUN_B}"]`).attributes('tabindex')).toBe('-1')
    expect(w.find(`[data-testid="runs-expand-${RID_B1}"]`).attributes('tabindex')).toBe('-1')
    w.unmount()
  })

  it('↓ walks into the rows; ← returns to the band; Home/End land on the ends', async () => {
    const w = await mountTab()
    const band = w.find(`[data-tree-key="${RUN_B}"]`)
    await band.trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(document.activeElement?.getAttribute('data-tree-key')).toBe(RID_B1)
    await w.find(`[data-tree-key="${RID_B1}"]`).trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(document.activeElement?.getAttribute('data-tree-key')).toBe(RUN_B)
    await band.trigger('keydown', { key: 'End' })
    await flushPromises()
    expect(document.activeElement?.getAttribute('data-tree-key')).toBe(RID_A1)
    await band.trigger('keydown', { key: 'Home' })
    await flushPromises()
    expect(document.activeElement?.getAttribute('data-tree-key')).toBe(RUN_B)
    w.unmount()
  })

  it('→ expands a collapsed group and walks into its rows; → on a row opens its disclosure', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-collapse-all').trigger('click')
    await flushPromises()
    const band = w.find(`[data-tree-key="${RUN_B}"]`)
    await band.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(byTid(w, `runs-toggle-${RUN_B}`).attributes('aria-expanded')).toBe('true')
    // → on the expanded band walks into its first row
    await band.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(document.activeElement?.getAttribute('data-tree-key')).toBe(RID_B1)
    // → on the row opens the row's own disclosure (a failure row has one)
    await w.find(`[data-tree-key="${RID_B1}"]`).trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(byTid(w, `runs-expand-${RID_B1}`).attributes('aria-expanded')).toBe('true')
    // ← on the expanded row closes it
    await w.find(`[data-tree-key="${RID_B1}"]`).trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(byTid(w, `runs-expand-${RID_B1}`).attributes('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('Enter OPENS: a group toggles its band, a row follows its result link', async () => {
    const w = await mountTab()
    // a group band toggles
    const band = w.find(`[data-tree-key="${RUN_A}"]`)
    await band.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(byTid(w, `runs-toggle-${RUN_A}`).attributes('aria-expanded')).toBe('false')
    // a row opens its result in the run report: the anchor is clicked
    const clicks: string[] = []
    const rec = (e: Event) => {
      const a = (e.target as HTMLElement).closest('a')
      if (a) clicks.push(a.className)
    }
    document.addEventListener('click', rec)
    await w.find(`[data-tree-key="${RID_B1}"]`).trigger('keydown', { key: 'Enter' })
    document.removeEventListener('click', rec)
    // the anchor carries the focus ring class beside its own (L14:
    //  `class="r-main tor-ring-inset"`, RunsRow.vue): read the class LIST
    expect(clicks.some((c) => c.split(/\s+/).includes('r-main'))).toBe(true)
    w.unmount()
  })
})
