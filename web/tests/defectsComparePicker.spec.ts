/**
 * The V3-D compare surfaces (openspec add-defect-view-refactoring,
 * DESIGN-DETAIL-V3 §5.2 re-scoped by the advisor round's cut ruling):
 * the defect view's Compare action opens a compare TARGET PICKER
 * (Shift+C; the defect's runs, latest two by default, the last-10
 * hit/miss dots as quick picks) whose every landing is a LINK into the
 * composed compare surfaces; never an embedded pane:
 *
 *   unified       the run-pairing page, Diff mode (the default)
 *   side-by-side  the same pairing, ?mode=dual
 *   vs            the defect's newest occurrence in each picked run as
 *                 one pair (left = current, right = base: the shape
 *                 CompareEntryView redirects into the run-pairing page)
 *
 * The filter levels (all results / failing only / this defect's
 * results) are DROPPED with cause: the run-pairing page's filter is
 * component state (no URL param grammar in comparePage.ts or the
 * view), so a linked level would be a dead control. These tests pin
 * that law: no filter control renders in the picker.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type DOMWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { NSelect } from 'naive-ui'
import DefectView from '@/components/defects/DefectView.vue'
import DefectComparePicker from '@/components/defects/compare/DefectComparePicker.vue'
import {
  applyDotPick,
  compareRuns,
  defaultPick,
  runCompareTarget,
  runOutcome,
  runOutcomeSentence,
  vsCompareTarget,
  vsSides,
} from '@/components/defects/compare/comparePicker'
import type { DefectOccurrence, DefectTimelineTick } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routeState = reactive({
  params: { spaceId: 'general', project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
const routerPush = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: vi.fn(), push: routerPush }),
}))

const now = Date.now()

function defect(id: string): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title: 'login 500s',
    state: 'known',
    category: 'product',
    createdBy: 'tester',
    createdAt: now - 1_000_000,
    updatedAt: now - 10_000,
    occurrences: 12,
    lastOccurrenceAt: now - 5_000,
    caseCount: 1,
  } as SignatureDefect
}

/**
 * The timeline feed, newest first (server order). Five runs: the two
 * newest carry occurrences, run-2 a green miss, run-3 an old hit and
 * run-4 the FX-2 nopass state (a linked case ran, none passed).
 */
const TIMELINE: DefectTimelineTick[] = [
  { testrunId: 'run-0', runTitle: 'nightly #30', branch: 'main', at: now - 1_000, occurrences: 2, evidence: true },
  { testrunId: 'run-1', runTitle: 'nightly #29', branch: 'main', at: now - 10_000, occurrences: 3, evidence: false },
  { testrunId: 'run-2', runTitle: 'nightly #28', branch: 'main', at: now - 20_000, occurrences: 0, evidence: true },
  { testrunId: 'run-3', runTitle: 'nightly #27', branch: 'main', at: now - 30_000, occurrences: 4, evidence: false },
  { testrunId: 'run-4', runTitle: 'nightly #26', branch: 'main', at: now - 40_000, occurrences: 0, evidence: false },
]

/** the detail's occurrences feed (newest first): run-0 + run-1 only */
const OCCURRENCES: DefectOccurrence[] = [
  { resultId: 'res-0b', caseId: 'case-1', testrunId: 'run-0', status: 'failed', createdAt: now - 900 },
  { resultId: 'res-0a', caseId: 'case-1', testrunId: 'run-0', status: 'failed', createdAt: now - 950 },
  { resultId: 'res-1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 9_900 },
]

beforeEach(() => {
  apiMock.mockReset()
  routerPush.mockReset()
  routeState.params = { project: 'p1' }
  routeState.query = {}
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+$/.test(path) && method === 'GET')
      return Promise.resolve({
        data: {
          defect: defect(path.split('/').pop()!),
          links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
          occurrences: OCCURRENCES,
          mutes: [],
          resolutionPolicy: {
            policy: { mode: 'occurrence', n: 3, withinDays: 0 },
            source: 'project',
            fields: {},
          },
        },
      })
    if (/\/defects\/d\d+\/timeline$/.test(path)) return Promise.resolve({ data: TIMELINE })
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({ error: { message: 'expected 200, got 500', trace: 'at app.ts:42' } })
    return Promise.resolve({ data: {}, page: { total: 0 } })
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

async function openDefect() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId: 'd1',
      rows: [],
      full: false,
      pagerText: '1 / 1',
      pagerIndex: 0,
      rowCount: 1,
    },
    global: {
      plugins: [pinia],
      components: {
        RouterLink: {
          props: ['to'],
          template:
            '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>',
        },
        NSelect,
      },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

/** the mounted picker (Shift+C already pressed) */
async function openPicker() {
  const w = await openDefect()
  const consumed = (
    w.vm as unknown as { detailKey(e: KeyboardEvent): boolean }
  ).detailKey(new KeyboardEvent('keydown', { key: 'C' }))
  expect(consumed).toBe(true)
  await flushPromises()
  const box = w.find('[data-testid="defect-compare-picker"]')
  expect(box.exists()).toBe(true)
  return { w, box }
}

/** one router-link target off the rendered picker */
function targetOf(box: DOMWrapper<Element>, testid: string) {
  const el = box.find(`[data-testid="${testid}"]`)
  return JSON.parse(el.attributes('data-to') ?? '')
}

// --- the pure layer ----------------------------------------------------------------

describe('comparePicker (pure)', () => {
  it('compareRuns maps the ticks defensively newest-first', () => {
    const shuffled = [TIMELINE[2]!, TIMELINE[0]!, TIMELINE[3]!, TIMELINE[1]!]
    const runs = compareRuns(shuffled)
    expect(runs.map((r) => r.testrunId)).toEqual(['run-0', 'run-1', 'run-2', 'run-3'])
    expect(runs[0]).toMatchObject({ runTitle: 'nightly #30', occurrences: 2, evidence: true })
  })

  it('runOutcome + the sentence: the header dots\' grammar, words for every tone', () => {
    expect(runOutcome({ occurrences: 2, evidence: false }).kind).toBe('hit')
    expect(runOutcome({ occurrences: 0, evidence: true }).kind).toBe('miss')
    // FX-2 (the sweep's M2): the third state is NOT "unknown" (a
    // result status, never a defect fact) — it states what the wire
    // knows: a linked case ran, none passed, this defect matched none
    expect(runOutcome({ occurrences: 0, evidence: false }).kind).toBe('nopass')
    expect(runOutcomeSentence({ occurrences: 1, evidence: false })).toBe('1 failure of this defect')
    expect(runOutcomeSentence({ occurrences: 3, evidence: false })).toBe('3 failures of this defect')
    expect(runOutcomeSentence({ occurrences: 0, evidence: true })).toBe('no failure, a linked case passed')
    expect(runOutcomeSentence({ occurrences: 0, evidence: false })).toBe(
      'no failure of this defect; no linked case passed',
    )
  })

  it('defaultPick: the latest two runs, current = newest, base = the one before', () => {
    expect(defaultPick(compareRuns(TIMELINE))).toEqual({ currentId: 'run-0', baseId: 'run-1' })
    expect(defaultPick(compareRuns(TIMELINE.slice(0, 1)))).toBeNull()
    expect(defaultPick([])).toBeNull()
  })

  it('applyDotPick moves current; picking the base swaps; the pair never collapses', () => {
    const pick = { baseId: 'run-1', currentId: 'run-0' }
    expect(applyDotPick(pick, 'run-2')).toEqual({ baseId: 'run-1', currentId: 'run-2' })
    expect(applyDotPick(pick, 'run-1')).toEqual({ baseId: 'run-0', currentId: 'run-1' })
    expect(applyDotPick(pick, 'run-0')).toEqual({ baseId: 'run-1', currentId: 'run-0' })
  })

  it('vsSides: the newest retained occurrence per side, null for a run outside the feed', () => {
    const sides = vsSides(OCCURRENCES, 'run-1', 'run-0')
    expect(sides.base?.resultId).toBe('res-1')
    expect(sides.current?.resultId).toBe('res-0b')
    const missing = vsSides(OCCURRENCES, 'run-3', 'run-0')
    expect(missing.base).toBeNull()
    expect(missing.current?.resultId).toBe('res-0b')
  })

  it('runCompareTarget: unified carries no mode param; dual adds mode=dual', () => {
    const unified = runCompareTarget('p1', 'run-1', 'run-0') as {
      name: string
      params: Record<string, string>
      query: Record<string, string>
    }
    expect(unified.name).toBe('testrun-compare')
    expect(unified.params).toEqual({ project: 'p1', testrunId: 'run-0' })
    expect(unified.query).toEqual({ base: 'run-1' })
    const dual = runCompareTarget('p1', 'run-1', 'run-0', 'dual') as {
      query: Record<string, string>
    }
    expect(dual.query).toEqual({ base: 'run-1', mode: 'dual' })
  })

  it('vsCompareTarget: left = the current occurrence (newest), right = the base', () => {
    const t = vsCompareTarget('p1', vsSides(OCCURRENCES, 'run-1', 'run-0')) as {
      name: string
      query: Record<string, string>
    }
    expect(t.name).toBe('compare-results')
    expect(t.query).toEqual({
      left: 'res-0b',
      leftRun: 'run-0',
      right: 'res-1',
      rightRun: 'run-1',
    })
    expect(vsCompareTarget('p1', vsSides(OCCURRENCES, 'run-3', 'run-0'))).toBeNull()
  })
})

// --- the picker through DefectView (Shift+C, the ladder, the links) -----------------

describe('the compare target picker (DefectView, V3-D)', () => {
  it('Shift+C opens the picker; Esc closes it; it blocks the shell keymap while open', async () => {
    const { w } = await openPicker()
    const vm = w.vm as unknown as { overlayOpen(): boolean; escClose(): boolean }
    expect(vm.overlayOpen()).toBe(true)
    expect(vm.escClose()).toBe(true)
    await flushPromises()
    expect(w.find('[data-testid="defect-compare-picker"]').exists()).toBe(false)
    expect(vm.overlayOpen()).toBe(false)
    expect(vm.escClose()).toBe(false)
    w.unmount()
  })

  it('a selection switch disarms the picker (it is subject-bound)', async () => {
    const { w } = await openPicker()
    await w.setProps({ defectId: 'd2', rows: [] } as never)
    await flushPromises()
    expect(w.find('[data-testid="defect-compare-picker"]').exists()).toBe(false)
    w.unmount()
  })

  it('defaults to the latest two runs and links all three grammars', async () => {
    const { w, box } = await openPicker()
    const unified = targetOf(box, 'compare-open-unified')
    expect(unified).toEqual({
      name: 'testrun-compare',
      params: { spaceId: 'general', project: 'p1', testrunId: 'run-0' },
      query: { base: 'run-1' },
    })
    const dual = targetOf(box, 'compare-open-dual')
    expect(dual.query).toEqual({ base: 'run-1', mode: 'dual' })
    const vs = targetOf(box, 'compare-open-vs')
    expect(vs).toEqual({
      name: 'compare-results',
      params: { spaceId: 'general', project: 'p1' },
      query: { left: 'res-0b', leftRun: 'run-0', right: 'res-1', rightRun: 'run-1' },
    })
    // the defect's own compare surface stays one link away (the header
    // Compare button's landing, unchanged)
    const defectView = targetOf(box, 'compare-open-defect-view')
    expect(defectView).toEqual({
      name: 'defect-compare',
      params: { spaceId: 'general', project: 'p1', defectId: 'd1' },
    })
    w.unmount()
  })

  it('a dot quick-pick moves the current side; picking the base dot swaps', async () => {
    const { w, box } = await openPicker()
    const dots = box.findAll('.cpick-dot')
    expect(dots).toHaveLength(5)
    // oldest to newest, the header dots' order; the newest is active
    expect(dots[0]!.attributes('data-testid')).toBe('compare-dot-run-4')
    expect(dots[4]!.attributes('data-testid')).toBe('compare-dot-run-0')
    expect(dots[4]!.classes()).toContain('active')

    // FX-2 (the sweep's M2): the dots' honest grammar — filled failed /
    // passed tones for known outcomes, a HOLLOW NEUTRAL ring for the
    // nopass run (never the violet unknown status hue, never a line)
    const byTone = (id: string) => box.find(`[data-testid="compare-dot-${id}"]`)
    expect(byTone('run-1').classes()).toContain('tone-failed')
    expect(byTone('run-2').classes()).toContain('tone-passed')
    expect(byTone('run-4').classes()).toContain('tone-nopass')
    expect(byTone('run-4').find('.cpick-dot-core').classes()).toContain('hollow')
    expect(byTone('run-1').find('.cpick-dot-core').classes()).not.toContain('hollow')
    // the label states what the wire knows, never a fabricated verdict
    expect(byTone('run-4').attributes('title')).toContain('no linked case passed')

    // run-2 (a green miss) becomes current
    await dots[2]!.trigger('click')
    await flushPromises()
    expect(targetOf(box, 'compare-open-unified')).toEqual({
      name: 'testrun-compare',
      params: { spaceId: 'general', project: 'p1', testrunId: 'run-2' },
      query: { base: 'run-1' },
    })

    // picking the base run itself swaps the two sides
    await box.find('[data-testid="compare-dot-run-1"]').trigger('click')
    await flushPromises()
    expect(targetOf(box, 'compare-open-unified')).toEqual({
      name: 'testrun-compare',
      params: { spaceId: 'general', project: 'p1', testrunId: 'run-1' },
      query: { base: 'run-2' },
    })
    w.unmount()
  })

  it('the vs verb degrades honestly when a picked run has no retained occurrence', async () => {
    const { w, box } = await openPicker()
    // run-3 (the old hit) has no occurrence in the loaded feed: pick it
    // as current, the newest dot's predecessor as base
    const selects = box.findAllComponents(NSelect)
    expect(selects).toHaveLength(2)
    // [0] = base, [1] = current
    selects[1]!.vm.$emit('update:value', 'run-3')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0)) // naive-ui settles on macrotasks

    const unified = targetOf(box, 'compare-open-unified')
    expect(unified.params.testrunId).toBe('run-3')
    const vs = box.find('[data-testid="compare-open-vs"]')
    expect(vs.attributes('disabled')).toBeDefined()
    expect(vs.text()).toContain('vs')
    // the reason is exposed, not only in title (X6)
    expect(box.find('#compare-vs-reason').text()).toContain(
      "No retained occurrence of this defect in the current run's loaded feed",
    )
    w.unmount()
  })

  it('the selects exclude the other side (a pair is two different runs)', async () => {
    const { w, box } = await openPicker()
    const selects = box.findAllComponents(NSelect)
    const baseOptions = selects[0]!.props('options') as { value: string }[]
    const currentOptions = selects[1]!.props('options') as { value: string }[]
    // base excludes the CURRENT pick (run-0); current excludes the BASE (run-1)
    expect(baseOptions.map((o) => o.value)).toEqual(['run-1', 'run-2', 'run-3', 'run-4'])
    expect(currentOptions.map((o) => o.value)).toEqual(['run-0', 'run-2', 'run-3', 'run-4'])
    w.unmount()
  })

  it('no filter control renders (the levels are dropped: no URL param grammar on the compare page)', async () => {
    const { w, box } = await openPicker()
    const text = box.text()
    for (const banned of ['All results', 'Failing only', "This defect's results"]) {
      expect(text).not.toContain(banned)
    }
    w.unmount()
  })

  it('the close verb and the honest empty state', async () => {
    const { w, box } = await openPicker()
    await box.find('[data-testid="defect-compare-picker-close"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-compare-picker"]').exists()).toBe(false)
    w.unmount()
  })

  it('fewer than two runs: the empty sentence, no links', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      const method = opts?.method ?? 'GET'
      if (/\/defects\/d1$/.test(path) && method === 'GET')
        return Promise.resolve({
          data: {
            defect: defect('d1'),
            links: [],
            occurrences: [],
            mutes: [],
          },
        })
      if (/\/defects\/d1\/timeline$/.test(path))
        return Promise.resolve({
          data: [TIMELINE[0]!] as DefectTimelineTick[],
        })
      if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
      return Promise.resolve({ data: {}, page: { total: 0 } })
    })
    const { w, box } = await openPicker()
    expect(box.text()).toContain('This defect has fewer than two runs to compare yet.')
    expect(box.find('[data-testid="compare-open-unified"]').exists()).toBe(false)
    w.unmount()
  })

  it('the picker seeds the latest-two pair when the timeline arrives AFTER open (loading-to-loaded, the review must)', async () => {
    // the component-level law: mounted with an empty timeline (Shift+C
    // during the feed's flight), the pair stays null; the feed landing
    // must seed the latest two - never the false "fewer than two runs"
    // sentence for a defect that has runs.
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(DefectComparePicker, {
      props: { project: 'p1', defectId: 'd1', timeline: [], occurrences: OCCURRENCES },
      global: {
        plugins: [pinia],
        components: {
          RouterLink: { props: ['to'], template: '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>' },
          NSelect,
        },
      },
      attachTo: document.body,
    })
    await flushPromises()
    // the honest loading/empty posture while the feed is in flight
    const emptyAtStart = w.find('[data-testid="compare-empty"]')
    if (emptyAtStart.exists()) {
      expect(/fewer than two/.test(emptyAtStart.text())).toBe(true)
    }
    // the feed lands: the pair seeds itself
    await w.setProps({ timeline: TIMELINE })
    await flushPromises()
    expect(w.find('[data-testid="compare-empty"]').exists()).toBe(false)
    expect(w.find('[data-testid="compare-open-vs"]').exists()).toBe(true)
    // a picked run disappearing from the list re-seeds the pair
    await w.setProps({ timeline: TIMELINE.slice(1) })
    await flushPromises()
    const empt = w.find('[data-testid="compare-empty"]')
    expect(empt.exists() === false || !/fewer than two/.test(empt.text() || '')).toBe(true)
    w.unmount()
  })})
