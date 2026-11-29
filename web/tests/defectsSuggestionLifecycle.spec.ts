/**
 * Component tests for the suggestion lifecycle surfaces (openspec
 * fix-suggestion-lifecycle):
 * - the SUG- display law (shortSuggestionId: prefix + last 7, full id
 *   never rewritten);
 * - the dismiss ASK (DismissSuggestionAsk): both answers where a run
 *   context exists, future-only without one, the consequence sentence
 *   per mode, and the wire body (mode/runId/until) on the verb;
 * - the persisted draft (PatternEditor draft mode): the row's stored
 *   pair prefills the editor and the save verb PATCHes the row;
 * - the fingerprint registry (SignatureTab): the claimed shapes list
 *   renders with provenance and the two-step remove verb DELETEs the
 *   claim and reports the split.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import DismissSuggestionAsk from '@/components/defects/DismissSuggestionAsk.vue'
import SuggestionOverview from '@/components/defects/tabs/SuggestionOverview.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import SignatureTab from '@/components/defects/tabs/SignatureTab.vue'

import type { TriageSuggestion } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { shortId } from '@/lib/entityId'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const baseSuggestion: TriageSuggestion = {
  id: 'sug_01M7XRVC2FJZRSXH6BEFT4F2YH',
  projectId: 'p1',
  kind: 'fingerprint',
  fingerprint: 'ab12'.repeat(16),
  caseId: 'c1',
  resultId: 'r1',
  category: 'product',
  state: 'open',
  sampleStatus: 'failed',
  sampleMessage: 'boom checkout card declined',
  sampleTrace: 'at Shop.checkout (shop.spec.ts:42)',
  occurrences: 3,
  firstSeenAt: 1,
  lastSeenAt: 2,
}

function nextResolve(body: unknown) {
  apiMock.mockResolvedValueOnce(body)
}

// DOM evidence (fix-suggestion-lifecycle, the lane's evidence law):
// when TESTORAMA_EVIDENCE_DIR is set, the mounted surfaces' HTML lands
// there for _work/ review; the normal battery run writes nothing.
const EVIDENCE_DIR = process.env.TESTORAMA_EVIDENCE_DIR
async function evidence(name: string, html: string) {
  if (!EVIDENCE_DIR) return
  try {
    const fs = await import('node:fs')
    fs.mkdirSync(EVIDENCE_DIR, { recursive: true })
    fs.writeFileSync(`${EVIDENCE_DIR}/${name}.html`, `<!doctype html>
<meta charset="utf8">
<title>${name} (DOM evidence, fix-suggestion-lifecycle)</title>
<style>body{background:#f6f8f8;color:#15201f;font:14px/1.45 IBM Plex Sans,sans-serif;padding:16px;max-width:760px}</style>
${html}`)
  } catch { /* evidence is best-effort; never fails the battery */ }
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
})
afterEach(() => {
  vi.restoreAllMocks()
})

describe('shortSuggestionId (the ULID display law)', () => {
  it('renders SUG- plus the last 7 chars, uppercase', () => {
    expect(shortId('suggestion', 'sug_01M7XRVC2FJZRSXH6BEFT4F2YH')).toBe('SUG-FT4F2YH')
  })
  it('passes non-suggestion ids through untouched (never re-cast)', () => {
    expect(shortId('suggestion', 'dfc_01M7XRVC2FJZRSXH6BEFT4F2YH')).toBe('dfc_01M7XRVC2FJZRSXH6BEFT4F2YH')
    expect(shortId('suggestion', 'plain')).toBe('plain')
    expect(shortId('suggestion', undefined)).toBe('')
    expect(shortId('defect', 'sug_01M7XRVC2FJZRSXH6BEFT4F2YH')).toBe('sug_01M7XRVC2FJZRSXH6BEFT4F2YH')
  })
})

describe('DismissSuggestionAsk (the dismiss ask)', () => {
  const mountAsk = (runId?: string) =>
    mount(DismissSuggestionAsk, {
      props: { project: 'p1', suggestion: baseSuggestion, runId },
    })

  it('offers both answers where a run context exists and defaults to this run', async () => {
    const w = mountAsk('run_1')
    expect(w.find('[data-testid="dismiss-ask-mode-run"]').exists()).toBe(true)
    expect((w.find('[data-testid="dismiss-ask-mode-run"]').element as HTMLInputElement).checked).toBe(true)
    expect(w.find('[data-testid="dismiss-ask-mode-future"]').exists()).toBe(true)
    await evidence('dismiss-ask-run-context', w.html())
  })

  it('offers only the future answer without a run context (the registry)', () => {
    const w = mountAsk()
    expect(w.find('[data-testid="dismiss-ask-mode-run"]').exists()).toBe(false)
    expect(w.find('[data-testid="dismiss-ask-mode-future"]').exists()).toBe(true)
  })

  it('states the run-scoped consequence: hidden here, later runs resurface it', () => {
    const w = mountAsk('run_1')
    const copy = w.find('[data-testid="dismiss-ask-consequence"]').text()
    expect(copy).toContain("this run's pending list only")
    expect(copy).toContain('The 3 failures stay unassigned')
    expect(copy).toContain('next failing run surfaces the suggestion again')
  })

  it('states the sticky consequence for the indefinite future dismiss', async () => {
    const w = mountAsk('run_1')
    await w.find('[data-testid="dismiss-ask-mode-future"]').setValue('future')
    const copy = w.find('[data-testid="dismiss-ask-consequence"]').text()
    expect(copy).toContain('The 3 failures stay unassigned')
    expect(copy).toContain('stay quiet')
    expect(copy).toContain('reopen it any time from the registry\'s Dismissed filter')
    await evidence('dismiss-ask-future', w.html())
  })

  it('sends mode run with the run id on the verb', async () => {
    const w = mountAsk('run_1')
    nextResolve({})
    await w.find('[data-testid="dismiss-ask-confirm"]').trigger('click')
    await flushPromises()
    const [path, opts] = apiMock.mock.calls[0] as [string, { method: string; body: Record<string, unknown> }]
    expect(path).toContain('/triage/queue/sug_01M7XRVC2FJZRSXH6BEFT4F2YH/dismiss')
    expect(opts.method).toBe('POST')
    expect(opts.body.mode).toBe('run')
    expect(opts.body.runId).toBe('run_1')
    expect(opts.body.until).toBeUndefined()
    expect(w.emitted('done')).toHaveLength(1)
  })

  it('renders the anchored copy for a verify row (no scope rows)', () => {
    const w = mount(DismissSuggestionAsk, {
      props: { project: 'p1', suggestion: { ...baseSuggestion, kind: 'verify' }, runId: 'run_1' },
    })
    expect(w.find('[data-testid="dismiss-ask-consequence"]').text()).toContain('does not come back for the same fix')
    expect(w.find('[data-testid="dismiss-ask-mode-run"]').exists()).toBe(false)
    expect(w.find('[data-testid="dismiss-ask-until-reopened"]').exists()).toBe(false)
  })

  it('sends mode future with the chosen until date', async () => {
    const w = mountAsk()
    await w.find('[data-testid="dismiss-ask-until-custom"]').setValue('custom')
    await w.find('[data-testid="dismiss-ask-until-date"]').setValue('2030-01-15')
    nextResolve({})
    await w.find('[data-testid="dismiss-ask-confirm"]').trigger('click')
    await flushPromises()
    const [, opts] = apiMock.mock.calls[0] as [string, { body: { mode: string; until: number } }]
    expect(opts.body.mode).toBe('future')
    expect(opts.body.until).toBeGreaterThan(Date.now())
    expect(new Date(opts.body.until).getUTCFullYear()).toBe(2030)
  })

  it('refuses the verb while the custom date is empty (never a silent fall-back)', async () => {
    const w = mountAsk()
    await w.find('[data-testid="dismiss-ask-mode-future"]').setValue('future')
    await w.find('[data-testid="dismiss-ask-until-custom"]').setValue('custom')
    const ok = w.find('[data-testid="dismiss-ask-confirm"]')
    expect((ok.element as HTMLButtonElement).disabled).toBe(true)
    await w.find('[data-testid="dismiss-ask-until-date"]').setValue('2030-01-15')
    expect((ok.element as HTMLButtonElement).disabled).toBe(false)
  })

  it('sends the indefinite future dismiss without an until', async () => {
    const w = mountAsk()
    await w.find('[data-testid="dismiss-ask-mode-future"]').setValue('future')
    await w.find('[data-testid="dismiss-ask-until-reopened"]').setValue('indefinite')
    nextResolve({})
    await w.find('[data-testid="dismiss-ask-confirm"]').trigger('click')
    await flushPromises()
    const [, opts] = apiMock.mock.calls[0] as [string, { body: { mode: string; until?: number } }]
    expect(opts.body.mode).toBe('future')
    expect(opts.body.until).toBeUndefined()
  })
})

describe('SuggestionOverview (the sticky dismiss ledger + the reopen)', () => {
  function mountOverview(s: Partial<TriageSuggestion>) {
    return mount(SuggestionOverview, {
      props: { project: 'p1', suggestion: { ...baseSuggestion, ...s } as SignatureSuggestion },
    })
  }

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 100):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'query'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('shows the quiet counter and the until rule on a dismissed row', () => {
    const w = mountOverview({ state: 'dismissed', dismissedSeen: 4, dismissedUntil: 1893456000000 })
    const ledger = w.find('[data-testid="suggestion-quiet-ledger"]').text()
    expect(ledger).toContain('resurfaces after')
    expect(ledger).toContain('4 quiet failures since dismissal')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 101):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'query'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('states the indefinite rule and offers the reopen verb', async () => {
    const w = mountOverview({ state: 'dismissed', dismissedSeen: 2 })
    expect(w.find('[data-testid="suggestion-quiet-ledger"]').text()).toContain('until reopened')
    nextResolve({ data: baseSuggestion })
    await w.find('[data-testid="suggestion-reopen"]').trigger('click')
    await flushPromises()
    const [path, opts] = apiMock.mock.calls[0] as [string, { method: string }]
    expect(path).toContain('/triage/queue/sug_01M7XRVC2FJZRSXH6BEFT4F2YH/reopen')
    expect(opts.method).toBe('POST')
    expect(w.emitted('changed')).toBeTruthy()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 102):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'query'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('renders the split lineage and the fold redirect', () => {
    const w = mountOverview({
      state: 'open',
      splitFromDefect: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB',
      absorbedInto: 'sug_01M7XRVC0AAAAAAAAAAAAZZZZZZ',
    })
    expect(w.find('[data-testid="suggestion-split-lineage"]').text()).toContain('DFC-471Q0NB')
    expect(w.find('[data-testid="suggestion-absorbed-redirect"]').text()).toContain('SUG-')
  })
})

describe('PatternEditor draft mode (the persisted draft)', () => {
  const draftSuggestion: SignatureSuggestion = {
    ...baseSuggestion,
    signature: { status: 'failed', message: ['boom checkout card declined'], trace: [] },
    draftPattern: { message: 'boom\\s+checkout', trace: 'shop\\.checkout' },
  }

  function mountEditor(draft: SignatureSuggestion) {
    return mount(PatternEditor, {
      props: { project: 'p1', draft, occurrences: [] },
      global: { stubs: { RegexField: true, RegexHelper: true, ServerPreview: true, teleport: true } },
    })
  }

  it('prefills from the row’s stored draft, not the generated pair', () => {
    const w = mountEditor(draftSuggestion)
    expect(w.find('[data-testid="pattern-draft-save"]').exists()).toBe(true)
    // the generated pair from the signature differs from the stored draft
    expect((w.vm as unknown as { draftMsg: string }).draftMsg).toBe('boom\\s+checkout')
  })

  it('PATCHes the current pair onto the row when the save verb fires', async () => {
    const w = mountEditor(draftSuggestion)
    nextResolve({ data: draftSuggestion })
    await w.find('[data-testid="pattern-draft-save"]').trigger('click')
    await flushPromises()
    const [path, opts] = apiMock.mock.calls[0] as [string, { method: string; body: { draftPattern: { message: string; trace: string } } }]
    expect(path).toContain('/triage/queue/sug_01M7XRVC2FJZRSXH6BEFT4F2YH')
    expect(opts.method).toBe('PATCH')
    expect(opts.body.draftPattern.message).toBe('boom\\s+checkout')
    expect(opts.body.draftPattern.trace).toBe('shop\\.checkout')
  })
})

describe('SignatureTab claimed shapes (the fingerprint registry)', () => {
  const defect: SignatureDefect = {
    id: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB',
    projectId: 'p1',
    title: 'Checkout declines',
    state: 'known',
    category: 'product',
    fingerprint: 'cd34'.repeat(16),
    message: 'boom',
    createdBy: 'human',
    createdAt: 1,
    updatedAt: 2,
    occurrences: 2,
    matchSource: 'computed',
    signature: { status: 'failed', message: ['boom'], trace: [] },
  }

  function mountTab() {
    return mount(SignatureTab, {
      props: {
        project: 'p1',
        defect,
        occurrences: [],
        mergeCandidates: [],
        openSuggestions: [],
        openHint: 0,
        mergeHint: 0,
      },
      global: {
        stubs: { PreactIsland: true, PatternEditor: true, RegexField: true, RegexHelper: true, teleport: true },
      },
    })
  }

  const claimsAnswer = {
    data: [
      { fingerprint: 'cd34'.repeat(16), defectId: defect.id, source: 'own', createdBy: '', createdAt: 1, own: true },
      {
        fingerprint: 'ef56'.repeat(16),
        defectId: defect.id,
        source: 'confirm-into',
        createdBy: 'triager',
        createdAt: 3,
        own: false,
      },
    ],
  }

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 103):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'query'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('lists the claimed shapes with provenance (never the defect’s own)', async () => {
    nextResolve(claimsAnswer)
    const w = mountTab()
    await flushPromises()
    const rows = w.findAll('[data-testid="signature-fingerprint-claim"]')
    expect(rows).toHaveLength(1) // the own row is the Fingerprint row above, not a claim
    expect(rows[0].text()).toContain('confirmed into this defect')
    expect(rows[0].text()).toContain('triager')
    await evidence('signature-tab-claims', w.find('[data-testid="signature-fingerprint-claims"]').html())
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 104):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'query'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('removes a claim through the two-step verb and reports the split', async () => {
    nextResolve(claimsAnswer)
    const w = mountTab()
    await flushPromises()
    await w.find('[data-testid="signature-fingerprint-claim-remove"]').trigger('click')
    // the split's strip: the shared consequence grammar, two bullets
    const strip = w.find('[data-testid="signature-fingerprint-claim-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('next failures stop routing here')
    expect(strip.text()).toContain('own pattern and fingerprint are untouched')
    nextResolve({ data: { defect, fingerprint: 'ef56'.repeat(16), detached: 1 } })
    nextResolve({ data: claimsAnswer.data.slice(0, 1) })
    await w.find('[data-testid="signature-fingerprint-claim-remove-ok"]').trigger('click')
    await flushPromises()
    const [path, opts] = apiMock.mock.calls.find(
      (c) => (c[0] as string).includes('/fingerprints/') && (c[1] as { method: string }).method === 'DELETE',
    ) as [string, { method: string }]
    expect(path).toContain(`/defects/${defect.id}/fingerprints/ef56ef56`)
    expect(opts.method).toBe('DELETE')
    expect(w.emitted('changed')).toBeTruthy()
  })
})
