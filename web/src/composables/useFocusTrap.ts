/**
 * useFocusTrap (ux-overhaul lane F, the overlay half of major #10):
 * the composable form of the focus discipline RunGlobalsFold shipped
 * (the audit's "model to copy") — every hand-rolled overlay (dialogs,
 * popovers menus mounted as role=dialog) gets the same contract:
 *
 *   1. FOCUS LANDS INSIDE when the overlay opens (the panel is a
 *      tabindex=-1 landing pad; WAI-ARIA: a modal takes focus on open)
 *      — call focusPanel() after the overlay mounts (it awaits
 *      nextTick), BEFORE any fetch.
 *   2. TAB WRAPS: the backdrop does not silence the page behind it, so
 *      Tab/Shift+Tab cycle over the panel's own focusables — bind
 *      trapTab on the panel (@keydown.tab).
 *   3. ESC CLOSES while the overlay is active — the composable owns
 *      the window listener (installed on mount, guarded by active()).
 *   4. FOCUS RETURNS to the trigger — rememberTrigger() on open,
 *      restoreTrigger() on close.
 *
 * The panel ref is the consumer's own (a Teleported modal, an inline
 * popover — the composable never moves DOM). Consumers that already
 * trap through naive-ui's NModal (trapFocus defaults on) do not need
 * this; this is for the hand-rolled div overlays.
 */
import { nextTick, onBeforeUnmount, onMounted, type Ref } from 'vue'

export interface UseFocusTrapOptions {
  /** the trap container (carries tabindex=-1: the focus landing pad) */
  panel: Ref<HTMLElement | null>
  /** is the overlay open? guards the window Esc listener (a component
   *  that stays mounted while closed passes a () => boolean) */
  active: () => boolean
  /** Esc while active */
  onEscape?: () => void
}

/** the focusable inventory (the RunGlobalsFold selector, verbatim) */
const FOCUSABLE_SELECTOR =
  'button:not([disabled]), [href], input:not([disabled]), select, textarea, [tabindex]:not([tabindex="-1"])'

export function useFocusTrap(options: UseFocusTrapOptions) {
  let trigger: HTMLElement | null = null

  /** capture the opener (call BEFORE the overlay renders/focus moves) */
  function rememberTrigger(): void {
    trigger = (document.activeElement as HTMLElement | null) ?? null
  }

  /** focus the landing pad; awaits nextTick so a just-rendered panel
   *  (v-if) is in the DOM before focus() runs */
  async function focusPanel(): Promise<void> {
    await nextTick()
    options.panel.value?.focus()
  }

  /** hand focus back to the opener (call on close, after hiding) */
  function restoreTrigger(): void {
    trigger?.focus()
    trigger = null
  }

  /** Tab/Shift+Tab wrap over the panel's focusables — bind on the panel
   *  element (@keydown.tab). No-op when the focusables list is empty. */
  function trapTab(e: KeyboardEvent): void {
    const panel = options.panel.value
    if (!panel) return
    const focusables = Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR))
    if (!focusables.length) return
    e.preventDefault()
    const first = focusables[0]!
    const last = focusables[focusables.length - 1]!
    const activeEl = document.activeElement as HTMLElement | null
    const idx = activeEl && panel.contains(activeEl) ? focusables.indexOf(activeEl) : -1
    if (e.shiftKey) {
      const next = idx <= 0 ? last : (focusables[idx - 1] ?? last)
      next.focus()
    } else {
      const next = idx < 0 || idx === focusables.length - 1 ? first : (focusables[idx + 1] ?? first)
      next.focus()
    }
  }

  /** the window-level Esc guard (installed on mount, removed on unmount) */
  function onWindowKeydown(e: KeyboardEvent): void {
    if (!options.active()) return
    if (e.key === 'Escape') options.onEscape?.()
  }

  onMounted(() => window.addEventListener('keydown', onWindowKeydown))
  onBeforeUnmount(() => {
    window.removeEventListener('keydown', onWindowKeydown)
    trigger = null
  })

  return { rememberTrigger, focusPanel, restoreTrigger, trapTab, onWindowKeydown }
}
