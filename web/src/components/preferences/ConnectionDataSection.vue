<script setup lang="ts">
/**
 * ConnectionDataSection (add-settings-redesign §3.1, "This browser"):
 * the API-key slot (a credential, not a preference — api/client.ts owns
 * the slot; only SHOWN here), the prefs sync status, Reset preferences
 * (inline confirm; the TOTAL server reset when signed in), Reset layout
 * (the device split widths), and export/import of my prefs.
 *
 * The API key field takes its slot's width, 260 at most (openspec
 * fix-touch-floors-settings, lot 4, R6): at 820 the control column is 204
 * and the field's fixed 260 ended 24 px past its pane. The slot is a flex
 * item that may shrink below its content, and the field a flex item of the
 * slot capped at the slot's width; the three verbs wrap under it.
 */
import { computed, ref } from 'vue'
import { api, storedKey, storeKey } from '@/api/client'
import { errorLine, failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'
import ExportImportCard from '@/components/settings/ExportImportCard.vue'
import SettingRow from './SettingRow.vue'

const toast = useToastStore()
const auth = useAuthStore()
const prefs = usePrefsStore()

// ── the API-key slot (unchanged legacy behavior from UserPlane) ──────
const keyInput = ref(storedKey())
const reveal = ref(false)
const testing = ref(false)
const testResult = ref<{ ok: boolean; text: string } | null>( null)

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

// ── Reset preferences (inline confirm) ───────────────────────────────
const confirming = ref(false)
const resetting = ref(false)
/** whether the total server reset rides along (signed-in owner only) */
const willResetServer = computed(() => prefs.isAccountOwner && auth.status === 'user')

async function resetPreferences() {
  resetting.value = true
  try {
    await prefs.resetAll()
    confirming.value = false
    toast.success('Preferences reset')
  } catch (err) {
    toast.error(failText('Preferences did not reset', err))
  } finally {
    resetting.value = false
  }
}

// ── Reset layout ─────────────────────────────────────────────────────
const layoutConfirming = ref(false)
function resetLayout() {
  prefs.resetLayout()
  layoutConfirming.value = false
  toast.success('Layout reset')
}

/** after a prefs import: re-hydrate the buckets so imported values
 *  land immediately (the server is now ahead of us) */
function onPrefsImported() {
  if (prefs.isAccountOwner) void prefs.hydrate(prefs.owner)
}
</script>

<template>
  <section
    class="connection"
    aria-label="Connection & data"
  >
    <div class="rows">
      <SettingRow
        label="API key"
        help="A bearer key this browser sends with every request. A credential, not a preference: it never syncs."
      >
        <div class="key-slot">
          <input
            v-model="keyInput"
            :type="reveal ? 'text' : 'password'"
            placeholder="tor_…"
            autocomplete="off"
            spellcheck="false"
            data-testid="pref-api-key"
          >
          <button
            type="button"
            class="tor-btn ghost"
            @click="reveal = !reveal"
          >
            {{ reveal ? 'Hide' : 'Show' }}
          </button>
          <button
            type="button"
            class="tor-btn ghost"
            :disabled="testing"
            data-testid="pref-api-key-test"
            @click="testKey"
          >
            {{ testing ? 'Testing…' : 'Test' }}
          </button>
          <button
            type="button"
            class="tor-btn ghost neutral"
            data-testid="pref-api-key-save"
            @click="saveKey"
          >
            Save
          </button>
        </div>
      </SettingRow>
      <SettingRow
        label="Preference sync"
        help="Where this browser's preferences are saved."
      >
        <span
          class="status-chip"
          :data-state="prefs.status"
          data-testid="pref-sync-status"
        >{{ prefs.syncLine }}</span>
      </SettingRow>
      <SettingRow
        label="Reset preferences"
        help="Every preference on this browser returns to its default; signed in, the server copy is reset too (a total reset)."
      >
        <template v-if="!confirming">
          <button
            type="button"
            class="tor-btn ghost danger"
            data-testid="pref-reset"
            @click="confirming = true"
          >
            Reset preferences
          </button>
        </template>
        <template v-else>
          <span class="confirm-note">
            {{ willResetServer ? 'Reset every preference on this browser AND your account?' : 'Reset every preference on this browser?' }}
          </span>
          <button
            type="button"
            class="tor-btn ghost danger"
            :disabled="resetting"
            data-testid="pref-reset-confirm"
            @click="resetPreferences"
          >
            {{ resetting ? 'Resetting…' : 'Yes, reset' }}
          </button>
          <button
            type="button"
            class="tor-btn ghost"
            @click="confirming = false"
          >
            Cancel
          </button>
        </template>
      </SettingRow>
      <SettingRow
        label="Reset layout"
        help="The split-pane widths this browser remembers return to their pane-following defaults."
      >
        <template v-if="!layoutConfirming">
          <button
            type="button"
            class="tor-btn ghost danger"
            data-testid="pref-reset-layout"
            @click="layoutConfirming = true"
          >
            Reset layout
          </button>
        </template>
        <template v-else>
          <button
            type="button"
            class="tor-btn ghost danger"
            data-testid="pref-reset-layout-confirm"
            @click="resetLayout"
          >
            Yes, reset
          </button>
          <button
            type="button"
            class="tor-btn ghost"
            @click="layoutConfirming = false"
          >
            Cancel
          </button>
        </template>
      </SettingRow>
    </div>
    <p
      v-if="testResult"
      class="test-result"
      :class="testResult.ok ? 'ok' : 'bad'"
    >
      {{ testResult.text }}
    </p>

    <div
      v-if="auth.status === 'user'"
      class="export-import"
    >
      <!-- account-plane only (the review's item 7): the import wall
           answers 403 for anonymous callers, and a bearer principal
           could write server rows this browser's store never reads
           (principal planes are local-only) -->
      <ExportImportCard
        export-path="/api/v1/me/prefs/export"
        import-path="/api/v1/me/prefs/import"
        file-base="testorama-prefs"
        plane-label="Preferences"
        :on-imported="onPrefsImported"
      />
    </div>
  </section>
</template>

<style scoped>
.connection {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.section-desc {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 65ch;
}
.key-slot {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  /* the slot may shrink below the field's fixed width (a flex item's
   * min-width is its content) and never past its column */
  min-width: 0;
  max-width: 100%;
}
.key-slot input {
  height: var(--tor-control-h);
  width: 260px;
  max-width: 100%;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  padding: 0 var(--tor-space-3);
  font-size: var(--tor-text-sm);
  font-family: var(--tor-font-mono);
}
button {
  appearance: none;
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  border-radius: var(--tor-radius-control);
  height: var(--tor-control-h);
  padding: 0 var(--tor-space-4);
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
button.neutral {
  border-color: var(--color-accent-border);
}
/* S-C3 #7 THE HEX-FALLBACK BUG (audit cluster 2): every
 * `var(--color-status-*, #hex)` below referenced a token that NEVER
 * EXISTED — the raw fallback hex rendered in both themes (2.37:1 on
 * the dark reset row, the audit's worst pair). The real bindings:
 * danger reads the intent token (6.42 light / 7.18 dark on the same
 * fill), the status chips read their -text roles (the AA-tuned
 * steps). Gated by L23 — a fallback hex hides an unbound token. */
button.danger {
  color: var(--color-intent-danger-text);
}
button:disabled {
  opacity: 0.5;
  cursor: default;
}
.confirm-note {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 40ch;
}
.status-chip {
  display: inline-flex;
  align-items: center;
  height: var(--tor-control-h);
  padding: 0 var(--tor-space-4);
  border-radius: var(--tor-radius-pill);
  border: 1px solid var(--color-border-default);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.status-chip[data-state='synced'] {
  color: var(--color-status-passed-text);
  border-color: var(--color-status-passed-text);
}
.status-chip[data-state='offline'] {
  color: var(--color-status-broken-text);
  border-color: var(--color-status-broken-text);
}
.test-result {
  margin: 0;
  font-size: var(--tor-text-sm);
}
.test-result.ok {
  color: var(--color-status-passed-text);
}
.test-result.bad {
  color: var(--color-intent-danger-text);
}
.export-import {
  margin-top: var(--tor-space-5);
}
</style>
