<script setup lang="ts">
/**
 * ResultErrorBlock (add-defect-view-refactoring V3-0, DESIGN-DETAIL-V3 §2):
 * THE one error renderer, extracted VERBATIM from ComposedResultDetail's
 * top error block (report-v3 items 1+3) so every defect surface can
 * render exactly the report's anatomy (the owner's ask 2: "also use
 * exactly the same traceback component, no different style"). Moved, not
 * rewritten:
 *
 *   - the status-tinted card (full 1px status border on the subtle tint —
 *     never a side-stripe; ux-overhaul P2 law)
 *   - the "Error" title with Copy / Download / Fullscreen ON the title
 *     (report-v3 item 3), Copy writing trace || message
 *   - TracebackView variant="block" :strip-actions="false" inside (the
 *     strip keeps only wrap + syntax; download/fullscreen live here)
 *
 * The data-testid stays "composed-error-block" verbatim — the report's
 * spec set (composedResultDetail.spec.ts, the journey report legs) pins
 * it and the V3-0 gate is "specs pass unchanged".
 */
import { ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { copyText } from '@/lib/clipboard'
import { announce } from '@/components/ui/layers'
import { IconButton } from '@allurereport/web-components/core'
import TracebackView from './TracebackView.vue'
import { torAllureId } from '@/components/ui/TorIcon.vue'

const props = defineProps<{
  /** the RESULT status driving the tint (failed/broken have tints; the
   *  report mounts this only for failed|broken results) */
  status: string
  message: string
  trace: string
  /** the fullscreen rung's key (S6): the result id — `?fs=trace:<id>` */
  fsKey?: string
}>()

/** report-v3 item 3: Download + Fullscreen call the shared
 *  TracebackView's exposed handlers (the strip owns neither here) */
const errTraceRef = ref<{ download: () => void; openFullscreen: () => void } | null>(null)

/** L3: the ONE clipboard (lib/clipboard — the layer-aware fallback
 *  covers insecure origins); the island button keeps the parity look */
async function copyError() {
  const ok = await copyText(props.trace || props.message)
  announce(ok ? 'Copied' : 'Copy failed')
}
</script>

<template>
  <section
    v-if="message || trace"
    class="err"
    :class="`err-${status}`"
    aria-label="Error"
    data-testid="composed-error-block"
  >
    <div class="err-head">
      <span
        class="err-title"
        :class="`err-title-${status}`"
      >Error</span>
      <span class="err-head-actions">
        <span
          v-if="trace"
          title="Copy error"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('copy'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', title: 'Copy error', 'aria-label': 'Copy error message and trace', onClick: copyError }"
          />
        </span>
        <span
          v-if="trace"
          title="Download (message + trace)"
          data-testid="err-download"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('download'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', title: 'Download (message + trace)', 'aria-label': 'Download traceback', onClick: () => errTraceRef?.download() }"
          />
        </span>
        <span
          v-if="trace"
          title="Open fullscreen"
          data-testid="err-fullscreen"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('fullscreen'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', title: 'Open fullscreen', 'aria-label': 'Open traceback fullscreen', onClick: () => errTraceRef?.openFullscreen() }"
          />
        </span>
      </span>
    </div>
    <TracebackView
      ref="errTraceRef"
      :message="message"
      :trace="trace"
      variant="block"
      testid="err"
      :strip-actions="false"
      :fs-key="fsKey"
    />
  </section>
</template>

<style scoped>
/* THE error block (ux-overhaul P2 restyle): a FULL 1px status border
 * on the subtle tint — never a side-stripe (impeccable ban; the old
 * :before 3px bar is gone). The trace inside sits on its own
 * --color-bg-primary box (TracebackView's tbv-body), so message/trace
 * read as a tinted panel with a code slab, not a stripe on text. */
.err {
  border-radius: var(--tor-radius-card);
  padding: 8px 10px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.err-failed {
  background: var(--color-status-failed-bg-subtle);
  border: 1px solid var(--color-status-failed-border);
}
.err-broken {
  background: var(--color-status-broken-bg-subtle);
  border: 1px solid var(--color-status-broken-border);
}
/* the trace slab inside an error block: its own box on the PRIMARY
 * surface — the tint stays on the panel, the code sits on the page
 * color (ux-overhaul P2: “trace box on --color-bg-primary”) */
.err :deep(.tbv-body) {
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.err :deep(.preact-island pre) {
  margin: 0;
  padding: 0;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs); /* measured: their message/trace is 12px mono */
  background: transparent;
}
/* item 3: the TRACE body is governed by TracebackView's LINE CLIP (~15
 * lines + the "…" row) — no stacked height cap (a scrollbar inside a
 * clipped slab reads as two clip affordances fighting). The MESSAGE
 * (the assert/exception line) keeps a generous containment cap. */
.err :deep(.tbv-message pre) {
  max-height: 200px;
}
.err :deep(.tbv-body pre) {
  max-height: none;
}
.err :deep(pre[class*='language-']),
.err :deep(pre[class*='language-'] code) {
  background: transparent;
  color: var(--color-text-primary);
}
/* the header row: bold status-colored title + actions (TrError) */
.err-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  min-width: 0;
}
.err-head-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.err-head-actions :deep(.preact-island) {
  display: inline-flex;
}
/* THE COARSE FLOOR (fix-a11y-floors-and-popovers, design 5, R7 + R8): the
 * block title's three parity IconButtons (copy, download, fullscreen)
 * keep their 24px visual; the hit extension is the package's OWN
 * <button>'s (the className rides the island props — TracebackView's
 * rule): 44 tall through .tor-hit, 44 wide through the inset reaching
 * 10px past each side. The actions part by 20px under the coarse rule
 * so the bands touch and never overlap. */
@media (pointer: coarse) {
  .err-head-actions {
    gap: 20px;
  }
  .err-head-actions :deep(.tbv-hit)::before {
    inset: -10px;
  }
  /* fix-touch-floors: these bands reach below the head; the message's
   * band reaches up: they part (R3) */
  .err-head {
    margin-block-end: var(--tor-space-3);
  }
}
.err-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  padding-left: 8px; /* measured: their header sits 8px off the accent bar */
}
.err-title-failed {
  color: var(--color-status-failed-text);
}
.err-title-broken {
  color: var(--color-status-broken-text);
}
</style>
