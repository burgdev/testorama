<script setup lang="ts">
/**
 * MetricsSettingsForm: the project's metrics extraction config (M1
 * Project tab). mode off|auto|strict (what is read from the attached
 * files: off reads nothing; auto finds metrics in CSV and JSON
 * attachments; strict is auto that skips JSON not marked as metrics, and
 * limits no key) + the column list: each dim key is identity (partitions
 * series) or breakdown (annotates points); an unlisted key stays on the
 * points in every mode. The screen says "column" for a dim key.
 *
 * AUTOSAVE (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave"): a standing setting, so every change persists at once
 * with no pending state (no Save button). The mode radios and the class
 * select write on their change; a dim key commits on its change (blur
 * or Enter), never per keystroke; a removal writes. The client's check
 * gates the whole write: a dim with an empty key (a row Add dim just
 * opened, or a key cleared) is never written, the error at the field,
 * the last saved value standing; the write lands on the commit that
 * makes the list valid. A write is silent on success; a refusal shows
 * its error and the rows keep the user's text.
 *
 * THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3): under a
 * finger Remove column stands 44 wide with its height kept (W) and Add
 * column wears the house's band (`tor-hit`); the table stays a table (it
 * fits at 390). At the compact tier the Use select gives way first, down to
 * 168 px at 320, so the table fits a 320 screen (K7, R2).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useWriteQueue } from './autosave'
import type { MetricsSettings } from '@/api/types'

const props = defineProps<{ project: string }>()

const mode = ref<'off' | 'auto' | 'strict'>('off')
const loadedMode = ref<'off' | 'auto' | 'strict'>('off')
/** the editor's rows: {key, class} — a row Add dim opens is empty until
 *  its key commits (an empty key is never written) */
const rows = ref<{ key: string; class: 'identity' | 'breakdown' }[]>([])
const loadedRows = ref('')
const loading = ref(true)
const queue = useWriteQueue()
/** the last refused write's error, shown at the form (the rows keep the user's text) */
const saveError = ref('')

const MODES: { value: 'off' | 'auto' | 'strict'; label: string; hint: string }[] = [
  { value: 'off', label: 'Off', hint: 'Reads no metrics.' },
  { value: 'auto', label: 'Auto', hint: 'Finds metrics in CSV and JSON attachments.' },
  { value: 'strict', label: 'Strict', hint: 'Like Auto, but skips JSON that is not marked as metrics.' },
]

const dirty = () => JSON.stringify({ mode: mode.value, dims: rows.value }) !== loadedRows.value
/** the client's check: every dim key is filled (the gate of the whole write) */
const keyMissing = (i: number): boolean => !(rows.value[i]?.key ?? '').trim()
const dimsValid = computed(() => rows.value.every((r) => r.key.trim()))

async function load() {
  if (!props.project) return
  loading.value = true
  try {
    const res = await api<{ data?: MetricsSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/metrics/settings`)
    const cfg = res.data ?? {}
    mode.value = (cfg.mode as typeof mode.value) ?? 'off'
    loadedMode.value = mode.value
    rows.value = (cfg.dims ?? []).map((d) => ({ key: d.key, class: d.class }))
    loadedRows.value = JSON.stringify({ mode: mode.value, dims: rows.value })
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

/** Add dim opens an empty row: nothing valid to write yet (the row's
 *  field says so); the key's commit writes */
function addRow() {
  rows.value.push({ key: '', class: 'identity' })
}

/** a removal is a change: written when the remaining rows are valid */
function removeRow(i: number) {
  rows.value.splice(i, 1)
  commit()
}

function write(): void {
  const dims = rows.value.filter((r) => r.key.trim())
  if (!dimsValid.value || loading.value || !dirty()) return
  queue.run(async () => {
    saveError.value = ''
    try {
      const res = await api<{ data?: MetricsSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/metrics/settings`, {
        method: 'PUT',
        body: { mode: mode.value, dims },
      })
      const cfg = res.data ?? { mode: mode.value, dims }
      // the snapshot moves to what the server now holds (its answer, else
      // what was sent); the editor's rows stay the user's: a row Add dim
      // opened, or a key typed, while the write was in flight is never
      // replaced under them (the code review, item 4)
      loadedMode.value = (cfg.mode as typeof mode.value) ?? mode.value
      const stored = (cfg.dims ?? dims).map((d) => ({ key: d.key, class: d.class }))
      loadedRows.value = JSON.stringify({ mode: loadedMode.value, dims: stored })
    } catch (err) {
      saveError.value = failText('Metrics settings not saved', err)
    }
  })
}

/** a change of the standing setting: written when the list is valid and something moved */
function commit(): void {
  if (!dimsValid.value || !dirty()) return
  write()
}

/** the mode radios write on their change. The value is read from the
 *  event: this handler runs before v-model's own change listener (the
 *  directive's hook is attached after the props), so `mode` is stale here */
function onModeChange(e: Event): void {
  mode.value = (e.target as HTMLInputElement).value as typeof mode.value
  commit()
}

/** a dim's class pick writes on its change */
function setClass(r: { key: string; class: 'identity' | 'breakdown' }, v: string): void {
  r.class = v as 'identity' | 'breakdown'
  commit()
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="mx-h"
  >
    <div class="head">
      <TorPaneHeader
        :level="2"
        inset="none"
        title="Metrics extraction"
      />
      <p class="hint">
        Which metrics Testorama reads from the files your tests attach.
      </p>
    </div>
    <p
      v-if="saveError"
      class="state bad"
      role="alert"
      data-testid="mx-save-error"
    >
      {{ saveError }}
    </p>

    <fieldset class="modes">
      <legend class="tor-sr">
        Extraction mode
      </legend>
      <label
        v-for="m in MODES"
        :key="m.value"
        class="mode tor-hit"
        :class="{ on: mode === m.value }"
      >
        <input
          v-model="mode"
          type="radio"
          name="metrics-mode"
          :value="m.value"
          :data-testid="`mx-mode-${m.value}`"
          @change="onModeChange"
        >
        <span class="mode-name">{{ m.label }}</span>
        <span class="mode-hint">{{ m.hint }}</span>
      </label>
    </fieldset>

    <table class="tbl">
      <thead>
        <tr>
          <th>Column</th>
          <th>Use</th>
          <th><span class="tor-sr">Remove</span></th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(r, i) in rows"
          :key="i"
        >
          <td>
            <input
              v-model="r.key"
              class="in tor-mono"
              type="text"
              maxlength="128"
              placeholder="Column name"
              :aria-label="`Column ${i + 1}`"
              :aria-invalid="keyMissing(i)"
              @change="commit"
            >
            <small
              v-if="keyMissing(i)"
              class="key-err"
              :data-testid="`mx-dim-error-${i}`"
            >Enter a column name to save this row.</small>
          </td>
          <td>
            <NSelect
              :value="r.class"
              :options="[
                { label: 'Identity: a line per value', value: 'identity' },
                { label: 'Breakdown: a note per point', value: 'breakdown' },
              ]"
              size="small"
              class="use-sel"
              :consistent-menu-width="false"
              :aria-label="`Use of column ${i + 1}`"
              :data-testid="`metric-dim-class-${i}`"
              @update:value="(v: string) => setClass(r, v)"
            />
          </td>
          <td class="rm">
            <button
              class="iconbtn tor-hit"
              type="button"
              aria-label="Remove column"
              @click="removeRow(i)"
            >
              <TorIcon
                name="trash"
                :size="14"
              />
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="actions">
      <button
        class="ghost tor-hit"
        type="button"
        data-testid="mx-add-dim"
        @click="addRow"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Add column
      </button>
    </div>
  </section>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 68ch;
}
.modes {
  border: none;
  margin: 0;
  padding: 0;
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.mode {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-control-bg);
  cursor: pointer;
  min-width: 160px;
}
.mode.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.mode input {
  position: absolute;
  opacity: 0;
}
.mode-name {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
}
.mode.on .mode-name {
  color: var(--color-intent-primary-text);
}
/* S-C3 #8 (audit cluster 2, R0-a): the hint sits INSIDE the mode card
 * (a control fill) — secondary is the fill tier; quietness comes from
 * size, never from muted on a fill */
.mode-hint {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 6px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.in {
  height: 28px;
  width: 100%;
  max-width: 320px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.in:focus {
  border-color: var(--color-focus-ring);
}
.rm {
  width: 32px;
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the Use column's select: the desktop width (an inline style until the
 * compact tier narrowed it: fix-touch-floors-settings, lot 3) */
.use-sel {
  width: 220px;
}
/* the Add dim door's row (the Save that ended it is gone) */
.actions {
  display: flex;
  gap: var(--tor-space-2);
  align-items: center;
}
/* the Add dim door (a plain verb) */
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  cursor: pointer;
}
.ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the empty key's note at the field, and the refused write's line */
.key-err {
  display: block;
  margin-top: 2px;
  font-size: var(--tor-text-xs);
  color: var(--color-intent-danger-text);
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-intent-danger-text);
}
/* THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3): W, 44 wide
 * by its own box, the height kept; the band is tor-hit's (base.css). The
 * floor follows the pointer, so this stands under (pointer: coarse) alone */
@media (pointer: coarse) {
  .iconbtn {
    min-width: 44px;
  }
}
/* THE COMPACT TIER (R2: at 320 the table stood 314 px wide in 296, and the
 * Column input was already at its least width): the Use select gives way
 * first, its longest option notwithstanding, from 220 at 372 down to 168 at
 * 320 (its least usable width, the design's own number); the Column takes
 * what the table has left. No breakpoint: the clamp follows the viewport */
@media (max-width: 640px) {
  .use-sel {
    max-width: clamp(168px, calc(100vw - 152px), 220px);
  }
}
</style>
