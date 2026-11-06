<script setup lang="ts">
/**
 * DualReport (openspec add-report-v3, C6): the compare page's SIDE BY
 * SIDE mode — two ReportPanes (C5) over the pairing's two runs, base
 * left, current right, "the standard report layout twice".
 *
 * THE CHAIN (the linked-selection toggle, default ON): a case pick in
 * either pane becomes the PAIR selection (the page's #caseId channel —
 * the same semantic as Diff mode), so both panes land on the same
 * case's result; grouping, filters and sort are ONE shared state
 * mirrored into both panes; the lists scroll in lockstep
 * (proportionally — the runs' trees differ, an absolute offset would
 * lie). With the chain OFF each pane browses alone: its own selection,
 * its own filters, its own scroll — seeded from the live state at the
 * moment of the split, so unchaining never blanks what was on screen.
 * Re-chaining adopts the last-touched side's FILTERS; the selection
 * snaps back to the pair (the #caseId truth is never rewritten from a
 * pane-local pick).
 *
 * Counterpart empty states: a one-sided pair (Added/Removed) renders
 * the missing side's pane as "Not in this run" with the note naming
 * where the case lives. Below 1280px the two panes cannot both fit:
 * Base/Current tabs show one pane at a time (the pair selection and
 * the shared filters keep working — only the viewport splits).
 *
 * The rail above the panes owns the pair-level controls: the chain
 * toggle and, while linked, the pair pager (prev/next steps the SAME
 * filtered pair list Diff mode walks — one selection truth, two
 * presentations).
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ResultItem, TestRunDetail } from '@/api/types'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import TorIcon from '@/components/TorIcon.vue'
import ReportPane from './ReportPane.vue'
import { applyScrollRatio, defaultBrowserState, scrollRatio, type PaneBrowserState } from './reportPane'
import type { ComparePairW } from './comparePage'

const props = defineProps<{
  project: string
  baseRunId: string
  currentRunId: string
  baseRun: TestRunDetail | null
  currentRun: TestRunDetail | null
  showHidden?: boolean
  /** the selected pair (the #caseId channel); null = nothing selected */
  pair: ComparePairW | null
  /** the view-derived results for the pair's two sides (final attempts) */
  baseResult: ResultItem | null
  currentResult: ResultItem | null
  /** the pair pager (steps the filtered pair list), 1-based like the
   * page's own pager context (0 = the selection is not in the list);
   * absent = no walk */
  neighbors?: { index: number; total: number }
  /** an honest selection note (the deep-link partial/absent states) */
  selectionNote?: string
}>()

const emit = defineEmits<{
  'select-case': [key: string]
  step: [dir: -1 | 1]
}>()

// --- the chain + the shared browsing state --------------------------------------------

const linked = ref(true)

/** ONE state while linked; per-pane states when the chain is off. On
 * re-link the LAST TOUCHED side's state wins (the user's most recent
 * choice becomes the shared one — never a silent reset) */
const sharedBrowser = ref<PaneBrowserState>(defaultBrowserState())
const baseBrowser = ref<PaneBrowserState>(defaultBrowserState())
const currentBrowser = ref<PaneBrowserState>(defaultBrowserState())
let lastTouched: 'base' | 'current' = 'current'

function browserOf(side: 'base' | 'current'): PaneBrowserState {
  return linked.value ? sharedBrowser.value : side === 'base' ? baseBrowser.value : currentBrowser.value
}

function onBrowserPatch(side: 'base' | 'current', patch: Partial<PaneBrowserState>) {
  lastTouched = side
  if (linked.value) {
    sharedBrowser.value = { ...sharedBrowser.value, ...patch }
    return
  }
  if (side === 'base') baseBrowser.value = { ...baseBrowser.value, ...patch }
  else currentBrowser.value = { ...currentBrowser.value, ...patch }
}

function toggleLinked() {
  if (linked.value) {
    // unchain: each side seeds its OWN state from the live one — the
    // filters from the shared browser state, and the picks from the
    // LINKED selection. The picks are normally NULL at unchain-time
    // (the pair drove the panes), so unseeded both details would blank
    // to "Select a test" at the exact moment the user asked for
    // independence; seeding keeps what was on screen.
    baseBrowser.value = { ...sharedBrowser.value }
    currentBrowser.value = { ...sharedBrowser.value }
    basePick.value = baseSelected.value
    currentPick.value = currentSelected.value
    linked.value = false
    return
  }
  // re-chain: the FILTERS adopt the last-touched side's state; the
  // SELECTION falls back to the pair — the #caseId channel is the
  // page's one selection truth, so chaining never rewrites the URL
  // from a pane-local pick (a pick and its counterpart may even sit on
  // different cases; one side must win for both, and the pair is it)
  sharedBrowser.value = { ...(lastTouched === 'base' ? baseBrowser.value : currentBrowser.value) }
  basePick.value = null
  currentPick.value = null
  linked.value = true
}

// --- selection: the pane-local exact attempt + the linked pair -------------------------

/** the exact attempt a pane's own click picked (a retry leaf shows the
 * attempt clicked, not the pair's final one); cleared as soon as the
 * pair moves off its case */
const basePick = ref<ResultItem | null>(null)
const currentPick = ref<ResultItem | null>(null)

const pickKey = (r: ResultItem | null) => (r ? r.caseId || r.stableKey : '')

/** while CHAINED, a pair move clears the picks that no longer match
 * its case (the linked panes follow). While UNCHAINED the panes own
 * their selection: a hash-driven pair change never yanks them. */
watch(
  () => props.pair,
  (p) => {
    if (!linked.value) return
    const key = p ? p.caseId || p.stableKey : ''
    if (pickKey(basePick.value) !== key) basePick.value = null
    if (pickKey(currentPick.value) !== key) currentPick.value = null
  },
)

/** a run switch (a side's RunSwitcher) strands the picks: their result
 * ids belong to the OLD runs, and the new pairing may land on the SAME
 * case — which would keep a stale pick alive through the case match */
watch(
  () => [props.baseRunId, props.currentRunId],
  () => {
    basePick.value = null
    currentPick.value = null
  },
)

function onPaneSelect(side: 'base' | 'current', result: ResultItem) {
  const key = result.caseId || result.stableKey
  // a pick is a touch too: whichever side the user touched last wins
  // the shared FILTERS on the next re-chain
  lastTouched = side
  if (side === 'base') basePick.value = result
  else currentPick.value = result
  if (linked.value) emit('select-case', key)
}

const baseSelected = computed(() =>
  linked.value ? (basePick.value ?? props.baseResult) : basePick.value,
)
const currentSelected = computed(() =>
  linked.value ? (currentPick.value ?? props.currentResult) : currentPick.value,
)

// --- counterpart empty states ----------------------------------------------------------

/** one-sided pairs: the missing side's pane carries the note; the note
 * names where the case DOES live, so the empty state points somewhere */
const baseCounterpart = computed(() =>
  linked.value && props.pair && !props.pair.base
    ? 'This case has no result in the base run: it lives on the current side only.'
    : '',
)
const currentCounterpart = computed(() =>
  linked.value && props.pair && !props.pair.current
    ? 'This case has no result in the current run: it lives on the base side only.'
    : '',
)

// --- the narrow-viewport tabs (<1280px: Base/Current, one pane at a time) ---------------

const NARROW_QUERY = '(max-width: 1279px)'
const narrow = ref(false)
let mq: MediaQueryList | null = null

function onMqChange() {
  narrow.value = !!mq?.matches
}

onMounted(() => {
  if (typeof window.matchMedia === 'function') {
    mq = window.matchMedia(NARROW_QUERY)
    onMqChange()
    mq.addEventListener('change', onMqChange)
  }
})
onBeforeUnmount(() => {
  mq?.removeEventListener('change', onMqChange)
})

const activeTab = ref<'base' | 'current'>('base')
function showPane(side: 'base' | 'current') {
  activeTab.value = side
}

// --- anchor-synced scroll (proportional, while linked + side by side) -------------------

const basePaneEl = ref<InstanceType<typeof ReportPane> | null>(null)
const currentPaneEl = ref<InstanceType<typeof ReportPane> | null>(null)
let syncing = false

function syncFrom(from: HTMLElement | null, to: HTMLElement | null | undefined) {
  if (!from || syncing || !to) return
  const ratio = scrollRatio(from)
  if (ratio === null) return
  syncing = true
  applyScrollRatio(to, ratio)
  requestAnimationFrame(() => {
    syncing = false
  })
}

function onBaseScroll() {
  if (linked.value && !narrow.value) syncFrom(basePaneEl.value?.listEl ?? null, currentPaneEl.value?.listEl)
}
function onCurrentScroll() {
  if (linked.value && !narrow.value) syncFrom(currentPaneEl.value?.listEl ?? null, basePaneEl.value?.listEl)
}

// --- keyboard: ←/→ step the pair while chained (the report reader's law) ----------------

function onKeydown(e: KeyboardEvent) {
  if (!linked.value || !props.neighbors) return
  // SCOPE: the rail (the pager's home) and the two list columns — the
  // surfaces where pair-walking is the natural gesture. Deliberately
  // NOT the detail columns: their tab strips own their arrow keys
  // (WAI-ARIA tabs — the report's own law) and arrows from arbitrary
  // focus inside detail prose would surprise. The panes' search inputs
  // and filter controls live outside this scope too, so typing and
  // caret moves never step.
  const t = e.target as HTMLElement | null
  if (!t?.closest('.dr-rail, .rpn-list')) return
  if (e.key === 'ArrowLeft') {
    e.preventDefault()
    emit('step', -1)
  } else if (e.key === 'ArrowRight') {
    e.preventDefault()
    emit('step', 1)
  }
}
</script>

<template>
  <div
    class="dr"
    data-testid="dual-report"
    @keydown="onKeydown"
  >
    <!-- the rail: the chain toggle + the pair pager + the honest note -->
    <div class="dr-rail">
      <button
        type="button"
        class="dr-chain"
        :class="{ on: linked }"
        :aria-pressed="linked"
        :title="linked ? 'Selection, grouping, filters and sort are shared between the sides' : 'Each side selects and filters independently'"
        data-testid="dual-chain"
        @click="toggleLinked"
      >
        <PreactIsland
          class="dr-chain-icon"
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineGeneralLink1, size: 'xs' }"
        />
        <span>Linked selection</span>
      </button>
      <span
        class="dr-rail-hint"
        data-testid="dual-rail-hint"
      >{{
        linked
          ? 'pick a case on either side: both panes follow, filters and sort are shared'
          : 'each side selects and filters on its own'
      }}</span>
      <span
        v-if="selectionNote"
        class="dr-rail-note"
        data-testid="dual-selection-note"
      >{{ selectionNote }}</span>
      <span class="dr-rail-spacer" />
      <template v-if="linked && neighbors">
        <span
          class="dr-pager-pos tor-nums"
          data-testid="dual-pager-pos"
        >{{ neighbors.index >= 1 ? `${neighbors.index} / ${neighbors.total}` : `${neighbors.total} pairs` }}</span>
        <button
          type="button"
          class="dr-iconbtn"
          :disabled="neighbors.index <= 1"
          title="Previous pair (←)"
          aria-label="Previous pair"
          data-testid="dual-prev"
          @click="emit('step', -1)"
        >
          <TorIcon
            name="chevron-up"
            :size="15"
          />
        </button>
        <button
          type="button"
          class="dr-iconbtn"
          :disabled="neighbors.index < 1 || neighbors.index >= neighbors.total"
          title="Next pair (→)"
          aria-label="Next pair"
          data-testid="dual-next"
          @click="emit('step', 1)"
        >
          <TorIcon
            name="chevron-down"
            :size="15"
          />
        </button>
      </template>
    </div>

    <!-- below 1280px the panes cannot both fit: Base/Current tabs -->
    <div
      v-if="narrow"
      class="dr-tabs"
      role="group"
      aria-label="Compare side"
      data-testid="dual-tabs"
    >
      <button
        type="button"
        class="dr-tab"
        :class="{ on: activeTab === 'base' }"
        :aria-pressed="activeTab === 'base'"
        data-testid="dual-tab-base"
        @click="showPane('base')"
      >
        Base
      </button>
      <button
        type="button"
        class="dr-tab"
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
      :class="{ 'dr-panes-narrow': narrow }"
    >
      <ReportPane
        ref="basePaneEl"
        class="dr-pane"
        :class="{ 'dr-pane-hidden': narrow && activeTab !== 'base' }"
        :project="project"
        :testrun-id="baseRunId"
        :side="'base'"
        :run="baseRun"
        :browser="browserOf('base')"
        :selected="baseSelected"
        :counterpart-note="baseCounterpart"
        :show-hidden="showHidden"
        @select="(r: ResultItem) => onPaneSelect('base', r)"
        @update:browser="(p: Partial<PaneBrowserState>) => onBrowserPatch('base', p)"
        @scroll="onBaseScroll"
      />
      <div
        class="dr-divider"
        aria-hidden="true"
      />
      <ReportPane
        ref="currentPaneEl"
        class="dr-pane"
        :class="{ 'dr-pane-hidden': narrow && activeTab !== 'current' }"
        :project="project"
        :testrun-id="currentRunId"
        :side="'current'"
        :run="currentRun"
        :browser="browserOf('current')"
        :selected="currentSelected"
        :counterpart-note="currentCounterpart"
        :show-hidden="showHidden"
        @select="(r: ResultItem) => onPaneSelect('current', r)"
        @update:browser="(p: Partial<PaneBrowserState>) => onBrowserPatch('current', p)"
        @scroll="onCurrentScroll"
      />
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

/* the rail */
.dr-rail {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
  padding: 4px var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.dr-chain {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 1px 10px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
  white-space: nowrap;
}
.dr-chain:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.dr-chain:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dr-chain.on {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-primary);
  font-weight: 600;
}
.dr-chain-icon {
  display: inline-flex;
}
.dr-rail-hint {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.dr-rail-note {
  flex: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  padding: 0 8px;
  line-height: 18px;
  white-space: nowrap;
}
.dr-rail-spacer {
  flex: 1;
}
.dr-pager-pos {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.dr-iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.dr-iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.dr-iconbtn:disabled {
  opacity: 0.4;
  cursor: default;
}
.dr-iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
  background: var(--color-bg-primary);
  border-color: var(--color-border-default);
  color: var(--color-text-primary);
  font-weight: 600;
}
.dr-tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}

/* the two panes: an even split with a hairline divider (the page is
 * already the resizable split — the dual panes share it evenly). In
 * the narrow tab mode the hidden pane must NOT reserve its track: the
 * grid collapses to ONE column so the visible pane spans the page */
.dr-panes {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 1px minmax(0, 1fr);
  min-width: 0;
}
.dr-panes-narrow {
  grid-template-columns: minmax(0, 1fr);
}
.dr-panes-narrow .dr-divider {
  display: none;
}
.dr-divider {
  background: var(--color-border-subtle);
  min-height: 0;
}
.dr-pane {
  min-width: 0;
  min-height: 0;
}
.dr-pane-hidden {
  display: none;
}
</style>
