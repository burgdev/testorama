<script setup lang="ts">
/**
 * UserPlane: the Preferences section (My account, W1). Appearance +
 * connection (the per-BROWSER controls that predate the plane model:
 * theme mode, API key in localStorage) and the user-plane preferences
 * (server-side per principal).
 *
 * F1 (add-settings-inheritance-ux): the dead KV pref rows are GONE —
 * theme/density/table_columns/default_project had no consumer outside
 * the settings page (the theme is this browser's local setting; the
 * rest were written but never read). The app-set prefs (badge
 * selections, nav collapse, last grouping) remain visible as raw rows
 * with clear buttons: read + forget, never a dead editor. My sessions
 * moved to its own My account section.
 */
import { onMounted, ref } from 'vue'
import { api, storedKey, storeKey } from '@/api/client'
import { errorLine, failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import type { ThemeMode } from '@/composables/useTheme'
import TorIcon from '@/components/TorIcon.vue'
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
// F1 (add-settings-inheritance-ux): the dead editor rows are gone.
// theme/density/table_columns/default_project were written here but
// read by NOTHING outside the settings page (the theme is this
// browser's local setting; the others had no consumer at all). What
// remains: the app-set keys (badge selections, nav collapse, last
// grouping) as read-only rows with clear buttons — visibility and
// forget, never a dead control.
const prefs = ref<SettingsEntry[]>([])
const prefsLoading = ref(true)
const prefsError = ref('')

async function loadPrefs() {
  prefsLoading.value = true
  prefsError.value = ''
  try {
    const res = await api<{ data: SettingsEntry[] }>('/api/v1/me/prefs')
    prefs.value = res.data ?? []
  } catch (err) {
    // fix-round MUST 1: the bare (err as Error).message dropped the
    // server's guidance — the shared join keeps it
    prefsError.value = errorLine(err, 'Preferences did not load')
  } finally {
    prefsLoading.value = false
  }
}

onMounted(() => {
  void loadPrefs()
})

async function clearPref(key: string) {
  try {
    await api(`/api/v1/me/prefs/${encodeURIComponent(key)}`, { method: 'DELETE' })
    await loadPrefs()
    toast.success(`Preference "${key}" cleared`)
  } catch (err) {
    toast.error(failText(`"${key}" not cleared`, err))
  }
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
    testResult.value = { ok: false, text: errorLine(err, 'The key test failed') }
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
            Stored server-side, they follow you across browsers. The app
            sets these as you use it; clear a key to forget it. There is
            nothing to hand-edit: every editable preference lives where it
            takes effect.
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
      <p
        v-else-if="!prefs.length"
        class="state"
        data-testid="prefs-empty"
      >
        No preferences stored yet: they appear as the app sets them.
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
            v-for="e in prefs"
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
                :data-testid="`pref-clear-${e.key}`"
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
  color: var(--color-intent-danger-text);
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
  color: var(--color-intent-success-text);
}
.test-result.bad {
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
  padding: 8px 8px 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
.keycell {
  min-width: 170px;
}
.keyname {
  display: block;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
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
.rawval {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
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
