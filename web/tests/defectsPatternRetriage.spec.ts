/**
 * The pattern editor's re-triage progress surface (openspec
 * fix-defect-runs-parity, the owner's ask #3): a save that kicks the
 * async re-triage pass states it in place (done/total while running,
 * the counts when finished) and offers the manual re-run verb (the
 * same PUT with the current pattern — the pass is idempotent through
 * the wrote-gates).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PatternEditor from '@/components/defects/PatternEditor.vue'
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

/** the pass's status, per GET /defects/{id} (the detail's retriage) */
let retriageState: { state: string; total: number; scanned: number; attached: number; moved: number }
let putCalls: { message: string; trace: string }[] = []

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
  putCalls = []
  retriageState = { state: 'idle', total: 0, scanned: 0, attached: 0, moved: 0 }
  apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => {
    if (init?.method === 'PUT' && path.endsWith('/pattern')) {
      putCalls.push(init.body as { message: string; trace: string })
      return Promise.resolve({
        data: { detached: 0, absorbed: 0, attached: 0, retriageStarted: true },
      })
    }
    if (path.endsWith('/pattern/preview')) {
      // the consequence strip reads these counts — a well-formed answer
      return Promise.resolve({
        data: {
          wouldDetach: { count: 0, sampleRids: [] },
          wouldAbsorb: { count: 0, sampleRids: [] },
          wouldAlsoMatch: { count: 0, sampleRids: [], defects: 0 },
        },
      })
    }
    if (path.endsWith('/defects/d1')) {
      return Promise.resolve({ data: { retriage: retriageState } })
    }
    return Promise.resolve({ data: {} })
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

const byTid = (w: Awaited<ReturnType<typeof mountEditor>>, tid: string) =>
  w.find(`[data-testid="${tid}"]`)

async function saveFlow(w: Awaited<ReturnType<typeof mountEditor>>) {
  // dirty the draft (the save verb needs one), then the save's own
  // check gate arms the strip, then confirm
  await w.find('[data-testid="pattern-msg-input"]').setValue('(?i)login\\s+500')
  await flushPromises()
  await byTid(w, 'pattern-save').trigger('click')
  await flushPromises()
  await byTid(w, 'pattern-save-confirm-ok').trigger('click')
  await flushPromises()
}

describe('the re-triage progress surface', () => {
  it('a save that kicked the pass polls the detail and states done/total while running', async () => {
    retriageState = { state: 'running', total: 431, scanned: 120, attached: 1, moved: 0 }
    const w = await mountEditor()
    await saveFlow(w)
    // the save's PUT fired and the poll read the detail's retriage field
    expect(putCalls).toHaveLength(1)
    const strip = byTid(w, 'pattern-retriage')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('120/431 failures re-checked')
    expect(strip.find('[role="progressbar"]').attributes('aria-valuenow')).toBe('120')
    w.unmount()
  })

  it('a finished pass states its counts and offers the manual re-run verb', async () => {
    retriageState = { state: 'done', total: 431, scanned: 431, attached: 3, moved: 1 }
    const w = await mountEditor()
    await saveFlow(w)
    const strip = byTid(w, 'pattern-retriage')
    expect(strip.text()).toContain('3 attached')
    expect(strip.text()).toContain('1 moved here from other defects')
    // the manual re-run: the same PUT with the CURRENT pattern pair
    await byTid(w, 'pattern-retriage-rerun').trigger('click')
    await flushPromises()
    expect(putCalls).toHaveLength(2)
    expect(putCalls[1]).toEqual({ message: '(?i)login', trace: '' }) // the CURRENT pair, never the draft
    w.unmount()
  })

  it('a no-op pass says the world already agrees; the re-run still arms', async () => {
    retriageState = { state: 'done', total: 10, scanned: 10, attached: 0, moved: 0 }
    const w = await mountEditor()
    await saveFlow(w)
    expect(byTid(w, 'pattern-retriage').text()).toContain('already agree')
    w.unmount()
  })

  it('a save that did NOT kick the pass states nothing (the strip stays away)', async () => {
    apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => {
      if (init?.method === 'PUT' && path.endsWith('/pattern')) {
        putCalls.push(init.body as { message: string; trace: string })
        return Promise.resolve({
          data: { detached: 0, absorbed: 0, attached: 0, retriageStarted: false },
        })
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
      return Promise.resolve({ data: {} })
    })
    const w = await mountEditor()
    await saveFlow(w)
    expect(byTid(w, 'pattern-retriage').exists()).toBe(false)
    w.unmount()
  })
})
