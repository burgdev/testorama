/**
 * The compact compare laws (openspec fix-b1b-musts):
 *
 * B1B-02 (should, FABLE-DECIDED): the compare properties diff at 390
 * clipped BASE/CURRENT values mid-chip with no hover to reach them
 * (touch has no hover). The ruling: at compact each changed property
 * renders as two FULL-WIDTH labelled rows (BASE / CURRENT prefixes),
 * wrapping with overflow-wrap: anywhere — never truncating mid-value.
 * The wide layout stays side-by-side (the awesome report has no
 * compare surface: no parity constraint).
 *
 * B1B-06 (nice): at compact, zero-count transition chips hid nothing
 * but noise — nine chips wrapped to three rows before any content.
 * At compact zero-count class chips drop out; Changed and All always
 * stay; a non-zero class stays.
 *
 * Source-scan law (jsdom cannot lay out — treeStylesRevival): the
 * @media rules are asserted against the stylesheet source at the
 * BLOCK-0 tier lines only (640/1023), the wiring by mounting.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob(['base line\n'])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail } from '@/api/types'
import type { CompareEnvelope, ComparePairW } from '@/components/report/compare/comparePage'
const CompareSection = (await import('@/components/report/CompareSection.vue')).default
const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const View = (await import('@/views/TestRunCompareView.vue')).default
const apiMock = vi.mocked((await import('@/api/client')).api)

const side = (rid: string, status: string, duration: number) => ({ rid, status, duration })
const pair = (
  caseId: string,
  transition: ComparePairW['transition'],
  base: ReturnType<typeof side> | undefined,
  current: ReturnType<typeof side> | undefined,
): ComparePairW => ({
  caseId,
  stableKey: `sk-${caseId}`,
  base,
  current,
  transition,
  changed: transition !== 'unchanged',
})

/** the pairing fixture: newly-failing + unchanged only — fixed,
 * content-changed, added, removed all count ZERO (the chips the
 * compact law drops); Changed = 1, total = 3 */
const PAIRS: ComparePairW[] = [
  pair('case-nf', 'newly-failing', side('b-nf', 'passed', 400), side('c-nf', 'failed', 900)),
  pair('case-uc1', 'unchanged', side('b-uc1', 'passed', 250), side('c-uc1', 'passed', 250)),
  pair('case-uc2', 'unchanged', side('b-uc2', 'failed', 640), side('c-uc2', 'failed', 640)),
]
const ENV: CompareEnvelope = {
  data: PAIRS,
  page: { limit: 200, total: 3 },
  links: { next: '' },
  delta: { newlyFailing: 1, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 2, added: 0, removed: 0 },
  base: { id: 'r-prev', resolved: 'default', policy: 'branch' },
  current: { id: 'r-cur' },
}

const SECTION_SRC = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'report', 'CompareSection.vue'), 'utf8')
const styleBlock = SECTION_SRC.slice(SECTION_SRC.indexOf('<style'), SECTION_SRC.indexOf('</style>'))

const baseDoc = (over: Partial<ResultDetail>): ResultDetail => ({
  id: 'r1',
  name: 'test_x',
  fullName: 'test_demo#test_x',
  status: 'passed',
  start: 100, stop: 105, duration: 5,
  labels: [], groupedLabels: {},
  parameters: [], links: [],
  steps: [], setup: [], teardown: [],
  error: {},
  history: [], retries: [], breadcrumbs: [],
  attachments: [],
  ...over,
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('B1B-02 — the compact properties stack (FABLE-DECIDED)', () => {
  it('the compact tier exists at the 640 tier line and ONLY there (the Block-0 media law)', () => {
    const medias = [...SECTION_SRC.matchAll(/@media \(([^)]+)\)/g)].map((m) => m[1])
    expect(medias).toContain('max-width: 640px')
    // no off-tier width ever (token-lint law, pinned here for the stack);
    // a touch floor stands on the pointer's media, which is no width line
    // (openspec fix-touch-floors)
    for (const m of medias) {
      expect(m).toMatch(/max-width: (640|1023)px|prefers-reduced-motion|pointer: coarse/)
    }
  })

  it('at compact the grid stacks: one column, the side labels ride each value row', () => {
    const i = styleBlock.indexOf('@media (max-width: 640px)')
    expect(i).toBeGreaterThanOrEqual(0)
    const block = styleBlock.slice(i, i + 1600)
    // one column: the two values stop competing for width
    expect(block).toContain('grid-template-columns: 1fr')
    // the per-row BASE/CURRENT label renders from the cell's data attr
    expect(block).toContain('attr(data-side-label)')
    // no mid-value truncation: values wrap anywhere, chips stop clipping
    expect(block).toContain('overflow-wrap: anywhere')
    // the side-by-side column divider does not run through stacked rows
    expect(block).not.toContain('minmax(96px, 140px) 1fr 1fr')
  })

  it('the wide law is unchanged: the three-column side-by-side grid stays', () => {
    expect(styleBlock).toContain('grid-template-columns: minmax(96px, 140px) 1fr 1fr')
  })

  it('the value cells carry their side labels as data (the stack reads Base/Current, the caller\'s words)', () => {
    const w = mount(CompareSection, {
      props: {
        title: 'Properties',
        left: baseDoc({ labels: [{ name: 'milestone', value: '587363-main-long-value-that-once-clipped' }] }),
        right: baseDoc({ labels: [{ name: 'milestone', value: '588752-main-long-value-that-once-clipped' }] }),
        diffType: 'properties',
        sideLabels: ['Base', 'Current'],
      },
    })
    const vals = w.findAll('.prop-val')
    expect(vals.map((v) => v.attributes('data-side-label'))).toEqual(['Base', 'Current'])
    // the full value text renders (never a mid-value cut)
    expect(w.text()).toContain('587363-main-long-value-that-once-clipped')
    expect(w.text()).toContain('588752-main-long-value-that-once-clipped')
    w.unmount()
  })
})

describe('B1B-06 — the compact strip drops zero-count class chips', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    Element.prototype.scrollTo = () => {}
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = String(url)
      if (u.includes('/compare')) return ENV
      if (u.includes('/testruns/r-cur') || u.includes('/testruns/r-prev')) {
        return { data: { id: u.includes('r-cur') ? 'r-cur' : 'r-prev', projectId: 'demo', lifecycle: 'finished', verdict: 'passed', title: 't', externalRef: 'ref', createdAt: 1, startedAt: 1, resultSeq: 1, counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 }, properties: {} } }
      }
      return { data: [], page: { limit: 200, total: 0 } }
    })
  })

  /** the compact stub: every query reports matches for ≤640 only */
  function stubCompact() {
    vi.stubGlobal('matchMedia', vi.fn().mockImplementation((q: string) => ({
      matches: q.includes('max-width: 640px'),
      media: q,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
      dispatchEvent: () => false,
    })))
  }

  async function mountView() {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/testruns/r-cur/compare')
    const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    return w
  }

  it('compact: zero-count classes drop out; Changed, All, and non-zero classes stay', async () => {
    stubCompact()
    const w = await mountView()
    const tids = w.findAll('[data-testid^="cmp-delta-"]').map((c) => c.attributes('data-testid'))
    expect(tids).toContain('cmp-delta-changed')
    expect(tids).toContain('cmp-delta-all')
    // newly-failing (1) and unchanged (2) are non-zero: they stay
    expect(tids).toContain('cmp-delta-newly-failing')
    expect(tids).toContain('cmp-delta-unchanged')
    // the zero-count classes are exactly what drops out
    expect(tids).not.toContain('cmp-delta-fixed')
    expect(tids).not.toContain('cmp-delta-removed')
    expect(tids).not.toContain('cmp-delta-content-changed')
    w.unmount()
    vi.unstubAllGlobals()
  })

  it('wide: the full strip stays (every class chip renders, zero or not)', async () => {
    const w = await mountView()
    const tids = w.findAll('[data-testid^="cmp-delta-"]').map((c) => c.attributes('data-testid'))
    expect(tids).toContain('cmp-delta-changed')
    expect(tids).toContain('cmp-delta-fixed')
    expect(tids).toContain('cmp-delta-removed')
    expect(tids).toContain('cmp-delta-content-changed')
    expect(tids).toContain('cmp-delta-unchanged')
    w.unmount()
  })
})
