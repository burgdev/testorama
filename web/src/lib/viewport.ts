/**
 * viewport (fable Block 0 §2.1, THE MOBILE LAW — R1): the three width
 * tiers, ONE source. Every surface — the shell, the panes, the
 * components — reads its tier from here (TS) or from the two named CSS
 * literals; no surface re-invents a breakpoint.
 *
 *   compact  ≤ 640    phones, portrait — one column, one pane at a time
 *   narrow   641–1023 tablets, half-screen laptops — mini rail, stacked
 *   wide     ≥ 1024   the desktop the product is built for (unchanged)
 *
 * CSS cannot read custom properties inside @media, so the numbers live
 * TWICE by design: here as the named constants (the JS truth) and as
 * the two literal px values the token lint pins in CSS ((max-width:
 * 640px) / (max-width: 1023px) — scripts/token-lint.sh fails any other
 * width in an @media under web/src). Moving a tier means moving both —
 * the lint keeps the CSS side honest, this file names the law.
 *
 * Height is NOT a tier (per-pane scrolling stays; no rule keys on
 * max-height), and touch affordances key on (hover: none), never on
 * width (§2.6 — a 1024px tablet still gets touch targets).
 */
import { computed, onMounted, onUnmounted, ref, type ComputedRef, type Ref } from 'vue'

/** the compact tier's ceiling (inclusive) */
export const COMPACT_MAX = 640

/** the narrow tier's ceiling (inclusive); wide starts at NARROW_MAX + 1 */
export const NARROW_MAX = 1023

export interface ViewportTiers {
  /** ≤ COMPACT_MAX (640) */
  compact: Ref<boolean>
  /** COMPACT_MAX+1 … NARROW_MAX (641–1023) */
  narrow: Ref<boolean>
  /** ≥ NARROW_MAX+1 (1024) — also the default when matchMedia is
   *  unavailable (jsdom, exotic embedders): a featureless environment
   *  gets the desktop posture, exactly like the shell's old rail
   *  query defaulted wide */
  wide: ComputedRef<boolean>
}

/** the two queries whose boundaries ARE the tiers; wide is their
 *  complement, derived — a viewport is always in exactly one tier, and
 *  deriving the third also keeps a blanket `matches: true` test stub
 *  from asserting two tiers at once */
const QUERIES: Record<'compact' | 'narrow', string> = {
  compact: `(max-width: ${COMPACT_MAX}px)`,
  narrow: `(min-width: ${COMPACT_MAX + 1}px) and (max-width: ${NARROW_MAX}px)`,
}

/** the tier law as a composable: reactive { compact, narrow, wide },
 *  matchMedia-backed (guarded — jsdom and exotic embedders may not
 *  implement it), listeners wired on mount and dropped on unmount */
export function useViewport(): ViewportTiers {
  const compact = ref(false)
  const narrow = ref(false)
  const wide = computed(() => !compact.value && !narrow.value)

  let wired: { mql: MediaQueryList; onChange: (e: MediaQueryListEvent) => void }[] = []

  onMounted(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return
    wired = (Object.keys(QUERIES) as ('compact' | 'narrow')[]).map((key) => {
      const mql = window.matchMedia(QUERIES[key])
      const set = key === 'compact' ? (m: boolean) => (compact.value = m) : (m: boolean) => (narrow.value = m)
      set(mql.matches)
      const onChange = (e: MediaQueryListEvent) => set(e.matches)
      mql.addEventListener('change', onChange)
      return { mql, onChange }
    })
  })

  onUnmounted(() => {
    for (const { mql, onChange } of wired) mql.removeEventListener('change', onChange)
    wired = []
  })

  return { compact, narrow, wide }
}
