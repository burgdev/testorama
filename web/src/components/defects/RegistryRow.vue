<script setup lang="ts">
/**
 * RegistryRow (openspec add-defect-view-refactoring §2.3, slice S2):
 * one registry row — select checkbox (x / Shift+X), title button
 * (Enter opens), override marker, count, cases, last found, updated,
 * and the state chip. The monolith's free state NSelect is GONE: it
 * could request disallowed transitions (the machine's 409); the
 * designed row is a chip, and transitions live in the detail's stepper
 * (only allowed moves render, §1.1) and the bulk bar.
 */
import { ref } from 'vue'
import { relTime } from '@/lib/format'
import type { SignatureDefect } from '@/components/defects/signature'

defineProps<{
  d: SignatureDefect
  /** the bulk-selection checkbox state */
  selected: boolean
  /** this defect's detail pane is open */
  current: boolean
  /** the registry keyboard cursor (j/k) sits on this row */
  cursor: boolean
  /** id of the in-flight action (disables its controls) */
  acting: string
}>()

const emit = defineEmits<{
  toggle: [d: SignatureDefect, on: boolean]
  open: [id: string]
  'set-cursor': [id: string]
}>()

const CLOSED_STATES = ['fixed', 'verified', 'invalid']

const openBtn = ref<HTMLButtonElement | null>(null)

/** j/k focus target: the row's open button */
defineExpose({
  focusOpen: () => openBtn.value?.focus(),
})
</script>

<template>
  <tr
    :class="{ on: current, cursor }"
    :data-defect="d.id"
  >
    <td>
      <input
        type="checkbox"
        class="checkbox"
        :checked="selected"
        :aria-label="`Select ${d.title}`"
        aria-keyshortcuts="x Shift+X"
        @change.stop="emit('toggle', d, ($event.target as HTMLInputElement).checked)"
      >
    </td>
    <td class="dtitle">
      <button
        ref="openBtn"
        class="dopen"
        type="button"
        aria-keyshortcuts="Enter"
        @click.stop="emit('open', d.id)"
        @focus="emit('set-cursor', d.id)"
      >
        <span class="dname">{{ d.title }}</span>
        <span class="dsub">{{ d.category }}<template v-if="d.matchSource === 'override'"> · <span
          class="ovr-mark"
          title="Human pattern override: overrides match first, computed fingerprints after"
        >pattern override</span></template></span>
      </button>
    </td>
    <td class="tor-nums num">
      {{ d.occurrences }}×
    </td>
    <td class="tor-nums num">
      {{ d.caseCount ?? '—' }}
    </td>
    <td class="tor-nums">
      {{ d.lastOccurrenceAt ? relTime(d.lastOccurrenceAt) : '—' }}
    </td>
    <td class="tor-nums">
      {{ relTime(d.updatedAt) }}
    </td>
    <td class="dstate">
      <span
        class="state-chip"
        :class="{ closed: CLOSED_STATES.includes(d.state) }"
        :data-state="d.state"
      >{{ d.state }}</span>
    </td>
  </tr>
</template>

<style scoped>
/* the row half of the registry table: scoped styles end at the
 * component boundary, so the cell rules the monolith had under .reg
 * travel with the row (the .reg ancestor still matches — only the
 * final selector carries the scope attribute) */
.reg td {
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  white-space: nowrap;
}
.reg .checkbox {
  accent-color: var(--color-intent-primary-bg);
}
.reg tbody tr.on td {
  background: var(--tor-row-selected);
}
/* the j/k cursor: a quiet focus-adjacent mark (never a selection) */
.reg tbody tr.cursor td {
  box-shadow: inset 0 0 0 1px var(--color-focus-ring);
}
.dopen {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1px;
  border: 0;
  background: none;
  padding: 0;
  max-width: 360px;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.dname {
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}
.dopen:hover .dname {
  color: var(--color-link-text);
}
.dsub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.num {
  text-align: right;
}
.dstate {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.state-chip {
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  border: 1px solid var(--color-border-default);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.state-chip.closed {
  color: var(--color-text-muted);
  border-color: var(--color-border-subtle);
}
.ovr-mark {
  color: var(--color-intent-primary-text);
}
</style>
