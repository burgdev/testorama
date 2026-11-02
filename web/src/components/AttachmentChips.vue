<script setup lang="ts">
/**
 * AttachmentChips (add-ui-complete P2): one chip per result attachment —
 * type icon (TorIcon), name, human size, honest missed state (pruned
 * blob), inline preview for images/text, download link. Previews and
 * downloads fetch through the client (auth headers) via object URLs; the
 * viewer's serving path applies the strict inline allowlist server-side.
 */
import { ref } from 'vue'
import { downloadUrl, storedKey } from '@/api/client'
import type { AttachmentInfo } from '@/api/types'
import TorIcon from './TorIcon.vue'

defineProps<{
  project: string
  testrunId: string
  attachments: AttachmentInfo[]
  /** compact = row of chips (pane header); full = stacked with preview */
  compact?: boolean
}>()

const open = ref<string | null>(null)
const preview = ref<{ url: string; kind: 'image' | 'text'; text?: string; name: string } | null>(null)
const busy = ref('')

/** Coarse type icon from mime + name (one icon per concept, DESIGN.md). */
function iconFor(a: AttachmentInfo): string {
  const m = a.mime.toLowerCase()
  const n = a.name.toLowerCase()
  if (m.startsWith('image/')) return 'image'
  if (m.startsWith('video/')) return 'file'
  if (m.includes('json') || m.includes('xml') || m.startsWith('text/')) return 'file'
  if (n.endsWith('.zip') || n.endsWith('.tar') || n.endsWith('.gz')) return 'download'
  return 'file'
}

function kindFor(a: AttachmentInfo): 'image' | 'text' | null {
  const m = a.mime.toLowerCase()
  if (m.startsWith('image/') && m !== 'image/svg+xml') return 'image'
  if (m.startsWith('text/') || m === 'application/json') return 'text'
  return null
}

/** Inline preview: images render, text shows as pre (bounded). */
async function togglePreview(a: AttachmentInfo) {
  if (a.missed) return
  if (preview.value?.url && preview.value.name === a.name) {
    closePreview()
    return
  }
  const kind = kindFor(a)
  if (!kind) return
  busy.value = a.hash
  try {
    const resp = await fetch(a.url, { headers: authHeaders() })
    if (!resp.ok) throw new Error(`preview HTTP ${resp.status}`)
    if (kind === 'image') {
      const blob = await resp.blob()
      closePreview()
      preview.value = { url: URL.createObjectURL(blob), kind, name: a.name }
    } else {
      const text = await resp.text()
      closePreview()
      preview.value = { url: '', kind, text: text.slice(0, 8000), name: a.name }
    }
  } catch {
    /* preview is enhancement: silent degrade, download still works */
  } finally {
    busy.value = ''
  }
}

function closePreview() {
  if (preview.value?.url) URL.revokeObjectURL(preview.value.url)
  preview.value = null
}

function authHeaders(): Record<string, string> {
  const key = storedKey()
  return key ? { Authorization: `Bearer ${key}` } : {}
}

function humanSize(bytes: number): string {
  if (bytes < 1024) return `${bytes}B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)}KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)}MB`
}

async function download(a: AttachmentInfo) {
  busy.value = a.hash
  try {
    await downloadUrl(a.url, a.name)
  } catch {
    /* toast handled by caller surface — keep silent here */
  } finally {
    busy.value = ''
  }
}

defineExpose({ open })
</script>

<template>
  <div
    class="chips"
    :class="{ compact }"
    data-testid="attachment-chips"
  >
    <span
      v-if="!attachments.length"
      class="none"
    >No attachments</span>
    <div
      v-for="a in attachments"
      :key="a.hash + a.name"
      class="chip"
      :class="{ missed: a.missed }"
      :title="a.missed
        ? `${a.name} — blob pruned/missing (placeholder only, never fabricated bytes)`
        : `${a.name} · ${a.mime} · ${humanSize(a.size)}`"
    >
      <span
        class="chip-icon"
        aria-hidden="true"
      ><TorIcon
        :name="iconFor(a)"
        :size="13"
      /></span>
      <span class="chip-name">{{ a.name }}</span>
      <span class="chip-meta tor-nums">{{ humanSize(a.size) }}</span>
      <span
        v-if="a.missed"
        class="chip-missed"
      >pruned</span>
      <template v-else>
        <button
          v-if="kindFor(a) && !compact"
          class="chip-btn"
          type="button"
          :disabled="busy === a.hash"
          :aria-label="`Preview ${a.name}`"
          @click="togglePreview(a)"
        >
          <TorIcon
            name="eye"
            :size="12"
          />
        </button>
        <button
          class="chip-btn"
          type="button"
          :disabled="busy === a.hash"
          :aria-label="`Download ${a.name}`"
          @click="download(a)"
        >
          <TorIcon
            name="download"
            :size="12"
          />
        </button>
      </template>
    </div>
    <div
      v-if="preview"
      class="preview"
      data-testid="attachment-preview"
    >
      <div class="preview-head">
        <span class="preview-name tor-mono">{{ preview.name }}</span>
        <button
          class="chip-btn"
          type="button"
          aria-label="Close preview"
          @click="closePreview"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </div>
      <img
        v-if="preview.kind === 'image'"
        :src="preview.url"
        :alt="`Attachment preview: ${preview.name}`"
        class="preview-img"
      >
      <pre
        v-else
        class="preview-text"
      >{{ preview.text }}</pre>
    </div>
  </div>
</template>

<style scoped>
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chips.compact .none {
  display: none;
}
.none {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 3px 6px 3px 9px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  font-size: var(--tor-text-xs);
}
.chip.missed {
  border-style: dashed;
  color: var(--color-text-muted);
}
.chip-icon {
  color: var(--color-icon-muted);
  display: inline-flex;
}
.chip-name {
  font-family: var(--tor-font-mono);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 220px;
}
.chip-meta {
  color: var(--color-text-muted);
  white-space: nowrap;
}
.chip-missed {
  padding: 0 5px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-strong);
  color: var(--color-text-muted);
}
.chip-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
}
.chip-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.chip-btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.preview {
  width: 100%;
  margin-top: 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
.preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
}
.preview-name {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.preview-img {
  display: block;
  max-width: 100%;
  max-height: 320px;
  margin: 0 auto;
  padding: var(--tor-space-2);
  object-fit: contain;
}
.preview-text {
  margin: 0;
  padding: var(--tor-space-2);
  max-height: 260px;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
