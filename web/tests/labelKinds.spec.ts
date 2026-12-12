/**
 * LabelKindRegistry spec (M1 — the property management ask): defaults +
 * drafts render with status chips, usage toggles and the hidden switch
 * commit PUT immediately with the exact field, confirming a draft sends
 * status=confirmed, reorder swaps two positions, reset issues DELETE, and a
 * failed write rolls back via refetch (never a lying local state).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const LabelKindRegistry = (await import('@/components/settings/LabelKindRegistry.vue')).default
import type { LabelKind } from '@/api/types'

const now = Date.now()

function kind(over: Partial<LabelKind> & { kind: string }): LabelKind {
  return {
    displayName: '',
    position: 0,
    useTree: false,
    useMetadata: true,
    useFacet: false,
    useCase: false,
    hidden: false,
    status: 'default',
    ...over,
  }
}

const SEED: LabelKind[] = [
  kind({ kind: 'suite', position: 0, useTree: true }),
  kind({ kind: 'epic', position: 1 }),
  kind({ kind: 'story', position: 2, useFacet: true }),
  kind({ kind: 'band', position: 3, status: 'draft', firstSeenAt: now - 4000_000, displayName: 'Release band' }),
  kind({ kind: 'owner', position: 4, status: 'confirmed', hidden: false }),
]

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  apiMock.mockImplementation((path: string, opts?: { method?: string; body?: unknown }) => {
    if (path.endsWith('/settings/label-kinds') && (!opts || opts.method === undefined)) {
      // clone like the wire: a JSON round-trip never shares identity —
      // returning the live SEED array let patch() mutate it across tests
      return Promise.resolve({ data: SEED.map((k) => ({ ...k })) })
    }
    // single-kind PUT answers {"data": merged-row} (the envelope — a
    // bare-row mock once hid the real patch() bug, user report a)
    if (/\/settings\/label-kinds\/[^/]+$/.test(path) && opts?.method === 'PUT') {
      const kindMatch = decodeURIComponent(path.split('/label-kinds/')[1] ?? '')
      const existing = SEED.find((k) => k.kind === kindMatch) ?? { kind: kindMatch }
      return Promise.resolve({ data: { ...existing, ...(opts.body as Record<string, unknown>) } })
    }
    return Promise.resolve({})
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountRegistry() {
  const w = mount(LabelKindRegistry, { props: { project: 'demo' }, attachTo: document.body })
  await flushPromises()
  return w
}

describe('LabelKindRegistry', () => {
  it('the note says what to do — no lane jargon in the UI copy (CPY-1, fix-micro-2026-12-07)', async () => {
    const w = await mountRegistry()
    const hint = w.find('.hint')
    expect(hint.exists()).toBe(true)
    // the note keeps its first sentence
    expect(hint.text()).toContain('The property registry')
    // and carries no "lane" word: internal process never ships in copy
    expect(hint.text()).not.toContain('lane')
    w.unmount()
  })

  it('renders the registry sorted by position with status chips per state', async () => {
    const w = await mountRegistry()
    const rows = w.findAll('tbody tr')
    expect(rows).toHaveLength(5)
    expect(rows[0].find('.kind').text()).toBe('suite')
    expect(rows[3].find('.kind').text()).toBe('band')
    // draft chip carries the first-seen hint
    expect(w.find('[data-testid="lk-status-band"]').text()).toMatch(/^draft · found/)
    expect(w.find('[data-testid="lk-status-owner"]').text()).toBe('confirmed')
    expect(w.find('[data-testid="lk-status-suite"]').text()).toBe('default')
    // a set display name renders (click-to-rename affordance)
    expect(rows[3].find('.displayname').text()).toBe('Release band')
  })

  it('usage toggles commit the FULL row with the flipped field (the PUT is a full-document upsert)', async () => {
    const w = await mountRegistry()
    const epic = SEED.find((k) => k.kind === 'epic')!
    await w.find('[data-testid="lk-epic-useTree"]').trigger('click')
    // the body carries the current row + the delta — never a partial
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/label-kinds/epic',
      expect.objectContaining({
        method: 'PUT',
        body: expect.objectContaining({ useTree: true, useMetadata: epic.useMetadata, useFacet: epic.useFacet, position: epic.position, hidden: epic.hidden }),
      }),
    )
    await w.find('[data-testid="lk-story-useFacet"]').trigger('click')
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/label-kinds/story',
      expect.objectContaining({
        method: 'PUT',
        body: expect.objectContaining({ useFacet: false, useTree: false }),
      }),
    )
  })

  it('the chip RE-RENDERS from the PUT response — a dead-looking toggle was the envelope bug (user report a)', async () => {
    const w = await mountRegistry()
    const chip = w.find('[data-testid="lk-epic-useTree"]')
    expect(chip.attributes('aria-pressed')).toBe('false')
    await chip.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="lk-epic-useTree"]').attributes('aria-pressed')).toBe('true')
    // and the hidden switch restyles its row the same way
    await w.find('[data-testid="lk-suite-hidden"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="lk-suite-hidden"]').attributes('aria-checked')).toBe('true')
  })

  it('the hidden kill-switch commits and restyles the row', async () => {
    const w = await mountRegistry()
    await w.find('[data-testid="lk-suite-hidden"]').trigger('click')
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/label-kinds/suite',
      expect.objectContaining({
        method: 'PUT',
        body: expect.objectContaining({ hidden: true, useTree: true, position: 0 }),
      }),
    )
    await flushPromises()
    expect(w.find('tbody tr').classes()).toContain('dim')
  })

  it('confirming a draft sends status=confirmed', async () => {
    const w = await mountRegistry()
    await w.find('[data-testid="lk-confirm-band"]').trigger('click')
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/label-kinds/band',
      expect.objectContaining({
        method: 'PUT',
        body: expect.objectContaining({ status: 'confirmed' }),
      }),
    )
  })

  it('reorder swaps the two rows\u2019 positions (two PUTs, then refetch)', async () => {
    const w = await mountRegistry()
    await w.findAll('tbody tr')[1].find('[aria-label="Move up"]').trigger('click')
    await flushPromises()
    const puts = apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'PUT')
    expect(puts).toHaveLength(2)
    expect(puts[0][1]).toEqual(expect.objectContaining({ body: { position: 0 } })) // epic → 0
    expect(puts[1][1]).toEqual(expect.objectContaining({ body: { position: 1 } })) // suite → 1
  })

  it('drag-and-drop reordering commits the same swap PUTs as the arrows (add-settings-ux P2)', async () => {
    const w = await mountRegistry()
    const rows = w.findAll('[data-testid="lk-row"]')
    expect(rows.length).toBe(5)
    // drag row 1 (epic) onto row 3 (story): adjacent swaps via move()
    await rows[1].trigger('dragstart', { dataTransfer: null })
    await rows[3].trigger('dragover', { dataTransfer: null })
    await rows[3].trigger('drop', { dataTransfer: null })
    await flushPromises()
    const puts = apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'PUT')
    // 2 swaps (1→2, 2→3) = 4 position PUTs across the chain
    expect(puts.length).toBeGreaterThanOrEqual(4)
    expect(puts.some(([, o]) => JSON.stringify((o as { body?: unknown }).body) === JSON.stringify({ position: 2 }))).toBe(true)
    w.unmount()
  })

  it('reset issues DELETE for a non-default row after the inline confirm', async () => {
    const w = await mountRegistry()
    await w.find('[data-testid="lk-reset-band"]').trigger('click')
    await flushPromises()
    // ux-overhaul F4: the reset arms the T2 inline strip; its verb fires
    expect(w.find('[data-testid="lk-confirm-strip-band"]').exists()).toBe(true)
    await w.find('[data-testid="lk-confirm-strip-verb-band"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/label-kinds/band',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })

  it('a failed write toasts and refetches (rollback, never a lying state)', async () => {
    const w = await mountRegistry()
    apiMock.mockRejectedValueOnce(new Error('boom: scope'))
    apiMock.mockImplementation((path: string) =>
      path.endsWith('/settings/label-kinds') ? Promise.resolve({ data: SEED }) : Promise.resolve({}),
    )
    await w.find('[data-testid="lk-epic-useFacet"]').trigger('click')
    await flushPromises()
    // the refetch after failure re-listed the registry
    const lists = apiMock.mock.calls.filter(([p]) => p.endsWith('/settings/label-kinds'))
    expect(lists.length).toBeGreaterThanOrEqual(2)
  })

  it('shows the honest error state when the registry cannot load', async () => {
    apiMock.mockRejectedValue(new Error('needs admin'))
    const w = await mountRegistry()
    expect(w.find('[data-testid="lk-error"]').text()).toContain('needs admin')
  })

  it('P9 (fix-inline-cancels-composition-guard): display-name rename input ignores isComposing and defaultPrevented Escape; real unconsumed Escape cancels, marks defaultPrevented, and sends no PUT on blur', async () => {
    const w = await mountRegistry()
    await w.find('button.displayname').trigger('click')
    await flushPromises()
    const input = w.find('input[aria-label="Display name"]')
    expect(input.exists(), 'display-name rename input mounts').toBe(true)
    await input.setValue('Band-ime')
    const el = input.element as HTMLInputElement
    apiMock.mockClear()

    const readDraft = () => {
      const f = w.find('input[aria-label="Display name"]')
      return f.exists() ? (f.element as HTMLInputElement).value : undefined
    }

    // 1. IME Escape: stays open, draft intact, unprevented
    const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    el.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Escape stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Display name"]').exists(), 'stays open under isComposing Escape').toBe(true)
    expect.soft(readDraft(), 'draft intact after isComposing Escape').toBe('Band-ime')

    // 2. Consumed Escape (defaultPrevented already true): stays open, draft intact
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    el.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Display name"]').exists(), 'stays open under defaultPrevented Escape').toBe(true)
    expect.soft(readDraft(), 'draft intact after defaultPrevented Escape').toBe('Band-ime')

    // 3. Guard: real unconsumed Escape cancels, marks defaultPrevented, and blur sends no PUT
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    el.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real Escape marks defaultPrevented').toBe(true)
    expect(w.find('input[aria-label="Display name"]').exists(), 'real Escape cancels rename').toBe(false)
    el.dispatchEvent(new FocusEvent('blur'))
    await flushPromises()
    const puts = apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PUT')
    expect(puts, 'no PUT sent on blur after cancel').toHaveLength(0)
    w.unmount()
  })

  it('P9 (fix-product-follow-ups-batch-3, item 4): display-name input ignores isComposing, keyCode 229, and defaultPrevented Enter; real Enter commits and marks defaultPrevented', async () => {
    const w = await mountRegistry()
    await w.find('button.displayname').trigger('click')
    await flushPromises()
    const input = w.find('input[aria-label="Display name"]')
    expect(input.exists()).toBe(true)
    await input.setValue('Band-enter')
    const el = input.element as HTMLInputElement
    apiMock.mockClear()

    const puts = () => apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PUT')

    const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
    el.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Enter stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Display name"]').exists(), 'stays open under isComposing Enter').toBe(true)

    const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
    Object.defineProperty(wkEv, 'keyCode', { value: 229 })
    el.dispatchEvent(wkEv)
    await flushPromises()
    expect.soft(wkEv.defaultPrevented, 'keyCode 229 Enter stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Display name"]').exists(), 'stays open under keyCode 229 Enter').toBe(true)

    const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    el.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Display name"]').exists(), 'stays open under consumed Enter').toBe(true)
    expect.soft(puts(), 'zero PUTs under guarded Enters').toHaveLength(0)

    const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    el.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real Enter marks defaultPrevented').toBe(true)
    expect(puts(), 'real Enter commits once').toHaveLength(1)
    expect(w.find('input[aria-label="Display name"]').exists()).toBe(false)
    w.unmount()
  })
})
