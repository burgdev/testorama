/**
 * The pattern editor's OPTIONAL BACKFILL surface (openspec
 * add-custom-patterns §6, the owner's ask verbatim: "usually no
 * backfill on pattern change (maybe optional as long running
 * background job)"): a saved tier-0 custom with ZERO written links
 * offers the replay CTA; the job's live progress (scanned/total, the
 * attached + evidence-link counts) states in place while running,
 * with the cancel verb; the retired save-time re-triage pass never
 * returns (the no-backfill default).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import type { CustomPattern } from '@/components/defects/customPatterns'
import type { SignatureDefect } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const now = Date.now()

const d1: SignatureDefect = {
  id: 'd1',
  projectId: 'p1',
  title: 'login 500s',
  state: 'new',
  category: 'assert',
  createdBy: 'tester',
  createdAt: now - 100_000,
  updatedAt: now - 10_000,
  occurrences: 4,
  lastOccurrenceAt: now - 20_000,
  caseCount: 2,
  matchSource: 'override',
  patternOverride: { message: '(?i)login', trace: '', updatedBy: 'tester', updatedAt: now - 10_000 },
  signature: { status: 'failed', message: ['login failed'], trace: ['at login (a.py:<n>)'] },
  generatedPattern: { message: '(?i)login', trace: '(?i)at\\s+login' },
} as SignatureDefect

/** the tier-0 row targeting d1 (per-test mutable matchCount) */
let rule: CustomPattern
/** the job's status, per GET .../backfill (and the start's answer) */
let backfillState: {
  state: string
  total: number
  scanned: number
  attached: number
  customLinks: number
  startedAt: number
  finishedAt: number
  error?: string
}
let startCalls = 0
let cancelCalls = 0

function patternRow(over: Partial<CustomPattern> = {}): CustomPattern {
  return {
    id: 'pat_1',
    projectId: 'p1',
    messageRe: '(?i)login',
    traceRe: '',
    targetDefectId: 'd1',
    targetTitle: 'login 500s',
    targetState: 'new',
    priority: 0,
    mode: 'replace',
    autoMerge: true,
    standalone: false,
    matchCount: 0,
    createdBy: 'tester',
    createdAt: now - 10_000,
    updatedAt: now - 10_000,
    active: true,
    ...over,
  }
}

function mountEditor() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(PatternEditor, {
    props: {
      project: 'p1',
      defect: d1,
      occurrences: [],
    },
    global: {
      plugins: [pinia],
      components: {
        RouterLink: {
          props: ['to'],
          template: '<a href="#"><slot /></a>',
        },
      },
    },
    attachTo: document.body,
  })
  return flushPromises().then(() => w)
}

beforeEach(() => {
  vi.clearAllMocks()
  startCalls = 0
  cancelCalls = 0
  rule = patternRow()
  backfillState = {
    state: 'idle',
    total: 0,
    scanned: 0,
    attached: 0,
    customLinks: 0,
    startedAt: 0,
    finishedAt: 0,
  }
  apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => {
    if (path.endsWith('/custom-patterns') && (!init || init.method === undefined || init.method === 'GET')) {
      return Promise.resolve({ data: [rule] })
    }
    if (path.endsWith('/pattern/preview')) {
      return Promise.resolve({
        data: {
          wouldDetach: { count: 0, sampleRids: [] },
          wouldAbsorb: { count: 0, sampleRids: [] },
          wouldAlsoMatch: { count: 0, sampleRids: [], defects: 0 },
        },
      })
    }
    if (path.endsWith('/custom-patterns/preview')) {
      // the breadth gate's answer (fix 7): narrow by default
      return Promise.resolve({
        data: {
          messageRe: '',
          traceRe: '',
          total: 40,
          matched: 2,
          unowned: 2,
          owned: 0,
          percent: 5,
          needsConfirm: false,
          sampleRids: [],
          historicalMatchCount: rule.matchCount,
        },
      })
    }
    if (path.endsWith('/backfill') && init?.method === 'POST') {
      startCalls++
      return Promise.resolve({ data: { ...backfillState, state: 'running', startedAt: now } })
    }
    if (path.endsWith('/backfill/cancel') && init?.method === 'POST') {
      cancelCalls++
      return Promise.resolve({ data: { ...backfillState, state: 'canceled', finishedAt: now } })
    }
    if (path.endsWith('/backfill')) {
      return Promise.resolve({ data: backfillState })
    }
    return Promise.resolve({ data: {} })
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

const byTid = (w: Awaited<ReturnType<typeof mountEditor>>, tid: string) =>
  w.find(`[data-testid="${tid}"]`)

describe('the optional backfill surface (the no-backfill default)', () => {
  it('a zero-match pattern offers the replay CTA and states the law', async () => {
    const w = await mountEditor()
    const strip = byTid(w, 'pattern-backfill')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('No failure has routed through this pattern yet')
    expect(byTid(w, 'pattern-backfill-run').exists()).toBe(true)
    w.unmount()
  })

  it('a pattern with written links shows no CTA', async () => {
    rule = patternRow({ matchCount: 7 })
    const w = await mountEditor()
    expect(byTid(w, 'pattern-backfill').exists()).toBe(false)
    // the observability line carries the counts instead
    expect(byTid(w, 'custom-rule-observability').text()).toContain('Matched 7 times')
    w.unmount()
  })

  it('the CTA starts the job; the progress states scanned/total and polls', async () => {
    const w = await mountEditor()
    backfillState = { state: 'running', total: 431, scanned: 120, attached: 2, customLinks: 1, startedAt: now, finishedAt: 0 }
    await byTid(w, 'pattern-backfill-run').trigger('click')
    await flushPromises()
    expect(startCalls).toBe(1)
    const strip = byTid(w, 'pattern-backfill')
    expect(strip.text()).toContain('120/431 failures re-checked')
    expect(strip.text()).toContain('2 attached, 1 evidence link')
    expect(strip.find('[role="progressbar"]').attributes('aria-valuenow')).toBe('120')
    expect(byTid(w, 'pattern-backfill-cancel').exists()).toBe(true)
    w.unmount()
  })

  it('a finished job states its counts; a still-zero pattern re-offers the run', async () => {
    backfillState = { state: 'done', total: 431, scanned: 431, attached: 5, customLinks: 2, startedAt: now, finishedAt: now }
    const w = await mountEditor()
    const strip = byTid(w, 'pattern-backfill')
    expect(strip.text()).toContain('Backfill finished: 5 attached, 2 evidence links written')
    expect(byTid(w, 'pattern-backfill-rerun').exists()).toBe(true)
    w.unmount()
  })

  it('cancel stops after the current chunk and says so', async () => {
    backfillState = { state: 'running', total: 100, scanned: 40, attached: 1, customLinks: 0, startedAt: now, finishedAt: 0 }
    const w = await mountEditor()
    await byTid(w, 'pattern-backfill-cancel').trigger('click')
    await flushPromises()
    expect(cancelCalls).toBe(1)
    expect(byTid(w, 'pattern-backfill').text()).toContain('canceled')
    w.unmount()
  })

  it('a failed job states the error and can be run again', async () => {
    backfillState = { state: 'failed', total: 100, scanned: 60, attached: 0, customLinks: 0, startedAt: now, finishedAt: now, error: 'write pool saturated' }
    const w = await mountEditor()
    const strip = byTid(w, 'pattern-backfill')
    expect(strip.text()).toContain('Backfill failed: write pool saturated')
    expect(byTid(w, 'pattern-backfill-rerun').exists()).toBe(true)
    w.unmount()
  })
})
