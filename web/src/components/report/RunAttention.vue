<script setup lang="ts">
/**
 * RunAttention (openspec improve-run-view R6, R7): the failures named.
 * "What failed?" is the first question a reader brings to a run, so its
 * failed and broken tests stand first: in the run's overview from 1024 up,
 * above the Tests tab's filter below it. A RECORDED DIFFERENCE FROM
 * ALLURE, whose overview names no test.
 *
 * The tests are the FINAL attempts with status failed or broken, in RUN
 * ORDER (the report's default order, asked for by name: the answer without
 * one is not run order), read with the session's `show=hidden` when the
 * report carries it. The NUMBER is the run's counters', so the card and the
 * run totals never differ; a run whose counters show no failure needs no
 * read and renders nothing. On a live run the list is read again when those
 * counts move.
 *
 * A row is a real link to the test (`#<resultId>`, the tab segment and the
 * session flags kept): the report already follows a pushed hash, so no
 * event travels through the hosts. The row's second line is the first
 * non-empty line of the error message, as text, without terminal colour
 * codes; a test without a message shows its name alone.
 *
 * The row pattern is CaseOverview's (glyph slot, row, hover).
 *
 * `hold` (openspec improve-web-performance, R10): where the card stands above
 * content, its list's room is taken before the list is read: as many quiet
 * rows as the counters promise, and "Show all"'s when there are more, so
 * nothing under the card moves when they land.
 */
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { api } from '@/api/client'
import type { ResultItem, TestRunDetail } from '@/api/types'
import { failText } from '@/lib/errorText'
import { stripAnsi } from '@/lib/format'
import { pluralize } from '@/lib/plural'
import { PreactIsland } from '@/lib/preactIsland'
import { parseReportHash, selectionReportHash } from '@/lib/reportHash'

/** the list's own end (the Cases overview's cap): beyond it the Failures
 *  filter is the full list */
const CAP = 50
/** the report's pane tabs, whose segment a row's link keeps */
const TAB_KEYS = ['tests', 'meta', 'defects', 'attachments']

const props = defineProps<{
  project: string
  testrunId: string
  /** the host's read of the test run: the counts are its counters' */
  testrun?: TestRunDetail | null
  /** how many rows show before "Show all" */
  rows: number
  /** the card's heading level under its host (h3 under the overview's h2) */
  headingLevel: 2 | 3
  /** the list's room is held while it is read */
  hold?: boolean
}>()

const route = useRoute()

/** the host's run, and only when it is the one this address names */
const run = computed(() => (props.testrun?.id === props.testrunId ? props.testrun : null))
const failedCount = computed(() => run.value?.counters?.failed ?? 0)
const brokenCount = computed(() => run.value?.counters?.broken ?? 0)
const count = computed(() => failedCount.value + brokenCount.value)
const total = computed(() => run.value?.counters?.total ?? 0)
const showHidden = computed(() => route.query.show === 'hidden')

const tests = ref<ResultItem[]>([])
const error = ref('')
const expanded = ref(false)
/** the read came back: an empty list is then an answer, not a wait */
const answered = ref(false)
const listEl = ref<HTMLElement | null>(null)
const retryEl = ref<HTMLButtonElement | null>(null)
const stateEl = ref<HTMLElement | null>(null)
let seq = 0

async function load(reread: boolean) {
  const mine = ++seq
  error.value = ''
  // this read has not come back: rows gone at a count of none are not its answer
  answered.value = false
  try {
    const env = await api<{ data?: ResultItem[] }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/results`,
      {
        params: {
          filter: 'latest==true;status=in=(failed,broken)',
          order: ['start:asc', 'seq:asc'],
          limit: CAP,
          ...(showHidden.value ? { show: 'hidden' } : {}),
        },
        // a count that moved: the list the browser holds is the old one
        ...(reread ? { cache: 'no-store' as const } : {}),
      },
    )
    if (mine !== seq) return
    tests.value = Array.isArray(env.data) ? env.data : []
    answered.value = true
  } catch (err) {
    if (mine !== seq) return
    error.value = failText('The failed tests could not be loaded', err)
  }
}

watch(
  [() => props.project, () => run.value?.id ?? '', failedCount, brokenCount, showHidden],
  ([project, id], before) => {
    const sameRun = before !== undefined && before[0] === project && before[1] === id
    if (!sameRun) {
      tests.value = []
      expanded.value = false
    }
    if (!id || count.value === 0) {
      seq++
      tests.value = []
      error.value = ''
      return
    }
    void load(sameRun)
  },
  { immediate: true },
)

/** the first line of a message that says something, colour codes removed */
function firstLine(message: string | undefined): string {
  return stripAnsi(message ?? '').split('\n').map((l) => l.trim()).find((l) => l !== '') ?? ''
}

const items = computed(() =>
  tests.value.map((r) => ({
    id: r.id,
    status: r.status,
    name: r.name || r.fullName || r.stableKey,
    line: firstLine(r.message),
  })),
)
const shown = computed(() => (expanded.value ? items.value : items.value.slice(0, props.rows)))
const hasMore = computed(() => !expanded.value && items.value.length > props.rows)
/** no row is listed and the read has neither answered nor failed */
const waiting = computed(() => count.value > 0 && !answered.value && !error.value && !items.value.length)
/** the rows to hold a place for: what the counters promise, while none is
 *  listed and the read has neither answered nor failed */
const heldRows = computed(() =>
  props.hold && !answered.value && !error.value && !items.value.length ? Math.min(count.value, props.rows) : 0,
)

/** the tree's own write: the rid, with the hash's tab and pick segments and
 *  the session flags kept; what belonged to another test stays behind */
function linkTo(rid: string) {
  const at = parseReportHash(route.hash, TAB_KEYS)
  return {
    path: route.path,
    query: { ...route.query, fs: undefined, tab: undefined },
    hash: selectionReportHash(rid, at.tab, at.pick),
  }
}

/** the control leaves with its press: focus moves to the first row it opened */
function showAll() {
  expanded.value = true
  void nextTick(() => listEl.value?.querySelectorAll<HTMLElement>('a')[props.rows]?.focus())
}

/** Retry leaves with its press too: focus moves to the new Retry when the read
 *  failed again, else to the first row it read, else to the line that says
 *  there is none. A reader who moved on during the read keeps their place */
async function retry() {
  await load(true)
  await nextTick()
  if (document.activeElement && document.activeElement !== document.body) return
  ;(error.value ? retryEl.value : (listEl.value?.querySelector<HTMLElement>('a') ?? stateEl.value))?.focus()
}
</script>

<template>
  <section
    v-if="count > 0"
    class="attn"
    data-testid="run-attention"
    :aria-busy="waiting ? 'true' : undefined"
  >
    <div class="attn-head">
      <component
        :is="`h${headingLevel}`"
        class="attn-title"
      >
        Needs attention
      </component>
      <span
        class="attn-count tor-nums"
        data-testid="run-attention-count"
      >{{ count.toLocaleString() }} of {{ pluralize(total, 'test') }}</span>
    </div>
    <ul
      v-if="shown.length"
      ref="listEl"
      class="attn-list"
    >
      <li
        v-for="item in shown"
        :key="item.id"
      >
        <RouterLink
          class="attn-row tor-ring-inset"
          data-testid="run-attention-row"
          :to="linkTo(item.id)"
        >
          <span
            class="attn-sicon"
            aria-hidden="true"
          >
            <PreactIsland
              :comp="TreeItemIcon"
              :island-props="{ status: item.status || 'unknown' }"
            />
          </span>
          <span class="attn-text">
            <span
              class="attn-name"
              :title="item.name"
            ><span class="attn-sr">{{ `${item.status} ` }}</span><span class="end-bidi">{{ item.name }}</span></span>
            <span
              v-if="item.line"
              class="attn-msg"
              :title="item.line"
              data-testid="run-attention-message"
            >{{ item.line }}</span>
          </span>
        </RouterLink>
      </li>
    </ul>
    <template v-else-if="heldRows">
      <p class="attn-sr">
        Loading the failed tests…
      </p>
      <ul
        class="attn-list"
        aria-hidden="true"
      >
        <li
          v-for="i in heldRows"
          :key="i"
        >
          <span class="attn-row attn-held">
            <span class="attn-sicon"><span class="attn-block dot tor-shimmer" /></span>
            <!-- a row's two lines: its name over its error's first -->
            <span class="attn-text attn-held-text">
              <span class="attn-block name tor-shimmer" />
              <span class="attn-block msg tor-shimmer" />
            </span>
          </span>
        </li>
      </ul>
      <span
        v-if="count > rows"
        class="attn-more attn-held-more"
        aria-hidden="true"
      ><span class="attn-block all tor-shimmer" /></span>
    </template>
    <p
      v-else-if="!error"
      ref="stateEl"
      class="attn-state tor-ring-inset"
      tabindex="-1"
    >
      {{ answered ? 'The failed tests are not listed: their results may have been removed by retention.' : 'Loading the failed tests…' }}
    </p>
    <template v-if="error">
      <p
        class="attn-state"
        role="alert"
      >
        {{ error }}
      </p>
      <button
        ref="retryEl"
        type="button"
        class="attn-more tor-hit"
        data-testid="run-attention-retry"
        @click="retry"
      >
        Retry
      </button>
    </template>
    <button
      v-if="hasMore"
      type="button"
      class="attn-more tor-hit"
      data-testid="run-attention-all"
      @click="showAll"
    >
      Show all ({{ count.toLocaleString() }})
    </button>
    <p
      v-if="expanded && count > CAP"
      class="attn-state"
      data-testid="run-attention-capped"
    >
      Only the first {{ CAP }} are listed here. The Failures filter lists all {{ count.toLocaleString() }}.
    </p>
  </section>
</template>

<style scoped>
/* the overview's card (RunOverviewView's .ov-card) */
.attn {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
}
.attn-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.attn-title {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.attn-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.attn-list {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0 0;
}
.attn-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: 2px var(--tor-space-1);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  text-decoration: none;
}
.attn-row:hover,
.attn-row:focus-visible {
  background: var(--color-row-bg-hover);
}
/* the status glyph in the 18px slot the list rows give it */
.attn-sicon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 18px;
  height: 18px;
}
/* the island is a block with a baseline of its own: without this the glyph
 * sits 1.7px above the row's middle (TreeNodeRow's rule) */
.attn-sicon :deep(.preact-island),
.attn-sicon :deep(svg) {
  display: inline-flex;
}
.attn-text {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
}
.attn-name,
.attn-msg {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.attn-msg {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
/* the held rows: the row's and "Show all"'s own boxes, a quiet block in each */
.attn-row.attn-held:hover {
  background: none;
}
.attn-held-more {
  cursor: default;
}
.attn-held-more:hover {
  text-decoration: none;
}
.attn-block {
  height: 10px;
  border-radius: var(--tor-radius-control);
}
.attn-block.dot {
  width: 16px;
  height: 16px;
  border-radius: 50%;
}
.attn-held-text {
  gap: var(--tor-space-2);
}
.attn-block.name {
  width: 60%;
}
.attn-block.msg {
  width: 40%;
  height: 8px;
}
.attn-block.all {
  width: 96px;
}
/* the status word, for the link's accessible name */
.attn-sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
.attn-state {
  margin: 0;
  padding: var(--tor-space-2) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* a 44px target where a tap lands, on every pointer (P10) */
.attn-more {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  border: none;
  background: none;
  padding: 0;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.attn-more:hover {
  text-decoration: underline;
}
/* the owner's end-truncation law, as the tree under the card wears it
 * (TreeNodeRow): a long test name clips the FRONT on a phone. The message
 * keeps its start: that is where an error says what it is */
@media (max-width: 640px) {
  .attn-name {
    direction: rtl;
    text-align: left;
  }
  .attn-name .end-bidi {
    unicode-bidi: plaintext;
  }
}
</style>
