<script setup lang="ts">
/**
 * LastRunsStrip (openspec add-analytics-foundations §4 item 7): the
 * last-10 history strip, "the most-copied per-test surface across the
 * rivals" — one cell per RUN (retries collapse to the latest attempt),
 * oldest to newest, each cell a link straight into that run's report at
 * the exact result.
 *
 * Two data modes:
 *   - FETCH (default): give it a caseId; it reads the testcase history
 *     endpoint (routed today; the same one the case view reads) and
 *     keeps itself honest with a seq + AbortController guard.
 *   - DATA-IN: give it `history` (the case view already loads the full
 *     set; zero extra fetches there).
 *
 * Honest degradation when data is thin (the chart-label model from
 * add-run-identity-labels): the count line names the TRUE history
 * ("9 of 12 runs" when the pane clips a deeper one, "3 runs so far"
 * only when the whole history is that thin — B1AR2-01), labels fall
 * back identity → date, same-day neighbours keep only the time (the
 * day rides the day-change cell — B1AR2-02), and a first-run history
 * says so plainly. Never color alone: every cell's status rides the
 * package's status ICON (the report's own TreeItemIcon glyph set: X,
 * exclamation, check, dash, question), the accessible name and the
 * hover title. A purged history says so (the endpoint's explicit
 * state), never "No history yet".
 *
 * UNDER A COUNTED HEADING (openspec simplify-testcase-page R4): the
 * test case page's "Runs" heading carries the count, so its host passes
 * `order-only` and the count line reads "oldest to newest" alone.
 *
 * THE HEADING (openspec add-ui-page-anatomy, task 3.C; design 3, L32):
 * the strip's heading is the licensed `.tor-eyebrow` (base.css's muted
 * caps form), not a hand copy of it: the `.title` rule (xs/600/uppercase
 * with caps tracking) is retired.
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { api } from '@/api/client'
import type { HistoryItem, ListEnvelope } from '@/api/types'
import { absTime, humanDuration } from '@/lib/format'
import { PreactIsland } from '@/lib/preactIsland'
import { useSpaceNav } from '@/lib/spaceNav'
import { fittedCount, lastRunCells, lastRunCountLine, lastRunLabels, lastRunTitle, lastRunWindow, LRS_CELL_MIN, LRS_GAP, RUN_ORDER, type LastRunCell } from '@/lib/lastRuns'

const props = withDefaults(
  defineProps<{
    project: string
    /** fetch mode: the testcase whose history the strip reads */
    caseId?: string
    /** data-in mode: an already-loaded history (newest first, like the wire) */
    history?: HistoryItem[]
    /** the run being viewed: its cell carries the "this run" mark */
    currentRunId?: string
    /** how many runs the strip shows (default 10) */
    limit?: number
    /** the host's heading carries the count: the line states the order alone */
    orderOnly?: boolean
  }>(),
  { caseId: '', history: undefined, currentRunId: '', limit: 10, orderOnly: false },
)

const route = useRoute()
const { projectParams } = useSpaceNav()

const FETCH_WINDOW = 100 // attempts: covers 10 runs with retries, the case view's own bound

const fetched = ref<HistoryItem[]>([])
const loading = ref(false)
const error = ref('')
/** the endpoint's explicit purged state (routes_query pins
 * page.state = 'purged' when a case HAD attempts whose runs are gone):
 * surfaced as its own state, never as "never ran" */
const purged = ref(false)
let seq = 0
let ctrl: AbortController | null = null

async function fetchHistory() {
  if (!props.project || !props.caseId) return
  const mySeq = ++seq
  ctrl?.abort()
  ctrl = new AbortController()
  loading.value = true
  error.value = ''
  try {
    const env = await api<ListEnvelope<HistoryItem> & { page?: { state?: string } }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/results`,
      { params: { limit: FETCH_WINDOW, order: 'created:desc' }, signal: ctrl.signal },
    )
    if (mySeq !== seq) return
    fetched.value = env.data ?? []
    purged.value = env.page?.state === 'purged'
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
    fetched.value = []
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [props.project, props.caseId],
  () => {
    // the previous case's cells never linger: fetch mode clears its
    // state before (re)fetching, so a slow resolve cannot paint stale
    // runs and an emptied caseId never shows the old case's history
    fetched.value = []
    purged.value = false
    error.value = ''
    if (props.caseId) void fetchHistory()
    else {
      seq++
      ctrl?.abort()
      loading.value = false
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  seq++
  ctrl?.abort()
})

const source = computed<HistoryItem[]>(() => props.history ?? fetched.value)

// ── the B1A-03 fit law: the strip fits its pane, the current run
// always visible. The pane width is MEASURED (ResizeObserver on the
// cells track); the count that fits is floor((w+gap)/(cell+gap)) and
// the visible window keeps the newest cells, clamped so the viewed
// run's cell never falls off (lastRunWindow). Environments without
// ResizeObserver (jsdom) keep the full limit — no layout, no fit. ──
const cellsEl = ref<HTMLElement | null>(null)
const paneWidth = ref(0)
let ro: ResizeObserver | null = null
// the ol is v-else (it renders only once data lands) — wire the
// observer when the ELEMENT appears, not on mount (cellsEl is null
// while the loading/empty states render)
watch(cellsEl, (el) => {
  ro?.disconnect()
  ro = null
  paneWidth.value = 0
  if (!el || typeof ResizeObserver !== 'function') return
  ro = new ResizeObserver((entries) => {
    const w = entries.at(-1)?.contentRect.width ?? 0
    if (w > 0) paneWidth.value = w
  })
  ro.observe(el)
})
onBeforeUnmount(() => {
  ro?.disconnect()
  ro = null
})

/** B1AR2-01: the count line names the TRUE history depth, so the
 *  collapse keeps every run it can see (max: Infinity) — the display
 *  seed takes the newest `limit`, the count names the whole set. The
 *  fetch mode's FETCH_WINDOW (100 attempts) remains the honest bound
 *  on how deep "the whole set" can be. */
const collapsed = computed<LastRunCell[]>(() =>
  lastRunCells(source.value, { currentRunId: props.currentRunId || undefined, max: Infinity }),
)
const displaySeed = computed<LastRunCell[]>(() =>
  collapsed.value.slice(Math.max(0, collapsed.value.length - props.limit)),
)
/** how many cells fit the measured pane (the full limit until the
 *  first measurement lands — one paint at most) */
const fit = computed(() =>
  paneWidth.value > 0 ? fittedCount(paneWidth.value, props.limit, LRS_CELL_MIN, LRS_GAP) : props.limit,
)
const cells = computed<LastRunCell[]>(() => lastRunWindow(displaySeed.value, fit.value))
const labels = computed(() => lastRunLabels(cells.value))
const countLine = computed(() => {
  if (!cells.value.length) return ''
  return props.orderOnly ? RUN_ORDER : lastRunCountLine(cells.value, collapsed.value.length, props.limit)
})
const lastIndex = computed(() => cells.value.length - 1)

/** the latest cell (the strip's right edge) is "now"; a single-cell
 *  history is the first run, said plainly */
const thinNote = computed(() => {
  if (!props.orderOnly && cells.value.length === 1) return cells.value[0]?.isCurrent ? 'first run: this one' : 'first run'
  return ''
})

function titleOf(cell: LastRunCell): string {
  return lastRunTitle(cell, absTime, humanDuration)
}

/** LABEL IN NAME (fix-result-a11y, WCAG 2.5.3): the link's name starts with
 *  the words the cell shows (its label, and "this run" on the viewed run, so
 *  the title's own mark is not said twice), then says what the title says */
function nameOf(cell: LastRunCell, label: string): string {
  const shown = cell.isCurrent ? `${label} this run` : label
  return `${shown} · ${titleOf({ ...cell, isCurrent: false })}`
}
</script>

<template>
  <section
    class="strip"
    :aria-label="`Last ${cells.length} runs`"
    data-testid="lrs-strip"
  >
    <div class="head">
      <h3 class="tor-eyebrow">
        Last {{ cells.length }} runs
      </h3>
      <p
        v-if="countLine"
        class="count tor-nums"
        data-testid="lrs-count"
      >
        {{ countLine }}<template v-if="thinNote">
          · {{ thinNote }}
        </template>
      </p>
    </div>

    <p
      v-if="loading && !cells.length"
      class="state"
      aria-busy="true"
      data-testid="lrs-loading"
    >
      Loading recent runs…
    </p>
    <p
      v-else-if="error"
      class="state bad"
      role="alert"
      data-testid="lrs-error"
    >
      {{ error }}
    </p>
    <p
      v-else-if="purged && !cells.length"
      class="state"
      data-testid="lrs-purged"
    >
      History purged: this case ran before, but its runs were purged;
      nothing is left to show.
    </p>
    <p
      v-else-if="!cells.length"
      class="state"
      data-testid="lrs-empty"
    >
      No history yet.
    </p>

    <ol
      v-else
      ref="cellsEl"
      class="cells"
      data-testid="lrs-cells"
    >
      <li
        v-for="(c, i) in cells"
        :key="c.entry.id"
        class="cell"
        :class="{ current: c.isCurrent }"
        :data-current="c.isCurrent || undefined"
      >
        <router-link
          class="cell-link tor-ring-inset"
          :to="{
            name: 'testrun-report',
            params: { ...projectParams(project), testrunId: c.entry.testrun?.id ?? '' },
            hash: `#${c.entry.id}`,
            // the query-keep law (85a3f48): a hash-only location makes
            // vue-router re-derive the query from this location alone —
            // it would silently drop ?nav=0 (the bare embed would grow
            // the app shell mid-session) and ?show=hidden (a hidden
            // run's deep link would lose its maintainer flag)
            query: { ...route.query },
          }"
          :title="titleOf(c)"
          :aria-label="nameOf(c, labels[i] ?? '')"
          :data-testid="`lrs-cell-${i}`"
          :data-status="c.entry.status"
        >
          <span
            class="mark"
            aria-hidden="true"
          >
            <PreactIsland
              :comp="TreeItemIcon"
              :island-props="{ status: c.entry.status || 'unknown', className: 'lrs-status' }"
            />
          </span>
          <span class="label tor-nums">{{ labels[i] }}</span>
          <!-- the space is read, never painted (a flex column): without it
               the cell's shown text is one word, "20:42this run", that no
               name can hold -->
          <template v-if="c.isCurrent">
            {{ ' ' }}<span class="now">this run</span>
          </template>
          <span class="tor-sr">{{ c.entry.status }}<template v-if="c.retries">
            , {{ c.retries }} retr{{ c.retries === 1 ? 'y' : 'ies' }}
          </template></span>
        </router-link>
      </li>
    </ol>
    <p
      v-if="cells.length && lastIndex >= 0"
      class="tor-sr"
    >
      The strip runs oldest to newest; the rightmost cell is the latest run.
    </p>
  </section>
</template>

<script lang="ts">
export default { name: 'LastRunsStrip' }
</script>

<style scoped>
.strip {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--tor-space-3);
}
.tor-eyebrow {
  margin: 0;
}
.count {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}

.cells {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0 0;
  display: flex;
  gap: var(--tor-space-2);
  overflow-x: auto;
  scrollbar-width: thin;
  /* POSITIONED (B1A-03): the cells' sr-only spans are position:absolute
   * with no offsets — without a positioned ancestor their containing
   * block is the viewport, so the LAST cell's mark escaped every clip
   * (ol, pane, shell) and stretched documentElement.scrollWidth by
   * the overhang (the 29px desktop overflow). Relative here folds
   * them into the ol's own scroll clip. */
  position: relative;
}
.cell {
  flex: 0 0 auto;
}
.cell-link {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  width: 76px;
  padding: var(--tor-space-1) 2px;
  border-radius: var(--tor-radius-control);
  text-decoration: none;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out);
}
.cell-link:hover {
  background: var(--color-control-bg-hover);
}
.mark {
  display: inline-flex;
  line-height: 0;
}
.mark :deep(.lrs-status) {
  /* the package default pads for tree rows; the strip cell is denser */
  padding: 0;
}
.cell.current .mark {
  border-radius: var(--tor-radius-pill); /* the pill radius is reserved for status marks */
  /* a STATE mark, not focus: a shadow ring (focus is the global outline
   * now — the sweep bans component focus-ring outline literals, state
   * marks included; the paint is unchanged) */
  box-shadow: 0 0 0 2px var(--color-focus-ring);
}
.label {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.cell.current .label {
  color: var(--color-text-primary);
  font-weight: 500;
}
.now {
  font-size: var(--tor-text-xs);
  color: var(--color-nav-item-text-active);
  line-height: 1;
}
</style>
