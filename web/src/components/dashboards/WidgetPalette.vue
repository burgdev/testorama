<script setup lang="ts">
/**
 * WidgetPalette (add-dashboard-refactoring §3.4, slice C): the "+ Add
 * widget" popover — a LIST of the registered widget types (type icon,
 * label, hint), never an identical card grid (the impeccable law).
 * Selecting a type emits `add`; the grid editor owns placement
 * (first-fit), selection, config-open, scroll-into-view, and the pulse.
 *
 * THE ENGINE IS TorPopover (law L38, fix-a11y-floors-and-popovers): the
 * palette is a `dialog` whose list is the inner listbox; the popover
 * keyboard contract (Escape returns to the trigger, Tab in from the
 * trigger and out past the last option, focus leaving closes) reaches it
 * through the primitive. The panel's surface is `.tor-pop`'s.
 */
import { ref } from 'vue'
import { WIDGET_TYPES } from '@/lib/dashboardCharts'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import type { WidgetType } from '@/api/types'

const emit = defineEmits<{ add: [type: WidgetType] }>()

const open = ref(false)

/** the type icon per widget family (Lucide, muted, 16px) */
const TYPE_ICON: Record<WidgetType, string> = {
  kpi: 'gauge',
  'verdict-trend': 'charts',
  'verdict-pie': 'pie',
  'counts-bar': 'rows',
  'metric-line': 'activity',
  'quality-stack': 'layers',
}

function pick(type: WidgetType) {
  open.value = false
  emit('add', type)
}
</script>

<template>
  <TorPopover
    v-model:open="open"
    kind="dialog"
    label="Add a widget"
    placement="bottom-start"
  >
    <template #trigger="{ props }">
      <button
        v-bind="props"
        class="pal-trigger tor-hit"
        type="button"
        data-testid="add-widget"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Add widget
      </button>
    </template>
    <!-- the LIST (impeccable: not a card grid) -->
    <ul
      class="palette-list"
      role="listbox"
      aria-label="Widget types"
      data-testid="widget-palette"
    >
      <li
        v-for="t in WIDGET_TYPES"
        :key="t.type"
      >
        <button
          class="pal-row tor-ring-inset"
          type="button"
          role="option"
          aria-selected="false"
          :data-testid="`palette-${t.type}`"
          @click="pick(t.type)"
        >
          <span class="pal-icon"><TorIcon
            :name="TYPE_ICON[t.type]"
            :size="16"
          /></span>
          <span class="pal-text">
            <span class="pal-label">{{ t.label }}</span>
            <span class="pal-hint">{{ t.hint }}</span>
          </span>
        </button>
      </li>
    </ul>
  </TorPopover>
</template>

<style scoped>
.pal-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 12px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.pal-trigger:hover,
.pal-trigger:focus-visible {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  border-style: solid;
}
.palette-list {
  margin: 0;
  padding: 4px;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 300px;
}
.pal-row {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 8px 10px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.pal-row:hover,
.pal-row:focus-visible {
  background: var(--color-control-bg-hover);
}
.pal-icon {
  display: inline-flex;
  flex: none;
  color: var(--color-text-muted);
}
.pal-row:hover .pal-icon,
.pal-row:focus-visible .pal-icon {
  color: var(--color-intent-primary-text);
}
.pal-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}
.pal-label {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
}
.pal-hint {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>

<style>
/* under a finger the palette opens clear of its trigger's band (openspec
   fix-touch-floors-rest, lot 4): the band reaches 7px past the 30px verb
   and the engine sets the panel 6px off. 8px, not 2: it replaces the
   engine's own margin. UNSCOPED: the panel portals to body */
@media (pointer: coarse) {
  .tor-pop:has(> .palette-list) {
    margin-block: var(--tor-space-2);
  }
}
</style>
