/**
 * The customs UI (openspec add-custom-patterns, the UI tasks 1–3):
 * the tier-0 authoring surface's component laws —
 * - CustomRuleControls: the 2×2's UI-side prevention (a standalone
 *   renders the inapplicable controls UNSET with “not applicable”
 *   — U3, never checked-but-disabled; the sentence states the law in
 *   product words) and the match observability line;
 * - CustomPatternEditor: a standalone create sends no autoMerge (the
 *   server 400s standalone+on; the UI prevents it), the breadth
 *   confirm carries the numbers AND the consequence (U6), a racing
 *   409 re-asks, a stale draft disarms every strip (S6), the dedup
 *   409 reads the product copy + a verb (U8);
 * - CustomPatternsSection: the registry lane's list (rows, the
 *   activate/deactivate PATCH with the inline consequence, the
 *   backfill CTA hiding on inactive rows — S7, a running job picked
 *   up through the status endpoint);
 * - ResultDefectLinks: the manual secondary — the match row is THE
 *   defect (never detachable), the evidence chips carry their title
 *   + kind in words, the attach picker is a combobox on the popover
 *   engine (U10) that POSTs, the detach is a two-step verb that
 *   FAILS on a one-step (S4), and the verbs role-gate (S8).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import CustomRuleControls from '@/components/defects/CustomRuleControls.vue'
import CustomPatternEditor from '@/components/defects/CustomPatternEditor.vue'
import CustomPatternsSection from '@/components/defects/CustomPatternsSection.vue'
import ResultDefectLinks from '@/components/defects/ResultDefectLinks.vue'
import { ApiError } from '@/api/client'
import type { CustomPattern } from '@/components/defects/customPatterns'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {
    readonly status: number
    readonly code: string
    constructor(status: number, code: string, message: string) {
      super(message)
      this.status = status
      this.code = code
    }
  },
}))

const now = Date.now()

function row(over: Partial<CustomPattern> = {}): CustomPattern {
  return {
    id: 'pat_01TEST',
    projectId: 'p1',
    messageRe: '(?i)card_declined',
    traceRe: '',
    targetDefectId: '',
    targetTitle: '',
    targetState: '',
    priority: 0,
    mode: 'replace',
    autoMerge: true,
    standalone: true,
    matchCount: 0,
    createdBy: 'tester',
    createdAt: now - 10_000,
    updatedAt: now - 10_000,
    active: true,
    ...over,
  }
}

/** the api paths + bodies the mocks saw */
function calls() {
  return apiMock.mock.calls.map((c) => ({
    path: String(c[0]),
    method: (c[1] as { method?: string } | undefined)?.method ?? 'GET',
    body: (c[1] as { body?: unknown } | undefined)?.body,
  }))
}

beforeEach(() => {
  vi.clearAllMocks()
})

afterEach(() => {
  document.body.innerHTML = ''
})

// ── CustomRuleControls: the 2×2 ─────────────────────────────────────

describe('CustomRuleControls (the 2×2 block)', () => {
  function mountControls(props: {
    mode: 'replace' | 'supplement'
    autoMerge: boolean
    priority: number
    standalone?: boolean
    matchCount?: number | null
    lastMatchedAt?: number | null
  }) {
    const pinia = createPinia()
    setActivePinia(pinia)
    return mount(CustomRuleControls, { props, global: { plugins: [pinia] } })
  }

  it('a standalone renders the inapplicable controls UNSET with \u201cnot applicable\u201d (U3: never checked-but-disabled)', () => {
    const w = mountControls({ mode: 'replace', autoMerge: true, priority: 0, standalone: true })
    expect((w.find('[data-testid="custom-rule-mode-replace"]').element as HTMLButtonElement).disabled).toBe(true)
    expect((w.find('[data-testid="custom-rule-mode-supplement"]').element as HTMLButtonElement).disabled).toBe(true)
    expect((w.find('[data-testid="custom-rule-automerge"]').element as HTMLInputElement).disabled).toBe(true)
    // UNSET: neither mode button is pressed, the checkbox unchecked
    expect((w.find('[data-testid="custom-rule-mode-replace"]').element as HTMLElement).getAttribute('aria-pressed')).toBe('false')
    expect((w.find('[data-testid="custom-rule-mode-supplement"]').element as HTMLElement).getAttribute('aria-pressed')).toBe('false')
    expect((w.find('[data-testid="custom-rule-automerge"]').element as HTMLInputElement).checked).toBe(false)
    // the \u201cnot applicable\u201d marks are visible (never faded-checked)
    expect(w.find('[data-testid="custom-rule-controls"]').text()).toContain('not applicable')
    expect(w.find('[data-testid="custom-rule-sentence"]').text()).toContain('defect this pattern creates')
    expect(w.find('[data-testid="custom-rule-observability"]').exists()).toBe(false)
  })

  it('a ref\u2019d pattern edits freely; the sentence states the cell', async () => {
    const w = mountControls({ mode: 'replace', autoMerge: false, priority: 3 })
    expect((w.find('[data-testid="custom-rule-mode-replace"]').element as HTMLButtonElement).disabled).toBe(false)
    expect(w.find('[data-testid="custom-rule-sentence"]').text()).toContain('open a suggestion on this defect')
    await w.find('[data-testid="custom-rule-mode-supplement"]').trigger('click')
    expect(w.emitted('update:mode')![0]).toEqual(['supplement'])
    await w.find('[data-testid="custom-rule-priority"]').setValue('5')
    expect(w.emitted('update:priority')![0]).toEqual([5])
  })

  it('the Priority label is VISIBLE and the one accessible name (round 3 P1-9: a bare number read as auto merge\u2019s threshold)', () => {
    const w = mountControls({ mode: 'replace', autoMerge: true, priority: 0 })
    const label = w.find('.crc-pri-label')
    expect(label.exists()).toBe(true)
    expect(label.text()).toBe('Priority')
    // the wrapping label is the single accessible name: no aria-label
    // riding beside it, no visually-hidden duplicate
    expect(w.find('[data-testid="custom-rule-priority"]').attributes('aria-label')).toBeUndefined()
    expect(w.find('.crc-pri .crc-sr').exists()).toBe(false)
    // the auto-merge checkbox likewise carries no doubled name
    expect(w.find('[data-testid="custom-rule-automerge"]').attributes('aria-label')).toBeUndefined()
  })

  it('the vocabulary is product words throughout (round 3 P1-8: no \u201ccomputed\u201d)', () => {
    const w = mountControls({ mode: 'replace', autoMerge: true, priority: 0 })
    expect(w.text()).not.toContain('computed')
    // the Replace/Supplement explainer lives in the tooltip: the same
    // product-words law there (\u201cno resurrection\u201d and \u201ccomputed
    // defect\u201d are gone)
    expect(w.find('[data-testid="custom-rule-mode-replace"]').attributes('title')).toContain(
      'the generated signature it replaces stays unclaimed',
    )
    expect(w.find('[data-testid="custom-rule-mode-replace"]').attributes('title')).not.toContain('no resurrection')
    expect(w.find('[data-testid="custom-rule-mode-supplement"]').attributes('title')).toContain(
      'the automatic match stays on the defect it matched',
    )
    expect(w.find('[data-testid="custom-rule-mode-supplement"]').attributes('title')).not.toContain('computed')
  })

  it('the observability line carries the match counts', () => {
    const w = mountControls({ mode: 'replace', autoMerge: true, priority: 0, matchCount: 12, lastMatchedAt: now - 60_000 })
    const t = w.find('[data-testid="custom-rule-observability"]').text()
    expect(t).toContain('Matched 12 times')
    expect(t).toContain('last')
  })
})

// ── CustomPatternEditor: the standalone create + the breadth gate ───

describe('CustomPatternEditor (the light customs editor)', () => {
  function mountEditor(pattern: CustomPattern | null) {
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(CustomPatternEditor, {
      props: { project: 'p1', pattern },
      global: {
        plugins: [pinia],
        components: { RouterLink: { props: ['to'], template: '<a href="#"><slot /></a>' } },
      },
      attachTo: document.body,
    })
    return flushPromises().then(() => w)
  }

  function narrowBreadth() {
    return {
      data: {
        messageRe: '', traceRe: '', total: 40, matched: 2, unowned: 2, owned: 0,
        percent: 5, needsConfirm: false, sampleRids: [], historicalMatchCount: 0,
      },
    }
  }

  it('a standalone create omits autoMerge from the body (the server-side 400 prevented)', async () => {
    apiMock.mockResolvedValue({ data: row() })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)flaky\\s+retry')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    const post = calls().find((c) => c.path.endsWith('/custom-patterns') && c.method === 'POST')
    expect(post).toBeTruthy()
    expect(post!.body).toMatchObject({ messageRe: '(?i)flaky\\s+retry' })
    expect((post!.body as Record<string, unknown>).autoMerge).toBeUndefined()
    expect((post!.body as Record<string, unknown>).targetDefectId).toBeUndefined()
  })

  it('the save runs the breadth check first; a broad answer arms the confirm with the numbers', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve({
          data: {
            messageRe: '', traceRe: '', total: 12, matched: 6, unowned: 1, owned: 5,
            percent: 50, needsConfirm: true, sampleRids: [], historicalMatchCount: 0,
          },
        })
      return Promise.resolve({ data: row() })
    })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i).')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    // the breadth confirm carries the reframed numbers (U5) AND the
    // full consequence (U6: the routing sentence folds into it)
    const strip = w.find('[data-testid="custom-pattern-breadth-confirm"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('6 past failures (50%) look like this')
    expect(strip.text()).toContain('Saving changes none of them; new matching failures route here')
    expect(strip.text()).toContain('A backfill would attach 1 that has no defect yet and move 5 that belong to other defects')
    expect(strip.text()).toContain('New failures that match go straight to the defect this pattern creates.')
    expect(strip.text()).toContain('above the 10% breadth line')
    // round 3's P1-4: the strip carries the numbers — the in-place
    // breadth paragraph never renders the word-for-word double
    expect(w.find('[data-testid="custom-pattern-breadth"]').exists()).toBe(false)
    // round 3's P1-5: the action row hides while armed — the strip's
    // Cancel is the only one; Check breadth never sits beside it
    expect(w.find('[data-testid="custom-pattern-save"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-check"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-cancel"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(false)
    const post = calls().find((c) => c.path.endsWith('/custom-patterns') && c.method === 'POST')
    expect(post).toBeUndefined() // nothing saved before the confirm
    await w.find('[data-testid="custom-pattern-breadth-confirm-ok"]').trigger('click')
    await flushPromises()
    const posted = calls().find((c) => c.path.endsWith('/custom-patterns') && c.method === 'POST')
    expect(posted!.body).toMatchObject({ confirmBreadth: true })
  })

  it('the zero case gets its own sentence; the 13%-without-strong-confirm names the minimum-sample rule (round 3 P2)', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve({
          data: {
            messageRe: '', traceRe: '', total: 8, matched: 1, unowned: 1, owned: 0,
            percent: 13, needsConfirm: false, sampleRids: [], historicalMatchCount: 0,
          },
        })
      return Promise.resolve({ data: row() })
    })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)small')
    await w.find('[data-testid="custom-pattern-check"]').trigger('click')
    await flushPromises()
    const p = w.find('[data-testid="custom-pattern-breadth"]')
    expect(p.text()).toContain('1 past failure (13%) looks like this')
    // above the 10% line WITHOUT the confirm ask: the copy names the
    // server's minimum-sample rule (the small-world floor)
    expect(p.text()).toContain('fewer than 10 failures')
    expect(p.classes()).not.toContain('warn') // nothing at risk — no amber
  })

  it('a zero-match check reads its own sentence, never \u201c0 past failures (0%)\u201d (round 3 P2)', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve({
          data: {
            messageRe: '', traceRe: '', total: 40, matched: 0, unowned: 0, owned: 0,
            percent: 0, needsConfirm: false, sampleRids: [], historicalMatchCount: 0,
          },
        })
      return Promise.resolve({ data: row() })
    })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)none')
    await w.find('[data-testid="custom-pattern-check"]').trigger('click')
    await flushPromises()
    const p = w.find('[data-testid="custom-pattern-breadth"]')
    expect(p.text()).toContain('No past failure looks like this yet')
    expect(p.text()).not.toContain('0 past failures')
  })

  it('a racing breadth 409 re-runs the check and re-asks, never bypasses', async () => {
    let refused = false
    let previews = 0
    apiMock.mockImplementation((path: string, opts?: { method?: string; body?: { messageRe?: string } }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST') {
        previews++
        // the first check answers narrow; failures landed between the
        // check and the save, so the post-409 re-check answers broad
        // (the server's honest recompute)
        return Promise.resolve(
          previews === 1
            ? narrowBreadth()
            : {
                data: {
                  messageRe: '', traceRe: '', total: 10, matched: 9, unowned: 2, owned: 7,
                  percent: 90, needsConfirm: true, sampleRids: [], historicalMatchCount: 0,
                },
              },
        )
      }
      if (path.endsWith('/custom-patterns') && opts?.method === 'POST') {
        if (!refused) {
          refused = true
          return Promise.reject(new ApiError(409, 'pattern-breadth-confirm', 'the pattern would match 9 of the project\u2019s 10 failures (90.0%)'))
        }
        return Promise.resolve({ data: row() })
      }
      return Promise.resolve({ data: row() })
    })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)timeout')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    // the first save 409'd; the re-check answered broad and the strip
    // re-armed (the re-ask) — the second confirm carries the blessing
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').exists()).toBe(true)
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').text()).toContain('9 past failures (90%) look like this')
    await w.find('[data-testid="custom-pattern-breadth-confirm-ok"]').trigger('click')
    await flushPromises()
    const posted = calls().filter((c) => c.path.endsWith('/custom-patterns') && c.method === 'POST')
    expect(posted.at(-1)!.body).toMatchObject({ confirmBreadth: true })
  })

  it('a stale draft disarms every armed strip (S6: two strips never)', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve(narrowBreadth())
      return Promise.resolve({ data: row() })
    })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)wide')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    // the save strip armed for the checked draft
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(true)
    // the draft drifts: the strip disarms, the stale hint shows, and
    // the breadth strip never joins it
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)wider')
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').exists()).toBe(false)
    expect(w.text()).toContain('The draft changed since this check.')
  })

  it('the dedup 409 reads the product copy + a verb that opens the row (U8: never the raw ULID)', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve(narrowBreadth())
      if (path.endsWith('/custom-patterns') && opts?.method === 'POST')
        return Promise.reject(
          new ApiError(409, 'conflict', 'an active custom pattern with this regex pair already exists (cpt_01TESTTESTTESTTESTOTH)'),
        )
      return Promise.resolve({ data: row() })
    })
    const w = await mountEditor(null)
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)dup')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="custom-pattern-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('An active pattern with this exact pair already exists')
    // never the raw ULID, never a \u201cserver check failed\u201d frame
    expect(err.text()).not.toContain('cpt_01TESTTESTTESTTESTOTH')
    expect(err.text()).not.toContain('Server check failed')
    expect(err.text()).toContain('CPT-TESTOTH') // the display form (the body's last 7)
    // round 3's P1-2: the armed confirm RESOLVES under the error —
    // no strip stays armed, the Create verb is back for the retry
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-save"]').exists()).toBe(true)
    // round 3's P1-3: the display id is one unbreakable token
    const idSpan = err.find('.cpe-dedup-id')
    expect(idSpan.exists()).toBe(true)
    expect(idSpan.text()).toBe('CPT-TESTOTH')
    // the verb exists and emits the full id
    const verb = w.find('[data-testid="custom-pattern-dedup"]')
    expect(verb.exists()).toBe(true)
    await w.find('[data-testid="custom-pattern-dedup"] button').trigger('click')
    expect(w.emitted('open-existing')).toEqual([['cpt_01TESTTESTTESTTESTOTH']])
  })

  it('an edit PATCHes the row with the 2×2 and carries the reference chip', async () => {
    apiMock.mockResolvedValue({ data: row() })
    const w = await mountEditor(row({ targetDefectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', targetTitle: 'Checkout declines', standalone: false, autoMerge: false, mode: 'supplement' }))
    expect(w.find('[data-testid="custom-pattern-ref"]').text()).toContain('Checkout declines')
    await w.find('[data-testid="custom-pattern-trace-input"]').setValue('(?i)at\\s+shop')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    const patch = calls().find((c) => c.path.endsWith('/custom-patterns/pat_01TEST') && c.method === 'PATCH')
    expect(patch).toBeTruthy()
    expect(patch!.body).toMatchObject({ mode: 'supplement', autoMerge: false, priority: 0 })
  })

  it('the delete confirm states the release first (U7: the review\u2019s words, the routed count)', async () => {
    apiMock.mockResolvedValue(undefined)
    const w = await mountEditor(row({ matchCount: 3 }))
    await w.find('[data-testid="custom-pattern-delete"]').trigger('click')
    const strip = w.find('[data-testid="custom-pattern-delete-confirm"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Releases the 3 results this pattern routed; they return to normal matching.')
    await w.find('[data-testid="custom-pattern-delete-confirm-ok"]').trigger('click')
    await flushPromises()
    expect(calls().some((c) => c.path.endsWith('/custom-patterns/pat_01TEST') && c.method === 'DELETE')).toBe(true)
    expect(w.emitted('deleted')).toEqual([['pat_01TEST']])
  })
})

// ── CustomPatternsSection: the registry lane's list ─────────────────

describe('CustomPatternsSection (the registry lane list)', () => {
  function mountSection(rows: CustomPattern[]) {
    const pinia = createPinia()
    setActivePinia(pinia)
    // the verbs' default principal: auth=none's everyone-admin (the
    // reader tests below set their own read-only profile)
    const auth = useAuthStore()
    auth.profile = { kind: 'anonymous' } as never
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns') && (opts?.method ?? 'GET') === 'GET')
        return Promise.resolve({ data: rows })
      if (path.endsWith('/custom-patterns/pat_01TEST') && opts?.method === 'PATCH')
        return Promise.resolve({ data: { ...rows[0]!, active: false } })
      if (path.endsWith('/custom-patterns/pat_01TEST/backfill') && opts?.method === 'POST')
        return Promise.resolve({ data: { state: 'running', total: 90, scanned: 10, attached: 1, customLinks: 0, startedAt: now, finishedAt: 0 } })
      if (/\/custom-patterns\/[^/]+\/backfill$/.test(path) && (opts?.method ?? 'GET') === 'GET')
        return Promise.resolve({ data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } })
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, {
      props: { project: 'p1' },
      global: { plugins: [pinia] },
      attachTo: document.body,
    })
    return flushPromises().then(() => w)
  }

  it('lists the rows with the 2×2 facts; a standalone row drops the mode fact (U2)', async () => {
    const w = await mountSection([
      row(),
      row({ id: 'pat_02REF', targetDefectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', targetTitle: 'Checkout declines', standalone: false, autoMerge: false, mode: 'supplement', matchCount: 4, lastMatchedAt: now - 5_000 }),
    ])
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    const rows = w.findAll('[data-testid^="custom-patterns-row-"]')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.text()).toContain('standalone')
    // never 'standalone · replace': the mode fact drops
    expect(rows[0]!.text()).not.toContain('replace')
    expect(rows[0]!.text()).toContain('priority 0')
    expect(rows[0]!.text()).toContain('Matched 0')
    expect(rows[1]!.text()).toContain('supplement')
    expect(rows[1]!.text()).toContain('auto merge off')
    expect(rows[1]!.text()).toContain('Matched 4')
    // the target renders through the entity-id display law
    expect(rows[1]!.text()).toContain('DFC-471Q0NB')
  })

  it('the zero-match row offers the backfill CTA; a matched row does not; an INACTIVE row never does (S7)', async () => {
    const w = await mountSection([row({ matchCount: 0 }), row({ id: 'pat_02REF', matchCount: 9 }), row({ id: 'pat_03OFF', matchCount: 0, active: false })])
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-backfill-pat_01TEST"]').exists()).toBe(true)
    expect(w.find('[data-testid="custom-patterns-backfill-pat_02REF"]').exists()).toBe(false)
    // the job resolves through the current matcher, which skips inactive
    // patterns: the button would promise a no-op
    expect(w.find('[data-testid="custom-patterns-backfill-pat_03OFF"]').exists()).toBe(false)
  })

  it('the CTA starts the job and states the live progress', async () => {
    const w = await mountSection([row()])
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-patterns-backfill-pat_01TEST"]').trigger('click')
    await flushPromises()
    expect(calls().some((c) => c.path.endsWith('/pat_01TEST/backfill') && c.method === 'POST')).toBe(true)
    expect(w.find('[data-testid="custom-patterns-backfill-status-pat_01TEST"]').text()).toContain('Backfill: 10/90 failures re-checked')
    expect(w.find('[data-testid="custom-patterns-backfill-cancel-pat_01TEST"]').exists()).toBe(true)
  })

  it('activate/deactivate is a two-step verb PATCHing active, its consequence INLINE (U7)', async () => {
    const w = await mountSection([row()])
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-patterns-toggle-active-pat_01TEST"]').trigger('click')
    // the consequence states inline, never title-only
    expect(w.find('[data-testid="custom-patterns-toggle-copy-pat_01TEST"]').text()).toContain('stop coming here')
    await w.find('[data-testid="custom-patterns-toggle-active-ok-pat_01TEST"]').trigger('click')
    await flushPromises()
    const patch = calls().find((c) => c.path.endsWith('/custom-patterns/pat_01TEST') && c.method === 'PATCH')
    expect(patch).toBeTruthy()
    expect(patch!.body).toMatchObject({ active: false })
  })

  it('arming the toggle focuses the NOW verb; Keep returns focus to the row toggle (round 3 P1-6)', async () => {
    const w = await mountSection([row()])
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-patterns-toggle-active-pat_01TEST"]').trigger('click')
    await flushPromises()
    // the v-if swap must not drop focus to body: the verb under focus
    // is the one Enter would fire
    const ok = document.querySelector('[data-testid="custom-patterns-toggle-active-ok-pat_01TEST"]') as HTMLElement
    expect(document.activeElement).toBe(ok)
    // Keep disarms and returns focus to the row's toggle button
    await w.find('[data-testid="custom-patterns-toggle-active-cancel"]').trigger('click')
    await flushPromises()
    const back = document.querySelector('[data-testid="custom-patterns-toggle-active-pat_01TEST"]') as HTMLElement
    expect(document.activeElement).toBe(back)
  })

  it('the verbs role-gate through the shared predicate (round 3 P1-7): a viewer reads rows, never a verb', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.profile = { kind: 'key', name: 'viewer-key', scopes: ['read:*'], projects: [] } as never
    apiMock.mockImplementation((path: string) => {
      if (path.endsWith('/custom-patterns') && !path.includes('/backfill'))
        return Promise.resolve({ data: [row({ matchCount: 0 })] })
      if (/\/custom-patterns\/[^/]+\/backfill$/.test(path))
        return Promise.resolve({ data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } })
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, {
      props: { project: 'p1' },
      global: { plugins: [pinia] },
      attachTo: document.body,
    })
    await flushPromises()
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    // the rows and the job status stay readable
    expect(w.findAll('[data-testid^="custom-patterns-row-"]').length).toBe(1)
    expect(w.text()).toContain('Matched 0')
    // never a verb the server would 403
    expect(w.find('[data-testid="custom-patterns-edit-pat_01TEST"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-patterns-toggle-active-pat_01TEST"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-patterns-backfill-pat_01TEST"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-patterns-new"]').exists()).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the edit editor opens UNDER THE EDITED ROW, the create editor under New (round 3 P2)', async () => {
    const w = await mountSection([
      row(),
      row({ id: 'pat_02REF', targetDefectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', targetTitle: 'Checkout declines', standalone: false, autoMerge: false, mode: 'supplement' }),
    ])
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-patterns-edit-pat_02REF"]').trigger('click')
    await flushPromises()
    // the editor lives INSIDE the second row's li — not appended below
    // every other row
    const li = w.find('[data-testid="custom-patterns-row-pat_02REF"]')
    expect(li.find('[data-testid="custom-patterns-edit-editor"]').exists()).toBe(true)
    expect(w.find('[data-testid="custom-patterns-new"]').exists()).toBe(false)
    // the row's own verbs collapse (one armed surface per row)
    expect(li.find('[data-testid="custom-patterns-edit-pat_02REF"]').exists()).toBe(false)
    await li.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-edit-editor"]').exists()).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })
})

// ── ResultDefectLinks: the manual secondary ─────────────────────────

describe('ResultDefectLinks (the manual secondary verb)', () => {
  /** anonymous = auth=none's everyone-admin: the triage plane is open.
   *  The picker rides TorPopover: its panel renders at body level. */
  function mountLinks(
    links: { defectId: string; title: string; state: string; kind: string; createdAt: number }[],
    profile: Record<string, unknown> | null = { kind: 'anonymous' },
    opts: { resultId?: string; runRef?: string } = {},
  ) {
    const resultId = opts.resultId ?? 'res_01R'
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.profile = profile as never
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      if (path.endsWith('/defects') && (opts?.method ?? 'GET') === 'GET' && !path.includes('results'))
        return Promise.resolve({
          data: [
            { id: 'dfc_01NEW0000000000000000000', title: 'Flaky retry storm', state: 'known', occurrences: 3 },
          ],
          page: { total: 1 },
        })
      if (path.endsWith('/defects') && opts?.method === 'POST')
        return Promise.resolve({ data: { defectId: 'dfc_01NEW0000000000000000000', title: 'Flaky retry storm', state: 'known', kind: 'manual', createdAt: now } })
      if (/\/results\/[^/]+\/defects\/[^/]+$/.test(path) && opts?.method === 'DELETE')
        return Promise.resolve(undefined)
      if (path.includes('/results/') && path.endsWith('/defects'))
        return Promise.resolve({ data: links })
      return Promise.resolve({ data: {} })
    })
    const w = mount(ResultDefectLinks, {
      props: { project: 'p1', resultId, ...(opts.runRef ? { runRef: opts.runRef } : {}) },
      global: {
        plugins: [pinia],
        components: { RouterLink: { props: ['to'], template: '<a href="#"><slot /></a>' } },
      },
      attachTo: document.body,
    })
    return flushPromises().then(() => w)
  }

  const matchRow = { defectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', title: 'Checkout declines', state: 'known', kind: 'match', createdAt: now - 90_000 }
  const manualRow = { defectId: 'dfc_01MANUAL0000000000000000X', title: 'Login 500s', state: 'new', kind: 'manual', createdAt: now - 50_000 }
  const customRow = { defectId: 'dfc_01CUSTOM0000000000000000Z', title: 'Card form timeout', state: 'known', kind: 'custom', createdAt: now - 30_000 }

  it('the match row is THE defect; secondaries are evidence chips with their title and kind in words (U11)', async () => {
    const w = await mountLinks([matchRow, manualRow, customRow])
    const primary = w.find('[data-testid="result-defect-links-primary-dfc_01M7XRVC02DRKHN6N2J471Q0NB"]')
    expect(primary.exists()).toBe(true)
    expect(primary.text()).toContain('the defect')
    expect(primary.text()).toContain('DFC-471Q0NB') // the entity-id display law
    // the primary is a link to the defect, never detachable (no x)
    expect(primary.element.tagName).toBe('A')
    const chips = w.findAll('[data-testid^="result-defect-links-chip-"]')
    expect(chips).toHaveLength(2)
    // the evidence chips carry their TITLE (a step quieter than the
    // primary) + their kind in words
    expect(chips[0]!.text()).toContain('Login 500s')
    expect(chips[0]!.text()).toContain('added by hand')
    expect(chips[1]!.text()).toContain('Card form timeout')
    expect(chips[1]!.text()).toContain('also matched by a pattern')
  })

  it('the verbs role-gate (S8): a reader without the triage plane sees no verbs', async () => {
    const w = await mountLinks([matchRow, manualRow], {
      kind: 'key',
      name: 'viewer-key',
      scopes: ['read:*'],
      projects: [],
    })
    expect(w.find('[data-testid="result-defect-links-attach"]').exists()).toBe(false)
    expect(w.find('[data-testid="result-defect-links-detach-dfc_01MANUAL0000000000000000X"]').exists()).toBe(false)
    // the links themselves stay readable
    expect(w.find('[data-testid="result-defect-links-primary-dfc_01M7XRVC02DRKHN6N2J471Q0NB"]').exists()).toBe(true)
  })

  it('the attach picker is a combobox on the popover engine (U10) and POSTs the manual link', async () => {
    const w = await mountLinks([matchRow])
    const trigger = w.find('[data-testid="result-defect-links-attach"]')
    expect(trigger.attributes('aria-haspopup')).toBe('listbox')
    await trigger.trigger('click')
    await flushPromises()
    const pop = document.body.querySelector('[data-testid="result-defect-links-picker"]')
    expect(pop).toBeTruthy()
    // the panel rides the engine's layer container at body level
    expect((pop as HTMLElement).closest('[data-tor-layer]')).toBeTruthy()
    const input = pop!.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
    expect(input.getAttribute('role')).toBe('combobox')
    expect(input.getAttribute('aria-expanded')).toBe('false')
    input.value = 'flaky'
    input.dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300)) // the picker's debounce
    await flushPromises()
    const list = pop!.querySelector('[role="listbox"]')
    expect(list).toBeTruthy()
    expect(input.getAttribute('aria-controls')).toBe(list!.id)
    const opt = list!.querySelector('[data-testid="result-defect-links-pick-dfc_01NEW0000000000000000000"]') as HTMLElement
    expect(opt).toBeTruthy()
    expect(opt.getAttribute('role')).toBe('option')
    expect(input.getAttribute('aria-activedescendant')).toBe(opt.id) // parked on the first pickable row
    // ↓/↑ walk the options through aria-activedescendant
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    await nextTick()
    expect(input.getAttribute('aria-activedescendant')).toBe(opt.id)
    // Enter picks the active option
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    const post = calls().find((c) => c.path.includes('/results/') && c.path.endsWith('/defects') && c.method === 'POST')
    expect(post).toBeTruthy()
    expect(post!.body).toEqual({ defectId: 'dfc_01NEW0000000000000000000' })
    expect(w.emitted('changed')).toBeTruthy()
    w.unmount()
    document.body.innerHTML = ''
  })

  it('a pasted DISPLAY form (DFC-XXXXXXX) says so honestly, never \u201cNo matching defect\u201d (U9)', async () => {
    const w = await mountLinks([matchRow])
    await w.find('[data-testid="result-defect-links-attach"]').trigger('click')
    await flushPromises()
    const input = document.body.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
    input.value = 'DFC-471Q0NB'
    input.dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300))
    await flushPromises()
    const note = document.body.querySelector('[data-testid="result-defect-links-picker-display-form"]')
    expect(note).toBeTruthy()
    expect(note!.textContent).toContain('no lookup by it')
    expect(document.body.querySelector('[data-testid="result-defect-links-picker-rows"]')).toBeNull()
    w.unmount()
    document.body.innerHTML = ''
  })

  it('detach is a two-step verb that FAILS on a one-step (S4)', async () => {
    const w = await mountLinks([matchRow, manualRow])
    // the match row carries NO detach control at all
    expect(w.find('[data-testid="result-defect-links-primary-dfc_01M7XRVC02DRKHN6N2J471Q0NB"]').find('[data-testid^="result-defect-links-detach-"]').exists()).toBe(false)
    // step one arms; NOTHING hits the wire before the confirm
    await w.find('[data-testid="result-defect-links-detach-dfc_01MANUAL0000000000000000X"]').trigger('click')
    expect(w.find('[data-testid="result-defect-links-detach-ok-dfc_01MANUAL0000000000000000X"]').exists()).toBe(true)
    expect(calls().some((c) => c.method === 'DELETE')).toBe(false)
    // Keep disarms; still nothing on the wire
    await w.find('[data-testid="result-defect-links-detach-cancel"]').trigger('click')
    expect(w.find('[data-testid="result-defect-links-detach-ok-dfc_01MANUAL0000000000000000X"]').exists()).toBe(false)
    expect(calls().some((c) => c.method === 'DELETE')).toBe(false)
    // the confirmed detach targets THE CLICKED id
    await w.find('[data-testid="result-defect-links-detach-dfc_01MANUAL0000000000000000X"]').trigger('click')
    await w.find('[data-testid="result-defect-links-detach-ok-dfc_01MANUAL0000000000000000X"]').trigger('click')
    await flushPromises()
    const del = calls().find((c) => c.method === 'DELETE' && /\/results\/[^/]+\/defects\//.test(c.path))
    expect(del).toBeTruthy()
    expect(del!.path).toContain('dfc_01MANUAL0000000000000000X')
    expect(w.emitted('changed')).toBeTruthy()
  })

  it('arming detach moves focus onto the confirm control (S8)', async () => {
    const w = await mountLinks([matchRow, manualRow])
    await w.find('[data-testid="result-defect-links-detach-dfc_01MANUAL0000000000000000X"]').trigger('click')
    await nextTick()
    const ok = w.find('[data-testid="result-defect-links-detach-ok-dfc_01MANUAL0000000000000000X"]').element as HTMLElement
    expect(document.activeElement).toBe(ok)
  })

  it('the empty state states the primary law and still offers the verb', async () => {
    const w = await mountLinks([])
    expect(w.find('[data-testid="result-defect-links-empty"]').text()).toContain('No defect routed to this failure yet')
    expect(w.find('[data-testid="result-defect-links-attach"]').exists()).toBe(true)
  })

  // ── the case scope (fix-caseview-verb): the latest-failure ruling ──

  it('the case scope names the run in the header, and picking arms a run-naming confirm — nothing on the wire before its verb (the scope is never a guess)', async () => {
    const w = await mountLinks([matchRow], { kind: 'anonymous' }, { runRef: 'nightly-2026-11-24' })
    // the section's own header names the target run before any verb
    const section = w.find('[data-testid="result-defect-links"]')
    expect(section.text()).toContain('Latest failure in')
    expect(section.text()).toContain('nightly-2026-11-24')
    expect(section.attributes('aria-label')).toContain('nightly-2026-11-24')
    await w.find('[data-testid="result-defect-links-attach"]').trigger('click')
    await flushPromises()
    const input = document.body.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
    input.value = 'flaky'
    input.dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300)) // the picker's debounce
    await flushPromises()
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    // the confirm is armed IN the picker, its copy NAMES THE RUN, and
    // NOTHING hit the wire yet (the two-step law on the attach)
    const strip = document.body.querySelector('[data-testid="result-defect-links-attach-confirm"]')
    expect(strip).toBeTruthy()
    expect(strip!.textContent).toContain('nightly-2026-11-24')
    expect(strip!.textContent).toContain('latest failure')
    expect(calls().some((c) => c.method === 'POST')).toBe(false)
    // the strip's open moves focus onto its verb (the S8 law)
    const verb = strip!.querySelector('[data-testid="result-defect-links-attach-confirm-verb"]') as HTMLElement
    expect(document.activeElement).toBe(verb)
    // the verb lands the manual link on THE RESULT the scope named
    verb.click()
    await flushPromises()
    const post = calls().find((c) => c.method === 'POST')
    expect(post).toBeTruthy()
    expect(post!.path).toContain('/results/res_01R/defects')
    expect(post!.body).toEqual({ defectId: 'dfc_01NEW0000000000000000000' })
    expect(w.emitted('changed')).toBeTruthy()
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the case scope confirm cancels back to the picker with focus on the combobox, still nothing on the wire', async () => {
    const w = await mountLinks([matchRow], { kind: 'anonymous' }, { runRef: 'nightly-2026-11-24' })
    await w.find('[data-testid="result-defect-links-attach"]').trigger('click')
    await flushPromises()
    const input = document.body.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
    input.value = 'flaky'
    input.dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300))
    await flushPromises()
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    const strip = document.body.querySelector('[data-testid="result-defect-links-attach-confirm"]') as HTMLElement
    expect(strip).toBeTruthy()
    ;(strip.querySelector('[data-strip-cancel]') as HTMLElement).click()
    await flushPromises()
    // back to the picker: the combobox returns (with focus), the strip is gone
    expect(document.body.querySelector('[data-testid="result-defect-links-attach-confirm"]')).toBeNull()
    const input2 = document.body.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
    expect(input2).toBeTruthy()
    expect(document.activeElement).toBe(input2)
    expect(calls().some((c) => c.method === 'POST')).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the case scope empty state names the run too', async () => {
    const w = await mountLinks([], { kind: 'anonymous' }, { runRef: 'nightly-2026-11-24' })
    expect(w.find('[data-testid="result-defect-links-empty"]').text()).toContain('No defect routed to the latest failure in nightly-2026-11-24 yet')
    w.unmount()
    document.body.innerHTML = ''
  })
})
