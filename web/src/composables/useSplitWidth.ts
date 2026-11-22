/**
 * useSplitWidth (fix-case-view-parity, the opus UX review P0-3): the
 * ONE width model behind every master-detail split — extracted from
 * TestRunReportView's own constants + persistence semantics (the
 * owner: "exact the same splitter") so the report, the case view and
 * the defects registry share the LAW, not a copy of it. The compare
 * page keeps its RATIO model (its list column tracks the body's
 * percent, a genuinely different geometry) and stays on SplitDivider's
 * raw events.
 *
 * add-settings-redesign R1: a stored pick is the DEVICE pref
 * `split.*` (lib/prefs/registry.ts) — never synced, cleared by
 * "Reset layout" (Preferences → Connection & data). The legacy
 * per-surface localStorage keys were migrated once into the device
 * bucket. The signature keeps the historical storage-key argument
 * (its callers are outside this lane's zone); the known keys map onto
 * their registry entries, an unknown key degrades to session-only.
 *
 * THE LAW (every surface, one vocabulary):
 *  - px bounds: the LEFT pane 240..560 (the 500–600 band); the RIGHT
 *    pane keeps a 280px floor (splitMax = min(560, pane − 280), never
 *    below 240)
 *  - ←/→ step ±32px; Home/End the bounds (SplitDivider emits, this
 *    model applies — keys/bounds are one committed intent each, they
 *    persist per press; drag moves never persist, their RELEASE does)
 *  - the default is clamp(340px, 30% of the pane, 460px) and KEEPS
 *    FOLLOWING THE PANE until the user picks a width (a drag, a key,
 *    a bound); reset returns to the following default
 *  - a pick persists per-user (one registry key per surface); a
 *    stored pick re-clamps into today's bounds at read and survives
 *    the big window again
 *  - reset (double-click / Enter on the divider) lands the default AND
 *    FORGETS the stored pick — unwritten, the default follows the
 *    pane instead of pinning one viewport's number forever
 *  - the pane width is pane-TRUE: the split element's clientWidth at
 *    mount + a ResizeObserver while it lives (the sidebar rail beside
 *    the pane makes window.innerWidth a lie), with the window resize
 *    event as the no-observer fallback (jsdom)
 */
import { computed, onBeforeUnmount, onMounted, ref, type ComputedRef, type Ref } from 'vue'
import { usePrefsStore } from '@/stores/prefs'
import { PREF_REGISTRY } from '@/lib/prefs/registry'

/** the shared constants (the report's own, verbatim) */
export const SPLIT_MIN_PX = 240
export const SPLIT_MAX_PX = 560
export const SPLIT_STEP_PX = 32
export const SPLIT_DETAIL_MIN_PX = 280

/** the historical per-surface storage keys → registry device prefs
 *  (every useSplitWidth call site today; an unknown key keeps the
 *  session-only degradation of a private-mode storage) */
const SPLIT_PREF_KEYS: Record<string, string> = {
  'tor.case.listWidth': 'split.case',
  'tor.defects.listWidth': 'split.defects',
  'tor.report.treeWidth': 'split.report',
}

export interface SplitWidthModel {
  /** the LEFT pane's width in px (the grid column) */
  width: Ref<number>
  /** today's max for the LEFT pane (bounds follow the pane) */
  splitMax: ComputedRef<number>
  /** the floor, for the divider's aria triad */
  min: number
  /** SplitDivider's resize(clientX) — a drag position, pane-relative */
  onResize: (clientX: number) => void
  /** SplitDivider's key(±1) — persists per press (one intent) */
  onKeyStep: (delta: 1 | -1) => void
  /** SplitDivider's bound('min'|'max') — persists per press */
  onBound: (which: 'min' | 'max') => void
  /** SplitDivider's dragend — persistence lands HERE, never per move */
  persist: () => void
  /** SplitDivider's reset — the default + FORGET the stored pick */
  reset: () => void
}

export function useSplitWidth(storageKey: string, splitEl: Ref<HTMLElement | null>): SplitWidthModel {
  /** the split body's live width (pane-true; innerWidth is the seed) */
  const paneWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)

  const splitMax = computed(() =>
    Math.max(SPLIT_MIN_PX, Math.min(SPLIT_MAX_PX, paneWidth.value - SPLIT_DETAIL_MIN_PX)),
  )
  function clampSplit(w: number): number {
    return Math.round(Math.max(SPLIT_MIN_PX, Math.min(splitMax.value, w)))
  }
  /** the default follows the pane: clamp(340px, 30%, 460px) */
  function splitDefault(): number {
    return Math.round(Math.min(460, Math.max(340, paneWidth.value * 0.3)))
  }
  /** the device pref behind this surface's stored pick ('' = the
   *  storage key names no registry entry — session-only) */
  const prefKey = SPLIT_PREF_KEYS[storageKey] ?? ''
  const prefs = usePrefsStore()
  prefs.ensureStarted()
  const splitDefs: Record<string, (typeof PREF_REGISTRY)['split.report']> = {
    'split.case': PREF_REGISTRY['split.case'],
    'split.defects': PREF_REGISTRY['split.defects'],
    'split.report': PREF_REGISTRY['split.report'],
    'split.compare': PREF_REGISTRY['split.compare'],
  }
  function storedSplit(): number | null {
    if (!prefKey) return null // unknown surface: no persistence, the law stands
    const def = splitDefs[prefKey]
    if (!def) return null
    const v = prefs.read(def)
    return typeof v === 'number' ? clampSplit(v) : null
  }

  const storedOnLoad = storedSplit()
  const width = ref<number>(storedOnLoad ?? splitDefault())
  /** whether a pick owns the width: a stored px, or any user gesture
   *  since. While false the default keeps following the pane (the
   *  defects MUST-1 law, unified here) */
  const picked = ref(storedOnLoad !== null)

  function persist() {
    if (!prefKey) return // unknown surface: the width still applies for this view
    prefs.set(prefKey, width.value)
  }
  function setWidth(w: number, persistNow = true) {
    // every caller is a user gesture (a drag position, an arrow step,
    // a bound): from here on a PICK owns the width
    picked.value = true
    width.value = clampSplit(w)
    if (persistNow) persist()
  }

  function onResize(clientX: number) {
    const left = splitEl.value?.getBoundingClientRect().left ?? 0
    setWidth(clientX - left, false)
  }
  function onKeyStep(delta: 1 | -1) {
    setWidth(width.value + delta * SPLIT_STEP_PX)
  }
  function onBound(which: 'min' | 'max') {
    setWidth(which === 'min' ? SPLIT_MIN_PX : splitMax.value)
  }
  function reset() {
    picked.value = false
    width.value = splitDefault()
    if (prefKey) prefs.resetKey(prefKey)
  }

  /** the width against today's pane: a PICK only re-clamps (it
   *  survives the big window again); no pick means the DEFAULT follows
   *  the pane (recompute, never a downward-only clamp) */
  function syncToPane() {
    if (picked.value) {
      if (width.value > splitMax.value) width.value = splitMax.value
    } else {
      width.value = splitDefault()
    }
  }

  /** the window event is the first approximation (the no-op jsdom
   *  polyfill never fires the observer); the pane's own box is the
   *  truth when measurable — a real observer's pane-true callback
   *  refines it in the same frame, before paint */
  function onWindowResize() {
    const el = splitEl.value
    paneWidth.value = el && el.clientWidth > 0 ? Math.round(el.clientWidth) : window.innerWidth
    syncToPane()
  }

  let observer: ResizeObserver | undefined
  onMounted(() => {
    const el = splitEl.value
    if (el && el.clientWidth > 0) paneWidth.value = el.clientWidth
    // the pane is REAL now: recompute against today's bounds — a
    // stored pick re-clamps; with no pick the default is re-derived
    // from the pane (the defects MUST-1 law, unified here)
    syncToPane()
    if (el && typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver((entries) => {
        const w = entries[entries.length - 1]?.contentRect.width ?? el.clientWidth
        if (w > 0) paneWidth.value = Math.round(w)
        syncToPane()
      })
      observer.observe(el)
    }
    window.addEventListener('resize', onWindowResize)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('resize', onWindowResize)
    observer?.disconnect()
  })

  return { width, splitMax, min: SPLIT_MIN_PX, onResize, onKeyStep, onBound, persist, reset }
}
