<script setup lang="ts">
/**
 * RunGlobalsFold (openspec add-run-artifacts, task 5): the run-level
 * globals plane in the report's summary panel, the Global errors /
 * Global attachments folds (the C2 TorCollapsible grammar, the web
 * twin of the TUI's [a] fold).
 *
 * SOURCE: the run detail envelope's globals section (counts + capped
 * 4 KiB previews) rides the detail response, so the fold fetches
 * NOTHING on render; an error's FULL body opens on demand (the C2
 * expand pattern: dialog, focus lands in it, Esc returns focus to the
 * trigger) from /testruns/{r}/artifacts/{id}.
 *
 * REUSE (allure-parity law: never re-invent the viewer): every
 * attachment-kind row (and the stdout/stderr captures, which serve as
 * text/plain from the same body endpoint) renders through the EXISTING
 * AttachmentChip, previews/modal/download included, via its byte-URL
 * override; error rows carry their own preview + open-full dialog
 * because the error plane is text-inline, not the blob plane.
 *
 * PARITY (the vendored AWESOME report's globals tabs): errors lead and
 * carry their count (their GlobalErrors tab badges the count with the
 * failed status when errors exist); attachments follow with name +
 * size rows through the attachment viewer; environment tags ride each
 * row (their tabs group rows by environment sections). Renders NOTHING
 * when the run carries no globals (the envelope key is absent for
 * clean runs; a pending attachment row honestly says its bytes never
 * landed, mirroring the TUI).
 */
import { computed, ref, watch } from 'vue'
import { apiBlob } from '@/api/client'
import type { RunArtifactView, RunGlobalsSection, ViewerAttachmentLink } from '@/api/types'
import { stripAnsi } from '@/lib/format'
import { copyText } from '@/lib/clipboard'
import { PreactIsland } from '@/lib/preactIsland'
import { IconButton, TreeItemIcon } from '@allurereport/web-components/core'
import { useOverlayRoute } from '@/composables/useOverlayRoute'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import { announce } from '@/components/ui/layers'
import AttachmentChip from './AttachmentChip.vue'
import TorCollapsible from '@/components/ui/TorCollapsible.vue'
import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'

const props = defineProps<{
  project: string
  testrunId: string
  /** the detail envelope's globals section (null: the key is absent) */
  globals: RunGlobalsSection | null
  /** render ONLY the Global errors fold (the report's Attachments tab:
   *  the tab lists the attachments/captures itself as its master
  *  list — the fold would say the same rows twice) */
  onlyErrors?: boolean
}>()

/** errors first (the TUI's order: the diagnostics the fold exists for),
 *  then blob attachments, then the stdout/stderr captures (the text
 *  plane Allure's own globalAttachments tab carries) */
const errorRows = computed(() => (props.globals?.artifacts ?? []).filter((a) => a.kind === 'error'))
const attachmentRows = computed(() =>
  props.onlyErrors ? [] : (props.globals?.artifacts ?? []).filter((a) => a.kind === 'attachment'),
)
const captureRows = computed(() =>
  props.onlyErrors
    ? []
    : (props.globals?.artifacts ?? []).filter((a) => a.kind === 'stdout' || a.kind === 'stderr'),
)

/** the run-scoped byte/body endpoint: text kinds serve their inline
 *  body verbatim (always text/plain server-side), attachments stream
 *  under the attachment serving policy */
function bodyUrl(id: string): string {
  return `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/artifacts/${encodeURIComponent(id)}`
}

/** the chip's link shape (classification reads mime + name; size drives
 *  the inline cap and the row's size cell) */
function chipLink(a: RunArtifactView): ViewerAttachmentLink {
  return {
    id: a.id,
    name: a.name,
    contentType: a.mime || '',
    contentLength: a.size,
    missed: a.missed,
  }
}

/** the capped preview, ANSI-clean (the TUI's no-escape-leak law: a raw
 *  trace's control sequences must never reach the render) */
const previewOf = (a: RunArtifactView): string => stripAnsi(a.body ?? '')

// --- the error full-body rung (S6, §7.8 rung 5: `?fs=globals:<id>` —
//     READING is a fullscreen artifact, never a trapped dialog; the
//     layer stack owns focus, Esc and the focus return) --------------

/** the rung: the URL names the error artifact; the open state derives
 *  from it (Back closes it staying on the report; the shared URL
 *  reopens the body) */
const overlay = useOverlayRoute()
const openErr = computed(() => {
  const fs = overlay.overlay.value
  if (fs?.kind !== 'globals') return null
  return errorRows.value.find((e) => e.id === fs.key) ?? null
})
const fullBody = ref('')
const fullLoading = ref(false)
const fullError = ref('')
let fullSeq = 0

/** the load every open path needs (the button, a deep link, Forward):
 *  one watcher, seq-guarded, driven by the rung */
watch(
  openErr,
  async (e) => {
    if (!e) return
    const my = ++fullSeq
    fullLoading.value = true
    fullError.value = ''
    fullBody.value = ''
    try {
      const blob = await apiBlob(bodyUrl(e.id))
      if (my !== fullSeq) return
      fullBody.value = stripAnsi(await blob.text())
    } catch (err) {
      if (my !== fullSeq) return
      fullError.value = (err as Error).message
    } finally {
      if (my === fullSeq) fullLoading.value = false
    }
  },
  { immediate: true },
)

function openFull(e: RunArtifactView, anchor?: Element | null) {
  overlay.openOverlay('globals', e.id, anchor)
}

/** copy the loaded body — L3's one clipboard (the layer-aware fallback
 *  covers insecure origins) + the polite announce */
async function copyFull() {
  const ok = await copyText(fullBody.value)
  announce(ok ? 'Copied' : 'Copy failed')
}

/** client-side download of the already-loaded body (no second fetch) */
function downloadFull() {
  if (!openErr.value || !fullBody.value) return
  const blob = new Blob([fullBody.value], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  const slug =
    (openErr.value.name || 'global-error')
      .split('\n')[0]!
      .replace(/[^A-Za-z0-9._-]+/g, '-')
      .slice(0, 60)
      .toLowerCase() || 'global-error'
  a.href = url
  a.download = `${slug}.txt`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div
    v-if="errorRows.length || attachmentRows.length || captureRows.length"
    class="rgf"
    data-testid="run-globals-fold"
  >
    <!-- GLOBAL ERRORS (errors first: a run that crashed before or after
         its tests says so at the top of its own summary) -->
    <TorCollapsible
      v-if="errorRows.length"
      title="Global errors"
      :count="errorRows.length"
    >
      <article
        v-for="e in errorRows"
        :key="e.id"
        class="rgf-err"
        data-testid="global-error"
      >
        <div class="rgf-err-head">
          <PreactIsland
            class="rgf-err-ico"
            :comp="TreeItemIcon"
            :island-props="{ status: 'failed' }"
          />
          <h4
            class="rgf-err-name"
            :title="e.name"
          >
            {{ e.name }}
          </h4>
          <span
            v-if="e.environment"
            class="rgf-meta rgf-env"
            :title="`environment: ${e.environment}`"
          >{{ e.environment }}</span>
          <span
            class="rgf-meta"
            :title="`registered via the ${e.source} lane`"
          >{{ e.source }}</span>
          <button
            type="button"
            class="rgf-open"
            data-testid="global-error-open-full"
            :title="`Open the full body of ${e.name}`"
            @click="openFull(e, $event.currentTarget as Element | null)"
          >
            <TorIcon
              name="fullscreen"
              :size="16"
            />
            <span>Open full</span>
          </button>
        </div>
        <!-- the capped preview (the 4 KiB the detail envelope carries) -->
        <pre
          v-if="previewOf(e)"
          class="rgf-err-pre"
          data-testid="global-error-preview"
        >{{ previewOf(e) }}</pre>
        <p
          v-if="e.truncated"
          class="rgf-trunc tor-nums"
        >
          preview cut at 4 KiB: open full for the whole body
        </p>
      </article>
    </TorCollapsible>

    <!-- GLOBAL ATTACHMENTS (blob attachments + the stdout/stderr text
         captures, every row through the EXISTING attachment viewer) -->
    <TorCollapsible
      v-if="attachmentRows.length || captureRows.length"
      title="Global attachments"
      :count="attachmentRows.length + captureRows.length"
    >
      <template v-if="attachmentRows.length">
        <AttachmentChip
          v-for="(a, i) in attachmentRows.filter((r) => !r.pending)"
          :key="a.id"
          :testrun-id="testrunId"
          :link="chipLink(a)"
          :index="i + 1"
          :href-override="bodyUrl(a.id)"
        />
        <!-- pending: an ingested globals row whose source file never
             arrived; honest, never fabricated bytes (the TUI's posture) -->
        <p
          v-for="a in attachmentRows.filter((r) => r.pending)"
          :key="`pending-${a.id}`"
          class="rgf-pending"
          data-testid="global-attachment-pending"
          :title="`${a.name}: the source file named by the results batch never arrived`"
        >
          <TorIcon
            class="rgf-err-ico"
            name="attachment"
            :size="16"
          />
          <span class="rgf-pending-name">{{ a.name }}</span>
          <span class="rgf-pending-flag">pending</span>
          <span
            v-if="a.environment"
            class="rgf-meta rgf-env"
          >{{ a.environment }}</span>
          <span class="rgf-meta">bytes never landed</span>
        </p>
      </template>
      <template v-if="captureRows.length">
        <p
          v-if="attachmentRows.length"
          class="rgf-cap-label"
        >
          captures
        </p>
        <AttachmentChip
          v-for="a in captureRows"
          :key="a.id"
          :testrun-id="testrunId"
          :link="chipLink(a)"
          :href-override="bodyUrl(a.id)"
        />
      </template>
    </TorCollapsible>

    <!-- the full-body rung (S6): a TorFullscreen artifact over
         `?fs=globals:<id>` — Back closes it staying on the report, X/Esc
         drop the flag, the panel grows from the Open full button -->
    <TorFullscreen url-key="fs"
      :open="!!openErr"
      :title="openErr?.name || 'Global error'"
      :subtitle="openErr?.environment || undefined"
      data-testid="global-error-dialog"
      @close="overlay.closeOverlay()"
    >
      <template #actions>
        <span
          v-if="openErr"
          title="Copy the full body"
        ><PreactIsland
          :comp="IconButton"
          :island-props="{ icon: torAllureId('copy'), style: 'ghost', size: 's', iconSize: 's', title: 'Copy the full body', onClick: copyFull }"
        /></span>
        <span
          v-if="openErr"
          title="Download the full body"
        ><PreactIsland
          :comp="IconButton"
          :island-props="{ icon: torAllureId('download'), style: 'ghost', size: 's', iconSize: 's', title: 'Download the full body', onClick: downloadFull }"
        /></span>
      </template>
      <div class="rgf-full-body">
        <p
          v-if="fullError"
          class="rgf-modal-err"
          role="alert"
        >
          Failed to load the full body: {{ fullError }}
        </p>
        <span
          v-else-if="fullLoading"
          class="rgf-modal-loading"
          aria-busy="true"
        >Loading the full body…</span>
        <pre
          v-else
          class="rgf-modal-pre"
          data-testid="global-error-full-body"
        >{{ fullBody }}</pre>
      </div>
    </TorFullscreen>
  </div>
</template>

<style scoped>
.rgf {
  display: flex;
  flex-direction: column;
  margin-bottom: var(--tor-space-2);
}
/* one error row: marker + headline + meta + the open-full trigger,
 * then the capped preview slab */
.rgf-err {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: var(--tor-space-1) 0 var(--tor-space-2);
}
.rgf-err-head {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
/* the 18px icon slot: the class rides TorIcon's island (display:
 * contents — no box of its own), so the slot's geometry lives on the
 * glyph — 16px + 1px of air each side; the tone is inherited */
.rgf-err-ico {
  color: var(--color-intent-danger-text);
}
.rgf-err-ico :deep(svg) {
  display: inline-flex;
  padding: 1px;
  box-sizing: content-box;
}
.rgf-err-name {
  flex: 1;
  min-width: 0;
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rgf-meta {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.rgf-env {
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  font-size: var(--tor-text-2xs);
}
.rgf-open {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.rgf-open:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rgf-err-pre {
  margin: 0;
  max-height: 180px;
  overflow: auto;
  border-top: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  line-height: 1.5;
  padding: var(--tor-space-1) var(--tor-space-2);
  scrollbar-width: thin;
}
.rgf-trunc {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* the captures sub-label (only when blob attachments lead the fold) */
.rgf-cap-label {
  margin: var(--tor-space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
/* the pending row: honest, muted, never interactive (no bytes exist) */
.rgf-pending {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  min-height: 32px;
  padding: 2px 8px 2px 6px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rgf-pending:hover {
  background: var(--color-row-bg-hover);
}
.rgf-pending-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rgf-pending-flag {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
/* the fullscreen's content column (TorFullscreen owns the panel, the
 * header and the ×): the error body reads in the wide mono slab */
.rgf-full-body {
  width: min(1100px, 100%);
  margin: 0 auto;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-3);
  scrollbar-width: thin;
  scrollbar-color: var(--color-border-strong) transparent;
}
.rgf-modal-pre {
  margin: 0;
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  line-height: 1.5;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.rgf-modal-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.rgf-modal-loading {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
