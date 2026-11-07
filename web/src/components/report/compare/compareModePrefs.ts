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
 * Storage: localStorage (the DashboardView view-mode precedent — a
 * viewport preference, not data; the server-side user-pref plane is
 * for content choices like history columns). Keys are namespaced per
 * kind and values are VALIDATED on read, so a stale or hand-edited
 * entry falls back to the default instead of breaking the toolbar.
 */

/** the image pair modes: Allure ImageDiff's five + our custom onion */
export type ImageCompareMode = 'side-by-side' | 'overlay' | 'diff' | 'base' | 'current' | 'onion'

export type CompareFamily = 'image' | 'text' | 'other'

export const IMAGE_MODES: readonly ImageCompareMode[] = ['side-by-side', 'overlay', 'diff', 'base', 'current', 'onion']

/** the spec's default: next-to-each-other (side by side) */
export const DEFAULT_IMAGE_MODE: ImageCompareMode = 'side-by-side'

const KEY_PREFIX = 'tor.compare-mode.'

function readRaw(kind: CompareFamily): string | null {
  try {
    return localStorage.getItem(KEY_PREFIX + kind)
  } catch {
    return null /* storage unavailable (embed/private mode) — default stands */
  }
}

function writeRaw(kind: CompareFamily, mode: string): void {
  try {
    localStorage.setItem(KEY_PREFIX + kind, mode)
  } catch {
    /* unreadable storage never blocks a mode switch — session-only then */
  }
}

export function loadImageMode(): ImageCompareMode {
  const v = readRaw('image')
  return IMAGE_MODES.includes(v as ImageCompareMode) ? (v as ImageCompareMode) : DEFAULT_IMAGE_MODE
}

export function saveImageMode(mode: ImageCompareMode): void {
  writeRaw('image', mode)
}

/** test hook: clear the persisted picks */
export function resetCompareModes(): void {
  for (const kind of ['image', 'text'] as const) {
    try {
      localStorage.removeItem(KEY_PREFIX + kind)
    } catch {
      /* ignore */
    }
  }
}
