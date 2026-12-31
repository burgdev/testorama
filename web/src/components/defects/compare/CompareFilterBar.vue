<script setup lang="ts">
/**
 * CompareFilterBar (openspec add-defect-view-refactoring, redesign
 * B1/D4): the ONE shared compare-header row — the filter field (`/`
 * focuses it; filters on case name + run title or short id — the
 * predicate itself lives in the HOST view, this bar owns the input)
 * and the toggle chips with counts, each an Allure Counter island
 * (filled badge + bold numeral, status-tinted via Counter's own
 * `status` prop — parity's reuse-over-reinvention).
 *
 * Two hosts, deliberately one presentation (B2: "run compare reuses
 * the shared filter and chip header now"):
 *
 *   defect compare  MULTI-toggle chips (statuses OR together, AND with
 *                   Only matches; zero counts disable) — the host owns
 *                   the semantics, passes `pressed` per chip
 *   run compare     SINGLE-select strip (Changed / class / All) — same
 *                   bar, same chips, the host keeps `cmp-delta-*`
 *                   testids and one-pressed-at-a-time state
 *
 * The bar is presentation + the `/` law only; counts are ALWAYS the
 * host's whole-set numbers (never recomputed here). A chip whose number
 * the host has not read states none (openspec fix-loading-states, R1).
 */
import { onBeforeUnmount, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import TorFilter from '@/components/filter/TorFilter.vue'
import { installKeyRegistry, registerKey } from '@/components/ui/keys'
import type { FilterChip } from './compareFilterBar.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./compareFilterBar.types, where every language tool resolves it */
export type { FilterChip } from './compareFilterBar.types'

defineProps<{
  chips: FilterChip[]
  /** v-model:filter — the filter text ('' = off) */
  filter?: string
  filterPlaceholder?: string
  /** the input's accessible label (each host names its own dimension) */
  filterLabel?: string
  /** the chip row's group label */
  ariaLabel?: string
}>()

const emit = defineEmits<{
  'update:filter': [value: string]
  chip: [key: string]
}>()

const torfEl = ref<InstanceType<typeof TorFilter> | null>(null)

// S4 (L15: one key owner): `/` focuses the filter from anywhere on
// the page (the report reader's law) — a SURFACE binding in the one
// key registry (ui/keys.ts); the registry owns field suppression
// (typing a `/` in the box itself never steals it) and the yield
// under a modal layer; the compare routes still run the interim
// global gate until S6, so this binding is the one that answers there
installKeyRegistry()
const unregisterFilterKey = registerKey({
  id: 'defects:compare-filter',
  key: '/',
  scope: 'surface',
  label: 'focus the compare filter',
  run: () => torfEl.value?.focus(),
})
onBeforeUnmount(() => unregisterFilterKey())

/** the words of a chip without its number */
const said = (c: FilterChip) => (c.unread ? c.label : `${c.label}, loading`)

function chipTitle(c: FilterChip): string {
  if (c.count === undefined) return said(c)
  if (c.title) return c.title
  return `${c.pressed ? 'Hide' : 'Show'} ${c.label.toLowerCase()} (${c.count} of the whole set)`
}
</script>

<template>
  <div
    class="cfb"
    data-testid="compare-filter-bar"
  >
    <label class="cfb-field">
      <span class="cfb-slash tor-mono">/</span>
      <!-- THE one filter component, text mode (fix-filter-unification:
           the ad-hoc input retires into TorFilter; the toggle chips stay
           Allure Counter islands — parity reused, not reinvented) -->
      <TorFilter
        ref="torfEl"
        class="cfb-torf"
        mode="text"
        :filter="filter ?? ''"
        :placeholder="filterPlaceholder ?? 'Filter…'"
        :label="filterLabel ?? 'Filter'"
        :testid="'compare-filter'"
        @update:filter="(v: string) => emit('update:filter', v)"
      />
    </label>
    <div
      class="cfb-chips"
      role="group"
      :aria-label="ariaLabel ?? 'Filter the list'"
    >
      <button
        v-for="c in chips"
        :key="c.key"
        type="button"
        class="cfb-chip tor-hit"
        :class="c.toneClass ? `tone-${c.toneClass}` : ''"
        :aria-pressed="c.pressed"
        :disabled="c.count === undefined || (c.disabled && !c.pressed)"
        :aria-label="c.count === undefined ? said(c) : undefined"
        :data-testid="c.testid ?? `cfb-chip-${c.key}`"
        :title="chipTitle(c)"
        @click="emit('chip', c.key)"
      >
        <span class="cfb-chip-label">{{ c.label }}</span>
        <PreactIsland
          v-if="c.count !== undefined"
          class="cfb-count"
          :comp="Counter"
          :island-props="{ count: c.count, size: 's', ...(c.tone ? { status: c.tone } : {}) }"
        />
        <span
          v-else
          class="cfb-wait"
          :class="{ 'tor-shimmer': !c.unread }"
          aria-hidden="true"
        />
      </button>
    </div>
  </div>
</template>

<style scoped>
.cfb {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
  min-width: 0;
}
/* the filter field: quiet, control-height, the `/` hint bound to it */
.cfb-field {
  position: relative;
  display: inline-flex;
  align-items: center;
  min-width: 180px;
  flex: 0 1 240px;
}
.cfb-slash {
  position: absolute;
  /* over the field: its raised ground is opaque and would cover the hint */
  z-index: 1;
  right: 24px;
  pointer-events: none;
  padding: 0 4px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  line-height: 14px;
}
/* the TorFilter text shell fills the field slot (the `/` hint overlays
 * it, right-offset 24px clears the clear button TorFilter renders) */
.cfb-torf {
  width: 100%;
  max-width: none;
  min-width: 0;
  flex: 0 1 240px;
}
.cfb-chips {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  min-width: 0;
}
.cfb-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 6px 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
}
.cfb-chip:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cfb-chip:disabled {
  opacity: 0.45;
  cursor: default;
}
.cfb-chip[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-primary);
  font-weight: 600;
}
.cfb-chip-label {
  white-space: nowrap;
}
.cfb-count {
  display: inline-flex;
  font-weight: 600;
}
/* the short block where a waiting chip's number comes (the status pill's) */
.cfb-wait {
  display: inline-block;
  width: 2ch;
  height: 8px;
  border-radius: var(--tor-radius-control);
}
/* the diff tone: a DATA mark, never a status hue — Counter has no
 * amber status, so the wrapper carries the token and the neutral
 * numeral inherits it */
.cfb-chip.tone-diff .cfb-count {
  color: var(--tor-diff-text);
}
/* fix-touch-floors, lot 2 (G): the chips wrap, so their lines part by
 * what two bands need, and the field stands off them */
@media (pointer: coarse) {
  .cfb {
    row-gap: var(--tor-space-4);
  }
  .cfb-chips {
    row-gap: var(--tor-space-5);
  }
}
/* fix-touch-floors-rest, lot 5: from 1024 up the chips stand on one line
 * over the pane's pager (1180, and 1024 with the rail collapsed), and the
 * pager's band took the lowest 3 px of the last chip's: 4 px more under the
 * chips, and 4 over them, so a line they share with the field keeps both
 * centred. The bar's own padding is the host's (the compare views set it) */
@media (pointer: coarse) and (min-width: 1024px) {
  .cfb-chips {
    padding-block: 4px;
  }
}
</style>
