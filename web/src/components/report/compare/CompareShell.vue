<script setup lang="ts">
/**
 * CompareShell (openspec fix-compare-unified, opus M1+M8+S3+S4): the
 * ONE compare LAYOUT the three modes render into:
 *
 *   head    the host view's (CompareModeView: TorPaneHeader level 1,
 *           add-ui-page-anatomy task 4.D; design 2's two rows: "‹ Run
 *           report" · the mode's verb · zen · ModeSwitch · the pinned
 *           base · Swap · Diff | Side by side, over the h1 "Compare";
 *           the filter row under it)
 *   body    THE SHELL: the resizable split — left the mode's RAIL
 *           (slot), right PairHeader over PairDiffPane / DualReport
 *           (slot); the compare keyboard (S4)
 *
 * The grammar that unifies (M1): Base is PINNED (the head), Target is
 * the rail selection. Keyboard (S4): j/k and ↑/↓ step the rail, b sets
 * the base on the focused row, d/s switch Diff/Side by side, `/` the
 * filter (CompareFilterBar's own law). The shell owns the split ratio
 * (the bounds law: 240 min / 560 cap rail, 280 min right) — the same
 * model the run-compare page carries, its own storage key.
 *
 * THE HEAD LIVES IN THE VIEW (task 4.D's finding, recorded in the
 * lane's report): the letter put the TorPaneHeader here, but the
 * anatomy law L26 counts the level-1 headers over each view's REACH,
 * and this zone's three views (CompareModeView, TestRunCompareView,
 * CompareResultsView) share `report/compare/**`: a header in this
 * file would count for all three (two in all for the other two, red
 * with no waiver by construction). The head is the page's, as Cases'
 * and the report's are their view's; the shell is the layout.
 *
 * Presentation only: fetching, filtering truth, the head and the
 * per-mode rails live in the host view (CompareModeView).
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import { registerKey } from '@/components/ui/keys'
import type { CompareModeKey } from './compareModes'

const props = withDefaults(
  defineProps<{
    mode: CompareModeKey
    /** Diff | Side by side (v-model): the d/s keys write it */
    viewMode: 'diff' | 'dual'
    /** the rail's aria label */
    railLabel: string
    /** localStorage key for the split ratio (per surface) */
    splitKey?: string
  }>(),
  { splitKey: 'tor.compare-mode-split' },
)

const emit = defineEmits<{
  'update:viewMode': [m: 'diff' | 'dual']
  /** rail selection moved by keyboard (S4) */
  'rail-step': [dir: -1 | 1]
  /** b on the focused rail row (S4) */
  'rail-set-base': []
}>()

function setViewMode(m: 'diff' | 'dual') {
  if (props.viewMode === m) return
  emit('update:viewMode', m)
}

// --- keyboard (S4 → S6: THE REGISTRY) ----------------------------------------------
// The compare verbs register into ui/keys.ts (scope surface — the
// registry owns field suppression and the layer-stack dispatch, L15's
// one owner). THIS registration is what re-rules the free keys on the
// compare routes: with the surface's own keys in the registry, App.vue
// drops them from LEGACY_KEYMAP_ROUTES and the global `f`/`?`/`/`/`g`
// grammar wakes up here too (§7.6/§8.3's interim gate, closed by S6).

/** the no-remount probe counter (§7.6): ds-report-zen reads it across
 *  zen toggles — a remount would build a fresh node without it */
let mountTotal = 0
const mountN = ref<string | null>(null)

const offs: Array<() => void> = []
onMounted(() => {
  mountTotal += 1
  mountN.value = String(mountTotal)
  offs.push(
    registerKey({ id: 'cmp:rail-next', key: 'j', scope: 'surface', label: 'Next rail row', run: () => emit('rail-step', 1) }),
    registerKey({ id: 'cmp:rail-prev', key: 'k', scope: 'surface', label: 'Previous rail row', run: () => emit('rail-step', -1) }),
    registerKey({ id: 'cmp:rail-next-arrow', key: 'ArrowDown', scope: 'surface', label: 'Next rail row', run: () => emit('rail-step', 1) }),
    registerKey({ id: 'cmp:rail-prev-arrow', key: 'ArrowUp', scope: 'surface', label: 'Previous rail row', run: () => emit('rail-step', -1) }),
    registerKey({ id: 'cmp:set-base', key: 'b', scope: 'surface', label: 'Set the base on the focused rail row', run: () => emit('rail-set-base') }),
    registerKey({ id: 'cmp:view-diff', key: 'd', scope: 'surface', label: 'Diff view', run: () => setViewMode('diff') }),
    registerKey({ id: 'cmp:view-dual', key: 's', scope: 'surface', label: 'Side by side view', run: () => setViewMode('dual') }),
  )
})
onBeforeUnmount(() => {
  for (const off of offs) off()
  offs.length = 0
})

// --- the resizable split (the bounds law: 240/560 rail, 280 right) ------------------

const DEFAULT_SPLIT = 0.4
const LIST_MIN_PX = 240
const LIST_MAX_PX = 560
const RIGHT_MIN_PX = 280
const bodyEl = ref<HTMLElement | null>(null)
const bodyWidth = ref(0)

function loadSplit(): number {
  try {
    const v = Number(localStorage.getItem(props.splitKey))
    return Number.isFinite(v) && v > 0.15 && v < 0.85 ? v : DEFAULT_SPLIT
  } catch {
    return DEFAULT_SPLIT
  }
}

const split = ref(loadSplit())

function splitBounds(): { min: number; max: number } {
  const w = Math.max(1, bodyWidth.value || bodyEl.value?.clientWidth || 1200)
  const min = Math.min(0.5, LIST_MIN_PX / w)
  const max = Math.max(min, Math.min(0.85, LIST_MAX_PX / w, 1 - RIGHT_MIN_PX / w))
  return { min, max }
}

function clampSplit(v: number): number {
  const { min, max } = splitBounds()
  return Math.max(min, Math.min(max, v))
}

function setSplit(v: number, persist = true) {
  split.value = clampSplit(v)
  if (persist) persistSplit()
}

function persistSplit() {
  try {
    localStorage.setItem(props.splitKey, String(split.value))
  } catch {
    /* unreadable storage: the session split still works */
  }
}

function onSplitResize(clientX: number) {
  if (!bodyEl.value) return
  const r = bodyEl.value.getBoundingClientRect()
  setSplit((clientX - r.left) / Math.max(1, r.width), false)
}

function onBodyResize() {
  bodyWidth.value = bodyEl.value?.clientWidth ?? 0
  split.value = clampSplit(split.value)
}

onMounted(() => {
  bodyWidth.value = bodyEl.value?.clientWidth ?? 0
  window.addEventListener('resize', onBodyResize)
})
onBeforeUnmount(() => window.removeEventListener('resize', onBodyResize))

const splitPct = computed(() => Math.round(split.value * 100))
const ariaSplitMin = computed(() => Math.round(splitBounds().min * 100))
const ariaSplitMax = computed(() => Math.round(splitBounds().max * 100))
const listCol = computed(() => `minmax(${LIST_MIN_PX}px, ${(split.value * 100).toFixed(2)}%)`)
</script>

<template>
  <div
    class="csh"
    data-testid="compare-shell"
    :data-mode="mode"
    :data-tor-mount="mountN"
  >
    <div
      ref="bodyEl"
      class="csh-body"
      data-testid="cmp-shell-body"
    >
      <aside
        class="csh-rail"
        :aria-label="railLabel"
      >
        <slot name="rail" />
      </aside>
      <TorSplitDivider
        :label="`Resize the ${railLabel.toLowerCase()}`"
        :min="ariaSplitMin"
        :max="ariaSplitMax"
        :now="splitPct"
        testid="cmp-shell-split"
        @resize="onSplitResize"
        @key="(d: 1 | -1) => setSplit(split + d * 0.02)"
        @bound="(w: 'min' | 'max') => setSplit(w === 'min' ? splitBounds().min : splitBounds().max)"
        @dragend="persistSplit"
        @reset="setSplit(DEFAULT_SPLIT)"
      />
      <section
        class="csh-right"
        :aria-label="viewMode === 'dual' ? 'Side by side test details' : 'Pair diff'"
      >
        <slot name="pair" />
      </section>
    </div>
  </div>
</template>

<style scoped>
/* the shell fills the page under the host's head (the page is the
   uncapped frame's flex column) */
.csh {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.csh-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: v-bind(listCol) var(--tor-split-track) minmax(280px, 1fr);
  min-width: 0;
}
.csh-rail {
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-raised);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
.csh-right {
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-primary);
  display: flex;
  flex-direction: column;
}

/* M8's crossfade: opacity only, 120ms, reduced-motion respected —
 * the dashboards precedent (the host keys the body by mode) */
.csh-body :deep(.csh-fade-enter-active),
.csh-body :deep(.csh-fade-leave-active) {
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.csh-body :deep(.csh-fade-enter-from),
.csh-body :deep(.csh-fade-leave-to) {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .csh-body :deep(.csh-fade-enter-active),
  .csh-body :deep(.csh-fade-leave-active) {
    transition: none;
  }
}

/* ── THE STACKED TIER (≤1023 — fable Block 0 R6, §2.4 compare row:
 *    narrow = stack): the rail|pair grid cannot fit (its minimum
 *    240+280 tracks exceed the tier), so the body STACKS — the rail
 *    (the change list / occurrences / variants) takes the upper
 *    share and scrolls itself, the pair area takes the rest. The
 *    resizable split drops (§2.4 reduces: drag-resize). DualReport
 *    owns the pair area's own stacking (base over target). The two
 *    literal lines are the law's (§2.1: 640/1023 only) ── */
@media (max-width: 1023px) {
  .csh-body {
    display: flex;
    flex-direction: column;
  }
  .csh-body :deep(.tor-split) {
    display: none; /* the stack has no pane pair to resize */
  }
  .csh-rail {
    flex: 1 1 40%;
    min-height: 120px;
    border-bottom: 1px solid var(--color-border-subtle);
  }
  .csh-right {
    flex: 1 1 60%;
    min-height: 0;
  }
}
</style>
