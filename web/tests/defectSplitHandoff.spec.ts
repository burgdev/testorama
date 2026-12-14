/**
 * The D4↔D3 seam test (openspec add-defect-view-refactoring, the D4
 * review's ONE blocker — the cross-lane join neither lane could build
 * alone): the compare rail's "Split selected off…" pin actually lands.
 *
 *   pin         DefectCompareView pins the selected MATCH occurrences
 *               (full rows — a pinned rid can sit outside the detail's
 *               recent-50 occurrence window) and routes to ?tab=pattern
 *   consume     PatternTab takes the pin on mount (take-once): the
 *               strip above the editor lists the rids (short ids +
 *               remove), and the editor's preview corpus LEADS with the
 *               pinned occurrences — their documents fetch into the
 *               preview set, so the triager sees exactly what would
 *               detach
 *   take-once   the mount that consumed the pin is the only one that
 *               shows it: a second mount gets nothing
 *   stale pin   a pin for ANOTHER defect is dropped when this defect's
 *               pattern tab mounts (its addressee lost the route);
 *               nothing lingers for a later mount
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import DefectView from '@/components/defects/DefectView.vue'
import {
  peekSplitHandoff,
  pinSplitOccurrences,
  takeSplitHandoff,
} from '@/components/defects/compare/splitHandoff'
import type { SignatureDefect } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

// the reactive route stub: the seam mounts the detail ALREADY on
// ?tab=pattern (the compare view routes there after pinning)
const routeState = reactive({
  params: { project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: vi.fn(), push: vi.fn() }),
}))

const now = Date.now()

// distinct 8-char short ids (the strip's chips slice(0,8))
const OLD_RID = 'res-old-0000000000000000000009'
const MID_RID = 'res-mid-0000000000000000000002'
const NEW_RID = 'res-new-0000000000000000000001'

const d1: SignatureDefect = {
  id: 'd1',
  projectId: 'p1',
  title: 'login 500s',
  state: 'new',
  category: 'assert',
  createdBy: 'tester',
  createdAt: now - 100_000,
  updatedAt: now - 10_000,
  occurrences: 3,
  lastOccurrenceAt: now - 20_000,
  caseCount: 1,
  matchSource: 'computed',
  signature: {
    status: 'failed',
    message: ['expected ok got card_declined'],
    trace: ['at shoptests.checkout (shop.spec.ts:<n>)'],
  },
  generatedPattern: {
    message: '(?i)expected\\s+ok\\s+got\\s+card_declined',
    trace: '(?i)at\\s+shoptests\\.checkout',
  },
  message: "expected 'OK' got 'CARD_DECLINED'",
} as SignatureDefect

/** the DETAIL's occurrences: only the two most recent (the server caps
 *  GetDefect at 50 newest — OLD_RID is deliberately outside the window:
 *  its preview row can only exist because the pin carries its own
 *  testrunId) */
function detailBody() {
  return {
    data: {
      defect: d1,
      links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
      occurrences: [
        { resultId: NEW_RID, caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 10_000 },
        { resultId: MID_RID, caseId: 'case-1', testrunId: 'run-2', status: 'failed', createdAt: now - 50_000 },
      ],
      mutes: [],
      resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
    },
  }
}

/** the per-result document payload (failure text per rid) */
const docs: Record<string, { message: string; trace: string }> = {
  [OLD_RID]: { message: "expected 'OK' got 'CARD_DECLINED'", trace: 'at shoptests.checkout (shop.spec.ts:1)' },
  [MID_RID]: { message: "expected 'OK' got 'CARD_DECLINED'", trace: 'at shoptests.regression (other.spec.ts:9)' },
  [NEW_RID]: { message: "expected 'OK' got 'CARD_DECLINED'", trace: 'at shoptests.checkout (shop.spec.ts:2)' },
}

/** the compare rail's pin: the two selected matches, oldest first */
function pinD1() {
  pinSplitOccurrences('d1', [
    { resultId: OLD_RID, caseId: 'case-1', testrunId: 'run-9', status: 'failed', createdAt: now - 90_000 },
    { resultId: MID_RID, caseId: 'case-1', testrunId: 'run-2', status: 'failed', createdAt: now - 50_000 },
  ])
}

function docCalls(rid: string): number {
  return apiMock.mock.calls.filter(
    (c) => String(c[0]).endsWith(`/results/${rid}/document`),
  ).length
}

async function mountDetail(defectId = 'd1') {
  const pinia = createPinia()
  setActivePinia(pinia)
  routeState.params = { project: 'p1' }
  // a v1 tab name: the mount migrates it to the v2 home (signature)
  routeState.query = { tab: 'pattern' }
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId,
      rows: [d1],
      full: false,
      pagerText: '1 / 1',
      pagerIndex: 0,
      rowCount: 1,
    },
    global: { plugins: [pinia] },
    attachTo: document.body,
  })
  // detail fetch → PatternTab mount → the editor's corpus doc fetches
  await flushPromises()
  await flushPromises()
  return w
}

/** the live preview evaluates on a 250ms debounce: let it fire */
const settleDebounce = () => new Promise((r) => setTimeout(r, 320))

const previewRowIds = (w: Awaited<ReturnType<typeof mountDetail>>) =>
  w
    .findAll('[data-testid="browser-preview-rows"] .pat-row')
    .map((r) => r.attributes('data-testid')!.replace('browser-preview-row-', ''))

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') return Promise.resolve(detailBody())
    if (/\/results\/[^/]+\/document$/.test(path) && method === 'GET') {
      const rid = path.split('/').slice(-2, -1)[0]!
      return Promise.resolve({ error: docs[rid] ?? { message: '', trace: '' } })
    }
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  // never leak a pin into the next test (the module state is app-global)
  takeSplitHandoff('d1')
  takeSplitHandoff('d2')
})

describe('the D4↔D3 seam: the split pin lands on the Pattern tab', () => {
  it('the strip renders with the rids and the preview corpus LEADS with the pinned occurrences', async () => {
    pinD1()
    const w = await mountDetail()
    await settleDebounce()

    // the strip: count + short ids + the full rid in the title
    const strip = w.find('[data-testid="split-pin-strip"]')
    expect(strip.exists()).toBe(true)
    expect(w.find('[data-testid="split-pin-count"]').text()).toBe('2 occurrences pinned for split')
    const oldChip = w.find(`[data-testid="split-pin-rid-${OLD_RID}"]`)
    expect(oldChip.exists()).toBe(true)
    expect(oldChip.attributes('title')).toBe(OLD_RID)
    expect(oldChip.text()).toContain(OLD_RID.slice(0, 8))
    expect(w.find(`[data-testid="split-pin-rid-${MID_RID}"]`).exists()).toBe(true)
    expect(w.find(`[data-testid="split-pin-remove-${OLD_RID}"]`).exists()).toBe(true)

    // the corpus: the pinned docs FETCHED into the preview set — even
    // OLD_RID, which is outside the detail's occurrence window (its
    // testrunId came from the pin, not the detail)
    expect(docCalls(OLD_RID)).toBe(1)
    expect(docCalls(MID_RID)).toBe(1)
    expect(previewRowIds(w)).toEqual([OLD_RID, MID_RID, NEW_RID])
    // the pinned rows carry the split mark; the unpinned does not
    expect(w.find(`[data-testid="browser-preview-row-${OLD_RID}"] [data-testid="browser-preview-splitmark"]`).exists()).toBe(true)
    expect(w.find(`[data-testid="browser-preview-row-${MID_RID}"] [data-testid="browser-preview-splitmark"]`).exists()).toBe(true)
    expect(w.find(`[data-testid="browser-preview-row-${NEW_RID}"] [data-testid="browser-preview-splitmark"]`).exists()).toBe(false)
    expect(w.find('[data-testid="browser-preview"]').text()).toContain('2 pinned for split first')
    w.unmount()
  })

  it('a strip remove updates the strip AND the corpus live (no re-fetch of the removed doc)', async () => {
    pinD1()
    const w = await mountDetail()
    await settleDebounce()

    await w.find(`[data-testid="split-pin-remove-${OLD_RID}"]`).trigger('click')
    await flushPromises()
    await settleDebounce()

    expect(w.find('[data-testid="split-pin-count"]').text()).toBe('1 occurrence pinned for split')
    expect(w.find(`[data-testid="split-pin-rid-${OLD_RID}"]`).exists()).toBe(false)
    expect(w.find(`[data-testid="split-pin-rid-${MID_RID}"]`).exists()).toBe(true)
    // the removed occurrence left the corpus; its document is NOT fetched again
    expect(docCalls(OLD_RID)).toBe(1)
    expect(previewRowIds(w)).toEqual([MID_RID, NEW_RID])
    w.unmount()
  })

  it('take-once: the mount that consumed the pin is the only one that shows it', async () => {
    pinD1()
    const w = await mountDetail()
    await settleDebounce()
    expect(w.find('[data-testid="split-pin-strip"]').exists()).toBe(true)
    w.unmount()

    // the pin is spent: a second mount gets nothing (and nothing lingers)
    const w2 = await mountDetail()
    await settleDebounce()
    expect(w2.find('[data-testid="split-pin-strip"]').exists()).toBe(false)
    expect(peekSplitHandoff()).toBeNull()
    expect(previewRowIds(w2)).toEqual([NEW_RID, MID_RID]) // plain newest-first again
    w2.unmount()
  })

  it('a pin for ANOTHER defect is dropped when this defect\'s pattern tab mounts (the stale-pin rule)', async () => {
    pinSplitOccurrences('d2', [
      { resultId: OLD_RID, caseId: 'case-1', testrunId: 'run-9', status: 'failed', createdAt: now - 90_000 },
    ])
    const w = await mountDetail('d1')
    await settleDebounce()
    // not ours to consume — and it never lingers for a later mount
    expect(w.find('[data-testid="split-pin-strip"]').exists()).toBe(false)
    expect(peekSplitHandoff()).toBeNull()
    w.unmount()
  })
})
