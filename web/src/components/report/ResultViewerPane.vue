<script setup lang="ts">
/**
 * ResultViewerPane (openspec add-ui-refactor, web slice 2 / D0.3): the
 * single-test surface IS the composed detail — ComposedResultDetail
 * renders the synthesized per-result doc from @allurereport/web-components
 * atoms (one API fetch per selection, no viewer boot per row, attachment
 * inline open fixed by construction: our URLs are the served mount's).
 *
 * Container contract UNCHANGED (mounted twice in TestRunDetailView —
 * right pane and narrow dialog): same props/emits. The TestOps chrome
 * stays at the CONTAINER level (D0.2): toolbar = identity + expand
 * (report dialog on the full-report single-test deep-link) + standalone
 * + close. Link-mode testruns never embed anything (spec 06): the
 * external link card renders instead.
 */
import { computed } from 'vue'
import type { ResultItem } from '@/api/types'
import { absTime, humanDuration } from '@/lib/format'
import { canonicalReportUrl, resultReportUrl } from '@/lib/reportUrls'
import StatusChip from '@/components/StatusChip.vue'
import TorIcon from '@/components/TorIcon.vue'
import ComposedResultDetail from './ComposedResultDetail.vue'

const props = defineProps<{
  project: string
  testrunId: string
  result: ResultItem
  /** report mode: 'embedded' renders the composed detail, 'link' the link card */
  reportMode: 'embedded' | 'link' | 'unknown'
  externalUrl?: string
}>()

const emit = defineEmits<{
  close: []
  expand: [target: { testrunId: string; resultId: string; title: string; externalHref: string }]
}>()

const resultTitle = computed(
  () => props.result.name || props.result.fullName || props.result.stableKey,
)

/** 'open in full report' (single source of truth: reportUrls.ts) — the
 *  canonical report mount deep-linked to this result's native route */
const fullReportHref = computed(() => resultReportUrl(props.testrunId, props.result.id))

function expand() {
  emit('expand', {
    testrunId: props.testrunId,
    resultId: props.result.id,
    title: resultTitle.value,
    externalHref: canonicalReportUrl(props.testrunId),
  })
}
</script>

<template>
  <div
    class="pane"
    data-testid="result-viewer-pane"
  >
    <!-- container-level toolbar (D0.2): identity + chrome around the detail -->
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
        :href="fullReportHref"
        target="_blank"
        rel="noopener"
        title="Open this test in the full report"
      >
        <TorIcon
          name="external"
          :size="13"
        />
        <span class="tor-sr">Open in full report</span>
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

    <!-- the composed detail: one fetch per selection, atoms per section -->
    <div
      v-else
      class="pane-body"
    >
      <ComposedResultDetail
        :project="project"
        :testrun-id="testrunId"
        :result="result"
      />
    </div>
  </div>
</template>

<style scoped>
/* The pane is a FIXED-HEIGHT flex column (per-pane scroll law, pinned by
 * tests/scrollLaw.spec.ts): the toolbar is flex:none, the pane BODY is
 * the one scrolling surface (overflow-y:auto) — the composed detail
 * scrolls inside the pane, never the document. The parent (aside /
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

/* the composed body: the pane's own scrolling surface (scroll law) */
.pane-body {
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  background: var(--color-bg-primary);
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
