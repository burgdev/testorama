/**
 * Component tests for TriageView (uncovered-scenario ask from the review):
 * - tab badges carry page.total (the honest queue size), not the capped
 *   fetched-page length;
 * - dismiss is optimistic with rollback: a failed dismiss puts the
 *   suggestion back in the list, rolls back the badge total,
 *   and surfaces an error toast.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import TriageView from '@/views/TriageView.vue'
import { useToastStore } from '@/stores/toast'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'p1' }, query: {} }),
  useRouter: () => ({ replace: vi.fn() }),
}))

const now = Date.now()
const suggestions: TriageSuggestion[] = [
  {
    id: 'sug-1',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'case-1',
    resultId: 'res-1',
    category: 'assert',
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: 'expected 200, got 500',
    occurrences: 3,
    firstSeenAt: now - 3600_000,
    lastSeenAt: now - 60_000,
  },
  {
    id: 'sug-2',
    projectId: 'p1',
    kind: 'scope',
    caseId: 'case-2',
    resultId: 'res-2',
    category: 'infra',
    state: 'open',
    sampleStatus: 'broken',
    sampleMessage: 'conn refused',
    occurrences: 9,
    firstSeenAt: now - 7200_000,
    lastSeenAt: now - 30_000,
  },
]

function env<T>(data: T[], total: number) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

let rejectDismiss: ((err: Error) => void) | null = null

beforeEach(() => {
  rejectDismiss = null
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (path.endsWith('/triage/queue') && method === 'GET')
      return Promise.resolve(env(suggestions, 37))
    if (path.includes('/triage/queue/') && path.endsWith('/dismiss') && method === 'POST') {
      // deferred: the optimistic removal must be observable BEFORE the
      // server answers (an instantly-rejected promise rolls back inside
      // the same microtask window the DOM flushes in)
      return new Promise((_resolve, reject) => {
        rejectDismiss = reject
      })
    }
    if (path.endsWith('/defects') && method === 'GET')
      return Promise.resolve(env([] as Defect[], 4))
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 11))
    if (path.includes('/testcases/') && path.endsWith('/results'))
      return Promise.resolve(env([], 0))
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

async function mountTriage() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(TriageView, {
    global: {
      plugins: [pinia],
      stubs: { RouterLink: true },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

describe('TriageView badges + optimistic rollback', () => {
  it('tab badges show page.total, not the fetched-page length', async () => {
    const wrapper = await mountTriage()
    const queueBadge = wrapper.find('[data-testid="triage-tab-queue"] .tab-count')
    expect(queueBadge.text()).toBe('37') // 2 fetched, 37 real suggestions
    expect(wrapper.find('[data-testid="triage-tab-defects"] .tab-count').text()).toBe('4')
    expect(wrapper.find('[data-testid="triage-tab-mutes"] .tab-count').text()).toBe('11')
    wrapper.unmount()
  })

  it('failed dismiss rolls the suggestion back into the list and errors loudly', async () => {
    const wrapper = await mountTriage()
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2)

    const dismiss = wrapper.find('[data-testid="triage-dismiss"]')
    await dismiss.trigger('click')
    await flushPromises()
    // optimistic removal is visible while the call is in flight…
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(1)

    // …the failed call rolls back: suggestion back, toast error queued
    rejectDismiss!(new Error('server exploded'))
    await flushPromises()
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="triage-queue"]').text()).toContain('expected 200, got 500')
    const toasts = useToastStore().toasts
    expect(toasts.some((t) => t.kind === 'error' && t.text.includes('Dismiss failed'))).toBe(true)
    // badge total rolled back too (37, not 36)
    expect(wrapper.find('[data-testid="triage-tab-queue"] .tab-count').text()).toBe('37')
    wrapper.unmount()
  })
})
