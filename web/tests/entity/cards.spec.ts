/**
 * The five entity cards' law tests (add-design-system S3, DESIGN.md
 * §3.5): each card's own facts (DefectTooltip's body carried into
 * DefectCard), the name-fallback law (title || externalRef ||
 * shortId), the open routes, the nested none-action id in the
 * suggestion card, and the LinkCard's provided-data path (the link
 * ruling: no single-link endpoint, so the no-data path shows the
 * frame's failed state).
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { Component } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router/routes'
import { resetEntityFetchCacheForTests } from '@/components/entity/useEntityFetch'
import DefectCard from '@/components/entity/cards/DefectCard.vue'
import RunCard from '@/components/entity/cards/RunCard.vue'
import CaseCard from '@/components/entity/cards/CaseCard.vue'
import SuggestionCard from '@/components/entity/cards/SuggestionCard.vue'
import LinkCard from '@/components/entity/cards/LinkCard.vue'
import { ensureShellOutlets } from '@/components/ui/layers'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...(a as [string, unknown?])),
}))

const DEFECT_ID = 'dfc_01M6VZA2NM02VB4BP69DFC39A'
const RUN_ID = 'run_01M6VZA2NM02VB4BP69STV7QT7'
const CASE_ID = '9f2c8e31a77b0d54c4b1d2c3'
const SUG_ID = 'sug_01M6VZA2NM02VB4BP69SUG5A1'
const LNK_ID = 'lnk_01M6VZA2NM02VB4BP69LNK83D'

const DEFECT = {
  id: DEFECT_ID, projectId: 'demo', title: 'checkout total off by tax', state: 'known',
  category: 'product', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 7,
}
const RUN = {
  id: RUN_ID, projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
  createdAt: 1_700_000_000_000, counters: { total: 10, failed: 1, broken: 0, passed: 9, skipped: 0, unknown: 0, flaky: 0 },
  resultSeq: 1,
}
const CASE = {
  id: CASE_ID, stableKey: 'sk', keyKind: 'name', fullName: 'login.page renders the form',
  firstSeen: 1, runs: 412, flaky: true, muted: false, currentStatus: 'failed',
  ownerName: 'ada',
}

beforeAll(() => {
  vi.spyOn(console, 'error').mockImplementation(() => {})
})
beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  apiMock.mockReset()
  resetEntityFetchCacheForTests()
})
afterEach(() => {
  document.body.innerHTML = ''
})

const router = createRouter({ history: createMemoryHistory(), routes })
beforeAll(async () => {
  await router.push('/')
  await router.isReady()
})

function mountCard(comp: Component, props: Record<string, unknown>) {
  return mount(comp, { props: props as never, attachTo: document.getElementById('app')!, global: { plugins: [router] } })
}

describe('DefectCard — the DefectTooltip body, generalized', () => {
  it('renders the state pill, the title and the occurrences · category facts; open goes to the defect', async () => {
    apiMock.mockResolvedValue({ data: { defect: DEFECT } })
    const w = mountCard(DefectCard, { id: DEFECT_ID, project: 'demo' })
    await flushPromises()
    expect(apiMock.mock.calls[0]![0]).toContain(`/defects/${DEFECT_ID}`)
    expect(w.find('[data-testid="state-pill"]').exists()).toBe(true)
    expect(w.text()).toContain('checkout total off by tax')
    expect(w.text()).toContain('7 occurrences')
    expect(w.text()).toContain('category product')
    expect(w.get('[data-testid="defect-tooltip-open"]').text()).toBe('Open in Defects')
    expect(w.get('[data-testid="defect-tooltip-open"]').attributes('href')).toContain(DEFECT_ID)
    // the §3.7 alias rides the card root
    expect(w.find('[data-testid="defect-tooltip"]').exists()).toBe(true)
  })

  it('a failed fetch carries the WIRE PAIR\'S STATE onto the failed line (the state prop TorEntityId threads; the fix round)', async () => {
    apiMock.mockRejectedValue(new Error('boom'))
    const w = mountCard(DefectCard, { id: DEFECT_ID, project: 'demo', state: 'known' })
    await flushPromises()
    const fail = w.get('[data-testid="entity-card-error"]')
    expect(fail.text()).toContain('Defect unavailable (pruned or hidden)')
    expect(fail.text()).toContain('known')
    expect(w.text()).toContain('DFC-9DFC39A') // the header chip keeps the short id
    expect(w.find('[data-testid="defect-tooltip-open"]').exists()).toBe(false)
  })
})

describe('RunCard — title, verdict, counters, started', () => {
  it('the name-fallback law: no title, no externalRef → the short id; verdict chip + counters + started relTime', async () => {
    vi.useFakeTimers({ now: 1_700_000_000_000 + 65_000 }) // 65s after createdAt → "1m ago"
    try {
      apiMock.mockResolvedValue({ data: RUN })
      const w = mountCard(RunCard, { id: RUN_ID, project: 'demo' })
      await flushPromises()
      expect(w.text()).toContain('RUN-STV7QT7') // the fallback title
      expect(w.find('.tor-status-chip').attributes('data-status')).toBe('failed')
      expect(w.find('[role="img"]').attributes('aria-label')).toContain('10 total')
      expect(w.text()).toContain('started 1m ago')
      expect(w.get('[data-testid="entity-card-open"]').text()).toBe('Open in Report')
      expect(w.get('[data-testid="entity-card-open"]').attributes('href')).toContain(RUN_ID)
    } finally {
      vi.useRealTimers()
    }
  })

  it('a real title wins over the fallback (the header chip still carries the short id)', async () => {
    apiMock.mockResolvedValue({ data: { ...RUN, title: 'nightly #41' } })
    const w = mountCard(RunCard, { id: RUN_ID, project: 'demo' })
    await flushPromises()
    expect(w.get('.run-card-title').text()).toBe('nightly #41')
  })
})

describe('CaseCard — full name, last status, owner, marks', () => {
  it('renders the full name, the status chip, the owner and the flaky mark', async () => {
    apiMock.mockResolvedValue({ data: [CASE] })
    const w = mountCard(CaseCard, { id: CASE_ID, project: 'demo' })
    await flushPromises()
    expect(w.text()).toContain('login.page renders the form')
    expect(w.find('.tor-status-chip').attributes('data-status')).toBe('failed')
    expect(w.text()).toContain('ada')
    expect(w.text()).toContain('flaky')
    expect(w.text()).toContain('412 runs')
    expect(w.get('[data-testid="entity-card-open"]').text()).toBe('Open in Test cases')
    expect(w.get('[data-testid="entity-card-open"]').attributes('href')).toContain(CASE_ID)
  })
})

describe('SuggestionCard — the message + the candidate defect', () => {
  it('renders the sample message line and the candidate defect as a NESTED none-action id', async () => {
    apiMock.mockResolvedValue({
      data: { id: SUG_ID, projectId: 'demo', kind: 'fingerprint', caseId: 'c', resultId: 'r',
        category: 'api', state: 'open', sampleMessage: 'AssertionError: boom\nat suite.py:12',
        defectId: DEFECT_ID, occurrences: 3, firstSeenAt: 1, lastSeenAt: 2 },
    })
    const w = mountCard(SuggestionCard, { id: SUG_ID, project: 'demo' })
    await flushPromises()
    expect(w.text()).toContain('AssertionError: boom') // the first line only
    expect(w.text()).not.toContain('suite.py')
    // §3.4: the nested defect id is action=none — a SPAN, never a button
    const nested = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
    expect(nested.element.tagName).toBe('SPAN')
    expect(nested.find('button').exists()).toBe(false)
    const open = w.get('[data-testid="entity-card-open"]')
    expect(open.attributes('href')).toContain(`s=${SUG_ID}`) // the registry deep link
  })
})

describe('LinkCard — the link ruling (provided data only)', () => {
  const LINK = {
    id: LNK_ID, typeKey: 'issue', url: 'https://issues.example.com/PROJ-1', tracker: 'github',
    ref: 'org/repo#1', title: null, state: 'open', source: 'manual', addedBy: 'ada', addedAt: 1_700_000_000_000,
  }

  it('provided data: the host, the tracker state, added by · when; open is the external URL', async () => {
    vi.useFakeTimers({ now: 1_700_000_000_000 + 90_000 })
    try {
      const w = mountCard(LinkCard, { id: LNK_ID, project: 'demo', data: LINK })
      await flushPromises()
      expect(w.text()).toContain('issues.example.com')
      expect(w.text()).toContain('open')
      expect(w.text()).toContain('ada')
      expect(w.text()).toContain('1m ago')
      const open = w.get('[data-testid="entity-card-open"]')
      expect(open.attributes('href')).toBe(LINK.url)
      expect(open.attributes('target')).toBe('_blank')
    } finally {
      vi.useRealTimers()
    }
  })

  it('WITHOUT provided data the honest failed state renders (no single-link endpoint)', async () => {
    const w = mountCard(LinkCard, { id: LNK_ID, project: 'demo' })
    await flushPromises()
    expect(w.find('[data-testid="entity-card-error"]').exists()).toBe(true)
    expect(w.text()).toContain('Link unavailable (pruned or hidden)')
    expect(apiMock).not.toHaveBeenCalled()
  })
})
