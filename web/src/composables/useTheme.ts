/**
 * Three-way theme switch (system → light → dark): one decision drives the
 * Allure vars ([data-theme] on <html>), Naive UI's theme, and our aliases.
 * Persisted; default follows the system (DESIGN.md).
 */
import { readonly, ref, watchEffect } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'

const STORAGE = 'testorama.theme'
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
