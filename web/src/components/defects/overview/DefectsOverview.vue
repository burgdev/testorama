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
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorSection from '@/components/ui/TorSection.vue'
import DefectBars from '@/components/defects/overview/DefectBars.vue'
import type { BarPoint } from '@/components/defects/overview/defectBarsGeometry'
import DefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'
import {
  latestDefects,
  oldestOpenDefect,
  runFrequency,
  sparkBars,
  type DefectTimelines,
} from '@/components/defects/overview/defectOverview'
import { relTime } from '@/lib/format'
import { useViewport } from '@/lib/viewport'
import type { SignatureDefect } from '@/components/defects/signature'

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
  /** the ids the read behind `timelines` asked for: the defects the bars
   *  were read for (openspec fix-false-claims-rest, R2) */
  timelineIds?: string[]
  /** the server refuses the list's filter (openspec
   *  simplify-defects-list, R4/R5): the four counts are whole-set reads
   *  and stay; what needs the filtered rows (the oldest open fact, the
   *  plot, the latest list) leaves, never a 0 or a "none" nobody read */
  refused?: boolean
  /** the bar holds a term, or these rows were read under one (openspec
   *  fix-reader-visible-defects, R7 to R9): the counts are whole-set reads
   *  and stay, and the rows claim no more than that they match */
  narrowed?: boolean
  /** the shown rows were read under a term: the plot then counts "matching"
   *  ones. `narrowed` stands from the moment the bar holds a term */
  matching?: boolean
}>()

const emit = defineEmits<{
  open: [id: string]
  /** U1: a stat's click selects its status chip (the shell also shows
   *  the full-width table — the number opens the list it counts) */
  filter: [chip: 'open' | 'closed' | 'queue' | 'muted']
  table: []
  run: [testrunId: string]
}>()
/** the viewport tier: the "Show the table" verb is the wide tiers' */
const { wide } = useViewport()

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
  // under a term the rows are the matches: no page of the whole, hit or miss
  if (props.narrowed) return ''
  const total = props.lifecycle === 'open' ? props.openTotal : props.closedTotal
  const shown = latest.value.length
  return total > shown ? `showing the ${shown} most recent of ${total} ${props.lifecycle} defects` : ''
})

/** the set the plot counted, in words (openspec fix-false-claims-rest, R2
 *  to R4): the rows the bars were read for, beside all the rows where that
 *  is only some of them; "matching" when the rows were read under a term. The
 *  caption and the bars' label both end in it */
const plotSet = computed(() => {
  const read = new Set(props.timelineIds ?? [])
  const all = props.rows.length
  const counted = props.rows.filter((d) => read.has(d.id)).length
  const some = counted < all ? `${counted} of ` : ''
  const matching = props.matching ? 'matching ' : ''
  return `${some}${all} ${matching}${props.lifecycle} defect${all === 1 ? '' : 's'}`
})

/** the plot caption (m1, the sweep): ONE short sentence. The old
 *  2-line run-on restated the feed cap, the exclusion rule and a
 *  teaching tail; the counted set survives and "runs that fired"
 *  carries the exclusion rule in three words. */
const plotCaption = computed(
  () => `Occurrences in the ${freq.value.length} most recent runs that fired, across ${plotSet.value}.`,
)
const plotAria = computed(
  () => `Occurrences in each of the ${freq.value.length} most recent runs that fired, across ${plotSet.value}`,
)

/** no defects anywhere: the pane shows its head and its facts line
 *  ONLY (the one empty state of the page is the registry's, beside
 *  this pane: a second "No defects yet" with its watermark under the
 *  lane's own read as two empty pages at the narrow tier, the UI
 *  review's P1-3); the sections need rows, so they wait */
const virgin = computed(
  () => props.openTotal === 0 && props.closedTotal === 0 && props.queueTotal === 0,
)

/** what the latest list says when it holds no row */
const emptyNote = computed(() => {
  if (props.narrowed) return `No ${props.lifecycle} defect matches.`
  return props.lifecycle === 'open'
    ? 'No open defects: confirm a suggestion and it lands here.'
    : 'No closed defects yet: fixed, verified, or invalid defects collect here.'
})
</script>

<template>
  <div
    class="ov"
    data-testid="defects-overview"
  >
    <!-- THE RIGHT PANE'S TITLE (add-ui-page-anatomy task 2.B): a
         TorPaneHeader level 2, an h2 at the pane rule (md/600, never
         larger than the page's h1 "Defects", never repeating its title
         or count: the Workspace right-pane law); the hand .ov-title at
         lg is gone (L27's .ov-title finding) -->
    <TorPaneHeader
      title="Overview"
      :level="2"
      inset="edge"
    />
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
        class="fact tor-hit"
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
          class="fact tor-hit"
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
          class="fact tor-hit"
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
          class="fact tor-hit"
          data-testid="ov-mutes"
          @click="emit('filter', 'muted'); emit('table')"
        >
          <span class="fk">Mutes</span> <span class="fv tor-nums">{{ mutesTotal }}</span>
        </button>
      </span>
      <!-- under a term it would name the oldest match (R9) -->
      <span
        v-if="!refused && !narrowed"
        class="factwrap"
      >
        <span
          class="fsep"
          aria-hidden="true"
        >·</span>
        <button
          type="button"
          class="fact tor-hit"
          data-testid="ov-oldest"
          :disabled="!oldest"
          :title="oldest ? `Open ${oldest.title}, open since ${relTime(oldest.createdAt)}` : 'No open defects'"
          @click="oldest && emit('open', oldest.id)"
        >
          <span class="fk">Oldest open</span> <span class="fv tor-nums">{{ oldest ? relTime(oldest.createdAt).replace(' ago', '') : '-' }}</span>
        </button>
      </span>
    </div>

    <!-- the sections on TorSection (D7: one heading case, sm/600,
         sentence case; the strip's verb is the aside action); both wait
         for rows: a virgin registry shows the head and the facts line
         only, no empty state of this pane's own (the UI review's P1-3) -->
    <template v-if="!virgin && !refused">
      <TorSection
        v-if="freq.length"
        class="ov-plot"
        title="Occurrences per run"
      >
        <DefectBars
          interactive
          :points="plotPoints"
          :height="56"
          :max-bar-width="24"
          :aria="plotAria"
          @pick="(i) => freq[i] && emit('run', freq[i]!.testrunId)"
        />
        <p
          class="ov-cap"
          data-testid="ov-plot-cap"
        >
          {{ plotCaption }}
        </p>
      </TorSection>

      <TorSection
        class="ov-latest"
        :title="lifecycle === 'open' ? 'Latest open defects' : 'Recently closed defects'"
      >
        <template #aside>
          <!-- D19 (openspec unify-defects-runs-anatomy): the table is
               offered from 1024 up only; below it the registry's body is
               the two-line list and the verb hides -->
          <button
            v-if="wide"
            type="button"
            class="ov-table tor-hit"
            data-testid="ov-show-table"
            @click="emit('table')"
          >
            Show the table
          </button>
        </template>

        <p
          v-if="!rows.length"
          class="ov-note"
          data-testid="ov-latest-empty"
        >
          {{ emptyNote }}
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
              class="ov-row tor-ring-inset"
              :title="d.title"
              :data-testid="`ov-defect-${d.id}`"
              @click="emit('open', d.id)"
            >
              <span class="l1">
                <!-- §2a.6: the row-mark grammar (glyph + tinted word) —
                     the retired fourth badge grammar (a neutral outlined
                     word) is gone; one system -->
                <DefectStatusGlyph :status="d.state" />
                <span class="dname">{{ d.title }}</span>
              </span>
              <span class="l2">
                <span class="l2-meta tor-nums">
                  {{ d.occurrences }}×<template v-if="d.caseCount != null">
                    · {{ d.caseCount }} case{{ d.caseCount === 1 ? '' : 's' }}
                  </template>
                  · {{ lastSeen(d) }}<template v-if="d.matchSource === 'override'">
                    · <span class="ovr">pattern override</span>
                  </template><template v-else-if="d.matchSource === 'fallback'">
                    · <span class="ovr fb">fallback match</span>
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
      </TorSection>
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
/* THE HEAD AND THE SECTIONS ARE THE PRIMITIVES' (TorPaneHeader level
   2, TorSection): the host paints no title rule of its own (L27) */
/* the head sits at the pane's content edge through the primitive's own
   `inset="edge"` (the primitive's 12px is the list pane's, there to meet
   the rows' inset; inside this pane's 20px inset it pushed the h2 12px
   PAST the body's left edge, the UI review's P2-1): the h2's first glyph
   and the facts line share one x. The prop since the anatomy's closeout
   (task 5); until then the head hung into the pane's gutter by a negative
   margin */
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
  align-items: center;
  row-gap: 4px;
  column-gap: 2px;
}
/* M3: wrapped fact lines sit far enough apart that two 44px bands over
 * 32px buttons never overlap */
@media (pointer: coarse) {
  .ov-facts {
    row-gap: var(--tor-space-3);
  }
}
.factwrap {
  display: inline-flex;
  align-items: center;
  column-gap: 2px;
  max-width: 100%;
}
.fact {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 0;
  background: none;
  /* M3 (unify-defects-runs-anatomy): the control height, the label
   * centred in it (.tor-hit lifts the coarse-pointer hit) */
  min-height: var(--tor-control-h);
  padding: 0 2px;
  font: inherit;
  white-space: nowrap;
  cursor: pointer;
}
.fact:hover:not(:disabled) .fk {
  color: var(--color-link-text);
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
.ov-cap {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

.ov-table {
  display: inline-flex;
  align-items: center;
  /* the fine-pointer floor (STYLEGUIDE "A11y floors": 24px): a bare text
   * verb's line box is 21px; the inline item's height token holds the
   * floor without moving the row (openspec unify-defects-runs-anatomy) */
  min-height: var(--tor-filter-token-h);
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
/* the fallback chip rides the override chip's placement laws, muted */
.ovr.fb {
  color: var(--color-text-secondary);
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
