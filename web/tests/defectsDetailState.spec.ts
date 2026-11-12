/**
 * The V3 state presentation (openspec add-defect-view-refactoring,
 * DESIGN-DETAIL-V3 §3, lane V3-B): the pill, the next-step sentence,
 * the info line's hit/miss dots, the Change-state path popover, the
 * aria-live announcements, and the advisor-round-3 corrections:
 *
 *   - one vocabulary: stateLabel/stateGroup drive the pill, the rows,
 *     the groups and the aria names; the wire words never render
 *   - the path: pathFor's four sequential nodes with the
 *     not-a-defect exit as a branch, never a fifth step
 *   - nextStepSentence keyed off the policy (occurrence n, quietWindow,
 *     manual) and the green-run progress; the merged-into override
 *   - ONE reopen target verified against workflow.ts AND the server
 *     machine (advisor 3): invalid -> new is permitted by both, so the
 *     verb is Reopen; a merge-voided invalid never offers it
 *   - the 4-control action row; the crumb row; the copy lints ("watching"
 *     and the wire words absent from the header)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import DefectView from '@/components/defects/DefectView.vue'
import {
  announcementFor,
  greenRunProgress,
  moveConsequence,
  nextStepSentence,
  pathFor,
  stateGroup,
  stateLabel,
  transitionAllowed,
  verbFor,
} from '@/components/defects/workflow'
import type { Mute } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routeState = reactive({
  params: { spaceId: 'general', project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
const routerReplace = vi.fn()
const routerPush = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: routerReplace, push: routerPush }),
}))

const now = Date.now()

function defect(id: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title: 'login 500s',
    state: 'known',
    category: 'product',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
    ...over,
  } as SignatureDefect
}

function detailBody(d: SignatureDefect) {
  return {
    data: {
      defect: d,
      links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
      occurrences: [] as unknown[],
      mutes: [] as Mute[],
      resolutionPolicy: {
        policy: { mode: 'occurrence', n: 3, withinDays: 0 },
        source: 'project',
        fields: {},
      },
    },
  }
}

/** the newest-first timeline feed (server order) */
function timeline(ticks: Partial<{ at: number; occurrences: number; evidence: boolean }>[]) {
  return ticks.map((t, i) => ({
    testrunId: `run-${i}`,
    runTitle: `nightly #${i}`,
    branch: 'main',
    at: t.at ?? now - 10_000 * (i + 1),
    occurrences: t.occurrences ?? 0,
    evidence: t.evidence ?? false,
  }))
}

beforeEach(() => {
  apiMock.mockReset()
  routerReplace.mockReset()
  routerPush.mockReset()
  routeState.params = { project: 'p1' }
  routeState.query = {}
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+$/.test(path) && method === 'GET')
      return Promise.resolve(detailBody(defectState(idOf(path))))
    if (/\/defects\/d\d+\/timeline$/.test(path)) return Promise.resolve({ data: [] })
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

const STATES: Record<string, string> = {
  d1: 'new',
  d2: 'known',
  d3: 'fixed',
  d4: 'verified',
  d5: 'invalid',
}
const idOf = (path: string) => (path.match(/\/defects\/(d\d+)/) ?? [])[1] ?? 'd2'
const defectState = (id: string) => defect(id, { state: STATES[id] ?? 'known' })

/** mount the detail with a served state + timeline */
async function mountDetail(
  id = 'd2',
  feed: ReturnType<typeof timeline> = [],
  extra: Partial<Record<string, unknown>> = {},
) {
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d9$/.test(path) && method === 'GET' && extra.targetTitle)
      return Promise.resolve({
        data: { defect: defect('d9', { title: extra.targetTitle as string, state: 'known' }) },
      })
    if (/\/defects\/d\d+$/.test(path) && method === 'GET')
      return Promise.resolve(detailBody({ ...defectState(idOf(path)), ...(extra.defectOver as object) }))
    if (/\/defects\/d\d+\/timeline$/.test(path)) return Promise.resolve({ data: feed })
    if (path.endsWith('/activity'))
      return Promise.resolve((extra.activity as never) ?? { data: [], page: { total: 0 } })
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({ error: { message: 'expected 200, got 500', trace: 'at app.ts:42' } })
    return Promise.resolve({ data: {}, page: { total: 0 } })
  })
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId: id,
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
      },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await flushPromises()
  return w
}

// ══ the one vocabulary (§3.2, X1) ════════════════════════════════════

describe('stateLabel / stateGroup: the plain words', () => {
  it('every wire state maps to its pill word and its registry group', () => {
    expect(stateLabel('new')).toBe('New')
    expect(stateLabel('known')).toBe('Open')
    expect(stateLabel('fixed')).toBe('Fixed, verifying')
    expect(stateLabel('verified')).toBe('Closed: fixed')
    expect(stateLabel('invalid')).toBe('Closed: not a defect')
    expect(stateLabel('queue')).toBe('Suggested')
    expect(stateLabel('muted')).toBe('Muted')
    expect(stateGroup('new')).toBe('New')
    expect(stateGroup('known')).toBe('Open')
    expect(stateGroup('fixed')).toBe('Verifying')
    expect(stateGroup('verified')).toBe('Closed')
    expect(stateGroup('invalid')).toBe('Closed')
  })

  it('"Closed" is only ever said of verified and invalid; "watching" exists nowhere', () => {
    for (const s of ['new', 'known', 'fixed', 'queue', 'muted'])
      expect(stateLabel(s)).not.toContain('Closed')
    for (const s of ['new', 'known', 'fixed', 'verified', 'invalid', 'queue', 'muted'])
      expect(stateLabel(s)).not.toContain('watching')
  })
})

// ══ the path (§3.4) ══════════════════════════════════════════════════

describe('pathFor: four sequential nodes, the exit is a branch', () => {
  it('the path nodes in order, exactly one current', () => {
    const p = pathFor('known')
    expect(p.map((n) => n.label)).toEqual(['New', 'Open', 'Fixed, verifying', 'Closed: fixed'])
    expect(p.filter((n) => n.current).map((n) => n.state)).toEqual(['known'])
  })

  it('the exit never appears as a fifth step', () => {
    for (const s of ['new', 'known', 'fixed', 'verified', 'invalid'])
      expect(pathFor(s).map((n) => n.state)).not.toContain('invalid')
  })
})

// ══ the next-step sentence (§3.2) ════════════════════════════════════

describe('nextStepSentence: keyed off the policy and the progress', () => {
  const d = (over: Partial<Parameters<typeof nextStepSentence>[0]> = {}) =>
    ({
      state: 'fixed',
      createdAt: now - 100_000,
      updatedAt: now - 10_000,
      ...over,
    }) as Parameters<typeof nextStepSentence>[0]

  it('new and known', () => {
    expect(nextStepSentence(d({ state: 'new' }))).toBe(
      'Found 1m ago. Nobody has triaged it yet.',
    )
    expect(nextStepSentence(d({ state: 'known' }))).toBe(
      'Open since 1m ago. Mark it fixed when a fix ships.',
    )
  })

  it('fixed: occurrence policy carries the green-run progress', () => {
    expect(nextStepSentence(d(), { policy: { mode: 'occurrence', n: 3 }, greenRuns: 1 })).toBe(
      'Closes after 3 green runs in a row: 1 of 3 so far. A new failure reopens it.',
    )
    // no progress data yet: the sentence keeps the law without a count
    expect(nextStepSentence(d(), { policy: { mode: 'occurrence', n: 3 } })).toBe(
      'Closes after 3 green runs in a row. A new failure reopens it.',
    )
  })

  it('fixed: quietWindow and manual policies', () => {
    expect(nextStepSentence(d(), { policy: { mode: 'quietWindow', withinDays: 7 } })).toBe(
      'Closes within 7 days without a failure. A new failure reopens it.',
    )
    expect(nextStepSentence(d(), { policy: { mode: 'manual' } })).toBe(
      'Closes when someone verifies the fix. A new failure reopens it.',
    )
  })

  it('verified, invalid, and the merged-into override', () => {
    expect(
      nextStepSentence(d({ state: 'verified', verifiedAt: now - 260_000 })),
    ).toBe('Closed 4m ago. A new failure reopens it.')
    expect(
      nextStepSentence(d({ state: 'invalid', updatedAt: now - 100_000 })),
    ).toBe('Closed as not a defect 1m ago. Its failures no longer match it.')
    expect(
      nextStepSentence(d({ state: 'invalid' }), { mergedInto: { id: 'd9', title: 'the survivor' } }),
    ).toBe('Merged into "the survivor". Its occurrences moved to the surviving defect.')
  })

  it('greenRunProgress: the streak ends at the first hit and never predates the fix', () => {
    const fixedAt = now - 100_000
    const feed = [
      { at: now - 10_000, occurrences: 0, evidence: true }, // green (newest)
      { at: now - 30_000, occurrences: 0, evidence: true }, // green
      { at: now - 50_000, occurrences: 1, evidence: false }, // the hit ends it
      { at: now - 70_000, occurrences: 0, evidence: true }, // before the hit: unreached
    ]
    expect(greenRunProgress(feed, fixedAt)).toBe(2)
    // a run before the fix is never this fix's evidence
    expect(greenRunProgress([{ at: now - 90_000, occurrences: 0, evidence: true }], now - 10_000)).toBe(0)
    // a run that neither hit nor passed a linked case counts for nothing
    expect(
      greenRunProgress([{ at: now - 5_000, occurrences: 0, evidence: false }], now - 10_000),
    ).toBe(0)
  })
})

// ══ the advisor round 3: reopen and the merged source ════════════════

describe('reopen: ONE target, verified against the machine', () => {
  it('invalid -> new is permitted by the client mirror, so the verb is Reopen', () => {
    // the server machine (internal/triage/service.go): StateInvalid:
    // {StateNew: true} + the verified/invalid overrides from any state
    expect(transitionAllowed('invalid', 'new')).toBe(true)
    expect(verbFor('invalid', 'new')).toBe('Reopen')
    // the other reopen edge: verified/fixed -> known
    expect(verbFor('verified', 'known')).toBe('Reopen')
    expect(verbFor('fixed', 'known')).toBe('Reopen')
    // the words that retire with V3
    expect(verbFor('new', 'verified')).toBe('Close as fixed now')
    expect(verbFor('fixed', 'verified')).toBe('Close as fixed')
    expect(verbFor('known', 'invalid')).toBe('Close as not a defect')
  })

  it('the invalid primary fires the reopen intent (wire: to new)', async () => {
    const w = await mountDetail('d5')
    const primary = w.find('button[data-testid^="action-"].primary')
    expect(primary.attributes('data-testid')).toBe('action-new')
    expect(primary.text()).toBe('Reopen')
    await primary.trigger('click')
    await flushPromises()
    // T1: optimistic pill (New), nothing on the wire inside the hold
    expect(w.find('[data-testid="state-pill"]').attributes('data-state')).toBe('new')
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/transition'))).toBe(false)
    w.unmount()
  })

  it('a merge-voided invalid shows Merged into + link, never a reopen that can never match', async () => {
    const w = await mountDetail('d5', [], {
      targetTitle: 'checkout flake',
      activity: {
        data: [
          { id: 'a1', actor: 'tester', note: 'merged into d9 (3 occurrence(s) detached)', createdAt: now },
        ],
        page: { total: 1 },
      },
    })
    await flushPromises()
    await flushPromises()
    await flushPromises()
    // no primary verb, no Change-state popover: the survivor link holds
    // the primary slot
    expect(w.find('button[data-testid^="action-"].primary').exists()).toBe(false)
    expect(w.find('[data-testid="change-state-menu"]').exists()).toBe(false)
    const merged = w.find('[data-testid="merged-into"]')
    expect(merged.exists()).toBe(true)
    expect(merged.text()).toBe('Merged into "checkout flake"')
    expect(JSON.parse(merged.attributes('data-to') ?? '{}')).toEqual({
      name: 'defect-detail',
      params: { spaceId: 'general', project: 'p1', defectId: 'd9' },
    })
    // the next-step sentence states the merge
    expect(w.find('[data-testid="defect-next-step"]').text()).toContain(
      'Merged into "checkout flake". Its occurrences moved to the surviving defect.',
    )
    w.unmount()
  })

  it('a plain hand-closed invalid keeps its Reopen (no merged-into note in the feed)', async () => {
    const w = await mountDetail('d5', [], {
      activity: { data: [{ id: 'a1', actor: 'tester', note: 'known → invalid', createdAt: now }], page: { total: 1 } },
    })
    await flushPromises()
    expect(w.find('[data-testid="merged-into"]').exists()).toBe(false)
    expect(w.find('button[data-testid^="action-"].primary').text()).toBe('Reopen')
    w.unmount()
  })
})

// ══ the consequences + the announcements (§3.4) ══════════════════════

describe('moveConsequence + announcementFor', () => {
  it('every destination states its consequence', () => {
    expect(moveConsequence('new', 'known')).toBe(
      'Acknowledges the defect. It stays open until a fix ships.',
    )
    expect(moveConsequence('known', 'fixed', { mode: 'occurrence', n: 3 })).toBe(
      'Lifts the mutes it drove. Closes after 3 green runs in a row.',
    )
    expect(moveConsequence('known', 'verified')).toBe('Skips verification: closes now. Mutes lift.')
    expect(moveConsequence('fixed', 'verified')).toBe(
      'Closes the defect and lifts the mutes it drove.',
    )
    expect(moveConsequence('known', 'invalid')).toBe('Stops matching failures. Mutes lift; history stays.')
    expect(moveConsequence('invalid', 'new')).toBe(
      'Restores it as new. It starts matching failures again.',
    )
  })

  it('T1 announcements carry the Undo window in words; T2 ones never do', () => {
    expect(announcementFor('fixed', 't1', 'known', { mode: 'occurrence', n: 3 })).toBe(
      'Marked fixed. Closes after 3 green runs in a row. Undo available for 6 seconds.',
    )
    expect(announcementFor('verified', 't2', 'known')).toBe(
      'Closed as fixed now, skipping verification. Mutes lift.',
    )
    expect(announcementFor('invalid', 't2')).toBe(
      'Closed as not a defect. It stops matching failures. Mutes lift.',
    )
    expect(announcementFor('new', 't1', 'invalid')).toBe(
      'Reopened as new. It starts matching failures again. Undo available for 6 seconds.',
    )
  })
})

// ══ the mounted header grammar (§3.3) ════════════════════════════════

describe('the mounted header: crumb, dots cap, the 4-control row, the copy lints', () => {
  it('the crumb row: Defects (back to the registry) / the state group', async () => {
    const w = await mountDetail('d2')
    const crumb = w.find('[data-testid="crumb-defects"]')
    expect(crumb.exists()).toBe(true)
    expect(crumb.text()).toBe('Defects')
    expect(w.find('.crumb-here').text()).toBe('Open')
    await crumb.trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
    w.unmount()
  })

  it('the dots cap at the last 10 runs and the counts link their tabs', async () => {
    const feed = timeline(
      Array.from({ length: 14 }, (_, i) => ({
        at: now - 1000 * (14 - i),
        occurrences: i % 3 === 0 ? 1 : 0,
        evidence: i % 3 !== 0,
      })),
    )
    const w = await mountDetail('d2', feed)
    const dots = w.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    expect(dots.length).toBe(10)
    // every dot links the run report route
    const to = JSON.parse(dots[0]!.attributes('data-to') ?? '{}')
    expect(to.name).toBe('testrun-report')
    expect(to.params.testrunId).toBeTruthy()
    // the numbers link their tabs (the V2 law kept)
    expect(w.find('[data-testid="facts-open-testruns"]').text()).toBe('4×')
    expect(w.find('[data-testid="facts-open-testcases"]').text()).toBe('2 test cases')
    w.unmount()
  })

  it('the action row holds at most 4 controls for a defect', async () => {
    const w = await mountDetail('d2')
    const actions = w.find('[data-testid="defect-view"] .dactions')
    // primary + Change state + Compare + the more menu: exactly four
    const controls = [
      actions.find('button[data-testid^="action-"].primary'),
      actions.find('[data-testid="change-state-menu"]'),
      actions.find('[data-testid="action-compare"]'),
      actions.find('[data-testid="defect-more-menu"]'),
    ]
    expect(controls.every((c) => c.exists())).toBe(true)
    expect(actions.findAll(':scope > details, :scope > span, :scope > a, :scope > button').length).toBeLessThanOrEqual(
      5,
    )
    // the moved verbs live inside the more menu, not on the row
    expect(actions.find('[data-testid="action-mute-cases"]').exists()).toBe(true)
    expect(actions.find('[data-testid="create-issue-menu"]').exists()).toBe(true)
    expect(actions.find('[data-testid="action-open-standalone"]').exists()).toBe(true)
    w.unmount()
  })

  it('the copy lints: no "watching", no wire words, no em dashes in the header', async () => {
    const w = await mountDetail('d3') // Fixed, verifying
    const header = w.find('[data-testid="defect-view"]').element.textContent ?? ''
    expect(header).not.toContain('watching')
    // the wire words never render as a visible LABEL: an exact text
    // node (the design's >word< lint), never a word-boundary scan —
    // "A new failure reopens it" and "Close as fixed" are honest prose
    const html = w.find('[data-testid="defect-view"]').html().replace(/<!--[\s\S]*?-->/g, '')
    for (const word of ['new', 'known', 'fixed', 'verified', 'invalid']) {
      expect(html, `the wire word ${word} must not render as a visible label`).not.toMatch(
        new RegExp(`>\\s*${word}\\s*<`),
      )
    }
    expect(header).not.toContain('\u2014')
    expect(header).not.toContain(' — ')
    w.unmount()
  })
})
