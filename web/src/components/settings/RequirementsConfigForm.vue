<script setup lang="ts">
/**
 * RequirementsConfigForm: the per-project requirements extraction config
 * (M1 Project tab). Independent label/link toggles (each may be ''=off),
 * a key_pattern regex (g1 when it has groups, else the whole match) and
 * a url_template with {g0}/{g1..}/{var.*} placeholders.
 *
 * Validation is honest: the regex is checked client-side (an invalid
 * pattern disables Save), everything else is the server's refusal.
 * The full Requirements surface (list/matrix/detail) is M4 — this is
 * the extraction configuration only.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import type { RequirementsConfig } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const loaded = ref<RequirementsConfig>({})
const loading = ref(false)
const saving = ref(false)

const dirty = computed(() => JSON.stringify(form()) !== JSON.stringify(loaded.value))

/** live edits (blank-safe inputs ↔ wire strings) */
const labelName = ref('')
const linkType = ref('')
const keyPattern = ref('')
const urlTemplate = ref('')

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
    const res = await api<{ data: RequirementsConfig }>(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/config`)
    const cfg = res.data ?? {}
    loaded.value = { ...cfg }
    labelName.value = cfg.label_name ?? ''
    linkType.value = cfg.link_type ?? ''
    keyPattern.value = cfg.key_pattern ?? ''
    urlTemplate.value = cfg.url_template ?? ''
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
    const res = await api<{ data: RequirementsConfig }>(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/config`, {
      method: 'PUT',
      body: form(),
    })
    loaded.value = { ...(res.data ?? form()) }
    toast.success('Requirements extraction saved')
  } catch (err) {
    toast.error(failText('Requirements settings not saved', err))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="rq-h"
  >
    <header class="head">
      <div>
        <h2 id="rq-h">
          Requirements extraction
        </h2>
        <p class="hint">
          Which result labels and links carry requirement keys, how the key is
          read out of the value, and where the requirement lives.
        </p>
      </div>
    </header>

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
        <small>Which result label kind is a requirement. Empty disables the label source.</small>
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
        <small>Which result link type is a requirement. Empty disables the link source.</small>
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
        <small>Renders the external link for code-sourced requirements: {g0} whole match, {g1..} capture groups, {var.*} template variables.</small>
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
  font-size: var(--tor-text-sm);
}
.in:focus {
  border-color: var(--color-focus-ring);
  outline: none;
}
.in[aria-invalid='true'] {
  border-color: var(--color-intent-danger-text);
}
small {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
small.bad {
  color: var(--color-intent-danger-text);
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
/* the tier line (Block 0 R1, lib/viewport.ts) — was 700px */
@media (max-width: 640px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
