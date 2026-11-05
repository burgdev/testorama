<script setup lang="ts">
/**
 * UserPlane: the User tab (M1). Own preferences (the user plane of the
 * settings model — server-side per principal), appearance + connection
 * (the per-BROWSER controls that predate the plane model: theme mode,
 * API key in localStorage — behavior unchanged, relocated here), and
 * personal access tokens.
 *
 * auth=none honesty: the PAT surface answers 503 login-unavailable in
 * none mode — that renders as the quiet guidance state, not an error
 * wall (a real-auth server shows the full mint/revoke flow).
 */
import { computed, onMounted, ref } from 'vue'
import { NSelect } from 'naive-ui'
import { api, storedKey, storeKey } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import type { ThemeMode } from '@/composables/useTheme'
import TorIcon from '@/components/TorIcon.vue'
import { StringEditor, ColumnsEditor } from './KvEditors'
import MySessions from './MySessions.vue'
import ExportImportCard from './ExportImportCard.vue'
import type { SettingsEntry } from '@/api/types'

const props = defineProps<{ themeMode: ThemeMode }>()
defineEmits<{ 'set-theme': [mode: ThemeMode] }>()

const toast = useToastStore()

const THEMES: { value: ThemeMode; label: string }[] = [
  { value: 'system', label: 'Follow system' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

// ── my preferences (the user plane KV) ────────────────────────────────
// ONE SOURCE (ux-overhaul P1-8): default_group_by is GONE from the KV
// planes — it duplicated Report defaults in a second vocabulary
// ('suite' vs 'Packages') while no report surface read it. Report
// defaults owns the concept. P2 adds: the 'theme' pref row is gone too
// — the theme is a LOCAL setting (Appearance above + the topbar toggle
// apply it from this browser; nothing on the wire reads the pref), so
// the row was a fourth theme control that changed nothing.
// One control per column: every enum key is a select, table_columns the
// one list editor.
const prefs = ref<SettingsEntry[]>([])
const prefsLoading = ref(true)
const prefsError = ref('')

const PREF_ROWS: { key: string; label: string; kind: 'density' | 'project' | 'columns' }[] = [
  { key: 'density', label: 'Table density', kind: 'density' },
  { key: 'table_columns', label: 'Table columns', kind: 'columns' },
  { key: 'default_project', label: 'Default project', kind: 'project' },
]

const DENSITY_PREF_OPTIONS = ['comfortable', 'compact'].map((v) => ({ label: v, value: v }))
/** default_project's vocabulary: the real project list, never free text */
const projectOptions = ref<{ label: string; value: string }[]>([])

async function loadProjectOptions() {
  try {
    const env = await api<{ data: { id: string; name?: string }[] }>('/api/v1/projects', { params: { limit: 100 } })
    projectOptions.value = (env.data ?? []).map((p) => ({ label: p.name || p.id, value: p.id }))
  } catch {
    projectOptions.value = [] // the pref still renders — pickable when the list lands
  }
}

async function loadPrefs() {
  prefsLoading.value = true
  prefsError.value = ''
  try {
    const res = await api<{ data: SettingsEntry[] }>('/api/v1/me/prefs')
    prefs.value = res.data ?? []
  } catch (err) {
    prefsError.value = (err as Error).message
  } finally {
    prefsLoading.value = false
  }
}

onMounted(() => {
  void loadPrefs()
  void loadProjectOptions()
})

const prefByKey = computed(() => {
  const m = new Map<string, SettingsEntry>()
  for (const e of prefs.value) m.set(e.key, e)
  return m
})

/** known-but-unset prefs: rows with an "unset" chip; unknown keys: raw list */
const extraPrefs = computed(() => prefs.value.filter((e) => !PREF_ROWS.some((r) => r.key === e.key)))

async function savePref(key: string, value: unknown) {
  try {
    const res = await api<{ data: SettingsEntry[] }>('/api/v1/me/prefs', {
      method: 'PUT',
      body: { values: { [key]: value } },
    })
    prefs.value = res.data ?? prefs.value
    toast.success(`Preference "${key}" saved`)
  } catch (err) {
    toast.error(`"${key}" not saved: ${(err as Error).message}`)
    await loadPrefs()
  }
}

async function clearPref(key: string) {
  try {
    await api(`/api/v1/me/prefs/${encodeURIComponent(key)}`, { method: 'DELETE' })
    await loadPrefs()
    toast.success(`Preference "${key}" cleared`)
  } catch (err) {
    toast.error(`"${key}" not cleared: ${(err as Error).message}`)
  }
}

/** a pref select's change: null (cleared) deletes the pref, a value
 *  saves it — one seam for both directions */
function setEnumPref(key: string, v: string | null) {
  if (v === null) void clearPref(key)
  else void savePref(key, v)
}

// ── connection: the browser API key (unchanged legacy behavior) ───────
const keyInput = ref(storedKey())
const reveal = ref(false)
const testing = ref(false)
const testResult = ref<{ ok: boolean; text: string } | null>(null)

function saveKey() {
  storeKey(keyInput.value.trim())
  toast.success(keyInput.value.trim() ? 'API key saved' : 'API key cleared')
  testResult.value = null
  window.dispatchEvent(new CustomEvent('tor:keychange'))
}

async function testKey() {
  testing.value = true
  testResult.value = null
  const hadKey = storedKey()
  storeKey(keyInput.value.trim())
  try {
    await api('/api/v1/projects', { params: { limit: 1 } })
    testResult.value = { ok: true, text: hadKey || keyInput.value ? 'Key accepted (200).' : 'Anonymous access works (auth disabled).' }
  } catch (err) {
    testResult.value = { ok: false, text: `${(err as Error).message}` }
  } finally {
    storeKey(hadKey)
    testing.value = false
  }
}
</script>

<template>
  <div class="plane">
    <!-- appearance (the browser theme, pre-plane-model) -->
    <section
      class="card"
      aria-labelledby="ap-h"
    >
      <header class="head">
        <div>
          <h2 id="ap-h">
            Appearance
          </h2>
          <p class="hint">
            This browser's theme: stored locally, applied instantly.
          </p>
        </div>
      </header>
      <div
        class="themerow"
        role="radiogroup"
        aria-label="Theme"
      >
        <button
          v-for="t in THEMES"
          :key="t.value"
          class="theme-opt"
          type="button"
          role="radio"
          :aria-checked="props.themeMode === t.value"
          :class="{ on: props.themeMode === t.value }"
          @click="$emit('set-theme', t.value)"
        >
          <TorIcon
            :name="t.value === 'system' ? 'monitor' : t.value === 'light' ? 'sun' : 'moon'"
            :size="14"
          />
          {{ t.label }}
        </button>
      </div>
    </section>

    <!-- connection: browser API key -->
    <section
      class="card"
      aria-labelledby="conn-h"
    >
      <header class="head">
        <div>
          <h2 id="conn-h">
            Connection
          </h2>
          <p class="hint">
            The browser talks to the server with a project or admin key
            (Authorization: Bearer). Demo servers run with auth disabled and
            need no key.
          </p>
        </div>
      </header>
      <div class="keyrow">
        <input
          v-model="keyInput"
          class="key-input tor-mono"
          :type="reveal ? 'text' : 'password'"
          placeholder="tor_…"
          autocomplete="off"
          spellcheck="false"
          aria-label="API key"
          @keydown.enter.prevent="saveKey"
        >
        <button
          class="ghost"
          type="button"
          :aria-pressed="reveal"
          @click="reveal = !reveal"
        >
          {{ reveal ? 'Hide' : 'Show' }}
        </button>
        <button
          class="primary"
          type="button"
          @click="saveKey"
        >
          Save
        </button>
        <button
          class="ghost"
          type="button"
          :disabled="testing"
          @click="testKey"
        >
          {{ testing ? 'Testing…' : 'Test' }}
        </button>
      </div>
      <p
        v-if="testResult"
        class="test-result"
        :class="testResult.ok ? 'ok' : 'bad'"
        role="status"
      >
        {{ testResult.text }}
      </p>
    </section>

    <!-- my preferences (user plane) -->
    <section
      class="card"
      aria-labelledby="mp-h"
    >
      <header class="head">
        <div>
          <h2 id="mp-h">
            My preferences
          </h2>
          <p class="hint">
            Your leg of the settings model: stored server-side, they follow
            you across browsers and beat every project default.
          </p>
        </div>
      </header>

      <p
        v-if="prefsLoading"
        class="state"
      >
        Loading preferences…
      </p>
      <p
        v-else-if="prefsError"
        class="state bad"
        role="alert"
        data-testid="prefs-error"
      >
        {{ prefsError }}
      </p>
      <table
        v-else
        class="tbl"
      >
        <thead>
          <tr>
            <th>Key</th>
            <th>Value</th>
            <th>Updated</th>
            <th><span class="tor-sr">Clear</span></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="row in PREF_ROWS"
            :key="row.key"
          >
            <td class="keycell">
              <!-- HUMAN-FIRST labels (ux-overhaul P2: raw keys as labels):
                   the label reads, the key rides the mono subline -->
              <span class="keyname">{{ row.label }}</span>
              <span class="keysub tor-mono">{{ row.key }}</span>
            </td>
            <td>
              <!-- ONE CONTROL PER COLUMN (P1-8): every enum key is a
                   select: the cycle button is gone; clearing unsets -->
              <NSelect
                v-if="row.kind === 'density'"
                :value="(prefByKey.get(row.key)?.value as string) || null"
                :options="DENSITY_PREF_OPTIONS"
                size="small"
                placeholder="unset: pick one"
                clearable
                style="width: 170px"
                :aria-label="`${row.label} preference`"
                :data-testid="`pref-${row.key}`"
                @update:value="(v: string | null) => setEnumPref(row.key, v)"
              />
              <NSelect
                v-else-if="row.kind === 'project'"
                :value="(prefByKey.get(row.key)?.value as string) || null"
                :options="projectOptions"
                size="small"
                placeholder="unset: pick one"
                clearable
                filterable
                style="width: 220px"
                :aria-label="`${row.label} preference`"
                :data-testid="`pref-${row.key}`"
                @update:value="(v: string | null) => setEnumPref(row.key, v)"
              />
              <ColumnsEditor
                v-else-if="row.kind === 'columns'"
                :model-value="(prefByKey.get(row.key)?.value as string[]) ?? null"
                placeholder="unset: click to set"
                @save="(cols: string[]) => savePref(row.key, cols)"
              />
              <StringEditor
                v-else
                :model-value="(prefByKey.get(row.key)?.value as string) ?? ''"
                placeholder="unset: click to set"
                :aria="`${row.label} preference`"
                :testid="`pref-${row.key}`"
                @save="(v: string) => savePref(row.key, v)"
              />
            </td>
            <td class="upd">
              <template v-if="prefByKey.has(row.key)">
                {{ relTime(prefByKey.get(row.key)?.updatedAt) }} by {{ prefByKey.get(row.key)?.updatedBy || 'unknown' }}
              </template>
            </td>
            <td class="rm">
              <button
                v-if="prefByKey.has(row.key)"
                class="iconbtn"
                type="button"
                :title="`Clear ${row.key}`"
                :aria-label="`Clear ${row.key}`"
                :data-testid="`pref-clear-${row.key}`"
                @click="clearPref(row.key)"
              >
                <TorIcon
                  name="trash"
                  :size="13"
                />
              </button>
            </td>
          </tr>
          <tr
            v-for="e in extraPrefs"
            :key="e.key"
          >
            <td class="keycell">
              <span class="keyname tor-mono">{{ e.key }}</span>
            </td>
            <td>
              <code class="rawval tor-mono">{{ JSON.stringify(e.value) }}</code>
            </td>
            <td class="upd">
              {{ relTime(e.updatedAt) }} by {{ e.updatedBy || 'unknown' }}
            </td>
            <td class="rm">
              <button
                class="iconbtn"
                type="button"
                :title="`Clear ${e.key}`"
                :aria-label="`Clear ${e.key}`"
                @click="clearPref(e.key)"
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
    </section>

    <!-- my tokens (PATs) -->
    <!-- my sessions (login accounts; auth=none shows the quiet state) -->
    <MySessions />

    <ExportImportCard
      export-path="/api/v1/me/prefs/export"
      import-path="/api/v1/me/prefs/import"
      file-base="my-preferences"
      plane-label="My preferences"
      @imported="loadPrefs"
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
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}
.themerow {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.theme-opt {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 6px 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.theme-opt.on {
  border-color: var(--color-focus-ring);
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.keyrow {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.key-input {
  flex: 1;
  min-width: 220px;
  height: 32px;
  padding: 0 var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.test-result {
  margin: var(--tor-space-2) 0 0;
  font-size: var(--tor-text-sm);
}
.test-result.ok {
  color: var(--color-status-passed-text);
}
.test-result.bad {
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
  padding: 8px 8px 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
.keycell {
  min-width: 170px;
}
.keyname {
  display: block;
  font-size: 13px;
  color: var(--color-text-secondary);
}
/* the raw key rides under the human label (P2: keys as labels) */
.keysub {
  display: block;
  font-size: 11px;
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
/* KvEditors' surfaces inside the preferences table (ux-overhaul P1-2):
 * the set-button reads the shared ghost-chip class; the VALUE INPUT
 * gets the same treatment the project-defaults table always had —
 * before this, unset cells here rendered with raw UA button chrome. */
:deep(.setbtn) {
  font-size: 13px;
}
:deep(.in) {
  height: 28px;
  width: 220px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: 13px;
}
:deep(.in.wide) {
  width: 320px;
}
:deep(.in:focus) {
  border-color: var(--color-focus-ring);
  outline: none;
}
.rawval {
  font-size: 12px;
  color: var(--color-text-secondary);
}
/* the preference selects inherit Naive's sizing; the old dashed
 * .offer cycle button is retired (P1-8: one control per column) */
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
.primary,
.ghost {
  height: 32px;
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
.primary:hover {
  background: var(--color-intent-primary-bg-hover);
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
.ghost:disabled {
  opacity: 0.6;
}
</style>
