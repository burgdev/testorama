<script setup lang="ts">
/**
 * CompareShell (openspec fix-compare-unified, opus M1+M8+S3+S4): the
 * ONE compare layout the three modes render into —
 *
 *   row 1   `← back to origin` · h1 · ModeSwitch (M8) · spacer ·
 *           BaseTrigger slot (the pinned base, S3) · Swap ·
 *           Diff | Side by side (the cv-mode anatomy)
 *   row 2   the filter row (slot: CompareFilterBar + the mode's
 *           facets + matrix's Group by, S1/S2)
 *   body    the resizable split — left the mode's RAIL (slot), right
 *           PairHeader over PairDiffPane / DualReport (slot)
 *
 * The grammar that unifies (M1): Base is PINNED (row 1), Target is
 * the rail selection. Swap trades them everywhere. Keyboard (S4):
 * j/k and ↑/↓ step the rail, b sets the base on the focused row,
 * d/s switch Diff/Side by side, `/` the filter (CompareFilterBar's
 * own law). The shell owns the split ratio (the bounds law: 240 min /
 * 560 cap rail, 280 min right) — the same model the run-compare page
 * carries, its own storage key.
 *
 * Presentation + shared chrome only: fetching, filtering truth and
 * per-mode rails live in the host view (CompareModeView).
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import { registerKey } from '@/components/ui/keys'
import { useZen } from '@/composables/useZen'
import TorIcon from '@/components/ui/TorIcon.vue'
import ModeSwitch from './ModeSwitch.vue'
import type { CompareModeKey, ModeSegment } from './compareModes'

const props = withDefaults(
  defineProps<{
    /** the page's h1 (the mode's noun, e.g. "Compare · history") */
    title: string
    backTo: RouteLocationRaw
    backLabel: string
    segments: ModeSegment[]
    mode: CompareModeKey
    /** Diff | Side by side (v-model) */
    viewMode: 'diff' | 'dual'
    canSwap: boolean
    /** the rail's aria label */
    railLabel: string
    /** localStorage key for the split ratio (per surface) */
    splitKey?: string
  }>(),
  { splitKey: 'tor.compare-mode-split' },
)

const emit = defineEmits<{
  'update:viewMode': [m: 'diff' | 'dual']
  'select-mode': [m: CompareModeKey]
  swap: []
  /** rail selection moved by keyboard (S4) */
  'rail-step': [dir: -1 | 1]
  /** b on the focused rail row (S4) */
  'rail-set-base': []
}>()

// --- row 1: view mode toggle (the cv-mode anatomy, reused verbatim) ---------------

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

/** ZEN (S6, §7.6): the compare surfaces are ZEN_ROUTES — the toolbar
 *  writer (f/Esc/the exit pill ride the shell + the registry).
 *  `zenOn` is a TOP-LEVEL ref binding — the template unwraps it;
 *  `zen.active` nested inside the plain composable object would
 *  never unwrap (the fix round's vue-tsc catch: the toggle's
 *  on-state was a truthy ref object, always "on") */
const zen = useZen()
const zenOn = zen.active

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
    <header class="csh-head">
      <div class="csh-row1">
        <router-link
          class="csh-back"
          :to="backTo"
          :title="backLabel"
          data-testid="cmp-back"
        >
          <PreactIsland
            class="csh-back-icon"
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineArrowsArrowLeft, size: 'xs' }"
          />
          <span>{{ backLabel }}</span>
        </router-link>
        <h1 class="csh-title">
          {{ title }}
        </h1>
        <ModeSwitch
          :segments="segments"
          :active="mode"
          @select="(m) => emit('select-mode', m)"
        />
        <!-- the mode's own toolbar extras (history's "Compare whole
             runs" link — M2: the run-scope tool stays reachable) -->
        <slot name="extra" />
        <span class="csh-spacer" />
        <button
          v-if="zen.capable"
          type="button"
          class="csh-zen"
          data-testid="compare-zen"
          :class="{ on: zenOn }"
          :title="zenOn ? 'Exit zen (F)' : 'Zen: hide app chrome (F)'"
          :aria-label="zenOn ? 'Exit zen' : 'Zen'"
          :aria-pressed="zenOn"
          @click="zen.toggle()"
        >
          <TorIcon
            name="maximize"
            :size="13"
          />
        </button>
        <slot name="base" />
        <button
          type="button"
          class="csh-swap"
          title="Swap base and target"
          aria-label="Swap base and target"
          :disabled="!canSwap"
          data-testid="cmp-swap"
          @click="emit('swap')"
        >
          <PreactIsland
            class="csh-swap-icon"
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineArrowsSwitchVertical1, size: 's' }"
          />
        </button>
        <div
          class="csh-viewmode"
          role="group"
          aria-label="Compare presentation"
          data-testid="cmp-viewmode"
        >
          <button
            type="button"
            class="csh-viewmode-btn tor-ring-inset"
            :class="{ on: viewMode === 'diff' }"
            :aria-pressed="viewMode === 'diff'"
            title="The pair's content diff (d)"
            data-testid="cmp-viewmode-diff"
            @click="setViewMode('diff')"
          >
            Diff
          </button>
          <button
            type="button"
            class="csh-viewmode-btn tor-ring-inset"
            :class="{ on: viewMode === 'dual' }"
            :aria-pressed="viewMode === 'dual'"
            title="Both sides' test details, side by side (s)"
            data-testid="cmp-viewmode-dual"
            @click="setViewMode('dual')"
          >
            Side by side
          </button>
        </div>
      </div>
      <div
        v-if="$slots.filters"
        class="csh-row2"
      >
        <slot name="filters" />
      </div>
    </header>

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
.csh {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  min-width: 0;
  background: var(--color-bg-canvas);
}
.csh-head {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-4) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.csh-row1 {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
  flex-wrap: wrap;
}
.csh-back {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
}
.csh-back:hover {
  text-decoration: underline;
}
.csh-back-icon {
  display: inline-flex;
}
.csh-title {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  white-space: nowrap;
}
.csh-spacer {
  flex: 1;
}
.csh-zen {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.csh-zen:hover,
.csh-zen.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.csh-swap {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.csh-swap:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.csh-swap:disabled {
  opacity: 0.4;
  cursor: default;
}
.csh-swap-icon {
  transform: rotate(90deg);
  display: inline-flex;
}
.csh-viewmode {
  flex: none;
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-control-bg);
}
.csh-viewmode-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 10px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
  white-space: nowrap;
}
.csh-viewmode-btn + .csh-viewmode-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.csh-viewmode-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.csh-viewmode-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
.csh-row2 {
  min-width: 0;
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
 *    resizable split drops (§2.4 reduces: drag-resize); the mode
 *    switchers stay in the wrapped head row, reachable. DualReport
 *    owns the pair area's own stacking (base over target). The two
 *    literal lines are the law's (§2.1: 640/1023 only) ── */
@media (max-width: 1023px) {
  .csh-head {
    padding: var(--tor-space-2) var(--tor-space-3);
  }
  .csh-row1 {
    gap: var(--tor-space-2);
  }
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
/* the compact gutter tightens one more step (§2.4 shell row's 12px
 * gutter law; the head rows still wrap — every switcher reachable) */
@media (max-width: 640px) {
  .csh-head {
    padding: var(--tor-space-2) var(--tor-space-2);
  }
  .csh-title {
    white-space: normal;
    overflow-wrap: anywhere;
  }
}</style>
