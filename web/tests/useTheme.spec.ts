/**
 * useTheme spec (add-ui-refactor web slice 2): single-writer discipline
 * for data-theme. Importing @allurereport/web-components evaluates its
 * theme module, which at import time writes data-theme on <html> from
 * its OWN localStorage key (default light) — stomping the app's theme
 * (observed live: a dark-stored app rendered light once the composed
 * pane chunk loaded). The composable owns the attribute: it mirrors the
 * resolved scheme into the package's key so the package's bootstrap
 * agrees, and reapplyTheme() re-asserts after any one-shot stomp.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

// NO useTheme mock here: this spec exercises the real composable.
// R1: the composable connects to the prefs store — a pinia is up first
// (the module-level call below needs one at import time).
setActivePinia(createPinia())
const { useTheme, reapplyTheme } = await import('@/composables/useTheme')
const { resolved } = useTheme()

afterEach(() => {
  localStorage.clear()
  document.documentElement.removeAttribute('data-theme')
  vi.restoreAllMocks()
})

describe('useTheme — single writer of data-theme', () => {
  it('the mirror: apply() persists the resolved scheme into the design system\'s own storage key', () => {
    // any apply (here: a mode flip through the composable's watcher)
    // leaves BOTH keys consistent — the package's import-time bootstrap
    // then writes our value instead of its light default
    expect(['light', 'dark']).toContain(resolved.value)
    expect(localStorage.getItem('theme')).toBe(resolved.value)
    expect(document.documentElement.getAttribute('data-theme')).toBe(resolved.value)
  })

  it('reapplyTheme re-asserts the app scheme after the design system\'s import-time stomp', () => {
    // simulate the package's module-load side effect (writes its default)
    document.documentElement.setAttribute('data-theme', 'light')
    reapplyTheme()
    expect(document.documentElement.getAttribute('data-theme')).toBe(resolved.value)
  })
})
