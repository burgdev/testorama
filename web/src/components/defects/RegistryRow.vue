<script setup lang="ts">
/**
 * RegistryRow (OWNER RULING 2 / U1): ONE row of the unified registry —
 * defects, triage suggestions AND mutes render here, in EITHER anatomy
 * (design A2 list / A1 table). The kind is never color alone: the
 * status glyph (DefectStatusGlyph: icon + color + label) leads line 1
 * and a line-2 token names the kind ("fingerprint suggestion", "policy
 * mute", …). U2: queue rows carry their primary verb (Confirm / Merge /
 * Verify — a T0 row fires straight from the row; a tiered row opens
 * its detail with the strip armed), mute rows carry Demute; open
 * defects' state actions stay in the detail's action bar (the tabbed
 * detail is unchanged per the ruling).
 *
 * The monolith's free state NSelect stays GONE: transitions live in the
 * detail (only allowed moves render, §1.1) and the bulk bar.
 */
import { computed, ref } from 'vue'
import DefectBars from '@/components/defects/overview/DefectBars.vue'
import { sparkBars, type DefectTimelines } from '@/components/defects/overview/defectOverview'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import { relTime } from '@/lib/format'
import {
  queueVerb,
  rowSelectable,
  rowStatus,
  rowTitle,
  type UnifiedRow,
} from '@/components/defects/registryRows'

const props = defineProps<{
  row: UnifiedRow
  /** 'list' = the split pane's two-line row; 'table' = the full table row */
  mode: 'list' | 'table'
  /** the bulk-selection checkbox state (selectable rows only) */
  selected: boolean
  /** this row's detail pane is open */
  current: boolean
  /** the registry keyboard cursor (j/k) sits on this row */
  cursor: boolean
  /** id of the in-flight action (disables its controls) */
  acting: string
  /** the batched timeline feed (S0) — absent ids render no sparkline */
  timelines: DefectTimelines
}>()

const emit = defineEmits<{
  toggle: [row: UnifiedRow, on: boolean]
  open: [row: UnifiedRow]
  'set-cursor': [id: string]
  /** U2: the row's primary verb (queue confirm path / mute demute) */
  primary: [row: UnifiedRow]
}>()

const title = computed(() => rowTitle(props.row))
const status = computed(() => rowStatus(props.row))
const selectable = computed(() => rowSelectable(props.row))

const bars = computed(() => {
  const d = props.row.defect
  return d ? sparkBars(props.timelines[d.id]) : []
})
const sparkAria = computed(() => `${title.value}: occurrences across the last ${bars.value.length} runs`)

/** line 2, per kind — the honest token the ruling asked for ("the kind
 *  shows in the glyph + a line-2 token") */
const line2 = computed(() => {
  const d = props.row.defect
  const s = props.row.suggestion
  const m = props.row.mute
  if (d) {
    const seen = d.lastOccurrenceAt
      ? `last seen ${relTime(d.lastOccurrenceAt)}`
      : `updated ${relTime(d.updatedAt)}`
    const cases = d.caseCount != null ? ` · ${d.caseCount} case${d.caseCount === 1 ? '' : 's'}` : ''
    return `${d.occurrences}×${cases} · ${seen}`
  }
  if (s) {
    const tier =
      s.kind === 'verify'
        ? 'verify suggestion'
        : s.confidence === 'medium' && s.defectId
          ? 'merge candidate'
          : `${s.kind} suggestion`
    return `${s.occurrences}× · ${tier} · seen ${relTime(s.lastSeenAt)}`
  }
  // mute
  const driven = m!.defectId ? 'defect-driven' : 'manual'
  const until = m!.until ? ` · until ${relTime(m!.until)}` : ''
  return `muted ${driven} · ${m!.reason}${until}`
})

/** U2: the row-level primary verb, by kind. Defects: none (the state
 *  actions live in the detail's action bar). */
const primaryVerb = computed(() => {
  if (props.row.suggestion) return queueVerb(props.row.suggestion)
  if (props.row.mute) return 'Demute' as const
  return null
})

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
    :data-defect="row.defect ? row.id : undefined"
    :data-suggestion="row.suggestion ? row.id : undefined"
    :data-mute="row.mute ? row.id : undefined"
  >
    <td>
      <input
        v-if="selectable"
        type="checkbox"
        class="checkbox"
        :checked="selected"
        :aria-label="`Select ${title}`"
        aria-keyshortcuts="x Shift+X"
        @change.stop="emit('toggle', row, ($event.target as HTMLInputElement).checked)"
      >
    </td>
    <td class="dtitle">
      <button
        ref="openBtn"
        class="dopen"
        type="button"
        aria-keyshortcuts="Enter"
        @click.stop="emit('open', row)"
        @focus="emit('set-cursor', row.id)"
      >
        <span class="dname">{{ title }}</span>
      </button>
    </td>
    <td class="cat">
      {{ row.defect?.category ?? row.suggestion?.category ?? '-' }}
    </td>
    <td class="tor-nums">
      {{
        row.defect
          ? relTime(row.defect.createdAt).replace(' ago', '')
          : row.suggestion
            ? relTime(row.suggestion.firstSeenAt).replace(' ago', '')
            : relTime(row.mute!.createdAt).replace(' ago', '')
      }}
    </td>
    <td class="tor-nums num">
      {{ row.defect ? `${row.defect.occurrences}×` : row.suggestion ? `${row.suggestion.occurrences}×` : '-' }}
    </td>
    <td class="tor-nums num">
      {{ row.defect?.caseCount ?? '-' }}
    </td>
    <td class="tor-nums">
      {{ row.defect ? (row.defect.lastOccurrenceAt ? relTime(row.defect.lastOccurrenceAt) : '-') : row.suggestion ? relTime(row.suggestion.lastSeenAt) : '-' }}
    </td>
    <td class="tor-nums">
      {{
        row.defect
          ? relTime(row.defect.updatedAt)
          : row.suggestion
            ? relTime(row.suggestion.lastSeenAt)
            : relTime(row.mute!.createdAt)
      }}
    </td>
    <td class="dstate">
      <DefectStatusGlyph :status="status" />
    </td>
    <td class="dact">
      <button
        v-if="primaryVerb"
        class="verb"
        type="button"
        :disabled="acting === row.id"
        :data-testid="row.suggestion ? 'queue-row-confirm' : 'mute-row-demute'"
        @click.stop="emit('primary', row)"
      >
        {{ primaryVerb }}
      </button>
    </td>
  </tr>

  <!-- LIST anatomy: the split pane's two-line row (A2) -->
  <li
    v-else
    class="row"
    :class="{ on: current, cursor }"
    :data-defect="row.defect ? row.id : undefined"
    :data-suggestion="row.suggestion ? row.id : undefined"
    :data-mute="row.mute ? row.id : undefined"
  >
    <input
      v-if="selectable"
      type="checkbox"
      class="checkbox"
      :checked="selected"
      :aria-label="`Select ${title}`"
      aria-keyshortcuts="x Shift+X"
      @change.stop="emit('toggle', row, ($event.target as HTMLInputElement).checked)"
    >
    <button
      ref="openBtn"
      class="dopen"
      type="button"
      :title="title"
      aria-keyshortcuts="Enter"
      @click.stop="emit('open', row)"
      @focus="emit('set-cursor', row.id)"
    >
      <span class="l1">
        <DefectStatusGlyph :status="status" />
        <span
          class="dname"
          :class="{ clamp: !current }"
        >{{ title }}</span>
        <span
          v-if="row.defect?.matchSource === 'override'"
          class="ovr"
          title="Human pattern override: overrides match first, computed fingerprints after"
        >override</span>
      </span>
      <span class="l2 tor-nums">{{ line2 }}</span>
    </button>
    <!-- U2: the row's primary verb, right of the title block -->
    <button
      v-if="primaryVerb"
      class="verb"
      type="button"
      :disabled="acting === row.id"
      :data-testid="row.suggestion ? 'queue-row-confirm' : 'mute-row-demute'"
      :title="row.suggestion ? 'Confirm this suggestion (opens the consequence first when a tier applies)' : 'Lift this mute now'"
      @click.stop="emit('primary', row)"
    >
      {{ primaryVerb }}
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
.reg .dact {
  width: 1%;
}

/* the U2 primary verb: a compact quiet button — the ACCENT never fires
 * from a row (the tiered confirm must state its consequence first) */
.verb {
  flex: none;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
  white-space: nowrap;
}
.verb:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
  border-color: var(--color-accent-border);
}
.verb:disabled {
  opacity: 0.5;
  cursor: default;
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
