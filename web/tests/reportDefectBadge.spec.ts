/**
 * fix-defect-surfaces-2 task B: the history badge + the reusable
 * defect card. The owner, verbatim: "Maybe also add it to the history
 * as badge [(BUG ICON) dfc_01M7TM] use short defect id), on click show
 * defect tooltip (create a defect tooltip component)".
 *
 * The wire seam (task B-data): each case-history attempt carries
 * defects {id, state}[] (the batched occurrence fill). The badge law:
 * one badge per defect the RUN carried (the union over the run's
 * attempts, deduped by id); the badge reads the bug glyph + DFC-<last
 * 7> (AGENTS.md rule 9); the full id rides the badge title; the click
 * opens the card, which lazily fetches the defect and carries the
 * glyph, the title, the state word, the occurrence count and the deep
 * link.
 *
 * THE S3 PORT (add-design-system, the opus-review fix round's
 * blocker): DefectTooltip is gone — the card is TorEntityId
 * action="card" + the entity registry (components/entity). The
 * behaviour contract is unchanged and still pinned here: one badge
 * per defect, the click opens the card with the open link, the FAILED
 * fetch shows the short id AND the pair's state, and one card is open
 * at a time. S7 renamed the §3.7 aliases: the trigger is
 * entity-id-defect-<id>, the card entity-card (entity-card-open on
 * the open link) — one scheme for every kind.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail, ResultItem } from '@/api/types'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import { ENTITY_CARDS } from '@/components/ui/entityCards'
import { entityCardRegistry } from '@/components/entity/registry'
import { resetEntityFetchCacheForTests } from '@/components/entity/useEntityFetch'
// PRE-LOAD the lazy report route target (the tab's deep-link pushes onto it)
await import('@/views/TestRunReportView.vue')

const apiMock = vi.mocked((await import('@/api/client')).api)

const result: ResultItem = {
  id: 'r_cur', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_checkout_total',
}

// pi-lens-ignore: 2741
const doc: ResultDetail = {
  id: result.id, name: 'test_checkout_total', fullName: 'test_demo#test_checkout_total',
  status: 'failed', start: 100, stop: 105, duration: 5, historyId: 'h1',
  flaky: false, muted: false, known: false, isRetry: false, retry: false, retriesCount: 0,
  labels: [], groupedLabels: {}, parameters: [], links: [], steps: [], setup: [], teardown: [],
  attachments: [],
  error: { message: 'AssertionError: boom', trace: 'trace line' },
  history: [], retries: [], breadcrumbs: [],
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
}

/** the case-history wire WITH the defect badge pairs (task B-data's
 *  seam): run l1 carries TWO defects on its latest attempt; run lprior
 *  carries one defect on an EARLIER attempt of the same run (the union
 *  law) and a second one on its latest; run lclean carries none */
const histEnv = (defects = true) => ({
  data: [
    {
      ...result, id: 'r_cur', createdAt: 300,
      defects: defects
        ? [
            { id: 'dfc_01M7TM3S6ABC2DEF4GHI5JKLM', state: 'known' },
            { id: 'dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW', state: 'fixed' },
          ]
        : undefined,
      testrun: { id: 'l1', title: 'current run', lifecycle: 'finished', createdAt: 300 },
    },
    {
      ...result, id: 'r_prior_a', createdAt: 200, status: 'failed',
      defects: defects ? [{ id: 'dfc_01M7TMPRIORABCDEF0AAAAAAA', state: 'new' }] : undefined,
      testrun: { id: 'lprior', title: 'nightly #41', lifecycle: 'finished', createdAt: 200 },
    },
    {
      ...result, id: 'r_prior_b', createdAt: 190, status: 'passed', retryOf: 'r_prior_a',
      testrun: { id: 'lprior', title: 'nightly #41', lifecycle: 'finished', createdAt: 200 },
    },
    {
      ...result, id: 'r_clean', createdAt: 100, status: 'passed',
      testrun: { id: 'lclean', title: 'nightly #40', lifecycle: 'finished', createdAt: 100 },
    },
  ],
  page: { total: 4 },
})

const DEFECT_DETAIL = {
  data: {
    defect: {
      id: 'dfc_01M7TM3S6ABC2DEF4GHI5JKLM', projectId: 'demo',
      title: 'checkout total off by tax', state: 'known', category: 'product',
      createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 7,
    },
    links: [], occurrences: [], mutes: [],
  },
}

async function mountHistory(defects = true) {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const { createPinia } = await import('pinia')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/projects/demo/testruns/l1')
  const w = mount(ComposedResultDetail, {
    props: { project: 'demo', testrunId: 'l1', result },
    // ATTACHED: the card's Esc rides the layer stack's window capture
    // listener — a detached mount has no propagation path to window
    attachTo: document.body,
    global: {
      plugins: [createPinia(), router],
      // the app's provide (main.ts) — without it the ids degrade to
      // copy and the entity-id-defect-* scheme never renders
      provide: { [ENTITY_CARDS as symbol]: entityCardRegistry() },
    },
  })
  await flushPromises()
  apiMock.mockClear()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/document')) return doc
    if (u.includes('/testcases/') && u.includes('/results')) return histEnv(defects)
    if (u.includes('/defects/')) return DEFECT_DETAIL
    return { data: {} }
  })
  await w.find('[data-testid="detail-tab-history"]').trigger('click')
  await flushPromises()
  await new Promise((r) => setTimeout(r, 10))
  await flushPromises()
  return { w, router }
}

/** the S3 card mount: TorEntityId action="card" with the REAL registry
 *  (the entity-card seam, the DefectTooltip replacement) */
async function mountCard(id: string, state: string) {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/projects/demo/defects')
  const w = mount(TorEntityId, {
    props: { kind: 'defect', id, state, action: 'card', variant: 'chip', glyph: true, project: 'demo' },
    attachTo: document.body,
    global: { plugins: [router], provide: { [ENTITY_CARDS as symbol]: entityCardRegistry() } },
  })
  return { w, router }
}

beforeEach(() => {
  resetEntityFetchCacheForTests()
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/document')) return doc
    if (u.includes('/testcases/') && u.includes('/results')) return histEnv()
    if (u.includes('/defects/')) return DEFECT_DETAIL
    return { data: {} }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the history badge (task B, the DFC display law)', () => {
  it('renders one badge per defect the RUN carried: bug glyph + DFC-<last7>, the full id in the title; the union spans the run\'s attempts', async () => {
    const { w } = await mountHistory()
    const rowL1 = w.find('[data-testid="history-run-l1"]')
    expect(rowL1.exists()).toBe(true)
    // DFC- + last 7 (AGENTS.md rule 9): …GHI5JKLM reads DFC-HI5JKLM
    const b1 = rowL1.find('[data-testid="entity-id-defect-dfc_01M7TM3S6ABC2DEF4GHI5JKLM"]')
    expect(b1.exists()).toBe(true)
    expect(b1.text()).toContain('DFC-HI5JKLM')
    expect(b1.attributes('title')).toContain('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')
    expect(b1.attributes('title')).toContain('known')
    expect(rowL1.find('[data-testid="entity-id-defect-dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW"]').exists()).toBe(true)
    // lprior's badge is the UNION over its attempts: the defect rode the
    // EARLIER attempt (r_prior_a), the latest attempt passed — the run
    // still carries it
    const rowPrior = w.find('[data-testid="history-run-lprior"]')
    expect(rowPrior.find('[data-testid="entity-id-defect-dfc_01M7TMPRIORABCDEF0AAAAAAA"]').exists()).toBe(true)
    // a run with no defects carries no badge cluster at all
    expect(w.find('[data-testid="history-run-lclean"]').find('[data-testid="history-run-defects"]').exists()).toBe(false)
    w.unmount()
  })

  it('no defects on the wire renders no badges anywhere (the seam is additive)', async () => {
    const { w } = await mountHistory(false)
    expect(w.find('[data-testid="history-run-defects"]').exists()).toBe(false)
    w.unmount()
  })

  it('the click opens the card: it lazily fetches the defect and carries glyph, title, count and the deep link; Esc closes', async () => {
    const { w } = await mountHistory()
    const badge = w.find('[data-testid="entity-id-defect-dfc_01M7TM3S6ABC2DEF4GHI5JKLM"]')
    await badge.trigger('click')
    // the lazy chunk + the fetch: wait for the card's content
    await vi.waitFor(() => {
      const pop = document.body.querySelector('[data-testid="entity-card"]')
      expect(pop?.textContent).toContain('checkout total off by tax')
    })
    const pop = document.body.querySelector('[data-testid="entity-card"]')
    // the lazy fetch: exactly one /defects/{id} detail call, on open
    const detailCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/defects/dfc_01M7TM3S6ABC2DEF4GHI5JKLM'))
    expect(detailCalls).toHaveLength(1)
    expect(pop!.textContent).toContain('7 occurrence')
    // THE SHORT-ID LAW (refinement 3b): the visible line reads the
    // DFC short form; the LONG id rides the title attribute only
    expect(pop!.textContent).toContain('DFC-HI5JKLM')
    expect(pop!.textContent).not.toContain('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')
    expect(pop!.querySelector('[data-testid="entity-id-defect-dfc_01M7TM3S6ABC2DEF4GHI5JKLM"]')!.getAttribute('title')).toBe('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')
    // the state mark rides the card (the pill — its display word, not
    // the wire word) and the deep link opens Defects
    expect(pop!.querySelector('[data-testid="state-pill"]')).toBeTruthy()
    const open = pop!.querySelector('[data-testid="entity-card-open"]')
    expect(open).toBeTruthy()
    expect(open!.getAttribute('href')).toContain('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')
    // Esc closes and returns focus to the badge (the layer stack)
    await badge.trigger('keydown', { key: 'Escape' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 150))
    expect(document.body.querySelector('[data-testid="entity-card"]')).toBe(null)
    w.unmount()
  })
})

describe('the defect card (the DefectTooltip replacement, one card at a time)', () => {
  it('a failed fetch degrades honestly: the pair\'s own facts (short id + STATE), never a crash', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/defects/')) throw new Error('boom')
      return { data: {} }
    })
    const { w } = await mountCard('dfc_01M7TM3S6ABC2DEF4GHI5JKLM', 'known')
    await w.find('[data-testid="entity-id-defect-dfc_01M7TM3S6ABC2DEF4GHI5JKLM"]').trigger('click')
    await vi.waitFor(() => {
      expect(document.body.querySelector('[data-testid="entity-card-error"]')).toBeTruthy()
    })
    const pop = document.body.querySelector('[data-testid="entity-card"]')!
    expect(pop).toBeTruthy()
    // the pair's own facts survive the failure: the short id (the
    // header chip) AND the state on the failed line (§3.5 + the fix
    // round — DefectTooltip's "DFC-… · <state>" contract)
    expect(pop.textContent).toContain('DFC-HI5JKLM')
    expect(pop.textContent).toContain('Defect unavailable')
    expect(pop.textContent).toContain('known')
    // a failed card carries no open link (the target would 404)
    expect(pop.querySelector('[data-testid="entity-card-open"]')).toBe(null)
    w.unmount()
  })

  it('opening a second badge closes the first (one card at a time)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = String(url)
      const id = u.includes('QQQ5WWWW') ? 'dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW' : 'dfc_01M7TM3S6ABC2DEF4GHI5JKLM'
      return { data: { defect: { ...DEFECT_DETAIL.data.defect, id } } }
    })
    const a = await mountCard('dfc_01M7TM3S6ABC2DEF4GHI5JKLM', 'known')
    const b = await mountCard('dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW', 'fixed')
    await a.w.find('[data-testid="entity-id-defect-dfc_01M7TM3S6ABC2DEF4GHI5JKLM"]').trigger('click')
    await vi.waitFor(() => expect(document.body.querySelectorAll('[data-testid="entity-card"]')).toHaveLength(1))
    await b.w.find('[data-testid="entity-id-defect-dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW"]').trigger('click')
    await vi.waitFor(() => {
      const cards = document.body.querySelectorAll('[data-testid="entity-card"]')
      expect(cards).toHaveLength(1) // siblings replace: ONE card
      expect(cards[0]!.textContent).toContain('DFC-QQ5WWWW')
    })
    a.w.unmount()
    b.w.unmount()
  })
})
