/**
 * The Test runs tab's in-tab compare grammar (openspec
 * add-defect-view-refactoring, the Opus sweep's M8 next wave):
 *
 *   nesting fix   the run header is a DISCLOSURE BUTTON with the run
 *                 link as its SIBLING, never a link inside a button;
 *                 no interactive element nests anywhere in the tab
 *   filter bar    the compare surfaces' shared CompareFilterBar
 *                 mounted as a consumer: the filter field (case, run,
 *                 branch) + the Failed/Broken/Changed/This branch
 *                 chips as client-side filters over the loaded
 *                 groups, whole-set counts, zero dimensions disabled
 *                 at count 0, an honest empty state with a clear verb
 *   per-row vs    every occurrence row pairs this occurrence (left)
 *                 with the SAME CASE's newest occurrence in the base
 *                 run (right, the run's predecessor in the defect's
 *                 timeline) through CompareEntryView's redirect
 *                 grammar; a pair that cannot be built degrades with
 *                 its reason, never a dead link
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const now = Date.now()

/** the two-run fixture: run B (newest) carries a changed failed row of
 * case-1 and a broken row of case-2; run A (the base) carries TWO
 * case-1 rows (the newest is the vs right side) and no case-2 row */
const RUN_B = 'run_01M6VZA2NM02VB4BP69STV7QT7'
const RUN_A = 'run_01M6VZA2NM02VB4BP69AAAAAAA'

function occ(over: Record<string, unknown>) {
  return {
    resultId: '',
    testrunId: RUN_B,
    caseId: 'case-1',
    caseName: 'test_login_fails',
    runTitle: 'Python demo suite #31',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: false,
    durationMs: 900,
    createdAt: now - 10_000,
    runTotal: null,
    ...over,
  }
}

const PAGE = {
  data: [
    occ({ resultId: 'rid-b1', bodyDiffers: true }),
    occ({
      resultId: 'rid-b2',
      caseId: 'case-2',
      caseName: 'test_checkout_total',
      status: 'broken',
      createdAt: now - 12_000,
    }),
    occ({
      resultId: 'rid-a1',
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      createdAt: now - 300_000,
      runTotal: 412,
    }),
    occ({
      resultId: 'rid-a0',
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      createdAt: now - 400_000,
      runTotal: 412,
    }),
  ],
  links: { next: '' },
}

function mountTab(page: unknown = PAGE) {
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
  return flushPromises().then(() => wrapper)
}

beforeEach(() => {
  vi.clearAllMocks()
})

afterEach(() => {
  document.body.innerHTML = ''
})

const byTid = (w: Awaited<ReturnType<typeof mountTab>>, tid: string) =>
  w.find(`[data-testid="${tid}"]`)

describe('the run header anatomy (the M8 nesting law)', () => {
  it('is a disclosure button with the run link as its SIBLING, never nested', async () => {
    const w = await mountTab()
    const toggle = byTid(w, `runs-toggle-${RUN_B}`)
    expect(toggle.exists()).toBe(true)
    expect(toggle.element.tagName).toBe('BUTTON')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(toggle.attributes('aria-label')).toContain('Hide the tests in run')
    // the disclosure button holds ONLY its chevron: no anchor, no
    // nested control of any kind inside any button of the tab
    for (const b of w.findAll('button')) {
      expect(b.element.querySelector('a, button, input, select, textarea'), 'no interactive nesting').toBeNull()
    }
    // the law covers ANCHORS too (the M8 review must): no anchor nests
    // an interactive element and none sits inside another anchor - the
    // vs verbs are SIBLINGS of the row anchor, never its children
    for (const a of w.findAll('a')) {
      expect(a.element.querySelector('a, button, input, select, textarea'), 'no interactive nesting inside anchors').toBeNull()
      expect((a.element.parentElement as HTMLElement | null)?.closest('a') ?? null, 'no anchor inside an ancestor anchor').toBeNull()
    }
    // the run link is the button's SIBLING (same header row) and still
    // routes to the run report
    const link = w.find(`[data-testid="runs-group-${RUN_B}"] a.r-run`)
    expect(link.exists()).toBe(true)
    expect(toggle.element.parentElement).toBe(link.element.parentElement)
    expect(JSON.parse(link.attributes('data-to')!)).toEqual({
      name: 'testrun-report',
      params: { spaceId: 'general', project: 'p1', testrunId: RUN_B },
    })
    w.unmount()
  })

  it('toggles the group on the button alone, with aria-controls wiring', async () => {
    const w = await mountTab()
    const toggle = byTid(w, `runs-toggle-${RUN_B}`)
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.attributes('aria-label')).toContain('Show the tests in run')
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(false)
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    const rows = w.find(`#runs-group-rows-${RUN_B}`)
    expect(rows.exists()).toBe(true)
    expect(rows.attributes('id')).toBe(toggle.attributes('aria-controls'))
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(true)
    w.unmount()
  })
})

describe('the shared CompareFilterBar (client-side filters over the loaded groups)', () => {
  it('mounts with the four chips carrying whole-set counts', async () => {
    const w = await mountTab()
    expect(byTid(w, 'compare-filter-bar').exists()).toBe(true)
    expect(byTid(w, 'compare-filter-input').exists()).toBe(true)
    expect(byTid(w, 'compare-filter-input').attributes('aria-label')).toBe(
      'Filter rows by test, run or branch',
    )
    expect(byTid(w, 'runs-chip-failed').text()).toContain('Failed')
    expect(byTid(w, 'runs-chip-failed').text()).toContain('3')
    expect(byTid(w, 'runs-chip-broken').text()).toContain('1')
    expect(byTid(w, 'runs-chip-changed').text()).toContain('1')
    expect(byTid(w, 'runs-chip-branch').text()).toContain('This branch')
    expect(byTid(w, 'runs-chip-branch').text()).toContain('4')
    w.unmount()
  })

  it('the chips filter client-side: statuses OR, Changed and This branch AND', async () => {
    const w = await mountTab()
    // Broken alone: the broken row stays, the failed rows and the
    // emptied run A group hide
    await byTid(w, 'runs-chip-broken').trigger('click')
    expect(byTid(w, 'runs-row-rid-b2').exists()).toBe(true)
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(false)
    expect(byTid(w, `runs-group-${RUN_A}`).exists()).toBe(false)
    // counts stay WHOLE-SET under the active filter
    expect(byTid(w, 'runs-chip-failed').text()).toContain('3')
    // Failed ORs the statuses back in
    await byTid(w, 'runs-chip-failed').trigger('click')
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(true)
    expect(byTid(w, 'runs-row-rid-a0').exists()).toBe(true)
    // Changed ANDs: only the body-differs row survives
    await byTid(w, 'runs-chip-changed').trigger('click')
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(true)
    expect(byTid(w, 'runs-row-rid-b2').exists()).toBe(false)
    expect(byTid(w, 'runs-row-rid-a1').exists()).toBe(false)
    w.unmount()
  })

  it('a dimension with no rows in the feed disables its chip at count 0', async () => {
    const noChanged = {
      data: PAGE.data.map((r) => ({ ...r, bodyDiffers: false })),
      links: { next: '' },
    }
    const w = await mountTab(noChanged)
    expect(byTid(w, 'runs-chip-changed').attributes('disabled')).toBeDefined()
    expect(byTid(w, 'runs-chip-changed').text()).toContain('0')
    w.unmount()

    const noBranch = {
      data: PAGE.data.map((r) => ({ ...r, branch: '' })),
      links: { next: '' },
    }
    const w2 = await mountTab(noBranch)
    expect(byTid(w2, 'runs-chip-branch').attributes('disabled')).toBeDefined()
    expect(byTid(w2, 'runs-chip-branch').text()).toContain('0')
    w2.unmount()
  })

  it('the filter field narrows by case, run and branch', async () => {
    const w = await mountTab()
    const input = byTid(w, 'compare-filter-input')
    // case name
    await input.setValue('checkout')
    expect(byTid(w, 'runs-row-rid-b2').exists()).toBe(true)
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(false)
    expect(byTid(w, `runs-group-${RUN_A}`).exists()).toBe(false)
    // the run's RUN- short id (its lowercase form)
    await input.setValue('stv7qt7')
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(true)
    expect(byTid(w, 'runs-row-rid-a1').exists()).toBe(false)
    // branch
    await input.setValue('main')
    expect(w.findAll('[data-testid^="runs-row-"]')).toHaveLength(4)
    w.unmount()
  })

  it('an emptied view reads its honest empty state; Clear filter restores', async () => {
    const w = await mountTab()
    await byTid(w, 'compare-filter-input').setValue('no-such-needle')
    const empty = byTid(w, 'runs-filter-empty')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain('No rows match the current filter.')
    await byTid(w, 'runs-filter-clear').trigger('click')
    expect(byTid(w, 'runs-filter-empty').exists()).toBe(false)
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(true)
    w.unmount()
  })

  it('the pager stays reachable under a filter that empties the view', async () => {
    const w = await mountTab({ ...PAGE, links: { next: 'c1' } })
    await byTid(w, 'compare-filter-input').setValue('no-such-needle')
    expect(byTid(w, 'runs-filter-empty').exists()).toBe(true)
    expect(byTid(w, 'runs-load-more').exists()).toBe(true)
    w.unmount()
  })

  it('the filter state resets on a defect switch', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-chip-broken').trigger('click')
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(false)
    await w.setProps({ subjectId: 'd2' } as never)
    await flushPromises()
    expect(byTid(w, 'runs-row-rid-b1').exists()).toBe(true)
    w.unmount()
  })
})

describe('the per-row compare entries (the picker grammar, base = the previous run)', () => {
  it('pairs this occurrence with the SAME CASE in the base run (its newest)', async () => {
    const w = await mountTab()
    const vs = byTid(w, 'runs-compare-rid-b1')
    expect(vs.exists()).toBe(true)
    expect(vs.element.tagName).toBe('A')
    // M6: the icon button's whole surface is the label (aria + title) —
    // the 'vs' text is gone; the pair itself is unchanged:
    // left = this occurrence (the run being viewed), right = the same
    // case's NEWEST occurrence in the previous run (rid-a1, not rid-a0):
    // the shape CompareEntryView redirects into the run-pairing page
    expect(vs.attributes('aria-label')).toBe('Compare with this occurrence')
    expect(vs.attributes('title')).toBe('Compare with this occurrence')
    expect(JSON.parse(vs.attributes('data-to')!)).toEqual({
      name: 'compare-results',
      params: { spaceId: 'general', project: 'p1' },
      query: { left: 'rid-b1', leftRun: RUN_B, right: 'rid-a1', rightRun: RUN_A },
    })
    // the FIRST cell of the row: before the status icon, fixed 24px
    expect(vs.element.closest('.r-row')!.firstElementChild!.contains(vs.element)).toBe(true)
    w.unmount()
  })

  it('degrades with the reason, never a dead link or a silent gap', async () => {
    const w = await mountTab()
    // case-2 has no occurrence of the defect in the base run: the
    // muted glyph carries the honest reason (never an anchor)
    expect(byTid(w, 'runs-compare-rid-b2').exists()).toBe(false)
    const deadCase = byTid(w, 'runs-compare-dead-rid-b2')
    expect(deadCase.exists()).toBe(true)
    expect(deadCase.element.tagName).toBe('SPAN')
    expect(deadCase.attributes('role')).toBe('img')
    expect(deadCase.attributes('title')).toContain('no occurrence of this defect in RUN-AAAAAAA')
    expect(deadCase.attributes('aria-label')).toContain('no occurrence of this defect in RUN-AAAAAAA')
    // the oldest run has no base run at all — its compare-capable rows
    // ARE the baseline: the Base glyph (M6), still never a link
    const baseA1 = byTid(w, 'runs-compare-base-rid-a1')
    expect(baseA1.exists()).toBe(true)
    expect(baseA1.element.tagName).toBe('SPAN')
    expect(baseA1.attributes('title')).toContain('Comparison base')
    expect(byTid(w, 'runs-compare-base-rid-a0').exists()).toBe(true)
    expect(byTid(w, 'runs-compare-dead-rid-a1').exists()).toBe(false)
    w.unmount()
  })

  it('a filtered-out base row still pairs (filters decide visibility, never the grammar)', async () => {
    const w = await mountTab()
    // Broken hides every case-1 row; rid-b1 is hidden too, so assert on
    // a filter that keeps rid-b1 but hides the BASE rows: the Changed
    // chip keeps only rid-b1 (the base rows never differ)
    await byTid(w, 'runs-chip-changed').trigger('click')
    const vs = byTid(w, 'runs-compare-rid-b1')
    expect(vs.exists()).toBe(true)
    expect(JSON.parse(vs.attributes('data-to')!).query.right).toBe('rid-a1')
    w.unmount()
  })
})
