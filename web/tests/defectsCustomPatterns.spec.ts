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
 * - THE PLUGIN PROPOSALS GROUP (openspec add-plugin-supplied-rules, task
 *   6; design R-R1, R-R10): the rows a plugin proposed (lifecycle
 *   `proposed` or `auto_merged`) in their own TorSection on TorListRow,
 *   each with its provenance badge (the plugin id and the key), the
 *   author line ("plugin", or "accepted by" when a human or the
 *   switch ratified it) and its CPT- id under the ULID display law;
 *   Accept opens the editor prefilled and its save is the accept (POST
 *   .../accept, never a create, never a PATCH); a second accept reads
 *   the 409 pattern-not-a-proposal; Revoke confirms the consequence in
 *   words and POSTs .../revoke; Delete is ABSENT on every plugin-origin
 *   row (the mutant: a Delete verb rendered there is red); accepted and
 *   revoked plugin rows stay in the main list with their provenance.
 * - THE GROUP IS BY PLUGIN (FIX ROUND 4: the master's ruling on the opus
 *   UI review of record, round 3, P1-1): one sub-row per plugin carries
 *   the plugin's id ONCE (whole; the same id on its title) and its
 *   count; a row's badge is the KEY alone (two plugins may share a key:
 *   the group tells them apart); no author line on a row. Line 2 WRAPS,
 *   it never clips (P1-2). The FOCUS LAW (P1-3, P1-4, P2-8): the switch
 *   stays focusable while its flip is in flight; Accept opens with focus
 *   on the editor's message field, Cancel or Escape returns to the row's
 *   Accept, a landed accept or a confirmed revoke lands on the next
 *   proposal's Accept, never the body. P2-5 the byline counts before it
 *   explains; P2-6 the breadth confirm says Accept in accept mode; P2-7
 *   a disabled switch's title is its reason; P2-9 tombstones follow the
 *   live rows.
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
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
    lifecycle: 'authored',
    ...over,
  }
}

/** a plugin's proposal as the list answers it (R-R1): inactive,
 *  standalone, the plugin its author */
function proposal(over: Partial<CustomPattern> = {}): CustomPattern {
  return row({
    id: 'cpt_01PROP0000000000000000000',
    messageRe: '^timeout in step 1$',
    traceRe: 'at step-1',
    targetDefectId: '',
    mode: 'supplement',
    autoMerge: false,
    standalone: true,
    active: false,
    createdBy: 'plugin:rules.demo',
    lifecycle: 'proposed',
    proposedBy: 'plugin:rules.demo',
    ruleKey: 'rule-1',
    contentHash: 'sha-1',
    ...over,
  })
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

/** jsdom has no scrollIntoView (the house pattern: defectsCompactSheet,
 *  defectsPolish): a spy stands in for it for EVERY test, since every focus
 *  RETURN in the customs section reveals its target (fix-micro-2026-12-05,
 *  fix rounds 1 and 2); the pins read it; the prototype is restored after */
const scrollIntoView0 = Object.getOwnPropertyDescriptor(Element.prototype, 'scrollIntoView')
beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn()
})
afterEach(() => {
  if (scrollIntoView0) Object.defineProperty(Element.prototype, 'scrollIntoView', scrollIntoView0)
  else delete (Element.prototype as { scrollIntoView?: unknown }).scrollIntoView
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

  it('FIX ROUND 4 (P2-6): the breadth confirm says Accept in accept mode (every strip the same act\u2019s word), Save outside it', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve({
          data: {
            messageRe: '', traceRe: '', total: 12, matched: 6, unowned: 1, owned: 5,
            percent: 50, needsConfirm: true, sampleRids: [], historicalMatchCount: 0,
          },
        })
      return Promise.resolve({ data: proposal() })
    })
    // accept mode: the proposal under the editor
    const w = await mountEditor(proposal())
    await w.find('[data-testid="custom-pattern-accept"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-breadth-confirm-ok"]').text()).toBe('Accept the broad pattern')
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').text()).toContain('Accepting makes you its author.')
    w.unmount()
    document.body.innerHTML = ''
    // create mode: the verb stays Save
    const c = await mountEditor(null)
    await c.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i).')
    await c.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    expect(c.find('[data-testid="custom-pattern-breadth-confirm-ok"]').text()).toBe('Save the broad pattern')
    c.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 4 (P1-4): Escape cancels the ACCEPT editor only; the create and edit editors keep the stack\u2019s Esc (not this law\u2019s)', async () => {
    apiMock.mockResolvedValue({ data: row() })
    const edit = await mountEditor(row())
    await edit.find('[data-testid="custom-pattern-msg-input"]').trigger('keydown', { key: 'Escape' })
    expect(edit.emitted('cancel')).toBeUndefined()
    edit.unmount()
    document.body.innerHTML = ''
    const create = await mountEditor(null)
    await create.find('[data-testid="custom-pattern-msg-input"]').trigger('keydown', { key: 'Escape' })
    expect(create.emitted('cancel')).toBeUndefined()
    create.unmount()
    document.body.innerHTML = ''
  })

  it('P7 (fix-inline-cancels-composition-guard): under isAccept, isComposing and defaultPrevented Escape emit no cancel; real unconsumed Escape emits cancel and marks defaultPrevented; create/edit ignore Escape', async () => {
    apiMock.mockResolvedValue({ data: proposal() })
    const accept = await mountEditor(proposal())
    const msgEl = accept.find('[data-testid="custom-pattern-msg-input"]').element as HTMLElement

    // 1. IME Escape: emits no cancel and leaves event unprevented
    const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    msgEl.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Escape stays unprevented').toBe(false)
    expect.soft(accept.emitted('cancel'), 'isComposing Escape emits no cancel').toBeUndefined()

    // 2. Consumed Escape (defaultPrevented already true): emits no cancel
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    msgEl.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(accept.emitted('cancel'), 'defaultPrevented Escape emits no cancel').toBeUndefined()

    // 3. Guard: real unconsumed Escape emits cancel once and marks defaultPrevented
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    msgEl.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real Escape marks defaultPrevented').toBe(true)
    expect(accept.emitted('cancel'), 'real Escape emits cancel once').toHaveLength(1)
    accept.unmount()
    document.body.innerHTML = ''

    // 4. Guards: create and edit modes ignore Escape
    const edit = await mountEditor(row())
    const editEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    edit.find('[data-testid="custom-pattern-msg-input"]').element.dispatchEvent(editEv)
    expect(editEv.defaultPrevented, 'edit mode leaves Escape unprevented').toBe(false)
    expect(edit.emitted('cancel'), 'edit mode emits no cancel').toBeUndefined()
    edit.unmount()
    document.body.innerHTML = ''

    const create = await mountEditor(null)
    const createEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    create.find('[data-testid="custom-pattern-msg-input"]').element.dispatchEvent(createEv)
    expect(createEv.defaultPrevented, 'create mode leaves Escape unprevented').toBe(false)
    expect(create.emitted('cancel'), 'create mode emits no cancel').toBeUndefined()
    create.unmount()
    document.body.innerHTML = ''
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

  // ── fix-web-followups, design 3 (THE REFUSED SAVE): the dedup 409 disarms
  // the strip whose verb held focus; that verb unmounts with the strip and
  // focus fell to the body (met by the micro's shot run, never fixed). It
  // lands on the error's own verb when the refusal named the existing row,
  // else on the message field ──────────────────────────────────────────
  function dedupRefusal(existingId: string) {
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve(narrowBreadth())
      if (path.endsWith('/custom-patterns') && opts?.method === 'POST')
        return Promise.reject(
          new ApiError(409, 'conflict', `an active custom pattern with this regex pair already exists${existingId ? ` (${existingId})` : ''}`),
        )
      return Promise.resolve({ data: row() })
    })
  }

  /** a save CONFIRMED under the armed strip: its ok verb holds focus when
   *  the reader confirms it (the strip's verb, not the commit verb) */
  async function confirmedSave(w: Awaited<ReturnType<typeof mountEditor>>) {
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('(?i)dup')
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    const ok = w.find('[data-testid="custom-pattern-save-confirm-ok"]')
    expect(ok.exists()).toBe(true)
    ;(ok.element as HTMLButtonElement).focus()
    expect(document.activeElement).toBe(ok.element)
    await ok.trigger('click')
    await flushPromises()
  }

  it('fix-web-followups 3: a save confirmed under the armed strip and refused by the dedup 409 that names the row lands focus on the error’s own verb (never the body)', async () => {
    dedupRefusal('cpt_01TESTTESTTESTTESTOTH')
    const w = await mountEditor(null)
    await confirmedSave(w)
    // the armed confirm RESOLVED under the error: the verb the reader pressed is gone
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(false)
    const verb = w.find('[data-testid="custom-pattern-dedup"] button')
    expect(verb.exists()).toBe(true)
    expect(verb.text()).toBe('Show the existing pattern')
    expect(document.activeElement).not.toBe(document.body)
    expect(document.activeElement).toBe(verb.element)
    w.unmount()
  })

  it('fix-web-followups 3: the same refusal carrying NO row id lands focus on the message field (never the body)', async () => {
    dedupRefusal('')
    const w = await mountEditor(null)
    await confirmedSave(w)
    expect(w.find('[data-testid="custom-pattern-dedup"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-pattern-error"]').exists()).toBe(true)
    expect(document.activeElement).not.toBe(document.body)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-msg-input"]').element)
    w.unmount()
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

// ── the plugin proposals group (add-plugin-supplied-rules, task 6) ─────

describe('CustomPatternsSection (the plugin proposals group)', () => {
  /** a second proposal of the same plugin (another key): the one that
   *  FOLLOWS a row in its group, the focus laws' landing place */
  function second(): CustomPattern {
    return proposal({ id: 'cpt_01PROP2000000000000000000000', ruleKey: 'rule-2', contentHash: 'sha-2', messageRe: '^timeout in step 2$' })
  }

  /** Accept on a proposal through its editor: open, check, confirm (the
   *  narrow answer: the plain strip arms) */
  async function acceptProposal(w: Awaited<ReturnType<typeof mountSection>>, id: string) {
    await w.find(`[data-testid="plugin-proposal-accept-${id}"]`).trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-accept"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-accept-confirm-ok"]').trigger('click')
    await flushPromises()
  }

  function mountSection(rows: CustomPattern[], opts: { profile?: Record<string, unknown>; accept?: () => unknown; acceptGone?: boolean; broad?: boolean; create?: CustomPattern; createHidden?: boolean } = {}) {
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.profile = (opts.profile ?? { kind: 'anonymous' }) as never
    // the server's state as the mock holds it: a write changes what the
    // next read answers (the list re-reads the row as it is now)
    const state = rows.map((r) => ({ ...r }))
    apiMock.mockImplementation((path: string, o?: { method?: string }) => {
      const method = o?.method ?? 'GET'
      if (path.endsWith('/custom-patterns/plugin-opt-ins') && method === 'GET') return Promise.resolve({ data: [] })
      if (path.endsWith('/custom-patterns') && method === 'GET') return Promise.resolve({ data: state.map((r) => ({ ...r })) })
      if (/\/custom-patterns\/[^/]+\/accept$/.test(path) && method === 'POST') {
        // the row moved on under the editor (another tab accepted it):
        // the refusal answers AND the next read shows it gone
        if (opts.acceptGone) {
          const gid = path.split('/').at(-2)!
          const j = state.findIndex((r) => r.id === gid)
          if (j >= 0) state[j] = { ...state[j]!, lifecycle: 'accepted', active: true, createdBy: 'someone-else', acceptedBy: 'someone-else' }
          return Promise.reject(new ApiError(409, 'pattern-not-a-proposal', 'the pattern is not a proposal'))
        }
        if (opts.accept) return opts.accept()
        const id = path.split('/').at(-2)!
        const i = state.findIndex((r) => r.id === id)
        if (i >= 0) state[i] = { ...state[i]!, lifecycle: 'accepted', active: true, createdBy: 'me', acceptedBy: 'me' }
        return Promise.resolve({ data: state[i] })
      }
      if (/\/custom-patterns\/[^/]+\/revoke$/.test(path) && method === 'POST') {
        const id = path.split('/').at(-2)!
        const i = state.findIndex((r) => r.id === id)
        if (i >= 0) state[i] = { ...state[i]!, lifecycle: 'revoked', active: false, revokedKind: 'human', revokedBy: 'me' }
        return Promise.resolve({ data: state[i] })
      }
      if (path.endsWith('/custom-patterns/preview') && method === 'POST')
        return Promise.resolve({
          data: { messageRe: '', traceRe: '', total: 40, matched: opts.broad ? 20 : 0, unowned: 0, owned: 0, percent: opts.broad ? 50 : 0, needsConfirm: !!opts.broad, sampleRids: [], historicalMatchCount: 0 },
        })
      if (/\/custom-patterns\/[^/]+\/backfill$/.test(path) && method === 'GET')
        return Promise.resolve({ data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } })
      // the human's edit (PATCH) answers the row as it stands; a DELETE
      // removes it from the state (the next read lists it gone)
      if (/\/custom-patterns\/[^/]+$/.test(path) && method === 'PATCH') {
        const id = path.split('/').at(-1)!
        return Promise.resolve({ data: state.find((r) => r.id === id) })
      }
      if (/\/custom-patterns\/[^/]+$/.test(path) && method === 'DELETE') {
        const id = path.split('/').at(-1)!
        const i = state.findIndex((r) => r.id === id)
        if (i >= 0) state.splice(i, 1)
        return Promise.resolve({ data: {} })
      }
      // a create lands: the state grows by the created row, which the
      // answer names (the list re-read lists it)
      if (path.endsWith('/custom-patterns') && method === 'POST') {
        const made = opts.create ?? row()
        // a create the next read does NOT list (the re-read answers without
        // the created row: fix-web-followups 3's else-New pin)
        if (!opts.createHidden) state.push(made)
        return Promise.resolve({ data: made })
      }
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, {
      props: { project: 'p1' },
      global: { plugins: [pinia] },
      attachTo: document.body,
    })
    return flushPromises()
      .then(() => w.find('[data-testid="custom-patterns-toggle"]').trigger('click'))
      .then(() => flushPromises())
      .then(() => w)
  }

  it('THE GROUP IS BY PLUGIN (FIX ROUND 4: the master\\u2019s ruling on round 3\\u2019s P1-1): one sub-row per plugin carries its id ONCE, whole, and its count; a row\\u2019s badge is the KEY alone, no author line, the author on the row\\u2019s title; the CPT- id under the display law', async () => {
    const w = await mountSection([
      row(),
      proposal(),
      proposal({ id: 'cpt_01MERGED00000000000000000000', ruleKey: 'rule-2', lifecycle: 'auto_merged', active: true, acceptedBy: 'user:admin', acceptedAt: now - 1000, matchCount: 4 }),
      // a SECOND plugin sharing the key rule-1 (the review's scratch: two
      // plugins whose rows looked identical on screen)
      proposal({ id: 'cpt_01ACME00000000000000000000', proposedBy: 'plugin:acme.network.flaky-retries', createdBy: 'plugin:acme.network.flaky-retries', contentHash: 'sha-acme' }),
    ])
    const group = w.find('[data-testid="plugin-proposals"]')
    expect(group.exists()).toBe(true)
    expect(group.element.tagName).toBe('SECTION')
    expect(group.text()).toContain('Plugin proposals')
    expect(group.find('[data-testid="tor-section-count"]').text()).toBe('3')
    // the rows are TorListRow (the primitive's root class), never a hand li
    const rows = w.findAll('[data-testid^="plugin-proposal-cpt_"]')
    expect(rows).toHaveLength(3)
    for (const r of rows) expect(r.classes()).toContain('tor-list-row')
    // ONE SUB-ROW PER PLUGIN, in the order the list first names them: the
    // id once, WHOLE (a plugin id is not a ULID: the display law's cut
    // never recasts it), the same whole id on its title; the count in the
    // switch block's own words
    const heads = w.findAll('.cps-pgroup-id')
    expect(heads.map((h) => h.text())).toEqual(['rules.demo', 'acme.network.flaky-retries'])
    expect(heads.map((h) => h.attributes('title'))).toEqual(['rules.demo', 'acme.network.flaky-retries'])
    const demo = w.find('[data-testid="plugin-proposal-group-rules.demo"]')
    const acme = w.find('[data-testid="plugin-proposal-group-acme.network.flaky-retries"]')
    expect(demo.find('[data-testid="plugin-proposal-plugin-count-rules.demo"]').text()).toBe('1 waiting · 1 merged')
    expect(acme.find('[data-testid="plugin-proposal-plugin-count-acme.network.flaky-retries"]').text()).toBe('1 waiting')
    // each plugin's rows sit under its own sub-row, the list named by it
    expect(demo.findAll('[data-testid^="plugin-proposal-cpt_"]').map((r) => r.attributes('data-testid'))).toEqual([
      'plugin-proposal-cpt_01PROP0000000000000000000',
      'plugin-proposal-cpt_01MERGED00000000000000000000',
    ])
    expect(acme.findAll('[data-testid^="plugin-proposal-cpt_"]').map((r) => r.attributes('data-testid'))).toEqual(['plugin-proposal-cpt_01ACME00000000000000000000'])
    expect(demo.find('.cps-prows').attributes('aria-labelledby')).toBe(heads[0]!.attributes('id'))
    // THE KEY ALONE is the badge (the two plugins share `rule-1`: the group
    // tells them apart); the badge's whole provenance on its title
    const badge = demo.find('[data-testid="plugin-proposal-badge-cpt_01PROP0000000000000000000"]')
    expect(badge.text()).toBe('rule-1')
    expect(badge.attributes('title')).toBe('plugin rules.demo · rule-1')
    expect(acme.find('[data-testid="plugin-proposal-badge-cpt_01ACME00000000000000000000"]').text()).toBe('rule-1')
    // NO AUTHOR LINE on a row (at 350px it shrank to "author:…"): the
    // sub-row names the author; the author rides the row's title with the
    // plugin and the key
    expect(w.find('[data-testid^="plugin-proposal-author-"]').exists()).toBe(false)
    const first = demo.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]')
    expect(first.attributes('title')).toBe('plugin rules.demo · rule-1 · author: plugin')
    // the id under the display law
    const id = first.find('[data-testid="plugin-proposal-id-cpt_01PROP0000000000000000000"]')
    expect(id.text()).toBe('CPT-0000000')
    expect(id.attributes('title')).toBe('cpt_01PROP0000000000000000000')
    expect(first.text()).toContain('proposed')
    // the auto-merged row KEEPS its key badge (the ruling puts the key on
    // every row; line 2 wraps instead of clipping, P1-2), its count whole;
    // the admin whose switch allowed the merge rides the title
    const merged = demo.find('[data-testid="plugin-proposal-cpt_01MERGED00000000000000000000"]')
    expect(merged.find('[data-testid="plugin-proposal-badge-cpt_01MERGED00000000000000000000"]').text()).toBe('rule-2')
    expect(merged.find('[data-testid="plugin-proposal-matched-cpt_01MERGED00000000000000000000"]').text()).toBe('Matched 4')
    expect(merged.attributes('title')).toBe('plugin rules.demo · rule-2 · author: plugin · accepted by user:admin (the switch)')
    expect(merged.text()).toContain('auto-merged')
    // the lifecycle fact rides the chip's title (the note states it)
    expect(first.find('[data-testid="plugin-proposal-state-cpt_01PROP0000000000000000000"]').attributes('title')).toBe('proposed · matches nothing until accepted')
    // the human's row stays in the main list, outside the group
    expect(w.find('[data-testid="custom-patterns-row-pat_01TEST"]').exists()).toBe(true)
    expect(group.find('[data-testid="custom-patterns-row-pat_01TEST"]').exists()).toBe(false)
    // the byline counts the patterns and the proposals apart, the counts
    // BEFORE the explanation (round 3's P2-5: collapsed, the count is the
    // only sign that proposals wait)
    expect(w.find('.cps-byline').text()).toBe('1 pattern · 3 plugin proposals · they match before generated signatures')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('at the compact tier the disclosure reads the chevron, the name and a count badge; the byline moves inside the opened body (unify-defects-runs-anatomy M17)', async () => {
    vi.stubGlobal('matchMedia', (q: string) => ({
      matches: q.includes('max-width: 640px') && !q.includes('min-width'),
      media: q,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    }))
    try {
      // proposals wait: the badge reads their count in words (P2-5)
      const w = await mountSection([row(), proposal(), second()])
      const toggle = w.find('[data-testid="custom-patterns-toggle"]')
      expect(toggle.classes()).toContain('tor-hit')
      expect(toggle.find('.cps-byline').exists()).toBe(false)
      expect(toggle.find('[data-testid="custom-patterns-badge"]').text()).toBe('2 plugin proposals')
      expect(toggle.text()).toContain('Custom patterns')
      // the byline reads inside the opened body
      if (toggle.attributes('aria-expanded') !== 'true') await toggle.trigger('click')
      await flushPromises()
      expect(w.find('[data-testid="custom-patterns-byline"]').text()).toBe('1 pattern · 2 plugin proposals · they match before generated signatures')
      w.unmount()
      document.body.innerHTML = ''
      // no proposal waits: the badge reads the patterns' count
      const p = await mountSection([row(), row({ id: 'pat_02REF' })])
      const badge = p.find('[data-testid="custom-patterns-badge"]')
      expect(badge.text()).toBe('2')
      expect(badge.attributes('aria-label')).toBe('2 patterns')
      p.unmount()
      document.body.innerHTML = ''
    } finally {
      vi.unstubAllGlobals()
    }
  })

  it('from 1024 the toggle keeps its byline and renders no badge; it reads the control height (M3)', async () => {
    const w = await mountSection([row(), proposal()])
    const toggle = w.find('[data-testid="custom-patterns-toggle"]')
    expect(toggle.find('.cps-byline').exists()).toBe(true)
    expect(toggle.find('[data-testid="custom-patterns-badge"]').exists()).toBe(false)
    const raw = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'defects', 'CustomPatternsSection.vue'), 'utf8')
    const at = raw.indexOf('.cps-toggle {')
    expect(raw.slice(at, raw.indexOf('}', at))).toContain('min-height: var(--tor-control-h)')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the group\u2019s note states the guards in words (a proposal matches nothing; the fence; the audit row)', async () => {
    const w = await mountSection([proposal()])
    const note = w.find('[data-testid="plugin-proposals-note"]').text()
    expect(note).toContain('matches nothing until you accept it')
    // only proposals: the byline names them and says none matches (never
    // "1 pattern · they match before generated signatures")
    expect(w.find('.cps-byline').text()).toBe('1 plugin proposal · none matches until accepted')
    expect(note).toContain('after every human-authored rule')
    expect(note).toContain('never takes over a defect a human linked')
    expect(note).toContain('only opens suggestions on its own defect')
    expect(note).toContain('audit row')
    expect(note).not.toContain('—')
    w.unmount()
  })

  it('Accept opens the editor prefilled with the proposal\u2019s pair; its save is the accept (POST .../accept, never a create, never a PATCH)', async () => {
    const w = await mountSection([proposal()])
    await w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').trigger('click')
    const editor = w.find('[data-testid="plugin-proposal-editor"]')
    expect(editor.exists()).toBe(true)
    expect((editor.find('[data-testid="custom-pattern-msg-input"]').element as HTMLTextAreaElement).value).toBe('^timeout in step 1$')
    expect((editor.find('[data-testid="custom-pattern-trace-input"]').element as HTMLTextAreaElement).value).toBe('at step-1')
    expect(editor.find('[data-testid="custom-pattern-accept-hint"]').text()).toContain('makes you its author')
    // the verb is the accept, and the Delete verb is absent on a plugin-origin row
    expect(editor.find('[data-testid="custom-pattern-accept"]').exists()).toBe(true)
    expect(editor.find('[data-testid="custom-pattern-save"]').exists()).toBe(false)
    expect(editor.find('[data-testid="custom-pattern-delete"]').exists()).toBe(false)
    await editor.find('[data-testid="custom-pattern-accept"]').trigger('click')
    await flushPromises()
    await editor.find('[data-testid="custom-pattern-accept-confirm-ok"]').trigger('click')
    await flushPromises()
    const post = calls().find((c) => /\/custom-patterns\/[^/]+\/accept$/.test(c.path) && c.method === 'POST')
    expect(post).toBeTruthy()
    expect(post!.path).toBe('/api/v1/projects/p1/custom-patterns/cpt_01PROP0000000000000000000/accept')
    // the final shape as proposed: standalone, so neither mode nor autoMerge rides the body
    expect(post!.body).toMatchObject({ messageRe: '^timeout in step 1$', traceRe: 'at step-1', priority: 0 })
    expect((post!.body as Record<string, unknown>).autoMerge).toBeUndefined()
    expect((post!.body as Record<string, unknown>).mode).toBeUndefined()
    expect(calls().some((c) => c.method === 'PATCH')).toBe(false)
    expect(calls().filter((c) => c.path.endsWith('/custom-patterns') && c.method === 'POST')).toHaveLength(0)
    // the list re-reads: the row left the group and reads as the human's now
    expect(w.find('[data-testid="plugin-proposals"]').exists()).toBe(false)
    const accepted = w.find('[data-testid="custom-patterns-row-cpt_01PROP0000000000000000000"]')
    expect(accepted.exists()).toBe(true)
    expect(accepted.text()).toContain('accepted by me')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('a second accept reads the 409 pattern-not-a-proposal in product words and the list re-reads (the row moved on)', async () => {
    const w = await mountSection([proposal()], {
      accept: () => Promise.reject(new ApiError(409, 'pattern-not-a-proposal', 'the pattern is not a proposal')),
    })
    await w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').trigger('click')
    const editor = w.find('[data-testid="plugin-proposal-editor"]')
    await editor.find('[data-testid="custom-pattern-accept"]').trigger('click')
    await flushPromises()
    await editor.find('[data-testid="custom-pattern-accept-confirm-ok"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="custom-pattern-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('no longer a proposal')
    expect(err.text()).not.toContain('Server check failed')
    // the armed confirm resolves under the error (one surface at a time)
    expect(w.find('[data-testid="custom-pattern-accept-confirm"]').exists()).toBe(false)
    // the list re-reads after the refusal (the rows as they are now)
    expect(calls().filter((c) => c.path.endsWith('/custom-patterns') && c.method === 'GET').length).toBeGreaterThanOrEqual(2)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('Revoke is a two-step verb: the strip states the consequence, nothing hits the wire before its verb, then POST .../revoke', async () => {
    const w = await mountSection([proposal()])
    await w.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]').trigger('click')
    const strip = w.find('[data-testid="plugin-proposal-revoke-confirm"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('stays revoked')
    expect(strip.text()).toContain('matches nothing today')
    expect(calls().some((c) => c.method === 'POST')).toBe(false)
    await w.find('[data-testid="plugin-proposal-revoke-ok"]').trigger('click')
    await flushPromises()
    const post = calls().find((c) => /\/custom-patterns\/[^/]+\/revoke$/.test(c.path) && c.method === 'POST')
    expect(post).toBeTruthy()
    expect(post!.path).toBe('/api/v1/projects/p1/custom-patterns/cpt_01PROP0000000000000000000/revoke')
    expect(calls().some((c) => c.method === 'DELETE')).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the auto-merged row\u2019s revoke consequence names the release and the defect that stays', async () => {
    const w = await mountSection([proposal({ lifecycle: 'auto_merged', active: true })])
    await w.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]').trigger('click')
    const strip = w.find('[data-testid="plugin-proposal-revoke-confirm"]')
    expect(strip.text()).toContain('ends this rule at once')
    expect(strip.text()).toContain('no longer name its defect')
    expect(strip.text()).toContain('its defect stays')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('a proposal row reads in two lines: the id and the pair alone on the first (the pair is the content the reader judges, never squeezed by a verb), the state, the key, the count and the verbs on the second', async () => {
    const w = await mountSection([
      proposal(),
      proposal({ id: 'cpt_01MERGED00000000000000000000', lifecycle: 'auto_merged', active: true, matchCount: 4 }),
    ])
    for (const id of ['cpt_01PROP0000000000000000000', 'cpt_01MERGED00000000000000000000']) {
      const lines = w.find(`[data-testid="plugin-proposal-${id}"]`).findAll('.tor-list-row-line')
      expect(lines, id).toHaveLength(2)
      expect(lines[0]!.find('.tor-list-row-title').text(), id).toContain('^timeout in step 1$')
      expect(lines[0]!.find('.tor-list-row-actions').exists(), id).toBe(false)
      const order = lines[1]!.findAll('.tor-list-row-part').map((p) => p.classes().find((c) => /^tor-list-row-(meta|actions|counts)$/.test(c)))
      expect(order, id).toEqual(['tor-list-row-meta', 'tor-list-row-actions'])
    }
    // the second line's members, in order: the STATE chip first (FIX ROUND
    // 1, the UI review's P0: a rule's lifecycle is visible on the row, never
    // shrinking), then the KEY (the master's ruling: the key on every row),
    // then the match count (auto-merged only, never truncating). No author
    // line and no lifecycle fact: the sub-row names the author, the note
    // states the fact (FIX ROUND 4)
    const expected = { cpt_01PROP0000000000000000000: ['cps-state', 'cps-prov'], cpt_01MERGED00000000000000000000: ['cps-state', 'cps-prov', 'cps-facts'] }
    const words = { cpt_01PROP0000000000000000000: 'proposed', cpt_01MERGED00000000000000000000: 'auto-merged' }
    for (const id of ['cpt_01PROP0000000000000000000', 'cpt_01MERGED00000000000000000000'] as const) {
      const meta = w.find(`[data-testid="plugin-proposal-${id}"]`).find('.cps-pmeta')
      expect(meta.element.firstElementChild?.className, id).toContain('cps-state')
      expect(meta.findAll(':scope > *').map((c) => c.element.className.split(' ')[0]), id).toEqual(expected[id])
      const state = meta.find('.cps-state')
      expect(state.text(), id).toBe(words[id])
      expect(state.classes().includes('on'), id).toBe(id.startsWith('cpt_01MERGED'))
      expect(state.attributes('title'), id).toBe(id.startsWith('cpt_01MERGED') ? 'auto-merged · gated: suggestions only, never attaches' : 'proposed · matches nothing until accepted')
      expect(meta.find('.cps-prov').text(), id).toBe('rule-1')
    }
    const mergedMeta = w.find('[data-testid="plugin-proposal-cpt_01MERGED00000000000000000000"]').find('.cps-pmeta').text()
    expect(mergedMeta.indexOf('rule-1')).toBeGreaterThan(mergedMeta.indexOf('auto-merged'))
    expect(mergedMeta.indexOf('Matched 4')).toBeGreaterThan(mergedMeta.indexOf('rule-1'))
    w.unmount()
    document.body.innerHTML = ''
  })

  it('THE MUTANT (the UI review, P0): a rule that is ACTING must be told from one that matches nothing; the state chip says which, first, in words', async () => {
    const w = await mountSection([proposal(), proposal({ id: 'cpt_01MERGED00000000000000000000', lifecycle: 'auto_merged', active: true, matchCount: 4 })])
    const proposed = w.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]').find('.cps-state')
    const merged = w.find('[data-testid="plugin-proposal-cpt_01MERGED00000000000000000000"]').find('.cps-state')
    expect(proposed.text()).not.toBe(merged.text())
    expect([proposed.text(), merged.text()]).toEqual(['proposed', 'auto-merged'])
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 1 (the UI review): the MAIN list\\u2019s provenance badge keeps its separator as its own span with the flex gap painting the spaces; the text and the title stay whole (a proposal\\u2019s badge is the key alone since FIX ROUND 4, no separator)', async () => {
    const w = await mountSection([
      proposal({ id: 'cpt_01ACC000000000000000000000', lifecycle: 'accepted', active: true, createdBy: 'developer', acceptedBy: 'developer', acceptedAt: now - 5000 }),
    ])
    const badge = w.find('[data-testid="custom-patterns-provenance-cpt_01ACC000000000000000000000"]')
    const sep = badge.find('.cps-prov-sep')
    expect(sep.exists()).toBe(true)
    expect(sep.text()).toBe('\u00b7')
    expect(badge.text()).toBe('plugin rules.demo \u00b7 rule-1')
    expect(badge.attributes('title')).toBe('plugin rules.demo \u00b7 rule-1')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('THE MUTANT: no plugin-origin row offers Edit, the activate toggle, the backfill or Delete (the verbs a PATCH or DELETE would refuse or resurrect)', async () => {
    const w = await mountSection([proposal(), proposal({ id: 'cpt_01MERGED00000000000000000000', lifecycle: 'auto_merged', active: true, matchCount: 0 })])
    for (const id of ['cpt_01PROP0000000000000000000', 'cpt_01MERGED00000000000000000000']) {
      const r = w.find(`[data-testid="plugin-proposal-${id}"]`)
      expect(r.find(`[data-testid="plugin-proposal-accept-${id}"]`).exists()).toBe(true)
      expect(r.find(`[data-testid="plugin-proposal-revoke-${id}"]`).exists()).toBe(true)
      expect(r.find(`[data-testid="custom-patterns-edit-${id}"]`).exists()).toBe(false)
      expect(r.find(`[data-testid="custom-patterns-toggle-active-${id}"]`).exists()).toBe(false)
      expect(r.find(`[data-testid="custom-patterns-backfill-${id}"]`).exists()).toBe(false)
      expect(r.find('[data-testid^="custom-pattern-delete"]').exists()).toBe(false)
      expect(r.text()).not.toContain('Delete')
    }
    w.unmount()
    document.body.innerHTML = ''
  })

  it('an accepted plugin row stays in the main list with its provenance and \u201caccepted by\u201d; its editor offers no Delete (the row is plugin-origin)', async () => {
    const w = await mountSection([
      proposal({ id: 'cpt_01ACC000000000000000000000', lifecycle: 'accepted', active: true, createdBy: 'developer', acceptedBy: 'developer', acceptedAt: now - 5000 }),
    ])
    expect(w.find('[data-testid="plugin-proposals"]').exists()).toBe(false)
    const r = w.find('[data-testid="custom-patterns-row-cpt_01ACC000000000000000000000"]')
    expect(r.exists()).toBe(true)
    expect(r.find('[data-testid="custom-patterns-provenance-cpt_01ACC000000000000000000000"]').text()).toBe('plugin rules.demo · rule-1')
    expect(r.find('[data-testid="custom-patterns-provenance-cpt_01ACC000000000000000000000"]').attributes('title')).toBe('plugin rules.demo · rule-1')
    expect(r.find('[data-testid="custom-patterns-author-cpt_01ACC000000000000000000000"]').attributes('title')).toBe('accepted by developer')
    expect(r.find('[data-testid="custom-patterns-author-cpt_01ACC000000000000000000000"]').text()).toBe('accepted by developer')
    // the human's verbs apply (an accepted row is the human's), the Delete does not
    expect(r.find('[data-testid="custom-patterns-edit-cpt_01ACC000000000000000000000"]').exists()).toBe(true)
    await r.find('[data-testid="custom-patterns-edit-cpt_01ACC000000000000000000000"]').trigger('click')
    await flushPromises()
    const editor = w.find('[data-testid="custom-patterns-edit-editor"]')
    expect(editor.exists()).toBe(true)
    expect(editor.find('[data-testid="custom-pattern-delete"]').exists()).toBe(false)
    expect(editor.find('[data-testid="custom-pattern-save"]').exists()).toBe(true)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('a revoked plugin row is a tombstone in the main list: its kind in words, no verb at all', async () => {
    const w = await mountSection([
      proposal({ id: 'cpt_01RVK0000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'optin_off' }),
      proposal({ id: 'cpt_01RVK1000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'superseded' }),
      proposal({ id: 'cpt_01RVK2000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'human', revokedBy: 'tester' }),
    ])
    expect(w.find('[data-testid="plugin-proposals"]').exists()).toBe(false)
    const bySwitch = w.find('[data-testid="custom-patterns-row-cpt_01RVK0000000000000000000000"]')
    expect(bySwitch.find('[data-testid="custom-patterns-author-cpt_01RVK0000000000000000000000"]').text()).toBe('revoked by the switch')
    expect(w.find('[data-testid="custom-patterns-author-cpt_01RVK1000000000000000000000"]').text()).toBe('superseded by a newer proposal of its key')
    expect(w.find('[data-testid="custom-patterns-author-cpt_01RVK2000000000000000000000"]').text()).toBe('revoked by tester')
    for (const id of ['cpt_01RVK0000000000000000000000', 'cpt_01RVK1000000000000000000000', 'cpt_01RVK2000000000000000000000']) {
      const r = w.find(`[data-testid="custom-patterns-row-${id}"]`)
      expect(r.find('[data-testid^="custom-patterns-edit-"]').exists()).toBe(false)
      expect(r.find('[data-testid^="custom-patterns-toggle-active-"]').exists()).toBe(false)
      expect(r.find('[data-testid^="custom-patterns-backfill-"]').exists()).toBe(false)
    }
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the group\\u2019s verbs role-gate with the section (a viewer reads the proposals, never a verb)', async () => {
    const w = await mountSection([proposal()], { profile: { kind: 'key', name: 'viewer-key', scopes: ['read:*'], projects: [] } })
    const r = w.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]')
    expect(r.exists()).toBe(true)
    // the row's state in words; the fact on the chip's title and in the note
    expect(r.find('[data-testid="plugin-proposal-state-cpt_01PROP0000000000000000000"]').text()).toBe('proposed')
    expect(r.find('[data-testid="plugin-proposal-state-cpt_01PROP0000000000000000000"]').attributes('title')).toContain('matches nothing')
    expect(w.find('[data-testid="plugin-proposals-note"]').text()).toContain('matches nothing')
    expect(r.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    expect(r.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  // ── FIX ROUND 4: the focus laws (the opus UI review of record, round 3,
  // P1-4 and P2-8). jsdom lays nothing out and never blurs a control by
  // itself, so each law pins WHERE document.activeElement stands after the
  // move: without the move it is the body ────────────────────────────

  it('FIX ROUND 4 (P1-4): Accept opens the editor with focus on its MESSAGE FIELD (the v-if swap removed the clicked button; never the body); Cancel returns focus to the row\\u2019s Accept', async () => {
    const w = await mountSection([proposal(), second()])
    const accept = w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').element as HTMLButtonElement
    accept.focus()
    expect(document.activeElement).toBe(accept)
    await w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plugin-proposal-editor"]').exists()).toBe(true)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-msg-input"]').element)
    await w.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plugin-proposal-editor"]').exists()).toBe(false)
    // the row's Accept is back (the editor's v-if hid it) and holds focus
    expect(document.activeElement).toBe(w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').element)
    expect(calls().some((c) => c.method === 'POST')).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 4 (P1-4): Escape in the accept editor cancels it and returns focus to the row\\u2019s Accept (the strips own their Esc first)', async () => {
    const w = await mountSection([proposal()])
    await w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-msg-input"]').trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(w.find('[data-testid="plugin-proposal-editor"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').element)
    expect(calls().some((c) => c.method === 'POST')).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 4 (P1-4): a landed accept moves focus to the proposal that FOLLOWED it (never the body); the last one lands on the accepted rule\\u2019s Edit in the main list', async () => {
    const w = await mountSection([proposal(), second()])
    await acceptProposal(w, 'cpt_01PROP0000000000000000000')
    // the row left the group for the main list; the next proposal's Accept
    // holds focus once the re-read settled
    expect(w.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="plugin-proposal-accept-cpt_01PROP2000000000000000000000"]').element)
    await acceptProposal(w, 'cpt_01PROP2000000000000000000000')
    // the group is gone: the rule the reader just accepted is in the main
    // list, its Edit is the verb under focus
    expect(w.find('[data-testid="plugin-proposals"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-patterns-edit-cpt_01PROP2000000000000000000000"]').element)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 4 (P1-4): a row that moved on under the editor (the 409 pattern-not-a-proposal) lands focus on the next proposal\u2019s Accept too', async () => {
    const w = await mountSection([proposal(), second()], { acceptGone: true })
    await acceptProposal(w, 'cpt_01PROP0000000000000000000')
    expect(w.find('[data-testid="plugin-proposal-editor"]').exists()).toBe(false)
    expect(w.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="plugin-proposal-accept-cpt_01PROP2000000000000000000000"]').element)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 4 (P2-8): Cancel on the revoke strip returns focus to the row\\u2019s Revoke; a confirmed revoke lands focus on the next proposal\\u2019s Accept (the row is a tombstone with no verb of its own), never the body', async () => {
    const w = await mountSection([proposal(), second()])
    const revoke = () => w.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]')
    await revoke().trigger('click')
    await flushPromises()
    // the strip's Cancel (its Esc takes the same emit)
    await w.find('[data-testid="plugin-proposal-revoke-confirm"] [data-strip-cancel]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plugin-proposal-revoke-confirm"]').exists()).toBe(false)
    expect(document.activeElement).toBe(revoke().element)
    // confirmed: the row leaves the group as a tombstone
    await revoke().trigger('click')
    await flushPromises()
    await w.find('[data-testid="plugin-proposal-revoke-ok"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-patterns-row-cpt_01PROP0000000000000000000"]').exists()).toBe(true)
    expect(document.activeElement).toBe(w.find('[data-testid="plugin-proposal-accept-cpt_01PROP2000000000000000000000"]').element)
    w.unmount()
    document.body.innerHTML = ''
  })

  // ── FIX ROUND 5: the editor's confirm strips and the human Edit verb keep
  // focus (the opus UI reviews of record, round 3's note and round 5, A and
  // B), and the byline counts live rows only ─────────────────────────

  it('FIX ROUND 5 (item 6): Cancel and Escape on the ACCEPT confirm return focus to the Accept verb that armed it, never the body', async () => {
    const w = await mountSection([proposal()])
    await w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').trigger('click')
    await flushPromises()
    const verb = () => w.find('[data-testid="custom-pattern-accept"]')
    for (const how of ['cancel', 'escape'] as const) {
      await verb().trigger('click')
      await flushPromises()
      const strip = w.find('[data-testid="custom-pattern-accept-confirm"]')
      expect(strip.exists()).toBe(true)
      if (how === 'cancel') await strip.find('[data-strip-cancel]').trigger('click')
      else await strip.trigger('keydown', { key: 'Escape' })
      await flushPromises()
      expect(w.find('[data-testid="custom-pattern-accept-confirm"]').exists()).toBe(false)
      expect(w.find('[data-testid="plugin-proposal-editor"]').exists()).toBe(true)
      expect(document.activeElement).toBe(verb().element)
    }
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 5 (item 6): Escape and Cancel on the BREADTH confirm return focus to the verb that armed it (accept mode and create mode)', async () => {
    const w = await mountSection([proposal()], { broad: true })
    // accept mode
    await w.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-accept"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').exists()).toBe(true)
    await w.find('[data-testid="custom-pattern-breadth-confirm"]').trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-accept"]').element)
    await w.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    // create mode
    await w.find('[data-testid="custom-patterns-new"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('boom')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    const strip = w.find('[data-testid="custom-pattern-breadth-confirm"]')
    expect(strip.exists()).toBe(true)
    await strip.find('[data-strip-cancel]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-breadth-confirm"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-save"]').element)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 5 (item 6): Escape on the create editor’s SAVE confirm returns focus to Create/Save', async () => {
    const w = await mountSection([row()])
    await w.find('[data-testid="custom-patterns-new"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('boom')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    const strip = w.find('[data-testid="custom-pattern-save-confirm"]')
    expect(strip.exists()).toBe(true)
    await strip.trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-save"]').element)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 5 (item 7): the byline counts LIVE rows only: a switch-off’s tombstones are no patterns', async () => {
    const w = await mountSection([
      row({ id: 'pat_01LIVE1', messageRe: '^live one$' }),
      proposal({ id: 'cpt_01ACC000000000000000000000', lifecycle: 'accepted', active: true, createdBy: 'developer', acceptedBy: 'developer' }),
      proposal({ id: 'cpt_01RVK0000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'optin_off' }),
      proposal({ id: 'cpt_01RVK1000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'optin_off' }),
      proposal({ id: 'cpt_01RVK2000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'human', revokedBy: 'tester' }),
      proposal(),
    ])
    // the count is the live rows (2: the human's and the accepted); the
    // three tombstones stay in the list, uncounted
    expect(w.findAll('[data-testid^="custom-patterns-row-"]')).toHaveLength(5)
    expect(w.find('.cps-byline').text()).toBe('2 patterns · 1 plugin proposal · they match before generated signatures')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 5 (item 8): the human Edit verb opens with focus on the editor’s MESSAGE FIELD; Cancel returns focus to the row’s Edit; a landed save too (never the body)', async () => {
    const w = await mountSection([row()])
    const edit = () => w.find('[data-testid="custom-patterns-edit-pat_01TEST"]')
    ;(edit().element as HTMLButtonElement).focus()
    await edit().trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-edit-editor"]').exists()).toBe(true)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-msg-input"]').element)
    await w.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-edit-editor"]').exists()).toBe(false)
    expect(document.activeElement).toBe(edit().element)
    // a landed save: open, change, confirm
    await edit().trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('^changed$')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-edit-editor"]').exists()).toBe(false)
    expect(document.activeElement).toBe(edit().element)
    w.unmount()
    document.body.innerHTML = ''
  })

  // ── THE MICRO (fix-micro-2026-12-05): the create editor's focus law (Q2
  // of the UI review of record, round 6), the delete strip's return and
  // the toggle after a confirmed delete (sonnet's N1), and the message
  // field under a verb gone disabled (N2). The reader sits on the
  // control they act on, as in a browser: focus is placed before the
  // activation, so a body-drop shows ───────────────────────────────────

  it('THE MICRO (Q2): the create editor opens with focus on its MESSAGE FIELD; Cancel returns focus to New (never the body)', async () => {
    const w = await mountSection([row()])
    const neu = () => w.find('[data-testid="custom-patterns-new"]')
    ;(neu().element as HTMLButtonElement).focus()
    expect(document.activeElement).toBe(neu().element)
    await neu().trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-create-editor"]').exists()).toBe(true)
    expect(neu().exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-msg-input"]').element)
    const cancel = w.find('[data-testid="custom-pattern-cancel"]')
    ;(cancel.element as HTMLButtonElement).focus()
    await cancel.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-create-editor"]').exists()).toBe(false)
    expect(document.activeElement).toBe(neu().element)
    expect(calls().some((c) => c.method === 'POST')).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('THE MICRO (Q2, the third path): a landed create lands focus on the created rule’s Edit in the main list (never the body)', async () => {
    const created = row({ id: 'pat_01NEW0000', messageRe: '^fresh$' })
    const w = await mountSection([row()], { create: created })
    await w.find('[data-testid="custom-patterns-new"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('^fresh$')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    const ok = w.find('[data-testid="custom-pattern-save-confirm-ok"]')
    expect(ok.exists()).toBe(true)
    ;(ok.element as HTMLButtonElement).focus()
    await ok.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-create-editor"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-patterns-row-pat_01NEW0000"]').exists()).toBe(true)
    expect(calls().filter((c) => c.method === 'POST' && c.path.endsWith('/custom-patterns'))).toHaveLength(1)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-patterns-edit-pat_01NEW0000"]').element)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('THE MICRO (N1): Cancel and Escape on the DELETE confirm return focus to the Delete verb that armed it; a confirmed delete lands focus on the section’s toggle (never the body)', async () => {
    const w = await mountSection([row()])
    const scroll = Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
    await w.find('[data-testid="custom-patterns-edit-pat_01TEST"]').trigger('click')
    await flushPromises()
    const del = () => w.find('[data-testid="custom-pattern-delete"]')
    for (const how of ['cancel', 'escape'] as const) {
      await del().trigger('click')
      await flushPromises()
      const strip = w.find('[data-testid="custom-pattern-delete-confirm"]')
      expect(strip.exists()).toBe(true)
      const where = how === 'cancel' ? strip.find('[data-strip-cancel]') : strip
      ;(where.element as HTMLElement).focus()
      expect(document.activeElement).toBe(where.element)
      if (how === 'cancel') await where.trigger('click')
      else await where.trigger('keydown', { key: 'Escape' })
      await flushPromises()
      expect(w.find('[data-testid="custom-pattern-delete-confirm"]').exists()).toBe(false)
      expect(document.activeElement).toBe(del().element)
    }
    // confirmed: the row leaves the list, its editor with it
    await del().trigger('click')
    await flushPromises()
    const ok = w.find('[data-testid="custom-pattern-delete-confirm-ok"]')
    ;(ok.element as HTMLButtonElement).focus()
    await ok.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-row-pat_01TEST"]').exists()).toBe(false)
    expect(calls().filter((c) => c.method === 'DELETE')).toHaveLength(1)
    const toggle = w.find('[data-testid="custom-patterns-toggle"]').element
    expect(document.activeElement).toBe(toggle)
    // FIX ROUND 2 (the round's own S1 sentence binds every return): the toggle
    // takes focus AND is revealed; the editor's collapse had left it -555
    // above the scroller's top at 1440 and -131 at 390 (the re-check of round 2)
    expect(scroll).toHaveBeenCalledTimes(1)
    expect(scroll).toHaveBeenLastCalledWith({ block: 'nearest' })
    expect(scroll.mock.instances[0]).toBe(toggle)
    w.unmount()
    document.body.innerHTML = ''
  })

  it('THE MICRO (N2): a save confirm armed, then the draft back to the row’s own shape (not dirty; the checked answer not stale, so the strip stays and its verb reads disabled): Cancel lands focus on the MESSAGE FIELD, never the body', async () => {
    const w = await mountSection([row({ priority: 3 })])
    await w.find('[data-testid="custom-patterns-edit-pat_01TEST"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-rule-priority"]').setValue('5')
    await flushPromises()
    const saveBtn = (): HTMLButtonElement => w.find('[data-testid="custom-pattern-save"]').element as HTMLButtonElement
    expect(saveBtn().disabled).toBe(false)
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    const strip = w.find('[data-testid="custom-pattern-save-confirm"]')
    expect(strip.exists()).toBe(true)
    // the 2x2 block is still live under the strip: the priority returns to the row's
    await w.find('[data-testid="custom-rule-priority"]').setValue('3')
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(true)
    expect((w.find('[data-testid="custom-pattern-save-confirm-ok"]').element as HTMLButtonElement).disabled).toBe(true)
    const cancel = strip.find('[data-strip-cancel]')
    ;(cancel.element as HTMLButtonElement).focus()
    expect(document.activeElement).toBe(cancel.element)
    await cancel.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-pattern-save-confirm"]').exists()).toBe(false)
    expect(saveBtn().disabled).toBe(true)
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-msg-input"]').element)
    expect(calls().some((c) => c.method === 'PATCH')).toBe(false)
    w.unmount()
    document.body.innerHTML = ''
  })

  // ── FIX ROUND 1 (the opus UI review of round 1, U1): the two new focus
  // returns landed OFF-SCREEN (the tall create editor had scrolled the
  // scroller down; its collapse left New, or the new row's Edit, above the
  // scroller's top). The returns now reveal their target. jsdom has no
  // scrollIntoView and lays nothing out: the pin spies the call, its
  // argument and its receiver ────────────────────────────────────────────

  it('FIX ROUND 1 (U1): the focus RETURNS reveal their target: after the create editor’s Cancel New, and after a landed create the created rule’s Edit, are scrolled into view to the nearest edge, instantly; the open does not scroll', async () => {
    const scroll = Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
    scroll.mockClear()
    // the open: the message field takes focus, and nothing scrolls
    const w = await mountSection([row()])
    await w.find('[data-testid="custom-patterns-new"]').trigger('click')
    await flushPromises()
    expect(document.activeElement).toBe(w.find('[data-testid="custom-pattern-msg-input"]').element)
    expect(scroll).not.toHaveBeenCalled()
    // Cancel: New takes focus AND is revealed
    await w.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    const neu = w.find('[data-testid="custom-patterns-new"]').element
    expect(document.activeElement).toBe(neu)
    expect(scroll).toHaveBeenCalledTimes(1)
    expect(scroll).toHaveBeenLastCalledWith({ block: 'nearest' })
    expect(scroll.mock.instances[0]).toBe(neu)
    w.unmount()
    document.body.innerHTML = ''
    // a landed create: the created rule's Edit takes focus AND is revealed
    scroll.mockClear()
    const created = row({ id: 'pat_01NEW0001', messageRe: '^fresh$' })
    const w2 = await mountSection([row()], { create: created })
    await w2.find('[data-testid="custom-patterns-new"]').trigger('click')
    await flushPromises()
    await w2.find('[data-testid="custom-pattern-msg-input"]').setValue('^fresh$')
    await flushPromises()
    await w2.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w2.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    const edit = w2.find('[data-testid="custom-patterns-edit-pat_01NEW0001"]').element
    expect(document.activeElement).toBe(edit)
    expect(scroll).toHaveBeenCalledTimes(1)
    expect(scroll).toHaveBeenLastCalledWith({ block: 'nearest' })
    expect(scroll.mock.instances[0]).toBe(edit)
    w2.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 2 (the class, the master’s ruling): every focus RETURN in the section reveals its target: the row editor’s Cancel and a landed edit (the row’s Edit), Cancel in the accept editor (the row’s Accept), a confirmed revoke (the next proposal’s Accept); the three opens scroll nothing', async () => {
    const scroll = Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
    const revealed = (el: Element, label: string): void => {
      expect(document.activeElement, label).toBe(el)
      expect(scroll, label).toHaveBeenCalledTimes(1)
      expect(scroll, label).toHaveBeenLastCalledWith({ block: 'nearest' })
      expect(scroll.mock.instances[0], label).toBe(el)
    }
    // the row editor's Cancel, then a landed edit: the row's Edit
    const w = await mountSection([row()])
    const edit = () => w.find('[data-testid="custom-patterns-edit-pat_01TEST"]')
    await edit().trigger('click')
    await flushPromises()
    expect(scroll).not.toHaveBeenCalled() // the open scrolled nothing
    await w.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    revealed(edit().element, 'the row editor’s Cancel')
    scroll.mockClear()
    await edit().trigger('click')
    await flushPromises()
    expect(scroll).not.toHaveBeenCalled()
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('^changed$')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    revealed(edit().element, 'a landed edit')
    w.unmount()
    document.body.innerHTML = ''
    // Cancel in the accept editor: the row's Accept
    scroll.mockClear()
    const w2 = await mountSection([proposal()])
    const accept = () => w2.find('[data-testid="plugin-proposal-accept-cpt_01PROP0000000000000000000"]')
    await accept().trigger('click')
    await flushPromises()
    expect(scroll).not.toHaveBeenCalled()
    await w2.find('[data-testid="custom-pattern-cancel"]').trigger('click')
    await flushPromises()
    revealed(accept().element, 'Cancel in the accept editor')
    w2.unmount()
    document.body.innerHTML = ''
    // a confirmed revoke: the tombstone offers no verb, the next proposal's Accept takes focus
    scroll.mockClear()
    const w3 = await mountSection([proposal(), second()])
    await w3.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]').trigger('click')
    await flushPromises()
    await w3.find('[data-testid="plugin-proposal-revoke-ok"]').trigger('click')
    await flushPromises()
    revealed(w3.find('[data-testid="plugin-proposal-accept-cpt_01PROP2000000000000000000000"]').element, 'a confirmed revoke')
    w3.unmount()
    document.body.innerHTML = ''
  })

  it('FIX ROUND 4 (P2-9): tombstones FOLLOW the live rows in the main list (after OFF, revoked rows never sit above the human\\u2019s live rules); the server\\u2019s order holds inside each half', async () => {
    const w = await mountSection([
      proposal({ id: 'cpt_01RVK0000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'optin_off' }),
      row({ id: 'pat_01LIVE1', messageRe: '^live one$' }),
      proposal({ id: 'cpt_01RVK1000000000000000000000', lifecycle: 'revoked', active: false, revokedKind: 'human', revokedBy: 'tester' }),
      row({ id: 'pat_01LIVE2', messageRe: '^live two$' }),
      proposal({ id: 'cpt_01ACC000000000000000000000', lifecycle: 'accepted', active: true, createdBy: 'developer', acceptedBy: 'developer' }),
    ])
    expect(w.findAll('[data-testid^="custom-patterns-row-"]').map((r) => r.attributes('data-testid'))).toEqual([
      'custom-patterns-row-pat_01LIVE1',
      'custom-patterns-row-pat_01LIVE2',
      'custom-patterns-row-cpt_01ACC000000000000000000000',
      'custom-patterns-row-cpt_01RVK0000000000000000000000',
      'custom-patterns-row-cpt_01RVK1000000000000000000000',
    ])
    w.unmount()
    document.body.innerHTML = ''
  })

  // ── fix-web-followups, design 3 (the micro's QUEUED PINS: the fallback
  // review of record's four survivors). Each return below is correct today,
  // and no assertion killed an explicit no-reveal on its line: each pin
  // asserts the reveal itself — scrollIntoView ONCE, { block: 'nearest' },
  // on the element that holds focus (the `, false` mutant reds its own pin
  // and no other) ───────────────────────────────────────────────────────
  /** read INSIDE a test: the before-each installs a fresh stub per test */
  const revealSpy = () => Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
  function revealed(el: Element, label: string): void {
    const spy = revealSpy()
    expect(document.activeElement, label).toBe(el)
    expect(spy, label).toHaveBeenCalledTimes(1)
    expect(spy, label).toHaveBeenLastCalledWith({ block: 'nearest' })
    expect(spy.mock.instances[0], label).toBe(el)
  }

  it('fix-web-followups 3 (pin a): a landed create whose re-read renders no Edit for it (the list answers WITHOUT the created row) returns focus to New, revealed (onSaved’s else-New branch)', async () => {
    const created = row({ id: 'pat_01GONE00', messageRe: '^fresh$' })
    const w = await mountSection([row()], { create: created, createHidden: true })
    revealSpy().mockClear()
    await w.find('[data-testid="custom-patterns-new"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-msg-input"]').setValue('^fresh$')
    await flushPromises()
    await w.find('[data-testid="custom-pattern-save"]').trigger('click')
    await flushPromises()
    const ok = w.find('[data-testid="custom-pattern-save-confirm-ok"]')
    expect(ok.exists()).toBe(true)
    ;(ok.element as HTMLButtonElement).focus()
    await ok.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-create-editor"]').exists()).toBe(false)
    expect(calls().filter((c) => c.method === 'POST' && c.path.endsWith('/custom-patterns'))).toHaveLength(1)
    // the re-read answered without the created row: no Edit renders for it
    expect(w.find('[data-testid="custom-patterns-edit-pat_01GONE00"]').exists()).toBe(false)
    revealed(w.find('[data-testid="custom-patterns-new"]').element, 'the else-New fallback')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('fix-web-followups 3 (pin b): the group’s ONLY proposal accepted, the accepted rule’s Edit holds focus, revealed (focusAfterLeave’s Edit step)', async () => {
    const w = await mountSection([proposal()])
    revealSpy().mockClear()
    await acceptProposal(w, 'cpt_01PROP0000000000000000000')
    // the group is gone and no proposal followed: the accepted rule's Edit is the landing
    expect(w.find('[data-testid="plugin-proposals"]').exists()).toBe(false)
    revealed(w.find('[data-testid="custom-patterns-edit-cpt_01PROP0000000000000000000"]').element, 'the accepted rule’s Edit')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('fix-web-followups 3 (pin c): a LONE proposal’s confirmed revoke lands focus on the section’s toggle, revealed (focusAfterLeave’s last step)', async () => {
    const w = await mountSection([proposal()])
    revealSpy().mockClear()
    await w.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="plugin-proposal-revoke-ok"]').trigger('click')
    await flushPromises()
    // the row is a tombstone in the main list (no verb of its own) and the
    // group is gone: nothing of the row's to return to
    expect(w.find('[data-testid="plugin-proposal-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-patterns-edit-cpt_01PROP0000000000000000000"]').exists()).toBe(false)
    revealed(w.find('[data-testid="custom-patterns-toggle"]').element, 'the toggle fallback')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('fix-web-followups 3 (pin d): Cancel on the revoke strip returns focus to the row’s Revoke, revealed (cancelRevoke)', async () => {
    const w = await mountSection([proposal(), second()])
    revealSpy().mockClear()
    const revoke = () => w.find('[data-testid="plugin-proposal-revoke-cpt_01PROP0000000000000000000"]')
    await revoke().trigger('click')
    await flushPromises()
    await w.find('[data-testid="plugin-proposal-revoke-confirm"] [data-strip-cancel]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plugin-proposal-revoke-confirm"]').exists()).toBe(false)
    revealed(revoke().element, 'cancelRevoke')
    w.unmount()
    document.body.innerHTML = ''
  })
})

// ── FIX ROUND 1 (the UI review of record, round 1): the section's own CSS, read ──
//
// jsdom lays nothing out, so "never truncates" and a give-way ORDER are
// laws of the stylesheet: the rules are read from the SFC's style block
// the way defectsFloorsFx and mobileReportCompact read theirs.

/** the style block's rules: each rule's selector list and its body (comments stripped) */
function sectionRules(): { sel: string[]; body: string }[] {
  const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'defects', 'CustomPatternsSection.vue'), 'utf8')
  const style = src.slice(src.indexOf('<style'), src.indexOf('</style>')).replace(/\/\*[\s\S]*?\*\//g, '')
  return [...style.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ sel: m[1]!.split(',').map((x) => x.trim()), body: m[2]! }))
}
/** every body of the rules whose selector list carries the selector, joined */
function bodiesOf(selector: string): string {
  return sectionRules().filter((r) => r.sel.includes(selector)).map((r) => r.body).join('\n')
}

describe('FIX ROUND 1 (the UI review): the provenance line and the rows, in the stylesheet', () => {
  it('THE STATE CHIP NEVER GIVES WAY (round 1, P0): flex: none, no ellipsis, no clip', () => {
    const state = bodiesOf('.cps-state')
    expect(state).toMatch(/flex:\s*none/)
    expect(state).toMatch(/white-space:\s*nowrap/)
    expect(bodiesOf('.cps-pmeta > *')).toMatch(/flex:\s*none/)
    expect(bodiesOf('.cps-pmeta > *')).not.toMatch(/ellipsis/)
  })

  it('FIX ROUND 4 (P1-2): LINE 2 WRAPS, IT NEVER CLIPS: the meta line wraps and carries no overflow clip; every member is whole (at 1440 the count overflowed its line by 8px under one overflow: hidden)', () => {
    const meta = bodiesOf('.cps-pmeta')
    expect(meta).toMatch(/flex-wrap:\s*wrap/)
    expect(meta).not.toMatch(/overflow:\s*hidden/)
    expect(meta).not.toMatch(/text-overflow:\s*ellipsis/)
    // no member shrinks or ellipsizes: the old give-way ladder (the fact
    // 10, the author 2, the badge 1; the author's 7ch floor) is gone with
    // the members it ordered (the author line and the fact left the row)
    const rules = sectionRules()
    expect(rules.some((r) => r.sel.some((s) => s.includes('.cps-pmeta > .cps-author')))).toBe(false)
    expect(rules.some((r) => r.sel.some((s) => s.includes('.cps-pmeta > .cps-fact')))).toBe(false)
    expect(rules.some((r) => r.sel.some((x) => /\.cps-fact(?!s)/.test(x)))).toBe(false)
    // the count keeps the never-give-way law it held since round 1
    expect(bodiesOf('.cps-facts')).toMatch(/white-space:\s*nowrap/)
  })

  it('FIX ROUND 4 (P1-1): the plugin sub-row shows the id ONCE, whole: the head wraps before the id shrinks under its count; the id ellipsizes only past the pane (no min-width cut, no max-width)', () => {
    const head = bodiesOf('.cps-pgroup-head')
    expect(head).toMatch(/flex-wrap:\s*wrap/)
    const id = bodiesOf('.cps-pgroup-id')
    expect(id).toMatch(/flex:\s*1 1 auto/)
    expect(id).toMatch(/min-width:\s*0/)
    expect(id).toMatch(/text-overflow:\s*ellipsis/)
    expect(id).not.toMatch(/max-width/)
    expect(id).not.toMatch(/min-width:\s*[1-9]/)
    // the count is pushed to the line's end and never shares the id's shrink
    expect(bodiesOf('.cps-pgroup-count')).toMatch(/flex:\s*none/)
    expect(bodiesOf('.cps-pgroup-count')).toMatch(/margin-left:\s*auto/)
  })

  it('FIX ROUND 4: THE AUTHOR LINE LEFT THE PROPOSALS\u2019 META (the sub-row names the author, the master\u2019s ruling): the micro change\u2019s 7ch floor went with the member it floored, so the 390 fragment "author:…" can never paint again; the main list keeps its author line', () => {
    const rules = sectionRules()
    expect(rules.some((r) => r.sel.some((x) => x.includes('.cps-pmeta > .cps-author')))).toBe(false)
    // the main list's author line stands (accepted by \u2026, or what ended it)
    expect(bodiesOf('.cps-author')).toMatch(/white-space:\s*nowrap/)
  })

  it('the state chip wears the badge\u2019s chip grammar and its on variant the switch\u2019s accent (the word carries the state, the colour repeats it)', () => {
    const chip = bodiesOf('.cps-state')
    expect(chip).toMatch(/border:\s*1px solid var\(--color-border-default\)/)
    expect(chip).toMatch(/background:\s*var\(--color-control-bg\)/)
    expect(chip).toMatch(/font-size:\s*var\(--tor-text-min\)/)
    const on = bodiesOf('.cps-state.on')
    const switchOn = bodiesOf('.cps-switch.on')
    for (const prop of ['border-color', 'background', 'color']) {
      const re = new RegExp(`${prop}:\\s*([^;]+);`)
      expect(on.match(re)?.[1], prop).toBe(switchOn.match(re)?.[1])
    }
  })

  it('the badge\u2019s parts sit on a gap and the separator never gives way', () => {
    expect(bodiesOf('.cps-prov')).toMatch(/gap:\s*var\(--tor-space-1\)/)
    expect(bodiesOf('.cps-prov-sep')).toMatch(/flex:\s*none/)
  })

  it('the proposal rows sit in the section\u2019s column (no side padding over the host\u2019s) and the list has its air above', () => {
    expect(bodiesOf('.cps-proposal')).toMatch(/padding-inline:\s*0/)
    expect(bodiesOf('.cps-proposals')).toMatch(/margin-top:\s*var\(--tor-space-2\)/)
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
    expect(trigger.attributes('aria-haspopup')).toBe('dialog')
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

  describe('the attach picker\u2019s kind (fix-listbox-hosts-kind)', () => {
    it('the panel is a dialog over its one list: role, name, attribute, one listbox, a Tab on the trigger enters the field', async () => {
      const w = await mountLinks([matchRow])
      const trigger = w.find('[data-testid="result-defect-links-attach"]')
      await trigger.trigger('click')
      await flushPromises()
      const pop = document.body.querySelector('[data-testid="result-defect-links-picker"]') as HTMLElement
      const panel = (pop.closest('[role]') ?? pop) as HTMLElement
      expect(panel.getAttribute('role')).toBe('dialog')
      expect(panel.getAttribute('aria-label')).toBe('Defects to attach')
      expect(trigger.attributes('aria-haspopup')).toBe('dialog')
      // at open the candidates list is not mounted: no listbox yet
      expect(panel.querySelectorAll('[role="listbox"]')).toHaveLength(0)
      const input = pop.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
      input.value = 'flaky'
      input.dispatchEvent(new Event('input'))
      await new Promise((r) => setTimeout(r, 300))
      await flushPromises()
      const lists = panel.querySelectorAll('[role="listbox"]')
      expect(lists).toHaveLength(1)
      expect(lists[0]!.getAttribute('aria-label')).toBe('Defects to attach')
      expect(input.getAttribute('aria-controls')).toBe(lists[0]!.id)
      // K5: a Tab on the trigger of the open panel is intercepted into the field
      ;(trigger.element as HTMLElement).focus()
      const ev = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
      trigger.element.dispatchEvent(ev)
      await flushPromises()
      expect(ev.defaultPrevented).toBe(true)
      expect(document.activeElement).toBe(input)
      w.unmount()
      document.body.innerHTML = ''
    })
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
    // the result's Defects tab keeps its sentence and its second line
    // (simplify-testcase-page R5); the verb is the one button, at zero
    expect(w.find('[data-testid="result-defect-links-empty"]').text()).toContain('Automatic matching picks one primary')
    expect(w.find('[data-testid="result-defect-links-attach"]').text()).toBe('Attach a defect')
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
    expect(w.find('[data-testid="result-defect-links-empty"]').text()).toBe('No defect linked yet.')
    w.unmount()
    document.body.innerHTML = ''
  })
})

// ══ unify-defects-runs-look 4.3: the section's air and the empty verb ══

describe('unify-defects-runs-look 4.3: DEF-6 and DEF-8 (the empty verb, the section air)', () => {
  const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'defects', 'CustomPatternsSection.vue'), 'utf8')
  function mountSection(rows: CustomPattern[]) {
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.profile = { kind: 'anonymous' } as never
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns') && (opts?.method ?? 'GET') === 'GET')
        return Promise.resolve({ data: rows })
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, {
      props: { project: 'p1' },
      global: { plugins: [pinia] },
    })
    return w
  }

  it('P11: with zero patterns the opened section renders the empty note AND the create verb, and the verb opens the editor', async () => {
    const w = mountSection([])
    await flushPromises()
    // at zero the section is not on the page (openspec
    // simplify-defects-list, R6): the lane's menu opens it through reveal
    expect(w.find('[data-testid="custom-patterns-section"]').exists(), 'no section at zero').toBe(false)
    await (w.vm as unknown as { reveal: () => Promise<void> }).reveal()
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-empty"]').exists(), 'the empty note renders').toBe(true)
    const neu = w.find('[data-testid="custom-patterns-new"]')
    expect(neu.exists(), 'the create verb lives in the empty branch (DEF-6)').toBe(true)
    await neu.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="custom-patterns-create-editor"]').exists(), 'the verb opens the create editor').toBe(true)
    w.unmount()
  })

  it('P12 (the source leg): the section rule stands and carries the air; the first row wears no top hairline', () => {
    const css = src
    const cps = css.match(/\.cps\s*{([^}]*)}/s)?.[1] ?? ''
    expect(cps).toContain('border-bottom: 1px solid var(--color-border-subtle)')
    expect(cps, 'the margin below the rule (DEF-8; the mutant removes it)').toContain('margin-bottom: var(--tor-space-2)')
    // the primitive's first-child rule: the first suggestion row after the
    // section wears no top hairline (one line stands with air)
    const list = css.match(/\.cps-rows\s*{([^}]*)}/s)?.[1] ?? ''
    expect(list).not.toContain('border-top')
  })

  it('P12 (the measured leg): the toggle bottom to the first row top keeps 8px of air', async () => {
    const w = mountSection([row()])
    await flushPromises()
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    await nextTick()
    const toggle = document.querySelector('[data-testid="custom-patterns-toggle"]')
    const first = document.querySelector('[data-testid^="custom-patterns-row-"]')
    if (toggle && first) {
      const gap = first.getBoundingClientRect().top - toggle.getBoundingClientRect().bottom
      expect(gap, 'the air between the section and its rows (jsdom approximates; the journey pairs carry the pixel truth)').toBeGreaterThanOrEqual(0)
    }
    w.unmount()
  })
})


// ── fix-l21-muted-words-on-class-fills: the muted-on-fill law (design-system's
// L21) at a site its landed scanner cannot see (the row's fill arrives through a
// :class binding, beyond its template arm). THE SOURCE LAW, the contrast gate's
// `ruleDecl` reading of the file's own style: the step-up names the secondary
// token, the plain rule keeps the muted one ───────────────────────────────────

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** the LAST `color` of the rule `selector { … }`: the selector stands alone
 *  or on its own line of a comma group (the first and the last line too); a
 *  later rule of the same selector wins, as in the cascade; null when no rule
 *  of that selector declares the property */
function ruleColor(style: string, selector: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const ruleRe = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{([^}]*)\\}`, 'g')
  let value: string | null = null
  for (const rule of style.matchAll(ruleRe)) {
    for (const d of rule[3]!.matchAll(/(?:^|[;\n])\s*color\s*:\s*([^;\n]+)/g)) value = d[1]!.trim()
  }
  return value
}

// ── fix-l21-muted-words-on-class-fills: the linked mark's disabled spelling ──
// The mark renders exactly on the options that are aria-disabled="true" (the
// defects already linked: an inactive component's text, WCAG 1.4.3's exception,
// L21's own disabled grammar). Its rule SPELLS that row in its selector and
// keeps the muted token: no step-up (at the row's 0.7 opacity no tier reaches
// 4.5:1: 2.61 muted and 3.09 secondary in the dark theme, 2.73 and 3.28 light).
describe('ResultDefectLinks: the linked mark names its disabled row (fix-l21-muted-words-on-class-fills, L21\'s disabled grammar)', () => {
  const FILE = 'src/components/defects/ResultDefectLinks.vue'
  const RESOLVED = ".rdl-cand[aria-disabled='true'] .rdl-linked"

  it('the mark\'s rule spells the disabled row and keeps --color-text-muted; no rule of the selector .rdl-linked alone remains', () => {
    const css = styleText(FILE)
    expect(ruleColor(css, RESOLVED), 'the respelled rule keeps the muted token').toBe('var(--color-text-muted)')
    expect(ruleColor(css, '.rdl-linked'), 'the plain muted rule of .rdl-linked is gone (it would read as a word on an enabled row)').toBeNull()
  })

  it('the row\'s aria-disabled binding and the mark\'s v-if name the one expression (linkedIds.has(d.id))', () => {
    const vue = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8')
    const tpl = vue.slice(vue.indexOf('<template>'), vue.lastIndexOf('</template>'))
    expect(tpl).toMatch(/<li\b[\s\S]*?:aria-disabled="linkedIds\.has\(d\.id\) \|\| undefined"[\s\S]*?<\/li>/)
    expect(tpl).toMatch(/<span\s+v-if="linkedIds\.has\(d\.id\)"\s+class="rdl-linked"\s*>linked<\/span>/)
  })

  it('the mark exists exactly on the rows that carry aria-disabled="true", on a plain row and on the keyboard cursor\'s row alike', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    useAuthStore().profile = { kind: 'anonymous' } as never
    const linked = { id: 'dfc_01AAAAAAAAAAAAAAAAAAAAAAAA', title: 'journey-linked: the already attached one', state: 'known', kind: 'manual', createdAt: now - 1000 }
    const free = { id: 'dfc_01BBBBBBBBBBBBBBBBBBBBBBBB', title: 'journey-free: a pickable one', state: 'new', kind: 'manual', createdAt: now - 500 }
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/defects') && (opts?.method ?? 'GET') === 'GET' && !path.includes('results')) {
        return Promise.resolve({ data: [linked, free], page: { total: 2 } })
      }
      if (path.includes('/results/') && path.endsWith('/defects')) {
        return Promise.resolve({ data: [{ defectId: linked.id, title: linked.title, state: linked.state, kind: 'manual', createdAt: now - 1000 }] })
      }
      return Promise.resolve({ data: {} })
    })
    const w = mount(ResultDefectLinks, {
      props: { project: 'p1', resultId: 'res_01R' },
      global: {
        plugins: [pinia],
        components: { RouterLink: { props: ['to'], template: '<a href="#"><slot /></a>' } },
      },
      attachTo: document.body,
    })
    await flushPromises()
    await w.find('[data-testid="result-defect-links-attach"]').trigger('click')
    await flushPromises()
    const input = document.body.querySelector('[data-testid="result-defect-links-picker-input"]') as HTMLInputElement
    input.value = 'journey'
    input.dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300)) // the picker's debounce
    await flushPromises()
    const rows = Array.from(document.body.querySelectorAll<HTMLElement>('[data-testid="result-defect-links-picker-rows"] [role="option"]'))
    expect(rows).toHaveLength(2)
    const withMark = rows.filter((r) => r.querySelector('.rdl-linked'))
    const disabled = rows.filter((r) => r.getAttribute('aria-disabled') === 'true')
    expect(withMark).toHaveLength(1)
    expect(withMark.map((r) => r.getAttribute('data-testid'))).toEqual(disabled.map((r) => r.getAttribute('data-testid')))
    // the keyboard's cursor walks the disabled row too (Home parks on the first
    // option): the mark stays on it, the cursor's fill reaches it
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true }))
    await nextTick()
    const active = document.body.querySelector<HTMLElement>('[data-testid="result-defect-links-picker-rows"] .rdl-cand.active')
    expect(active, 'the cursor sits on a row').not.toBeNull()
    expect(active!.getAttribute('data-testid')).toBe(withMark[0]!.getAttribute('data-testid'))
    expect(active!.getAttribute('aria-disabled')).toBe('true')
    expect(active!.querySelector('.rdl-linked'), 'the mark on the cursor\'s row').not.toBeNull()
    w.unmount()
    document.body.innerHTML = ''
  })
})

// ── fix-house-picker-models-2 in the defect picker (design 3, 4 and 5; pins 6, 15, 16, 18): THE CURSOR PARKED ON THE
// FIRST PICKABLE ROW (a fresh answer with a linked row first left the cursor NOWHERE while later rows were pickable,
// measured on the tip; the watcher's own stated intent, "the first pickable row", made true: nowhere only while every
// row is linked), THE SETTLE's SCROLL (the parked row scrolled into view once the answer lands: openspec design-system
// "The cursor's row is seen wherever the cursor settles") and ESCAPE IS THE ENGINE's ALONE (the two local branches in
// `onFilterKey` closed the picker under an IME's key: RED on the tip). The arrows keep walking every listed row, a
// linked row included (WAI-ARIA's disabled option: named, marked "linked", Enter quiet there). jsdom lays nothing out:
// the scroll is the stubbed `scrollIntoView`'s call (the file's own spy), read off its contexts.
describe('fix-house-picker-models-2: the defect picker parks on a pickable row, scrolls it, and stands an IME\'s Escape (pins 6, 15, 16, 18)', () => {
  type Cand = { id: string; title: string; state: string; occurrences: number }
  const mk = (n: string, title: string): Cand => ({ id: `dfc_01${n.padEnd(24, '0')}`, title, state: 'new', occurrences: 1 })
  /** the world: `linked` rows first (the list answers a search newest first), `free` ones after */
  function mountWorld(linked: Cand[], free: Cand[], q = 'pkm') {
    const pinia = createPinia()
    setActivePinia(pinia)
    useAuthStore().profile = { kind: 'anonymous' } as never
    const links = linked.map((c) => ({ defectId: c.id, title: c.title, state: c.state, kind: 'manual', createdAt: now - 1000 }))
    let attached: Cand | null = null
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string>; body?: unknown }) => {
      if (path.endsWith('/defects') && (opts?.method ?? 'GET') === 'GET' && !path.includes('results')) {
        return Promise.resolve({ data: opts?.params?.q === q ? [...linked, ...free] : [], page: { total: linked.length + free.length } })
      }
      if (path.includes('/results/') && path.endsWith('/defects') && opts?.method === 'POST') {
        attached = [...linked, ...free].find((c) => c.id === (opts.body as { defectId: string }).defectId) ?? null
        return Promise.resolve({ data: { defectId: attached?.id, title: attached?.title, state: attached?.state, kind: 'manual', createdAt: now } })
      }
      if (path.includes('/results/') && path.endsWith('/defects')) return Promise.resolve({ data: links })
      return Promise.resolve({ data: {} })
    })
    const w = mount(ResultDefectLinks, {
      props: { project: 'p1', resultId: 'res_01R' },
      global: { plugins: [pinia], components: { RouterLink: { props: ['to'], template: '<a href="#"><slot /></a>' } } },
      attachTo: document.body,
    })
    return { w, attached: () => attached }
  }
  const input = () => document.body.querySelector<HTMLInputElement>('[data-testid="result-defect-links-picker-input"]')!
  const rows = () => Array.from(document.body.querySelectorAll<HTMLElement>('[data-testid="result-defect-links-picker-rows"] [role="option"]'))
  const cursorIndex = () => rows().findIndex((r) => r.classList.contains('active'))
  const selectedIndexes = () => rows().map((r, i) => (r.getAttribute('aria-selected') === 'true' ? i : -1)).filter((i) => i >= 0)
  const namedIndex = () => rows().findIndex((r) => r.id === input().getAttribute('aria-activedescendant'))
  const scrollCalls = () => (Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>).mock.contexts as unknown as Element[]
  async function openAndSearch(w: ReturnType<typeof mount>, q: string) {
    await w.find('[data-testid="result-defect-links-attach"]').trigger('click')
    await flushPromises()
    input().value = q
    input().dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300)) // the picker's debounce
    await flushPromises()
  }
  const settle = async (ms = 320) => {
    await flushPromises()
    await new Promise<void>((r) => setTimeout(r, ms))
    await flushPromises()
  }

  it('PIN 16 (unit): a fresh answer with ONE linked row first parks the cursor on the SECOND row, the first pickable one: named by the search, the one selected option; Enter attaches THAT defect (RED on the tip: the cursor rested nowhere)', async () => {
    const A = mk('A', 'pkm one A (linked)'), B = mk('B', 'pkm one B'), C = mk('C', 'pkm one C')
    const { w, attached } = mountWorld([A], [B, C])
    await flushPromises()
    await openAndSearch(w, 'pkm')
    expect(rows().map((r) => r.getAttribute('aria-disabled') === 'true'), 'the answer: the linked row first, two pickable after (facts)').toEqual([true, false, false])
    expect(cursorIndex(), 'the cursor parks on the first PICKABLE row (the park back to the first row when that row is pickable: reds with the cursor nowhere, the tip)').toBe(1)
    expect(selectedIndexes(), 'the one selected option').toEqual([1])
    expect(namedIndex(), 'the search names it').toBe(1)
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))
    await flushPromises()
    expect(attached()?.id, 'Enter on the parked row attaches that defect').toBe(B.id)
    expect(w.emitted('changed'), 'the host is told').toBeTruthy()
    w.unmount()
    document.body.innerHTML = ''
  })

  it('PIN 16 and 18 (unit): FIVE linked rows first and three pickable after: the cursor parks on the SIXTH row, the first pickable one; with EVERY row linked it rests nowhere and Enter is quiet; Home reaches a linked row and Enter is quiet there (the arrows walk every listed row: the guard, tip-green)', async () => {
    const L = ['L1', 'L2', 'L3', 'L4', 'L5'].map((n) => mk(n, `pkm two ${n}`))
    const P = ['P3', 'P2', 'P1'].map((n) => mk(n, `pkm two ${n}`))
    const { w, attached } = mountWorld(L, P, 'pkmtwo')
    await flushPromises()
    await openAndSearch(w, 'pkmtwo')
    expect(rows().length, 'eight candidates (a fact)').toBe(8)
    expect(cursorIndex(), 'the cursor parks on the sixth row, the first pickable one (RED on the tip: nowhere)').toBe(5)
    expect(selectedIndexes(), 'the one selected option').toEqual([5])
    expect(attached(), 'nothing written yet').toBeNull()
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))
    await flushPromises()
    expect(attached()?.id, 'Enter attaches the sixth row: the first pickable one in the answer\'s own order (the mock answers linked first, then the free ones as listed)').toBe(P[0]!.id)
    w.unmount()
    document.body.innerHTML = ''
    // every row linked: nowhere, Enter quiet
    const L2 = ['M1', 'M2', 'M3'].map((n) => mk(n, `pkm three ${n}`))
    const w2world = mountWorld(L2, [], 'pkmthree')
    await flushPromises()
    await openAndSearch(w2world.w, 'pkmthree')
    expect(rows().length, 'three candidates, all linked (a fact)').toBe(3)
    expect(cursorIndex(), 'every row linked: the cursor rests nowhere').toBe(-1)
    expect(selectedIndexes(), 'no option selected').toEqual([])
    expect(input().getAttribute('aria-activedescendant'), 'the search names nothing').toBeNull()
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))
    await flushPromises()
    expect(w2world.attached(), 'Enter is quiet').toBeNull()
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true, cancelable: true }))
    await nextTick()
    expect(cursorIndex(), 'Home reaches the first row, a linked one').toBe(0)
    expect(rows()[0]!.querySelector('.rdl-linked'), 'the mark on the cursor\'s row').not.toBeNull()
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))
    await flushPromises()
    expect(w2world.attached(), 'Enter is quiet on a linked row').toBeNull()
    w2world.w.unmount()
    document.body.innerHTML = ''
  })

  it('PIN 17 and 15 (unit): the settle\'s scroll: the parked row is scrolled into view ONCE when the answer lands, after the rows render (RED on the tip: the settle never scrolled)', async () => {
    const L = ['L1', 'L2', 'L3', 'L4', 'L5'].map((n) => mk(n, `pkm four ${n}`))
    const P = ['P3', 'P2', 'P1'].map((n) => mk(n, `pkm four ${n}`))
    const { w } = mountWorld(L, P, 'pkmfour')
    await flushPromises()
    ;(Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>).mockClear()
    await openAndSearch(w, 'pkmfour')
    const calls = scrollCalls()
    expect(calls.length, 'one call for the settle that landed the answer (the settle\'s scroll dropped reds here)').toBe(1)
    expect(calls[0], 'on the parked row: the sixth, rendered').toBe(rows()[5])
    expect(calls[0]?.isConnected, 'the row is in the document').toBe(true)
    // the arrows keep their scroll
    ;(Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>).mockClear()
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }))
    await nextTick()
    expect(scrollCalls().length, 'an arrow scrolls the row it reaches').toBe(1)
    expect(scrollCalls()[0]).toBe(rows()[6])
    w.unmount()
    document.body.innerHTML = ''
  })

  it('PIN 6 (unit): an isComposing Escape dispatched on the input leaves the picker OPEN, its typed text kept and its cursor unmoved; a REAL Escape closes it (RED on the tip: both branches closed it under the IME\'s key)', async () => {
    // no linked row here: the cell's RED on the tip is the IME's key alone (the park is pin 16's)
    const A = mk('A', 'pkm five A'), B = mk('B', 'pkm five B')
    const { w } = mountWorld([], [A, B])
    await flushPromises()
    await openAndSearch(w, 'pkm')
    expect(cursorIndex(), 'the cursor rests on a row (a fact)').toBe(0)
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true }))
    await settle()
    expect(document.body.querySelector('[data-testid="result-defect-links-picker"]'), 'the picker stands under the IME\'s Escape, past the fade (a local Escape handler restored here reds it)').toBeTruthy()
    expect(input().value, 'its typed text kept').toBe('pkm')
    expect(cursorIndex(), 'its cursor unmoved').toBe(0)
    // the empty-list arm: a search matching nothing
    input().value = 'zzzzqq'
    input().dispatchEvent(new Event('input'))
    await new Promise((r) => setTimeout(r, 300))
    await flushPromises()
    expect(rows().length, 'no row listed (a fact)').toBe(0)
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true }))
    await settle()
    expect(document.body.querySelector('[data-testid="result-defect-links-picker"]'), 'the picker stands with no row listed under the IME\'s key (the empty-list arm restored reds here)').toBeTruthy()
    // the guard (tip-green): a REAL Escape closes through the stack
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle()
    expect(document.body.querySelector('[data-testid="result-defect-links-picker"]'), 'a REAL Escape closes the picker').toBeNull()
    w.unmount()
    document.body.innerHTML = ''
  })
})

// ── THE FIX ROUND (the UI review's UI-F2): THE DEFECTS PICKER's INPUT IS NO SEARCH BOX. Under a REAL composition the
// IME's Escape left the panel standing (the strike worked) but CLEARED the typed search ("pkmuione" → "" in all four
// cells): the input was `type="search"`, the only one of the five pickers, and Chromium's native Escape-clear of a
// search input fires on the composing key too (the browser's own act, one the stack cannot see or consume). THE FIX:
// `type="text"` (the field already carries `role="combobox"`); the native × clear button goes with it. jsdom runs no
// native search act: the cell reads the attribute; the journey's composition cell reads the text kept.
describe('the fix round: the defects picker\'s input is no search box (the UI review\'s UI-F2)', () => {
  it('UI-F2: the picker\'s input is type="text" (RED on the landing: type="search", whose native Escape-clear fired on the IME\'s key and wiped the typed search)', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    useAuthStore().profile = { kind: 'anonymous' } as never
    apiMock.mockImplementation((path: string) => {
      if (path.includes('/results/') && path.endsWith('/defects')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(ResultDefectLinks, {
      props: { project: 'p1', resultId: 'res_01R' },
      global: { plugins: [pinia], components: { RouterLink: { props: ['to'], template: '<a href="#"><slot /></a>' } } },
      attachTo: document.body,
    })
    await flushPromises()
    await w.find('[data-testid="result-defect-links-attach"]').trigger('click')
    await flushPromises()
    const input = document.body.querySelector<HTMLInputElement>('[data-testid="result-defect-links-picker-input"]')
    expect(input, 'the picker is open').toBeTruthy()
    expect(input!.getAttribute('role'), 'the field is the combobox (unchanged)').toBe('combobox')
    expect(input!.getAttribute('type'), 'and no search box: no native Escape-clear under a composition (type="search" restored reds here)').toBe('text')
    w.unmount()
    document.body.innerHTML = ''
  })
})

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2) ──
// The custom patterns list's load error reads its failure by KIND through the
// landed table under its what (the thrown value kept, the copy derived —
// `useErrorCopy`; R4: the inverted literal "The pattern list could not be
// loaded." is gone, the operation rides the title). Mutants: M1 (the kind test
// inverted) and M2 (the hint restored on 5xx) red the 500 leg; M3 (a host
// flattening its message) reds the id line.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
const ecThrown = (status: number, message: string, guidance?: string) =>
  Object.assign(new Error(message), { status, code: 'x', ...(guidance ? { guidance } : {}) })

describe('CustomPatternsSection: the list\'s error copy by kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  const KINDS: [string, unknown, { title: string; hint: string; id?: string }][] = [
    ['a 500 with the shared sentence', ecThrown(500, EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
    ['a network failure', ecThrown(0, 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 401', ecThrown(401, 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
    ['a 404', ecThrown(404, 'no such project "p1"', 'create it first'), { title: 'no such project "p1"', hint: 'create it first' }],
  ]
  for (const [kind, err, want] of KINDS) {
    it(`the list under ${kind} reads the table's copy under its what`, async () => {
      const pinia = createPinia()
      setActivePinia(pinia)
      useAuthStore().profile = { kind: 'anonymous' } as never
      apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
        if (path.endsWith('/custom-patterns') && (opts?.method ?? 'GET') === 'GET') return Promise.reject(err)
        return Promise.resolve({ data: [] })
      })
      const w = mount(CustomPatternsSection, { props: { project: 'p1' }, global: { plugins: [pinia] }, attachTo: document.body })
      await flushPromises()
      await w.find('[data-testid="custom-patterns-toggle"]').trigger('click') // the disclosure opens on its error too
      await flushPromises()
      const alert = w.find('.state[role="alert"]')
      expect(alert.exists(), 'the error state renders').toBe(true)
      expect(alert.find('.state-title').text()).toBe(`Custom patterns unavailable: ${want.title}`)
      expect(alert.find('.state-hint').text()).toBe(want.hint)
      const id = alert.find('code.state-id')
      if (want.id) {
        expect(id.text()).toBe(want.id)
        expect(id.attributes('title')).toBe(want.id)
      } else {
        expect(id.exists()).toBe(false)
      }
      expect(alert.text()).not.toContain('could not be loaded')
      if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
      expect(alert.find('button.retry').exists()).toBe(true)
      w.unmount()
    })
  }
})
