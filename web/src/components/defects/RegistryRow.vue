<script setup lang="ts">
/**
 * RegistryRow (OWNER RULING 2 / U1; V3-A R5/R13): ONE row of the
 * unified registry, in EITHER anatomy:
 *
 *   LIST (R5, the TreeNodeRow anatomy; fix-defect-list-ux, the
 *   owner's asks 1+2): a TWO-LINE tree row in the owner's own order —
 *   [checkbox slot] [state icon, 20px slot, icon-only + accessible
 *   name] [LINE 1: the DFC- badge chip + the kind chip (suggestions)
 *   + the facts (state · N× · last-seen · cases · category)] [LINE 2:
 *   the title, ellipsis, full text + kind summary in the title
 *   attribute] [the 60×14 sparkline, hidden below a 420px pane (the
 *   advisor's fit ruling)]. No per-row verbs (the report has none):
 *   confirm lives on the c key, the bulk bar and the detail. The
 *   state icon DROPS when Group by Status is on (the group header
 *   carries the state — the advisor's one-control-per-dimension).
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
 *      (every column, header sorting, the row verbs kept) on the
 *      primitive (openspec unify-defects-runs-anatomy, D19: L30's
 *      letter): `TorListRow as="tr"` with the host's own cells in its
 *      default slot (the ten columns exceed the six named slots).
 *
 * R13 (fix-defect-list-ux, the owner's ask 2): the selected row wears
 * the ONE shared list-activation style .tor-row-on (base.css — the
 * test-selection law: the selected band + the row's own status
 * accent) + the 600 title, never the V2 green outline card and never
 * a private band variant.
 */
import { computed, ref } from 'vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import DefectBars from '@/components/defects/overview/DefectBars.vue'
import { sparkBars, type DefectTimelines } from '@/components/defects/overview/defectOverview'
import DefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'
import { relTime } from '@/lib/format'
import { defectGlyph } from '@/lib/glyphs'
import { TONE_TOKENS } from '@/lib/stateTones'
import { stateLabel } from '@/components/defects/workflow'
import {
  queueVerb,
  rowSelectable,
  rowStatus,
  rowTitle,
  type UnifiedRow,
} from '@/components/defects/registryRows'

import { shortDate } from '@/lib/format'
import { shortId } from '@/lib/entityId'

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
  /** SELECTION MODE (openspec unify-defects-runs-anatomy, Q5): a tap on
   *  the row toggles its selection and never opens it (selectable rows);
   *  a mute has no bulk verb, so its row does nothing */
  selecting?: boolean
}>()

const emit = defineEmits<{
  toggle: [row: UnifiedRow, on: boolean]
  open: [row: UnifiedRow]
  'set-cursor': [id: string]
  /** U2 (table anatomy): the row's primary verb (queue confirm / mute demute) */
  primary: [row: UnifiedRow]
}>()

/** THE LINE RECIPE (TorListRow's `lines`, design 2's binding, the
 *  chapter's): line 1 the state icon + the badge chip + the facts + the
 *  sparkline, line 2 the title. The Workspace row's own line form at
 *  every tier (it never switches) */
const ROW_LINES: readonly (readonly TorListRowSlot[])[] = [['status', 'id', 'meta', 'counts'], ['title']]

const title = computed(() => rowTitle(props.row))
const status = computed(() => rowStatus(props.row))
const selectable = computed(() => rowSelectable(props.row))

/** a nameless mute's title IS its CASE badge (registryRows' fallback):
 * render it in the badge's own mono face (review fix round 2's P3 —
 * an id never reads as prose) */
const titleMono = computed(() => props.row.kind === 'mute' && !props.row.mute?.caseName)

/** THE SELECTION ACCENT (fix-defect-list-ux, the owner's ask 2): the
 *  test-selection law colors the accent with the ROW'S OWN STATUS
 *  (TreeNodeRow's accentVar, the report tree's grammar) — the defect
 *  state's tone via the glyph system's own vocabulary (lib/glyphs
 *  DEFECT_STATE_GLYPH, ONE tone table: the Open lane is one lane with
 *  one red); suggestions read unknown; mutes and dismissed candidates
 *  carry no status hue at all, so they keep the token's neutral default */
const accentVar = computed(() => {
  const tone = defectGlyph(status.value)?.tone
  if (!tone || tone === 'muted') return undefined
  // unstable has NO filled -bg role (stateTones' law): its text token is
  // the accent — never a raw hex fallback (L7)
  if (tone === 'unstable') return `var(${TONE_TOKENS.unstable.text})`
  return `var(--color-status-${tone}-bg)`
})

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

/** THE ID CHIP (fix-defect-list-ux, the owner's ask 1: "The ID is
 *  not a badge"): the ULID display law's defect form rides LINE 1 as
 *  a real chip (the kind chip's hairline anatomy, never raw text);
 *  suggestions carry no dfc id, so the kind chip IS their identity
 *  mark; a MUTE's subject is a case, so its badge is the law's CASE
 *  form (only when a case NAME also rides line 2 — a nameless mute
 *  reads its badge as the title, never twice) */
const idChip = computed(() => {
  if (props.row.defect) return shortId('defect', props.row.defect.id)
  // suggestions now mint sug_ ids (fix-suggestion-lifecycle S2): the
  // SUG- chip is their identity mark, the full id rides the title
  if (props.row.suggestion) return shortId('suggestion', props.row.suggestion.id)
  if (props.row.mute && props.row.mute.caseName) return shortId('case', props.row.mute.caseId)
  return ''
})

/** LINE 2, the supporting facts (the owner's own list: "state,
 *  occurrences, last-seen, category"): the summary's parts made
 *  visible — muted, xs-floor, dot-separated; every part optional
 *  (a mute row carries its own facts below). PRIORITY ORDER (the
 *  review fix round 2): state → count → last-seen lead, cases and
 *  category are the droppable tail — narrow lanes hide them by class
 *  (the container rules), the full set always rides the tooltip */
interface Fact {
  text: string
  /** the droppable tail's class marker ('' = always shown) */
  drop?: 'cases' | 'cat'
}
const facts = computed<Fact[]>(() => {
  const d = props.row.defect
  const s = props.row.suggestion
  const m = props.row.mute
  const out: Fact[] = [{ text: stateLabel(status.value) }]
  if (d) {
    out.push({ text: `${d.occurrences}×` })
    out.push({ text: d.lastOccurrenceAt ? `last seen ${relTime(d.lastOccurrenceAt)}` : `updated ${relTime(d.updatedAt)}` })
    if (d.caseCount != null) out.push({ text: `${d.caseCount} case${d.caseCount === 1 ? '' : 's'}`, drop: 'cases' })
    out.push({ text: d.category, drop: 'cat' })
  } else if (s) {
    out.push({ text: `${s.occurrences}×` })
    // the sticky dismiss's honest ledger (fix-suggestion-lifecycle S3):
    // the quiet count + the way back stay visible on the row
    if (s.state === 'dismissed') {
      const quiet = s.dismissedSeen ? `${s.dismissedSeen} quiet` : 'dismissed'
      out.push({ text: `${quiet} · ${s.dismissedUntil ? `until ${shortDate(s.dismissedUntil)}` : 'until reopened'}` })
    }
    out.push({ text: `seen ${relTime(s.lastSeenAt)}` })
    out.push({ text: s.category, drop: 'cat' })
  } else if (m) {
    out.push({ text: m.defectId ? 'defect-driven' : 'manual' })
    out.push({ text: m.reason })
    if (m.until) out.push({ text: `until ${relTime(m.until)}` })
  }
  return out
})

/** the kind + counts summary (the V2 second line) — one line, riding
 *  the title attribute and the detail's info line now. The category
 *  rides it too (fix round 2): narrow lanes drop the cases/category
 *  facts from LINE 1, so the tooltip is where the full set lives */
const summary = computed(() => {
  const d = props.row.defect
  const s = props.row.suggestion
  const m = props.row.mute
  if (d) {
    const seen = d.lastOccurrenceAt
      ? `last seen ${relTime(d.lastOccurrenceAt)}`
      : `updated ${relTime(d.updatedAt)}`
    const cases = d.caseCount != null ? ` · ${d.caseCount} case${d.caseCount === 1 ? '' : 's'}` : ''
    return `${d.occurrences}×${cases} · ${seen} · ${d.category}`
  }
  if (s) {
    const tier =
      s.kind === 'verify'
        ? 'verify suggestion'
        : s.confidence === 'medium' && s.defectId
          ? 'merge candidate'
          : `${s.kind} suggestion`
    return `${tier} · ${s.occurrences}× · seen ${relTime(s.lastSeenAt)} · ${s.category}`
  }  // mute
  const driven = m!.defectId ? 'defect-driven' : 'manual'
  const until = m!.until ? ` · until ${relTime(m!.until)}` : ''
  return `${driven} mute · ${m!.reason}${until}`
})

/** the accessible, hoverable full story: title · summary (one line in
 *  the row, everything in the tooltip) */
const titleAttr = computed(() => `${title.value} · ${summary.value}`)

/** the treeitem's own accessible name (M10 + fix round 2): the li
 *  carries an explicit comma-separated name over the parts it
 *  renders, in the VISUAL order — the badge chip first (it is the
 *  first visible thing; the kind chip stands in for suggestions),
 *  then the state word, the count, the title */
const rowAria = computed(() => {
  const parts: string[] = []
  if (idChip.value) parts.push(idChip.value)
  else if (kindChip.value) parts.push(kindChip.value)
  parts.push(stateLabel(status.value))
  if (count.value) parts.push(count.value)
  parts.push(title.value)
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
  <!-- TABLE anatomy: every column, sortable via the header (A1), on the
       primitive: TorListRow as="tr" (L30's letter; the hand tr retired,
       openspec unify-defects-runs-anatomy D19), its default slot the
       host's own cells. The selected row wears the ONE shared
       list-activation style (the test-selection law) through the
       primitive's `selected`, with the row's own status accent -->
  <TorListRow
    v-if="mode === 'table'"
    key="table"
    as="tr"
    class="reg-tr"
    :class="{ on: current, cursor }"
    :selected="current"
    :style="{ '--tor-row-accent': accentVar }"
    :data-row-id="row.id"
    :data-defect="row.defect ? row.id : undefined"
    :data-suggestion="row.suggestion ? row.id : undefined"
    :data-mute="row.mute ? row.id : undefined"
  >
    <td>
      <label
        v-if="selectable"
        class="tor-hit tor-hit-box"
      >
        <input
          type="checkbox"
          class="checkbox"
          :checked="selected"
          :aria-label="`Select ${title}`"
          aria-keyshortcuts="x Shift+X"
          @change.stop="emit('toggle', row, ($event.target as HTMLInputElement).checked)"
        >
      </label>
    </td>
    <td class="dtitle">
      <button
        ref="openBtn"
        class="dopen tor-ring-inset"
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
  </TorListRow>

  <!-- LIST anatomy (R5) on TorListRow (add-ui-page-anatomy task 2.B,
       D5; design 2): the primitive's two-line form, the tall variant
       (52px, 44px at 640 and below: the owner's ask 9, the chapter's
       variant, never a height rule of its own: L30's CSS arm), the host's own
       line form at every tier (a Workspace row never switches):
       LINE 1 the state icon + the BADGE CHIP + the facts (state ·
       occurrences · last-seen · cases · category) + the sparkline, LINE
       2 the title as the reading line (the owner's id-first order,
       fix-defect-list-ux ask 1). The selected row wears the primitive's
       `selected` (the ONE shared .tor-row-on band, the test-selection
       law) with the row's own status accent.
       M11 (FX-3): with NO grouping (depth 0) the checkbox is an
       OVERLAY on the icon slot, never a reserved column.
       THE OPEN VERB: one button covers both lines (one click target,
       one focus ring), stretched over the row from inside the title
       slot (the primitive's own stretched-link technique, a button
       because opening a row is the shell's push-or-replace route law,
       never a static href); the checkbox overlay and the focus ring sit
       above it. The treeitem's role, level, selection and data marks
       ride the primitive's root (the attribute fallthrough). -->
  <TorListRow
    v-else
    key="list"
    class="reg-row"
    :class="{
      on: current,
      cursor,
      flat: (depth ?? 0) === 0,
      child: (depth ?? 0) > 0,
      pick: (depth ?? 0) === 0 && selectable,
      bulkon: (depth ?? 0) === 0 && !!anySelected,
    }"
    :selected="current"
    variant="tall"
    separated
    :lines="ROW_LINES"
    :style="{
      '--tor-reg-depth': depth ?? 0,
      '--tor-row-accent': accentVar,
    }"
    role="treeitem"
    :aria-selected="current || undefined"
    :aria-label="rowAria"
    :aria-level="(depth ?? 0) + 1"
    :data-row-id="row.id"
    :data-defect="row.defect ? row.id : undefined"
    :data-suggestion="row.suggestion ? row.id : undefined"
    :data-mute="row.mute ? row.id : undefined"
  >
    <template #status>
      <!-- the bulk checkbox slot: revealed on hover/focus-within and once
           any row is checked. M11 (FX-3): the slot ALWAYS holds its space
           under a GROUP (titles align under the group heads); with no
           grouping it is an OVERLAY on the icon slot, reserving nothing -->
      <span class="mark">
        <label
          v-if="selectable"
          class="tor-hit tor-hit-box"
        >
          <input
            type="checkbox"
            class="checkbox"
            :class="{ revealed: anySelected }"
            :checked="selected"
            :aria-label="`Select ${title}`"
            aria-keyshortcuts="x Shift+X"
            @change.stop="emit('toggle', row, ($event.target as HTMLInputElement).checked)"
          >
        </label>
      </span>
      <!-- the state icon: 20px slot (TreeItemIcon-sized), the glyph's own
           icon; the word rides line 1's facts and the accessible name;
           DROPS under Group by Status -->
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
    </template>
    <!-- LINE 1's identity: the BADGE CHIP + the kind chip (suggestions carry
         the kind chip as their identity mark, mutes the CASE badge when a
         name rides line 2) -->
    <template #id>
      <span
        v-if="idChip"
        class="idc tor-mono"
        :title="row.defect ? row.defect.id : (row.suggestion?.id ?? row.mute?.caseId)"
      >{{ idChip }}</span>
      <span
        v-if="kindChip"
        class="kind"
      >{{ kindChip }}</span>
    </template>
    <!-- LINE 1's facts (state · occurrences · last-seen · cases ·
         category). M7 (unify-defects-runs-anatomy, the reference's
         RunListRow rule: a minimum, then the wrap): the first two facts
         are the group's unbreakable minimum; when line 1 cannot hold
         them beside the status, id and kind chips, the WHOLE group
         (with the sparkline) drops to its own line at the trailing
         edge; the facts past the minimum wrap whole, never truncated -->
    <template #meta>
      <span class="facts tor-nums">
        <span class="facts-min">
          <span
            v-for="(f, fi) in facts.slice(0, 2)"
            :key="fi"
            class="fact"
            :class="f.drop ? `f-${f.drop}` : undefined"
          >{{ f.text }}</span>
        </span>
        <span
          v-for="(f, fi) in facts.slice(2)"
          :key="fi + 2"
          class="fact"
          :class="f.drop ? `f-${f.drop}` : undefined"
        >{{ f.text }}</span>
      </span>
    </template>
    <!-- LINE 1's tail: the sparkline, right-aligned next to the facts
         (the sweep's m2: one cluster), hidden below a 420px pane -->
    <template #counts>
      <span
        v-if="bars.length"
        class="spark"
      >
        <DefectBars
          :points="bars.map((v) => ({ v }))"
          :aria="sparkAria"
        />
      </span>
    </template>
    <!-- LINE 2: the title as the reading line + the override suffix, and
         the stretched open verb over the whole row -->
    <template #title>
      <span
        class="dname"
        :class="{ 'tor-mono': titleMono }"
      ><span class="end-bidi">{{ title }}</span></span>
      <span
        v-if="row.defect?.matchSource === 'override'"
        class="ovr"
        title="Human pattern override: overrides match first, computed fingerprints after"
      >override</span>
      <span
        v-else-if="row.defect?.matchSource === 'fallback'"
        class="ovr fb"
        title="Matched via the declared fallback while the primary was down"
      >fallback</span>
      <button
        ref="openBtn"
        class="dopen tor-ring-inset"
        type="button"
        :title="titleAttr"
        :aria-label="rowAria"
        aria-keyshortcuts="Enter"
        @click.stop="selecting ? (selectable ? emit('toggle', row, !selected) : undefined) : emit('open', row)"
        @focus="emit('set-cursor', row.id)"
      />
    </template>
  </TorListRow>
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
/* the selected row's BAND rides the ONE shared .tor-row-on (base.css,
 * the test-selection law); only the text-level laws stay local */
.reg tbody tr.on .dopen:hover .dname {
  color: var(--color-text-primary);
}
/* the j/k cursor: a quiet focus-adjacent mark (never a selection) */
.reg tbody tr.cursor td {
  box-shadow: inset 0 0 0 1px var(--color-focus-ring);
}
/* the table row IS the primitive (D19): no rule of the host sets its
 * height (L30's CSS arm: --tor-row-height is TorListRow's); the cells
 * carry the row's padding */
.reg-tr td {
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  white-space: nowrap;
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

/* ── the LIST row (R5) on TorListRow (add-ui-page-anatomy task 2.B):
   the primitive owns the box (the column of two lines, the Cases row's
   padding and gap) and BOTH HEIGHTS through the tall variant (52px,
   44px at 640 and below: the owner's ask 9, the chapter's variant);
   NO height rule of the host's lives here (L30's CSS arm: a host never
   sets its rows' height). The host paints its own parts only: the lifted facts
   on hover and selection, the chips, the checkbox overlay, the title's
   reading rules, the cursor mark. The title slot is the flexible
   element on its line; the facts shrink on theirs (the :deep below:
   the primitive's meta part does not shrink on its own, ledgered for
   its owner). ── */
.reg-row {
  cursor: pointer;
  user-select: none;
  outline: none;
}
/* THE ROW'S BOUNDARY (openspec unify-defects-runs-look, design 2, the P0):
 * the hairline is the primitive's `separated` (passed in the template: the
 * List master's narrow row wears it); the AIR is the chapter's own
 * --tor-space-1 block inset above and below the two lines, so a title
 * sits nearer its own id than the next row's. `TorListRow` carries that
 * inset in `hang` alone (which wants a line-1 title; this recipe's title is
 * line 2), so the HOST reads the chapter's token: ONE mechanism, the group
 * row's rule in RegistryLane.vue the same (L30 forbids a host's
 * --tor-row-height and .tor-row-on alone). The inline inset is the
 * primitive's (the compact tier narrows it) */
.tor-list-row.reg-row {
  padding-block: var(--tor-space-1);
}
/* THE TREE INDENT (R5): a child row (under a group) indents 30px under a
 * level-1 group over the row's inset and one 16px step (the subgroups' own
 * step, openspec unify-defects-runs-look N12) for each deeper level, through
 * a custom property the rule below reads (an inline padding could not
 * answer a media query). D17
 * (openspec unify-defects-runs-anatomy): at the COMPACT tier (640 and
 * below) a child row's indent is 0 — the group row above says the
 * group, and the 38px indent ate the title's width (M6); the narrow and
 * wide tiers keep it. The primitive's class rides the selector so the
 * rule outranks the primitive's compact padding by specificity */
.tor-list-row.reg-row.child {
  padding-left: calc(var(--tor-space-2) + 30px + (var(--tor-reg-depth) - 1) * 16px);
}
@media (max-width: 640px) {
  .tor-list-row.reg-row.child {
    padding-left: var(--tor-space-2);
  }
}
/* the facts and the title lift on hover and on the selected band */
.reg-row:hover .fact,
.reg-row.on .fact {
  color: var(--color-text-secondary);
}
/* the j/k cursor: a quiet focus-adjacent mark (never a selection).
 * OUTLINE, not box-shadow: the shared .tor-row-on band carries the
 * status accent in its box-shadow, and a cursor row can be selected
 * too — the two marks must compose, never replace each other */
.reg-row.cursor {
  outline: 1px solid var(--color-focus-ring);
  outline-offset: -1px;
}
/* M7 (unify-defects-runs-anatomy; the reference's RunListRow rule: a
 * minimum, then the wrap): line 1 wraps WHOLE parts. The facts group
 * is sized from its minimum (the first two facts, unbreakable) up to
 * its whole width, dropping whole trailing facts it has no room for:
 * when even the minimum cannot sit beside the status, id and kind
 * chips, the group drops to its own line under line 1 (a third line
 * is fine; a truncated fact is not). It rides the trailing edge with
 * the sparkline (one cluster), on line 1 and on its own line */
.reg-row :deep(.tor-list-row-line:has(> .tor-list-row-meta)) {
  flex-wrap: wrap;
  row-gap: 2px;
}
.reg-row :deep(.tor-list-row-meta) {
  flex: 1 1 auto;
  width: min-content;
  min-width: min-content;
  max-width: max-content;
  margin-left: auto;
  overflow: visible;
}
.reg-row :deep(.tor-list-row-counts) {
  margin-left: 0;
}
/* THE BADGE CHIP (the owner's ask 1: "The ID is not a badge"): the
 * kind chip's own hairline anatomy, mono, nowrap — the chip can never
 * break across lines (the old raw-text id wrapped as "DFC-" /
 * "77MWW3P"); the full id rides the title attribute (the display
 * law's twin). THE SIZE IS THE FLOOR (unify-defects-runs-anatomy, Q1,
 * M2): the registry carries no parity scale, so the id and kind chips
 * read --tor-text-min, 12px at every tier */
.idc {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  line-height: 1.4;
  white-space: nowrap;
}
/* ONE LINE of whole facts: the facts past the room the line leaves wrap
 * onto a second line the box clips (max-height one line), so a fact
 * leaves WHOLE, never ellipsized; the full set rides the row's tooltip.
 * The group's own minimum is its first two facts (.facts-min) */
.facts {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  min-width: min-content;
  max-height: 1.3em;
  overflow: hidden;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  line-height: 1.3;
}
/* the minimum: the first two facts, one unbreakable run */
.facts-min {
  display: inline-flex;
  flex: none;
}
.fact {
  display: inline;
}
.fact + .fact::before,
.facts-min + .fact::before {
  content: '·';
  margin: 0 5px;
  color: var(--color-text-muted);
  opacity: 0.7;
}
/* review fix round 2: the chips' hairline border sits ON the selected
 * band, where light's --color-border-subtle measures nearly identical
 * to the band itself — the selected row lifts both chips to the
 * default border so the badge stays a chip, never a smudge. Sits
 * AFTER the base blocks so the kind chip's own rule keeps first
 * match in any source-text anchor */
.reg-row.on .kind,
.reg-row.on .idc {
  border-color: var(--color-border-default);
}
/* the checkbox slot: fixed width so the titles align whether or not a
 * checkbox renders; revealed on hover/focus-within and once any row
 * is checked (the bulk-select pattern). It sits ABOVE the stretched
 * open verb (z-index 1), like the primitive's actions slot */
.mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  flex: none;
  position: relative;
  z-index: 1;
}
.mark .checkbox {
  accent-color: var(--color-intent-primary-bg);
  opacity: 0;
  pointer-events: none;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.mark .tor-hit-box {
  pointer-events: none;
}
.reg-row:hover .mark .tor-hit-box,
.reg-row:focus-within .mark .tor-hit-box,
.mark .tor-hit-box:has(.checkbox.revealed),
.mark .tor-hit-box:has(.checkbox:focus-visible) {
  pointer-events: auto;
}
.reg-row:hover .mark .checkbox,
.reg-row:focus-within .mark .checkbox,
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
/* P0-1 (the UI review): the overlay's box is LINE 1's icon slot, never
 * the whole row. The status part is its containing block (a flat row's
 * line 1 begins at the 8px indent, where the icon slot begins), so the
 * checkbox lands on the state icon it covers; centred on the ROW it
 * landed on line 2, the title ("☐sertionError" on a phone) */
.reg-row.flat :deep(.tor-list-row-status) {
  position: relative;
}
.reg-row.flat .mark {
  position: absolute;
  left: 0;
  top: 0;
  width: 20px;
  height: 100%;
  z-index: 1;
}
/* the icon hides only while ITS overlay checkbox is showing
 * (selectable rows only; a mute's icon never disappears) */
.reg-row.flat.pick:hover .sicon,
.reg-row.flat.pick:focus-within .sicon,
.reg-row.flat.bulkon .sicon {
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
/* the title slot: the one flexible element of its line (the
 * primitive's), min-width 0 so the ellipsis lives here and nowhere
 * else */
.dname {
  color: var(--color-text-primary);
  font-weight: 500;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.reg-row:hover .dname {
  color: var(--color-link-text);
}
/* m11 (the Opus sweep, dark selection): a SELECTED row's label stays
 * neutral under hover and focus — the link hue is spring green on
 * dark, and a green label on a selected failed row reads "passed"
 * (DESIGN.md: selection is a UI state, never a verdict). The report's
 * tree rows never paint their labels at all; ours keep the hover
 * affordance on UNSELECTED rows only. The shared band + status
 * accent (tor-row-on) already marks the row */
.reg-row.on .dname {
  color: var(--color-text-primary);
}
/* THE STRETCHED OPEN VERB: one button covers the whole row (one click
 * target, one focus ring, the primitive's stretched-link technique
 * from inside the title slot: its containing block is the row, the
 * primitive's positioned root). The box paints nothing; the global
 * focus ring draws around the row through tor-ring-inset. The
 * checkbox overlay (z-index 1) stays its own control above it.
 * SCOPED TO THE LIST ROW (openspec unify-defects-runs-anatomy, M9):
 * unscoped, the rule caught the TABLE row's title button too, whose
 * containing block is the page section, so every title piled at the
 * page's top-left and the Title column read blank at every tier. The
 * table row carries no .reg-row: its .dopen is a plain in-cell button
 * (the .reg rules above) */
.reg-row .dopen {
  position: absolute;
  inset: 0;
  border: 0;
  padding: 0;
  background: none;
  font: inherit;
  cursor: pointer;
}
/* the M10 kind suffix chip: an AUXILIARY mark at the content floor
 * (the registry reads the app scale, Q1: no 11px step licenses it), a
 * quiet hairline chip so a suggestion reads as its kind at a glance */
.kind {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  line-height: 1.4;
  white-space: nowrap;
}
.ovr {
  flex: none;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-min);
}
/* the fallback chip: the same placement laws the override chip
   follows (beside it in reading order), the muted intent — it is a
   provenance mark, not a state */
.ovr.fb {
  color: var(--color-text-secondary);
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
/* review fix round 2 — the facts' droppable tail: the category leaves
 * first (below 520px), the case count next (below 420px); state →
 * count → last-seen always render, and the tooltip carries the full
 * set (the summary). The default 1280 desktop lane is 340px, where
 * five of six rows used to clip mid-glyph */
@container (width < 520px) {
  .f-cat {
    display: none;
  }
}
@container (width < 420px) {
  .f-cases {
    display: none;
  }
}

/* ── the COMPACT row (Block 0 R6 / B0-10, §2.4 defects row): the
 *    title is PRIMARY content: it takes the full second line and
 *    wraps to a second (line-clamped at 2) instead of ellipsizing at
 *    ~20 chars, and the kind chip + override mark flow onto the
 *    title's last line with the occurrence count docked at the
 *    row's foot ("chip + count on line 2"). The state icon keeps its
 *    20px slot centered on line 1 (the primitive centers each line);
 *    the tier literal is the law's (§2.1: only 640/1023 under
 *    web/src). fix-defect-list-ux: the two lines keep their order
 *    (badge + facts / title); line 1 never wraps (a chip must not
 *    break), the title clamps at 2 lines. The HEIGHT is the
 *    primitive's tall variant (44px here) ── */
@media (max-width: 640px) {
  .reg-row :deep(.tor-list-row-line) {
    flex-wrap: nowrap;
  }
  /* NO size step here (unify-defects-runs-anatomy, M2, P5): the facts
   * read --tor-text-min at every tier; the compact rule that dropped
   * .facts to the 11px step is gone */
  .reg-row :deep(.tor-list-row-title) {
    white-space: normal;
  }
  .dname {
    white-space: normal;
    overflow: hidden;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }
}
@media (prefers-reduced-motion: reduce) {
  .mark .checkbox {
    transition: none;
  }
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal):
 * the owner's ask 9 ("similar issues for defect view"): the title
 * clips the FRONT (...long_title: the same rtl/plaintext pair the
 * tree rows use; the kind chip and the counts keep their slots) ══ */
@media (max-width: 640px) {
  .dname {
    direction: rtl;
    text-align: left;
  }
  .end-bidi {
    unicode-bidi: plaintext;
  }
}
</style>
