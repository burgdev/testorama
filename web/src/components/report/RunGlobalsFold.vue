<script setup lang="ts">
/**
 * RunGlobalsFold (openspec add-run-artifacts, task 5): the run-level
 * globals plane in the report's summary panel, the Global errors /
 * Global attachments folds (the C2 CollapsibleSection grammar, the web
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
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { apiBlob } from '@/api/client'
import type { RunArtifactView, RunGlobalsSection, ViewerAttachmentLink } from '@/api/types'
import { stripAnsi } from '@/lib/format'
import { PreactIsland } from '@/lib/preactIsland'
import { IconButton, SvgIcon, TreeItemIcon, allureIcons } from '@allurereport/web-components/core'
import AttachmentChip from './AttachmentChip.vue'
import CollapsibleSection from './CollapsibleSection.vue'

const props = defineProps<{
  project: string
  testrunId: string
  /** the detail envelope's globals section (null: the key is absent) */
  globals: RunGlobalsSection | null
}>()

/** errors first (the TUI's order: the diagnostics the fold exists for),
 *  then blob attachments, then the stdout/stderr captures (the text
 *  plane Allure's own globalAttachments tab carries) */
const errorRows = computed(() => (props.globals?.artifacts ?? []).filter((a) => a.kind === 'error'))
const attachmentRows = computed(() => (props.globals?.artifacts ?? []).filter((a) => a.kind === 'attachment'))
const captureRows = computed(() =>
  (props.globals?.artifacts ?? []).filter((a) => a.kind === 'stdout' || a.kind === 'stderr'),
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

// --- the error full-body dialog (the C2 expand pattern) -----------------------

const openErr = ref<RunArtifactView | null>(null)
const fullBody = ref('')
const fullLoading = ref(false)
const fullError = ref('')
const dialogRef = ref<HTMLElement | null>(null)
/** the dialog's name element: the overlay is aria-LABELLED-BY it (the
 *  real element reads better in AT than a duplicated aria-label) */
const nameId = useId()
let fullSeq = 0
let openBtn: HTMLButtonElement | null = null

async function openFull(e: RunArtifactView) {
  openBtn = (document.activeElement as HTMLButtonElement | null) ?? null
  openErr.value = e
  // focus lands INSIDE the dialog the moment the modal exists, BEFORE
  // the fetch: through the whole loading window the focusable page
  // behind the backdrop is never the active element (WAI-ARIA: the
  // modal takes focus on open); close returns it to the trigger
  await nextTick()
  dialogRef.value?.focus()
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
}

function closeFull() {
  fullSeq++
  openErr.value = null
  openBtn?.focus()
  openBtn = null
}

function onDialogKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && openErr.value) closeFull()
}
onMounted(() => window.addEventListener('keydown', onDialogKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onDialogKey))

/** the FOCUS TRAP (aria-modal is a promise, inert is the payment): the
 *  backdrop does not silence the page behind it, so Tab/Shift+Tab wrap
 *  over the dialog's own focusables. The panel itself carries
 *  tabindex=-1 (the focus landing pad, not a tab stop): the cycle is
 *  the header's controls, first <-> last. */
function onDialogTab(e: KeyboardEvent) {
  const panel = dialogRef.value
  if (!panel) return
  const focusables = Array.from(
    panel.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select, textarea, [tabindex]:not([tabindex="-1"])',
    ),
  )
  if (!focusables.length) return
  e.preventDefault()
  const first = focusables[0]!
  const last = focusables[focusables.length - 1]!
  const active = document.activeElement as HTMLElement | null
  const idx = active && panel.contains(active) ? focusables.indexOf(active) : -1
  if (e.shiftKey) {
    const next = idx <= 0 ? last : (focusables[idx - 1] ?? last)
    next.focus()
  } else {
    const next = idx < 0 || idx === focusables.length - 1 ? first : (focusables[idx + 1] ?? first)
    next.focus()
  }
}

/** copy the loaded body (clipboard unavailable stays silent: the
 *  insecure-context posture every report surface takes) */
async function copyFull() {
  try {
    await navigator.clipboard.writeText(fullBody.value)
  } catch {
    /* clipboard unavailable: silent */
  }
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
    <CollapsibleSection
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
            @click="openFull(e)"
          >
            <PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineLayoutsMaximize2, size: 's' }"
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
    </CollapsibleSection>

    <!-- GLOBAL ATTACHMENTS (blob attachments + the stdout/stderr text
         captures, every row through the EXISTING attachment viewer) -->
    <CollapsibleSection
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
          <PreactIsland
            class="rgf-err-ico"
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineFilesFileAttachment2, size: 's' }"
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
    </CollapsibleSection>

    <!-- the full-body dialog (C2 expand): modal semantics, focus inside,
         Esc/backdrop close, focus returns to the trigger -->
    <Teleport to="body">
      <div
        v-if="openErr"
        class="rgf-modal"
        data-testid="global-error-dialog"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="nameId"
        @click.self="closeFull"
      >
        <div
          ref="dialogRef"
          class="rgf-modal-panel"
          tabindex="-1"
          @keydown.tab="onDialogTab"
        >
          <header class="rgf-modal-head">
            <PreactIsland
              class="rgf-err-ico"
              :comp="TreeItemIcon"
              :island-props="{ status: 'failed' }"
            />
            <span
              :id="nameId"
              class="rgf-modal-name"
              :title="openErr.name"
            >{{ openErr.name }}</span>
            <span
              v-if="openErr.environment"
              class="rgf-meta rgf-env"
            >{{ openErr.environment }}</span>
            <span class="rgf-modal-actions">
              <span
                title="Copy the full body"
              ><PreactIsland
                :comp="IconButton"
                :island-props="{ icon: allureIcons.lineGeneralCopy3, style: 'ghost', size: 's', iconSize: 's', title: 'Copy the full body', onClick: copyFull }"
              /></span>
              <span
                title="Download the full body"
              ><PreactIsland
                :comp="IconButton"
                :island-props="{ icon: allureIcons.lineGeneralDownloadCloud, style: 'ghost', size: 's', iconSize: 's', title: 'Download the full body', onClick: downloadFull }"
              /></span>
              <span title="Close (Esc)"><PreactIsland
                :comp="IconButton"
                :island-props="{ icon: allureIcons.lineGeneralXClose, style: 'ghost', size: 's', iconSize: 's', title: 'Close (Esc)', onClick: closeFull }"
              /></span>
            </span>
          </header>
          <div class="rgf-modal-body">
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
            >loading…</span>
            <pre
              v-else
              class="rgf-modal-pre"
              data-testid="global-error-full-body"
            >{{ fullBody }}</pre>
          </div>
        </div>
      </div>
    </Teleport>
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
.rgf-err-ico {
  flex: none;
  display: inline-flex;
  align-items: center;
  width: 18px;
  height: 18px;
  color: var(--color-intent-danger-text);
  overflow: visible;
}
.rgf-err-ico :deep(.preact-island),
.rgf-err-ico :deep(svg) {
  display: inline-flex;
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
.rgf-open:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
  letter-spacing: 0.06em;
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
  letter-spacing: 0.06em;
}
/* the full-body dialog: body-level fixed overlay (the AttachmentChip
 * modal's established shape), panel scroll-locked inside */
.rgf-modal {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--tor-space-6);
  background: color-mix(in oklab, var(--color-bg-canvas) 72%, transparent);
  backdrop-filter: blur(2px);
}
.rgf-modal-panel {
  display: flex;
  flex-direction: column;
  width: min(1100px, 94vw);
  max-height: 92dvh;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-overlay, 0 12px 40px rgb(0 0 0 / 0.24));
  overflow: hidden;
}
.rgf-modal-panel:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rgf-modal-head {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  min-width: 0;
}
.rgf-modal-name {
  flex: 1;
  min-width: 0;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rgf-modal-actions {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.rgf-modal-actions :deep(.preact-island) {
  display: inline-flex;
}
.rgf-modal-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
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
