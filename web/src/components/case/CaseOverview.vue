<script setup lang="ts">
/**
 * CaseOverview (fix-case-view-parity task 2): the case view's
 * empty-selection right pane — the run view's overview language
 * (RunOverviewView's card grid), never a blank pane. The owner's
 * verdict, verbatim: "Overview when nothing is selected" — same
 * style as the run view.
 *
 * Data-in mode (no fetch of its own): the shell already loaded the
 * case list's first window, so the cards summarize THAT window; when
 * the millions bar is still holding pages back, the header says so
 * ("over the first N of M cases") — the LastRunsStrip honesty
 * pattern. The donut is the SHARED StatusDonut (P0-2, the opus UX
 * review): the run overview's own ECharts ring, fed the case counts
 * — one donut everywhere, never a hand-rolled impostor.
 */
import { computed } from 'vue'
import type { CaseItem } from '@/api/types'
import { relTime } from '@/lib/format'
import { passRatePct } from '@/lib/format'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import StatusDonut from '@/components/report/StatusDonut.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'

const props = withDefaults(
  defineProps<{
    /** the loaded case window (the cards' data-in source) */
    cases: CaseItem[]
    /** the server's honest page total (the millions bar's M) */
    total: number
    /** the project's stale window (days) — the stale chip's label */
    staleDays: number
    /** A5 (the sonnet review): true when the shell's filters narrow
     *  the list — the ring's window says so honestly ("matching
     *  cases only"), never a silent percentage over a subset */
    filtered?: boolean
    /** the list has not answered yet: the cards keep their place and say
     *  nothing (openspec fix-loading-states, R1) */
    pending?: boolean
  }>(),
  { filtered: false, pending: false },
)

const emit = defineEmits<{ (e: 'select', id: string): void }>()

/** per-status counts over the loaded window */
const counts = computed(() => {
  const c = { failed: 0, broken: 0, passed: 0, skipped: 0, unknown: 0 }
  for (const k of props.cases) c[k.currentStatus ?? 'unknown'] = (c[k.currentStatus ?? 'unknown'] ?? 0) + 1
  return c
})

const passRate = computed(() =>
  props.cases.length
    ? passRatePct({ passed: counts.value.passed, total: props.cases.length })
    : null,
)

const flakyCount = computed(() => props.cases.filter((c) => c.flaky).length)
const mutedCount = computed(() => props.cases.filter((c) => c.muted).length)
const staleCount = computed(() => props.cases.filter((c) => c.stale).length)

/** the failing cases (current_status failed/broken), NEWEST FIRST —
 *  the sort is the overview's OWN (A4): the copy promises newest
 *  failures, and a user order on the list (?order=name:asc) must
 *  never turn that sentence into a lie; the overview's navigation
 *  surface keeps its own honest ordering.
 *  SCALE CAP (openspec add-web-scale): the fetch-all walk can leave
 *  1,000+ failing cases loaded — the overview mounts the newest 50
 *  (a navigation surface, not the registry; the full set is one click
 *  down in the list, where the virtual window owns the scale) */
const ATTENTION_CAP = 50
const failingAll = computed(() =>
  props.cases
    .filter((c) => c.currentStatus === 'failed' || c.currentStatus === 'broken')
    .sort((a, b) => (b.lastSeen ?? 0) - (a.lastSeen ?? 0)),
)
const failing = computed(() => failingAll.value.slice(0, ATTENTION_CAP))

const freshest = computed(() => {
  let t = 0
  for (const c of props.cases) if ((c.lastSeen ?? 0) > t) t = c.lastSeen ?? 0
  return t
})

/** THE PANE HEAD's meta (add-ui-page-anatomy task 3.A2, D2): the
 *  right pane's h2 is a TorPaneHeader level 2 titled "Overview", never
 *  repeating the left pane's "Test cases" or its count; what stays
 *  is the window's OWN honesty: the FILTERED qualifier (A5) and the
 *  "over the first N of M" line (the LastRunsStrip pattern), then the
 *  freshest seen time */
const headMeta = computed<MetaLineItem[]>(() => props.pending
  ? []
  : [
      props.filtered ? 'matching cases only' : false,
      props.total > props.cases.length
        ? `over the first ${props.cases.length.toLocaleString()} of ${props.total.toLocaleString()}`
        : false,
      freshest.value ? `freshest ${relTime(freshest.value)}` : false,
    ])

/** the donut's accessible sentence — the FILTERED qualifier rides it
 *  when the window is a subset (A5), and it names every count the ring
 *  paints: the unknown clause rides it when the window carries cases of
 *  unknown status (fix-donut-tie-order, the spec's ADDED requirement; a
 *  window without them keeps the landed four-count sentence) */
const donutAria = computed(() => {
  const n = props.cases.length
  const window = props.filtered ? ' of the loaded matching cases' : ' of the loaded cases'
  return n
    ? `${passRate.value ?? 0}%${window} currently passing: ${counts.value.passed} passed, ${counts.value.failed} failed, ${counts.value.broken} broken, ${counts.value.skipped} skipped${counts.value.unknown ? `, ${counts.value.unknown} unknown` : ''}`
    : 'no cases loaded'
})

function open(id: string) {
  emit('select', id)
}
</script>

<template>
  <section
    class="overview"
    data-testid="case-overview-pane"
  >
    <TorPaneHeader
      :level="2"
      title="Overview"
      :meta="headMeta"
      class="ov-head"
    />

    <div class="ov-grid">
      <!-- LEFT: case totals — the run overview's summary card anatomy
           (the shared donut + center figure + the chips row that
           doubles as its legend) -->
      <div class="ov-card ov-summary">
        <!-- h3 under the pane's h2 "Overview" (the fix round's P2-13,
             lane finding 10: the card headings sit one level down) -->
        <h3>Case health</h3>
        <TorSkeleton
          v-if="pending"
          class="ov-wait"
          shape="lines"
          :rows="6"
        />
        <StatusDonut
          v-else
          :passed="counts.passed"
          :failed="counts.failed"
          :broken="counts.broken"
          :skipped="counts.skipped"
          :unknown="counts.unknown"
          :size="144"
          label="passing"
          :summary="donutAria"
        />
        <TorCounterBar
          v-if="cases.length"
          class="ov-totals"
          :counts="{ ...counts, flaky: flakyCount, total: cases.length }"
        />
        <div
          v-if="mutedCount || staleCount"
          class="ov-chips"
        >
          <span
            v-if="mutedCount"
            class="ov-chip"
            title="Cases with an active mute suppressing their failures"
          ><TorIcon
            name="bell-off"
            :size="12"
          /> muted <b class="tor-nums">{{ mutedCount.toLocaleString() }}</b></span>
          <span
            v-if="staleCount"
            class="ov-chip"
            :title="`Cases not seen in a run within the project's stale window (${staleDays} days)`"
          ><TorIcon
            name="clock"
            :size="12"
          /> stale <b class="tor-nums">{{ staleCount.toLocaleString() }}</b></span>
        </div>
        <p
          v-if="!pending && !cases.length"
          class="state"
        >
          No cases in this window yet.
        </p>
      </div>

      <!-- RIGHT: needs attention — the failing cases, each row one
           click from the split's detail (the overview is a navigation
           surface, like the run overview's trend) -->
      <div class="ov-card ov-attention">
        <h3>Needs attention</h3>
        <TorSkeleton
          v-if="pending"
          shape="lines"
          :rows="6"
        />
        <p
          v-else-if="total > cases.length"
          class="ov-dim tor-nums"
        >
          The first {{ cases.length.toLocaleString() }} cases, newest failures first.
        </p>
        <!-- THE SCALE CAP's honest note (add-web-scale): the fetch-all
             walk can load 1,000+ failing cases — the overview is a
             navigation surface, the list below owns the full set -->
        <p
          v-else-if="failingAll.length > failing.length"
          class="ov-dim tor-nums"
        >
          Newest {{ failing.length }} of {{ failingAll.length.toLocaleString() }} failing cases.
          The list covers them all.
        </p>
        <ul
          v-if="failing.length"
          class="attn-list"
        >
          <li
            v-for="c in failing"
            :key="c.id"
          >
            <button
              type="button"
              class="attn-row tor-ring-inset"
              :data-testid="`overview-case-${c.id}`"
              :title="`Open ${c.name || c.fullName || c.stableKey} (currently ${c.currentStatus})`"
              @click="open(c.id)"
            >
              <span class="attn-sicon">
                <PreactIsland
                  :comp="TreeItemIcon"
                  :island-props="{ status: c.currentStatus || 'unknown' }"
                />
              </span>
              <span class="attn-name">{{ c.name || c.fullName || c.stableKey }}</span>
              <span class="attn-meta tor-nums">{{ c.runs }} run{{ c.runs === 1 ? '' : 's' }} · {{ relTime(c.lastSeen) }}</span>
            </button>
          </li>
        </ul>
        <p
          v-else-if="!pending"
          class="state"
        >
          {{ cases.length ? 'Every case in this window passed its latest run.' : 'Nothing to show yet.' }}
        </p>
      </div>
    </div>
  </section>
</template>

<style scoped>
/* RunOverviewView's overview language, worn by the case domain (the
 * parity law: same card grid, same head, same chip anatomy — the
 * spec's "summary cards/layout language") */
.overview {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
/* the pane head is TorPaneHeader's (level 2: md/600, never larger than
 * the left pane's h1; its meta line is the window's own facts, the
 * count line's tor-nums through the primitive) */
.ov-grid {
  display: grid;
  grid-template-columns: 1fr 1.4fr;
  gap: var(--tor-space-4);
  align-items: stretch;
}
.ov-card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-5);
  /* found live at 390 in the overview sheet (fix round 2, item 1):
   * the Needs-attention rows carry long unwrappable case names, and
   * a button's intrinsic min-content rides the ul→li chain into the
   * shared 1fr track — BOTH cards blew out past the viewport (track
   * grew to the widest card's min-content, 412px at 390). The grid
   * item's auto-min suppression is the canonical fix (the row's own
   * .attn-name already ellipsizes once the track tells the truth) */
  min-width: 0;
}
.ov-card h3 {
  margin: 0 0 var(--tor-space-3);
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.ov-summary {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.ov-summary h3 {
  align-self: flex-start;
}
/* the summary card centres its ring; the held lines take its width */
.ov-wait {
  align-self: stretch;
}
.state {
  margin: 0;
  padding: var(--tor-space-2) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.ov-dim {
  margin: 0 0 var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.ov-totals {
  margin-top: var(--tor-space-3);
  max-width: 100%;
}

/** the triage chips — RunOverviewView's ov-chip anatomy (flaky rides
 * the TorCounterBar's own amber mark, so it is not doubled here) */
.ov-chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 6px;
  margin-top: var(--tor-space-2);
}
.ov-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.ov-chip b {
  color: var(--color-text-primary);
}

/* needs attention: rows in the left list's own anatomy (the tree's
 * status glyph — shape-coded, never color alone — the icon the list
 * rows wear) */
.attn-list {
  list-style: none;
  margin: 0;
  padding: 4px 0;
}
.attn-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  min-height: 36px;
  padding: 0 4px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  text-align: left;
  cursor: pointer;
}
.attn-row:hover,
.attn-row:focus-visible {
  background: var(--color-row-bg-hover);
}
/* the row under a finger (openspec fix-touch-floors-rest, lot 5): the row
 * is itself the control (one button, one row), so it stands 44 by its own
 * box, as the registry's rows do, never by a band over its neighbours */
@media (pointer: coarse) {
  .attn-row {
    min-height: 44px;
  }
}
/* the status glyph sits in the same 18px slot the list rows give it */
.attn-sicon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 18px;
  height: 18px;
}
.attn-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.attn-meta {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}

/* the tier line (lib/viewport.ts): the cards stack under the split
 * width — same literal the run overview wears */
@media (max-width: 1023px) {
  .ov-grid {
    grid-template-columns: 1fr;
  }
  /* P1-8 (the opus UX review): the narrow tier's OVERVIEW SHEET —
   * the wide pane's rightbody provides the overview's air; in the
   * sheet the component owns its own gutter, wearing the SAME tokens
   * as the run's sheet payload (ReportDetailBody's .rp-overview —
   * what the run's overview sheet actually wears at 390; fix round
   * 2, item 1: the old space-2 gutters left the cards no right
   * margin at phone width) */
  .overview {
    padding: var(--tor-space-4) var(--tor-space-5) var(--tor-space-6);
  }
}
</style>
