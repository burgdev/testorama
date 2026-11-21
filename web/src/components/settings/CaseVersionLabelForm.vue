<script setup lang="ts">
/**
 * CaseVersionLabelForm (openspec add-case-descriptions-versions, task 3):
 * the cases.version_label editor — WHICH label kind or run property
 * tags a case's manual revisions (the tag rides BESIDE the per-case
 * increment; it never replaces it).
 *
 *   scope=project  one InheritableSetting row (Inherit = the global
 *                  plane answers) writing the project KV plane
 *   scope=global   the root plane's plain editor writing the runtime
 *                  settings row (the stored value is the JSON-encoded
 *                  string — the Go reader json.Unmarshals it, so the
 *                  write wraps it in quotes; the read unwraps)
 *
 * The qualified key (label:<kind> | property:<key>) is validated
 * client-side with the same shape law as the server's
 * ParseCaseVersionKey, so a typo never becomes a silent 400 toast.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import InheritableSetting from './InheritableSetting.vue'
import type { InheritLayer, InheritMode } from './inheritable'

const props = defineProps<{ scope: 'global' | 'project'; project?: string }>()

const toast = useToastStore()
const loading = ref(true)
const saving = ref(false)
const manualDraft = ref(false)

const SETTING_KEY = 'cases.version_label'

/** what each plane stores (null = no row / unreadable) */
const globalRaw = ref<string | null>(null)
const projectRaw = ref<string | null>(null)

/** the editor's working copy: '' = off, else the QUALIFIED key */
const qualified = ref('')

const isProject = computed(() => props.scope === 'project')
const hasStored = computed(() => (isProject.value ? projectRaw.value !== null : globalRaw.value !== null))
const mode = computed<InheritMode>(() => (hasStored.value || manualDraft.value ? 'manual' : 'inherit'))

// ── the qualified key's two halves ────────────────────────────────────────

type Qualifier = 'label' | 'property'
const QUALIFIERS: { value: Qualifier; label: string; hint: string }[] = [
  { value: 'label', label: 'Label kind', hint: "reads the case's latest result's LABELS (e.g. a version label riding every result)" },
  { value: 'property', label: 'Run property', hint: "reads that result's RUN's properties (where versions usually live, e.g. build.version)" },
]

const qualifier = computed<Qualifier>(() => (qualified.value.startsWith('label:') ? 'label' : qualified.value.startsWith('property:') ? 'property' : 'label'))
const keyPart = computed(() => qualified.value.slice(qualified.value.indexOf(':') + 1))
/** the label-kind shape (mirrors model.ValidLabelKind) */
const LABEL_KIND_RE = /^[-_.a-zA-Z0-9]{1,128}$/
const keyError = computed(() => {
  const k = keyPart.value.trim()
  if (!k) return '' // empty = off, a legal state
  if (qualifier.value === 'label' && !LABEL_KIND_RE.test(k)) {
    return 'A label kind is 1-128 chars of letters, digits, -, _ or .'
  }
  if (k.length > 128) return 'The property key is at most 128 chars'
  return ''
})

function setQualifier(q: Qualifier) {
  qualified.value = `${q}:${keyPart.value.trim()}`
}
function setKey(k: string) {
  qualified.value = `${qualifier.value}:${k}`
}

/** the save body's value: '' when the editor holds no usable key */
function saveValue(): string {
  const k = keyPart.value.trim()
  if (!k) return ''
  return `${qualifier.value}:${k}`
}

const dirty = computed(() => {
  const stored = isProject.value ? projectRaw.value : globalRaw.value
  return saveValue() !== (stored ?? '')
})

function displayValue(v: string | null | undefined): string {
  if (v === null || v === undefined) return ''
  return v === '' ? 'off · revisions untagged' : v
}

const layers = computed<InheritLayer[]>(() => {
  const chain: InheritLayer[] = [
    { plane: 'default', set: true, value: '', display: 'off · revisions untagged' },
  ]
  if (globalRaw.value !== null) {
    chain.push({ plane: 'global', set: true, value: '', display: displayValue(globalRaw.value) })
  } else {
    chain.push({ plane: 'global', set: false, value: '' })
  }
  if (isProject.value) {
    chain.push({ plane: 'project', set: projectRaw.value !== null, value: '', display: displayValue(projectRaw.value) })
  }
  return chain
})

// ── loads ─────────────────────────────────────────────────────────────────

/** the global row's stored value is the JSON-encoded string — unwrap it */
function unwrapGlobal(raw: string | undefined): string | null {
  if (raw === undefined) return null
  try {
    const v = JSON.parse(raw)
    return typeof v === 'string' ? v : String(v)
  } catch {
    return raw // a hand-typed unquoted row: read it as-is, the save re-encodes
  }
}

async function load() {
  loading.value = true
  manualDraft.value = false
  try {
    const glob = api<{ data?: { name: string; value?: string }[] }>('/api/v1/settings')
      .then((res) => {
        const row = res.data?.find((e) => e.name === SETTING_KEY)
        globalRaw.value = row && row.value !== undefined ? unwrapGlobal(row.value) : null
      })
      .catch(() => {
        globalRaw.value = null // the admin plane is unreadable to project editors
      })
    let proj: Promise<void> = Promise.resolve()
    if (isProject.value && props.project) {
      proj = api<{ data?: { key: string; value?: unknown }[] }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/settings`,
      ).then((res) => {
        const row = res.data?.find((e) => e.key === SETTING_KEY)
        projectRaw.value = row ? (typeof row.value === 'string' ? row.value : '') : null
      })
    } else {
      projectRaw.value = null
    }
    await Promise.all([glob, proj])
    qualified.value = (isProject.value ? projectRaw.value : globalRaw.value) ?? ''
  } catch (err) {
    toast.error(failText('The version label setting did not load', err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

// ── writes ────────────────────────────────────────────────────────────────

async function save() {
  if (keyError.value) {
    toast.error(keyError.value)
    return
  }
  saving.value = true
  try {
    if (isProject.value && props.project) {
      await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`, {
        method: 'PUT',
        body: { values: { [SETTING_KEY]: saveValue() } },
      })
    } else {
      // the global runtime-settings row stores the JSON-encoded value
      // (the Go reader unmarshals it as a JSON string)
      await api('/api/v1/settings', {
        method: 'PUT',
        body: { name: SETTING_KEY, value: JSON.stringify(saveValue()), secret: false },
      })
    }
    toast.success(
      saveValue()
        ? `Revisions now tag with ${saveValue()}`
        : 'Revisions stay untagged (the version label is off)',
    )
    await load()
  } catch (err) {
    toast.error(failText('The version label was not saved', err))
  } finally {
    saving.value = false
  }
}

async function resetToInherit() {
  if (!isProject.value || !props.project) return
  if (!hasStored.value) {
    manualDraft.value = false
    qualified.value = globalRaw.value ?? ''
    return
  }
  saving.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/${SETTING_KEY}`, { method: 'DELETE' })
    manualDraft.value = false
    toast.success('This project inherits the global version label again')
    await load()
  } catch (err) {
    toast.error(failText('The version label was not reset', err))
  } finally {
    saving.value = false
  }
}

function onMode(m: InheritMode) {
  if (m === 'manual') manualDraft.value = true
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="cvl-h"
    data-testid="case-version-label-form"
  >
    <header class="head">
      <div>
        <h2 id="cvl-h">
          Case version label
        </h2>
        <p class="hint">
          Which label kind or run property tags a case's manual revisions. Each
          edit still increments the revision number; the tag rides beside it
          (revision 7 at 2.4.1). Empty leaves revisions untagged.
        </p>
      </div>
    </header>

    <p
      v-if="loading"
      class="state"
    >
      Loading…
    </p>

    <InheritableSetting
      v-else-if="isProject"
      :def="{
        key: SETTING_KEY,
        label: 'Version label key',
        hint: `label:<kind> reads the case's latest result's labels; property:<key> reads that result's run's properties. Project beats global; unset inherits.`,
      }"
      scope="project"
      :mode="mode"
      :layers="layers"
      :can-edit="!saving"
      @update:mode="onMode"
      @reset="resetToInherit"
    >
      <div class="editor">
        <div
          class="qual-row"
          role="radiogroup"
          aria-label="Key qualifier"
        >
          <button
            v-for="q in QUALIFIERS"
            :key="q.value"
            type="button"
            role="radio"
            class="qual"
            :class="{ on: qualifier === q.value, off: !qualified }"
            :aria-checked="qualifier === q.value && !!qualified"
            :title="q.hint"
            :data-qual="q.value"
            :data-testid="`cvl-qual-${q.value}`"
            @click="setQualifier(q.value)"
          >
            {{ q.label }}
          </button>
          <button
            type="button"
            role="radio"
            class="qual"
            :class="{ on: !qualified }"
            :aria-checked="!qualified"
            title="No tag: revisions carry only their increment"
            data-qual="off"
            data-testid="cvl-qual-off"
            @click="qualified = ''"
          >
            Off
          </button>
        </div>
        <div class="key-row">
          <code class="q-prefix tor-mono">{{ qualified ? `${qualifier}:` : '' }}</code>
          <input
            class="key-in tor-mono"
            type="text"
            maxlength="128"
            placeholder="version key (e.g. version, build.version)"
            :value="keyPart"
            :disabled="!qualified"
            :aria-label="qualified ? `The ${qualifier} key` : 'The key (enable a qualifier first)'"
            data-testid="cvl-key"
            @input="setKey(($event.target as HTMLInputElement).value)"
          >
        </div>
        <p
          v-if="keyError"
          class="key-err"
          role="alert"
        >
          {{ keyError }}
        </p>
        <p
          v-else
          class="key-hint"
        >
          {{ QUALIFIERS.find((q) => q.value === qualifier)?.hint }}
        </p>
        <div class="actions">
          <button
            class="btn primary"
            type="button"
            :disabled="saving || !dirty || !!keyError"
            data-testid="cvl-save"
            @click="save"
          >
            {{ saving ? 'Saving…' : 'Save' }}
          </button>
          <span
            v-if="dirty"
            class="dirty-note"
          >unsaved changes</span>
        </div>
      </div>
    </InheritableSetting>

    <!-- global scope: the plain root-plane editor -->
    <div
      v-else
      class="editor"
    >
      <div
        class="qual-row"
        role="radiogroup"
        aria-label="Key qualifier"
      >
        <button
          v-for="q in QUALIFIERS"
          :key="q.value"
          type="button"
          role="radio"
          class="qual"
          :class="{ on: qualifier === q.value, off: !qualified }"
          :aria-checked="qualifier === q.value && !!qualified"
          :title="q.hint"
          :data-qual="q.value"
          :data-testid="`cvl-qual-${q.value}`"
          @click="setQualifier(q.value)"
        >
          {{ q.label }}
        </button>
        <button
          type="button"
          role="radio"
          class="qual"
          :class="{ on: !qualified }"
          :aria-checked="!qualified"
          title="No tag: revisions carry only their increment"
          data-qual="off"
          data-testid="cvl-qual-off"
          @click="qualified = ''"
        >
          Off
        </button>
      </div>
      <div class="key-row">
        <code class="q-prefix tor-mono">{{ qualified ? `${qualifier}:` : '' }}</code>
        <input
          class="key-in tor-mono"
          type="text"
          maxlength="128"
          placeholder="version key (e.g. version, build.version)"
          :value="keyPart"
          :disabled="!qualified"
          :aria-label="qualified ? `The ${qualifier} key` : 'The key (enable a qualifier first)'"
          data-testid="cvl-key"
          @input="setKey(($event.target as HTMLInputElement).value)"
        >
      </div>
      <p
        v-if="keyError"
        class="key-err"
        role="alert"
      >
        {{ keyError }}
      </p>
      <p
        v-else
        class="key-hint"
      >
        {{ QUALIFIERS.find((q) => q.value === qualifier)?.hint }}
      </p>
      <div class="actions">
        <button
          class="btn primary"
          type="button"
          :disabled="saving || !dirty || !!keyError"
          data-testid="cvl-save"
          @click="save"
        >
          {{ saving ? 'Saving…' : 'Save' }}
        </button>
        <span
          v-if="dirty"
          class="dirty-note"
        >unsaved changes</span>
      </div>
      <p class="eff-note">
        Effective in every project without its own key:
        <span class="tor-mono">{{ displayValue(saveValue()) || 'off · revisions untagged' }}</span>
      </p>
    </div>
  </section>
</template>

<style scoped>
.card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  box-shadow: var(--tor-shadow-sm);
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

.editor {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}

/* the qualifier segmented control (one shape with the settings plane) */
.qual-row {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  width: fit-content;
}
.qual {
  padding: 3px 12px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.qual:hover {
  color: var(--color-text-primary);
}
.qual.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
/* off state: the hollow checked grammar (nothing active) */
.qual.off.on {
  background: none;
  color: var(--color-text-secondary);
  box-shadow: inset 0 0 0 1px var(--color-border-default);
}
.qual:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

.key-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  max-width: 420px;
}
.q-prefix {
  flex: none;
  min-width: 9ch;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.key-in {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.key-in:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.key-in:disabled {
  opacity: 0.55;
  cursor: default;
}
.key-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.key-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 64ch;
}
.actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-2);
}
.btn {
  height: 28px;
  padding: 0 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
}
.btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dirty-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.eff-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.eff-note .tor-mono {
  color: var(--color-text-secondary);
}
</style>
