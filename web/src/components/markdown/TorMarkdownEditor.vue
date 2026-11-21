<script lang="ts">
/** the attachment caps (the comment plane's law: 5 files, 4 MiB each). */
export const MAX_FILES = 5
export const MAX_FILE_BYTES = 4 << 20
</script>

<script setup lang="ts">
/**
 * TorMarkdownEditor (openspec fix-case-view, the markdown foundation):
 * the GitLab-style write/preview composer every Testorama-authored
 * markdown surface uses (the comments redesign first). WRITE pane is a
 * plain textarea with a small syntax toolbar; PREVIEW renders the SAME
 * foundation (TorMarkdown) with the local files standing in for the
 * not-yet-uploaded attachments.
 *
 * IMAGE RULES (spec 3c): pasted/dropped files stay CLIENT-SIDE — the
 * editor inserts ![name](attachment:name) at the caret and collects the
 * File; submit uploads them WITH the comment (no staging blobs, the
 * 5x4MiB cap applies here, PATCH-edit can never add attachments).
 */
import { computed, ref, useModel } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import TorMarkdown from '@/components/markdown/TorMarkdown.vue'

const props = withDefaults(
  defineProps<{
    project: string
    placeholder?: string
    /** false hides the attach affordances (surfaces without the blob lane) */
    canAttach?: boolean
    /** the aria-label naming the textarea */
    label?: string
    rows?: number
    testid?: string
    /** the markdown body (v-model) */
    modelValue?: string
    /** the held files (v-model:files) — uploaded by the caller on submit */
    files?: File[]
  }>(),
  {
    placeholder: '',
    canAttach: true,
    label: 'Markdown editor',
    rows: 4,
    testid: 'md-editor',
    modelValue: '',
    files: () => [],
  },
)

const emit = defineEmits<{ submit: [] }>()

/** the markdown body (v-model) */
const body = useModel(props, 'modelValue')
/** the held files (v-model:files) — uploaded by the caller on submit */
const files = useModel(props, 'files')

// ── write/preview ────────────────────────────────────────────────────────

type Mode = 'write' | 'preview'
const mode = ref<Mode>('write')

// ── the held files: client-side, submitted with the comment ─────────────

const fileInput = ref<HTMLInputElement | null>(null)
const textarea = ref<HTMLTextAreaElement | null>(null)
const dragging = ref(false)

function nameTaken(name: string): boolean {
  return files.value.some((f) => f.name === name) || body.value.includes(`attachment:${name}`)
}

function heldBytes(): number {
  return files.value.reduce((n, f) => n + f.size, 0)
}

/** take files: cap count + size per file; insert ![name](attachment:name). */
function takeFiles(incoming: File[]) {
  const accepted: File[] = []
  let rejectedSize = 0
  let rejectedCount = 0
  for (const f of incoming) {
    if (files.value.length + accepted.length >= MAX_FILES) {
      rejectedCount++
      continue
    }
    if (f.size > MAX_FILE_BYTES) {
      rejectedSize++
      continue
    }
    accepted.push(f)
  }
  // silent-ish: the chips below carry the state; over-cap drops are
  // visible in the count (n/5) and size (the 4 MiB law rides the title)
  void rejectedSize
  void rejectedCount
  if (!accepted.length) return
  let insert = ''
  const renamed: File[] = []
  for (const f of accepted) {
    // unique the name against held files + existing refs
    let name = f.name || 'attachment'
    const dot = name.lastIndexOf('.')
    let n = 2
    while (nameTaken(name)) {
      const base = dot > 0 ? name.slice(0, dot) : name
      const ext = dot > 0 ? name.slice(dot) : ''
      name = `${base}-${n}${ext}`
      n++
    }
    renamed.push(new File([f], name, { type: f.type || 'application/octet-stream' }))
    insert += insert ? '\n' : ''
    insert += `![${name}](attachment:${name})`
  }
  insertAtCaret(`\n${insert}\n`)
  files.value = [...files.value, ...renamed]
}

function insertAtCaret(text: string) {
  const ta = textarea.value
  if (!ta) {
    body.value += text
    return
  }
  const start = ta.selectionStart ?? body.value.length
  const end = ta.selectionEnd ?? start
  body.value = body.value.slice(0, start) + text + body.value.slice(end)
  void Promise.resolve().then(() => {
    ta.focus()
    const at = start + text.length
    ta.setSelectionRange(at, at)
  })
}

function dropFile(i: number) {
  files.value = files.value.filter((_, idx) => idx !== i)
}

function onPick(ev: Event) {
  const input = ev.target as HTMLInputElement
  takeFiles([...(input.files ?? [])])
  input.value = ''
}

function onPaste(ev: ClipboardEvent) {
  const pasted = [...(ev.clipboardData?.files ?? [])]
  if (pasted.length) {
    ev.preventDefault()
    takeFiles(pasted)
  }
}

function onDrop(ev: DragEvent) {
  dragging.value = false
  const dropped = [...(ev.dataTransfer?.files ?? [])]
  if (dropped.length) {
    ev.preventDefault()
    takeFiles(dropped)
  }
}

// ── the syntax toolbar (wrap/insert at the selection) ───────────────────

interface Tool {
  key: string
  icon: string
  label: string
  wrap?: [string, string]
  prefix?: string
}

const TOOLS: Tool[] = [
  { key: 'bold', icon: 'bold', label: 'Bold', wrap: ['**', '**'] },
  { key: 'italic', icon: 'italic', label: 'Italic', wrap: ['*', '*'] },
  { key: 'strike', icon: 'strikethrough', label: 'Strikethrough', wrap: ['~~', '~~'] },
  { key: 'code', icon: 'code', label: 'Code', wrap: ['`', '`'] },
  { key: 'link', icon: 'link', label: 'Link', wrap: ['[', '](https://)'] },
  { key: 'list', icon: 'list', label: 'Bulleted list', prefix: '- ' },
  { key: 'quote', icon: 'quote', label: 'Quote', prefix: '> ' },
]

function applyTool(t: Tool) {
  const ta = textarea.value
  const start = ta?.selectionStart ?? body.value.length
  const end = ta?.selectionEnd ?? start
  const sel = body.value.slice(start, end)
  if (t.wrap) {
    const next = `${t.wrap[0]}${sel || t.label.toLowerCase()}${t.wrap[1]}`
    body.value = body.value.slice(0, start) + next + body.value.slice(end)
    void Promise.resolve().then(() => {
      ta?.focus()
      const s = start + t.wrap![0].length
      ta?.setSelectionRange(s, s + (sel || t.label.toLowerCase()).length)
    })
  } else if (t.prefix) {
    const prefix = t.prefix
    const lineStart = body.value.lastIndexOf('\n', Math.max(0, start - 1)) + 1
    body.value = body.value.slice(0, lineStart) + prefix + body.value.slice(lineStart)
    void Promise.resolve().then(() => {
      ta?.focus()
      ta?.setSelectionRange(start + prefix.length, start + prefix.length)
    })
  }
}

// ── preview: the local files stand in for the not-yet-uploaded refs ─────

const localFiles = computed(() => {
  const m = new Map<string, File>()
  for (const f of files.value) m.set(f.name, f)
  return m
})

const totalKb = computed(() => Math.round(heldBytes() / 1024))

function onKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('submit')
  }
}

void props
</script>

<template>
  <div
    class="tme"
    :class="{ dragging }"
    :data-testid="testid"
    @dragover.prevent="dragging = true"
    @dragleave="dragging = false"
    @drop="onDrop"
  >
    <div class="tme-bar">
      <div
        class="tme-mode"
        role="group"
        :aria-label="`${label} mode`"
      >
        <button
          class="tme-mode-btn"
          type="button"
          :class="{ on: mode === 'write' }"
          :aria-pressed="mode === 'write'"
          :data-testid="`${testid}-write`"
          @click="mode = 'write'"
        >
          Write
        </button>
        <button
          class="tme-mode-btn"
          type="button"
          :class="{ on: mode === 'preview' }"
          :aria-pressed="mode === 'preview'"
          :data-testid="`${testid}-preview`"
          @click="mode = 'preview'"
        >
          Preview
        </button>
      </div>
      <div
        v-if="mode === 'write'"
        class="tme-tools"
        role="toolbar"
        aria-label="Formatting"
      >
        <button
          v-for="t in TOOLS"
          :key="t.key"
          class="tme-tool"
          type="button"
          :title="t.label"
          :aria-label="t.label"
          :data-testid="`${testid}-tool-${t.key}`"
          @click="applyTool(t)"
        >
          <TorIcon
            :name="t.icon"
            :size="13"
          />
        </button>
      </div>
    </div>

    <textarea
      v-show="mode === 'write'"
      ref="textarea"
      v-model="body"
      class="tme-input"
      :rows="rows"
      :placeholder="placeholder"
      :aria-label="label"
      :data-testid="`${testid}-input`"
      @paste="onPaste"
      @keydown="onKeydown"
    />
    <div
      v-if="mode === 'preview'"
      class="tme-preview"
      :data-testid="`${testid}-preview-pane`"
    >
      <TorMarkdown
        v-if="body.trim()"
        :body="body"
        :project="project"
        :local-files="localFiles"
      />
      <p
        v-else
        class="tme-preview-empty"
      >
        Nothing to preview yet.
      </p>
    </div>

    <div
      v-if="canAttach && files.length"
      class="tme-files"
    >
      <span
        v-for="(f, i) in files"
        :key="f.name + i"
        class="tme-file"
        :title="`${f.name} · ${(f.size / 1024 / 1024).toFixed(1)} MiB (cap 4 MiB)`"
      >
        <TorIcon
          name="image"
          :size="12"
        />
        {{ f.name }}
        <button
          class="tme-file-x"
          type="button"
          title="drop attachment"
          :aria-label="`drop attachment ${f.name}`"
          @click="dropFile(i)"
        >
          <TorIcon
            name="x"
            :size="11"
          />
        </button>
      </span>
    </div>

    <div class="tme-row">
      <button
        v-if="canAttach"
        class="tme-attach"
        type="button"
        :disabled="files.length >= MAX_FILES"
        :title="`attach up to ${MAX_FILES} files, 4 MiB each`"
        :data-testid="`${testid}-attach`"
        @click="fileInput?.click()"
      >
        <TorIcon
          name="image"
          :size="12"
        />
        attach ({{ files.length }}/{{ MAX_FILES }})
      </button>
      <input
        ref="fileInput"
        type="file"
        multiple
        class="tor-sr"
        accept="image/*,text/*,.log,.json,.txt,.har"
        @change="onPick"
      >
      <span
        v-if="files.length"
        class="tme-bytes tor-nums"
      >{{ totalKb }} KB held</span>
      <span class="tme-spacer" />
      <span class="tme-hint">markdown · Ctrl+Enter posts</span>
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped>
.tme {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-2) var(--tor-space-3);
  transition: border-color var(--tor-motion-fast) var(--tor-ease-out);
}
.tme.dragging {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.tme-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.tme-mode {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-control-bg);
}
.tme-mode-btn {
  appearance: none;
  border: 0;
  padding: 3px 12px;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.tme-mode-btn + .tme-mode-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.tme-mode-btn.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.tme-mode-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tme-tools {
  display: inline-flex;
  align-items: center;
  gap: 1px;
}
.tme-tool {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  width: 26px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.tme-tool:hover,
.tme-tool:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.tme-tool:focus-visible {
  outline: 2px solid var(--color-focus-ring);
}
.tme-input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  resize: vertical;
}
.tme-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.tme-preview {
  min-height: 96px;
  padding: 8px 10px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.tme-preview-empty {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.tme-files {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.tme-file {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tme-file-x {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  display: inline-flex;
  padding: 1px;
}
.tme-file-x:hover {
  color: var(--color-intent-danger-text);
}
.tme-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.tme-attach {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.tme-attach:hover:not(:disabled),
.tme-attach:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tme-attach:disabled {
  opacity: 0.5;
  cursor: default;
}
.tme-bytes {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.tme-spacer {
  flex: 1;
}
.tme-hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
</style>
