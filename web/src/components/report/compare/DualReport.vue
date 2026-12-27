<script setup lang="ts">
/**
 * DualReport (openspec add-report-v3, C6; add-compare-refinements S3):
 * the compare page's SIDE BY SIDE presentation — two DETAIL columns
 * (ComposedResultDetail x2: base left, current right), nothing else.
 *
 * The owner's ask ("the report side by side mode should only show the
 * test details") killed the panes' embedded test lists, and with them
 * the machinery that only served those lists: the chain toggle, the
 * shared/per-pane browser states, the pick/re-chain logic, the
 * proportional scroll sync and the rail (about 190 lines — the Opus
 * review's S3/D8). The page's ChangeList is the ONE list; the shared
 * PairHeader above both presentations carries the pair context and
 * the pager.
 *
 * Counterpart empty states: a one-sided pair (Added/Removed) renders
 * the missing side's column as "Not in this run" with the note naming
 * where the case lives.
 *
 * THE TIERS (fable Block 0 R6, §2.4 compare row — the mobile law):
 *   ≥1280      both columns side by side (the desktop the page was
 *              built for — unchanged)
 *   1024–1279  the wide tier's own fit rule (pre-R6, kept): the two
 *              columns cannot both fit — Base/Current tabs show one
 *              at a time
 *   ≤1023      STACKED DUAL: base over target, honest half-heights
 *              (each pane keeps its Base/Current label pinned at its
 *              top — the sticky mode chip — and scrolls itself). The
 *              tier comes from useViewport (§2.1: one source), never
 *              a local width line.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { ResultItem } from '@/api/types'
import { useViewport } from '@/lib/viewport'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import type { ComparePairW } from './comparePage'

const props = defineProps<{
  project: string
  baseRunId: string
  currentRunId: string
  /** the selected pair (drives the counterpart empty states) */
  pair: ComparePairW | null
  /** the pair's two sides as selectable rows (final attempts) */
  baseResult: ResultItem | null
  currentResult: ResultItem | null
}>()

// --- counterpart empty states ----------------------------------------------------------

/** one-sided pairs: the missing side's column carries the note; the
 *  note names where the case DOES live, so the empty state points
 *  somewhere */
const baseCounterpart = computed(() =>
  props.pair && !props.pair.base
    ? 'This case has no result in the base run: it lives on the current side only.'
    : '',
)
const currentCounterpart = computed(() =>
  props.pair && !props.pair.current
    ? 'This case has no result in the current run: it lives on the base side only.'
    : '',
)

// --- the tiers (§2.1: useViewport is the one source) -------------------------

const { compact, narrow } = useViewport()
/** ≤1023: base over target, one pane under the other (§2.4) */
const stacked = computed(() => compact.value || narrow.value)

// --- the wide tier's own fit rule (1024–1279: Base/Current tabs, one column
//     at a time — the pre-R6 behavior, kept verbatim for the wide band) -------

const WIDE_TABS_QUERY = '(max-width: 1279px)'
const wideTabs = ref(false)
let mq: MediaQueryList | null = null

function onMqChange() {
  wideTabs.value = !!mq?.matches
}

onMounted(() => {
  if (typeof window.matchMedia === 'function') {
    mq = window.matchMedia(WIDE_TABS_QUERY)
    onMqChange()
    mq.addEventListener('change', onMqChange)
  }
})
onBeforeUnmount(() => {
  mq?.removeEventListener('change', onMqChange)
})

/** the tabs exist only in the wide band that cannot fit both columns
 *  (1024–1279): below wide the STACK shows both (§2.4) */
const tabsMode = computed(() => wideTabs.value && !stacked.value)

const activeTab = ref<'base' | 'current'>('base')
function showPane(side: 'base' | 'current') {
  activeTab.value = side
}
</script>

<template>
  <div
    class="dr"
    data-testid="dual-report"
  >
    <!-- the wide band's fit rule (1024–1279): the columns cannot both
         fit — Base/Current tabs. Below wide the STACK shows both -->
    <div
      v-if="tabsMode"
      class="dr-tabs"
      role="group"
      aria-label="Compare side"
      data-testid="dual-tabs"
    >
      <button
        type="button"
        class="dr-tab tor-ring-inset"
        :class="{ on: activeTab === 'base' }"
        :aria-pressed="activeTab === 'base'"
        data-testid="dual-tab-base"
        @click="showPane('base')"
      >
        Base
      </button>
      <button
        type="button"
        class="dr-tab tor-ring-inset"
        :class="{ on: activeTab === 'current' }"
        :aria-pressed="activeTab === 'current'"
        data-testid="dual-tab-current"
        @click="showPane('current')"
      >
        Current
      </button>
    </div>

    <div
      class="dr-panes"
      :class="{ 'dr-panes-tabs': tabsMode, 'dr-panes-stacked': stacked }"
      :data-stacked="stacked || undefined"
    >
      <section
        class="dr-col"
        :class="{ 'dr-col-hidden': tabsMode && activeTab !== 'base' }"
        aria-label="Base test details"
        data-testid="dual-col-base"
      >
        <p class="dr-col-label">
          Base
        </p>
        <div class="dr-col-body">
          <ComposedResultDetail
            v-if="baseResult"
            :key="baseResult.id"
            :project="project"
            :testrun-id="baseRunId"
            :result="baseResult"
            side-by-side
          />
          <div
            v-else-if="baseCounterpart"
            class="dr-col-card"
            data-testid="pane-counterpart-base"
          >
            <TorEmptyState
              title="Not in this run"
              :hint="baseCounterpart"
            />
          </div>
          <div
            v-else
            class="dr-col-card"
            data-testid="pane-empty-base"
          >
            <TorEmptyState
              title="Select a test"
              hint="Pick a pair in the change list: both sides render here."
            />
          </div>
        </div>
      </section>
      <div
        class="dr-divider"
        aria-hidden="true"
      />
      <section
        class="dr-col"
        :class="{ 'dr-col-hidden': tabsMode && activeTab !== 'current' }"
        aria-label="Current test details"
        data-testid="dual-col-current"
      >
        <p class="dr-col-label">
          Current
        </p>
        <div class="dr-col-body">
          <ComposedResultDetail
            v-if="currentResult"
            :key="currentResult.id"
            :project="project"
            :testrun-id="currentRunId"
            :result="currentResult"
            side-by-side
          />
          <div
            v-else-if="currentCounterpart"
            class="dr-col-card"
            data-testid="pane-counterpart-current"
          >
            <TorEmptyState
              title="Not in this run"
              :hint="currentCounterpart"
            />
          </div>
          <div
            v-else
            class="dr-col-card"
            data-testid="pane-empty-current"
          >
            <TorEmptyState
              title="Select a test"
              hint="Pick a pair in the change list: both sides render here."
            />
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.dr {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-canvas);
}

/* the narrow tabs */
.dr-tabs {
  flex: none;
  display: flex;
  gap: 4px;
  padding: 6px var(--tor-space-4) 0;
  background: var(--color-bg-raised);
}
.dr-tab {
  flex: 1;
  padding: 4px 10px;
  border: 1px solid var(--color-border-default);
  border-bottom: 0;
  border-radius: var(--tor-radius-control) var(--tor-radius-control) 0 0;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  cursor: pointer;
}
.dr-tab.on {
  background: var(--color-nav-item-bg-active);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}

/* the two detail columns: an even split with a hairline divider (the
 * page is already the resizable split). Each column scrolls ITSELF
 * (the per-pane law). In the wide band's tab mode the hidden column
 * must NOT reserve its track: the grid collapses to ONE column */
.dr-panes {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 1px minmax(0, 1fr);
  min-width: 0;
}
.dr-panes-tabs {
  grid-template-columns: minmax(0, 1fr);
}
.dr-panes-tabs .dr-divider {
  display: none;
}
/* THE STACKED DUAL (≤1023, §2.4): base over target — the same even
 * split rotated, one honest half-height each (minmax(0,1fr) rows:
 * neither pane can starve the other), the hairline between them
 * horizontal. Each pane's Base/Current label stays pinned at its top
 * — the sticky mode chip — while its body scrolls under it */
.dr-panes-stacked {
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr) 1px minmax(0, 1fr);
}
.dr-divider {
  background: var(--color-border-subtle);
  min-height: 0;
}
.dr-col {
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
}
.dr-col-hidden {
  display: none;
}
.dr-col-label {
  flex: none;
  margin: 0;
  padding: 3px var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.dr-col-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.dr-col-card {
  flex: 1;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: clamp(24px, 12vh, 96px);
}
</style>
