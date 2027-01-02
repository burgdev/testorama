<script lang="ts">
import { MAX_FILES, MAX_FILE_BYTES } from './torMarkdownEditor.model'

/** the attachment caps live in ./torMarkdownEditor.model
 *  (fix-micro-2026-12-06 item 14: an SFC's named exports are invisible
 *  to the plain TypeScript server); re-exported here for compatibility */
export { MAX_FILES, MAX_FILE_BYTES } from './torMarkdownEditor.model'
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
 *
 * THE MOBILE CHROME (fix-mobile-defects-comments §4, the opus advisor's
 * ruling, 2026-11-21: KEEP THE TEXTAREA, FIX ITS CHROME — a native
 * textarea IS the best mobile input: IME/autocorrect/dictation/text
 * handles for free; CM6 is a later owner-gated upgrade, the probe stays
 * unwired in _work/). The concrete fixes, each keyed to its law:
 *   - the 14px input font → 16px on touch (iOS zooms any focused
 *     input under 16px — the main pain), via max(--tor-text-md, 16px)
 *     so the parity scale's 15px cannot sneak under the threshold
 *   - the toolbar owns its row at compact with touch-scroll fades;
 *     tool targets are 44px under (hover:none) (today 26×24)
 *   - the Ctrl+Enter hint only where a keyboard exists
 *     (@media (hover: hover) and (pointer: fine)) + enterkeyhint="enter"
 *     (a MULTILINE composer with list-continue: 'enter' is the honest
 *     key — iOS 'done' reads as dismiss)
 *   - @pointerdown.prevent on the tool buttons (a toolbar tap used to
 *     blur the textarea and close the phone keyboard)
 *   - insertions go through execCommand('insertText') /
 *     setRangeText — the whole-value rewrites wiped native undo
 *   - Enter continues `- ` / `* ` / `1. ` lists (exit on the empty
 *     item), skipped while isComposing
 *   - field-sizing: content growth (rows stays the fallback)
 *   - over-cap file drops get REAL feedback (the counts were voided)
 *   - Ctrl+Enter skips isComposing
 */
import { computed, onBeforeUnmount, ref, useModel } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorMarkdown from '@/components/markdown/TorMarkdown.vue'
import { useScrollFades } from '@/composables/useScrollFades'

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

/** the over-cap feedback line (role=status, quiet, self-clearing) —
 *  the voided rejection counters became real words (§4) */
const notice = ref('')
let noticeTimer: ReturnType<typeof setTimeout> | null = null

function say(msg: string) {
  notice.value = msg
  if (noticeTimer) clearTimeout(noticeTimer)
  noticeTimer = setTimeout(() => {
    notice.value = ''
  }, 4000)
}

onBeforeUnmount(() => {
  if (noticeTimer) clearTimeout(noticeTimer)
})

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
  // REAL feedback (§4): the caps were silent drops before — the held
  // count could only drift, never say why
  if (rejectedSize)
    say(
      rejectedSize === 1
        ? 'not attached: 1 file is over the 4 MiB cap'
        : `not attached: ${rejectedSize} files are over the 4 MiB cap`,
    )
  else if (rejectedCount) say(`file cap reached: ${MAX_FILES} held is the most`)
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
  insertAtSelection(`\n${insert}\n`)
  files.value = [...files.value, ...renamed]
}

// ── undo-safe edits (§4: the whole-value rewrites wiped native undo) ────
//
// execCommand('insertText') keeps the browser's native undo stack and
// fires input natively (v-model follows); where it refuses (jsdom,
// exotic engines) setRangeText + a dispatched input is the fallback.

function execEdit(cmd: 'insertText' | 'delete', text = ''): boolean {
  try {
    return document.execCommand(cmd, false, text)
  } catch {
    return false
  }
}

/** replace [from,to) with text, then place the caret (a point) or a
 *  SELECTION (a [from,to] pair — the wrap tools re-select the inner
 *  text so a bare Bold tap leaves it ready to type over) */
function replaceRange(from: number, to: number, text: string, caret?: number | [number, number]) {
  const ta = textarea.value
  if (!ta) {
    body.value = body.value.slice(0, from) + text + body.value.slice(to)
    return
  }
  ta.focus()
  ta.setSelectionRange(from, to)
  if (!(text === '' ? execEdit('delete') : execEdit('insertText', text))) {
    ta.setRangeText(text, from, to, 'end')
    ta.dispatchEvent(new Event('input', { bubbles: true }))
  }
  if (typeof caret === 'number') ta.setSelectionRange(caret, caret)
  else if (caret) ta.setSelectionRange(caret[0], caret[1])
}

function insertAtSelection(text: string) {
  const ta = textarea.value
  const start = ta?.selectionStart ?? body.value.length
  const end = ta?.selectionEnd ?? start
  replaceRange(start, end, text)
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
    const middle = sel || t.label.toLowerCase()
    // the wrap path SELECTS the middle (the review's must-fix 1: the
    // caret-only restore left 'bold' collapsed at its end — the old
    // editor left the inner text selected, ready to type over)
    const s = start + t.wrap[0].length
    replaceRange(start, end, `${t.wrap[0]}${middle}${t.wrap[1]}`, [s, s + middle.length])
  } else if (t.prefix) {
    const prefix = t.prefix
    const lineStart = body.value.lastIndexOf('\n', Math.max(0, start - 1)) + 1
    replaceRange(lineStart, lineStart, prefix, start + prefix.length)
  }
}

// ── the toolbar's touch-scroll affordance (§4: own row at compact) ──────

const toolsEl = ref<HTMLElement | null>(null)
const toolsFade = useScrollFades(toolsEl)

// ── preview: the local files stand in for the not-yet-uploaded refs ─────

const localFiles = computed(() => {
  const m = new Map<string, File>()
  for (const f of files.value) m.set(f.name, f)
  return m
})

const totalKb = computed(() => Math.round(heldBytes() / 1024))

// ── keys: Ctrl+Enter posts, Enter continues lists (§4) ─────────────────

/** the list prefix a bare Enter continues under the caret: `- `/`* `/`+ `
 *  and `1. `/`1) ` (numbered entries increment); null = not a list.
 *  markerLen is the consumed prefix's length — the empty rest exits. */
function listPrefixOf(line: string): { next: string; markerLen: number } | null {
  const m = /^(\s*)(?:([-*+])\s|(\d+)([.)])\s)/.exec(line)
  if (!m) return null
  const next =
    m[3] !== undefined ? `${m[1] ?? ''}${Number(m[3]) + 1}${m[4] ?? '.'} ` : `${m[1] ?? ''}${m[2] ?? '-'} `
  return { next, markerLen: m[0].length }
}

function onKeydown(e: KeyboardEvent) {
  // IME composition owns the keys while it runs — neither submit nor
  // list continuation may fire mid-composition (§4)
  if (e.isComposing) return
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('submit')
    return
  }
  if (e.key !== 'Enter' || e.shiftKey || e.ctrlKey || e.metaKey || e.altKey) return
  const ta = textarea.value
  if (!ta) return
  const start = ta.selectionStart ?? ta.value.length
  const end = ta.selectionEnd ?? start
  if (start !== end) return // a selection is never list-continued
  const lineStart = ta.value.lastIndexOf('\n', Math.max(0, start - 1)) + 1
  const line = ta.value.slice(lineStart, start)
  const p = listPrefixOf(line)
  if (p == null) return
  e.preventDefault()
  // the empty item exits the list (GitLab/GitHub behavior); anything
  // else continues it on a fresh line
  if (!line.slice(p.markerLen).trim()) {
    replaceRange(lineStart, start, '')
  } else {
    replaceRange(start, end, `\n${p.next}`)
  }
}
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
          class="tme-mode-btn tor-ring-inset tor-hit"
          type="button"
          :class="{ on: mode === 'write' }"
          :aria-pressed="mode === 'write'"
          :data-testid="`${testid}-write`"
          @click="mode = 'write'"
        >
          Write
        </button>
        <button
          class="tme-mode-btn tor-ring-inset tor-hit"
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
        ref="toolsEl"
        class="tme-tools"
        role="toolbar"
        aria-label="Formatting"
        :data-scroll="toolsFade"
      >
        <!-- pointerdown.prevent (§4): the tap never blurs the textarea,
             so the phone keyboard stays up while the tool applies -->
        <button
          v-for="t in TOOLS"
          :key="t.key"
          class="tme-tool tor-ring-inset"
          type="button"
          :title="t.label"
          :aria-label="t.label"
          :data-testid="`${testid}-tool-${t.key}`"
          @pointerdown.prevent
          @click="applyTool(t)"
        >
          <TorIcon
            :name="t.icon"
            :size="14"
          />
        </button>
      </div>
    </div>

    <textarea
      v-show="mode === 'write'"
      ref="textarea"
      v-model="body"
      class="tme-input tor-ring-inset"
      :rows="rows"
      :placeholder="placeholder"
      :aria-label="label"
      :data-testid="`${testid}-input`"
      enterkeyhint="enter"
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
            :size="12"
          />
        </button>
      </span>
    </div>

    <!-- the footer (§3/§4): two clusters — attach+bytes left, the hint
         and the caller's actions right. Labels never break mid-word;
         a cluster that cannot fit wraps WHOLE to its own line -->
    <div class="tme-row">
      <div class="tme-cluster">
        <button
          v-if="canAttach"
          class="tme-attach"
          type="button"
          :disabled="files.length >= MAX_FILES"
          :title="`Attach up to ${MAX_FILES} files, 4 MiB each`"
          :data-testid="`${testid}-attach`"
          @click="fileInput?.click()"
        >
          <TorIcon
            name="image"
            :size="12"
          />
          Attach ({{ files.length }}/{{ MAX_FILES }})
        </button>
        <!-- named and out of the Tab order (the settings import input's
             form): the Attach button is the one path to the picker. An
             editor that takes no files holds no input, so no picker is
             offered that the page does not have -->
        <input
          v-if="canAttach"
          ref="fileInput"
          type="file"
          multiple
          class="tor-sr"
          aria-label="Attach files"
          tabindex="-1"
          accept="image/*,text/*,.log,.json,.txt,.har"
          @change="onPick"
        >
        <span
          v-if="files.length"
          class="tme-bytes tor-nums"
        >{{ totalKb }} KB held</span>
      </div>
      <div class="tme-cluster tme-right">
        <!-- touch-honest (§3): Ctrl+Enter is a KEYBOARD fact — the kbd
             half of the hint only renders where one exists -->
        <span class="tme-hint">markdown <span class="kbd">· Ctrl+Enter posts</span></span>
        <slot name="actions" />
      </div>
    </div>
    <p
      v-if="notice"
      class="tme-note"
      role="status"
      data-testid="md-editor-note"
    >
      {{ notice }}
    </p>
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
/* fix-contrast-sites-3: the active pill's label reads the PRIMARY tier on the
 * drag fill. In the drag state three washes stack under the label — the
 * drag's accent wash (a background shorthand, which REPLACES the editor's
 * rest ground, so the stack stands on the host's own surface: the canvas,
 * or the description card's), the segment control's, the pill's band — and
 * the nav active ink read 4.49:1 light and 4.47:1 dark on them (under AA;
 * 4.90:1 light and 4.18:1 dark on the description card's surface). The same
 * step-up shape as the editor's four muted words below (the drag root's
 * compound, then the word's): 8.91:1 light and 6.87:1 dark on the canvas,
 * 9.69:1 and 6.42:1 on the card. The band, the weight and aria-pressed carry
 * the active state (never colour alone); at rest nothing moves (5.55:1 and
 * 5.14:1) */
.tme.dragging .tme-mode-btn.on {
  color: var(--color-text-primary);
}
.tme-tools {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  min-width: 0;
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
  -webkit-tap-highlight-color: transparent;
}
.tme-tool:hover,
.tme-tool:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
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
  /* §4: the box grows with its content where field-sizing is
   * supported (Chromium/Safari); the rows attribute stays the
   * fallback everywhere else. The cap keeps a long note from
   * owning the whole viewport — it scrolls past 50vh */
  field-sizing: content;
  max-height: 50vh;
  overflow-y: auto;
  resize: vertical;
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
/* the footer (§3): two clusters, labels nowrap — a cluster wraps WHOLE,
 * so "Attach (0/5)" and the hint never break mid-label */
.tme-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.tme-cluster {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.tme-cluster.tme-right {
  flex-wrap: wrap;
  justify-content: flex-end;
  row-gap: 4px;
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
  white-space: nowrap;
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
  white-space: nowrap;
}
.tme-hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}
/* touch-honest (§3): the kbd half renders only where a keyboard
 * exists — hover+fine pointer; a phone never promises Ctrl */
.tme-hint .kbd {
  display: none;
}
@media (hover: hover) and (pointer: fine) {
  .tme-hint .kbd {
    display: inline;
  }
}
/* §4: the over-cap feedback line */
.tme-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
/* L21, the muted-on-fill law (fix-markdown-editor-drag-fill-words): the
 * drag-over is hover's sibling, a pointer state the `dragging` class
 * toggles (@dragover sets it; dragleave and drop clear it), so the four
 * muted words on its fill step to the secondary tier while it lasts.
 * The plain rules keep the muted token: at rest they sit on the surface
 * ramp. One rule, each selector leading its own: the step-up line's
 * shape (the fill's compound, then the word's) */
.tme.dragging .tme-preview-empty,
.tme.dragging .tme-bytes,
.tme.dragging .tme-hint,
.tme.dragging .tme-note {
  color: var(--color-text-secondary);
}

/* ── §4: the touch chrome ────────────────────────────────────────────
 * iOS Safari zooms any focused input whose font is under 16px — the
 * 14px body size made every focus jump the viewport. max() holds 16
 * even inside the parity scale (where --tor-text-md is 15px). */
@media (hover: none) and (pointer: coarse) {
  .tme-input {
    font-size: max(var(--tor-text-md), 16px);
  }
  /* real thumb targets for the tools (WCAG 2.5.8's 44px guidance —
   * the viewport.ts §2.6 law: touch affordance keys on hover, never
   * on width: a 1024px tablet gets them too) */
  .tme-tool {
    width: 44px;
    height: 44px;
    /* 44 wide in a short row too: the toolbar scrolls, never squeezes */
    flex-shrink: 0;
  }
  .tme-mode-btn {
    min-height: 36px;
  }
  .tme-attach {
    min-height: 44px;
  }
}

/* ── compact (≤640, the tier literal): the toolbar owns its row and
 * touch-scrolls with edge fades when it cannot fit (§4) ───────────── */
@media (max-width: 640px) {
  .tme-bar {
    flex-wrap: wrap;
    row-gap: var(--tor-space-2);
  }
  .tme-tools {
    order: 3;
    flex: 1 1 100%;
    overflow-x: auto;
    scrollbar-width: none;
    scroll-snap-type: x proximity;
    -webkit-overflow-scrolling: touch;
    overscroll-behavior-x: contain;
    padding-bottom: 2px;
  }
  .tme-tools::-webkit-scrollbar {
    display: none;
  }
  .tme-tools > * {
    scroll-snap-align: start;
  }
  /* the EDGE LAW (the listsMobile §2.3 gate): 'start' = more tools to
   * the RIGHT, so the gradient points `to left` and the RIGHT edge
   * dissolves; 'end' mirrors it */
  .tme-tools[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 28px);
  }
  .tme-tools[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 28px);
  }
  .tme-tools[data-scroll='middle'] {
    mask-image:
      linear-gradient(to left, transparent 0, #fff 28px),
      linear-gradient(to right, transparent 0, #fff 28px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
  }
}
/* openspec fix-touch-rest (item 6b): above the phone's tier, where the
 * toolbar does not scroll, its 44 px tools wrap to a second line rather
 * than be cut by the bar */
@media (pointer: coarse) and (min-width: 641px) {
  .tme-tools {
    flex-wrap: wrap;
  }
}
/* openspec fix-touch-rest (item 6b): the mode switch keeps to the bar's first
 * line: Preview removes the tools, and a centred switch would move up */
@media (hover: none) and (pointer: coarse) and (min-width: 641px) {
  .tme-mode {
    align-self: flex-start;
    margin-top: calc((44px - 38px) / 2);
  }
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the segmented switch: its clip box cut the bands, so it lets them
   * through and the end segments carry the corners it rounded */
  .tme-mode {
    overflow: visible;
  }
  .tme-mode-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .tme-mode-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}
</style>
