<script setup lang="ts">
/**
 * IssueComposer (DETAIL V2 §3.3 + add-defect-issues task 3): the
 * copy-issue-text dialog — per-section checkboxes, the Markdown | plain
 * text toggle, a live preview off the SERVER's renderer (GET
 * /defects/{id}/issue-draft?sections=&format= — the same render the
 * create endpoint files), and Copy. The owner asked for a dialog here,
 * so it is one: a lightweight overlay, not a modal-first reflex.
 *
 * Esc closes it (the view's escClose asks first — the Esc ladder's
 * step 1); focus lands in the dialog on open.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{
  project: string
  defectId: string
  defectTitle: string
  open: boolean
}>()

const emit = defineEmits<{ close: [] }>()

const toast = useToastStore()

const SECTION_LABELS: Record<string, string> = {
  title: 'Title + defect short id',
  message: 'Assertion / representative message',
  trace: 'Traceback (collapsed)',
  history: 'History: recent occurrences (collapsed)',
  environment: 'Environment: branch, commit, build',
  cases: 'Affected test cases',
  frequency: 'Frequency summary',
  links: 'Links to the runs in this instance',
  pattern: 'The pattern regexes',
}

function sectionLabel(k: string): string {
  return SECTION_LABELS[k] ?? k
}

const available = ref<string[]>([])
const selected = ref<string[]>([])
const format = ref<'markdown' | 'text'>('markdown')
const title = ref('')
const body = ref('')
const loading = ref(false)
const copying = ref(false)
let seq = 0
let debounce: ReturnType<typeof setTimeout> | null = null

async function fetchDraft() {
  const mySeq = ++seq
  loading.value = true
  try {
    const params = new URLSearchParams()
    if (selected.value.length) params.set('sections', selected.value.join(','))
    params.set('format', format.value)
    const res = await api<{
      data: {
        title: string
        body: string
        available?: string[]
        defaults?: string[]
      }
    }>(`/api/v1/projects/${props.project}/defects/${props.defectId}/issue-draft`, {
      params: { sections: params.get('sections') ?? '', format: format.value },
    })
    if (mySeq !== seq) return
    title.value = res.data.title
    body.value = res.data.body
    if (res.data.available?.length && !available.value.length) {
      available.value = res.data.available
      selected.value = res.data.defaults?.length ? [...res.data.defaults] : [...res.data.available]
      // the defaults answer needs one refetch to render their preview
      queueRefetch()
    }
  } catch {
    if (mySeq === seq) body.value = ''
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

function queueRefetch() {
  if (debounce) clearTimeout(debounce)
  debounce = setTimeout(() => void fetchDraft(), 300)
}

function toggleSection(k: string) {
  const next = new Set(selected.value)
  if (next.has(k)) next.delete(k)
  else next.add(k)
  selected.value = [...next]
  queueRefetch()
}

function setFormat(f: 'markdown' | 'text') {
  if (format.value === f) return
  format.value = f
  queueRefetch()
}

const fullText = computed(() =>
  title.value ? `${title.value}\n\n${body.value}` : body.value,
)

async function copy() {
  if (!body.value || copying.value) return
  copying.value = true
  try {
    await navigator.clipboard.writeText(fullText.value)
    toast.success('Issue text copied.')
    emit('close')
  } catch {
    toast.info('Copy is unavailable in this context.')
  } finally {
    copying.value = false
  }
}

const panelEl = ref<HTMLElement | null>(null)

watch(
  () => props.open,
  async (open) => {
    if (!open) {
      available.value = []
      selected.value = []
      title.value = ''
      body.value = ''
      return
    }
    void fetchDraft()
    await nextTick()
    panelEl.value?.focus()
  },
)

function onKeydown(e: KeyboardEvent) {
  if (!props.open) return
  if (e.key === 'Escape') {
    e.stopPropagation()
    emit('close')
  }
}

// Esc while the dialog is open closes IT, never the view under it (the
// ladder's first rung) — a document listener so focus anywhere works;
// CAPTURE phase, mounted ONLY while open (a capture listener that
// swallowed every Esc while closed would starve the strips below)
watch(
  () => props.open,
  (open) => {
    if (open) document.addEventListener('keydown', onKeydown, true)
    else document.removeEventListener('keydown', onKeydown, true)
  },
  { immediate: true },
)
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown, true))
</script>

<template>
  <div
    v-if="open"
    class="composer-backdrop"
    @click.self="emit('close')"
  >
    <div
      ref="panelEl"
      class="composer"
      role="dialog"
      aria-modal="true"
      aria-label="Copy issue text"
      tabindex="-1"
      data-testid="issue-composer"
    >
      <div class="c-head">
        <h3>Copy issue text</h3>
        <button
          class="c-x"
          type="button"
          aria-label="Close the composer"
          data-testid="issue-composer-close"
          @click="emit('close')"
        >
          <TorIcon
            name="x"
            :size="13"
          />
        </button>
      </div>
      <p class="c-sub">
        What to include for "{{ defectTitle }}". The same renderer the Create-issue
        path files with.
      </p>

      <div class="c-body">
        <fieldset class="c-sections">
          <legend>Sections</legend>
          <label
            v-for="k in available"
            :key="k"
            class="c-check"
          >
            <input
              type="checkbox"
              :checked="selected.includes(k)"
              :data-testid="`composer-section-${k}`"
              @change="toggleSection(k)"
            >
            <span>{{ sectionLabel(k) }}</span>
          </label>
          <p
            v-if="!available.length"
            class="c-note"
          >
            {{ loading ? 'loading the sections…' : 'No sections answered for this defect.' }}
          </p>
        </fieldset>

        <div class="c-preview">
          <div class="c-preview-head">
            <div
              class="c-format"
              role="group"
              aria-label="Format"
            >
              <button
                type="button"
                class="c-fmt"
                :aria-pressed="format === 'markdown'"
                data-testid="composer-format-markdown"
                @click="setFormat('markdown')"
              >
                Markdown
              </button>
              <button
                type="button"
                class="c-fmt"
                :aria-pressed="format === 'text'"
                data-testid="composer-format-text"
                @click="setFormat('text')"
              >
                Plain text
              </button>
            </div>
            <span
              v-if="loading"
              class="c-note"
            >rendering…</span>
          </div>
          <p
            v-if="title"
            class="c-title"
          >
            {{ title }}
          </p>
          <pre class="c-pre tor-mono">{{ body || '(nothing selected)' }}</pre>
        </div>
      </div>

      <div class="c-foot">
        <button
          class="btn"
          type="button"
          @click="emit('close')"
        >
          Cancel
        </button>
        <button
          class="btn primary"
          type="button"
          :disabled="!body || copying"
          data-testid="issue-composer-copy"
          @click="copy"
        >
          {{ copying ? 'Copying…' : 'Copy' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.composer-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--tor-space-4);
  background: color-mix(in oklab, var(--color-bg-canvas) 60%, transparent);
}
.composer {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  width: min(860px, 100%);
  max-height: min(80vh, 720px);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, var(--tor-radius-control));
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.composer:focus-visible {
  outline: 2px solid var(--color-focus-ring);
}
.c-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.c-head h3 {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
}
.c-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-lg);
  line-height: 1;
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.c-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.c-sub {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.c-body {
  display: grid;
  grid-template-columns: minmax(220px, 280px) minmax(0, 1fr);
  gap: var(--tor-space-3);
  min-height: 0;
}
/* the tier line (Block 0 R1, lib/viewport.ts) — was 720px */
@media (max-width: 640px) {
  .c-body {
    grid-template-columns: minmax(0, 1fr);
  }
}
.c-sections {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-self: start;
}
.c-sections legend {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
  padding: 0 4px;
}
.c-check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  cursor: pointer;
}
.c-check input {
  accent-color: var(--color-intent-primary-bg);
}
.c-preview {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-height: 0;
}
.c-preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.c-format {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.c-fmt {
  border: 0;
  padding: 3px 12px;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.c-fmt[aria-pressed='true'] {
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
}
.c-fmt:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.c-title {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.c-pre {
  flex: 1;
  min-height: 180px;
  max-height: 46vh;
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.c-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.c-foot {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
}
.btn {
  height: 30px;
  padding: 0 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
</style>
