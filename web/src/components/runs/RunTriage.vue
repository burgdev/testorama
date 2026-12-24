<script setup lang="ts">
/**
 * RunTriage (add-ui-page-anatomy, lane A1): ONE test run's triage
 * chips, the exceptions-first family the runs table has carried since
 * ux-overhaul P2, now in one place for the row's four forms: the flat
 * table's `TorListRow as="tr"`, the grouped list's, and the narrow
 * tier's two-line row (runs/RunListRow.vue) in both lists.
 *
 * 'finished' is the resting state and renders nothing. Only the
 * EXCEPTIONS render: the live or uploading badge (the live grammar's
 * word for a warm-leased run, add-upload-lease), the `ended?` flag for
 * a row whose halves disagree (live, no warm lease, a stale end time),
 * the hidden or purge-pending flag, the retention PIN (add-pin-to-cli-
 * and-ui: a pinned run is the deliberate exception to the ladder every
 * other row rides — glyph and word, the whole sentence in the title),
 * a non-explicit finish reason, and
 * the run's STABILITY TAGS (add-analytics-foundations §4: new fails,
 * flaky, and the duration deviation against the window's median; glyph
 * plus label, never hue-only). The pure helpers live in
 * @/lib/runStability; the window's median is the host's.
 *
 * A11y: each chip is text (a glyph beside it), so the row's accessible
 * name carries it and a title attribute holds the whole sentence.
 */
import type { TestRunItem } from '@/api/types'
import { stabilityTags, type DurationWindow, type StabilityTag } from '@/lib/runStability'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = defineProps<{
  run: TestRunItem
  /** the finished runs' duration window (the slow chip's median and
   *  sample count); absent or below the sample floor renders no slow chip */
  window?: DurationWindow
}>()

/** live lifecycle WITH an ended_at is normal (ended_at is the last
 *  result time, not "run over"); what IS inconsistent is a live run
 *  whose last activity is over an hour stale. ADD-UPLOAD-LEASE: a warm
 *  lease is a POSITIVE in-flight signal, so the flag stays reserved for
 *  genuinely inconsistent rows. */
const LIVE_STALE_MS = 3_600_000

function lifecycleInconsistent(l: TestRunItem): boolean {
  return l.lifecycle === 'live' && !l.uploading && !!l.endedAt && Date.now() - l.endedAt > LIVE_STALE_MS
}

const TAG_ICON: Record<StabilityTag['kind'], string> = {
  'new-fails': 'status-new',
  flaky: 'flaky',
  slow: 'clock',
}

function tagsOf(l: TestRunItem): StabilityTag[] {
  return stabilityTags(l, props.window)
}

function hiddenTitle(l: TestRunItem): string {
  return `hidden by ${l.hiddenBy || 'unknown'}${l.hiddenReason ? `: ${l.hiddenReason}` : ''}${l.purge ? ': purge pending (GC after the grace window)' : ''}`
}

/** the whole sentence behind the pinned chip (ruling 4.1): the
 *  exemption and the quota law, the ladder's own words */
const PINNED_TITLE =
  'pinned: exempt from the retention sweep and quota tiers; pinned bytes still count toward quota'
</script>

<template>
  <span
    class="run-triage"
    :data-testid="`run-triage-${run.id}`"
  >
    <span
      v-if="run.lifecycle === 'live'"
      class="lifecycle live"
      :data-testid="run.uploading ? 'run-uploading' : 'run-live'"
    ><span
      class="tor-live-dot"
      aria-hidden="true"
    /> {{ run.uploading ? 'uploading' : 'live' }}</span>
    <span
      v-if="lifecycleInconsistent(run)"
      class="lifecycle-flag"
      title="lifecycle says live but an end time is recorded: data inconsistency"
    >ended?</span>
    <span
      v-if="run.hidden"
      class="lifecycle-flag hidden-flag"
      :title="hiddenTitle(run)"
    >{{ run.purge ? 'deleted†' : 'hidden' }}</span>
    <!-- THE PINNED CHIP (add-pin-to-cli-and-ui, ruling 4.1): a pinned run
         IS the deliberate exception to the ladder every other row rides —
         after the hidden flag, before the finish reason (no existing
         order moves; the hidden/finish-reason exclusivity keeps its
         shape through the spelled-out condition below). Data, gated by
         nothing: text and glyph together so the row's accessible name
         carries it, the whole sentence in the title -->
    <span
      v-if="run.pinned"
      class="lifecycle-flag pinned-flag"
      :data-testid="`run-pinned-${run.id}`"
      :title="PINNED_TITLE"
    ><TorIcon
       :name="'pin'"
       :size="12"
     /><span class="stag-label">pinned</span></span>
    <span
      v-if="!run.hidden && run.finishReason && run.lifecycle !== 'live' && run.finishReason !== 'explicit'"
      class="lifecycle-flag quiet"
      :title="`finished by ${run.finishReason}`"
    >{{ run.finishReason }}</span>
    <span
      v-for="t in tagsOf(run)"
      :key="t.kind"
      class="stag"
      :class="t.kind"
      :title="t.title"
      :data-testid="`stag-${t.kind}-${run.id}`"
    ><TorIcon
      :name="TAG_ICON[t.kind]"
      :size="12"
    /><span class="stag-label tor-nums">{{ t.label }}</span></span>
  </span>
</template>

<style scoped>
/* ONE root: the chips in a row at the chip gap. As a flex item of the
 * host's line it may shrink (min-width 0) and wrap its own chips, so a
 * row whose chips outgrow the line never widens it (the narrow tier's
 * law: no sideways scroll) */
.run-triage {
  display: inline-flex;
  align-items: center;
  flex: 0 1 auto;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
  white-space: nowrap;
}
.lifecycle,
.lifecycle-flag,
.stag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.lifecycle {
  gap: 6px;
  color: var(--color-text-secondary);
}
/* the live WORD rides the accent text pair (teal-700 light / spring-500
 * dark, AA on the pane in both themes), the precedent of the toolbar's
 * Auto pill (fix-status-contrast, minor 1): the pulse colour read 1.99
 * on the pane in light (the A1 sweep's axe cell, 2026-11-30); the
 * pulsing spring DOT keeps the live brand moment */
.lifecycle.live {
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.lifecycle-flag {
  padding: 0 6px;
  border: 1px solid var(--color-status-failed-border);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-status-failed-text);
}
.lifecycle-flag.quiet,
.lifecycle-flag.hidden-flag {
  border-color: var(--color-border-default);
  color: var(--color-text-secondary);
}
.lifecycle-flag.hidden-flag {
  cursor: help;
}
/* THE PINNED CHIP (ruling 4.1): the stability tag's own box — a bordered
 * chip at the 2xs rung, glyph beside word — in the NEUTRAL family (the
 * pin is a deliberate keeper state, data not a verdict: never a status
 * hue, the slow tag's own law) */
.pinned-flag {
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
}
.pinned-flag :deep(svg) {
  display: inline-flex;
  flex: none;
}
/* STABILITY TAGS (§4): glyph + label chips. New fails read the failed
 * family (they ARE failures needing triage), flaky the amber unstable
 * family, slow stays NEUTRAL (a duration observation is data, not a
 * verdict: never a status hue) */
.stag {
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
}
.stag :deep(svg) {
  display: inline-flex;
  flex: none;
}
.stag-label {
  line-height: 1;
}
.stag.flaky {
  border-color: var(--tor-status-unstable-border);
  background: var(--tor-status-unstable-bg-subtle);
  color: var(--tor-status-unstable-text);
}
.stag.new-fails {
  border-color: var(--color-status-failed-border);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
</style>
