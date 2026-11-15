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
 * in tests.
 */
import { computed } from 'vue'
import { NModal } from 'naive-ui'
import TorIcon from '@/components/TorIcon.vue'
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
  <NModal
    :show="show"
    class="tor-import-modal"
    @update:show="(v: boolean) => !v && emit('cancel')"
  >
    <div
      class="dialog"
      role="dialog"
      aria-label="Import preview"
      data-testid="import-preview"
    >
      <header class="dialog-head">
        <h2>Import preview</h2>
        <span
          v-if="diff?.plane"
          class="plane-chip"
        >{{ diff.plane }} plane</span>
        <button
          class="ghost icon"
          type="button"
          aria-label="Close"
          @click="emit('cancel')"
        >
          <TorIcon
            name="x"
            :size="14"
          />
        </button>
      </header>

      <div class="dialog-body">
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

        <table
          v-if="changes.length"
          class="changes"
          data-testid="import-changes"
        >
          <thead>
            <tr>
              <th>Section</th>
              <th>Key</th>
              <th>Op</th>
              <th>Before → after</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(c, i) in changes"
              :key="i"
            >
              <td class="tor-mono">
                {{ c.section }}
              </td>
              <td class="tor-mono">
                {{ c.key || '·' }}
              </td>
              <td>
                <span
                  class="op"
                  :class="c.op"
                >{{ c.op }}</span>
              </td>
              <td class="vals">
                <span class="val before">{{ fmt(c.before) }}</span>
                <span class="arrow">→</span>
                <span class="val after">{{ fmt(c.after) }}</span>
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
              :size="13"
            />
            {{ w }}
          </li>
        </ul>
      </div>

      <footer class="dialog-foot">
        <button
          class="ghost"
          type="button"
          @click="emit('cancel')"
        >
          Cancel
        </button>
        <button
          class="primary"
          type="button"
          :disabled="applying || !changes.length"
          data-testid="import-apply"
          @click="emit('apply')"
        >
          {{ applying ? 'Applying…' : `Apply ${changes.length} change${changes.length === 1 ? '' : 's'}` }}
        </button>
      </footer>
    </div>
  </NModal>
</template>

<style scoped>
.dialog {
  width: min(680px, calc(100vw - 32px));
  max-height: min(80vh, 720px);
  display: flex;
  flex-direction: column;
  border-radius: var(--tor-radius-popover);
  border: 1px solid var(--color-border-default);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dialog-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4) var(--tor-space-5);
  border-bottom: 1px solid var(--color-border-subtle);
}
.dialog-head h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.plane-chip {
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  text-transform: capitalize;
}
.dialog-head .icon {
  margin-left: auto;
}
.dialog-body {
  padding: var(--tor-space-4) var(--tor-space-5);
  overflow-y: auto; /* the dialog scrolls its body, never the page under it */
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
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
.dialog-foot {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-5);
  border-top: 1px solid var(--color-border-subtle);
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
