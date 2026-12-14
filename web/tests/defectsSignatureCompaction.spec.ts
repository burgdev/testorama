/**
 * The V3-C Signature compaction (DESIGN-DETAIL-V3 §4 + §2,
 * add-defect-view-refactoring): the four-section anatomy, the ONE
 * error renderer everywhere, and the single-renderer/no-fork gates.
 *
 *   §4.2  Matching on (one sentence + the source chip) → Matching key
 *         (the ONE Labels grid: 140px keys, the window tags in the KEY
 *         column, the fingerprint + Copy, the noise-removed row) →
 *         Sample (ResultErrorBlock) → Same root cause (36px rows) →
 *         the Pattern override DISCLOSURE (Q4)
 *   §2    exactly the report's error component: the defect surfaces
 *         render ResultErrorBlock, never a TracebackView of their own
 *   §9    the single-renderer gate as a source scan: no TracebackView
 *         import under components/defects/**, no .s-raw-block /
 *         .s-line.frame fork, no uppercase small caps in the tabs
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import DefectView from '@/components/defects/DefectView.vue'
import type { Mute } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routeState = reactive({
  params: { project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: vi.fn(), push: vi.fn() }),
}))

const now = Date.now()

const D1: SignatureDefect = {
  id: 'd1',
  projectId: 'p1',
  title: 'login 500s',
  state: 'known',
  category: 'product',
  createdBy: 'tester',
  createdAt: now - 100_000,
  updatedAt: now - 10_000,
  occurrences: 4,
  lastOccurrenceAt: now - 20_000,
  caseCount: 1,
  fingerprint: 'fp_abcdef0123456789abcdef0123456789',
  message: 'expected 200, got 500',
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
  generatedPattern: {
    message: '(?i)expected\\s+200,\\s+got\\s+<n>',
    trace: '(?i)tests/shoptests/test_login\\.py:\\d+',
  },
} as SignatureDefect

function detailBody() {
  return {
    data: {
      defect: D1,
      links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
      occurrences: [
        { resultId: 'rid-new', caseId: 'case-1', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', status: 'failed', createdAt: now - 10_000 },
      ],
      mutes: [] as Mute[],
      resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'project', fields: {} },
      rootCauseGroup: {
        key: 'rc_key',
        defects: [{ id: 'd2', title: 'login 502s', state: 'new', occurrences: 14, caseCount: 3 }],
        defectTotal: 1,
        openSuggestions: 0,
        openSuggestionOccurrences: 0,
      },
    },
  }
}

beforeEach(() => {
  apiMock.mockReset()
  routeState.query = {}
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
    const method = opts?.method ?? 'GET'
    if (path.endsWith('/defects/d1') && method === 'GET') return Promise.resolve(detailBody())
    if (path.endsWith('/defects/d1/issues')) return Promise.resolve({ data: { issues: [] } })
    if (path.endsWith('/defects/d1/timeline')) return Promise.resolve({ data: [] })
    if (path.endsWith('/projects/p1/trackers')) return Promise.resolve({ data: { trackers: [] } })
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({
        error: { message: 'expected 200, got 500', trace: 'at shoptests.test_login (login.spec.ts:41)\nat lib.http.client_get (http.py:88)' },
      })
    if (path.endsWith('/occurrences') && method === 'GET')
      return Promise.resolve({
        data: [
          { resultId: 'rid-new', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', caseId: 'case-1', caseName: 'test_login_ok', runTitle: 'nightly #31', createdAt: now - 10_000 },
        ],
      })
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

async function mountView(props: Partial<InstanceType<typeof DefectView>['$props']> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId: 'd1',
      rows: [D1],
      full: false,
      pagerText: '1 / 1',
      pagerIndex: 0,
      rowCount: 1,
      ...props,
    },
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await flushPromises()
  return w
}

async function openSignature(w: Awaited<ReturnType<typeof mountView>>) {
  await w.find('[data-testid="detail-tab-signature"]').trigger('click')
  await flushPromises()
  await flushPromises()
  return w.find('[data-testid="signature-tab"]')
}

// ══ the single-renderer gate (§9, as a source scan) ═══════════════════

/** every .vue/.ts source under components/defects (recursive) */
function defectSources(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...defectSources(p))
    else if (/\.(vue|ts)$/.test(name)) out.push(readFileSync(p, 'utf8'))
  }
  return out
}

describe('the single-renderer gate (V3 §2 + §9)', () => {
  it('no defect surface imports TracebackView; only ResultErrorBlock renders errors', () => {
    const sources = defectSources(join(import.meta.dirname, '..', 'src', 'components', 'defects'))
    expect(sources.length).toBeGreaterThan(5)
    const offenders = sources.filter((s) => s.includes("from '@/components/report/TracebackView"))
    expect(offenders).toEqual([])
    const consumers = sources.filter((s) => s.includes('report/ResultErrorBlock'))
    expect(consumers.length).toBeGreaterThanOrEqual(4) // DefectView tabs: overview, signature, suggestion, runs, case results
  })

  it('the in-house raw-line fork is gone: no .s-raw-block, no .s-line.frame, no RAW_COLLAPSE', () => {
    const sources = defectSources(join(import.meta.dirname, '..', 'src', 'components', 'defects'))
    expect(sources.some((s) => s.includes('s-raw-block'))).toBe(false)
    expect(sources.some((s) => s.includes('s-line.frame'))).toBe(false)
    expect(sources.some((s) => s.includes('RAW_COLLAPSE'))).toBe(false)
  })

  it('no uppercase small caps anywhere in the tab surfaces (R12)', () => {
    const dir = join(import.meta.dirname, '..', 'src', 'components', 'defects', 'tabs')
    const sources = defectSources(dir)
    expect(sources.length).toBeGreaterThan(5)
    expect(sources.some((s) => s.includes('text-transform: uppercase'))).toBe(false)
  })
})

// ══ the four-section compaction (§4.2) ═══════════════════════════════

describe('the Signature compaction: four sections + a disclosure', () => {
  it('Matching on: the source chip + the ONE sentence (anchor + test case words)', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const sec = tab.find('[data-testid="signature-matching"]')
    expect(sec.find('[data-testid="pattern-source-chip"]').text()).toBe('computed')
    const text = sec.text()
    expect(text).toContain('Status, the first message line and the top 3 trace frames.')
    expect(text).toContain('Anchor: top (the project default).')
    expect(text).toContain('Test case not included.')
    w.unmount()
  })

  it('the Matching key grid: the merged sections, tags in the KEY column, fingerprint + noise', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const grid = tab.find('[data-testid="signature-matching-key"]')
    expect(grid.exists()).toBe(true)
    // the old two sections merged into the grid (folded, never lost)
    expect(tab.find('[data-testid="signature-inputs"]').exists()).toBe(false)
    expect(grid.text()).toContain('failed')
    expect(grid.text()).toContain('expected 200, got <n>')
    expect(grid.text()).toContain('tests/shoptests/test_login.py:41 test_login_ok')
    expect(grid.text()).toContain('lib/net/pool.py:301 pool_acquire')
    expect(grid.text()).toContain('fp_abcdef0123456789abcdef0123456789')
    expect(grid.find('[data-testid="signature-copy-fingerprint"]').exists()).toBe(true)
    expect(grid.text()).toContain('before hashing')
    // the [matching key] tag renders in the KEY column (the dt), not on
    // its own line: the dt owns it
    const entryDt = grid.findAll('dt').find((dt) => dt.text().includes('Entry frames'))
    expect(entryDt).toBeTruthy()
    expect(entryDt!.find('[data-testid="signature-window-tag-entry"]').exists()).toBe(true)
    const rootDt = grid.findAll('dt').find((dt) => dt.text().includes('Root-cause'))
    expect(rootDt!.find('[data-testid="signature-window-tag-root"]').attributes('title')).toContain(
      'info only, not the matching key',
    )
    w.unmount()
  })

  it('Sample: the report error block renders message + trace with the status tint', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const sec = tab.find('[data-testid="signature-raw"]')
    const block = sec.find('[data-testid="composed-error-block"]')
    expect(block.exists()).toBe(true)
    expect(block.classes()).toContain('err-failed')
    expect(block.text()).toContain('expected 200, got 500')
    // the trace opens on the message click (the report's own TrError
    // interaction — collapsed first, same anatomy by construction)
    await block.find('[data-testid="err-message"]').trigger('click')
    await flushPromises()
    expect(block.find('[data-testid="err-body"]').text()).toContain('at shoptests.test_login')
    w.unmount()
  })

  it('Same root cause: 36px single-line rows, the tag bar appears only when checked', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const row = tab.find('[data-testid="root-cause-row-d2"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('login 502s')
    expect(row.text()).toContain('14×')
    expect(row.find('[data-testid="root-cause-merge-here-d2"]').exists()).toBe(true)
    // the selection bar is absent until a row is checked (§4.3)
    expect(tab.find('[data-testid="root-cause-fast-merge"]').exists()).toBe(false)
    expect(tab.find('[data-testid="root-cause-merge-selected"]').exists()).toBe(false)
    await row.find('input[type="checkbox"]').setValue(true)
    expect(tab.find('[data-testid="root-cause-merge-selected"]').exists()).toBe(true)
    w.unmount()
  })

  it('the pattern override disclosure: closed by default, opens on the toggle and persists', async () => {
    const w = await mountView()
    const tab = await openSignature(w)
    const toggle = tab.find('[data-testid="pattern-disclosure-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(tab.find('[data-testid="pattern-msg-input"]').exists()).toBe(false)
    expect(sessionStorage.getItem('testorama.defects.patternOpen')).toBe(null)
    await toggle.trigger('click')
    await flushPromises()
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(tab.find('[data-testid="pattern-msg-input"]').exists()).toBe(true)
    // the open state persists per session (Q4)
    expect(sessionStorage.getItem('testorama.defects.patternOpen')).toBe('1')
    w.unmount()

    const w2 = await mountView()
    const tab2 = await openSignature(w2)
    expect(tab2.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(tab2.find('[data-testid="pattern-msg-input"]').exists()).toBe(true)
    w2.unmount()
  })

  it('the `e` key (openHint) and a broaden prefill auto-open the disclosure', async () => {
    const w = await mountView()
    await w.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    const tab = w.find('[data-testid="signature-tab"]')
    expect(tab.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('false')
    // the `e` key: the view's detailKey opens the pattern surface
    ;(w.vm as unknown as { detailKey(e: KeyboardEvent): boolean }).detailKey(new KeyboardEvent('keydown', { key: 'e' }))
    await flushPromises()
    expect(w.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('true')
    w.unmount()
    sessionStorage.clear()

    // a Broaden-pattern prefill lands with the disclosure open (the
    // view switches to Signature the moment the toast hands over)
    const w2 = await mountView({ patternPrefill: { message: '(?i)broad', trace: '' } })
    await w2.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    await flushPromises()
    expect(w2.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('true')
    w2.unmount()
  })

  it('the `m` and `e` keys WORK from the closed disclosure: the picker mounts open, the editor mounts focused (V3-C review must)', async () => {
    // `m` from closed: the disclosure opens AND the merge picker is
    // actually open (the hint arrived before the v-if mounted it)
    const w = await mountView()
    await w.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('false')
    ;(w.vm as unknown as { detailKey(e: KeyboardEvent): boolean }).detailKey(new KeyboardEvent('keydown', { key: 'm' }))
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('true')
    // the picker reached its OPEN state: the quiet "Merge into another
    // defect..." affordance is gone (this fixture has no other open defect,
    // so the open state is the honest no-candidates surface)
    expect(w.find('[data-testid="merge-open"]').exists()).toBe(false)
    expect(w.find('.dmerge-hint').exists()).toBe(true)
    w.unmount()
    sessionStorage.clear()

    // `e` from closed: the disclosure opens AND the message field took focus
    const w2 = await mountView()
    await w2.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    ;(w2.vm as unknown as { detailKey(e: KeyboardEvent): boolean }).detailKey(new KeyboardEvent('keydown', { key: 'e' }))
    await flushPromises()
    await flushPromises()
    expect(w2.find('[data-testid="pattern-disclosure-toggle"]').attributes('aria-expanded')).toBe('true')
    const input = w2.find('[data-testid="pattern-msg-input"]')
    expect(input.exists()).toBe(true)
    expect(input.element).toBe(document.activeElement)
    w2.unmount()
    sessionStorage.clear()
  })
})
