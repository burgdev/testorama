<script setup lang="ts">
/**
 * GlobalSettingsSection: the Runtime settings section (global plane,
 * add-settings-ux IA): server-wide settings, applied without a restart
 * (environment variables win over these rows). Secret-typed values are
 * stored write-only — shown as configured, never echoed back.
 * Extracted from the retired AdminPlane tab container.
 *
 * Below 1024 the table is ROWS (openspec fix-touch-floors-settings, R1,
 * R2: the first of the three early tables, 746 px wide in a 390 phone):
 * `tor-tbl-rows tor-tbl-rows-early` wears base.css's shared rule, which
 * lays the name and its verb on a first line and each other column on a
 * line with its word. The roles are WRITTEN here (table, rowgroup, row,
 * columnheader, cell): a changed display can drop them, and the head row is
 * hidden from the eye alone. Each cell says which it is (`tor-cell-name`,
 * `tor-cell-fact` with its column's word in `data-word`, `tor-cell-verb`).
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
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
    // ux-overhaul F1: message + guidance through the shared helper
    loadError.value = failText('Runtime settings did not load', err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

function onUpsertEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void upsert()
}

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
    toast.error(failText('Setting not saved', err))
  } finally {
    saving.value = false
  }
}

async function remove(s: GlobalSettingEntry) {
  actingName.value = s.name
  try {
    await api(`/api/v1/settings/${encodeURIComponent(s.name)}`, { method: 'DELETE' })
    await load()
    toast.success(`Setting "${s.name}" deleted`)
  } catch (err) {
    toast.error(failText('Setting not deleted', err))
  } finally {
    actingName.value = ''
    confirmingName.value = ''
  }
}

// --- delete: the house T2 inline confirm (ux-overhaul F4 — no
//     native confirm anywhere); the strip sits in place under the row
const confirmingName = ref('')
const actingName = ref('')

// fix-round MUST 3 (the ConsequenceStrip cancel class): the row trigger
// is v-if'd away while the strip is open, so a cancel dropped focus on
// <body> — capture the triggers by ref and hand focus back after the
// strip unmounts
const rowTriggers = new Map<string, HTMLButtonElement>()
function setRowTrigger(key: string) {
  return (el: unknown) => {
    if (el) rowTriggers.set(key, el as HTMLButtonElement)
    else rowTriggers.delete(key)
  }
}
function cancelConfirm(key: string) {
  confirmingName.value = ''
  void nextTick(() => rowTriggers.get(key)?.focus())
}

/** the strip's consequence sentence (what the delete does) */
function removeCopy(s: GlobalSettingEntry): string {
  return `The setting "${s.name}" returns to its built-in value, or to its environment variable when one is set.`
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="gs-h"
  >
    <div class="head">
      <div>
        <TorPaneHeader
          id="gs-h"
          :level="2"
          inset="none"
          title="Runtime settings"
        />
        <p class="hint">
          Server-wide settings, applied without a restart (environment
          variables win over these rows). Secret-typed values are stored
          write-only: shown as configured, never echoed back.
        </p>
      </div>
    </div>

    <p
      v-if="loading"
      class="state"
      aria-busy="true"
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
      No runtime settings stored: the server runs on its built-ins and environment.
    </p>

    <table
      v-else
      class="tbl tor-tbl-rows tor-tbl-rows-early"
      role="table"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">Name</th>
          <th role="columnheader">Value</th>
          <th role="columnheader">Updated</th>
          <th role="columnheader"><span class="tor-sr">Delete</span></th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="s in entries"
          :key="s.name"
        >
          <tr role="row">
            <td
              class="namecell tor-cell-name"
              role="cell"
            >
              <span class="name tor-mono">{{ s.name }}</span>
              <span
                v-if="s.secret"
                class="chip"
              >write-only</span>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Value"
              role="cell"
            >
              <code
                v-if="s.secret || !s.has_value"
                class="val secret tor-mono"
              >{{ s.secret ? 'configured · never echoed' : 'not set' }}</code>
              <code
                v-else
                class="val tor-mono"
              >{{ s.value }}</code>
            </td>
            <td
              class="upd tor-cell-fact"
              data-word="Updated"
              role="cell"
            >
              {{ relTime(s.updated_at) }} by {{ s.updated_by || 'unknown' }}
            </td>
            <td
              class="rm tor-cell-verb"
              role="cell"
            >
              <button
                v-if="confirmingName !== s.name"
                :ref="setRowTrigger(s.name)"
                class="iconbtn tor-hit"
                type="button"
                :title="`Delete ${s.name}`"
                :aria-label="`Delete ${s.name}`"
                :data-testid="`global-del-${s.name}`"
                :disabled="actingName === s.name"
                @click="confirmingName = s.name"
              >
                <TorIcon
                  name="trash"
                  :size="14"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="confirmingName === s.name"
            class="confirm-row"
            role="row"
          >
            <td
              :colspan="4"
              role="cell"
            >
              <ConsequenceStrip
                :label="`Delete ${s.name}`"
                :copy="removeCopy(s)"
                verb="Delete"
                :busy="actingName === s.name"
                :testid="`global-confirm-${s.name}`"
                :verb-testid="`global-confirm-verb-${s.name}`"
                @confirm="remove(s)"
                @cancel="cancelConfirm(s.name)"
              />
            </td>
          </tr>
        </template>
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
        @keydown.enter="onUpsertEnter"
      >
      <input
        v-model="newValue"
        class="in"
        type="text"
        maxlength="512"
        placeholder="value"
        aria-label="New setting value"
        @keydown.enter="onUpsertEnter"
      >
      <label class="secret-toggle tor-hit">
        <input
          v-model="newSecret"
          type="checkbox"
          :disabled="secretish"
        >
        store write-only
        <span v-if="secretish">(forced: the name looks secret-shaped)</span>
      </label>
      <button
        class="ghost tor-hit"
        type="button"
        :disabled="saving || !newName.trim() || !newValue"
        data-testid="global-upsert"
        @click="upsert"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Save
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
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-intent-danger-text);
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
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
.namecell {
  white-space: nowrap;
}
.name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.chip {
  margin-left: 7px;
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.val {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.val.secret {
  color: var(--color-text-muted);
}
.upd {
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rm {
  width: 36px;
  text-align: right;
}
.confirm-row > td {
  padding: var(--tor-space-1) 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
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
/* the floor under a finger (openspec fix-touch-floors-settings, R3: W):
   the icon stands 44 wide by its box beside nothing to press, its height
   kept; the band is `tor-hit`'s. A fine pointer keeps the 24 px box */
@media (pointer: coarse) {
  .iconbtn {
    min-width: 44px;
    justify-content: center;
  }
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
  font-size: var(--tor-text-xs);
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
</style>
