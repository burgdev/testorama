<script setup lang="ts">
/**
 * RunListRow (add-ui-page-anatomy, lane A1; design 2's tier switch,
 * the List tables' only): ONE test run as the List's NARROW row, the
 * two-line `TorListRow` form below 1024, on the recipe
 * `[['status', 'id', 'meta'], ['title', 'counts']]` with `separated`
 * (the hairline between rows). TWO LINES (the opus UI review's P1-1):
 *
 *   line 1  the verdict, the run's REF (the identity: the id slot) and
 *           the started time with the duration at the trailing edge;
 *   line 2  the human title at the leading edge (the name: the title
 *           slot, the part that shrinks), the triage chips, the totals
 *           and the rate at its trailing edge.
 *
 * THE TITLE KEEPS A MINIMUM (the second fix round's P1-1): the human
 * title never shrinks below eight of its own size
 * (`--rl-title-min`, the xs token times eight: about a dozen letters,
 * built from tokens, never a raw number). The wrap decision is made
 * against that minimum, never against the title's full text: when the
 * counts group cannot fit beside it, the WHOLE group moves to its own
 * right-aligned line under the title (a third line is fine; a missing
 * title is not). A row without a distinct title has no title part at
 * all (its recipe leaves the slot out), so an empty part never claims
 * the minimum and pushes the chips under nothing.
 *
 * The subtitle ellipsizes first; the rate rides the counter bar's own
 * pair (bar, then rate) and is never orphaned on a line of its own; a
 * row whose chips outgrow their line grows another (the virtual window
 * measures it), never a scrollbar. The same row serves the flat
 * window (TestRunTable's `<ul>`, virtualized) and the grouped list's run
 * rows; each host opens the run (click, Enter or Space on the focused
 * row through the host's keydown, P1-6).
 *
 * NO SIDEWAYS SCROLL (R-U6): the second line's group is capped at the
 * row's own inner width (the host's `<ul>` is an inline-size container,
 * so 100cqw is the row's width) and wraps; the counter bar may shrink
 * and walks its own name-fit ladder.
 *
 * ONE TITLE X (the opus UI review's P1-2): the status part is a FIXED
 * inline size, the palette's widest verdict word ("no results"), so
 * every ref starts at the same x, as the Cases row's status glyph does;
 * the sizer is that word laid invisibly under the row's own.
 *
 * The identifier reads as the table's: the REF as the line, the human
 * title under it only when it differs, the full pair on the tooltip;
 * the fallback is shortId (a raw ULID is never the resting label).
 */
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { TestRunItem } from '@/api/types'
import { EMPTY_VALUE, humanDuration, passRatePct, relTime } from '@/lib/format'
import type { DurationWindow } from '@/lib/runStability'
import { useSpaceNav } from '@/lib/spaceNav'
import { shortId } from '@/lib/entityId'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import RunTriage from './RunTriage.vue'
import { WIDEST_VERDICT } from './widestVerdict'

const props = defineProps<{
  run: TestRunItem
  project: string
  /** the finished runs' duration window (the slow chip's median) */
  window?: DurationWindow
  /** the live-patch flash sequence (the counters pulse on change) */
  flash?: number
}>()

const emit = defineEmits<{ open: [id: string] }>()

const { projectParams } = useSpaceNav()

/** the chapter's recipe for a List table's narrow form, in visual order:
 *  the id is the ref (the identity), the title the human title (the name) */
const LINES = [['status', 'id', 'meta'], ['title', 'counts']] as const
/** the same row without a distinct title: the slot is left out of the
 *  recipe (a provided slot the recipe leaves out would follow on line
 *  1, the primitive's rule), so line 2 is the counts group alone */
const LINES_UNTITLED = [['status', 'id', 'meta'], ['counts']] as const

const runRef = computed(() => props.run.externalRef || props.run.title || shortId('run', props.run.id))
const hasDistinctTitle = computed(
  () => !!(props.run.title && props.run.externalRef && props.run.title !== props.run.externalRef),
)
/** the recipe follows the title's presence: a prop, so the primitive's
 *  recipe recomputes with the slot (the same condition on both) */
const lines = computed(() => (hasDistinctTitle.value ? LINES : LINES_UNTITLED))
const refTitle = computed(() => props.run.externalRef || props.run.title || props.run.id)

const started = computed(() =>
  props.run.startedAt ? relTime(props.run.startedAt) : relTime(props.run.createdAt),
)

function duration(l: TestRunItem): string {
  if (!l.startedAt) return ''
  // uploading runs keep ticking: results have landed but the session
  // is in flight; the duration ages with the upload
  const end = l.uploading || !l.endedAt ? Date.now() : l.endedAt
  return humanDuration(end - l.startedAt)
}

const rate = computed(() => passRatePct(props.run.counters))
const passRate = computed(() => (rate.value === null ? EMPTY_VALUE : `${rate.value}%`))
const allPassed = computed(
  () => props.run.counters.total > 0 && !props.run.counters.failed && !props.run.counters.broken,
)

const to = computed(() => ({
  name: 'testrun-report',
  params: { ...projectParams(props.project), testrunId: props.run.id },
  query: props.run.hidden ? { show: 'hidden' } : undefined,
}))
</script>

<template>
  <TorListRow
    as="li"
    :lines="lines"
    separated
    class="run-list-row"
    :data-testrun="run.id"
    tabindex="0"
    @click="emit('open', run.id)"
  >
    <template #status>
      <!-- the fixed-size status: the widest verdict word under the row's
           own, both in one grid cell (the width follows the font and the
           tokens, never a raw number) -->
      <span class="rl-status">
        <TorStatusLabel
          class="rl-status-fit"
          :status="WIDEST_VERDICT"
          aria-hidden="true"
        />
        <TorStatusLabel :status="run.verdict || 'unknown'" />
      </span>
    </template>
    <template #id>
      <RouterLink
        class="tor-mono ref"
        :to="to"
        :title="`${refTitle}${hasDistinctTitle ? `\n${run.title}` : ''}`"
        @click.stop
      >{{ runRef }}</RouterLink>
    </template>
    <template #meta>
      {{ started }}<template v-if="duration(run)">
        · {{ duration(run) }}
      </template>
    </template>
    <template
      v-if="hasDistinctTitle"
      #title
    >
      <span
        class="rl-title"
        :title="run.title"
      >{{ run.title }}</span>
    </template>
    <template #counts>
      <span class="rl-counts">
        <RunTriage
          class="rl-triage"
          :run="run"
          :window="window"
        />
        <!-- the totals and the rate as ONE pair: the rate never wraps
             away from its bar -->
        <span class="rl-pair">
          <TorCounterBar
            class="rl-bar"
            :counts="run.counters"
            :flash="flash ?? 0"
          />
          <span
            class="rl-rate tor-nums"
            :class="{ ok: allPassed }"
          >{{ passRate }}</span>
        </span>
      </span>
    </template>
  </TorListRow>
</template>

<style scoped>
/* THE TITLE'S MINIMUM (the second fix round's P1-1): eight of the
 * title's own size (the xs token), about a dozen letters before the
 * ellipsis; the wrap decision on line 2 is made against it */
.run-list-row {
  --rl-title-min: calc(var(--tor-text-xs) * 8);
}
.run-list-row :deep(.tor-list-row-title) {
  flex: 1 0 var(--rl-title-min);
}
/* the title's line wraps WHOLE: the counts part, which cannot fit
 * beside the minimum, drops to its own line under the title, pushed to
 * the trailing edge by the primitive's margin (a third line is fine; a
 * missing title is not). INTERIM, for P (the primitive's owner): the
 * wrap is the host's line form and belongs on the recipe */
.run-list-row :deep(.tor-list-row-line:has(> .tor-list-row-title)) {
  flex-wrap: wrap;
}
/* ONE TITLE X: the status part's two labels share one grid cell, the
 * invisible widest word sizing the cell, the row's own word over it */
.rl-status {
  display: inline-grid;
}
.rl-status > * {
  grid-area: 1 / 1;
}
.rl-status-fit {
  visibility: hidden;
}
/* LINE 1's identity: the primitive's id part reads the content floor in
 * secondary and does not shrink (an index or a chip, short by nature);
 * this row's ref is the row's PRIMARY identity, a build name that can run
 * long, so on this row it reads the row's size in the primary colour,
 * takes the rest of its line and ellipsizes like a title. INTERIM, for P
 * (the primitive's owner): an id that is the row's identity should shrink
 * like the title and read the row's size, by the primitive (a prop or the
 * part's own rule), and this rule goes */
.run-list-row :deep(.tor-list-row-id) {
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.ref {
  color: var(--color-text-primary);
  text-decoration: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
.ref:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
/* LINE 2's name: the human title, the subtitle (the title part shrinks
 * first; the span rides its cell whole so the ellipsis is the part's) */
.rl-title {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* LINE 2's group: the chips, the totals and the rate at the trailing
 * edge, CAPPED at the row's inner width (the host's <ul> is the
 * inline-size container; the primitive's row padding is 8 left, 12
 * right) so the group wraps instead of widening the row; the counter
 * bar may shrink and walks its own ladder (TorStatusCounts). On its
 * own line (the title's minimum could not share it) the group keeps
 * the trailing edge: the cap is the whole inner width there */
.rl-counts {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: var(--tor-space-1-5);
  max-width: calc(100cqw - var(--tor-space-2) - var(--tor-space-3));
  min-width: 0;
  font-size: var(--tor-text-sm);
}
.rl-triage,
.rl-counts > .counters {
  flex: 0 1 auto;
  min-width: 0;
}
/* the bar and its rate move as one: a wrap never leaves the rate alone */
.rl-pair {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  flex: none;
}
.rl-rate {
  flex: none;
  color: var(--color-text-muted);
}
.rl-rate.ok {
  color: var(--color-status-passed-text);
}
</style>
