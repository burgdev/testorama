<script setup lang="ts">
/**
 * RequirementsConfigForm: the per-project requirements extraction config
 * (M1 Project tab). Independent label/link toggles (each may be ''=off),
 * a key_pattern regex (g1 when it has groups, else the whole match) and
 * a url_template with {g0}/{g1..}/{var.*} placeholders.
 *
 * Validation is honest: the regex is checked client-side (an invalid
 * pattern is never written: the error shows at the field and the last
 * saved value stands), everything else is the server's refusal, shown
 * at the form with the field keeping the user's text.
 * The full Requirements surface (list/matrix/detail) is M4 — this is
 * the extraction configuration only.
 *
 * AUTOSAVE (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave"): this is a STANDING setting, so every change persists at
 * once with no pending state (no Save button, no dirty or unsaved note,
 * no Discard). A text field commits on change (blur or Enter: the
 * native `change` event), never per keystroke; a write is silent on
 * success. The client's check gates the whole form's write, as the
 * Save button's disabled state did.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useWriteQueue } from './autosave'
import type { RequirementsConfig } from '@/api/types'

const props = defineProps<{ project: string }>()

const loaded = ref<RequirementsConfig>({})
const loading = ref(false)
const queue = useWriteQueue()
/** the last refused write's error, shown at the form (the field keeps the user's text) */
const saveError = ref('')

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

/** the write: the client's check gates it (an invalid pattern is never
 *  written, whatever else changed); silent on success; a refusal shows
 *  its error and the fields keep the user's text. The gate stands twice:
 *  here, so nothing is held for an empty write, and again when the write
 *  runs (a held write composes its body from the live state, and the
 *  pattern typed meanwhile may fail the check: the code review, item 2) */
function write(): void {
  if (patternError.value || loading.value) return
  queue.run(async () => {
    if (patternError.value) return
    saveError.value = ''
    try {
      const res = await api<{ data: RequirementsConfig }>(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/config`, {
        method: 'PUT',
        body: form(),
      })
      loaded.value = { ...(res.data ?? form()) }
    } catch (err) {
      saveError.value = failText('Requirements settings not saved', err)
    }
  })
}

/** a text field's commit (the native change event: blur or Enter) */
function commit(): void {
  if (patternError.value) return
  if (!dirty.value) return
  write()
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="rq-h"
  >
    <div class="head">
      <TorPaneHeader
        :level="2"
        title="Requirements extraction"
      />
      <p class="hint">
        Which result labels and links carry requirement keys, how the key is
        read out of the value, and where the requirement lives. Every change
        saves at once.
      </p>
    </div>
    <p
      v-if="saveError"
      class="state bad"
      role="alert"
      data-testid="rq-save-error"
    >
      {{ saveError }}
    </p>

    <div class="grid">
      <label class="field">
        <span>Label name</span>
        <input
          v-model="labelName"
          class="in tor-mono"
          type="text"
          placeholder="requirement (empty = off)"
          data-testid="rq-label"
          @change="commit"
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
          @change="commit"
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
          @change="commit"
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
          @change="commit"
        >
        <small>Renders the external link for code-sourced requirements: {g0} whole match, {g1..} capture groups, {var.*} template variables.</small>
      </label>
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
/* the refused write's line, under the heading */
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-intent-danger-text);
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
/* the tier line (Block 0 R1, lib/viewport.ts) — was 700px */
@media (max-width: 640px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
