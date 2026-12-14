/**
 * The UNIFIED REGISTRY (openspec add-defect-view-refactoring, OWNER
 * RULING 2 / U1-U3): the Defects/Queue/Mutes tabs + the open/closed
 * pill collapsed into status filter chips over ONE merged list.
 *
 *   - the chip COMPOSITION MATRIX: kind chips × state chips compose by
 *     the honest intersection (queue rows enter a state filter only
 *     through their candidate: verify → closed, scope → open, an
 *     unknown candidate never matches; driven mutes are open by the
 *     lift-on-close law, so Muted+Closed is provably empty and the
 *     chip DISABLES at count 0);
 *   - the STATUS GLYPH per kind: icon + color + label, never color
 *     alone (the run view's grammar);
 *   - the PRIMARY VERB by status (U2): queue rows Confirm/Merge/Verify
 *     (T0 fires from the row, a tiered row opens its detail with the
 *     strip armed), mute rows Demute, defects keep the detail's action
 *     bar (no row verb);
 *   - the MERGED LIST ordering: one sort menu over every kind;
 *   - U3: the overview's stat strip reads the same numbers the chips'
 *     badges read (no double sources).
 *
 * The pure law itself (matchesChips / countForChip / suggestion
 * candidate states) is unit-pinned first — the component tests then
 * pin the rendering and the verbs against the mounted view.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
/** the mocked route's query (settable per test — the deep-link law
 *  tests seed ?status= here before mounting) */
const routeQuery: Record<string, string> = {}
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: routeQuery }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import { drainToasts, toastsOf, waitForFact } from './helpers/stableFact'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import {
  buildUnifiedRows,
  countForChip,
  defectBucket,
  matchesChips,
  queueVerb,
  rowStatus,
  sortValueOf,
  type RegistryChip,
  type UnifiedRow,
} from '@/components/defects/registryRows'

// --- the fixtures: one of every kind and tier --------------------------------

const now = Date.now()

function defect(id: string, title: string, state: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
    ...over,
  } as SignatureDefect
}

const openDefects = [
  defect('d-new', 'login 500s', 'new'),
  defect('d-known', 'checkout flake', 'known', { updatedAt: now - 5_000, lastOccurrenceAt: now - 5_000 }),
]
const closedDefects = [
  defect('d-fixed', 'old ssl issue', 'fixed'),
  defect('d-verified', 'null deref', 'verified'),
  defect('d-invalid', 'timeout storm', 'invalid'),
]

const suggestions: SignatureSuggestion[] = [
  // plain fingerprint (creates a defect, no candidate)
  { id: 'sug-plain', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r1', category: 'assert', state: 'open', sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 1, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  // medium fingerprint merge candidate (state NOT on the wire)
  { id: 'sug-merge', projectId: 'p1', kind: 'fingerprint', confidence: 'medium', defectId: 'd-new', caseId: 'case-9', resultId: 'r2', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: "expected 'OK' got 'CARD_DECLINED'", occurrences: 2, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  // scope suggestion (candidate open by scopedDefectsTx's state filter)
  { id: 'sug-scope', projectId: 'p1', kind: 'scope', defectId: 'd-known', caseId: 'case-7', resultId: 'r3', category: 'infra', state: 'open', sampleStatus: 'broken', sampleMessage: 'conn refused', occurrences: 5, firstSeenAt: now - 7_200_000, lastSeenAt: now - 30_000 } as SignatureSuggestion,
  // verify row (candidate FIXED by construction)
  { id: 'sug-verify', projectId: 'p1', kind: 'verify', defectId: 'd-fixed', caseId: 'case-2', resultId: 'r4', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'login 500s again', occurrences: 1, firstSeenAt: now - 500_000, lastSeenAt: now - 40_000 } as SignatureSuggestion,
]

const mutes: Mute[] = [
  // defect-driven (its defect is open by the lift-on-close law)
  { id: 'mu-driven', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'Known defect: login 500s', createdBy: 'system', createdAt: now - 90_000, defectId: 'd-new' },
  // manual (no defect state)
  { id: 'mu-manual', projectId: 'p1', caseId: 'case-3', caseName: 'Flaky search', reason: 'flaky infra', createdBy: 'tester', createdAt: now - 80_000, until: now + 500_000 },
]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    // the queue endpoint answers state=dismissed with the DISMISSED set
    // only (the S3 second feed) — the full-queue answer inflated every
    // whole-set badge by the open suggestions
    if (path.endsWith('/triage/queue') && method === 'GET')
      return Promise.resolve(env(state === 'dismissed' ? [] : suggestions))
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(closedDefects))
      return Promise.resolve(env(openDefects))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env(mutes))
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    if (/\/triage\/queue\/[^/]+\/(confirm|dismiss)$/.test(path) && method === 'POST')
      return Promise.resolve({
        data: { suggestionId: path.split('/').slice(-2, -1)[0], defectId: 'd-9', attached: false, defect: defect('d-9', 'created', 'known') },
      })
    if (/\/mutes\/[^/]+$/.test(path) && method === 'DELETE') return Promise.resolve(undefined)
    if (/\/defects\/d-[a-z]+$/i.test(path) && method === 'GET')
      return Promise.resolve({
        data: {
          defect: [...openDefects, ...closedDefects].find((d) => d.id === path.split('/').pop()) ?? openDefects[0],
          links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
          occurrences: [{ resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 }],
          resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
        },
      })
    if (path.includes('/testcases/') && path.endsWith('/results')) return Promise.resolve(env([]))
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
  document.body.innerHTML = ''
})

async function mountDefects() {
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  mountedWrappers.push(wrapper)
  await flushPromises()
  return wrapper
}

/** the full fixture universe (2 open + 3 closed defects, 4 suggestions, 2 mutes) */
const UNIVERSE: UnifiedRow[] = buildUnifiedRows([...openDefects, ...closedDefects], suggestions, mutes)

const S = (parts: RegistryChip[]) => new Set(parts)

// ── U1: the composition matrix (the pure law, pinned exhaustively) ────────────

describe('the chip composition matrix (registryRows.ts)', () => {
  it('defect buckets: new|known open, fixed|verified|invalid closed', () => {
    expect(defectBucket('new')).toBe('open')
    expect(defectBucket('known')).toBe('open')
    expect(defectBucket('fixed')).toBe('closed')
    expect(defectBucket('verified')).toBe('closed')
    expect(defectBucket('invalid')).toBe('closed')
  })

  it('the full matrix: every chip set over the mixed universe ORs (owner round 3, item 6)', () => {
    const defects = UNIVERSE.filter((r) => r.kind === 'defect')
    const rows = (set: RegistryChip[]) => UNIVERSE.filter((r) => matchesChips(r, S(set)))
    // Total (the empty set): everything
    expect(rows([])).toHaveLength(11)
    // single chips: the whole-set selections (countForChip's own law)
    expect(rows(['open'])).toHaveLength(2) // the two open defects
    expect(rows(['closed'])).toHaveLength(3) // the three closed defects
    expect(rows(['queue'])).toHaveLength(4)
    expect(rows(['muted'])).toHaveLength(2)
    // Open+Closed = every defect (state chips union over defects)
    expect(rows(['open', 'closed'])).toHaveLength(5)
    expect(defects.every((d) => matchesChips(d, S(['open', 'closed'])))).toBe(true)
    // Queue+Muted = every suggestion and mute (kind chips union)
    expect(rows(['queue', 'muted'])).toHaveLength(6)
    // THE OWNER'S ASK (item 6, verbatim): "?status=open,queue should be
    // OR, show both" — open defects ∪ EVERY suggestion (the candidate
    // state never narrows a kind: the URL set unions, it never composes)
    expect(rows(['open', 'queue'])).toHaveLength(6)
    expect(
      rows(['open', 'queue']).map((r) => r.kind),
    ).toEqual(['defect', 'defect', 'queue', 'queue', 'queue', 'queue'])
    // Queue+Closed: closed defects ∪ every suggestion
    expect(rows(['closed', 'queue'])).toHaveLength(7)
    // Muted+Open: open defects ∪ every mute (driven AND manual — the
    // candidate-state narrowing is retired with the AND-composition)
    expect(rows(['open', 'muted'])).toHaveLength(4)
    // Muted+Closed: closed defects ∪ every mute — the old "provably
    // empty" composition is exactly what the owner's OR fixes
    expect(rows(['closed', 'muted'])).toHaveLength(5)
    // everything on: the union of all four whole sets = the universe
    expect(rows(['open', 'closed', 'queue', 'muted'])).toHaveLength(11)
  })

  it('an OR set never exceeds the sum of its whole-set badges (the union reads one truth)', () => {
    const rows = (set: RegistryChip[]) => UNIVERSE.filter((r) => matchesChips(r, S(set)))
    const badgeSum = (set: RegistryChip[]) =>
      set.reduce((n, c) => n + countForChip(UNIVERSE, c), 0)
    for (const set of ([['open', 'queue'], ['closed', 'muted'], ['open', 'closed', 'queue', 'muted']] as RegistryChip[][])) {
      expect(rows(set).length).toBeLessThanOrEqual(badgeSum(set))
    }
  })

  it('countForChip answers the chip\'s WHOLE-SET count (the badge + disable law, owner round 2026-11-10)', () => {
    const rows = UNIVERSE
    // the whole-set counts: the rows each chip ALONE selects — since
    // owner round 3 literally the OR unit (matchesChips({a,b}) selects
    // the union these counts measure)
    expect(countForChip(rows, 'open')).toBe(2)
    expect(countForChip(rows, 'closed')).toBe(3)
    expect(countForChip(rows, 'queue')).toBe(4)
    expect(countForChip(rows, 'muted')).toBe(2)
    // the counts are NOT facet-of-the-filter: with Muted active the
    // other badges keep their whole-set numbers (the owner\'s exact
    // rejection — selecting Open used to make Closed read 1 and
    // Suggested read 0)
    expect(countForChip(rows, 'closed')).toBe(3)
    expect(countForChip(rows, 'queue')).toBe(4)
    expect(countForChip(rows, 'open')).toBe(2)
    // a whole-set zero is the one honest disable (an empty universe
    // leg); an OR set selecting zero rows shows in the LIST, never in
    // the badges
    expect(countForChip(rows, 'muted')).toBe(2)
  })
})

// ── U1: the rendering — glyphs, tokens, chips over the mounted view ──────────

describe('the unified registry (mounted)', () => {
  it('the chips render with per-chip counts; Total sums the envelopes', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="status-total"] .chipbadge').text()).toBe('11')
    expect(w.find('[data-testid="status-open"] .chipbadge').text()).toBe('2')
    expect(w.find('[data-testid="status-closed"] .chipbadge').text()).toBe('3')
    expect(w.find('[data-testid="status-queue"] .chipbadge').text()).toBe('4')
    expect(w.find('[data-testid="status-muted"] .chipbadge').text()).toBe('2')
    // Total shows every kind in ONE list
    expect(w.findAll('li[data-defect]')).toHaveLength(5)
    expect(w.findAll('li[data-suggestion]')).toHaveLength(4)
    expect(w.findAll('li[data-mute]')).toHaveLength(2)
    w.unmount()
  })

  it('the glyph renders per kind and state: icon + label, never color alone', async () => {
    const w = await mountDefects()
    // every defect state has its glyph with its word (the accessible
    // name rides beside the icon; the exact display words are V3-B's
    // stateLabel surface, so the law here is icon + non-empty label)
    for (const state of ['new', 'known', 'fixed', 'verified', 'invalid']) {
      const g = w.find(`[data-testid="registry-list"] [data-glyph="${state}"]`)
      expect(g.exists()).toBe(true)
      expect(g.text().trim().length).toBeGreaterThan(0)
      expect(g.find('svg').exists()).toBe(true) // and the icon beside the label
    }
    // the kinds glyph too: queue (clock) and muted (bell-off) — the
    // label wording is V3-B's stateLabel surface, the LAW is the word
    const q = w.findAll('[data-glyph="queue"]')
    expect(q.length).toBe(4)
    expect(q[0]!.text().trim().length).toBeGreaterThan(0)
    expect(q[0]!.find('svg').exists()).toBe(true)
    const mu = w.findAll('[data-glyph="muted"]')
    expect(mu.length).toBe(2)
    expect(mu[0]!.text().trim().length).toBeGreaterThan(0)
    expect(mu[0]!.find('svg').exists()).toBe(true)
    // R5: the kind token (the V2 line 2) rides the row's title
    // attribute now — one line in the row, the full story on hover
    const title = (sel: string) => w.find(`${sel} .dopen`).attributes('title') ?? ''
    expect(title('[data-suggestion="sug-merge"]')).toContain('merge candidate')
    expect(title('[data-suggestion="sug-scope"]')).toContain('scope suggestion')
    expect(title('[data-suggestion="sug-verify"]')).toContain('verify suggestion')
    expect(title('[data-mute="mu-driven"]')).toContain('defect-driven')
    w.unmount()
  })

  it('Muted+Closed under the OR law: both sets show (the old provably-empty composition is item 6\'s fix); the badges keep their whole-set counts', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="status-muted"]').trigger('click')
    await flushPromises()
    // the owner's law (2026-11-10, item 4): a nonzero chip stays
    // clickable under any filter and its badge never narrows — Closed
    // reads its whole-set 3
    expect(w.find('[data-testid="status-closed"] .chipbadge').text()).toBe('3')
    expect(w.find('[data-testid="status-closed"]').attributes('disabled')).toBeUndefined()
    // the chips are SINGLE-SELECT (owner round 3, item 6): pressing
    // Closed REPLACES Muted — the URL holds one status, never a
    // compose. The deep-link list below carries the OR grammar.
    await w.find('[data-testid="status-closed"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="status-closed"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-muted"]').attributes('aria-pressed')).toBe('false')
    // closed defects only (the single-selection's whole set)
    expect(w.findAll('li[data-defect]')).toHaveLength(3)
    expect(w.findAll('li[data-mute]')).toHaveLength(0)
    w.unmount()
  })

  it('OWNER ROUND 3 item 6, verbatim: ?status=open,queue ORs — open defects AND every suggestion show, and every named chip renders pressed', async () => {
    routeQuery.status = 'open,queue'
    const w = await mountDefects()
    await flushPromises()
    // BOTH sets show: the two open defects + all four suggestions
    expect(w.findAll('li[data-defect]')).toHaveLength(2)
    expect(w.findAll('li[data-suggestion]')).toHaveLength(4)
    expect(w.findAll('li[data-mute]')).toHaveLength(0)
    // every chip the URL names renders pressed (the honest mirror of
    // the URL truth — "none pressed" would read Total over a filtered
    // list); Total renders unpressed
    expect(w.find('[data-testid="status-open"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-queue"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-total"]').attributes('aria-pressed')).toBe('false')
    // the first chip click COLLAPSES the list to that one status
    await w.find('[data-testid="status-open"]').trigger('click')
    await flushPromises()
    expect(w.findAll('li[data-defect]')).toHaveLength(2)
    expect(w.findAll('li[data-suggestion]')).toHaveLength(0)
    w.unmount()
  })

  it('the badges are whole-set numbers: they never narrow with another chip (the owner\'s exact rejection)', async () => {
    const w = await mountDefects()
    // from Total: the whole-set envelope totals
    expect(w.find('[data-testid="status-open"] .chipbadge').text()).toBe('2')
    expect(w.find('[data-testid="status-queue"] .chipbadge').text()).toBe('4')
    // queue on: the Open badge KEEPS its whole-set 2 (it used to read
    // the kind-scoped 1 — the facet-of-the-filter nonsense)
    await w.find('[data-testid="status-queue"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="status-open"] .chipbadge').text()).toBe('2')
    expect(w.find('[data-testid="status-closed"] .chipbadge').text()).toBe('3')
    w.unmount()
  })

  it('the merged list orders by the one sort menu across kinds', async () => {
    const w = await mountDefects()
    // default updated:desc — by each kind's last-touch value, ties by id
    const ids = () =>
      w.findAll('[data-testid="registry-list"] > li').map((li) =>
        li.attributes('data-defect') ?? li.attributes('data-suggestion') ?? li.attributes('data-mute'),
      )
    expect(ids()).toEqual([
      'd-known', // last touch now-5s
      'd-fixed', 'd-invalid', 'd-new', 'd-verified', // now-10s, id asc
      'sug-scope', // lastSeen now-30s
      'sug-verify', // now-40s
      'sug-merge', 'sug-plain', // now-60s, id asc
      'mu-manual', // createdAt now-80s
      'mu-driven', // now-90s
    ])
    // occurrences:desc mixes kinds too (the one menu serves every kind);
    // the pure derivation pins the law the DOM follows
    const byOcc = [...UNIVERSE].sort((a, b) => {
      const va = Number(sortValueOf(a, 'occurrences'))
      const vb = Number(sortValueOf(b, 'occurrences'))
      return va === vb ? (a.id < b.id ? -1 : 1) : vb - va
    })
    expect(byOcc.map((r) => r.id).slice(0, 3)).toEqual(['sug-scope', 'd-fixed', 'd-invalid'])
    // and the menu drives the DOM through the same key (the TorPopover
    // panel renders at body level)
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="registry-sort-occurrences"]') as HTMLElement).click()
    await flushPromises()
    expect(ids()[0]).toBe('sug-scope')
    w.unmount()
  })

  it('U2 primary verbs since V3-A: c confirms from the cursor (T0 fires, tiered opens ARMED); demute lives in the detail', async () => {
    const w = await mountDefects()
    // defects: no row verb in EITHER place the rows own (the state
    // actions live in the detail's action bar)
    expect(w.find('[data-defect="d-new"] [data-testid="queue-row-confirm"]').exists()).toBe(false)
    expect(w.find('[data-defect="d-new"] [data-testid="mute-row-demute"]').exists()).toBe(false)
    // the plain suggestion: one occurrence, T0 — `c` fires it straight
    await w.find('[data-suggestion="sug-plain"] .dopen').trigger('focus')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'c' }))
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/triage/queue/sug-plain/confirm'))).toBe(true)
    // the merge candidate: `c` opens its detail with the strip ARMED
    // (the tier states its consequence before the verb fires)
    await w.find('[data-suggestion="sug-merge"] .dopen').trigger('focus')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'c' }))
    await flushPromises()
    expect(w.find('[data-testid="queue-merge-strip"]').exists()).toBe(true)
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/triage/queue/sug-merge/confirm'))).toBe(false)
    // the verify row's detail verb is Verify (the header's primary)
    await w.find('[data-suggestion="sug-verify"] .dopen').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="triage-confirm"]').text()).toBe('Verify')
    // the mute row demutes from its detail (T0, optimistic)
    await w.find('[data-mute="mu-driven"] .dopen').trigger('click')
    await flushPromises()
    await w.find('[data-testid="mute-demute"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/mutes/mu-driven'))).toBe(true)
    expect(toastsOf(w).some((t) => t.text.includes('Demuted'))).toBe(true)
    w.unmount()
  })

  it('U2: a tiered creating suggestion (occurrences > 1) opens armed, never fires blind', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      const state = opts?.params?.state
      if (path.endsWith('/triage/queue') && method === 'GET')
        return Promise.resolve(env([
          { ...suggestions[0]!, id: 'sug-big', occurrences: 7 },
        ]))
      if (path.endsWith('/defects') && method === 'GET')
        return Promise.resolve(env(state === 'closed' ? [] : openDefects))
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[]))
      if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const w = await mountDefects()
    await w.find('[data-suggestion="sug-big"] .dopen').trigger('focus')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'c' }))
    await flushPromises()
    const strip = w.find('[data-testid="queue-confirm-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('• 7 failures attach now.')
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/triage/queue/sug-big/confirm'))).toBe(false)
    w.unmount()
  })

  it('U3: the overview facts line and the chips read the SAME totals', async () => {
    const w = await mountDefects()
    // same numbers, two surfaces (no double sources)
    expect(w.find('[data-testid="ov-open"] .fv').text()).toBe(w.find('[data-testid="status-open"] .chipbadge').text())
    expect(w.find('[data-testid="ov-closed"] .fv').text()).toBe(w.find('[data-testid="status-closed"] .chipbadge').text())
    expect(w.find('[data-testid="ov-queue"] .fv').text()).toBe(w.find('[data-testid="status-queue"] .chipbadge').text())
    expect(w.find('[data-testid="ov-mutes"] .fv').text()).toBe(w.find('[data-testid="status-muted"] .chipbadge').text())
    // and a stat click selects the chip it counts
    await w.find('[data-testid="ov-queue"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="status-queue"]').attributes('aria-pressed')).toBe('true')
    w.unmount()
  })

  it('review: a kind chip never empties the overview (defects still exist, the pane must say so)', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="status-queue"]').trigger('click')
    await flushPromises()
    // the list is kind-scoped, but the overview's "latest defects" is
    // defect truth: it follows the STATE chips only
    expect(w.find('[data-testid="ov-latest-empty"]').exists()).toBe(false)
    expect(w.find('[data-testid="ov-defect-d-new"]').exists()).toBe(true)
    w.unmount()
  })

  it('review: Demute moves the Muted badge and the Total with it (no stale envelope total)', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="status-muted"] .chipbadge').text()).toBe('2')
    await w.find('[data-mute="mu-driven"] .dopen').trigger('click')
    await flushPromises()
    await w.find('[data-testid="mute-demute"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="status-muted"] .chipbadge').text()).toBe('1')
    expect(w.find('[data-testid="status-total"] .chipbadge').text()).toBe('10')
    w.unmount()
  })

  it('review: a selection the chips hide never reaches a bulk call (rows leave the selection with the view)', async () => {
    const w = await mountDefects()
    await w.find('[data-suggestion="sug-plain"] input[type="checkbox"]').setValue(true)
    expect(w.find('[data-testid="bulk-bar"]').exists()).toBe(true)
    // the Open chip hides every suggestion: the hidden row must not stay selected
    await w.find('[data-testid="status-open"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="bulk-bar"]').exists()).toBe(false)
    w.unmount()
  })

  it('the queueVerb derivation (the tier label law)', () => {
    expect(queueVerb(suggestions[0]!)).toBe('Confirm')
    expect(queueVerb(suggestions[1]!)).toBe('Merge')
    expect(queueVerb(suggestions[2]!)).toBe('Confirm') // scope: plain confirm
    expect(queueVerb(suggestions[3]!)).toBe('Verify')
  })

  it('rowStatus names the glyph per kind (the status the chip set filters)', () => {
    expect(rowStatus(UNIVERSE[0]!)).toBe('new')
    const q = UNIVERSE.find((r) => r.kind === 'queue')!
    expect(rowStatus(q)).toBe('queue')
    const m = UNIVERSE.find((r) => r.kind === 'mute')!
    expect(rowStatus(m)).toBe('muted')
  })
})

// ── the registry bulk MERGE verb (add-triage-fingerprint-scope) ───────────────
//
// Ruling 3 + addendum 2: N selected defects, ONE Merge verb, the ATOMIC
// merge endpoint per non-survivor (occurrences carried); the queue's
// medium-tier candidates merge into their own candidates behind the
// always-T2 strip. Consequence-first copy, em-dash banned.

describe('the registry bulk MERGE verb', () => {
  it('three defects, one survivor: the strip lists every pick, the atomic endpoint runs per non-survivor', async () => {
    const w = await mountDefects()
    // select three defects (two open + one fixed, all mergeable states)
    for (const id of ['d-new', 'd-known', 'd-fixed']) {
      await w.find(`[data-defect="${id}"] input[type="checkbox"]`).setValue(true)
    }
    expect(w.find('[data-testid="bulk-merge"]').exists()).toBe(true)
    await w.find('[data-testid="bulk-merge"]').trigger('click')
    await flushPromises()
    const strip = w.find('[data-testid="bulk-merge-strip"]')
    expect(strip.exists()).toBe(true)
    // the consequence names the count before the verb fires
    expect(strip.text()).toContain('Pick the survivor')
    expect(strip.text()).toContain('The other 2 defects stop matching')
    // every selected defect is a survivor pick
    for (const id of ['d-new', 'd-known', 'd-fixed']) {
      expect(w.find(`[data-testid="bulk-survivor-${id}"]`).exists()).toBe(true)
    }
    // pick the survivor and confirm: TWO atomic merges, into the pick
    apiMock.mockImplementation((path: string, opts?: { method?: string; body?: Record<string, unknown>; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      if (/\/defects\/[^/]+\/merge$/.test(path) && method === 'POST')
        return Promise.resolve({ data: { defect: openDefects[0], source: closedDefects[0], broadened: true, detached: 1, absorbed: 0 } })
      if (path.endsWith('/defects') && method === 'GET') return Promise.resolve(env(openDefects))
      // the queue endpoint answers state=dismissed with the DISMISSED
      // set only (the S3 second feed)
      if (path.endsWith('/triage/queue') && method === 'GET')
        return Promise.resolve(env(opts?.params?.state === 'dismissed' ? [] : suggestions))
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env(mutes))
      if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    await w.find('[data-testid="bulk-survivor-d-known"]').setValue(true)
    await w.find('[data-testid="bulk-merge-confirm"]').trigger('click')
    await flushPromises()
    const merges = apiMock.mock.calls.filter(
      (c) => String(c[0]).endsWith('/merge') && (c[1] as { method?: string })?.method === 'POST',
    )
    expect(merges).toHaveLength(2)
    const intoTargets = merges.map((c) => (c[1] as { body?: { into?: string } }).body?.into)
    expect(intoTargets).toEqual(['d-known', 'd-known'])
    const mergedIds = merges.map((c) => String(c[0]).split('/').slice(-2, -1)[0]).sort()
    expect(mergedIds).toEqual(['d-fixed', 'd-new'])
    // consequence-first toast, no em-dash anywhere: a fact the component
    // publishes after the POSTs resolved, awaited (the stable-fact shape,
    // helpers/stableFact.ts; the instant read flaked under load in this
    // lane's continuation run, the same class as defectsWorkflows' read)
    await waitForFact('the "Merged 2 defects" toast in the store', () => {
      const toast = toastsOf(w).find((t) => t.text.includes('Merged 2 defects'))
      expect(toast?.text).toContain('occurrences carried')
      expect(toast?.text).not.toContain('—')
    })
    w.unmount()
  })

  it('queue Merge: medium-tier selections merge into their own candidates behind the strip', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      if (path.endsWith('/triage/queue') && method === 'GET') {
        // the dismissed set is empty (the S3 second feed): answering the
        // full queue here double-listed every suggestion
        if (opts?.params?.state === 'dismissed') return Promise.resolve(env([]))
        return Promise.resolve(env([
          { ...suggestions[1]!, id: 'sug-m1' },
          { ...suggestions[1]!, id: 'sug-m2', defectId: 'd-known' },
        ]))
      }
      if (path.endsWith('/defects') && method === 'GET')
        return Promise.resolve(env(method === 'GET' && path.includes('state=closed') ? [] : openDefects))
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[]))
      if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
      if (/\/triage\/queue\/[^/]+\/confirm$/.test(path) && method === 'POST')
        return Promise.resolve({ data: { suggestionId: 'x', defectId: 'd-new', attached: true } })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const w = await mountDefects()
    for (const id of ['sug-m1', 'sug-m2']) {
      await w.find(`[data-suggestion="${id}"] input[type="checkbox"]`).setValue(true)
    }
    expect(w.find('[data-testid="queue-bulk-merge"]').exists()).toBe(true)
    await w.find('[data-testid="queue-bulk-merge"]').trigger('click')
    await flushPromises()
    // merges are ALWAYS T2: the strip states the consequence first
    const strip = w.find('[data-testid="queue-merge-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Merge 2 suggestions')
    expect(strip.text()).toContain('No fingerprint is rewritten')
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/confirm'))).toBe(false)
    await w.find('[data-testid="queue-merge-confirm-verb"]').trigger('click')
    await flushPromises()
    const confirms = apiMock.mock.calls.filter(
      (c) => /\/triage\/queue\/[^/]+\/confirm$/.test(String(c[0])) && (c[1] as { method?: string })?.method === 'POST',
    )
    expect(confirms.map((c) => String(c[0]).split('/').slice(-2, -1)[0]).sort()).toEqual(['sug-m1', 'sug-m2'])
    // the toast is a fact the component publishes after the POSTs
    // resolved: awaited (the stable-fact shape), never read at an instant
    await waitForFact('the merged toast in the store', () => {
      expect(toastsOf(w).some((t) => t.text.includes('Merged 2 suggestions'))).toBe(true)
    })
    w.unmount()
  })

  it('a mixed-tier queue selection refuses Merge honestly (Confirm covers the rest)', async () => {
    const w = await mountDefects()
    await w.find('[data-suggestion="sug-merge"] input[type="checkbox"]').setValue(true)
    await w.find('[data-suggestion="sug-plain"] input[type="checkbox"]').setValue(true)
    expect(w.find('[data-testid="queue-bulk-merge"]').exists()).toBe(false)
    expect(w.find('[data-testid="queue-bulk-confirm"]').exists()).toBe(true)
    w.unmount()
  })
})

// ── the signature card's root-cause surface (ruling 3 + addendum 2) ─────────
