<script setup lang="ts">
/**
 * MetricsSettingsForm: the project's metrics extraction config (M1
 * Project tab). mode off|auto|strict (whether extra metric dims ride
 * ingests) + the dim allowlist: each dim key is identity (partitions
 * series) or breakdown (annotates points).
 */
import { onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import type { MetricsSettings } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const mode = ref<'off' | 'auto' | 'strict'>('off')
const loadedMode = ref<'off' | 'auto' | 'strict'>('off')
/** draft rows: {key, class, _new?} — new empty rows until saved */
const rows = ref<{ key: string; class: 'identity' | 'breakdown' }[]>([])
const loadedRows = ref('')
const loading = ref(true)
const saving = ref(false)

const MODES: { value: 'off' | 'auto' | 'strict'; label: string; hint: string }[] = [
  { value: 'off', label: 'Off', hint: 'No metric dims are extracted from ingests.' },
  { value: 'auto', label: 'Auto', hint: 'Known dims ride the ingest envelope automatically.' },
  { value: 'strict', label: 'Strict', hint: 'Only allowlisted dim keys are accepted.' },
]

const dirty = () => JSON.stringify({ mode: mode.value, dims: rows.value }) !== loadedRows.value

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

function addRow() {
  rows.value.push({ key: '', class: 'identity' })
}

function removeRow(i: number) {
  rows.value.splice(i, 1)
}

async function save() {
  const dims = rows.value.filter((r) => r.key.trim())
  if (dims.length !== rows.value.length) {
    toast.error('Dim keys cannot be empty: remove the empty rows')
    return
  }
  saving.value = true
  try {
    const res = await api<{ data?: MetricsSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/metrics/settings`, {
      method: 'PUT',
      body: { mode: mode.value, dims },
    })
    const cfg = res.data ?? { mode: mode.value, dims }
    mode.value = (cfg.mode as typeof mode.value) ?? mode.value
    rows.value = (cfg.dims ?? []).map((d) => ({ key: d.key, class: d.class }))
    loadedRows.value = JSON.stringify({ mode: mode.value, dims: rows.value })
    toast.success('Metrics extraction saved')
  } catch (err) {
    toast.error(failText('Metrics settings not saved', err))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="mx-h"
  >
    <header class="head">
      <div>
        <h2 id="mx-h">
          Metrics extraction
        </h2>
        <p class="hint">
          Whether metric dims ride ingests, and which dim keys are accepted.
          Identity dims partition series; breakdown dims annotate points.
        </p>
      </div>
    </header>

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
        >
        <span class="mode-name">{{ m.label }}</span>
        <span class="mode-hint">{{ m.hint }}</span>
      </label>
    </fieldset>

    <table class="tbl">
      <thead>
        <tr>
          <th>Dim key</th>
          <th>Class</th>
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
              placeholder="dim key (envelope/CSV column name)"
              :aria-label="`Dim key ${i + 1}`"
            >
          </td>
          <td>
            <NSelect
              :value="r.class"
              :options="[
                { label: 'identity (partitions series)', value: 'identity' },
                { label: 'breakdown (annotates points)', value: 'breakdown' },
              ]"
              size="small"
              style="width: 220px"
              :aria-label="`Dim class ${i + 1}`"
              :data-testid="`metric-dim-class-${i}`"
              @update:value="(v: string) => (r.class = v as 'identity' | 'breakdown')"
            />
          </td>
          <td class="rm">
            <button
              class="iconbtn"
              type="button"
              aria-label="Remove dim"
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
        class="ghost"
        type="button"
        data-testid="mx-add-dim"
        @click="addRow"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Add dim
      </button>
      <span class="spacer" />
      <button
        class="primary"
        type="button"
        :disabled="saving || loading || !dirty()"
        data-testid="mx-save"
        @click="save"
      >
        {{ saving ? 'Saving…' : 'Save' }}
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
.head h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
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
.actions {
  display: flex;
  gap: var(--tor-space-2);
  align-items: center;
}
.spacer {
  flex: 1;
}
.ghost,
.primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 14px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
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
</style>
