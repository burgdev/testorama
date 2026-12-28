<script setup lang="ts">
/**
 * ReportDetailBody (fable Block 0 R3, §2.4 the report row): the report
 * right pane's PAYLOAD — the four detail states (a selected result's
 * composed detail, its skeleton while resolving, stale-link, and the run
 * overview) —
 * owned ONCE so the two postures render byte-identical bodies:
 *
 *   wide (≥1024)      the .rp-right pane (TestRunReportView, unchanged)
 *   compact + narrow  the DETAIL SHEET (components/DetailSheet.vue —
 *                     R1's stopgap left the pane hidden and the
 *                     selection dead; R3 makes the #res_ selection
 *                     push the sheet instead, hardware Back closes it)
 *
 * Everything here moved VERBATIM from TestRunReportView (template +
 * the .rp-detail* styles — the styles live with the markup now); the
 * view keeps only the chrome (the wide rightbar, the sheet header
 * actions) around it. The testids are load-bearing: the back-law and
 * v3 specs pin report-overview-pane / report-select-missing wherever
 * the payload renders.
 */
import { defineAsyncComponent, h, ref, watch } from 'vue'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import ResultDetailSkeleton from '@/components/report/ResultDetailSkeleton.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import type { ResultItem, TestRunDetail } from '@/api/types'

/** async as in the view it moved from: the overview is the heavy
 *  (echarts) chunk and must stay out of the report's main bundle —
 *  doubly so at the non-wide tiers where it mounts only when the
 *  Overview sheet opens (§2.7's payload law). While its code is on the way
 *  the overview's own placeholder stands (openspec fix-loading-states, R6):
 *  an unread run never shows an empty pane */
const RunOverview = defineAsyncComponent({
  loader: () => import('@/components/report/RunOverviewView.vue'),
  loadingComponent: () => h(TorSkeleton, { shape: 'detail' }),
  delay: 0,
})

const props = defineProps<{
  project: string
  testrunId: string
  /** the host's read of the test run, the overview's facts */
  testrun?: TestRunDetail | null
  /** the #<result-hash> selection, when one is open (null → overview) */
  selected: ResultItem | null
  /** resolving a deep-linked #rid beyond the loaded page */
  selectLoading: boolean
  /** the deep link resolved to nothing — the honest missing state */
  selectMissing: boolean
  /** the full-size view of the selected result lies over this pane */
  beneath?: boolean
}>()

const emit = defineEmits<{ (e: 'filter-tag', tag: string): void; (e: 'defects-changed'): void }>()

/** the test whose skeleton stood here before the test itself was known (the
 *  address's wait, openspec fix-loading-states R6): its body takes that
 *  skeleton's place without the crossfade, which would draw it twice */
const inPlace = ref('')
let waited = false
watch(
  [() => props.selectLoading, () => props.selected?.id ?? ''],
  ([loading, id]) => {
    if (!id) waited = loading
    else if (waited) {
      inPlace.value = id
      waited = false
    } else if (id !== inPlace.value) inPlace.value = ''
  },
  { immediate: true },
)
</script>

<template>
  <div class="rp-detail">
    <div
      v-if="selected"
      :key="selected.id"
      class="rp-detail-body"
      :class="{ 'rp-detail-still': selected.id === inPlace }"
    >
      <ComposedResultDetail
        :project="project"
        :testrun-id="testrunId"
        :result="selected"
        :beneath="beneath"
        offer-filter-tags
        @filter-tag="emit('filter-tag', $event)"
        @defects-changed="emit('defects-changed')"
      />
    </div>
    <!-- the address names a test the loaded results do not hold yet: the
         detail's own skeleton, from the first frame -->
    <div
      v-else-if="selectLoading"
      class="rp-detail-body rp-detail-still"
    >
      <ResultDetailSkeleton />
    </div>
    <div
      v-else-if="selectMissing"
      class="rp-detail-card"
      data-testid="report-select-missing"
    >
      <p class="rp-card-title">
        The linked result does not exist in this testrun.
      </p>
      <p class="rp-dim">
        It may have been pruned, or the link is stale.
      </p>
    </div>
    <!-- ITEM 2 (report-ux-refinements): nothing selected → the
         OVERVIEW dashboard (Allure parity: the AWESOME report opens on
         its overview). Composed, never duplicated — the same
         RunOverviewView the retired run-detail route rendered;
         embedded mode drops its Show report button (we are it). At the
         non-wide tiers this state renders inside the sheet (the
         Overview button opens it — §2.4: "the Overview is reached by
         the Overview button and is the sheet too"). -->
    <div
      v-else
      class="rp-overview"
      data-testid="report-overview-pane"
    >
      <RunOverview
        :project="project"
        :testrun-id="testrunId"
        :testrun="testrun"
        embedded
      />
    </div>
  </div>
</template>

<style scoped>
/* moved VERBATIM from TestRunReportView.vue (R3) — the payload owns
 * its states' styles now; the wide pane's pixels are unchanged (same
 * rules, same specificity, a different file) */
.rp-detail {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
.rp-detail-body {
  /* THE DETAIL CROSSFADE (ux-overhaul P2): 120ms — a selection change
   * swaps the pane fast, reading as a crossfade against the resting
   * pane; the keyed remount replays it per result.
   * NO MAX-WIDTH CAP (item 4): the detail fills the pane at every
   * width — 1920 and 2560 verified by screenshot assertions; the
   * readable-length law yields to the user's explicit fill order. */
  animation: tor-rise-in var(--tor-motion-fast) var(--tor-ease-out);
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-6);
}
.rp-detail-body.rp-detail-still {
  animation: none;
}
/* the NO-RECORD CARD (item 4, Q1 resolved — Allure's own empty state
 * is a card): one centered raised card on the pane, never a full-bleed
 * void; both no-record surfaces (nothing selected / stale link) wear it */
.rp-detail-card {
  margin: var(--tor-space-6) auto 0;
  width: min(520px, calc(100% - var(--tor-space-6)));
  padding: var(--tor-space-4) var(--tor-space-4) var(--tor-space-6);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-raised);
  box-shadow: var(--tor-shadow-sm);
  text-align: center;
}
.rp-card-title {
  margin: 0 0 var(--tor-space-1);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.rp-dim {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the OVERVIEW pane (item 2): the composed dashboard rides the detail
 * pane's scroll, centered with a reading-friendly cap — a dashboard,
 * not a full-bleed table */
.rp-overview {
  max-width: 1080px;
  margin: 0 auto;
  padding: var(--tor-space-4) var(--tor-space-5) var(--tor-space-6);
}
/* THE SHEET POSTURE (§2.6): the payload rides DetailSheet's frame —
 * flex:1 against the sheet's header column, and the home-indicator
 * band never eats the content's last row (the sheet owns the inset) */
</style>
