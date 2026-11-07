<script setup lang="ts">
/**
 * MutesLane (openspec add-defect-view-refactoring §2.3, slice S1): the
 * Mutes tab, moved verbatim out of DefectsView — the mute list with
 * lift (optimistic, rolled back + toasted on failure) and the
 * defect-driven "policy" tag. The shell owns the data and the lift
 * action; every class, testid and aria attribute is the monolith's own.
 */
import { computed } from 'vue'
import { relTime } from '@/lib/format'
import type { Mute } from '@/api/types'

const props = defineProps<{
  mutes: Mute[]
  /** id of the in-flight action (disables its controls) */
  acting: string
}>()

const emit = defineEmits<{ lift: [m: Mute] }>()

const sortedMutes = computed(() => props.mutes)
</script>

<template>
  <!-- MUTES -->
  <div class="panel">
    <p
      v-if="!sortedMutes.length"
      class="lane-empty"
    >
      No active mutes: mutes appear when a defect is confirmed (policy
      mute) or created from a case.
    </p>
    <ul
      v-else
      class="rows"
      data-testid="mute-list"
    >
      <li
        v-for="m in sortedMutes"
        :key="m.id"
        class="row"
        :data-mute="m.id"
      >
        <div class="row-main">
          <span class="qname">{{ m.caseName || m.caseId.slice(0, 14) }}</span>
          <span class="row-sub">{{ m.reason }}<template v-if="m.until">
            · until {{ relTime(m.until) }}</template></span>
        </div>
        <span
          v-if="m.defectId"
          class="row-sub"
          :title="'defect-driven: lifts automatically when the defect is fixed/invalid'"
        >policy</span>
        <button
          class="btn"
          type="button"
          :disabled="acting === m.id"
          @click="emit('lift', m)"
        >
          Lift
        </button>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.panel {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
}
/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the detail pane's empty state */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.row:last-child {
  border-bottom: 0;
}
.row-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.row-sub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.qname {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
