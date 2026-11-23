<script setup lang="ts">
/**
 * PaneTabStrip (fix-case-view-parity, the opus UX review P1-6): the
 * report's detail tab strip — Allure's own icon + sentence-case label
 * + Counter badge per tab, WAI-ARIA tabs with ←/→ roaming (selection
 * follows focus, Home/End jump), the touch-scroll law with edge
 * fades — extracted from TestRunReportView so the run report, the
 * case detail (and every future split surface) wear the SAME strip.
 * The LAW lives here once: the strip never re-invents per view.
 */
import { nextTick, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter, SvgIcon } from '@allurereport/web-components/core'
import { useScrollFades } from '@/composables/useScrollFades'
import TorIcon from '@/components/ui/TorIcon.vue'

/** one tab: the icon (an allureIcons id, or `torIcon` for a concept
 *  the allure set lacks — the house registry's Lucide fallback side,
 *  e.g. the message glyph), the sentence-case label, the optional
 *  count (0/undefined → no badge) */
export interface PaneTabDef {
  key: string
  label: string
  icon?: string
  torIcon?: string
  count?: number
}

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
}>()

const emit = defineEmits<{ (e: 'update:modelValue', key: string): void }>()

const stripEl = ref<HTMLElement | null>(null)
const fade = useScrollFades(stripEl)

function pick(key: string) {
  if (key !== props.modelValue) emit('update:modelValue', key)
}

/** WAI-ARIA tab keys: ←/→ roam, Home/End jump — selection follows
 *  focus (automatic activation); the focused tab regains focus */
function onKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  e.preventDefault()
  const idx = props.tabs.findIndex((t) => t.key === props.modelValue)
  const move = (n: number) => (n + props.tabs.length) % props.tabs.length
  const next =
    e.key === 'ArrowLeft'
      ? move(idx - 1)
      : e.key === 'ArrowRight'
        ? move(idx + 1)
        : e.key === 'Home'
          ? 0
          : props.tabs.length - 1
  if (next === idx) return
  const key = props.tabs[next]!.key
  pick(key)
  // focus the TARGET key, not modelValue: a derived tab (router query)
  // follows asynchronously, so a read at nextTick could name the OLD tab
  void nextTick(() =>
    stripEl.value?.querySelector<HTMLButtonElement>(`#${props.idPrefix}-${key}`)?.focus(),
  )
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
      :id="`${idPrefix}-${t.key}`"
      :key="t.key"
      type="button"
      class="rp-pane-tab tor-ring-inset"
      role="tab"
      :aria-selected="t.key === modelValue"
      :tabindex="t.key === modelValue ? 0 : -1"
      :data-testid="`${idPrefix}-${t.key}`"
      @click="pick(t.key)"
    >
      <PreactIsland
        v-if="t.icon"
        class="rp-pane-tab-icon"
        :comp="SvgIcon"
        :island-props="{ id: t.icon, size: 'xs' }"
      />
      <TorIcon
        v-else-if="t.torIcon"
        class="rp-pane-tab-icon"
        :name="t.torIcon"
        :size="13"
      />
      <span class="rp-pane-tab-label">{{ t.label }}</span>
      <PreactIsland
        v-if="(t.count ?? 0) > 0"
        :comp="Counter"
        :island-props="{ count: t.count ?? 0, size: 's' }"
      />
    </button>
  </div>
</template>

<style scoped>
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
.rp-pane-tab-label {
  min-width: 0;
}
/* the compact tier's tighter tap rhythm (the report's ≤640 block,
 * carried with the component so every surface gets it) */
@media (max-width: 640px) {
  .rp-pane-tab {
    padding: 6px 6px;
  }
}
</style>
