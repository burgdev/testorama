<script setup lang="ts">
/**
 * AdminPlane: the Admin tab (M1). The global plane: runtime settings
 * (env-locked wins, secret-typed write-only), template variables, and
 * the users-and-groups entry card (the full management surface is the
 * M3 milestone — this entry names it without a dead link).
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/TorIcon.vue'
import TemplateVarsEditor from './TemplateVarsEditor.vue'
import ExportImportCard from './ExportImportCard.vue'
import type { GlobalSettingEntry } from '@/api/types'

const toast = useToastStore()
const entries = ref<GlobalSettingEntry[]>([])
const loading = ref(true)
const loadError = ref('')

const newName = ref('')
const newValue = ref('')
const newSecret = ref(false)
const saving = ref(false)

/** the server forces write-only for token/secret/password-shaped names */
const secretish = computed(() => /token|secret|password|pepper|credential/i.test(newName.value))

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: GlobalSettingEntry[] }>('/api/v1/settings')
    entries.value = res.data ?? []
  } catch (err) {
    loadError.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function upsert() {
  const name = newName.value.trim()
  if (!name || !newValue.value) return
  if (!/^[a-zA-Z0-9._-]+$/.test(name)) {
    toast.error('Setting names are [a-zA-Z0-9._-]')
    return
  }
  saving.value = true
  try {
    await api('/api/v1/settings', {
      method: 'PUT',
      body: { name, value: newValue.value, secret: newSecret.value || secretish.value },
    })
    newName.value = ''
    newValue.value = ''
    newSecret.value = false
    await load()
    toast.success(`Setting "${name}" saved`)
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
  } finally {
    saving.value = false
  }
}

async function remove(s: GlobalSettingEntry) {
  if (!window.confirm(`Delete setting "${s.name}"?`)) return
  try {
    await api(`/api/v1/settings/${encodeURIComponent(s.name)}`, { method: 'DELETE' })
    await load()
    toast.success(`Setting "${s.name}" deleted`)
  } catch (err) {
    toast.error(`Not deleted: ${(err as Error).message}`)
  }
}
</script>

<template>
  <div class="plane">
    <!-- runtime settings (global plane) -->
    <section
      class="card"
      aria-labelledby="gs-h"
    >
      <header class="head">
        <div>
          <h2 id="gs-h">
            Runtime settings
          </h2>
          <p class="hint">
            Server-wide settings, applied without a restart (environment
            variables win over these rows). Secret-typed values are stored
            write-only — shown as configured, never echoed back.
          </p>
        </div>
      </header>

      <p
        v-if="loading"
        class="state"
      >
        Loading settings…
      </p>
      <p
        v-else-if="loadError"
        class="state bad"
        role="alert"
        data-testid="global-error"
      >
        {{ loadError }}
      </p>
      <p
        v-else-if="!entries.length"
        class="state"
      >
        No runtime settings stored — the server runs on its built-ins and environment.
      </p>

      <table
        v-else
        class="tbl"
      >
        <thead>
          <tr>
            <th>Name</th>
            <th>Value</th>
            <th>Updated</th>
            <th><span class="tor-sr">Delete</span></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="s in entries"
            :key="s.name"
          >
            <td class="namecell">
              <span class="name tor-mono">{{ s.name }}</span>
              <span
                v-if="s.secret"
                class="chip"
              >write-only</span>
            </td>
            <td>
              <code
                v-if="s.secret || !s.has_value"
                class="val secret tor-mono"
              >{{ s.secret ? 'configured · never echoed' : 'not set' }}</code>
              <code
                v-else
                class="val tor-mono"
              >{{ s.value }}</code>
            </td>
            <td class="upd">
              {{ relTime(s.updated_at) }} by {{ s.updated_by || 'unknown' }}
            </td>
            <td class="rm">
              <button
                class="iconbtn"
                type="button"
                :title="`Delete ${s.name}`"
                :aria-label="`Delete ${s.name}`"
                :data-testid="`global-del-${s.name}`"
                @click="remove(s)"
              >
                <TorIcon
                  name="trash"
                  :size="13"
                />
              </button>
            </td>
          </tr>
        </tbody>
      </table>

      <div class="addrow">
        <input
          v-model="newName"
          class="in name-in tor-mono"
          type="text"
          maxlength="128"
          placeholder="name"
          aria-label="New setting name"
          @keydown.enter.prevent="upsert"
        >
        <input
          v-model="newValue"
          class="in"
          type="text"
          maxlength="512"
          placeholder="value"
          aria-label="New setting value"
          @keydown.enter.prevent="upsert"
        >
        <label class="secret-toggle">
          <input
            v-model="newSecret"
            type="checkbox"
            :disabled="secretish"
          >
          store write-only
          <span v-if="secretish">(forced — the name looks secret-shaped)</span>
        </label>
        <button
          class="ghost"
          type="button"
          :disabled="saving || !newName.trim() || !newValue"
          data-testid="global-upsert"
          @click="upsert"
        >
          <TorIcon
            name="plus"
            :size="13"
          />
          Save
        </button>
      </div>
    </section>

    <!-- template variables -->
    <TemplateVarsEditor />

    <!-- users & groups entry (the full surface is the M3 milestone):
         dashed placeholder card — intentionally-not-yet, not forgotten -->
    <section
      class="card entrycard"
      aria-labelledby="ug-h"
    >
      <div>
        <h2 id="ug-h">
          Users &amp; groups
        </h2>
        <p class="hint">
          Logins, groups, per-project roles and standing filters — the
          management surface lands later in this milestone's wave
          (<code class="tor-mono">/api/v1/admin/users</code>,
          <code class="tor-mono">/api/v1/admin/groups</code>).
        </p>
      </div>
      <span class="coming">coming in this wave</span>
    </section>

    <ExportImportCard
      export-path="/api/v1/settings/export"
      import-path="/api/v1/settings/import"
      file-base="global"
      plane-label="Global"
      @imported="load"
    />
  </div>
</template>

<style scoped>
.plane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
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
.hint code {
  font-size: 12px;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: 12px;
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
.namecell {
  white-space: nowrap;
}
.name {
  font-size: 13px;
  color: var(--color-text-secondary);
}
.chip {
  margin-left: 7px;
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: 999px;
  font-size: 10px;
  line-height: 16px;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.val {
  font-size: 13px;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.val.secret {
  color: var(--color-text-muted);
}
.upd {
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: 12px;
}
.rm {
  width: 36px;
  text-align: right;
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
.addrow {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  align-items: center;
}
.in {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.in:focus {
  border-color: var(--color-focus-ring);
  outline: none;
}
.name-in {
  width: 180px;
}
.secret-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.secret-toggle input {
  accent-color: var(--color-intent-primary-bg);
}
.secret-toggle span {
  font-size: 12px;
  color: var(--color-text-muted);
}
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ghost:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost:disabled {
  opacity: 0.5;
  cursor: default;
}
.entrycard {
  flex-direction: row;
  align-items: center;
  gap: var(--tor-space-4);
  /* dashed = placeholder semantics (the ExportImportCard convention):
     intentionally-not-yet, visually distinct from live sections */
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
  padding: var(--tor-space-4) var(--tor-space-5);
}
.entrycard > div {
  flex: 1;
}
.coming {
  padding: 2px 10px;
  border: 1px dashed var(--color-border-default);
  border-radius: 999px;
  color: var(--color-text-muted);
  font-size: 11px;
  white-space: nowrap;
}
</style>
