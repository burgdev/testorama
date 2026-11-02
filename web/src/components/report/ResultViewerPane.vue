<script setup lang="ts">
/**
 * ResultViewerPane (openspec add-ui-refactor): the single-test surface IS
 * the wrapped viewer on its native single-test route (D0 — one viewer at
 * both zoom levels). The hand-built pane (tabs, step tree, facts grid)
 * retires: section order, formatting, retries, history and inline
 * attachment opening are the viewer's own — parity is by construction,
 * and the reported attachment-open bug comes free with the viewer's own
 * attachment handling (served mount, correct content types).
 *
 * TestOps glue stays at the CONTAINER level (D0.2): the toolbar above the
 * viewer carries status + identity + the expand (report dialog),
 * standalone and close affordances. Link-mode testruns never embed a
 * viewer (spec 06): the external link card renders instead.
 */
import { computed } from 'vue'
import type { ResultItem } from '@/api/types'
import { absTime, humanDuration } from '@/lib/format'
import StatusChip from '@/components/StatusChip.vue'
import TorIcon from '@/components/TorIcon.vue'
import ReportViewer from './ReportViewer.vue'

const props = defineProps<{
  project: string
  testrunId: string
  result: ResultItem
  /** report mode: 'embedded' renders the viewer, 'link' the link card */
  reportMode: 'embedded' | 'link' | 'unknown'
  externalUrl?: string
}>()

const emit = defineEmits<{ close: []; expand: [target: { src: string; title: string; externalHref: string }] }>()

const viewerBase = computed(
  () => `/testruns/${props.testrunId}/results/${props.result.id}/report/`,
)

/** the viewer's NATIVE single-test route: its hash router deep-links one
 *  result (#<resultId>) — the pane boots straight into the test detail,
 * the exact render the standalone per-result URL shows after a click. */
const viewerSrc = computed(() => `${viewerBase.value}#${props.result.id}`)

const resultTitle = computed(
  () => props.result.name || props.result.fullName || props.result.stableKey,
)

function expand() {
  emit('expand', {
    src: viewerSrc.value,
    title: resultTitle.value,
    externalHref: viewerBase.value,
  })
}
</script>

<template>
  <div
    class="pane"
    data-testid="result-viewer-pane"
  >
    <!-- container-level toolbar (D0.2): identity + chrome around the viewer -->
    <header class="pane-head">
      <StatusChip :status="result.status" />
      <div class="pane-title">
        <span class="pane-name tor-mono">{{ resultTitle }}</span>
        <span class="pane-meta tor-nums">
          <template v-if="result.flaky">flaky · </template>
          <template v-if="result.retryOf">retry · </template>
          <template v-if="!result.isLatest">superseded · </template>
          {{ humanDuration(result.duration) }} · {{ absTime(result.startMs || result.createdAt) }}
          · <span class="tor-mono">{{ result.id.slice(0, 12) }}</span>
        </span>
      </div>
      <button
        class="pane-btn"
        type="button"
        title="Open in the report dialog"
        data-testid="pane-expand"
        @click="expand"
      >
        <TorIcon
          name="fullscreen"
          :size="13"
        />
        <span class="tor-sr">Open in report dialog</span>
      </button>
      <a
        class="pane-btn"
        :href="viewerBase"
        target="_blank"
        rel="noopener"
        title="Open the single-test report standalone"
      >
        <TorIcon
          name="external"
          :size="13"
        />
        <span class="tor-sr">Open standalone report</span>
      </a>
      <button
        class="pane-btn"
        type="button"
        aria-label="Close result pane"
        data-testid="result-pane-close"
        @click="emit('close')"
      >
        <TorIcon
          name="x"
          :size="14"
        />
      </button>
    </header>

    <!-- link-mode testruns: the external report card, never a viewer -->
    <div
      v-if="reportMode === 'link'"
      class="linkcard"
      data-testid="result-pane-link-card"
    >
      <TorIcon
        name="external"
        :size="18"
      />
      <div class="linkcard-body">
        <p class="linkcard-title">
          This testrun uses an external report
        </p>
        <p class="linkcard-note">
          Testorama does not proxy or embed third-party reports (link mode,
          spec 06) — open the testrun's own report for steps and attachments.
        </p>
        <a
          v-if="externalUrl"
          class="linkcard-open"
          :href="externalUrl"
          target="_blank"
          rel="noopener noreferrer"
        >Open external report</a>
      </div>
    </div>

    <!-- the wrapped viewer, single-test route -->
    <ReportViewer
      v-else
      :src="viewerSrc"
      :title="`Report — ${resultTitle}`"
    />
  </div>
</template>

<style scoped>
/* the pane is a FIXED-HEIGHT flex column (per-pane scroll law): the
 * toolbar is flex:none, the viewer fills the rest and scrolls INSIDE its
 * own document — this pane itself never scrolls. The parent (aside /
 * modal) gives the definite height. */
.pane {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  height: 100%;
  overflow: hidden;
}
.pane-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-strong);
  background: var(--color-bg-raised);
  flex: none;
}
.pane-title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.pane-name {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.pane-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  flex-wrap: wrap;
}
.pane-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
  flex: none;
}
.pane-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pane-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

/* link-mode card */
.linkcard {
  display: flex;
  gap: var(--tor-space-3);
  margin: var(--tor-space-2);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
  overflow-y: auto;
}
.linkcard-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.linkcard-title {
  margin: 0;
  font-weight: 500;
  color: var(--color-text-primary);
}
.linkcard-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  max-width: 44ch;
}
.linkcard-open {
  margin-top: var(--tor-space-1);
  align-self: flex-start;
  color: var(--color-link-text);
}
</style>
