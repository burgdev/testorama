<script setup lang="ts">
/**
 * RegistryRow (OWNER RULING 2 / U1; V3-A R5/R13): ONE row of the
 * unified registry, in EITHER anatomy:
 *
 *   LIST (R5, the TreeNodeRow anatomy): a 36px SINGLE-LINE tree row —
 *   [checkbox slot] [state icon, 20px slot, icon-only + accessible
 *   name] [title: one line, ellipsis, full text + kind summary in the
 *   title attribute] [occurrence count N×, xs muted tabular] [the
 *   60×14 sparkline, hidden below a 420px pane (the advisor's fit
 *   ruling)]. No per-row verbs (the report has none): confirm lives on
 *   the c key, the bulk bar and the detail. The kind line (the V2
 *   second line) moved into the title attribute and the detail's info
 *   line. The state icon DROPS when Group by Status is on (the group
 *   header carries the state — the advisor's one-control-per-dimension).
 *
 *   TABLE (A1): the full-width sortable table's row, unchanged anatomy
 *   (every column, header sorting, the row verbs kept).
 *
 * R13: the selected row is the report's law — --tor-row-selected band
 * + inset 1.5px accent ring + 600 label (TreeNodeRow.selected), never
 * the V2 green outline card.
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
  /** 'list' = the split pane's 36px tree row; 'table' = the full table row */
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
  /** R5: once any row is checked, every row shows its checkbox */
  anySelected?: boolean
  /** R5 + advisor: the state icon drops when Group by Status is on */
  showStateIcon?: boolean
  /** R5: the tree indentation level (0 = root; 1 = under a group) */
  depth?: number
}>()

const emit = defineEmits<{
  toggle: [row: UnifiedRow, on: boolean]
  open: [row: UnifiedRow]
  'set-cursor': [id: string]
  /** U2 (table anatomy): the row's primary verb (queue confirm / mute demute) */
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

/** the occurrence count in the slot the report gives the duration:
 *  right-aligned, xs, muted, tabular — and NO minimum width (the
 *  advisor's fit ruling: a min-width steals title room) */
const count = computed(() => {
  const n = props.row.defect?.occurrences ?? props.row.suggestion?.occurrences
  return n == null ? '' : `${n}×`
})

/** the kind + counts summary (the V2 second line) — one line, riding
 *  the title attribute and the detail's info line now */
const summary = computed(() => {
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
    return `${tier} · ${s.occurrences}× · seen ${relTime(s.lastSeenAt)}`
  }
  // mute
  const driven = m!.defectId ? 'defect-driven' : 'manual'
  const until = m!.until ? ` · until ${relTime(m!.until)}` : ''
  return `${driven} mute · ${m!.reason}${until}`
})

/** the accessible, hoverable full story: title · summary (one line in
 *  the row, everything in the tooltip) */
const titleAttr = computed(() => `${title.value} · ${summary.value}`)

/** U2: the row-level primary verb, by kind (TABLE anatomy only since
 *  R5 — the list rows carry no verbs). Defects: none (the state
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
    :data-row-id="row.id"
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

  <!-- LIST anatomy (R5): the 36px single-line TreeNodeRow anatomy.
       M11 (FX-3): with NO grouping (depth 0) the checkbox is an
       OVERLAY on the icon slot, never a reserved column -->
  <li
    v-else
    class="row"
    :class="{
      on: current,
      cursor,
      flat: (depth ?? 0) === 0,
      pick: (depth ?? 0) === 0 && selectable,
      bulkon: (depth ?? 0) === 0 && !!anySelected,
    }"
    :style="{ paddingLeft: `${(depth ?? 0) * 30 + 8}px` }"
    role="treeitem"
    :aria-selected="current || undefined"
    :aria-level="(depth ?? 0) + 1"
    :data-row-id="row.id"
    :data-defect="row.defect ? row.id : undefined"
    :data-suggestion="row.suggestion ? row.id : undefined"
    :data-mute="row.mute ? row.id : undefined"
  >
    <!-- the bulk checkbox slot: revealed on hover/focus-within and once
         any row is checked. M11 (FX-3): the slot ALWAYS holds its space
         under a GROUP (titles align under the group heads); with no
         grouping it is an OVERLAY on the icon slot, reserving nothing -->
    <span class="mark">
      <input
        v-if="selectable"
        type="checkbox"
        class="checkbox"
        :class="{ revealed: anySelected }"
        :checked="selected"
        :aria-label="`Select ${title}`"
        aria-keyshortcuts="x Shift+X"
        @change.stop="emit('toggle', row, ($event.target as HTMLInputElement).checked)"
      >
    </span>
    <!-- the state icon: 20px slot (TreeItemIcon-sized), the glyph's own
         icon; the word rides the accessible name (clipped label), the
         group header and the detail pill. DROPS under Group by Status -->
    <span
      v-if="showStateIcon !== false"
      class="sicon"
    >
      <DefectStatusGlyph :status="status" />
    </span>
    <span
      v-else
      class="sicon"
      aria-hidden="true"
    />
    <button
      ref="openBtn"
      class="dopen"
      type="button"
      :title="titleAttr"
      aria-keyshortcuts="Enter"
      @click.stop="emit('open', row)"
      @focus="emit('set-cursor', row.id)"
    >
      <span class="dname">{{ title }}</span>
      <span
        v-if="row.defect?.matchSource === 'override'"
        class="ovr"
        title="Human pattern override: overrides match first, computed fingerprints after"
      >override</span>
    </button>
    <span
      v-if="count"
      class="cnt tor-nums"
    >{{ count }}</span>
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

/* the U2 primary verb (TABLE rows): a compact quiet button — the
 * ACCENT never fires from a row (the tiered confirm must state its
 * consequence first) */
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

/* ── the LIST row (R5): the TreeNodeRow anatomy — 36px, ONE line, no
 *    dividers, hierarchy by indentation only (30px/level + 8px). The
 *    title slot is the flex-growing element with min-width: 0 (the
 *    advisor's title-room ruling: nothing else claims a min-width —
 *    the count has none, the sparkline drops below a 420px pane) ── */
.row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding-right: 12px;
  cursor: pointer;
  user-select: none;
  outline: none;
}
.row:hover {
  background: var(--color-row-bg-hover);
}
/* R13: the report's selected row — the neutral band + the inset 1.5px
 * accent ring + the 600 label (TreeNodeRow.selected, three signals,
 * no side-stripe) */
.row.on {
  background: var(--tor-row-selected);
  box-shadow: inset 0 0 0 1.5px var(--color-accent-border);
}
.row.on .dname {
  font-weight: 600;
}
/* the j/k cursor: a quiet focus-adjacent mark (never a selection) */
.row.cursor {
  box-shadow: inset 0 0 0 1px var(--color-focus-ring);
}
.row.on.cursor {
  box-shadow:
    inset 0 0 0 1.5px var(--color-accent-border),
    inset 0 0 0 3px color-mix(in oklab, var(--color-focus-ring) 55%, transparent);
}
/* the checkbox slot: fixed width so the titles align whether or not a
 * checkbox renders; revealed on hover/focus-within and once any row
 * is checked (the bulk-select pattern) */
.mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  flex: none;
}
.mark .checkbox {
  accent-color: var(--color-intent-primary-bg);
  opacity: 0;
  pointer-events: none;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.row:hover .mark .checkbox,
.row:focus-within .mark .checkbox,
.mark .checkbox.revealed,
.mark .checkbox:focus-visible {
  opacity: 1;
  pointer-events: auto;
}
/* M11 (FX-3, Opus sweep): flat rows (no grouping) waste no leading
 * column. The checkbox OVERLAYS the 20px state-icon slot (revealed on
 * hover/focus-within/checked, the same reveal rules above) instead of
 * reserving 22px plus its gap, so titles start at the 8px indent.
 * left matches the depth-0 inline padding (8px), where the icon slot
 * begins; grouped rows keep the reserved slot above */
.row.flat .mark {
  position: absolute;
  left: 8px;
  top: 0;
  width: 20px;
  height: 100%;
  z-index: 1;
}
/* the icon hides only while ITS overlay checkbox is showing
 * (selectable rows only; a mute's icon never disappears) */
.row.flat.pick:hover .sicon,
.row.flat.pick:focus-within .sicon,
.row.flat.bulkon .sicon {
  visibility: hidden;
}
/* the state icon slot: TreeItemIcon-sized (20px); the glyph renders
 * its icon with the label CLIPPED to a visually-hidden strip — the
 * word stays the accessible name, never color alone. position:
 * relative anchors the label's absolute clip INSIDE the slot (no
 * positioned ancestor means the label escapes to the page) */
.sicon {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 20px;
}
.sicon :deep(.glabel) {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}
/* the title slot: the one flexible element, min-width 0 so the
 * ellipsis lives here and nowhere else */
.dopen {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 6px;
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
.dname {
  color: var(--color-text-primary);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dopen:hover .dname {
  color: var(--color-link-text);
}
.ovr {
  flex: none;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
}
/* the occurrence count: the duration slot's grammar (xs, muted,
 * tabular, right-aligned) — and NO minimum width */
.cnt {
  flex: none;
  margin-left: 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-align: right;
}
.spark {
  flex: none;
  display: inline-flex;
  margin-left: 4px;
}
/* the advisor's fit ruling (V3 advisor round #2): below a 420px PANE
 * the sparkline reads as noise, not signal — the count keeps the slot.
 * The lane carries container-type: inline-size */
@container (width < 420px) {
  .spark {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .mark .checkbox {
    transition: none;
  }
}
</style>
