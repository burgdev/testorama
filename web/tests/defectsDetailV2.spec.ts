/**
 * The DETAIL V2 surface (openspec add-defect-view-refactoring,
 * DESIGN-DETAIL-V2 §9 verification):
 *
 *   - F1: ONE view for every subject kind (data-testid="defect-view"
 *     with data-kind), QueueDetail/MuteDetail retired, their verbs and
 *     strips moved in verbatim;
 *   - F2: the widths — pane/full (?full=1, in-place), the right bar in
 *     both (pager · sep · Full size · Open standalone · Close), the
 *     Esc ladder (strip → full → detail);
 *   - F3: the tab set (Overview · Test runs · Test cases · Issues ·
 *     Signature · Activity) with ids identical across kinds, disabled
 *     tabs carrying their one-sentence reason, and the tab PERSISTING
 *     across selection and kind changes;
 *   - Q8: Activity NEVER disabled — defects show the feed, suggestions
 *     and mutes the honest empty state;
 *   - F4: the Signature tab — both windows tagged [matching key] /
 *     [info only], the full fingerprint with Copy (never a tooltip),
 *     the raw sample, the root-cause sibling rows with Merge here /
 *     Merge selected here (the fingerprint-scope feed), the pattern
 *     editor below;
 *   - F5: the Issues tab — list rows, the paste-URL bar, the tracker
 *     picker, the composer dialog;
 *   - Q9: a confirm transforms the open view in place (?s= replaced by
 *     /defects/:id, the kind flips, the tab is kept, no Open toast).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { reactive } from 'vue'
import DefectView from '@/components/defects/DefectView.vue'
import DefectsView from '@/views/DefectsView.vue'
import type { Mute, TriageSuggestion } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()), // the real buildUrl rides the report cache
  api: (...a: unknown[]) => apiMock(...a),
}))

const routeState = reactive({
  params: { project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
const routerReplace = vi.fn()
const routerPush = vi.fn()
// S4: the composer copies through lib/clipboard (TorCopyButton's
// engine) — mock it once for the whole file
const clipboardMock = vi.fn(async (_text: string, _anchor: Element | null) => true)
vi.mock('@/lib/clipboard', () => ({
  copyText: (text: string, anchor: Element | null) => clipboardMock(text, anchor),
}))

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

const D1 = defect('d1', {
  fingerprint: 'fp_abcdef0123456789abcdef0123456789',
  message: "expected 200, got 500",
  signature: {
    status: 'failed',
    message: ['expected 200, got <n>'],
    trace: [
      'tests/shoptests/test_login.py:41 test_login_ok',
      'lib/http.py:88 client_get',
      'lib/net/conn.py:52 _raise_refused',
    ],
    rootCause: ['lib/net/pool.py:301 pool_acquire', 'lib/net/conn.py:77 conn_connect'],
  },
  generatedPattern: { message: '(?i)expected\\s+200,\\s+got\\s+<n>', trace: '(?i)tests/shoptests/test_login\\.py:\\d+' },
})

const SUG_MERGE: SignatureSuggestion = {
  id: 'sug-m',
  projectId: 'p1',
  kind: 'fingerprint',
  confidence: 'medium',
  defectId: 'd1',
  fingerprint: 'fp_other',
  caseId: 'case-9',
  resultId: 'rid-sug',
  category: 'product',
  state: 'open',
  sampleStatus: 'failed',
  sampleMessage: "expected 'OK' got 'CARD_DECLINED'",
  sampleTrace: 'at shoptests.checkout (shop.spec.ts:1)',
  occurrences: 1,
  firstSeenAt: now - 50_000,
  lastSeenAt: now - 10_000,
} as SignatureSuggestion

const MUTE_MANUAL: Mute = {
  id: 'mu1',
  projectId: 'p1',
  caseId: 'case-7',
  caseName: 'Login flow',
  reason: 'flake quarantine',
  createdBy: 'tester',
  createdAt: now - 30_000,
}

function detailBody(d: SignatureDefect = D1) {
  return {
    data: {
      defect: d,
      links: [
        { caseId: 'case-1', fullName: 'Login flow', createdAt: now },
      ],
      occurrences: [
        { resultId: 'rid-new', caseId: 'case-1', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', status: 'failed', createdAt: now - 10_000 },
      ],
      mutes: [] as Mute[],
      resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'project', fields: {} },
      rootCauseGroup: {
        key: 'rc_key',
        defects: [
          { id: 'd2', title: 'login 502s', state: 'new', occurrences: 14, caseCount: 3 },
          { id: 'd3', title: 'login timeouts', state: 'known', occurrences: 6, caseCount: 1 },
        ],
        defectTotal: 2,
        openSuggestions: 2,
        openSuggestionOccurrences: 5,
      },
    },
  }
}

/** the extlinks envelope: rows + the org registry (issue builtin with
 *  state, requirement, other — the seed shape) */
const EXT_LINKS = {
  data: {
    links: [
      { id: 'lnk_01M6VZA2NM02VB4BP69AAAAAA1', typeKey: 'issue', url: 'https://github.com/acme/app/issues/42', tracker: 'github', ref: 'acme/app#42', title: 'login 500s', state: 'open', stateAt: 0, stateBy: '', source: 'tracker', readOnly: true, addedBy: 'tester', addedAt: now - 5_000 },
      { id: 'lnk_01M6VZA2NM02VB4BP69BBBBBB2', typeKey: 'requirement', url: 'https://spec.example/REQ-7', tracker: '', ref: '', title: null, state: '', stateAt: 0, stateBy: '', source: 'manual', readOnly: false, addedBy: '', addedAt: now - 8_000 },
    ],
    types: [
      { key: 'issue', label: 'Issue', icon: 'bug', hasState: true, builtin: true, position: 0 },
      { key: 'requirement', label: 'Requirement', icon: 'clipboard-check', hasState: false, builtin: false, position: 1 },
      { key: 'other', label: 'Other', icon: 'link', hasState: false, builtin: false, position: 2 },
    ],
  },
}

const TIMELINE = {
  data: [
    { testrunId: 'run_01M6VZA2NM02VB4BP69AAAAAAA', runTitle: 'nightly #21', at: now - 300_000, occurrences: 2, evidence: false },
    { testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', runTitle: 'nightly #31', at: now - 10_000, occurrences: 1, evidence: false },
  ],
}

const TRACKERS = { data: { trackers: [{ name: 'github-prod', enabled: true }, { name: 'disabled-one', enabled: false }] } }

const CASE_RESULTS = {
  data: [
    { id: 'rid-a', status: 'failed', message: 'boom', duration: 900, createdAt: now - 10_000, testrun: { id: 'run_01M6VZA2NM02VB4BP69STV7QT7', title: 'nightly #31' }, testcase: { id: 'case-9', fullName: 'shoptests.checkout' } },
    { id: 'rid-b', status: 'passed', message: '', duration: 200, createdAt: now - 60_000, testrun: { id: 'run_01M6VZA2NM02VB4BP69AAAAAAA', title: 'nightly #21' }, testcase: { id: 'case-9', fullName: 'shoptests.checkout' } },
  ],
  page: { limit: 8, offset: 0, total: 2 },
}

beforeEach(() => {
  apiMock.mockReset()
  routerReplace.mockReset()
  routerPush.mockReset()
  routeState.params = { project: 'p1' }
  routeState.query = {}
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') return Promise.resolve(detailBody())
    if (path.endsWith('/defects/d1/extlinks')) return Promise.resolve(EXT_LINKS)
    if (path.endsWith('/defects/d1/timeline')) return Promise.resolve(TIMELINE)
    if (path.endsWith('/projects/p1/trackers')) return Promise.resolve(TRACKERS)
    if (/\/testcases\/case-\d+\/results$/.test(path)) return Promise.resolve(CASE_RESULTS)
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({ error: { message: "expected 200, got 500", trace: 'at shoptests.test_login (login.spec.ts:41)\nat lib.http.client_get (http.py:88)' } })
    if (path.endsWith('/occurrences') && method === 'GET') {
      // the limit-1 ends feed the Overview and the Signature raw sample
      if (Number(opts?.params?.limit) === 1)
        return Promise.resolve({
          data: [
            { resultId: 'rid-new', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', caseId: 'case-1', caseName: 'test_login_ok', runTitle: 'nightly #31', createdAt: now - 10_000 },
          ],
        })
      return Promise.resolve({ data: [], links: { next: '' } })
    }
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

const mountedWrappers: VueWrapper[] = []
const mountedPinias: Pinia[] = []

afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  for (const p of mountedPinias.splice(0).reverse()) drainToasts(p)
  vi.useRealTimers()
  document.body.innerHTML = ''
  sessionStorage.clear()
})

/** mount the ONE view for a subject kind */
async function mountView(props: Partial<InstanceType<typeof DefectView>['$props']> = {}) {
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId: 'd1',
      rows: [],
      full: false,
      pagerText: '1 / 3',
      pagerIndex: 0,
      rowCount: 3,
      ...props,
    },
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  mountedWrappers.push(w)
  await flushPromises()
  await flushPromises()
  return w
}

// ══ F1: the subject union ═════════════════════════════════════════════

describe('F1: ONE view for every subject kind', () => {
  it('a defect renders the view with data-kind=defect, the defect title and state pill', async () => {
    const w = await mountView()
    const root = w.find('[data-testid="defect-view"]')
    expect(root.exists()).toBe(true)
    expect(root.attributes('data-kind')).toBe('defect')
    expect(w.find('[data-testid="defect-title"]').text()).toBe('login 500s')
    // V3 §3.2: the pill carries the plain word, the wire word rides
    // data-state only; the stepper is gone
    const pill = w.find('[data-testid="state-pill"]')
    expect(pill.attributes('data-state')).toBe('known')
    expect(pill.text()).toBe('Open')
    expect(w.find('[data-testid="lifecycle-track"]').exists()).toBe(true)
    w.unmount()
  })

  it('a suggestion renders the SAME view, kind=suggestion, the sample line, the Suggested pill, the verbs', async () => {
    const w = await mountView({ defectId: '', suggestion: SUG_MERGE })
    const root = w.find('[data-testid="defect-view"]')
    expect(root.attributes('data-kind')).toBe('suggestion')
    // the title is the sample message's first line (never clipped)
    expect(w.find('[data-testid="defect-title"]').text()).toBe("expected 'OK' got 'CARD_DECLINED'")
    // the Suggested pill (the queue lead step retired with the stepper)
    const pill = w.find('[data-testid="state-pill"]')
    expect(pill.attributes('data-state')).toBe('queue')
    expect(pill.text()).toBe('Suggested')
    // the verbs (QueueDetail's tier logic moved in): a medium merge row
    // arms the merge strip, never fires blind
    expect(w.find('[data-testid="triage-confirm"]').text()).toBe('Merge')
    await w.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="queue-merge-strip"]').exists()).toBe(true)
    expect(w.find('[data-testid="queue-merge-strip"]').text()).toContain('Attach this failure to "login 500s"')
    w.unmount()
  })

  it('a mute renders the SAME view, kind=mute, the law sentence instead of a pill path, Demute', async () => {
    const w = await mountView({ defectId: '', mute: MUTE_MANUAL })
    const root = w.find('[data-testid="defect-view"]')
    expect(root.attributes('data-kind')).toBe('mute')
    expect(w.find('[data-testid="defect-title"]').text()).toBe('Login flow')
    expect(w.find('[data-testid="lifecycle-track"]').exists()).toBe(false)
    expect(w.find('.law').text()).toContain('stops failing test run verdicts')
    expect(w.find('[data-testid="mute-demute"]').exists()).toBe(true)
    w.unmount()
  })
})

// ══ F3 + Q8: the tab set across kinds ═════════════════════════════════

describe('F3: the tab set; disabled tabs carry their reason; Q8: Activity never disabled', () => {
  const TAB_IDS = ['overview', 'testruns', 'testcases', 'links', 'signature', 'activity']

  it('the ids are IDENTICAL across kinds', async () => {
    const wd = await mountView()
    for (const t of TAB_IDS)
      expect(wd.find(`[data-testid="detail-tab-${t}"]`).exists(), t).toBe(true)
    expect(wd.find('[data-testid="detail-tab-testruns"]').text()).toContain('Test runs')
    expect(wd.find('[data-testid="detail-tab-testcases"]').text()).toContain('Test cases')
    wd.unmount()

    const ws = await mountView({ defectId: '', suggestion: SUG_MERGE })
    for (const t of TAB_IDS)
      expect(ws.find(`[data-testid="detail-tab-${t}"]`).exists(), t).toBe(true)
    ws.unmount()

    const wm = await mountView({ defectId: '', mute: MUTE_MANUAL })
    for (const t of TAB_IDS)
      expect(wm.find(`[data-testid="detail-tab-${t}"]`).exists(), t).toBe(true)
    wm.unmount()
  })

  it('a suggestion disables Links with the one-sentence reason (Q5); Test runs mounts the SAME surface as a defect', async () => {
    const w = await mountView({ defectId: '', suggestion: SUG_MERGE })
    const links = w.find('[data-testid="detail-tab-links"]')
    expect(links.attributes('disabled')).toBeDefined()
    expect(links.attributes('title')).toBe('Links attach to defects. Confirm first.')
    // Test runs: the ONE runs surface (fix-defect-runs-parity — a
    // suggestion is a defect that is not confirmed yet), fed by the
    // queue occurrences' runs scope, never a forked case feed
    await w.find('[data-testid="detail-tab-testruns"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="runs-tab"]').exists()).toBe(true)
    const feed = apiMock.mock.calls.find(
      (c) =>
        typeof c[0] === 'string' &&
        (c[0] as string).endsWith('/triage/queue/sug-m/occurrences') &&
        (c[1] as { params?: { scope?: string } } | undefined)?.params?.scope === 'runs',
    )
    expect(feed, 'the suggestion rides the queue occurrences runs scope').toBeTruthy()
    // the honest empty state names its subject
    expect(w.find('[data-testid="runs-tab"]').text()).toContain('this suggestion')
    w.unmount()
  })

  it('a mute disables Test cases and Signature with reasons; Test runs tags muted failures', async () => {
    const w = await mountView({ defectId: '', mute: MUTE_MANUAL })
    expect(w.find('[data-testid="detail-tab-testcases"]').attributes('title')).toBe("The test case is this mute's subject.")
    expect(w.find('[data-testid="detail-tab-signature"]').attributes('disabled')).toBeDefined()
    await w.find('[data-testid="detail-tab-testruns"]').trigger('click')
    await flushPromises()
    // the SAME runs surface over the query-plane case history
    expect(w.find('[data-testid="runs-tab"]').exists()).toBe(true)
    // the failed row carries the muted chip (bell-off glyph + word,
    // never color alone)
    const muted = w.find('[data-testid="runs-match-rid-a"]')
    expect(muted.exists()).toBe(true)
    expect(muted.classes()).toContain('muted')
    expect(muted.text()).toContain('muted')
    w.unmount()
  })

  it('Q8: Activity is enabled for EVERY kind; suggestions and mutes show the honest empty state', async () => {
    const wd = await mountView()
    expect(wd.find('[data-testid="detail-tab-activity"]').attributes('disabled')).toBeUndefined()
    wd.unmount()

    for (const props of [{ defectId: '', suggestion: SUG_MERGE }, { defectId: '', mute: MUTE_MANUAL }]) {
      const w = await mountView(props)
      const tab = w.find('[data-testid="detail-tab-activity"]')
      expect(tab.attributes('disabled')).toBeUndefined()
      await tab.trigger('click')
      await flushPromises()
      expect(w.find('[data-testid="activity-tab"]').text()).toContain('activity feed round')
      w.unmount()
    }
  })

  it('the tab persists across KIND changes: signature on a defect survives a mute detour (fallback + restore)', async () => {
    const w = await mountView()
    await w.find('[data-testid="detail-tab-signature"]').trigger('click')
    expect(w.find('[data-testid="detail-tab-signature"]').attributes('aria-selected')).toBe('true')
    // switch to a mute (Signature unavailable): Overview renders, the
    // preference waits
    await w.setProps({ defectId: '', mute: MUTE_MANUAL, suggestion: null })
    await flushPromises()
    expect(w.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('mute')
    // back to the defect: the preferred tab restores
    await w.setProps({ defectId: 'd1', mute: null })
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="detail-tab-signature"]').attributes('aria-selected')).toBe('true')
    w.unmount()
  })
})

// ══ F2: the widths + the right bar + the Esc ladder ═══════════════════

describe('F2: the widths (one component, in-place full, the Esc ladder)', () => {
  it('the right bar rides the view in BOTH widths: pager · sep · Full size · Open standalone · Close', async () => {
    const w = await mountView()
    expect(w.find('[data-testid="defect-pager-pos"]').text()).toBe('1 / 3')
    expect(w.find('[data-testid="defect-prev"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-next"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-fullsize"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-standalone"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-close"]').exists()).toBe(true)
    // the wide class flips with the prop (the in-place expand)
    expect(w.find('[data-testid="defect-view"]').classes()).not.toContain('wide')
    await w.setProps({ full: true })
    expect(w.find('[data-testid="defect-view"]').classes()).toContain('wide')
    w.unmount()
  })

  it('the standalone width (?nav=0&full=1): full posture, no Close, standalone inert', async () => {
    const w = await mountView({ full: true, standalone: true })
    expect(w.find('[data-testid="defect-view"]').classes()).toContain('wide')
    expect(w.find('[data-testid="defect-close"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-standalone"]').attributes('disabled')).toBeDefined()
    w.unmount()
  })

  it('the pager prev/next emit; disabled at the ends', async () => {
    const w = await mountView({ pagerIndex: 0, rowCount: 3 })
    expect(w.find('[data-testid="defect-prev"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="defect-next"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-testid="defect-next"]').trigger('click')
    expect(w.emitted('next')).toHaveLength(1)
    await w.setProps({ pagerIndex: 2 })
    expect(w.find('[data-testid="defect-next"]').attributes('disabled')).toBeDefined()
    await w.find('[data-testid="defect-prev"]').trigger('click')
    expect(w.emitted('prev')).toHaveLength(1)
    w.unmount()
  })

  it('the Esc ladder, first rung: an armed strip consumes the Esc (exposed escClose)', async () => {
    const w = await mountView()
    await w.find('[data-testid="action-invalid"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="invalidate-strip"]').exists()).toBe(true)
    // the shell asks first; the view closes its own open thing
    expect((w.vm as unknown as { escClose(): boolean }).escClose()).toBe(true)
    await flushPromises()
    expect(w.find('[data-testid="invalidate-strip"]').exists()).toBe(false)
    // nothing left: the ladder hands back to the shell (full, then close)
    expect((w.vm as unknown as { escClose(): boolean }).escClose()).toBe(false)
    w.unmount()
  })

  it('Full size toggles through the view (Shift+F is the shell twin); Open standalone builds the nav=0 URL', async () => {
    const w = await mountView()
    await w.find('[data-testid="defect-fullsize"]').trigger('click')
    expect(w.emitted('toggle-full')).toHaveLength(1)
    routerPush.mockClear()
    await w.find('[data-testid="defect-standalone"]').trigger('click')
    // S4 (§7.4's table): the chrome-off spelling is `?zen=1` (+ the
    // surface's own ?full=1); the old `?nav=0&full=1` links stay
    // readable as aliases — the writer changed, the contract's meaning
    // did not
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({
        name: 'defect-detail',
        query: expect.objectContaining({ zen: '1', full: '1' }),
      }),
    )
    w.unmount()
  })
})

// ══ F4: the Signature tab ═════════════════════════════════════════════

describe('F4: the Signature tab (ask 3: readable, tagged, copyable)', () => {
  async function openSignature(w: Awaited<ReturnType<typeof mountView>>) {
    await w.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    await flushPromises()
    return w.find('[data-testid="signature-tab"]')
  }

  it('BOTH trace windows render, tagged [matching key] / [info only] in text plus glyph', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const entryTag = tab.find('[data-testid="signature-window-tag-entry"]')
    expect(entryTag.text()).toContain('matching key')
    const rootTag = tab.find('[data-testid="signature-window-tag-root"]')
    expect(rootTag.text()).toContain('info only')
    // both windows' content is present (the stored entry frames + the
    // stored root-cause raise chain)
    expect(tab.text()).toContain('tests/shoptests/test_login.py:41 test_login_ok')
    expect(tab.text()).toContain('lib/net/pool.py:301 pool_acquire')
    // the root-cause law sentence, no em dash
    expect(tab.text()).toContain('Root-cause window (the raise chain, bottom-anchored): info only, not the matching key.')
    w.unmount()
  })

  it('the FULL fingerprint renders with a Copy affordance (never a tooltip)', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const fp = 'fp_abcdef0123456789abcdef0123456789'
    expect(tab.text()).toContain(fp)
    expect(tab.find('[data-testid="signature-copy-fingerprint"]').exists()).toBe(true)
    // the generated regexes carry Copy inside the pattern disclosure
    // (V3 §4.2: they are the editor's starting point)
    expect(tab.find('[data-testid="signature-copy-message-re"]').exists()).toBe(false)
    await tab.find('[data-testid="pattern-disclosure-toggle"]').trigger('click')
    await flushPromises()
    expect(tab.find('[data-testid="signature-copy-message-re"]').exists()).toBe(true)
    expect(tab.find('[data-testid="signature-copy-trace-re"]').exists()).toBe(true)
    w.unmount()
  })

  it('the sample renders through the report error block (the ONE renderer, V3 §2)', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const block = tab.find('[data-testid="signature-raw"] [data-testid="composed-error-block"]')
    expect(block.exists()).toBe(true)
    expect(block.text()).toContain('expected 200, got 500')
    // the trace opens on the message click (the report's own TrError
    // interaction — collapsed first, same anatomy by construction)
    await block.find('[data-testid="err-message"]').trigger('click')
    await flushPromises()
    expect(block.find('[data-testid="err-body"]').text()).toContain('at shoptests.test_login')
    // the in-house line list is gone by design (the single-renderer gate)
    expect(tab.find('[data-testid="signature-raw-show-all"]').exists()).toBe(false)
    expect(tab.find('.s-raw-block').exists()).toBe(false)
    w.unmount()
  })

  it('the root-cause siblings render as two-line rows with Merge here, Merge selected here, and the T2 confirm', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    // both twins from the feed
    expect(tab.find('[data-testid="root-cause-row-d2"]').exists()).toBe(true)
    expect(tab.find('[data-testid="root-cause-row-d3"]').exists()).toBe(true)
    expect(tab.text()).toContain('login 502s')
    expect(tab.text()).toContain('2 open suggestions ride the same chain')
    // per-row Merge here arms the T2 confirm (consequence first)
    await tab.find('[data-testid="root-cause-merge-here-d2"]').trigger('click')
    const confirm = tab.find('[data-testid="root-cause-fast-merge-confirm"]')
    expect(confirm.exists()).toBe(true)
    expect(confirm.text()).toContain('stops matching')
    await tab.find('[data-testid="root-cause-fast-merge-go"]').trigger('click')
    await flushPromises()
    // the atomic merge fired through the view
    const mergeCall = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/d2/merge'))
    expect(mergeCall).toBeTruthy()
    // honest failure: the (unmocked) merge rejected, so the toast must
    // be an ERROR naming the twin, never a "Merged 0 defects" success
    const failToast = toastsOf(w).find((t) => t.text.startsWith('Nothing merged'))
    expect(failToast?.text).toContain('"login 502s"')
    expect(toastsOf(w).some((t) => /^Merged 0/.test(t.text))).toBe(false)
    // checkbox selection composes: checking rows REVEALS the selection
    // bar (§4.3: the bar appears only once a row is checked)
    for (const c of tab.findAll('input[type="checkbox"]')) await c.setValue(true)
    const bar = tab.find('[data-testid="root-cause-fast-merge"]')
    expect(bar.exists()).toBe(true)
    expect(bar.attributes('disabled')).toBeUndefined()
    await tab.find('[data-testid="root-cause-merge-selected"]').trigger('click')
    expect(tab.find('[data-testid="root-cause-fast-merge-confirm"]').text()).toContain('2 defects')
    w.unmount()
  })

  it('the pattern override is a DISCLOSURE, closed by default, carrying the editor (Q4)', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    expect(tab.find('[data-testid="defect-pattern"]').exists()).toBe(true)
    expect(tab.find('[data-testid="pattern-source-chip"]').text()).toBe('computed')
    // closed by default (the owner's scroll complaint outranks A8)
    const toggle = tab.find('[data-testid="pattern-disclosure-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(tab.find('[data-testid="pattern-msg-input"]').exists()).toBe(false)
    // the byline states the source; the hint names the `e` key
    expect(toggle.text()).toContain('computed signature')
    expect(toggle.text()).toContain('Edit pattern (e)')
    await toggle.trigger('click')
    await flushPromises()
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(tab.find('[data-testid="pattern-msg-input"]').exists()).toBe(true)
    w.unmount()
  })
})

// ══ F5: the Links tab (the Issues → Links generalization) ═════════════

describe('F5: the Links tab', () => {
  async function openLinks(w: Awaited<ReturnType<typeof mountView>>) {
    await w.find('[data-testid="detail-tab-links"]').trigger('click')
    await flushPromises()
    return w.find('[data-testid="links-tab"]')
  }

  it('grouped by type in registry order: issue rows with the tracker glyph, the read-only tracker row, source · state meta, LNK- ids', async () => {
    const w = await mountView()
    await openLinks(w)
    // TWO groups, registry order: Issue first, then Requirement
    const groups = w.findAll('[data-testid^="links-group-"]')
    expect(groups).toHaveLength(2)
    expect(groups[0]!.attributes('data-testid')).toBe('links-group-issue')
    expect(groups[1]!.attributes('data-testid')).toBe('links-group-requirement')
    const first = w.find('[data-testid^="link-row-"]')
    expect(first.text()).toContain('acme/app#42')
    expect(first.text()).toContain('login 500s')
    expect(first.text()).toContain('synced')
    expect(first.text()).toContain('open')
    // the LNK- display law rides the meta line
    expect(first.text()).toContain('LNK-AAAAAA1')
    expect(first.find('a[href*="github.com"]').exists()).toBe(true)
    // the tracker row is read-only: no close/reopen button
    expect(first.find('[data-testid^="link-close-"]').exists()).toBe(false)
    expect(first.find('[data-testid^="link-reopen-"]').exists()).toBe(false)
    expect(first.find('[data-testid^="link-remove-"]').exists()).toBe(true)
    w.unmount()
  })

  it('Remove rides the T1 engine: optimistic hold, true Undo', async () => {
    vi.useFakeTimers()
    try {
      const w = await mountView()
      const tab = await openLinks(w)
      apiMock.mockClear()
      await tab.find('[data-testid^="link-remove-"]').trigger('click')
      // gone from the list immediately; the DELETE is HELD (T1)
      expect(w.findAll('[data-testid^="link-row-"]')).toHaveLength(1)
      const held = apiMock.mock.calls.some((c) => String(c[0]).includes('/extlinks/') && c[1]?.method === 'DELETE')
      expect(held).toBe(false)
      await vi.advanceTimersByTimeAsync(6100)
      await flushPromises()
      expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/extlinks/') && c[1]?.method === 'DELETE')).toBe(true)
      w.unmount()
      drainToasts(w)
    } finally {
      vi.useRealTimers()
    }
  })

  it('the paste-URL bar links with the picked type; the create picker files in a tracker; 409 guidance surfaces', async () => {
    const w = await mountView()
    const tab = await openLinks(w)
    apiMock.mockClear()
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/defects/d1/extlinks') && (opts?.method ?? 'GET') === 'POST')
        return Promise.resolve({ data: { link: { id: 'lnk_01M6VZA2NM02VB4BP69CCCCCC3', typeKey: 'requirement', url: 'https://spec.example/REQ-9', tracker: '', ref: '', title: '', state: '', stateAt: 0, stateBy: '', source: 'manual', readOnly: false, addedBy: '', addedAt: now } } })
      if (path.endsWith('/issues/create'))
        return Promise.reject(Object.assign(new Error('no tracker'), { guidance: 'Configure a tracker in Settings.' }))
      if (path.endsWith('/defects/d1/extlinks')) return Promise.resolve(EXT_LINKS)
      if (/\/defects\/d\d+$/.test(path)) return Promise.resolve(detailBody())
      if (path.endsWith('/projects/p1/trackers')) return Promise.resolve(TRACKERS)
      return Promise.resolve({ data: {} })
    })
    // the type picker defaults to issue; pick requirement, paste, link
    await tab.find('[data-testid="links-type-requirement"]').trigger('click')
    await tab.find('[data-testid="links-url-input"]').setValue('https://spec.example/REQ-9')
    await tab.find('[data-testid="links-url-add"]').trigger('click')
    await flushPromises()
    const addCall = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/d1/extlinks') && c[1]?.method === 'POST')
    expect(addCall).toBeTruthy()
    expect((addCall![1] as { body: { type: string } }).body.type).toBe('requirement')
    // the picker lists only ENABLED trackers
    expect(w.find('[data-testid="links-create-github-prod"]').exists()).toBe(true)
    expect(w.find('[data-testid="links-create-disabled-one"]').exists()).toBe(false)
    await w.find('[data-testid="links-create-github-prod"]').trigger('click')
    await flushPromises()
    // the 409 guidance lands in the strip slot as the honest notice
    expect(w.find('[data-testid="issue-create-notice"]').text()).toContain('Configure a tracker in Settings.')
    w.unmount()
  })

  it('the composer dialog: sections, format toggle, preview off the server renderer, Copy', async () => {
    const w = await mountView()
    const tab = await openLinks(w)
    apiMock.mockClear()
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      if (path.endsWith('/issue-draft'))
        return Promise.resolve({
          data: {
            title: 'login 500s (d1)',
            body: `## Assertion\nexpected 200\n\n<details>trace</details>${opts?.params?.format === 'text' ? ' [plain]' : ''}`,
            available: ['title', 'message', 'trace', 'links'],
            defaults: ['title', 'message', 'trace'],
          },
        })
      if (path.endsWith('/defects/d1/extlinks')) return Promise.resolve(EXT_LINKS)
      if (path.endsWith('/projects/p1/trackers')) return Promise.resolve(TRACKERS)
      if (/\/defects\/d\d+$/.test(path)) return Promise.resolve(detailBody())
      return Promise.resolve({ data: {} })
    })
    await tab.find('[data-testid="links-compose"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 400))
    // S4: the composer is a TorDialog — the panel renders in its layer
    // container at body level
    const dlg = document.querySelector<HTMLElement>('[data-testid="issue-composer"]')
    expect(dlg).not.toBeNull()
    expect(dlg!.textContent).toContain('login 500s (d1)')
    expect(dlg!.querySelector('[data-testid="composer-section-links"]')).not.toBeNull()
    // the format toggle re-renders through the server
    ;(dlg!.querySelector('[data-testid="composer-format-text"]') as HTMLElement).click()
    await new Promise((r) => setTimeout(r, 400))
    const draftCall = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/issue-draft'))
    expect(draftCall).toBeTruthy()
    // Copy writes title + body through lib/clipboard (the ONE engine)
    clipboardMock.mockClear()
    ;(dlg!.querySelector('[data-testid="issue-composer-copy"]') as HTMLElement).click()
    await flushPromises()
    expect(clipboardMock).toHaveBeenCalledWith(expect.stringContaining('login 500s (d1)'), undefined)
    w.unmount()
  })
})

// ══ Q9: the confirm transform (on the real shell) ═════════════════════

describe('Q9: confirming transforms the open view in place (mounted DefectsView)', () => {
  function sug(id: string, over: Partial<TriageSuggestion> = {}): SignatureSuggestion {
    return {
      id,
      projectId: 'p1',
      kind: 'fingerprint',
      caseId: 'case-9',
      resultId: `rid-${id}`,
      category: 'product',
      state: 'open',
      sampleMessage: "expected 'OK' got 'CARD_DECLINED'",
      occurrences: 14,
      firstSeenAt: now - 90_000,
      lastSeenAt: now - 5_000,
      signature: { status: 'failed', message: ['expected ok got card_declined'], trace: ['at shoptests.checkout'] },
      ...over,
    } as SignatureSuggestion
  }

  async function mountShell() {
    const pinia = createPinia()
    mountedPinias.push(pinia)
    setActivePinia(pinia)
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
      const method = opts?.method ?? 'GET'
      if (path.endsWith('/triage/queue') && method === 'GET')
        return Promise.resolve({ data: [sug('sug-new')], page: { limit: 25, offset: 0, total: 1 } })
      if (path.endsWith('/defects') && method === 'GET')
        // d1 must live in the registry: the Q9 transform keeps the
        // detail open and load() revalidates the selection against it
        return Promise.resolve({ data: [defect('d1'), defect('d9', { title: 'old defect' })], page: { limit: 30, offset: 0, total: 2 } })
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve({ data: [], page: { total: 0 } })
      if (path.endsWith('/defects/timeline')) return Promise.resolve({ data: {} })
      if (/\/defects\/d\d+$/.test(path) && method === 'GET') return Promise.resolve(detailBody())
      if (path.endsWith('/defects/d1/extlinks')) return Promise.resolve(EXT_LINKS)
      if (path.endsWith('/defects/d1/timeline')) return Promise.resolve(TIMELINE)
      if (path.endsWith('/projects/p1/trackers')) return Promise.resolve(TRACKERS)
      if (path.endsWith('/occurrences') && method === 'GET') return Promise.resolve({ data: [], links: { next: '' } })
      if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
      if (path.endsWith('/triage/queue/sug-new/confirm') && method === 'POST')
        return Promise.resolve({ data: { suggestionId: 'sug-new', defectId: 'd1', defect: D1, attached: true } })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const w = mount(DefectsView, {
      global: {
        plugins: [pinia],
        components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
      },
      attachTo: document.body,
    })
    mountedWrappers.push(w)
    await flushPromises()
    await flushPromises()
    return w
  }

  it('a tiered confirm from the detail: the view transforms in place, no Open toast, the tab is kept', async () => {
    const w = await mountShell()
    // land on Signature first: the tab must SURVIVE the transform
    await w.find('[data-suggestion="sug-new"] .dopen').trigger('click')
    await flushPromises()
    await w.find('[data-testid="detail-tab-signature"]').trigger('click')
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('suggestion')
    // 14 occurrences = tiered: the detail's Confirm verb opens the
    // strip armed (the consequence first; the row verbs retired with
    // the R5 rows), the strip's verb confirms
    await w.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const armed = w.find('[data-testid="queue-confirm-strip"]')
    expect(armed.exists()).toBe(true)
    expect(armed.text()).toContain('14 failures attach now.')
    await w.find('[data-testid="queue-confirm-strip-ok"]').trigger('click')
    await flushPromises()
    await flushPromises()
    // the view BECAME the defect, in place
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('defect')
    expect(w.find('[data-testid="defect-title"]').text()).toBe('login 500s')
    // the URL replaced onto the defect route (in-place, never a push
    // from an open selection)
    expect(routerReplace).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'defect-detail', params: expect.objectContaining({ defectId: 'd1' }) }),
    )
    expect(routerPush).not.toHaveBeenCalledWith(
      expect.objectContaining({ name: 'defect-detail' }),
    )
    // the tab was kept across the kind change
    expect(w.find('[data-testid="detail-tab-signature"]').attributes('aria-selected')).toBe('true')
    // the toast states the attached count and offers NO Open action
    const toast = toastsOf(w).find((t) => t.text.startsWith('Defect "login 500s" created'))
    expect(toast?.text).toBe('Defect "login 500s" created. 14 failures attached.')
    expect(toast?.action?.label).toBeUndefined()
    w.unmount()
  })

  it('the full-width layout: ?full=1 hides the list pane, keeps the shell, the pager walks the registry', async () => {
    const w = await mountShell()
    await w.find('[data-defect="d9"] .dopen').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="registry-list"]').exists()).toBe(true)
    // toggle full: the list pane hides, the view stays
    await w.find('[data-testid="defect-fullsize"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-list"] .def-body').exists()).toBe(false)
    expect(w.find('[data-testid="defect-view"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-pager-pos"]').exists()).toBe(true)
    w.unmount()
  })
})
