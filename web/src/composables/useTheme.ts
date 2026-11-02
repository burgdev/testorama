/**
 * Three-way theme switch (system → light → dark): one decision drives the
 * Allure vars ([data-theme] on <html>), Naive UI's theme, and our aliases.
 * Persisted; default follows the system (DESIGN.md).
 *
 * SINGLE-WRITER DISCIPLINE (add-ui-refactor web slice 2): importing
 * @allurereport/web-components (the design system the composed pane
 * mounts islands from) evaluates its theme module, which at IMPORT TIME
 * reads its own localStorage key ("theme", default "auto") and WRITES
 * data-theme on <html> — stomping this composable's value. We stay the
 * single writer by (a) mirroring our resolved scheme into their key so
 * their import-time bootstrap agrees with us (key observed in the
 * pinned 3.22.1 bundle; re-verify on package upgrades — D0.1) and
 * (b) reapplyTheme() letting importers win the one-shot stomp.
 */
import { readonly, ref, watchEffect } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'

const STORAGE = 'testorama.theme'
/** the design system's own theme storage key (see header — mirrored, never read back) */
const ALLURE_THEME_KEY = 'theme'
const mode = ref<ThemeMode>(load())
const media = window.matchMedia('(prefers-color-scheme: dark)')
const resolved = ref<'light' | 'dark'>(resolve(mode.value))

function load(): ThemeMode {
  try {
    const v = localStorage.getItem(STORAGE)
    return v === 'light' || v === 'dark' ? v : 'system'
  } catch {
    return 'system'
  }
}

function resolve(m: ThemeMode): 'light' | 'dark' {
  return m === 'system' ? (media.matches ? 'dark' : 'light') : m
}

function apply() {
  resolved.value = resolve(mode.value)
  document.documentElement.setAttribute('data-theme', resolved.value)
  try {
    // mirror so the package's import-time bootstrap writes OUR scheme
    // (a concrete light/dark — never "auto" — so its media fallback never
    // disagrees with the app's persisted choice)
    localStorage.setItem(ALLURE_THEME_KEY, resolved.value)
  } catch {
    /* private mode: reapplyTheme still wins the stomp */
  }
}

/** re-assert the app's theme on <html> — call after importing the design
 *  system's JS (its module-load side effect writes data-theme once) */
export function reapplyTheme(): void {
  document.documentElement.setAttribute('data-theme', resolved.value)
}

media.addEventListener('change', () => {
  if (mode.value === 'system') apply()
})

watchEffect(apply)

export function useTheme() {
  function set(m: ThemeMode) {
    mode.value = m
    try {
      if (m === 'system') localStorage.removeItem(STORAGE)
      else localStorage.setItem(STORAGE, m)
    } catch {
      /* session-only */
    }
  }
  function cycle() {
    set(mode.value === 'system' ? 'light' : mode.value === 'light' ? 'dark' : 'system')
  }
  return { mode: readonly(mode), resolved: readonly(resolved), set, cycle }
}
