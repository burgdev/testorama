<script setup lang="ts">
/**
 * ImportPreviewDialog: the preview-diff step of every plane's import
 * (M1). POST /settings/import with apply:false returns the ImportDiff —
 * counts per section (flat "section.op" keys), per-change rows with
 * before → after, warnings for what apply will SKIP (locked, secret-
 * shaped). Apply is a second, explicit POST with apply:true — the dialog
 * never applies implicitly.
 *
 * Reused by all three planes via ExportImportCard; also mounted directly
 * in tests. S7: rides TorDialog (the layer stack owns Esc, focus, the
 * inert set and the mask; the shell's header/footer/role come with the
 * primitive — the plane chip moved into the body top).
 */
import { computed } from 'vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import type { ImportDiff } from '@/api/types'

const props = defineProps<{
  show: boolean
  diff: ImportDiff | null
  /** busy state for the Apply click (the second POST) */
  applying?: boolean
}>()

const emit = defineEmits<{ apply: []; cancel: [] }>()

interface SectionRow {
  section: string
  add: number
  update: number
  keep: number
}

/** counts arrive FLAT ("settings.add": 2) — group them per section */
const sectionRows = computed<SectionRow[]>(() => {
  const counts = props.diff?.counts ?? {}
  const sections = new Map<string, SectionRow>()
  for (const [k, n] of Object.entries(counts)) {
    const dot = k.lastIndexOf('.')
    if (dot < 1) continue
    const section = k.slice(0, dot)
    const op = k.slice(dot + 1)
    if (!['add', 'update', 'keep'].includes(op)) continue
    const row = sections.get(section) ?? { section, add: 0, update: 0, keep: 0 }
    row[op as 'add' | 'update' | 'keep'] = (row[op as 'add' | 'update' | 'keep'] ?? 0) + n
    sections.set(section, row)
  }
  return [...sections.values()].sort((a, b) => a.section.localeCompare(b.section))
})

const changes = computed(() => props.diff?.changes ?? [])
const warnings = computed(() => props.diff?.warnings ?? [])

/** the muted empty-value marker: the middot the counts cells already
 *  use — never an em dash (banned in UI copy) */
function fmt(v: unknown): string {
  if (v === undefined || v === null) return '·'
  if (typeof v === 'string') return v
  return JSON.stringify(v)
}
</script>

<template>
  <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
  <TorDialog transient :open="show"
             title="Import preview"
             :width="680"
             data-testid="import-preview"
             @update:open="(v: boolean) => !v && emit('cancel')"
  >
    <div class="body">
      <p
        v-if="diff?.plane"
        class="plane-chip"
      >
        {{ diff.plane }} plane
      </p>

      <p
        v-if="!changes.length"
        class="empty"
      >
        Nothing changes: the document matches what is already stored.
      </p>

      <table
        v-if="sectionRows.length"
        class="counts"
        data-testid="import-counts"
      >
        <thead>
          <tr>
            <th>Section</th>
            <th class="tor-nums">
              Add
            </th>
            <th class="tor-nums">
              Update
            </th>
            <th class="tor-nums">
              Keep
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="row in sectionRows"
            :key="row.section"
          >
            <td class="tor-mono">
              {{ row.section }}
            </td>
            <td class="tor-nums">
              {{ row.add || '·' }}
            </td>
            <td class="tor-nums">
              {{ row.update || '·' }}
            </td>
            <td class="tor-nums keep">
              {{ row.keep || '·' }}
            </td>
          </tr>
        </tbody>
      </table>

      <!-- rows at 640 and below (base.css, openspec fix-touch-floors-settings):
           the key is the name, the op stands at its right; the roles are
           written, since the rows change the display -->
      <table
        v-if="changes.length"
        class="changes tor-tbl-rows"
        role="table"
        data-testid="import-changes"
      >
        <thead role="rowgroup">
          <tr role="row">
            <th role="columnheader">
              Section
            </th>
            <th role="columnheader">
              Key
            </th>
            <th role="columnheader">
              Op
            </th>
            <th role="columnheader">
              Before → after
            </th>
          </tr>
        </thead>
        <tbody role="rowgroup">
          <tr
            v-for="(c, i) in changes"
            :key="i"
            role="row"
          >
            <td
              class="tor-mono tor-cell-fact"
              role="cell"
              data-word="Section"
            >
              {{ c.section }}
            </td>
            <td
              class="tor-mono tor-cell-name"
              role="cell"
            >
              {{ c.key || '·' }}
            </td>
            <td
              class="tor-cell-verb"
              role="cell"
            >
              <span
                class="op"
                :class="c.op"
              >{{ c.op }}</span>
            </td>
            <td
              class="tor-cell-fact vals"
              role="cell"
              data-word="Before → after"
            >
              <span class="pair">
                <span class="val before">{{ fmt(c.before) }}</span>
                <span class="arrow">→</span>
                <span class="val after">{{ fmt(c.after) }}</span>
              </span>
            </td>
          </tr>
        </tbody>
      </table>

      <ul
        v-if="warnings.length"
        class="warnings"
        data-testid="import-warnings"
      >
        <li
          v-for="(w, i) in warnings"
          :key="i"
        >
          <TorIcon
            name="alert"
            :size="14"
          />
          {{ w }}
        </li>
      </ul>
    </div>

    <template #footer>
      <button
        class="ghost tor-hit"
        type="button"
        data-testid="import-cancel"
        @click="emit('cancel')"
      >
        Cancel
      </button>
      <button
        class="primary tor-hit"
        type="button"
        :disabled="applying || !changes.length"
        data-testid="import-apply"
        @click="emit('apply')"
      >
        {{ applying ? 'Applying…' : `Apply ${changes.length} change${changes.length === 1 ? '' : 's'}` }}
      </button>
    </template>
  </TorDialog>
</template>

<style scoped>
.body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.plane-chip {
  margin: 0;
  align-self: flex-start;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  /* audit cluster 2 (R0-a): a chip on a control fill — secondary is
   * the fill tier (L21) */
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  text-transform: capitalize;
}
.empty {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  padding: 4px 10px 4px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 5px 10px 5px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: top;
}
th.tor-nums,
td.tor-nums {
  text-align: right;
}
td.keep {
  color: var(--color-text-muted);
}
.counts td {
  border-bottom: none;
  padding-bottom: 2px;
}
.counts {
  margin-bottom: -4px;
}
.op {
  display: inline-block;
  padding: 0 7px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 18px;
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
/* the add/update op marks are DATA marks of the diff (like git's +/~),
 * not test-result statuses: per the intent law they read the intent
 * success/warning set, never the status ramps (E fix round, review
 * minor #2 — no dedicated diff-mark token exists; styles are landed,
 * so the intent set is reused by dispatch ruling) */
.op.add {
  border-color: var(--color-intent-success-border);
  background: var(--color-intent-success-bg-subtle);
  color: var(--color-intent-success-text);
}
.op.update {
  border-color: var(--color-intent-warning-border);
  background: var(--color-intent-warning-bg-subtle);
  color: var(--color-intent-warning-text);
}
.vals {
  display: flex;
  gap: 6px;
  align-items: baseline;
  min-width: 0;
}
/* the pair's wrapper draws no box in the table: the cell's own flex line
   holds the three, as before (a mouse sees no pixel move). In a row (640
   and below, base.css) it is the value's lane beside the column's word, and
   a long pair takes a second line under the first (openspec
   fix-touch-floors-settings, R1) */
.pair {
  display: contents;
}
/* under a finger ABOVE the tier the changes stay a table and base.css stands
   its rows at 45: a LEAST height on a cell, a HARD one on a td laid out as a
   flex box (lot 2's review, F1: the same mechanism; lot 5's, F1: a value of
   two lines stood 45 with its last line on the hairline, one of three ran
   into the next row). So there the value cell is a cell again and the
   wrapper carries the flex line; under a mouse the boxes are the base's
   (D1) (M48) */
@media (pointer: coarse) and (min-width: 641px) {
  .vals {
    display: table-cell;
  }
  .pair {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: baseline;
  }
}
@media (max-width: 640px) {
  .pair {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: baseline;
  }
}
.val {
  overflow-wrap: anywhere;
  max-width: 220px;
}
.val.before {
  color: var(--color-text-muted);
  text-decoration: line-through;
}
.val.after {
  color: var(--color-text-primary);
}
.arrow {
  color: var(--color-text-muted);
}
.warnings {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.warnings li {
  display: flex;
  gap: 7px;
  align-items: flex-start;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-warning-text);
}
.warnings li :deep(svg) {
  flex: none;
  margin-top: 2px;
}
.primary,
.ghost {
  height: 30px;
  padding: 0 14px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.primary:disabled {
  opacity: 0.55;
  cursor: default;
}
.ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
</style>
