<script setup lang="ts">
/**
 * ReportViewer: the ONE wrapped web-awesome viewer (openspec
 * add-ui-refactor D0). Used at two zoom levels — the report dialog (full
 * report) and the per-result pane (its native single-test route) — always
 * through this component, so the boundary is identical everywhere.
 *
 * ENGINE (spike outcome, recorded in the change's design.md): the
 * vendored build is a document-level application — it mounts the global
 * #app element, keeps one window.allureReportOptions and one document
 * <base> per page, and drives the SHARED location via pushState (any
 * viewer navigation rewrites the host URL out of the SPA's route space),
 * with no dispose API and no way to run two instances in one document.
 * In-container boot was proven to render but is unshippable without
 * fork-level surgery (which D0 forbids), so the engine is the proven
 * same-origin iframe of the server-vendored mount: each instance gets
 * its own document (own #app, own hash router, own base), fed by the
 * same synthesized datasets, themed by the shell's brand.css, and the
 * metric-s2 augmentation hook keeps working inside it untouched.
 *
 * Theming (task 5): brand tokens reach the viewer through the shell's
 * injected brand.css (teal replaces Allure indigo; statuses stay
 * Allure-true); the app's resolved scheme is synced into the frame after
 * load and on theme changes (viewerTheme.ts).
 */
import { ref, watch } from 'vue'
import { useTheme } from '@/composables/useTheme'
import { applyViewerBrand, applyViewerTheme } from './viewerTheme'

const props = defineProps<{
  /** the viewer mount URL (same-origin), e.g. /testruns/{id}/report/ */
  src: string
  /** accessible name for the frame (the report or test title) */
  title: string
}>()

const { resolved } = useTheme()
const frame = ref<HTMLIFrameElement | null>(null)
const loaded = ref(false)

function syncTheme() {
  const doc = frame.value?.contentDocument
  applyViewerTheme(doc, resolved.value)
  applyViewerBrand(doc)
}

watch(resolved, syncTheme)

function onLoad() {
  loaded.value = true
  syncTheme()
}
</script>

<template>
  <div
    class="viewer"
    data-testid="report-viewer"
  >
    <div
      v-if="!loaded"
      class="viewer-loading"
      aria-busy="true"
    >
      <span
        class="tor-live-dot"
        aria-hidden="true"
      /> loading report…
    </div>
    <iframe
      ref="frame"
      :src="props.src"
      class="viewer-frame"
      :title="props.title"
      loading="lazy"
      @load="onLoad"
    />
  </div>
</template>

<style scoped>
/* the viewer box is a FIXED-HEIGHT flex child (per-pane scroll law): the
 * pane itself never scrolls — the viewer document scrolls inside the
 * frame. Parent gives the box a definite height; the frame fills it. */
.viewer {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  flex: 1;
  background: var(--color-bg-primary);
}
.viewer-frame {
  flex: 1;
  width: 100%;
  min-height: 0;
  border: 0;
  display: block;
  background: var(--color-bg-primary);
}
.viewer-loading {
  position: absolute;
  inset: 0;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  background: var(--color-bg-primary);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
