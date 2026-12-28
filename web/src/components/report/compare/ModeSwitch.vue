<script setup lang="ts" generic="K extends string = CompareModeKey">
/**
 * ModeSwitch (openspec fix-compare-unified, opus M8): the segmented
 * control History · Matrix · Defect in the shell's head — the mode as
 * tabs (add-ui-page-anatomy task 4.D: design 5's "the mode is a tab") —
 * built from the run-compare page's cv-mode anatomy (32 high, radius
 * 6, active = --color-nav-item-bg-active + -text-active, weight 600).
 * Each segment carries its count Counter; UNAVAILABLE modes stay
 * visible, disabled, with their reason as the tooltip (hiding them
 * would make the modes undiscoverable, and the layout must not jump).
 * The direct compare view (CompareResultsView) mounts it with ONE
 * segment, "Results", pressed: the fourth mode, the one the shell
 * cannot host (no run context), named in the same grammar.
 *
 * No auto-switching lives here: the user's click is the only writer.
 */
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import type { CompareModeKey, ModeSegment } from './compareModes'

defineProps<{
  segments: ModeSegment<K>[]
  active: K
}>()

const emit = defineEmits<{ select: [mode: K] }>()
</script>

<template>
  <nav
    class="msw"
    role="group"
    aria-label="Compare mode"
    data-testid="cmp-mode-switch"
  >
    <button
      v-for="s in segments"
      :key="s.key"
      type="button"
      class="msw-btn tor-ring-inset tor-hit"
      :class="{ on: s.key === active }"
      :disabled="s.disabled"
      :aria-pressed="s.key === active"
      :title="s.disabled ? s.reason : `Switch to ${s.label} compare`"
      :data-testid="`cmp-mode-${s.key}`"
      @click="emit('select', s.key)"
    >
      <span class="msw-label">{{ s.label }}</span>
      <PreactIsland
        v-if="s.count !== undefined && s.count > 0"
        class="msw-count"
        :comp="Counter"
        :island-props="{ count: s.count, size: 's' }"
      />
    </button>
  </nav>
</template>

<style scoped>
.msw {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-control-bg);
}
.msw-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 28px;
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
.msw-btn + .msw-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.msw-btn:hover:not(:disabled):not(.on) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.msw-btn.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 600;
}
/* unavailable modes stay VISIBLE (M8): muted, not clickable, the
 * reason rides the title — the muted-no-opacity law never applies to
 * disabled controls (dead-vs law: disabled IS the honest state) */
.msw-btn:disabled {
  cursor: default;
  color: var(--color-text-muted);
}
.msw-count {
  font-size: var(--tor-text-2xs);
}
/* fix-touch-floors, lot 2 */
@media (pointer: coarse) {
  /* the segmented switch: its clip box cut the bands, so it lets them
   * through and the end segments carry the corners it rounded */
  .msw {
    overflow: visible;
  }
  .msw-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .msw-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}
</style>
