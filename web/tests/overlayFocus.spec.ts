/**
 * Overlay focus spec (fix-round MUST 2/3 + minor #4/#7): the two
 * hand-rolled overlays run the full useFocusTrap contract — focus
 * lands inside on open, Tab wraps, Esc closes AND returns focus to the
 * trigger (FilterHelpDialog's Esc used to emit close without the
 * restore) — and the ConsequenceStrip cancel class is locked: a strip
 * whose row trigger v-ifs away hands focus BACK on cancel (MyTokens'
 * revoke), and the one-time token reveal focuses Done on entry with
 * Esc and the mask inert.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { defineComponent, nextTick, ref } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const FilterHelpDialog = (await import('@/components/FilterHelpDialog.vue')).default
const SavedFiltersMenu = (await import('@/components/SavedFiltersMenu.vue')).default
const MyTokens = (await import('@/components/settings/MyTokens.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})
afterEach(() => {
  document.body.innerHTML = ''
  ;(document.activeElement as HTMLElement | null)?.blur()
})

function esc() {
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
}

/** the help dialog's host: the dialog mounts on open and unmounts on
 *  close — exactly how the filter bar uses it */
const HelpHost = defineComponent({
  components: { FilterHelpDialog },
  setup() {
    const open = ref(false)
    return { open }
  },
  template: `
    <button id="help-trigger" type="button" @click="open = true">syntax</button>
    <FilterHelpDialog v-if="open" @close="open = false" />
  `,
})

async function mountHelp() {
  const w = mount(HelpHost, { attachTo: document.body })
  await flushPromises()
  return w
}

async function openHelp() {
  const trigger = document.querySelector<HTMLElement>('#help-trigger')!
  trigger.focus()
  trigger.click()
  await flushPromises()
  return trigger
}

describe('FilterHelpDialog — the focus-trap contract', () => {
  it('focus lands inside the dialog the moment it opens', async () => {
    await mountHelp()
    await openHelp()
    const panel = document.querySelector<HTMLElement>('[role="dialog"]')!
    expect(panel).toBeTruthy()
    expect(document.activeElement).toBe(panel)
  })

  it('Tab wraps over the panel (the × is the only focusable)', async () => {
    await mountHelp()
    await openHelp()
    const panel = document.querySelector<HTMLElement>('[role="dialog"]')!
    panel.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    await nextTick()
    expect(document.activeElement?.getAttribute('data-testid')).toBe('filter-help-close')
  })

  it('MUST 2: Esc closes AND returns focus to the trigger (close(), not a bare emit)', async () => {
    await mountHelp()
    const trigger = await openHelp()
    expect(document.querySelector('[role="dialog"]')).toBeTruthy()

    esc()
    await flushPromises()
    // closed…
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    // …and focus came back to the help trigger (the bug: body)
    expect(document.activeElement).toBe(trigger)
  })

  it('backdrop and × close the same way: focus returns to the trigger', async () => {
    await mountHelp()
    const trigger = await openHelp()

    const backdrop = document.querySelector<HTMLElement>('.backdrop')!
    backdrop.click() // @click.self: the backdrop itself, not the dialog
    await flushPromises()
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(trigger)

    // the × goes through close() too
    await openHelp()
    ;(document.querySelector('[data-testid="filter-help-close"]') as HTMLElement).click()
    await flushPromises()
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement?.id).toBe('help-trigger')
  })
})

describe('SavedFiltersMenu — the focus-trap contract', () => {
  async function mountMenu() {
    apiMock.mockResolvedValue({
      data: [
        { id: 'f1', name: 'main only', filter: 'branch==main', favorite: true },
        { id: 'f2', name: 'red', filter: 'verdict==failed', favorite: false },
      ],
    })
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/projects/:project/testruns', component: { template: '<div />' } }],
    })
    await router.push('/projects/demo/testruns')
    await router.isReady()
    const w = mount(SavedFiltersMenu, {
      props: { filter: 'branch==main' },
      global: { plugins: [router] },
      attachTo: document.body,
    })
    await flushPromises()
    return w
  }

  async function openMenu() {
    const trigger = document.querySelector<HTMLElement>('[data-testid="saved-filters-trigger"]')!
    trigger.focus()
    trigger.click()
    await flushPromises()
    return trigger
  }

  it('focus lands inside the panel on open; Tab wraps over its focusables', async () => {
    await mountMenu()
    await openMenu()
    const panel = document.querySelector<HTMLElement>('[data-testid="saved-filters-panel"]')!
    expect(panel).toBeTruthy()
    expect(document.activeElement).toBe(panel)

    panel.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    await nextTick()
    expect(document.activeElement?.getAttribute('aria-label')).toBe('Name this filter')
  })

  it('Esc closes and returns focus to the Saved trigger', async () => {
    await mountMenu()
    const trigger = await openMenu()
    esc()
    await flushPromises()
    expect(document.querySelector('[data-testid="saved-filters-panel"]')).toBeNull()
    expect(document.activeElement).toBe(trigger)
  })
})

describe('MyTokens — the ConsequenceStrip cancel class (MUST 3) + the reveal (minor #4)', () => {
  function stubTokens() {
    apiMock.mockImplementation((path: string) => {
      if (String(path).includes('/me/tokens')) {
        return Promise.resolve({
          data: [
            { id: 'k1', name: 'ci-laptop', prefix: 'tor_ab12', scopes: ['read:*'], projects: ['demo'], created_at: 1, revoked: false },
          ],
        })
      }
      return Promise.resolve({ data: [] })
    })
  }

  async function mountTokens() {
    stubTokens()
    const w = mount(MyTokens, { attachTo: document.body })
    await flushPromises()
    return w
  }

  it('revoke cancel returns focus to the row trigger (the v-if class)', async () => {
    await mountTokens()
    // a real click focuses the trash button first (mousedown focus)
    const trash = document.querySelector<HTMLElement>('[data-testid="pat-revoke-k1"]')!
    trash.focus()
    trash.click()
    await flushPromises()

    // the strip opened and took focus (its verb)
    expect(document.querySelector('[data-testid="pat-confirm-k1"]')).toBeTruthy()
    expect(document.activeElement?.getAttribute('data-testid')).toBe('pat-confirm-verb-k1')

    // Esc cancels (the strip's own Esc): the trigger remounts and takes
    // focus back — before the fix it dropped to <body>
    const strip = document.querySelector<HTMLElement>('[data-testid="pat-confirm-k1"]')!
    strip.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    await nextTick()
    expect(document.querySelector('[data-testid="pat-confirm-k1"]')).toBeNull()
    expect(document.activeElement?.getAttribute('data-testid')).toBe('pat-revoke-k1')
  })

  it('the one-time reveal: Done takes focus on entry; Esc and the mask are inert; Done closes', async () => {
    await mountTokens()
    apiMock.mockResolvedValueOnce({
      data: { id: 'k2', name: 'testo', prefix: 'tor_cd34', scopes: [], projects: [], created_at: 2, revoked: false },
      token: 'tor_one_time_secret',
    })
    ;(document.querySelector('[data-testid="pat-mint-open"]') as HTMLElement).click()
    await flushPromises()
    const name = document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement
    name.value = 'testo'
    name.dispatchEvent(new Event('input'))
    await flushPromises()
    // minor #4: Done TAKES FOCUS on entry. naive-ui's focus-trap
    // sentinel re-steals programmatic focus in jsdom (a test-env
    // artifact — real browsers accept in-trap focus), so the assertion
    // rides the focusin EVIDENCE: the recorder is armed BEFORE the
    // mint lands, and the reveal's opening pass focuses Done
    const focusTargets: string[] = []
    document.addEventListener('focusin', (e) =>
      focusTargets.push((e.target as HTMLElement).getAttribute('data-testid') ?? ''),
    )
    ;(document.querySelector('[data-testid="pat-mint-submit"]') as HTMLElement).click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 80))
    await flushPromises()

    const reveal = () => document.querySelector<HTMLElement>('[data-testid="pat-reveal"]')
    expect(reveal()).toBeTruthy()
    expect(reveal()!.textContent).toContain('tor_one_time_secret')
    expect(focusTargets).toContain('pat-reveal-done')

    // Esc is inert (the secret is one-way: Done is the only way out)
    esc()
    await flushPromises()
    expect(reveal()).toBeTruthy()
    expect(reveal()!.style.display).not.toBe('none')

    // the mask is inert too
    const mask = document.querySelector<HTMLElement>('.n-modal-mask')
    mask?.click()
    await new Promise((r) => setTimeout(r, 30))
    await flushPromises()
    expect(reveal()).toBeTruthy()
    expect(reveal()!.style.display).not.toBe('none')

    // Done closes — naive-ui keeps the teleported node hidden
    // (display:none) instead of unmounting it under jsdom's stubbed
    // transitions, so "closed" reads as gone-or-hidden
    ;(document.querySelector('[data-testid="pat-reveal-done"]') as HTMLElement).click()
    await new Promise((r) => setTimeout(r, 30))
    await flushPromises()
    const closed = reveal()
    expect(closed === null || closed!.style.display === 'none').toBe(true)
  })
})
