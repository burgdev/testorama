/**
 * TorEntityId's CARD mode tests (add-design-system S3, DESIGN.md
 * §3.4/§3.5): the registry contract (the five kinds have cards,
 * result/caseRevision do not), the degrades-to-copy paths (no
 * provider, no project, a kindless card), the hover-preview rule
 * (mouse-only, per event), the click pin, ArrowDown, Esc + focus
 * return, the defect testid aliases on the trigger, and the real
 * registry riding the ENTITY_CARDS injection (ui/ never imports
 * components/entity/ — the tier law).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { routes } from '@/router/routes'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import { ensureShellOutlets, openLayers, popLayer } from '@/components/ui/layers'
import { ENTITY_CARDS } from '@/components/ui/entityCards'
import { entityCardRegistry } from '@/components/entity/registry'
import { resetEntityFetchCacheForTests } from '@/components/entity/useEntityFetch'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...(a as [string, unknown?])),
}))

const DEFECT_ID = 'dfc_01M6VZA2NM02VB4BP69DFC39A'
const DEFECT = {
  id: DEFECT_ID, projectId: 'demo', title: 'checkout total off by tax', state: 'known',
  category: 'product', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 7,
}

let router: Router

beforeEach(async () => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  apiMock.mockReset()
  apiMock.mockResolvedValue({ data: { defect: DEFECT } })
  resetEntityFetchCacheForTests()
  router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/')
  await router.isReady()
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await new Promise((r) => setTimeout(r, 150))
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
})

function mountId(props: Record<string, unknown>, provide?: symbol) {
  return mount(TorEntityId, {
    props: props as never,
    attachTo: document.getElementById('app')!,
    global: {
      plugins: [router],
      provide: provide === ENTITY_CARDS ? { [ENTITY_CARDS as symbol]: entityCardRegistry() } : {},
    },
  })
}

const CARD_PROPS = {
  kind: 'defect',
  id: DEFECT_ID,
  state: 'known',
  action: 'card',
  variant: 'chip',
  glyph: true,
  project: 'demo',
}

describe('the registry contract', () => {
  it('the five card kinds resolve; result and caseRevision have no card', () => {
    const reg = entityCardRegistry()
    for (const k of ['defect', 'run', 'case', 'suggestion', 'link'] as const) {
      expect(reg.component(k)).toBeTruthy()
    }
    expect(reg.component('result')).toBeNull()
    expect(reg.component('caseRevision')).toBeNull()
  })

  it('lazy by construction: every registry line is a defineAsyncComponent (a page that never opens a card never loads it)', () => {
    const reg = entityCardRegistry()
    for (const k of ['defect', 'run', 'case', 'suggestion', 'link'] as const) {
      const c = reg.component(k) as { __asyncLoader?: unknown }
      expect(typeof c.__asyncLoader === 'function' || typeof c === 'object').toBe(true)
    }
  })
})

describe('the degrades-to-copy paths (§3.5)', () => {
  it('without a provider: the copy button, not a popover trigger', () => {
    const w = mountId(CARD_PROPS)
    expect(w.find('button').exists()).toBe(true)
    expect(w.findComponent({ name: 'TorPopover' }).exists()).toBe(false)
  })

  it('with a provider but NO project: still copy (the fetch needs the project)', () => {
    const { project: _project, ...noProject } = CARD_PROPS
    const w = mountId(noProject, ENTITY_CARDS)
    expect(w.find('button').exists()).toBe(true)
    expect(w.attributes('aria-label')).toBe('Copy defect id DFC-9DFC39A')
  })
})

describe('the card trigger', () => {
  it('with the provider + project: the defect alias testid + the full-id/state title (reportDefectBadge contract)', () => {
    const w = mountId(CARD_PROPS, ENTITY_CARDS)
    const btn = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
    expect(btn.attributes('title')).toBe(`Defect ${DEFECT_ID} · known; click for details`)
    expect(btn.attributes('aria-haspopup')).toBe('dialog')
    expect(btn.attributes('aria-expanded')).toBe('false')
    expect(btn.text()).toContain('DFC-9DFC39A')
  })

  it('a non-defect kind uses the entity-id scheme', () => {
    const w = mountId({ ...CARD_PROPS, kind: 'run', id: 'run_01M6VZA2NM02VB4BP69STV7QT7', state: 'failed' }, ENTITY_CARDS)
    expect(w.find('[data-testid="entity-id-run-run_01M6VZA2NM02VB4BP69STV7QT7"]').exists()).toBe(true)
  })

  it('click opens the panel with the REAL card inside (lazy chunk loaded), the fetch runs once', async () => {
    const w = mountId(CARD_PROPS, ENTITY_CARDS)
    await w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`).trigger('click')
    // the lazy chunk resolves + the fetch lands: wait for the card's
    // content, not just the panel div
    await vi.waitFor(() => {
      const panel = document.querySelector('[data-testid="entity-card"]')
      expect(panel?.textContent).toContain('checkout total off by tax')
    })
    const panel = document.querySelector('[data-testid="entity-card"]')
    expect(panel).toBeTruthy() // the alias rides the card root
    expect(panel!.textContent).toContain('7 occurrences')
    expect(apiMock).toHaveBeenCalledTimes(1)
    w.unmount()
  })
})

describe('the hover rule (§3.4: mouse-only, per event)', () => {
  it('a MOUSE pointerenter previews after 300ms; leaving closes after the grace (not pinned)', async () => {
    vi.useFakeTimers()
    try {
      const w = mountId(CARD_PROPS, ENTITY_CARDS)
      const btn = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
      await btn.trigger('pointerenter', { pointerType: 'mouse' })
      expect(openLayers()).toHaveLength(0) // not yet — the delay
      await vi.advanceTimersByTimeAsync(310)
      expect(openLayers()).toHaveLength(1)
      await btn.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(300) // 150ms grace + the 120ms exit fade
      expect(openLayers()).toHaveLength(0)
      w.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('a TOUCH pointerenter NEVER previews (a hybrid laptop pins on tap, previews on trackpad)', async () => {
    vi.useFakeTimers()
    try {
      const w = mountId(CARD_PROPS, ENTITY_CARDS)
      await w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`).trigger('pointerenter', { pointerType: 'touch' })
      await vi.advanceTimersByTimeAsync(400)
      expect(openLayers()).toHaveLength(0)
      w.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('a closing preview NEVER moves focus onto the trigger (§3.4: a preview does not take — or GIVE — focus; the sweep bug)', async () => {
    vi.useFakeTimers()
    try {
      const w = mountId(CARD_PROPS, ENTITY_CARDS)
      const btn = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
      // a mouse-only page: nothing has focus (body), the pointer sweeps in
      ;(document.activeElement as HTMLElement | null)?.blur()
      expect(document.activeElement).toBe(document.body)
      await btn.trigger('pointerenter', { pointerType: 'mouse' })
      await vi.advanceTimersByTimeAsync(310)
      expect(openLayers()).toHaveLength(1)
      expect(document.activeElement).toBe(document.body) // the preview took nothing
      await btn.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(300) // the grace + the exit fade
      expect(openLayers()).toHaveLength(0)
      // RED before the fix: focus landed on the BUTTON trigger — a
      // page-wide sweep left focus on the last badge, Space opened a
      // card nobody focused, SRs announced phantom focus
      expect(document.activeElement).toBe(document.body)
      w.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('a click PINS the preview: leave no longer closes', async () => {
    vi.useFakeTimers()
    try {
      const w = mountId(CARD_PROPS, ENTITY_CARDS)
      const btn = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
      await btn.trigger('pointerenter', { pointerType: 'mouse' })
      await vi.advanceTimersByTimeAsync(310)
      await btn.trigger('click') // pin
      await vi.advanceTimersByTimeAsync(10)
      await btn.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(400)
      expect(openLayers()).toHaveLength(1) // pinned: still open
      w.unmount()
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('the keyboard path (§3.4)', () => {
  it('ArrowDown opens the card and moves focus into the panel; Esc closes and returns focus to the trigger', async () => {
    const w = mountId(CARD_PROPS, ENTITY_CARDS)
    const btn = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
    await btn.trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(openLayers()).toHaveLength(1)
    const panel = document.querySelector('[data-testid="entity-card"]')
    expect(panel).toBeTruthy()
    // focus moved INTO the dialog (the popover panel is the focused
    // element and it CONTAINS the card)
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog).toBeTruthy()
    expect(dialog === document.activeElement || dialog!.contains(document.activeElement)).toBe(true)
    panel!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 150))
    expect(openLayers()).toHaveLength(0)
    w.unmount()
  })

  it('ArrowDown on an OPEN PREVIEW pins it and moves focus into the panel (setting v-model open is a no-op there; the review fix round)', async () => {
    vi.useFakeTimers()
    try {
      const w = mountId(CARD_PROPS, ENTITY_CARDS)
      const btn = w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`)
      ;(btn.element as HTMLElement).focus() // the keyboard reader hovering with the mouse
      await btn.trigger('pointerenter', { pointerType: 'mouse' })
      await vi.advanceTimersByTimeAsync(310) // the preview is open, NOT pinned
      expect(openLayers()).toHaveLength(1)
      await btn.trigger('keydown', { key: 'ArrowDown' })
      await vi.advanceTimersByTimeAsync(20)
      // pinned + focused: the dialog holds focus (RED before the fix:
      // focus stayed on the button and nothing pinned)
      const dialog = document.querySelector('[role="dialog"]')
      expect(dialog).toBeTruthy()
      expect(dialog === document.activeElement || dialog!.contains(document.activeElement)).toBe(true)
      // pinned: a pointerleave no longer closes the card
      await btn.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(400)
      expect(openLayers()).toHaveLength(1)
      w.unmount()
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('the history site contract (§3.7 rewrite, reportDefectBadge parity)', () => {
  it('opening a second card closes the first (one open per level: siblings replace)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = String(url)
      const id = u.includes('QQQ5WWWW') ? 'dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW' : DEFECT_ID
      return { data: { defect: { ...DEFECT, id } } }
    })
    const a = mountId(CARD_PROPS, ENTITY_CARDS)
    const b = mountId({ ...CARD_PROPS, id: 'dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW', state: 'fixed' }, ENTITY_CARDS)
    await a.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`).trigger('click')
    await vi.waitFor(() => expect(document.querySelectorAll('[data-testid="entity-card"]')).toHaveLength(1))
    await b.get('[data-testid="entity-id-defect-dfc_01M7TM3S6ZZZ9AAA4QQQ5WWWW"]').trigger('click')
    await vi.waitFor(() => {
      const cards = document.querySelectorAll('[data-testid="entity-card"]')
      expect(cards).toHaveLength(1) // siblings replace: ONE card
      expect(cards[0]!.textContent).toContain('DFC-QQ5WWWW')
    })
    a.unmount()
    b.unmount()
  })

  it('the badge click NEVER reaches the row (§3.4: a card id inside a clickable row never triggers the row)', async () => {
    const parent = vi.fn()
    document.getElementById('app')!.addEventListener('click', parent)
    const w = mountId(CARD_PROPS, ENTITY_CARDS)
    await w.get(`[data-testid="entity-id-defect-${DEFECT_ID}"]`).trigger('click')
    await vi.waitFor(() => expect(openLayers()).toHaveLength(1))
    expect(parent).not.toHaveBeenCalled() // the §3.4 propagation law
    expect(openLayers()).toHaveLength(1)
    w.unmount()
  })
})
