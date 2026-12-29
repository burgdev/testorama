<script setup lang="ts">
/**
 * IssueComposer (DETAIL V2 §3.3 + add-defect-issues task 3; S4: the
 * engine migration): the copy-issue-text DIALOG — per-section
 * checkboxes, the Markdown | plain text toggle, a live preview off the
 * SERVER's renderer (GET /defects/{id}/issue-draft?sections=&format=
 * — the same render the create endpoint files), and Copy.
 *
 * THE ENGINE IS TorDialog (add-design-system §7.8's ladder verdict:
 * "right rung, wrong engine" → S4): the layer stack owns Esc, focus
 * and containment; the composer's own document-capture key listener is
 * gone. Copy runs through lib/clipboard (L3) and announces into the
 * polite #tor-live region — no toast for copy, ever (§5.2).
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import { copyText } from '@/lib/clipboard'
import { announce } from '@/components/ui/layers'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = defineProps<{
  project: string
  defectId: string
  defectTitle: string
  open: boolean
}>()

const emit = defineEmits<{ close: [] }>()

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
  // lib/clipboard's layer-aware fallback (works over plain http from
  // inside the dialog); the polite region carries the feedback
  const ok = await copyText(fullText.value)
  announce(ok ? 'Issue text copied' : 'Copy is unavailable in this context')
  copying.value = false
  if (ok) emit('close')
}

/** the host-driven close path (Esc/×/Cancel all funnel through the
 *  dialog's update:open); the state resets for the next open */
function onRequestClose(): void {
  emit('close')
}

watch(
  () => props.open,
  (open) => {
    if (!open) {
      available.value = []
      selected.value = []
      title.value = ''
      body.value = ''
      return
    }
    void fetchDraft()
  },
)
</script>

<template>
  <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: transient rides the tag line -->
  <TorDialog transient :open="open" title="Copy issue text" :width="640" data-testid="issue-composer" @update:open="(v: boolean) => !v && onRequestClose()">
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
          class="c-check tor-hit"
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
          :aria-busy="loading || undefined"
        >
          {{ loading ? 'Loading the sections…' : 'No sections answered for this defect.' }}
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
              class="c-fmt tor-ring-inset tor-hit"
              :aria-pressed="format === 'markdown'"
              data-testid="composer-format-markdown"
              @click="setFormat('markdown')"
            >
              Markdown
            </button>
            <button
              type="button"
              class="c-fmt tor-ring-inset tor-hit"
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
            aria-busy="true"
          ><TorIcon
            name="refresh"
            :size="12"
            class="tor-spin"
            aria-hidden="true"
          />Rendering the preview…</span>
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

    <template #footer>
      <button
        class="btn tor-hit"
        type="button"
        @click="onRequestClose()"
      >
        Cancel
      </button>
      <button
        class="btn primary tor-hit"
        type="button"
        :disabled="!body || copying"
        data-testid="issue-composer-copy"
        @click="copy"
      >
        {{ copying ? 'Copying…' : 'Copy' }}
      </button>
    </template>
  </TorDialog>
</template>

<style scoped>
.c-sub {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.c-body {
  display: grid;
  grid-template-columns: minmax(200px, 240px) minmax(0, 1fr);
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
.c-title {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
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
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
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
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* each option is a row of its own */
  .c-check {
    min-height: 44px;
  }
  .c-format {
    overflow: visible;
  }
  .c-fmt:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .c-fmt:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
  /* each option row stands 44 of its own: the 6 px gap between rows was
   * room the bands no longer need (the UI review of lot 3, F-6) */
  .c-sections {
    gap: 0;
  }
}
</style>
