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
 *   - ONE clickable facts line (m3: the banned identical-card grid
 *     went away) — Open / Closed / Suggested / Mutes / oldest open:
 *     since U1 every number selects the STATUS CHIP that counts it
 *     and opens the full-width table (one source: the same totals the
 *     chips' badges read), no vanity metrics, no dead figures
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

/** the plot caption (m1, the sweep): ONE short sentence. The old
 *  2-line run-on restated the feed cap, the exclusion rule and a
 *  teaching tail; the counted set survives (the honest cap note) and
 *  "runs that fired" carries the exclusion rule in three words. */
const plotCaption = computed(() => {
  const set =
    props.rows.length > TIMELINE_IDS_CAP
      ? `the first ${TIMELINE_IDS_CAP} defects in the current sort`
      : `${props.rows.length} ${props.lifecycle} defect${props.rows.length === 1 ? '' : 's'}`
  return `Occurrences in the ${freq.value.length} most recent runs that fired, across ${set}.`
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
      class="ov-facts"
      role="group"
      aria-label="Defect counts"
    >
      <button
        type="button"
        class="fact"
        data-testid="ov-open"
        @click="emit('filter', 'open'); emit('table')"
      >
        <span class="fk">Open</span> <span class="fv tor-nums">{{ openTotal }}</span>
      </button>
      <!-- THE SEPARATOR LAW (fix-mobile-defects-comments, the owner's
           report: the stats line ended in a dangling "·"): every
           separator rides INSIDE its fact's wrapper, so when the line
           wraps the dot travels WITH the fact it introduces — a line
           can never end on an orphan separator -->
      <span class="factwrap">
        <span
          class="fsep"
          aria-hidden="true"
        >·</span>
        <button
          type="button"
          class="fact"
          data-testid="ov-closed"
          @click="emit('filter', 'closed'); emit('table')"
        >
          <span class="fk">Closed</span> <span class="fv tor-nums">{{ closedTotal }}</span>
        </button>
      </span>
      <span class="factwrap">
        <span
          class="fsep"
          aria-hidden="true"
        >·</span>
        <button
          type="button"
          class="fact"
          data-testid="ov-queue"
          @click="emit('filter', 'queue'); emit('table')"
        >
          <span class="fk">Suggested</span> <span class="fv tor-nums">{{ queueTotal }}</span>
        </button>
      </span>
      <span class="factwrap">
        <span
          class="fsep"
          aria-hidden="true"
        >·</span>
        <button
          type="button"
          class="fact"
          data-testid="ov-mutes"
          @click="emit('filter', 'muted'); emit('table')"
        >
          <span class="fk">Mutes</span> <span class="fv tor-nums">{{ mutesTotal }}</span>
        </button>
      </span>
      <span class="factwrap">
        <span
          class="fsep"
          aria-hidden="true"
        >·</span>
        <button
          type="button"
          class="fact"
          data-testid="ov-oldest"
          :disabled="!oldest"
          :title="oldest ? `Open ${oldest.title}, open since ${relTime(oldest.createdAt)}` : 'No open defects'"
          @click="oldest && emit('open', oldest.id)"
        >
          <span class="fk">Oldest open</span> <span class="fv tor-nums">{{ oldest ? relTime(oldest.createdAt).replace(' ago', '') : '-' }}</span>
        </button>
      </span>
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
          :max-bar-width="24"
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
              <span class="l2">
                <span class="l2-meta tor-nums">
                  {{ d.occurrences }}×<template v-if="d.caseCount != null">
                    · {{ d.caseCount }} case{{ d.caseCount === 1 ? '' : 's' }}
                  </template>
                  · {{ lastSeen(d) }}<template v-if="d.matchSource === 'override'">
                    · <span class="ovr">pattern override</span>
                  </template>
                </span>
                <!-- m2 (the sweep): the sparkline sits IN the row's own
                     grid, right-aligned next to the meta — it used to
                     float at the pane's far edge, ~160px from the
                     text, reading as a lone orphan glyph -->
                <span
                  v-if="rowBars(d).length"
                  class="ov-spark"
                >
                  <DefectBars
                    :points="rowBars(d).map((v) => ({ v }))"
                    :aria="`${d.title}: occurrences across the last ${rowBars(d).length} runs`"
                  />
                </span>
              </span>
            </button>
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

/* the facts line (m3, the sweep): ONE inline line, the header's
 * grammar — five identical stat cards are the banned card-grid
 * pattern. Each fact stays its own click target (whole facts wrap,
 * words never), values tabular 600, separators quiet dots.
 * THE SEPARATOR LAW (fix-mobile-defects-comments): each separator
 * rides inside its fact's wrapper — the wrap unit is dot+fact, so a
 * wrapped line starts with its dot and never ends on an orphan */
.ov-facts {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  row-gap: 4px;
  column-gap: 2px;
}
.factwrap {
  display: inline-flex;
  align-items: baseline;
  column-gap: 2px;
  max-width: 100%;
}
.fact {
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  white-space: nowrap;
  cursor: pointer;
}
.fact:hover:not(:disabled) .fk {
  color: var(--color-link-text);
}
.fact:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.fact:disabled {
  cursor: default;
}
.fact:disabled .fk,
.fact:disabled .fv {
  color: var(--color-text-muted);
  opacity: 0.7;
}
.fk {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.fv {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.fsep {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  padding: 0 2px;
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

/* latest rows: the registry's two-line anatomy, single-line clamp.
 * m2: the meta + sparkline form ONE right-aligned cluster on line 2
 * (the registry row's grammar: the count cluster sits at the row's
 * right edge, the sparkline glued to the meta it belongs to) */
.ov-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.ov-item {
  border-bottom: 1px solid var(--color-border-subtle);
}
.ov-item:last-child {
  border-bottom: 0;
}
.ov-row {
  /* m2: the item is no longer a flex pair (the spark moved inside
   * the row), so the button owns the full width itself — the click
   * target and the ellipsis stay honest */
  width: 100%;
  box-sizing: border-box;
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
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--tor-space-2);
  min-width: 0;
}
.l2-meta {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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
