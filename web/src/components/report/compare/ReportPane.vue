<script setup lang="ts">
/**
 * ReportPane (openspec add-report-v3, C5): the one-run report pane —
 * the standard report's list+detail anatomy, extracted for reuse
 * across compare surfaces (C6's dual mode mounts it twice). Built from
 * the report's own primitives, consumed as-is: ResultsTreeSidebar
 * (the grouped tree + its hierarchy dropdown, controlled), the flat
 * per-case list of report-v3 item 8 (TreeNodeRow rows the pane renders
 * itself, so an EXTERNAL selection highlights — the tree keeps its own
 * click highlight exactly like the report's hash deep links), and
 * ComposedResultDetail (one detail implementation, every mount).
 *
 * CONTROLLED BY CONTRACT: the browsing state (hierarchy / order /
 * search / status-retry-flaky quick filters) arrives as ONE
 * `browser` prop and every user action emits a PATCH — never a local
 * write. The dual composition mirrors the patches across both panes
 * while the chain is on (shared grouping/filter/sort, the design's
 * law) and keeps them apart when it is off. The selection is
 * controlled too: `selected` renders the detail; row clicks emit
 * select(result) and the owner decides what a selection means.
 *
 * Not carried over from the full report (deliberate, dual-context
 * cuts): the run-summary tabs (Summary/Infos/Defects/Attachments —
 * run-level context, duplicated noise at half width), the transition
 * quick filter (per-run history fan-out), live SSE true-up (a compare
 * reads finished runs), and the draggable split (the pane keeps a
 * fixed proportional column split; the page is the split that matters
 * in dual mode).
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { ListEnvelope, ResultItem, TestRunDetail, TreeNode } from '@/api/types'
import { absTime, humanDuration, relTime } from '@/lib/format'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import ResultsTreeSidebar from '@/components/report/ResultsTreeSidebar.vue'
import TreeNodeRow from '@/components/report/TreeNodeRow.vue'
import StatusChip from '@/components/StatusChip.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'
import {
  PANE_ORDERS,
  flatCaseRows,
  matchesSearch,
  orderParamsOf,
  paneRsql,
  parseSearchTokens,
  searchActive,
  toggleStatusKeys,
  type PaneBrowserState,
  type PaneSearchIndexEntry,
} from './reportPane'

const props = defineProps<{
  project: string
  testrunId: string
  /** which side of the comparison this pane is (the side chip + labels) */
  side: 'base' | 'current'
  /** the run's loaded detail (title, verdict, counters); null while loading */
  run: TestRunDetail | null
  /** the CONTROLLED browsing state (patches ride update:browser) */
  browser: PaneBrowserState
  /** the CONTROLLED selection: its result renders in the detail column */
  selected: ResultItem | null
  /** the counterpart empty state's note: set when the linked pair has no
   *  result in THIS run (Added/Removed pairs) — the detail column shows
   *  it instead of the plain select-a-test card */
  counterpartNote?: string
  showHidden?: boolean
}>()

const emit = defineEmits<{
  select: [result: ResultItem]
  'update:browser': [patch: Partial<PaneBrowserState>]
  /** the list column scrolled (the dual composition syncs the panes) */
  scroll: []
}>()

const SIDE_LABEL: Record<'base' | 'current', string> = { base: 'Base', current: 'Current' }

// --- the header -----------------------------------------------------------------------

const title = computed(() => props.run?.title || props.run?.externalRef || props.testrunId)
const durationText = computed(() => {
  const r = props.run
  if (!r) return ''
  const start = r.startedAt || r.createdAt
  const stop = r.finishedAt ?? 0
  return start && stop && stop > start ? humanDuration(stop - start) : ''
})
const counters = computed(() => props.run?.counters ?? null)

// --- the browsing state (controlled; every write is a patch) ---------------------------

function patch(p: Partial<PaneBrowserState>) {
  emit('update:browser', p)
}

const tokens = computed(() => parseSearchTokens(props.browser.search))
const isSearchActive = computed(() => searchActive(tokens.value))
const treeRsql = computed(() => paneRsql(props.browser))
const orderLabel = computed(() => PANE_ORDERS.find((o) => o.value === props.browser.order)?.label ?? props.browser.order)

const sortMenuOpen = ref(false)

/** the house popover-key law (the report's onPopoverKey): Escape closes
 * the open menu — the control keeps its focus */
function onPopoverKey(e: KeyboardEvent) {
  if (e.key === 'Escape') sortMenuOpen.value = false
}

function setOrder(v: string) {
  sortMenuOpen.value = false
  if (v !== props.browser.order) patch({ order: v })
}

// the tag chips' add/remove law (the report bar's grammar: one input,
// words + tokens recombined)
function searchWordsPlus(tags: string[]): string {
  const words = tokens.value.words.join(' ')
  return `${words ? words + ' ' : ''}${tags.join(' ')}`
}

function addTag(value: string) {
  const tags = [...new Set([...tokens.value.tags, value.toLowerCase()])]
  patch({ search: searchWordsPlus(tags) })
}

function removeTag(value: string) {
  patch({ search: searchWordsPlus(tokens.value.tags.filter((t) => t !== value)) })
}

function toggleQuick(key: 'retryOnly' | 'flakyOnly') {
  patch({ [key]: !props.browser[key] } as Partial<PaneBrowserState>)
}

// --- the flat set (fetch-once-per-run, refetched on order change) ----------------------

const FLAT_LIMIT = 500
const results = ref<ResultItem[]>([])
const resultsTotal = ref(0)
const resultsLoading = ref(false)
const searchIndex = ref(new Map<string, PaneSearchIndexEntry>())
// SEPARATE guards (the review lesson from the page's own context loads):
// the flat set and the search index fetch CONCURRENTLY on the first flat
// need — one shared seq would make each land as the other's "stale" write
let flatSeq = 0
let idxSeq = 0
let flatLoadedForRun = ''

async function fetchFlat() {
  // the run id is CAPTURED at call time: a run switch mid-flight must
  // never land the old run's rows as the new id's (the write below
  // stamps the captured id, and the seq guard drops the stale write)
  const runId = props.testrunId
  const my = ++flatSeq
  resultsLoading.value = true
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(runId)}/results`,
      {
        params: {
          limit: FLAT_LIMIT,
          order: orderParamsOf(props.browser.order),
          ...(props.showHidden ? { show: 'hidden' } : {}),
        },
      },
    )
    if (my !== flatSeq) return
    results.value = env.data ?? []
    resultsTotal.value = env.page?.total ?? results.value.length
    flatLoadedForRun = runId
  } catch {
    if (my !== flatSeq) return
    results.value = []
    resultsTotal.value = 0
  } finally {
    if (my === flatSeq) resultsLoading.value = false
  }
}

async function fetchSearchIndex() {
  const runId = props.testrunId
  const my = ++idxSeq
  try {
    const env = await api<Array<{ id: string; labels?: string; fullName?: string }>>(
      // the synthesizer's contract path (the report's own search index):
      // label strings for tag tokens, fullName for the word match
      `/testruns/${encodeURIComponent(runId)}/report/awesome/widgets/default/search-index.json`,
      { params: props.showHidden ? { show: 'hidden' } : {} },
    )
    if (my !== idxSeq) return
    const map = new Map<string, PaneSearchIndexEntry>()
    for (const row of Array.isArray(env) ? env : []) {
      map.set(row.id, { labels: row.labels ?? '', fullName: row.fullName ?? '' })
    }
    searchIndex.value = map
  } catch {
    if (my !== idxSeq) return
    searchIndex.value = new Map() // search still works over names
  }
}

/** flat replaces the tree while a client-side filter is active (search
 *  — the tree API cannot express it) or when the hierarchy dropdown's
 *  Flat entry is picked (the sidebar's offerFlat law) */
const flatMode = computed(() => isSearchActive.value || props.browser.groupBy === 'flat')

// the first flat need loads the set (+ the index for tag tokens); an
// order change re-reads it in the new order (the report's law)
watch(
  flatMode,
  (on) => {
    if (on && flatLoadedForRun !== props.testrunId) {
      void fetchFlat()
      void fetchSearchIndex()
    }
  },
  { immediate: true },
)
watch(
  () => props.browser.order,
  () => {
    if (flatLoadedForRun === props.testrunId) void fetchFlat()
  },
)
watch(
  () => props.testrunId,
  () => {
    // a run switch invalidates the loaded set AND any in-flight fetch:
    // bumping the seqs makes the old run's late response fail its own
    // guard (it would write the OLD rows and stamp them loaded for the
    // NEW id), and resetting loading un-sticks the spinner the stale
    // fetch's finally would never clear. With flat mode already ON the
    // flatMode watcher stays silent (no change), so the refetch is
    // kicked here.
    flatSeq++
    idxSeq++
    flatLoadedForRun = ''
    results.value = []
    resultsTotal.value = 0
    searchIndex.value = new Map()
    resultsLoading.value = false
    if (flatMode.value) {
      void fetchFlat()
      void fetchSearchIndex()
    }
  },
)
watch(
  () => props.showHidden,
  () => {
    // the visibility flag rides every fetch: a toggle invalidates the
    // loaded set exactly like a run switch (ids unchanged) — refetch
    // when the flat surface is live, with the seqs bumped so an
    // in-flight response under the old flag loses
    if (!flatMode.value && flatLoadedForRun !== props.testrunId) return
    flatSeq++
    idxSeq++
    resultsLoading.value = false
    void fetchFlat()
    void fetchSearchIndex()
  },
)

/** the per-case rows the pane renders in flat mode (item 8: last
 *  attempt, full-ID subtitle, retry count), narrowed by the pane's
 *  client-side filters over the CASE's latest attempt */
const visibleFlatRows = computed(() => {
  const rows = flatCaseRows(results.value)
  const st = props.browser.statuses
  return rows.filter(
    (row) =>
      (!st.length || st.includes(row.result.status)) &&
      (!props.browser.retryOnly || row.retries > 0) &&
      (!props.browser.flakyOnly || row.result.flaky) &&
      (!isSearchActive.value || matchesSearch(row.result, tokens.value, searchIndex.value)),
  )
})

function onSelectNode(node: TreeNode | null) {
  if (node?.type === 'result' && node.result) emit('select', node.result)
}

// keyboard: ←/→ step nothing here (the pager lives in the dual rail);
// the pane keeps focus rings on rows via TreeNodeRow's own handling

const listEl = ref<HTMLElement | null>(null)
defineExpose({ listEl })

const detailState = computed(() => {
  if (props.counterpartNote) return 'counterpart' as const
  if (props.selected) return 'result' as const
  return 'empty' as const
})
</script>

<template>
  <section
    class="rpn"
    :data-side="side"
    data-testid="report-pane"
    :aria-label="`${SIDE_LABEL[side]} run pane`"
  >
    <!-- the pane header: side chip + run title + verdict + the meta line -->
    <header class="rpn-head">
      <div class="rpn-titlerow">
        <span class="rpn-side">{{ SIDE_LABEL[side] }}</span>
        <h2
          class="rpn-title"
          :title="title"
        >
          {{ title }}
        </h2>
        <StatusChip
          v-if="run"
          :status="run.verdict || 'unknown'"
          compact
        />
      </div>
      <p
        v-if="run"
        class="rpn-meta tor-nums"
      >
        started {{ absTime(run.startedAt || run.createdAt) }} ({{ relTime(run.startedAt || run.createdAt) }})<template v-if="durationText">
          · ran {{ durationText }}
        </template>
      </p>
    </header>

    <!-- the filter cluster (controlled: every action patches browser) -->
    <div class="rpn-controls">
      <div class="rpn-search">
        <TorIcon
          name="search"
          :size="14"
        />
        <span
          v-for="t in tokens.tags"
          :key="t"
          class="rpn-tagchip"
        >
          <TorIcon
            name="tag"
            :size="10"
          />
          {{ t }}
          <button
            type="button"
            class="rpn-tagchip-x"
            :aria-label="`Remove tag ${t} from the ${SIDE_LABEL[side]} pane`"
            :data-testid="`pane-tag-x-${t}`"
            @click="removeTag(t)"
          >×</button>
        </span>
        <input
          class="rpn-search-input"
          type="text"
          :value="browser.search"
          placeholder="Search tests: tags as env:staging"
          :aria-label="`Search tests in the ${SIDE_LABEL[side]} run (words match names; key:value tokens match labels)`"
          :data-testid="`pane-search-${side}`"
          spellcheck="false"
          @input="patch({ search: ($event.target as HTMLInputElement).value })"
        >
        <button
          v-if="browser.search"
          type="button"
          class="rpn-search-x"
          :aria-label="`Clear the ${SIDE_LABEL[side]} search`"
          :data-testid="`pane-search-clear-${side}`"
          @click="patch({ search: '' })"
        >
          <TorIcon
            name="x"
            :size="13"
          />
        </button>
      </div>

      <div class="rpn-quick">
        <button
          type="button"
          class="rpn-qbtn"
          :class="{ on: browser.retryOnly }"
          :aria-pressed="browser.retryOnly"
          title="Show cases that were rerun"
          :data-testid="`pane-quick-retry-${side}`"
          @click="toggleQuick('retryOnly')"
        >
          <PreactIsland
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
          />
          Retry
        </button>
        <button
          type="button"
          class="rpn-qbtn"
          :class="{ on: browser.flakyOnly }"
          :aria-pressed="browser.flakyOnly"
          title="Show unstable cases"
          :data-testid="`pane-quick-flaky-${side}`"
          @click="toggleQuick('flakyOnly')"
        >
          <PreactIsland
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
          />
          Flaky
        </button>
        <span
          class="rpn-sortwrap"
          @keydown="onPopoverKey"
        >
          <button
            type="button"
            class="rpn-sortbtn"
            :aria-expanded="sortMenuOpen"
            aria-haspopup="menu"
            :aria-label="`Sort the ${SIDE_LABEL[side]} pane by: ${orderLabel}`"
            :data-testid="`pane-order-${side}`"
            @click="sortMenuOpen = !sortMenuOpen"
          >
            <PreactIsland
              class="rpn-sort-ico"
              :comp="SvgIcon"
              :island-props="{ id: browser.order.endsWith(':desc') ? allureIcons.lineArrowsSortLineDesc : allureIcons.lineArrowsSortLineAsc, size: 'xs' }"
            />
            <span class="rpn-sort-text"><span class="rpn-dim">Sort by</span> {{ orderLabel }}</span>
            <span
              class="rpn-caret"
              aria-hidden="true"
            >▾</span>
          </button>
          <div
            v-if="sortMenuOpen"
            class="rpn-pop rpn-pop-right"
            role="menu"
            :aria-label="`Sort the ${SIDE_LABEL[side]} pane`"
          >
            <button
              v-for="o in PANE_ORDERS"
              :key="o.value"
              type="button"
              class="rpn-pop-item"
              role="menuitem"
              :class="{ active: browser.order === o.value }"
              :data-testid="`pane-order-${side}-${o.value}`"
              @click="setOrder(o.value)"
            >
              <span class="rpn-pop-label">{{ o.label }}</span>
              <span
                v-if="browser.order === o.value"
                class="rpn-pop-check"
                aria-hidden="true"
              >✓</span>
            </button>
          </div>
        </span>
      </div>

      <div
        class="rpn-statusrow"
        role="group"
        :aria-label="`Filter the ${SIDE_LABEL[side]} pane by status`"
      >
        <button
          type="button"
          class="rpn-sbtn"
          :class="{ on: browser.statuses.length === 0 }"
          :aria-pressed="browser.statuses.length === 0"
          :data-testid="`pane-status-total-${side}`"
          @click="patch({ statuses: [] })"
        >
          Total <b class="rpn-badge tor-nums">{{ counters?.total ?? resultsTotal }}</b>
        </button>
        <button
          v-for="s in [
            { key: 'failed', label: 'Failed', n: counters?.failed ?? 0 },
            { key: 'broken', label: 'Broken', n: counters?.broken ?? 0 },
            { key: 'passed', label: 'Passed', n: counters?.passed ?? 0 },
            { key: 'skipped', label: 'Skipped', n: counters?.skipped ?? 0 },
          ]"
          :key="s.key"
          type="button"
          class="rpn-sbtn"
          :class="[s.key, { on: browser.statuses.includes(s.key) }]"
          :aria-pressed="browser.statuses.includes(s.key)"
          :disabled="!s.n && !browser.statuses.includes(s.key)"
          :data-testid="`pane-status-${s.key}-${side}`"
          @click="patch({ statuses: toggleStatusKeys(browser.statuses, s.key) })"
        >
          {{ s.label }} <b class="rpn-badge tor-nums">{{ s.n }}</b>
        </button>
      </div>
    </div>

    <!-- the body: the list column (per-pane scroll) + the detail column -->
    <div class="rpn-body">
      <div
        ref="listEl"
        class="rpn-list"
        data-testid="pane-list"
        @scroll="emit('scroll')"
      >
        <ResultsTreeSidebar
          v-show="!flatMode"
          :project="project"
          :testrun-id="testrunId"
          :group-by="browser.groupBy"
          :filter="treeRsql"
          :show-hidden="showHidden"
          :order="browser.order"
          :offer-flat="true"
          flow
          @select="onSelectNode"
          @update:group-by="(v: string) => patch({ groupBy: v })"
        />
        <div
          v-if="flatMode"
          class="rpn-flatwrap"
        >
          <p
            v-if="resultsLoading && !results.length"
            class="rpn-none"
            aria-busy="true"
          >
            loading results…
          </p>
          <p
            v-else-if="!visibleFlatRows.length"
            class="rpn-none"
            :data-testid="`pane-flat-empty-${side}`"
          >
            No cases match: clear a filter or the search.
          </p>
          <ul
            v-else
            class="rpn-flat"
          >
            <li
              v-for="(row, i) in visibleFlatRows"
              :key="row.result.id"
            >
              <TreeNodeRow
                :node="{
                  type: 'result',
                  key: row.result.id,
                  name: row.result.name ?? row.result.fullName ?? row.result.stableKey,
                  path: row.result.id,
                  counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
                  expandable: false,
                  result: row.result,
                }"
                :depth="0"
                :order="i + 1"
                :children-of="new Map()"
                :cap-of="new Map()"
                :expanded="new Set<string>()"
                :selected-path="''"
                :selected-result-id="selected?.id"
                :subtitle="row.subtitle"
                :retries="row.retries"
                @select="emit('select', row.result)"
              />
            </li>
          </ul>
          <p
            v-if="resultsTotal > results.length"
            class="rpn-none"
          >
            browsing the first {{ results.length }} of {{ resultsTotal }} results;
            refine the search to narrow within them.
          </p>
        </div>
      </div>

      <div
        class="rpn-detail"
        :aria-label="`${SIDE_LABEL[side]} test details`"
      >
        <div
          v-if="detailState === 'result' && selected"
          :key="selected.id"
          class="rpn-detail-body"
        >
          <ComposedResultDetail
            :project="project"
            :testrun-id="testrunId"
            :result="selected"
            offer-filter-tags
            @filter-tag="addTag"
          />
        </div>
        <div
          v-else-if="detailState === 'counterpart'"
          class="rpn-detail-card"
          :data-testid="`pane-counterpart-${side}`"
        >
          <EmptyState
            title="Not in this run"
            :hint="counterpartNote"
          />
        </div>
        <div
          v-else
          class="rpn-detail-card"
          :data-testid="`pane-empty-${side}`"
        >
          <EmptyState
            title="Select a test"
            hint="Pick a case from the list: its steps, errors and attachments render here."
          />
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
/* the pane: a self-contained report column pair. The pane NEVER
 * scrolls as a whole (the per-pane law): the list column scrolls
 * itself; the detail column scrolls itself. */
.rpn {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  flex: 1;
  background: var(--color-bg-primary);
}
.rpn-head {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.rpn-titlerow {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.rpn-side {
  flex: none;
  padding: 0 7px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-muted);
  font-size: 10px;
  line-height: 18px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.rpn-title {
  min-width: 0;
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.rpn-meta {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* the filter cluster */
.rpn-controls {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.rpn-search {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
}
.rpn-search:focus-within {
  border-color: var(--color-focus-ring);
}
.rpn-search-input {
  flex: 1;
  min-width: 40px;
  border: 0;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 26px;
}
.rpn-search-input:focus {
  outline: none;
}
.rpn-search-x {
  display: inline-flex;
  align-items: center;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  padding: 2px;
}
.rpn-search-x:hover {
  color: var(--color-text-primary);
}
.rpn-search-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: 4px;
}
.rpn-tagchip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  font-family: var(--font-mono, ui-monospace, monospace);
}
.rpn-tagchip-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  font: inherit;
  padding: 0 0 0 2px;
  line-height: 1;
}
.rpn-tagchip-x:hover {
  color: var(--color-text-primary);
}
.rpn-tagchip-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

.rpn-quick {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
}
.rpn-qbtn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 8px;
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
.rpn-qbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rpn-qbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rpn-qbtn.on {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-primary);
  font-weight: 600;
}
.rpn-sortwrap {
  position: relative;
  margin-left: auto;
  display: inline-flex;
}
.rpn-sortbtn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 1px 2px;
  white-space: nowrap;
}
.rpn-sortbtn:hover {
  color: var(--color-text-primary);
}
.rpn-sortbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: 4px;
}
.rpn-sort-ico {
  display: inline-flex;
}
.rpn-sort-text {
  max-width: 22ch;
  overflow: hidden;
  text-overflow: ellipsis;
}
.rpn-dim {
  color: var(--color-text-muted);
}
.rpn-caret {
  color: var(--color-text-muted);
  font-size: 9px;
}
.rpn-pop {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  z-index: 20;
  min-width: 160px;
  max-height: 300px;
  overflow: auto;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.rpn-pop-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  padding: 5px 8px;
  border-radius: 4px;
  cursor: pointer;
}
.rpn-pop-item:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rpn-pop-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rpn-pop-item.active {
  color: var(--color-text-primary);
  font-weight: 600;
}
.rpn-pop-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rpn-pop-check {
  color: var(--color-link-text);
}

/* the status row: label + FILLED count badge per status (the badge
 * carries the hue; a set, not a slider — the report's law) */
.rpn-statusrow {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.rpn-sbtn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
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
.rpn-sbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rpn-sbtn:disabled {
  opacity: 0.45;
  cursor: default;
}
.rpn-sbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rpn-sbtn.on {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-primary);
  font-weight: 600;
}
.rpn-badge {
  padding: 0 6px;
  border-radius: 4px;
  font-weight: 600;
}
.rpn-sbtn.failed .rpn-badge {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-text);
}
.rpn-sbtn.broken .rpn-badge {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-text);
}
.rpn-sbtn.passed .rpn-badge {
  background: var(--color-status-passed-bg);
  color: var(--color-status-passed-text);
}
.rpn-sbtn.skipped .rpn-badge {
  background: var(--color-status-skipped-bg);
  color: var(--color-status-skipped-text);
}

/* the body: the list column (fixed proportional share) + the detail */
.rpn-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(200px, 42%) minmax(0, 1fr);
  min-width: 0;
}
.rpn-list {
  min-width: 0;
  min-height: 0;
  overflow-y: auto;
  border-right: 1px solid var(--color-border-subtle);
  overscroll-behavior: contain;
}
.rpn-flatwrap {
  padding: 4px 0 var(--tor-space-4);
}
.rpn-flat {
  list-style: none;
  margin: 0;
  padding: 0;
}
.rpn-none {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rpn-detail {
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  background: var(--color-bg-primary);
}
.rpn-detail-body {
  min-height: 0;
}
.rpn-detail-card {
  flex: 1;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: clamp(24px, 12vh, 96px);
}
</style>
