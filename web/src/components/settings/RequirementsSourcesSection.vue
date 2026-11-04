<script setup lang="ts">
/**
 * RequirementsSourcesSection (add-settings-ux P3): the traceability-source
 * rework. TARGET MODEL: default empty; MULTIPLE named sources (a source
 * has a name — requirements, PRs, change requests, anything); GLOBAL
 * plane defines the base list; PROJECT adds entries and HIDES global ones
 * — never modifies them.
 *
 * API REALITY (flagged, not hacked around): the server stores ONE config
 * per project (label/link type + key pattern + URL template — no names,
 * no global list, no hide-of-global; absent row = the implicit
 * 'requirement' extraction default). The UI therefore renders the model
 * it can honestly back today — the primary source, fully editable — and
 * names each unsupported affordance as an explicit API gap for dispatch.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
import type { RequirementsConfig } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const cfg = ref<RequirementsConfig>({})
const loaded = ref<RequirementsConfig>({})
const loading = ref(false)
const saving = ref(false)

/** whether the server returned an EXPLICIT row (absent row = the implicit
 *  'requirement' default — extraction still runs; surfaced as such) */
const explicit = computed(() => Object.keys(loaded.value).length > 0)

const labelName = ref('')
const linkType = ref('')
const keyPattern = ref('')
const urlTemplate = ref('')

const dirty = computed(() => JSON.stringify(form()) !== JSON.stringify(loaded.value))

function form(): RequirementsConfig {
  return {
    label_name: labelName.value.trim(),
    link_type: linkType.value.trim(),
    key_pattern: keyPattern.value,
    url_template: urlTemplate.value,
  }
}

/** client-side regex check — an unparseable pattern must not reach Save */
const patternError = computed(() => {
  const p = keyPattern.value.trim()
  if (!p) return ''
  try {
    void new RegExp(p)
    return ''
  } catch (err) {
    return `Invalid regex: ${(err as Error).message}`
  }
})

async function load() {
  if (!props.project) return
  loading.value = true
  try {
    const res = await api<{ data?: RequirementsConfig }>(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/config`)
    const c = res.data ?? {}
    cfg.value = { ...c }
    loaded.value = { ...c }
    labelName.value = c.label_name ?? ''
    linkType.value = c.link_type ?? ''
    keyPattern.value = c.key_pattern ?? ''
    urlTemplate.value = c.url_template ?? ''
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

async function save() {
  if (patternError.value) return
  saving.value = true
  try {
    const res = await api<{ data?: RequirementsConfig }>(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/config`, {
      method: 'PUT',
      body: form(),
    })
    const c = res.data ?? form()
    loaded.value = { ...c }
    toast.success('Primary source saved')
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="sources">
    <section
      class="card"
      aria-labelledby="rs-h"
    >
      <header class="head">
        <div>
          <h2 id="rs-h">
            Traceability sources
          </h2>
          <p class="hint">
            Where traceable IDs come from: result labels and links that carry
            requirement keys (requirements today — pull requests, change
            requests, anything with a stable key, as sources are added).
          </p>
        </div>
      </header>

      <!-- the sources list: today exactly ONE server-backed source -->
      <div class="srclist">
        <div
          class="srcrow"
          data-testid="req-source-primary"
        >
          <span class="srcname">Primary</span>
          <span class="srcmeta">
            <template v-if="explicit">configured</template>
            <template v-else>implicit default — label &amp; link type “requirement”</template>
            · project plane
          </span>
          <span class="spacer" />
          <span
            v-if="!explicit"
            class="impl-note"
          >the server extracts by default; emptying the fields below opts out</span>
        </div>
      </div>

      <!-- the primary source editor (the existing single config) -->
      <div class="grid">
        <label class="field">
          <span>Label name</span>
          <input
            v-model="labelName"
            class="in tor-mono"
            type="text"
            placeholder="requirement (empty = off)"
            data-testid="rq-label"
          >
          <small>Which result label kind carries keys. Empty disables the label source.</small>
        </label>
        <label class="field">
          <span>Link type</span>
          <input
            v-model="linkType"
            class="in tor-mono"
            type="text"
            placeholder="requirement (empty = off)"
            data-testid="rq-link"
          >
          <small>Which result link type carries keys. Empty disables the link source.</small>
        </label>
        <label class="field wide">
          <span>Key pattern</span>
          <input
            v-model="keyPattern"
            class="in tor-mono"
            type="text"
            placeholder="REQ-\d+ (regex)"
            data-testid="rq-pattern"
            :aria-invalid="!!patternError"
          >
          <small :class="{ bad: !!patternError }">{{ patternError || 'Regex over the value; group 1 when it has capture groups, else the whole match. Non-matching values are ignored and recorded.' }}</small>
        </label>
        <label class="field wide">
          <span>URL template</span>
          <input
            v-model="urlTemplate"
            class="in tor-mono"
            type="text"
            placeholder="https://tracker.example/req/{g0}"
            data-testid="rq-url"
          >
          <small>{g0} whole match, {g1..} capture groups, {var.*} template variables.</small>
        </label>
      </div>

      <div class="actions">
        <button
          class="primary"
          type="button"
          :disabled="saving || !dirty || !!patternError"
          data-testid="rq-save"
          @click="save"
        >
          {{ saving ? 'Saving…' : 'Save' }}
        </button>
        <button
          class="ghost"
          type="button"
          :disabled="!dirty"
          @click="() => { labelName = loaded.label_name ?? ''; linkType = loaded.link_type ?? ''; keyPattern = loaded.key_pattern ?? ''; urlTemplate = loaded.url_template ?? '' }"
        >
          Discard
        </button>
      </div>
    </section>

    <!-- the target model's missing affordances — named as API gaps, never
         dead buttons -->
    <section
      class="card gapscard"
      aria-labelledby="rs-gaps-h"
    >
      <h3 id="rs-gaps-h">
        Multiple named sources — needs API
      </h3>
      <ul class="gaps">
        <li>
          <TorIcon
            name="alert"
            :size="13"
          />
          <span><strong>Named sources</strong>: the server stores one config
            per project — a sources[] table with names is required before
            more sources can exist.</span>
        </li>
        <li>
          <TorIcon
            name="alert"
            :size="13"
          />
          <span><strong>Global base list</strong>: no global-plane
            requirements storage exists; projects cannot inherit sources.</span>
        </li>
        <li>
          <TorIcon
            name="alert"
            :size="13"
          />
          <span><strong>Project add + hide (never modify)</strong>: hiding a
            global source needs a per-project hidden-refs list; the API has
            no such surface.</span>
        </li>
        <li>
          <TorIcon
            name="alert"
            :size="13"
          />
          <span><strong>Default-empty</strong>: an absent config row means
            the implicit “requirement” extraction — an explicit empty default
            is a server-side change.</span>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.sources {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-5);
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
.srclist {
  display: flex;
  flex-direction: column;
}
.srcrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.srcname {
  font-weight: 500;
}
.srcmeta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.spacer {
  flex: 1;
}
.impl-note {
  font-size: 12px;
  color: var(--color-text-muted);
  max-width: 40ch;
  text-align: right;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--tor-space-3) var(--tor-space-4);
}
.field {
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.field > span {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.field.wide {
  grid-column: 1 / -1;
}
.in {
  height: 30px;
  padding: 0 9px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-size: 13px;
}
.in:focus {
  border-color: var(--color-focus-ring);
  outline: none;
}
.in[aria-invalid='true'] {
  border-color: var(--color-status-failed-text);
}
small {
  font-size: 12px;
  color: var(--color-text-muted);
}
small.bad {
  color: var(--color-status-failed-text);
}
.actions {
  display: flex;
  gap: var(--tor-space-2);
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
.ghost:disabled {
  opacity: 0.55;
  cursor: default;
}
/* the gaps card: dashed — the placeholder convention */
.gapscard {
  border-style: dashed;
  background: var(--color-bg-canvas);
}
.gapscard h3 {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.gaps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.gaps li {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.gaps li :deep(svg) {
  flex: none;
  margin-top: 2px;
  color: var(--color-status-broken-text);
}
@media (max-width: 700px) {
  .grid {
    grid-template-columns: 1fr;
  }
  .impl-note {
    display: none;
  }
}
</style>
