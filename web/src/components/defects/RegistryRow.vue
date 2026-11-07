<script setup lang="ts">
/**
 * RegistryRow (openspec add-defect-view-refactoring §2.3, slice S1):
 * one registry row, moved verbatim out of DefectsView — select
 * checkbox, title button (opens the detail), override marker, count,
 * cases, last found, updated, and the state chip + state select. Every
 * class, testid and aria attribute is the monolith's own; the shell
 * owns the actions (transition, selection, opening).
 */
import { NSelect } from 'naive-ui'
import { relTime } from '@/lib/format'
import type { SignatureDefect } from '@/components/defects/signature'

defineProps<{
  d: SignatureDefect
  /** the bulk-selection checkbox state */
  selected: boolean
  /** this defect's detail pane is open */
  current: boolean
  /** id of the in-flight action (disables its controls) */
  acting: string
}>()

const emit = defineEmits<{
  toggle: [d: SignatureDefect, on: boolean]
  open: [id: string]
  transition: [d: SignatureDefect, to: string]
}>()

const CLOSED_STATES = ['fixed', 'verified', 'invalid']

const DEFECT_STATES = ['new', 'known', 'fixed', 'verified', 'invalid'] as const
const stateOptions = DEFECT_STATES.map((s) => ({ label: s, value: s }))
</script>

<template>
  <tr
    :class="{ on: current }"
    :data-defect="d.id"
  >
    <td>
      <input
        type="checkbox"
        class="checkbox"
        :checked="selected"
        :aria-label="`Select ${d.title}`"
        @change.stop="emit('toggle', d, ($event.target as HTMLInputElement).checked)"
      >
    </td>
    <td class="dtitle">
      <button
        class="dopen"
        type="button"
        @click.stop="emit('open', d.id)"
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
      <NSelect
        :value="d.state"
        :options="stateOptions"
        size="small"
        :disabled="acting === d.id"
        style="width: 104px"
        :aria-label="`Defect state for ${d.title}`"
        @update:value="(to: string) => emit('transition', d, to)"
      />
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
