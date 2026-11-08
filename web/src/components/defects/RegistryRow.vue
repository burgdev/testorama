<script setup lang="ts">
/**
 * RegistryRow (openspec add-defect-view-refactoring §2.3 + R2/D1): one
 * registry defect in EITHER anatomy —
 *
 *   list  the split pane's two-line row (design A2): state chip +
 *         title (2-line clamp; the SELECTED row never clamps), the
 *         meta line in text-secondary (AA), the 60×14 occurrence
 *         sparkline at the right edge. Nothing can exceed the pane, so
 *         the old horizontal scroll is structurally gone.
 *   table the full-width sortable table's row (design A1): every
 *         column, Category and Age included.
 *
 * The monolith's free state NSelect stays GONE: it could request
 * disallowed transitions (the machine's 409); transitions live in the
 * detail's stepper (only allowed moves render, §1.1) and the bulk bar.
 */
import { computed, ref } from 'vue'
import DefectBars from '@/components/defects/overview/DefectBars.vue'
import { CLOSED_DEFECT_STATES, sparkBars, type DefectTimelines } from '@/components/defects/overview/defectOverview'
import { relTime } from '@/lib/format'
import type { SignatureDefect } from '@/components/defects/signature'

const props = defineProps<{
  d: SignatureDefect
  /** 'list' = the split pane's two-line row; 'table' = the full table row */
  mode: 'list' | 'table'
  /** the bulk-selection checkbox state */
  selected: boolean
  /** this defect's detail pane is open */
  current: boolean
  /** the registry keyboard cursor (j/k) sits on this row */
  cursor: boolean
  /** id of the in-flight action (disables its controls) */
  acting: string
  /** the batched timeline feed (S0) — absent ids render no sparkline */
  timelines: DefectTimelines
}>()

const emit = defineEmits<{
  toggle: [d: SignatureDefect, on: boolean]
  open: [id: string]
  'set-cursor': [id: string]
}>()

const closed = computed(() => CLOSED_DEFECT_STATES.includes(props.d.state))
const bars = computed(() => sparkBars(props.timelines[props.d.id]))
const sparkAria = computed(
  () => `${props.d.title}: occurrences across the last ${bars.value.length} runs`,
)
const lastSeen = computed(() =>
  props.d.lastOccurrenceAt
    ? `last seen ${relTime(props.d.lastOccurrenceAt)}`
    : `updated ${relTime(props.d.updatedAt)}`,
)

const openBtn = ref<HTMLButtonElement | null>(null)

/** j/k focus target: the row's open button (both anatomies carry one) */
defineExpose({
  focusOpen: () => openBtn.value?.focus(),
})
</script>

<template>
  <!-- TABLE anatomy: every column, sortable via the header (A1) -->
  <tr
    v-if="mode === 'table'"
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
      </button>
    </td>
    <td class="cat">
      {{ d.category }}
    </td>
    <td class="tor-nums">
      {{ relTime(d.createdAt).replace(' ago', '') }}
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
        :class="{ closed }"
        :data-state="d.state"
      >{{ d.state }}</span>
    </td>
  </tr>

  <!-- LIST anatomy: the split pane's two-line row (A2) -->
  <li
    v-else
    class="row"
    :class="{ on: current, cursor }"
    :data-defect="d.id"
  >
    <input
      type="checkbox"
      class="checkbox"
      :checked="selected"
      :aria-label="`Select ${d.title}`"
      aria-keyshortcuts="x Shift+X"
      @change.stop="emit('toggle', d, ($event.target as HTMLInputElement).checked)"
    >
    <button
      ref="openBtn"
      class="dopen"
      type="button"
      :title="d.title"
      aria-keyshortcuts="Enter"
      @click.stop="emit('open', d.id)"
      @focus="emit('set-cursor', d.id)"
    >
      <span class="l1">
        <span
          class="state-chip"
          :class="{ closed }"
          :data-state="d.state"
        >{{ d.state }}</span>
        <span
          class="dname"
          :class="{ clamp: !current }"
        >{{ d.title }}</span>
        <span
          v-if="d.matchSource === 'override'"
          class="ovr"
          title="Human pattern override: overrides match first, computed fingerprints after"
        >override</span>
      </span>
      <span class="l2 tor-nums">
        {{ d.occurrences }}×<template v-if="d.caseCount != null">
          · {{ d.caseCount }} case{{ d.caseCount === 1 ? '' : 's' }}
        </template>
        · {{ lastSeen }}
      </span>
    </button>
    <span
      v-if="bars.length"
      class="spark"
    >
      <DefectBars
        :points="bars.map((v) => ({ v }))"
        :aria="sparkAria"
      />
    </span>
  </li>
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
.reg .dopen {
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
.reg .dname {
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}
.reg .dopen:hover .dname {
  color: var(--color-link-text);
}
.reg .num {
  text-align: right;
}
.reg .cat {
  color: var(--color-text-secondary);
}
.reg .dstate {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}

/* the shared state chip (both anatomies use the same vocabulary) */
.state-chip {
  flex: none;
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

/* ── the LIST row (A2): ~52px, two lines, no dividers, full-width band
 *    when selected; nothing may exceed the pane — no horizontal scroll
 *    exists to rescue an overflow, so every child yields (min-width: 0,
 *    clamp, sparkline drops under 300px via the lane's container) ── */
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-2);
  border-radius: var(--tor-radius-control);
}
.row.on {
  background: var(--tor-row-selected);
}
.row.cursor {
  box-shadow: inset 0 0 0 1px var(--color-focus-ring);
}
.row .checkbox {
  flex: none;
  accent-color: var(--color-intent-primary-bg);
}
.dopen {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.dopen:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.l1 {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  align-self: stretch;
}
.dname {
  color: var(--color-text-primary);
  min-width: 0;
  overflow-wrap: anywhere;
}
.dopen:hover .dname {
  color: var(--color-link-text);
}
/* at most two lines — EXCEPT the selected row, whose full title always
 * shows (A2: the truncated-selection complaint dies here) */
.dname.clamp {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
/* the meta line: AA text-secondary (the muted 2xs complaint died with
 * the monolith), tabular numbers */
.l2 {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.ovr {
  flex: none;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
}
.spark {
  flex: none;
  display: inline-flex;
}
/* under a 300px pane the sparkline reads as noise, not signal (A2);
   the lane carries container-type: inline-size */
@container (width < 300px) {
  .spark {
    display: none;
  }
}
</style>
