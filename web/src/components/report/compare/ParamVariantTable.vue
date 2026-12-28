<script setup lang="ts">
/**
 * ParamVariantTable (openspec fix-compare-unified, opus M3+S2+S5):
 * the ONE parameter-variant table — the matrix compare mode's rail
 * AND the report's Matrix tab render this same component so they
 * cannot drift (S5: the tab is matrix mode's preview).
 *
 * Anatomy (M3, binding): a compact TABLE (rows --tor-lh-table,
 * tabular-nums) — chips cannot line values up for scanning and a
 * dropdown hides them, so neither fits:
 *   - columns = ONLY the parameters that VARY; constants collapse
 *     into one muted "Shared:" caption above the table
 *   - leading cell: the base mark (glyph + text, never hue alone) or
 *     the row's own affordance (the tab's CompareButton)
 *   - trailing cell: duration
 *   - cells that differ from the base read --tor-diff-text on
 *     --tor-diff-bg-subtle — the table previews the parameter diff
 *   - column header click sorts (asc/desc toggle)
 *   - group-by (S2): the grouped column moves to the group header
 *     (status capsules, worst-first); "Compare with base" on a group
 *     header selects the group's first variant
 */
import { computed, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { humanDuration } from '@/lib/format'
import {
  cellDiffers,
  groupVariants,
  matrixColumns,
  type MatrixVariant,
} from './matrixMode'

const props = withDefaults(
  defineProps<{
    variants: MatrixVariant[]
    baseRid: string
    /** the selected target (the shell rail marks it); '' = none */
    targetRid?: string
    /** group rows by one varying param ('' = none) */
    groupBy?: string
    /** per-row label chips (the HistoryKeyPicker columns — S5) */
    labelsOf?: (rid: string) => { key: string; value: string }[]
    /** fix-history-matrix: the base row's mark word — the report's
     *  Matrix tab names it 'current' (the variant being viewed IS the
     *  current version — the owner: 'just clearly highlight the
     *  current/base version'); the compare rail keeps 'base' */
    baseLabel?: 'base' | 'current'
    /** sort: '' (default order) or `param:asc|desc` */
  }>(),
  { targetRid: '', groupBy: '', labelsOf: undefined, baseLabel: 'base' },
)

const emit = defineEmits<{
  select: [rid: string]
  'set-base': [rid: string]
}>()

const cols = computed(() => matrixColumns(props.variants))
/** the table's param columns: the varying set minus the grouped one */
const tableCols = computed(() => cols.value.varying.filter((c) => c !== props.groupBy))
const base = computed(() => props.variants.find((v) => v.rid === props.baseRid))

// --- sorting (column header click, asc/desc toggle) --------------------------------

const sortKey = ref('')
const sortDir = ref<'asc' | 'desc'>('asc')

function toggleSort(param: string) {
  if (sortKey.value === param) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = param
    sortDir.value = 'asc'
  }
}

function sorted(rows: MatrixVariant[]): MatrixVariant[] {
  if (!sortKey.value) return rows
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...rows].sort((a, b) => ((a.params[sortKey.value] ?? '') < (b.params[sortKey.value] ?? '') ? -1 : 1) * dir)
}

// --- grouping (S2) ------------------------------------------------------------------

interface RenderedGroup {
  value: string
  rows: MatrixVariant[]
  capsules: { status: string; count: number }[]
}

const groups = computed<RenderedGroup[] | null>(() => {
  if (!props.groupBy || !cols.value.varying.includes(props.groupBy)) return null
  return groupVariants(props.variants, props.groupBy).map((g) => {
    const byStatus = new Map<string, number>()
    for (const r of g.rows) byStatus.set(r.status, (byStatus.get(r.status) ?? 0) + 1)
    const rank = (s: string): number => (s === 'failed' ? 0 : s === 'broken' ? 1 : s === 'unknown' ? 2 : s === 'skipped' ? 3 : 4)
    return {
      value: g.value,
      rows: sorted(g.rows),
      capsules: [...byStatus.entries()].map(([status, count]) => ({ status, count })).sort((a, b) => rank(a.status) - rank(b.status)),
    }
  })
})

/** the flat render order when no grouping is on */
const flatRows = computed(() => sorted(props.variants))

function onRowClick(v: MatrixVariant, e: Event) {
  // "Set as base" and links inside the row own their clicks
  const t = e.target as HTMLElement
  if (t.closest('button,a,[data-stop]')) return
  emit('select', v.rid)
}
</script>

<template>
  <div
    class="pvt"
    data-testid="param-variant-table"
  >
    <!-- the Shared caption: constants collapse, one muted line (M3) -->
    <p
      v-if="cols.shared.length"
      class="pvt-shared"
      data-testid="pvt-shared"
      :title="cols.shared.map((s) => `${s.name}=${s.value}`).join(' · ')"
    >
      Shared: <span class="tor-mono">{{ cols.shared.map((s) => `${s.name}=${s.value}`).join(' · ') }}</span>
    </p>

    <table class="pvt-table">
      <thead>
        <tr>
          <th class="pvt-h pvt-h-lead">
            <span class="sr-only">Compare</span>
          </th>
          <th class="pvt-h pvt-h-status">
            <span class="sr-only">Status</span>
          </th>
          <th
            v-for="c in tableCols"
            :key="c"
            class="pvt-h pvt-h-param"
            :aria-sort="sortKey === c ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none'"
          >
            <button
              type="button"
              class="pvt-sort"
              :data-testid="`pvt-sort-${c}`"
              :title="`Sort by ${c}`"
              @click="toggleSort(c)"
            >
              <span class="tor-mono">{{ c }}</span>
              <span
                class="pvt-sort-arrow"
                :class="{ on: sortKey === c, desc: sortKey === c && sortDir === 'desc' }"
                aria-hidden="true"
              >↑</span>
            </button>
          </th>
          <th class="pvt-h pvt-h-dur">
            <span class="sr-only">Duration</span>
          </th>
        </tr>
      </thead>

      <!-- grouped: one tbody per group, the grouped column's value in
           the group header (S2) -->
      <template v-if="groups">
        <tbody
          v-for="g in groups"
          :key="g.value || '(none)'"
          class="pvt-group"
          :data-testid="`pvt-group-${g.value || 'none'}`"
        >
          <tr class="pvt-grouph">
            <td
              :colspan="tableCols.length + 3"
              class="pvt-grouph-cell"
            >
              <span class="pvt-grouph-name tor-mono">{{ groupBy }}={{ g.value || '∅' }}</span>
              <span
                v-for="cap in g.capsules"
                :key="cap.status"
                class="pvt-cap"
                :data-status="cap.status"
              >{{ cap.status }} {{ cap.count }}</span>
              <button
                type="button"
                class="pvt-grouph-cmp"
                data-testid="pvt-group-compare"
                title="Jump to this group's first variant"
                @click="emit('select', g.rows[0].rid)"
              >
                Compare with base
              </button>
            </td>
          </tr>
          <tr
            v-for="v in g.rows"
            :key="v.rid"
            class="pvt-row tor-ring-inset"
            :class="{ target: v.rid === targetRid, base: v.rid === baseRid }"
            :data-testid="`pvt-row-${v.rid}`"
            tabindex="0"
            @click="onRowClick(v, $event)"
            @keydown.enter.prevent="onRowClick(v, $event)"
          >
            <td class="pvt-c pvt-c-lead">
              <span
                v-if="v.rid === baseRid"
                class="pvt-base"
                :title="baseLabel === 'current' ? 'The current version — the variant being viewed; the other rows compare against it' : 'Comparison base: the other rows compare against this variant'"
                data-testid="pvt-base-mark"
              >{{ baseLabel }}</span>
              <button
                v-else
                type="button"
                class="pvt-setbase"
                title="Set this variant as the base"
                :data-testid="`pvt-setbase-${v.rid}`"
                @click.stop="emit('set-base', v.rid)"
              >
                Set as base
              </button>
              <slot
                name="lead"
                :variant="v"
                :is-base="v.rid === baseRid"
              />
              <span
                v-if="labelsOf"
                class="pvt-labels"
              >
                <span
                  v-for="l in labelsOf(v.rid)"
                  :key="l.key"
                  class="pvt-label"
                >{{ l.key }}={{ l.value }}</span>
              </span>
            </td>
            <td class="pvt-c pvt-c-status">
              <PreactIsland
                :comp="TreeItemIcon"
                :island-props="{ status: v.status }"
              />
            </td>
            <td
              v-for="c in tableCols"
              :key="c"
              class="pvt-c pvt-c-param"
              :class="{ differs: cellDiffers(base, v, c) }"
            >
              <span class="tor-mono">{{ v.params[c] ?? '∅' }}</span>
            </td>
            <td class="pvt-c pvt-c-dur tor-nums">
              {{ humanDuration(v.duration) }}
            </td>
          </tr>
        </tbody>
      </template>

      <!-- flat: one tbody -->
      <tbody v-else>
        <tr
          v-for="v in flatRows"
          :key="v.rid"
          class="pvt-row tor-ring-inset"
          :class="{ target: v.rid === targetRid, base: v.rid === baseRid }"
          :data-testid="`pvt-row-${v.rid}`"
          tabindex="0"
          @click="onRowClick(v, $event)"
          @keydown.enter.prevent="onRowClick(v, $event)"
        >
          <td class="pvt-c pvt-c-lead">
            <span
              v-if="v.rid === baseRid"
              class="pvt-base"
              :title="baseLabel === 'current' ? 'The current version — the variant being viewed; the other rows compare against it' : 'Comparison base: the other rows compare against this variant'"
              data-testid="pvt-base-mark"
            >{{ baseLabel }}</span>
            <button
              v-else
              type="button"
              class="pvt-setbase"
              title="Set this variant as the base"
              :data-testid="`pvt-setbase-${v.rid}`"
              @click.stop="emit('set-base', v.rid)"
            >
              Set as base
            </button>
            <slot
              name="lead"
              :variant="v"
              :is-base="v.rid === baseRid"
            />
            <span
              v-if="labelsOf"
              class="pvt-labels"
            >
              <span
                v-for="l in labelsOf(v.rid)"
                :key="l.key"
                class="pvt-label"
              >{{ l.key }}={{ l.value }}</span>
            </span>
          </td>
          <td class="pvt-c pvt-c-status">
            <PreactIsland
              :comp="TreeItemIcon"
              :island-props="{ status: v.status }"
            />
          </td>
          <td
            v-for="c in tableCols"
            :key="c"
            class="pvt-c pvt-c-param"
            :class="{ differs: cellDiffers(base, v, c) }"
          >
            <span class="tor-mono">{{ v.params[c] ?? '∅' }}</span>
          </td>
          <td class="pvt-c pvt-c-dur tor-nums">
            {{ humanDuration(v.duration) }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.pvt {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.pvt-shared {
  margin: 0;
  padding: 0 var(--tor-space-2);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pvt-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
  table-layout: auto;
}
.pvt-h {
  position: sticky;
  top: 0;
  z-index: 1;
  padding: 4px var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  text-align: left;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  white-space: nowrap;
}
.pvt-h-lead {
  width: 24px;
}
.pvt-h-status {
  width: 26px;
}
.pvt-h-dur {
  width: 64px;
}
.pvt-sort {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 0;
  padding: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  /* the S6 fix round: the header cell's caps tracking spelled as the
   * token (the L13 law reads no `inherit` — the th's own
   * --tor-tracking-caps is the value this button renders) */
  letter-spacing: var(--tor-tracking-caps);
  cursor: pointer;
}
.pvt-sort:hover {
  color: var(--color-text-primary);
}
.pvt-sort-arrow {
  visibility: hidden;
  color: var(--color-text-muted);
}
.pvt-sort-arrow.on {
  visibility: visible;
}
.pvt-sort-arrow.on.desc {
  transform: rotate(180deg);
  display: inline-block;
}
.pvt-row {
  line-height: var(--tor-lh-table);
  cursor: pointer;
}
.pvt-row:hover {
  background: var(--color-row-bg-hover, var(--color-control-bg-hover));
}
.pvt-row.target {
  background: var(--color-accent-bg-subtle);
}
/* fix-history-matrix: the base/current row is CLEARLY the current
 * version (owner ruling) — row emphasis beyond the quiet mark: the
 * selected-row law's tint + an inset accent edge, readable with or
 * without color (the chip text carries the meaning). Placed after
 * :hover so the emphasis survives the row hover. */
.pvt-row.base {
  background: var(--tor-row-selected);
  box-shadow: inset 2px 0 0 var(--color-accent-border);
}
.pvt-c {
  padding: 3px var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  white-space: nowrap;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  vertical-align: middle;
}
.pvt-c-param {
  font-variant-numeric: tabular-nums;
}
/* the diff preview (M3): cells differing from the base carry the
 * golden-amber data mark — never a status hue */
.pvt-c-param.differs {
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
}
/* fix-contrast-sites-3: on the TARGET row a differing cell's VALUE reads the
 * primary tier over the mark's own wash and radius. The mark's wash stacks on
 * the row's accent fill (a fill at rest, through the bound `target` key),
 * and the data mark's ink read 4.40:1 light over the matrix rail and 4.42:1
 * over the base menu (6.32:1 and 5.76:1 dark); the primary tier reads
 * 12.40:1 and 12.46:1 light, 8.24:1 and 7.51:1 dark. The wash and the radius
 * carry the mark on the filled row; every other row's differing cells keep
 * the mark's ink (the data mark's grammar unchanged on plain rows). The base
 * row never differs and is never the target */
.pvt-row.target .pvt-c-param.differs {
  color: var(--color-text-primary);
}
/* S-C3 #2 (audit cluster 2, R0-a): the duration cells read on the
 * hover/target row FILLS (row-bg-hover = the control family) —
 * muted on a fill is banned (L21); secondary holds 5.48+ light and
 * 5.07+ dark on every measured composite */
.pvt-c-dur {
  color: var(--color-text-secondary);
  text-align: right;
}
.pvt-c-lead {
  white-space: nowrap;
}
/* the base mark (fix-history-matrix rework): a filled chip — accent
 * border + subtle tint + the ACTIVE accent text (S-C3 #2's dark
 * half, audit cluster 2 R0-d: the text token is nav-item-text-active
 * — teal-700 light / spring-400 dark, 5.14+ on the tint composite;
 * intent-primary-text keeps spring-500 on dark and measured 4.35),
 * the WORD carrying the meaning (never hue alone); the old gray dot
 * read as nothing */
.pvt-base {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0 7px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  line-height: 16px;
  white-space: nowrap;
}
/* "Set as base": quiet until the row hovers/focuses (M1) */
.pvt-setbase {
  border: 0;
  padding: 1px 6px;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
  visibility: hidden;
}
.pvt-row:hover .pvt-setbase,
.pvt-row:focus-within .pvt-setbase {
  visibility: visible;
}
.pvt-setbase:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* fix-contrast-sites-3: the verb is a muted word under the TARGET row's
 * fill, and that fill arrives AT REST through the bound `target` key — the
 * muted-on-fill law's plain case (L21), which steps the word whatever the
 * composite. The per-file scanner misses the site only through the verb's
 * own `background: none` (a transparent ground the row's fill shows
 * through), so the step is written here by hand. TWO rules, in this order.
 * The at-rest step reads the secondary tier: 6.98:1 light and 6.96:1 dark
 * over the matrix rail, 7.02:1 and 6.29:1 over the base menu, where the
 * muted tier read 5.20:1 and 5.60:1, 5.22:1 and 5.07:1. Then the verb's own
 * hover KEEPS the primary tier on its own wash: 11.17:1 light and 6.36:1
 * dark over the rail, 11.23:1 and 5.84:1 over the base menu. The second
 * rule is owed beside the first: alone, the at-rest step (three classes)
 * outranks the verb's own hover rule (two), and the verb's box would read
 * the secondary ink on its hover wash — 5.51:1 light and 4.10:1 dark over
 * the rail, 5.54:1 and 3.76:1 over the base menu: under AA in dark. The
 * PLAIN row's hover keeps the muted tier: its wash is the package's own,
 * outside the law's fill family */
.pvt-row.target .pvt-setbase {
  color: var(--color-text-secondary);
}
.pvt-row.target .pvt-setbase:hover {
  color: var(--color-text-primary);
}
/* group headers (S2): the grouped param's value + status capsules,
   worst-first — the ChangeList/CaseRunGroups group grammar */
.pvt-grouph-cell {
  padding: 4px var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  white-space: nowrap;
}
.pvt-grouph-name {
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.pvt-cap {
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  color: var(--color-text-secondary);
}
.pvt-cap[data-status='failed'] {
  color: var(--color-status-failed-text);
  border-color: var(--color-status-failed-border);
}
.pvt-cap[data-status='broken'] {
  color: var(--color-status-broken-text);
  border-color: var(--color-status-broken-border);
}
.pvt-cap[data-status='passed'] {
  color: var(--color-status-passed-text);
  border-color: var(--color-status-passed-border);
}
.pvt-cap[data-status='skipped'] {
  color: var(--color-status-skipped-text);
  border-color: var(--color-status-skipped-border);
}
.pvt-grouph-cmp {
  margin-left: auto;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  padding: 1px 8px;
  cursor: pointer;
}
.pvt-grouph-cmp:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pvt-label {
  margin-left: 6px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
/* fix-l21-muted-words-on-class-fills: the target row's quiet words (the
 * variant labels) read the SECONDARY text tier on the row's fill, at rest and
 * on hover: the muted-on-fill law (L21) applied at a site its landed scanner
 * cannot see (the row's fill arrives through a :class binding). ONE rule for
 * the grouped and the flat rows, the matrix rail and the base menu alike.
 * On the accent fill the muted tier reads 5.60:1 dark and 5.20:1 light over
 * the rail's raised surface, 5.07:1 dark and 5.22:1 light over the base
 * menu's overlay; the secondary tier reads 6.96:1 / 6.98:1 and 6.29:1 /
 * 7.02:1. On the hovered row's fill (the control family) over the rail the
 * muted tier reads 4.05:1 dark and 4.72:1 light, the secondary 5.03:1 dark
 * and 6.34:1 light (the contrast gate's measures). The higher specificity
 * wins whatever the order */
/* fix-compare-base-row-tint-contrast: the BASE row's labels join the same
 * step-up AT REST (the third part). The base row's fill is the selected
 * tint --tor-row-selected, a non-activation emphasis band OUTSIDE the
 * muted-on-fill law's fill family (the tint stays a token of its own, its
 * values as ruled: teal-600 at 20 percent light, the neutral raised-over-text
 * mix dark), so the law's letter governs the row here, not its scanner. On
 * the tint the muted tier reads UNDER AA in the light theme at every
 * placement: 4.46:1 over the rail's raised surface, 4.48:1 over the base
 * menu's overlay, 4.28:1 over the report pane's primary surface; the
 * secondary tier reads 5.99:1 / 6.02:1 / 5.75:1 light and 6.04:1 dark as
 * the browser paints it (5.64:1 by the contrast gate's sRGB blend). No
 * label renders on any base row at the tip: the rail and the base menu
 * pass no labels-of slot, and the report's Matrix tab, which passes one,
 * drops the viewed variant from its rows, so the base's doc never loads
 * and its lead cell stays chipless. The part moves no pixel today and
 * governs the labels the day they render; the hover part above already
 * covers the pointer */
.pvt-row:hover .pvt-label,
.pvt-row.target .pvt-label,
.pvt-row.base .pvt-label {
  color: var(--color-text-secondary);
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}
/* fix-touch-floors, lot 2 (R10, X): a variant's row is a control */
@media (pointer: coarse) {
  .pvt-row {
    height: 44px;
  }
}
</style>
