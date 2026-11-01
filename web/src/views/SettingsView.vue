<script setup lang="ts">
/** Settings: API key lifecycle, theme, about. Key lives in localStorage;
 *  server-side keys are managed via the admin API / CLI (not here). */
import { computed, onMounted, ref } from 'vue'
import { api, storedKey, storeKey } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { useTheme, type ThemeMode } from '@/composables/useTheme'
import { useProjectsStore } from '@/stores/projects'
import TorIcon from '@/components/TorIcon.vue'

const toast = useToastStore()
const { mode, set } = useTheme()
const projects = useProjectsStore()

const keyInput = ref(storedKey())
const reveal = ref(false)
const testing = ref(false)
const testResult = ref<{ ok: boolean; text: string } | null>(null)
const version = ref('')

const THEMES: { value: ThemeMode; label: string }[] = [
  { value: 'system', label: 'Follow system' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

function save() {
  storeKey(keyInput.value.trim())
  toast.success(keyInput.value.trim() ? 'API key saved' : 'API key cleared')
  testResult.value = null
  window.dispatchEvent(new CustomEvent('tor:keychange'))
}

async function test() {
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

const themeChecked = computed(() => mode.value)

onMounted(async () => {
  try {
    const st = await api<{ data?: { version?: string } }>('/api/v1/status')
    version.value = st.data?.version ?? ''
  } catch {
    /* status needs admin scope; hide silently */
  }
  projects.load()
})
</script>

<template>
  <section class="settings">
    <header class="head">
      <h1 class="title">
        Settings
      </h1>
    </header>

    <div class="groups">
      <section
        class="group"
        aria-labelledby="key-h"
      >
        <h2 id="key-h">
          API key
        </h2>
        <p class="group-hint">
          The browser talks to the server with a project or admin key (Authorization: Bearer).
          Demo servers run with auth disabled and need no key.
        </p>
        <div class="keyrow">
          <input
            v-model="keyInput"
            class="key-input tor-mono"
            :type="reveal ? 'text' : 'password'"
            placeholder="tor_…"
            autocomplete="off"
            spellcheck="false"
            aria-label="API key"
            @keydown.enter.prevent="save"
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
            @click="save"
          >
            Save
          </button>
          <button
            class="ghost"
            type="button"
            :disabled="testing"
            @click="test"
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

      <section
        class="group"
        aria-labelledby="theme-h"
      >
        <h2 id="theme-h">
          Theme
        </h2>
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
            :aria-checked="themeChecked === t.value"
            :class="{ on: themeChecked === t.value }"
            @click="set(t.value)"
          >
            <TorIcon
              :name="t.value === 'system' ? 'monitor' : t.value === 'light' ? 'sun' : 'moon'"
              :size="14"
            />
            {{ t.label }}
          </button>
        </div>
      </section>

      <section
        class="group"
        aria-labelledby="about-h"
      >
        <h2 id="about-h">
          About
        </h2>
        <dl class="about">
          <dt>Product</dt>
          <dd>Testorama</dd>
          <template v-if="version">
            <dt>Server version</dt>
            <dd class="tor-mono">
              {{ version }}
            </dd>
          </template>
          <dt>API</dt>
          <dd>
            <a
              href="/api/v1/health"
              target="_blank"
              rel="noopener noreferrer"
            >/api/v1/health</a>
          </dd>
        </dl>
      </section>
    </div>
  </section>
</template>

<style scoped>
.settings {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  max-width: 720px;
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.groups {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.group {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-6);
}
.group h2 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.group-hint {
  margin: 0 0 var(--tor-space-3);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 62ch;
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
.themerow {
  display: flex;
  gap: var(--tor-space-2);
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
.about {
  margin: 0;
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 4px var(--tor-space-4);
  font-size: var(--tor-text-sm);
}
.about dt {
  color: var(--color-text-muted);
}
.about dd {
  margin: 0;
}
</style>
