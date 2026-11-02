<script setup lang="ts">
/**
 * AttachmentChip (openspec add-ui-refactor, web slice 2): one attachment
 * of the composed detail pane — the name chip (a Tag island, the
 * design-system look) plus INLINE OPEN via the served attachment mount
 * (the original bug: the vendored viewer builds hash.ext?attachment URLs
 * the server 404s; OUR urls are the bare hash and always resolve).
 *
 * Preview kind mirrors the SERVER's serving classification
 * (internal/server/routes_reports.go attachmentServeType) so what we
 * attempt always matches what arrives: image/video mimes the server
 * allows render as elements, text-ish kinds fetch and render through
 * CodeViewer, everything else is a download link. User-declared mimes
 * are untrusted input — nothing here ever renders HTML/SVG as markup.
 *
 * REFINEMENT LEDGER: swapping this for the package's own Attachment
 * component needs AttachmentTestStepResult/AttachmentData shapes verified
 * against @allurereport/core-api + web-commons — first cut is the plain
 * typed preview (decision recorded in tasks.md).
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { apiBlob } from '@/api/client'
import type { ViewerAttachmentLink } from '@/api/types'
import { attachmentUrl } from './resultDoc'
import { PreactIsland } from '@/lib/preactIsland'
import { Tag } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import TorIcon from '@/components/TorIcon.vue'
import { compact } from '@/lib/format'

const props = defineProps<{
  testrunId: string
  resultId: string
  link: ViewerAttachmentLink
}>()

const href = computed(() => attachmentUrl(props.testrunId, props.resultId, props.link.id))
const name = computed(() => props.link.name || props.link.originalFileName || 'attachment')

type Kind = 'image' | 'video' | 'text' | 'download' | 'missed'
const MIME_RE = /^([a-z0-9.+-]+)\/([a-z0-9.+-]+)$/i

function classify(ct: string, fileName: string): Kind {
  const m = ct.trim().toLowerCase()
  if (m === 'image/png' || m === 'image/jpeg' || m === 'image/gif' || m === 'image/webp') {
    return 'image'
  }
  if (m === 'video/mp4' || m === 'video/webm') return 'video'
  // the server normalizes HTML/SVG/XHTML to text/plain — they are TEXT
  // here by construction, never markup.
  if (m.startsWith('text/') || m === 'application/json' || m.endsWith('+json') ||
      m.endsWith('+xml') || m.endsWith('+yaml') || m === 'application/yaml') return 'text'
  // unknown declaration: fall back to the NAME like the server does, but
  // only into the text bucket (extensions the server itself would serve
  // as text); anything ambiguous downloads — inert beats clever.
  if (!m || !MIME_RE.test(m)) {
    if (/\.(txt|log|json|xml|yaml|yml|csv|md|env|ini|cfg|conf)$/i.test(fileName)) return 'text'
    return 'download'
  }
  return 'download'
}

const kind = computed<Kind>(() => (props.link.missed ? 'missed' : classify(props.link.contentType ?? '', props.link.ext || name.value)))

const open = ref(false)
const text = ref('')
const textError = ref('')
let seq = 0

/** review F1: cap inline text previews — a huge log must not be fully
 *  downloaded into a CodeViewer; past the cap the chip is download-only. */
const TEXT_CAP_BYTES = 512 * 1024
const tooBigForInline = computed(
  () => (props.link.contentLength ?? 0) > TEXT_CAP_BYTES,
)

/** review F2: element srcs (img/video/anchor href) carry no Bearer and
 *  401 in keyed mode — fetch through the API client (which attaches it)
 *  and preview/download via object URLs, revoked on close/change. */
const objectUrl = ref('')
const loading = ref(false)
let urlSeq = 0

function revokeObjectUrl() {
  if (objectUrl.value) {
    URL.revokeObjectURL(objectUrl.value)
    objectUrl.value = ''
  }
}

async function loadObjectUrl() {
  const my = ++urlSeq
  loading.value = true
  textError.value = ''
  try {
    const blob = await apiBlob(href.value)
    if (my !== urlSeq) return
    revokeObjectUrl()
    objectUrl.value = URL.createObjectURL(blob)
  } catch (err) {
    if (my !== urlSeq) return
    textError.value = (err as Error).message
  } finally {
    if (my === urlSeq) loading.value = false
  }
}

async function download() {
  if (!objectUrl.value) await loadObjectUrl()
  if (!objectUrl.value) return
  const a = document.createElement('a')
  a.href = objectUrl.value
  a.download = name.value
  a.click()
}

async function loadText() {
  const mySeq = ++seq
  textError.value = ''
  try {
    const blob = await apiBlob(href.value)
    if (mySeq !== seq) return
    text.value = await blob.text()
  } catch (err) {
    if (mySeq !== seq) return
    textError.value = (err as Error).message
  }
}

function toggle() {
  open.value = !open.value
  if (open.value && kind.value === 'text' && !tooBigForInline.value && !text.value && !textError.value) void loadText()
  if (open.value && (kind.value === 'image' || kind.value === 'video') && !objectUrl.value && !textError.value) {
    void loadObjectUrl()
  }
}
watch(href, () => {
  open.value = false
  text.value = ''
  textError.value = ''
  revokeObjectUrl()
})
onBeforeUnmount(revokeObjectUrl)

const icon = computed(() => {
  switch (kind.value) {
    case 'image': return 'image'
    case 'video': return 'play'
    case 'text': return 'file'
    case 'missed': return 'bell-off'
    default: return 'download'
  }
})

/** compact byte count (KiB-scale fits a chip; format.ts has no bytes helper) */
const sizeText = computed(() => {
  const n = props.link.contentLength ?? 0
  return n > 0 ? `${compact(n)}B` : ''
})
</script>

<template>
  <div
    class="att"
    :class="kind"
    :data-att-kind="kind"
  >
    <!-- download-kind: authenticated fetch -> objectURL (review F2: bare
         hrefs carry no Bearer and 401 in keyed mode) -->
    <button
      v-if="kind === 'download'"
      class="att-chip"
      type="button"
      :title="`Download ${name} (${sizeText || 'size unknown'})`"
      data-testid="att-download"
      @click="download"
    >
      <TorIcon
        :name="icon"
        :size="12"
      />
      <PreactIsland
        :comp="Tag"
        :island-props="{ skin: 'secondary', children: name }"
      />
    </button>

    <!-- missed: inert chip — the blob is pruned, never fabricated -->
    <span
      v-else-if="kind === 'missed'"
      class="att-chip missed"
      :title="`Attachment pruned from storage (${name})`"
    >
      <TorIcon
        :name="icon"
        :size="12"
      />
      <PreactIsland
        :comp="Tag"
        :island-props="{ skin: 'neutral', children: name }"
      />
      <span class="att-flag">pruned</span>
    </span>

    <!-- preview kinds: toggle the inline preview -->
    <button
      v-else
      class="att-chip"
      type="button"
      :aria-expanded="open"
      :data-testid="`att-chip-${kind}`"
      @click="toggle"
    >
      <TorIcon
        :name="icon"
        :size="12"
      />
      <PreactIsland
        :comp="Tag"
        :island-props="{ skin: kind === 'text' ? 'neutral' : 'secondary', children: name }"
      />
      <span
        v-if="sizeText"
        class="att-size tor-nums"
      >{{ sizeText }}</span>
      <TorIcon
        :name="'chevron-right'"
        :size="11"
        class="att-caret"
        :class="{ open }"
      />
    </button>

    <!-- the inline preview (the original bug: this now works) -->
    <div
      v-if="open && kind === 'image'"
      class="att-preview"
      data-testid="att-preview-image"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <span
        v-else-if="loading || !objectUrl"
        class="att-loading"
      >loading…</span>
      <img
        v-else
        :src="objectUrl"
        :alt="name"
      >
    </div>
    <div
      v-else-if="open && kind === 'video'"
      class="att-preview"
      data-testid="att-preview-video"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <span
        v-else-if="loading || !objectUrl"
        class="att-loading"
      >loading…</span>
      <video
        v-else
        :src="objectUrl"
        controls
        preload="metadata"
      />
    </div>
    <div
      v-else-if="open && kind === 'text'"
      class="att-preview"
      data-testid="att-preview-text"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <!-- review F1: past the inline cap the preview is download-only —
           never fetch a huge log into a CodeViewer -->
      <p
        v-else-if="tooBigForInline"
        class="att-text-err"
        data-testid="att-too-big"
      >
        {{ sizeText }} is too large for inline preview — use the download chip.
      </p>
      <PreactIsland
        v-else-if="text"
        :comp="CodeViewer"
        :island-props="{ code: text }"
      />
    </div>
  </div>
</template>

<style scoped>
.att {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.att-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  max-width: 100%;
  padding: 2px 4px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  text-decoration: none;
}
a.att-chip:hover,
button.att-chip:hover {
  border-color: var(--color-border-default);
  background: var(--tor-chip-bg);
}
button.att-chip:focus-visible,
a.att-chip:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.att-chip .preact-island {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}
.att-size {
  color: var(--color-text-muted);
  white-space: nowrap;
}
.att-flag {
  color: var(--color-text-muted);
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.att-caret {
  transition: transform 120ms ease;
  color: var(--color-text-muted);
}
.att-caret.open {
  transform: rotate(90deg);
}
.att-preview {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
  padding: var(--tor-space-2);
  overflow-x: auto;
  max-width: 100%;
}
.att-preview img,
.att-preview video {
  display: block;
  max-width: 100%;
  height: auto;
  border-radius: 4px;
}
.att-preview :deep(pre) {
  margin: 0;
  max-height: 320px;
  overflow: auto;
}
.att-text-err {
  margin: 0;
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-xs);
}
</style>
