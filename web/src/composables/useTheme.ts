/**
 * Three-way theme switch (system → light → dark): one decision drives the
 * Allure vars ([data-theme] on <html>), Naive UI's theme, and our aliases.
 * Persisted; default follows the system (DESIGN.md).
 *
 * THE PREF STORE (add-settings-redesign R1): `theme` is a registered
 * account pref (stores/prefs.ts). The INITIAL value reads the store's
 * SYNCHRONOUS boot snapshot at module scope — no flash, no pinia
 * dependency at import time — then the first useTheme() call connects
 * the refs to the live store (pinia is up by then): store → mode on
 * hydration/server truth, mode → store on every local pick. The old
 * `testorama.theme` localStorage key is legacy-migrated once by the
 * store (never read here again).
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
import { readonly, ref, watch, watchEffect } from 'vue'
import { bootPrefValue, usePrefsStore } from '@/stores/prefs'
import { PREF_REGISTRY, THEME_MODES, type ThemeMode } from '@/lib/prefs/registry'

export type { ThemeMode }

/** the design system's own theme storage key (see header — mirrored,
 *  never read back; a LIVE mirror the theme pref rewrites on every
 *  apply — spared by the legacy sweep, see the registry's note) */
const ALLURE_THEME_KEY = 'theme'

const boot = bootPrefValue('theme')
const mode = ref<ThemeMode>(THEME_MODES.includes(boot as ThemeMode) ? (boot as ThemeMode) : 'system')
const media = window.matchMedia('(prefers-color-scheme: dark)')
const resolved = ref<'light' | 'dark'>(resolve(mode.value))

function resolve(m: ThemeMode): 'light' | 'dark' {
  return m === 'system' ? (media.matches ? 'dark' : 'light') : m
}

/** THE NO-MOTION FRAME (add-design-system §6.3): a scheme flip
 *  re-steps hundreds of custom properties at once — without this,
 *  every color transition on the page fires simultaneously and
 *  mid-frame every surface sits between schemes (the wash).
 *  `.tor-no-motion` (base.css) suppresses transitions for ONE FRAME
 *  around the attribute write; the flip paints instantly, then motion
 *  returns. Double-rAF so the class survives until the changed frame
 *  has actually rendered (a single rAF can run before paint).
 *
 *  Exported (add-design-system S2 fix round): the styleguide's
 *  `?sg-theme=` preview writes a TRANSIENT scheme through the same
 *  frame discipline — one implementation, no drift. */
export function writeThemeAttribute(root: HTMLElement, scheme: 'light' | 'dark'): void {
  root.classList.add('tor-no-motion')
  root.setAttribute('data-theme', scheme)
  requestAnimationFrame(() =>
    requestAnimationFrame(() => root.classList.remove('tor-no-motion')),
  )
}

function apply() {
  resolved.value = resolve(mode.value)
  writeThemeAttribute(document.documentElement, resolved.value)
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
 *  system's JS (its module-load side effect writes data-theme once); the
 *  same no-motion frame guards the correction (§6.3) */
export function reapplyTheme(): void {
  writeThemeAttribute(document.documentElement, resolved.value)
}

media.addEventListener('change', () => {
  if (mode.value === 'system') apply()
})

watchEffect(apply)

/** connect the module refs to the live pref store (idempotent; pinia
 *  must be up — first useTheme() call, inside a setup) */
let connected = false
function connect(): void {
  if (connected) return
  connected = true
  const prefs = usePrefsStore()
  // the store booted from the SAME snapshot but may have moved since
  // (server truth landed between import and first use) — adopt once
  const live = prefs.read(PREF_REGISTRY.theme)
  if (live !== mode.value) mode.value = live
  // store → local (hydration, other tabs, reset)
  //
  // AF-2 (fix-mobile-report-regressions, the prefs boot flip-flop): a
  // value ADOPTED from the store is not a user pick. The owner swap on
  // sign-in empties the mirror (mirrorBucket(user:…)) → the store reads
  // the registry default `system` → this watcher adopts it → the
  // local→store watcher below used to WRITE it back as a pending pref,
  // and hydration's rule 1 (pending wins) then pushed `system` over the
  // account's server `dark`. The adoption now marks itself, and the
  // echo it causes is swallowed exactly once.
  let adopted: ThemeMode | null = null
  watch(
    () => prefs.get('theme'),
    (v) => {
      if (typeof v === 'string' && THEME_MODES.includes(v as ThemeMode) && v !== mode.value) {
        adopted = v as ThemeMode
        mode.value = v as ThemeMode
      }
    },
  )
  // local → store (every pick: instant apply, coalesced sync)
  watch(mode, (v) => {
    if (adopted !== null) {
      const echo = adopted === v
      adopted = null
      if (echo) return
    }
    prefs.set('theme', v)
  })
}

export function useTheme() {
  connect()
  function set(m: ThemeMode) {
    mode.value = m
  }
  function cycle() {
    set(mode.value === 'system' ? 'light' : mode.value === 'light' ? 'dark' : 'system')
  }
  return { mode: readonly(mode), resolved: readonly(resolved), set, cycle }
}
