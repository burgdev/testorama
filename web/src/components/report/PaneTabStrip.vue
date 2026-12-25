<script setup lang="ts">
/**
 * PaneTabStrip (fix-case-view-parity, the opus UX review P1-6): the
 * report's detail tab strip — Allure's own icon + sentence-case label
 * + Counter badge per tab, WAI-ARIA tabs with ←/→ roaming (selection
 * follows focus, Home/End jump), the touch-scroll law with edge
 * fades — extracted from TestRunReportView so the run report, the
 * case detail (and every future split surface) wear the SAME strip.
 * The LAW lives here once: the strip never re-invents per view.
 *
 * improve-test-view-results-first R12 (the test detail mounts it too):
 * a disabled tab the keys skip, its reason in the title; ids per
 * instance (two details stand on the compare page); each tab names its
 * panel; the open tab is scrolled into the strip's visible part.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import { useScrollFades } from '@/composables/useScrollFades'
import TorIcon from '@/components/ui/TorIcon.vue'
import { DEFECT_STATE_GLYPH } from '@/lib/glyphs'
import type { PaneTabDef } from './paneTabStrip.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./paneTabStrip.types, where every language tool resolves it */
export type { PaneTabDef } from './paneTabStrip.types'

const props = defineProps<{
  tabs: PaneTabDef[]
  /** the active tab's key (v-model) */
  modelValue: string
  /** the tablist's accessible name (rendered as aria-label — the
   *  aria-* prefix can never BE a prop name, Vue keeps those as
   *  attributes) */
  label: string
  /** id/testid prefix: `<prefix>-<key>` names both (the report keeps
   *  its pinned pane-tab-* ids, the case detail its case-tab-*) */
  idPrefix: string
  /** the instance's own id part, for a page that mounts two strips:
   *  it prefixes the element ids and leaves the test ids alone */
  uid?: string
  /** the panels' id prefix: with it every tab names its panel as
   *  `[<uid>-]<panelPrefix>-<key>` (aria-controls) */
  panelPrefix?: string
}>()

const emit = defineEmits<{ (e: 'update:modelValue', key: string): void }>()

const stripEl = ref<HTMLElement | null>(null)
const fade = useScrollFades(stripEl)

const scoped = (name: string) => (props.uid ? `${props.uid}-${name}` : name)
const tabId = (key: string) => scoped(`${props.idPrefix}-${key}`)
const panelId = (key: string) =>
  props.panelPrefix ? scoped(`${props.panelPrefix}-${key}`) : undefined
const tabEl = (key: string) =>
  stripEl.value?.querySelector<HTMLButtonElement>(`[data-testid="${props.idPrefix}-${key}"]`)

/** the fade mask's width: the open tab stands clear of it */
const FADE_PX = 24

/** bring the open tab inside the visible part of a strip wider than
 *  its pane. The strip alone moves: scrollIntoView would move every
 *  scrolling ancestor too, and a tab switch never moves the page */
function reveal() {
  const strip = stripEl.value
  const tab = tabEl(props.modelValue)
  if (!strip || !tab || strip.scrollWidth <= strip.clientWidth) return
  const box = strip.getBoundingClientRect()
  const at = tab.getBoundingClientRect()
  const past = at.left < box.left + FADE_PX
    ? at.left - box.left - FADE_PX
    : Math.max(0, at.right - box.right + FADE_PX)
  if (past !== 0) strip.scrollBy?.({ left: past, behavior: 'instant' })
}

// a count that lands widens its tab, so the sizes are watched too
let resizes: ResizeObserver | undefined
onMounted(() => {
  if (typeof ResizeObserver !== 'undefined' && stripEl.value) {
    resizes = new ResizeObserver(reveal)
    resizes.observe(stripEl.value)
    for (const child of stripEl.value.children) resizes.observe(child)
  }
  reveal()
})
onBeforeUnmount(() => resizes?.disconnect())
const shape = computed(() => props.tabs.map((t) => t.key).join(' '))
watch([() => props.modelValue, shape], reveal, { flush: 'post' })

function pick(key: string) {
  if (key !== props.modelValue) emit('update:modelValue', key)
}

/** the lane chips' glyphs (the nav grammar: the chips ARE part of
 *  the tab's accessible name — WCAG 2.5.3's visible-text rule,
 *  audit S-C8: an aria-label sentence can never contain the
 *  unspaced visible concatenation "Defects2", so the label died and
 *  the visible text names the tab; the numbers ride IN the name) */
const LANE_GLYPH = {
  defects: DEFECT_STATE_GLYPH.known.icon,
  suggestions: DEFECT_STATE_GLYPH.queue.icon,
} as const

/** the next enabled tab from `from` in direction `dir`, wrapping */
function enabledFrom(from: number, dir: 1 | -1): number {
  const n = props.tabs.length
  for (let step = 1; step <= n; step++) {
    const i = (((from + dir * step) % n) + n) % n
    if (!props.tabs[i]!.disabled) return i
  }
  return from
}

/** WAI-ARIA tab keys: ←/→ roam, Home/End jump — selection follows
 *  focus (automatic activation); the focused tab regains focus; a
 *  disabled tab is skipped */
function onKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  e.preventDefault()
  const idx = props.tabs.findIndex((t) => t.key === props.modelValue)
  const next =
    e.key === 'ArrowLeft'
      ? enabledFrom(idx, -1)
      : e.key === 'ArrowRight'
        ? enabledFrom(idx, 1)
        : e.key === 'Home'
          ? enabledFrom(-1, 1)
          : enabledFrom(props.tabs.length, -1)
  if (next === idx) return
  const key = props.tabs[next]!.key
  pick(key)
  // focus the TARGET key, not modelValue: a derived tab (router query)
  // follows asynchronously, so a read at nextTick could name the OLD tab
  void nextTick(() => tabEl(key)?.focus())
}
</script>

<template>
  <div
    ref="stripEl"
    class="rp-pane-tabs"
    role="tablist"
    :aria-label="props.label"
    :data-scroll="fade"
    @keydown="onKeydown"
  >
    <button
      v-for="t in tabs"
      :id="tabId(t.key)"
      :key="t.key"
      type="button"
      class="rp-pane-tab tor-ring-inset"
      role="tab"
      :aria-selected="t.key === modelValue"
      :tabindex="t.key === modelValue ? 0 : -1"
      :aria-controls="panelId(t.key)"
      :disabled="t.disabled || undefined"
      :aria-disabled="t.disabled || undefined"
      :data-empty="t.disabled || undefined"
      :title="t.title"
      :data-testid="`${idPrefix}-${t.key}`"
      @click="pick(t.key)"
    >
      <TorIcon
        v-if="t.icon"
        class="rp-pane-tab-icon"
        :name="t.icon"
        :size="12"
      />
      <span class="rp-pane-tab-label">{{ t.label }}</span>
      <!-- THE TWO-NUMBER BADGE (fix-mobile-parity-2): the nav-badge
           grammar on a tab — two tone-coded stadiums (defects = the
           failed pair, suggestions = the unknown pair) with their lane
           glyphs, FULL figures (the strip's own Counter law shows full
           counts — the rail's 99+ cap is a 56px-rail crowding answer,
           never this surface's), hidden when the lane is empty. The
           chips are PART of the accessible name (audit S-C8,
           fix-audit-cluster-1: WCAG 2.5.3's visible-text rule — the
           old aria-label sentence could never contain the unspaced
           visible concatenation, so the label died and the visible
           text names the tab; the numbers ride IN the name, the
           glyphs' titles carry the words) -->
      <span
        v-if="t.lanes && (t.lanes.defects > 0 || t.lanes.suggestions > 0)"
        class="rp-tab-lanes"
        :data-testid="`${idPrefix}-${t.key}-lanes`"
      >
        <span
          v-if="t.lanes.defects > 0"
          class="rp-tab-lane defects"
          :title="`${t.lanes.defects.toLocaleString()} defect${t.lanes.defects === 1 ? '' : 's'} attached to this run`"
        >
          <TorIcon
            class="rp-tab-lane-glyph"
            :name="LANE_GLYPH.defects"
            :size="12"
          />{{ t.lanes.defects.toLocaleString() }}<span class="rp-sr">{{ t.lanes.defects === 1 ? 'defect' : 'defects' }}</span>
        </span>
        <span
          v-if="t.lanes.suggestions > 0"
          class="rp-tab-lane suggestions"
          :title="`${t.lanes.suggestions.toLocaleString()} open suggestion${t.lanes.suggestions === 1 ? '' : 's'} in this run's triage queue`"
        >
          <TorIcon
            class="rp-tab-lane-glyph"
            :name="LANE_GLYPH.suggestions"
            :size="12"
          />{{ t.lanes.suggestions.toLocaleString() }}<span class="rp-sr">open {{ t.lanes.suggestions === 1 ? 'suggestion' : 'suggestions' }}</span>
        </span>
      </span>
      <PreactIsland
        v-else-if="(t.count ?? 0) > 0"
        :comp="Counter"
        :island-props="{ count: t.count ?? 0, size: 's' }"
      />
    </button>
  </div>
</template>

<style scoped>
/* the accessible name carries the words (the cluster review's
 * blocking fix): sr-only spans inside each chip — the visible text
 * stays the bare number, the name reads "2 defects 345 open
 * suggestions", never the unspaced "2 345" */
.rp-sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  clip-path: inset(50%);
  white-space: nowrap;
}
/* the report's own tab strip family, moved VERBATIM (the report specs
 * pin these classes; the report view now renders THIS component) */
.rp-pane-tabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-default);
  overflow-x: auto;
  scrollbar-width: none;
  flex: none;
  padding: 0 var(--tor-space-2);
  background: var(--color-bg-raised);
}
.rp-pane-tabs::-webkit-scrollbar {
  display: none;
}
/* the overflow affordance: the strip scrolls with the bar hidden and
 * the fade masks mark the edge(s) that hold more tabs; smooth scroll
 * is motion-safe only */
.rp-pane-tabs[data-scroll='start'] {
  /* the EDGE LAW (fix-report-overview): 'start' = more tabs to the
   * RIGHT, so the RIGHT edge dissolves — the old pair faded the edge
   * that held nothing */
  mask-image: linear-gradient(to left, transparent 0, #fff 24px);
}
.rp-pane-tabs[data-scroll='end'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 24px);
}
.rp-pane-tabs[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 24px),
    linear-gradient(to left, transparent 0, #fff 24px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
@media (prefers-reduced-motion: no-preference) {
  .rp-pane-tabs {
    scroll-behavior: smooth;
  }
}
.rp-pane-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 7px 8px;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  white-space: nowrap;
  margin-bottom: -1px;
}
.rp-pane-tab:hover {
  color: var(--color-text-primary);
}
.rp-pane-tab[aria-selected='true'] {
  color: var(--color-intent-primary-text);
  border-bottom-color: var(--color-intent-primary-bg);
}
/* a tab without content: dimmed, no pointer */
.rp-pane-tab:disabled {
  color: var(--color-text-muted);
  opacity: 0.55;
  cursor: default;
  border-bottom-color: transparent;
}
/* the tab icon: quiet, never the selected accent (the label carries
 * state — the detail-strip law) */
.rp-pane-tab-icon :deep(.preact-island),
.rp-pane-tab-icon :deep(svg),
.rp-pane-tab-icon {
  display: inline-flex;
  color: var(--color-text-secondary);
}
.rp-pane-tab[aria-selected='true'] .rp-pane-tab-icon {
  color: var(--color-text-secondary); /* the icon stays quiet when selected */
}
.rp-pane-tab:disabled .rp-pane-tab-icon {
  color: var(--color-text-muted);
}
.rp-pane-tab-label {
  min-width: 0;
}
/* ── THE TWO-NUMBER BADGE (fix-mobile-parity-2) ────────────────────
 * NavBadge's defect-lane grammar on a pane tab: a stadium per lane
 * (pill radius, the lane glyph at 12px + the count), the tinted
 * status pairs NavBadge wears (defects = failed, suggestions =
 * unknown — tone keeps the two figures apart and the glyphs differ
 * too, never hue alone). The 4px gap mirrors the rail's two-stadium
 * cluster. */
.rp-tab-lanes {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
}
.rp-tab-lane {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  min-height: 18px;
  padding: 0 6px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}
.rp-tab-lane.defects {
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.rp-tab-lane.suggestions {
  background: var(--color-status-unknown-bg-subtle);
  color: var(--color-status-unknown-text);
}
.rp-tab-lane-glyph {
  flex: none;
}
/* the 44px touch floor where a tap lands: the strip is a scroll
 * container, so it clips the 1px by which a tab overlaps the rule
 * below it — the tab stands 1px taller than the floor */
@media (pointer: coarse) {
  .rp-pane-tabs .rp-pane-tab {
    min-height: 45px;
  }
}
/* the compact tier's tighter tap rhythm (the report's ≤640 block,
 * carried with the component so every surface gets it) */
@media (max-width: 640px) {
  .rp-pane-tab {
    padding: 6px 6px;
  }
}
</style>
