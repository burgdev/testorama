<script setup lang="ts">
/**
 * RegistryRow (OWNER RULING 2 / U1; V3-A R5/R13): ONE row of the
 * unified registry, in EITHER anatomy:
 *
 *   LIST (R5, the TreeNodeRow anatomy): a 36px SINGLE-LINE tree row —
 *   [checkbox slot] [state icon, 20px slot, icon-only + accessible
 *   name] [title: one line, ellipsis, full text + kind summary in the
 *   title attribute] [kind chip, suggestions only] [occurrence count
 *   N×, xs muted tabular] [the 60×14 sparkline, hidden below a 420px
 *   pane (the advisor's fit ruling)]. No per-row verbs (the report
 *   has none): confirm lives on the c key, the bulk bar and the
 *   detail. The kind line (the V2 second line) moved into the title
 *   attribute and the detail's info line. The state icon DROPS when
 *   Group by Status is on (the group header carries the state — the
 *   advisor's one-control-per-dimension).
 *
 *   M10 (the Opus sweep): flat-mode rows that share a title prefix
 *   (a 9× suggestion next to the defect twin) differ only by the
 *   glyph and the count — the kind ("fingerprint suggestion",
 *   "merge candidate") lived only in title + aria. It now renders as
 *   an AUXILIARY SUFFIX CHIP on every SUGGESTION row, always. The
 *   ruling picks ALWAYS-for-suggestions over the sweep's
 *   collision-only alternative: a collision detector on a title
 *   prefix is heuristic (the twin can sit on the next page, arrive
 *   with the next reload, or hide behind a different prefix cut), so
 *   the chip would flicker between states for the same list — and
 *   suggestions are exactly the rows whose kind a triager must know
 *   before confirming. Defect and mute rows keep the glyph + pill as
 *   their kind mark (a defect's kind IS its state; a mute's is its
 *   glyph word).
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
import { stateLabel } from '@/components/defects/workflow'
import {
  queueVerb,
  rowSelectable,
  rowStatus,
  rowTitle,
  type UnifiedRow,
} from '@/components/defects/registryRows'
import { shortDefectId } from '@/lib/defectIdentity'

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

/** the suggestion's kind word (the M10 suffix chip): the same tier
 *  vocabulary the V2 second line carried, one source with summary() */
const kindChip = computed(() => {
  const s = props.row.suggestion
  if (!s) return ''
  if (s.kind === 'verify') return 'verify suggestion'
  if (s.confidence === 'medium' && s.defectId) return 'merge candidate'
  return `${s.kind} suggestion`
})

/** THE ID CHIP (fix-defect-surfaces-2, the owner: "I think it is
 *  better to use two lines for defects… line 1 the identity (glyph +
 *  short id + title)"): the ULID display law's defect form rides line
 *  1; suggestions carry no dfc id, so the kind chip IS their identity
 *  mark and no id chip renders */
const idChip = computed(() => (props.row.defect ? shortDefectId(props.row.defect.id) : ''))

/** LINE 2, the supporting facts (the owner's own list: "state,
 *  occurrences, last-seen, category"): the summary's parts made
 *  visible — muted, xs-floor, dot-separated; every part optional
 *  (a mute row carries its own facts below) */
const facts = computed(() => {
  const d = props.row.defect
  const s = props.row.suggestion
  const m = props.row.mute
  const out: string[] = [stateLabel(status.value)]
  if (d) {
    out.push(`${d.occurrences}×`)
    out.push(d.lastOccurrenceAt ? `last seen ${relTime(d.lastOccurrenceAt)}` : `updated ${relTime(d.updatedAt)}`)
    if (d.caseCount != null) out.push(`${d.caseCount} case${d.caseCount === 1 ? '' : 's'}`)
    out.push(d.category)
  } else if (s) {
    out.push(`${s.occurrences}×`)
    out.push(`seen ${relTime(s.lastSeenAt)}`)
    out.push(s.category)
  } else if (m) {
    out.push(m.defectId ? 'defect-driven' : 'manual')
    out.push(m.reason)
    if (m.until) out.push(`until ${relTime(m.until)}`)
  }
  return out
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
  }  // mute
  const driven = m!.defectId ? 'defect-driven' : 'manual'
  const until = m!.until ? ` · until ${relTime(m!.until)}` : ''
  return `${driven} mute · ${m!.reason}${until}`
})

/** the accessible, hoverable full story: title · summary (one line in
 *  the row, everything in the tooltip) */
const titleAttr = computed(() => `${title.value} · ${summary.value}`)

/** the treeitem's own accessible name (M10): the computed contents
 *  run together ("SuggestedFailed: … 9×"), so the li carries an
 *  explicit comma-separated name over the same parts it renders.
 *  The kind chip rides it for suggestions (the visible mark's twin),
 *  and the count keeps its × so the name reads like the row */
const rowAria = computed(() => {
  const parts = [stateLabel(status.value), title.value]
  if (kindChip.value) parts.push(kindChip.value)
  if (count.value) parts.push(count.value)
  return parts.join(', ')
})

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
    :aria-label="rowAria"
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
         icon; the word rides line 2 and the accessible name; DROPS
         under Group by Status -->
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
    <!-- TWO LINES (fix-defect-surfaces-2, the owner: "I think it is
         better to use two lines for defects… you can show information
         better"): line 1 the identity (glyph + short id + title, the
         suggestion kind chip as its identity mark), line 2 the
         supporting facts (state · occurrences · last-seen · category) -->
    <span class="body">
      <button
        ref="openBtn"
        class="dopen"
        type="button"
        :title="titleAttr"
        aria-keyshortcuts="Enter"
        @click.stop="emit('open', row)"
        @focus="emit('set-cursor', row.id)"
      >
        <span
          v-if="idChip"
          class="idc tor-mono"
          :title="row.defect!.id"
        >{{ idChip }}</span>
        <span class="dname"><span class="end-bidi">{{ title }}</span></span>
        <span
          v-if="kindChip"
          class="kind"
        >{{ kindChip }}</span>
        <span
          v-if="row.defect?.matchSource === 'override'"
          class="ovr"
          title="Human pattern override: overrides match first, computed fingerprints after"
        >override</span>
      </button>
      <span class="facts tor-nums">
        <span
          v-for="(f, fi) in facts"
          :key="fi"
          class="fact"
        >{{ f }}</span>
      </span>
    </span>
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
/* m11 (the sweep's dark-selection law) holds in the table anatomy
 * too: a selected row's label never takes the link hue */
.reg tbody tr.on .dopen:hover .dname {
  color: var(--color-text-primary);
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
  font-size: var(--tor-text-min);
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
  /* TWO LINES (fix-defect-surfaces-2): identity + facts stack, so the
   * row's floor rises to 52 (two 20px lines + rhythm) — still one
   * tree row, still the 34px table anatomy's denser cousin */
  min-height: 52px;
  padding: 3px 12px 3px 0;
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
/* the two-line body: line 1 the identity (id chip + title + kind),
 * line 2 the facts (state, occurrences, last-seen, category) */
.body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.body .dopen {
  min-width: 0;
}
.idc {
  flex: none;
  max-width: 9ch;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.facts {
  display: flex;
  align-items: baseline;
  gap: 0;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  line-height: 1.3;
}
.fact {
  flex: none;
}
.fact + .fact::before {
  content: '·';
  margin: 0 5px;
  color: var(--color-text-muted);
  opacity: 0.7;
}
.row:hover .fact,
.row.on .fact {
  color: var(--color-text-secondary);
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
/* m11 (the Opus sweep, dark selection): a SELECTED row's label stays
 * neutral under hover and focus — the link hue is spring green on
 * dark, and a green label on a selected failed row reads "passed"
 * (DESIGN.md: selection is a UI state, never a verdict). The report's
 * tree rows never paint their labels at all; ours keep the hover
 * affordance on UNSELECTED rows only. The three-selection grammar
 * (band + inset ring + 600 weight) already marks the row */
.row.on .dopen:hover .dname,
.row.on .dopen:focus-visible .dname,
.row.on .dname {
  color: var(--color-text-primary);
}
/* the M10 kind suffix chip: an AUXILIARY mark at the licensed 11px
 * step (the sweep's own license: ids and auxiliary chips), a quiet
 * hairline chip so a suggestion reads as its kind at a glance */
.kind {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  line-height: 1.4;
  white-space: nowrap;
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

/* ── the COMPACT row (Block 0 R6 / B0-10, §2.4 defects row): the
 *    title is PRIMARY content — it takes the full first line and
 *    wraps to a second (line-clamped at 2) instead of ellipsizing at
 *    ~20 chars, and the kind chip + override mark flow onto the
 *    title's last line with the occurrence count docked at the
 *    row's foot ("chip + count on line 2"). The state icon keeps its
 *    20px slot beside the title's first line; the tier literal is
 *    the law's (§2.1 — only 640/1023 under web/src) ── */
@media (max-width: 640px) {
  .row {
    align-items: flex-start;
  }
  .sicon {
    margin-top: 7px; /* the icon centers on the title's first line */
  }
  .dopen {
    flex-wrap: wrap;
    align-content: flex-start;
    row-gap: 2px;
  }
  .dname {
    flex: 1 1 100%;
    white-space: normal;
    overflow: hidden;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }
  /* the count docks to the row's foot = the chip line */
  .cnt {
    align-self: flex-end;
    padding-bottom: 3px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .mark .checkbox {
    transition: none;
  }
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal):
 * the owner's ask 9 ("similar issues for defect view"): the two-line
 * row diets to 44px and the title clips the FRONT (...long_title —
 * the same rtl/plaintext pair the tree rows use; the kind chip and
 * the counts keep their slots) ══ */
@media (max-width: 640px) {
  .row {
    min-height: 44px;
    padding: 2px 8px 2px 0;
    gap: 4px;
  }
  .dname {
    direction: rtl;
    text-align: left;
  }
  .end-bidi {
    unicode-bidi: plaintext;
  }
}
</style>
