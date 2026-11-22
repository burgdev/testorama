/**
 * compareModePrefs (openspec add-report-v3, C1; add-compare-refinements
 * S5): the compare MODE a user picked for an attachment KIND persists
 * per kind — an image pick remembers "overlay" and the next pair opens
 * where the user left off (specs/compare: "the mode persists per
 * kind").
 *
 * The text pair's own `pair | diff` preference is GONE (S5): text
 * compares render through TextCompare alone (unified by default), so
 * there is no second mode left to persist — one control, one view
 * (this also retires the dead synced-scroll path and its ARIA
 * mismatch; the reviewer's D7/S5).
 *
 * add-settings-redesign R1 (the S6 hand-over): `compare_mode` is a
 * registered ACCOUNT pref (lib/prefs/registry.ts) read/written through
 * the ONE store — it follows the signed-in user across browsers, with
 * offline pending + coalesced sync owned by stores/prefs.ts. The
 * legacy `tor.compare-mode.*` localStorage keys were migrated once
 * (without pending; the account wins every key it holds). Values are
 * still VALIDATED on read: a stale or hand-edited server value falls
 * back to the default instead of breaking the toolbar.
 */

import { usePrefsStore } from '@/stores/prefs'
import { PREF_REGISTRY } from '@/lib/prefs/registry'

/** the image pair modes: Allure ImageDiff's five + our custom onion */
export type ImageCompareMode = 'side-by-side' | 'overlay' | 'diff' | 'base' | 'current' | 'onion'

export type CompareFamily = 'image' | 'text' | 'other'

export const IMAGE_MODES: readonly ImageCompareMode[] = ['side-by-side', 'overlay', 'diff', 'base', 'current', 'onion']

/** the spec's default: next-to-each-other (side by side) */
export const DEFAULT_IMAGE_MODE: ImageCompareMode = 'side-by-side'

export function loadImageMode(): ImageCompareMode {
  const store = usePrefsStore()
  store.ensureStarted()
  return store.read(PREF_REGISTRY.compare_mode)
}

export function saveImageMode(mode: ImageCompareMode): void {
  const store = usePrefsStore()
  store.set('compare_mode', mode)
}

/** test hook: clear the persisted pick (back to the default) */
export function resetCompareModes(): void {
  const store = usePrefsStore()
  store.resetKey('compare_mode')
}
