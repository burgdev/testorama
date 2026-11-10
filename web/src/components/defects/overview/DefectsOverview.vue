<script setup lang="ts">
/**
 * DefectsOverview (openspec add-defect-view-refactoring R2/D1): what
 * the right pane shows when NO defect is selected — the owner's
 * ruling, verbatim: "showing an overview, similar to a test run, when
 * nothing is selected, and not the full table. Maybe latest defects,
 * plot how often, and so on". Anatomy borrows the run report's
 * overview-when-unselected (TestRunReportView's right pane), content
 * is defect truth:
 *
 *   - a clickable stat strip (Open / Closed / Suggested / Mutes /
 *     oldest open) — since U1 every number selects the STATUS CHIP
 *     that counts it and opens the full-width table (one source: the
 *     same totals the chips' badges read), no vanity metrics, no dead
 *     figures
 *   - "Occurrences per run": the aggregate how-often-they-fire strip
 *     (one batched timeline feed), bars link to their runs
 *   - "Latest open defects" (or recently closed, following the chip
 *     set): two-line rows, sparkline at the right edge
 *
 * A leaf by design: routing goes through emits, data arrives as props,
 * derivation lives in defectOverview.ts (jsdom-testable).
 */
import { computed } from 'vue'
import EmptyState from '@/components/EmptyState.vue'
import DefectBars, { type BarPoint } from '@/components/defects/overview/DefectBars.vue'
import {
  TIMELINE_IDS_CAP,
  isClosedDefect,
  latestDefects,
  oldestOpenDefect,
  runFrequency,
  sparkBars,
  type DefectTimelines,
} from '@/components/defects/overview/defectOverview'
import { relTime } from '@/lib/format'
import type { SignatureDefect } from '@/components/defects/signature'
import { stateLabel } from '@/components/defects/workflow'

const props = defineProps<{
  /** the current lifecycle's loaded rows (the latest list follows the switch) */
  rows: SignatureDefect[]
  /** the open set regardless of switch (the oldest-open headline) */
  openRows: SignatureDefect[]
  lifecycle: 'open' | 'closed'
  openTotal: number
  closedTotal: number
  queueTotal: number
  mutesTotal: number
  timelines: DefectTimelines
}>()

const emit = defineEmits<{
  open: [id: string]
  /** U1: a stat's click selects its status chip (the shell also shows
   *  the full-width table — the number opens the list it counts) */
  filter: [chip: 'open' | 'closed' | 'queue' | 'muted']
  table: []
  run: [testrunId: string]
}>()

const latest = computed(() => latestDefects(props.rows, 8, props.lifecycle))
const oldest = computed(() => oldestOpenDefect(props.openRows))
const freq = computed(() =>
  runFrequency(
    props.timelines,
    props.rows.map((d) => d.id),
  ),
)

const plotPoints = computed<BarPoint[]>(() =>
  freq.value.map((r) => ({
    v: r.occurrences,
    label: `${r.runTitle || r.testrunId}: ${r.occurrences}×`,
  })),
)

function rowBars(d: SignatureDefect): number[] {
  return sparkBars(props.timelines[d.id])
}

function lastSeen(d: SignatureDefect): string {
  return d.lastOccurrenceAt ? `last seen ${relTime(d.lastOccurrenceAt)}` : `updated ${relTime(d.updatedAt)}`
}

/** the honest page note: this pane RENDERS `latest` (≤8 rows) — the
 *  count on screen, never the fetched page's length — against the
 *  server's total */
const cappedNote = computed(() => {
  const total = props.lifecycle === 'open' ? props.openTotal : props.closedTotal
  const shown = latest.value.length
  return total > shown ? `showing the ${shown} most recent of ${total} ${props.lifecycle} defects` : ''
})

/** the plot caption's counted set: the shell feeds the timeline
 *  endpoint only the FIRST TIMELINE_IDS_CAP ids in the current sort —
 *  when the loaded page exceeds the cap the caption says the capped
 *  set, never rows.length (60 closed rows would claim 60 while the
 *  feed carries 50). The tail also states the evidence exclusion:
 *  runs where nothing fired (all green) never appear. */
const plotCaption = computed(() => {
  const set =
    props.rows.length > TIMELINE_IDS_CAP
      ? `the first ${TIMELINE_IDS_CAP} defects in the current sort (${props.rows.length} loaded, the feed caps at ${TIMELINE_IDS_CAP})`
      : `${props.rows.length} ${props.lifecycle} defect${props.rows.length === 1 ? '' : 's'}`
  return `across ${set}, the ${freq.value.length} most recent runs that fired (runs where nothing fired never appear). Open a bar to see its run.`
})

/** no defects anywhere: the teaching empty state (the one watermark) */
const virgin = computed(
  () => props.openTotal === 0 && props.closedTotal === 0 && props.queueTotal === 0,
)
</script>

<template>
  <div
    class="ov"
    data-testid="defects-overview"
  >
    <h2 class="ov-title">
      Overview
    </h2>
    <p class="ov-sub">
      Every number opens the list it counts.
    </p>

    <div
      class="ov-stats"
      role="group"
      aria-label="Defect counts"
    >
      <button
        type="button"
        class="ov-stat"
        data-testid="ov-open"
        @click="emit('filter', 'open'); emit('table')"
      >
        <span class="ov-k">Open</span>
        <span class="ov-v tor-nums">{{ openTotal }}</span>
      </button>
      <button
        type="button"
        class="ov-stat"
        data-testid="ov-closed"
        @click="emit('filter', 'closed'); emit('table')"
      >
        <span class="ov-k">Closed</span>
        <span class="ov-v tor-nums">{{ closedTotal }}</span>
      </button>
      <button
        type="button"
        class="ov-stat"
        data-testid="ov-queue"
        @click="emit('filter', 'queue'); emit('table')"
      >
        <span class="ov-k">Suggested</span>
        <span class="ov-v tor-nums">{{ queueTotal }}</span>
      </button>
      <button
        type="button"
        class="ov-stat"
        data-testid="ov-mutes"
        @click="emit('filter', 'muted'); emit('table')"
      >
        <span class="ov-k">Mutes</span>
        <span class="ov-v tor-nums">{{ mutesTotal }}</span>
      </button>
      <button
        type="button"
        class="ov-stat"
        data-testid="ov-oldest"
        :disabled="!oldest"
        :title="oldest ? `Open ${oldest.title}, open since ${relTime(oldest.createdAt)}` : 'No open defects'"
        @click="oldest && emit('open', oldest.id)"
      >
        <span class="ov-k">Oldest open</span>
        <span class="ov-v tor-nums">{{ oldest ? relTime(oldest.createdAt).replace(' ago', '') : '-' }}</span>
      </button>
    </div>

    <EmptyState
      v-if="virgin"
      title="No defects yet"
      hint="Confirm a failure-signature suggestion and it becomes a defect here."
    />
    <template v-else>
      <section
        v-if="freq.length"
        class="ov-plot"
        aria-label="Occurrences per run"
      >
        <h3 class="ov-h">
          Occurrences per run
        </h3>
        <DefectBars
          interactive
          :points="plotPoints"
          :height="56"
          :aria="`Total defect occurrences in each of the ${freq.length} most recent runs that fired`"
          @pick="(i) => freq[i] && emit('run', freq[i]!.testrunId)"
        />
        <p
          class="ov-cap"
          data-testid="ov-plot-cap"
        >
          {{ plotCaption }}
        </p>
      </section>

      <section
        class="ov-latest"
        aria-label="Latest defects"
      >
        <div class="ov-sechead">
          <h3 class="ov-h">
            {{ lifecycle === 'open' ? 'Latest open defects' : 'Recently closed defects' }}
          </h3>
          <button
            type="button"
            class="ov-table"
            data-testid="ov-show-table"
            @click="emit('table')"
          >
            Show the table
          </button>
        </div>

        <p
          v-if="!rows.length"
          class="ov-note"
          data-testid="ov-latest-empty"
        >
          {{
            lifecycle === 'open'
              ? 'No open defects: confirm a suggestion and it lands here.'
              : 'No closed defects yet: fixed, verified, or invalid defects collect here.'
          }}
        </p>
        <ul
          v-else
          class="ov-rows"
        >
          <li
            v-for="d in latest"
            :key="d.id"
            class="ov-item"
          >
            <button
              type="button"
              class="ov-row"
              :title="d.title"
              :data-testid="`ov-defect-${d.id}`"
              @click="emit('open', d.id)"
            >
              <span class="l1">
                <span
                  class="state-chip"
                  :class="{ closed: isClosedDefect(d) }"
                  :data-state="d.state"
                >{{ stateLabel(d.state) }}</span>
                <span class="dname">{{ d.title }}</span>
              </span>
              <span class="l2 tor-nums">
                {{ d.occurrences }}×<template v-if="d.caseCount != null">
                  · {{ d.caseCount }} case{{ d.caseCount === 1 ? '' : 's' }}
                </template>
                · {{ lastSeen(d) }}<template v-if="d.matchSource === 'override'">
                  · <span class="ovr">pattern override</span>
                </template>
              </span>
            </button>
            <span
              v-if="rowBars(d).length"
              class="ov-spark"
            >
              <DefectBars
                :points="rowBars(d).map((v) => ({ v }))"
                :aria="`${d.title}: occurrences across the last ${rowBars(d).length} runs`"
              />
            </span>
          </li>
        </ul>
        <p
          v-if="cappedNote"
          class="ov-cap tor-nums"
          data-testid="ov-page-note"
        >
          {{ cappedNote }}.
        </p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.ov {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  max-width: 72ch;
  padding: var(--tor-space-4) var(--tor-space-5) var(--tor-space-6);
}
.ov-title {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
  letter-spacing: -0.01em;
  color: var(--color-text-primary);
}
.ov-sub {
  margin: calc(-1 * var(--tor-space-2)) 0 0; /* tighten under the title */
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* the stat strip: label-over-value link chips, one quiet row — facts,
 * not KPI tiles; the whole chip is the click target */
.ov-stats {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.ov-stat {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  min-width: 88px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.ov-stat:hover:not(:disabled) {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.ov-stat:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ov-stat:disabled {
  opacity: 0.55;
  cursor: default;
}
.ov-k {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.ov-v {
  color: var(--color-text-primary);
  font-size: var(--tor-text-md);
  font-weight: 600;
}

.ov-plot {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.ov-h {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.ov-cap {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

.ov-sechead {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--tor-space-3);
}
.ov-table {
  border: 0;
  background: none;
  padding: 0;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ov-table:hover {
  text-decoration: underline;
}

/* latest rows: the registry's two-line anatomy, single-line clamp */
.ov-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.ov-item {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
.ov-item:last-child {
  border-bottom: 0;
}
.ov-row {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: var(--tor-space-2) 0;
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.ov-row:hover .dname {
  color: var(--color-link-text);
}
.ov-row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.l1 {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  align-self: stretch;
}
.dname {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.l2 {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.ovr {
  color: var(--color-intent-primary-text);
}
.state-chip {
  flex: none;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-min);
  border: 1px solid var(--color-border-default);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.state-chip.closed {
  color: var(--color-text-muted);
  border-color: var(--color-border-subtle);
}
.ov-spark {
  flex: none;
  display: inline-flex;
}
.ov-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
