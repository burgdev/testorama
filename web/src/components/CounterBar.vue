<script setup lang="ts">
/**
 * CounterBar → the RUN TOTALS row (fix-run-totals-design, owner round
 * 2026-11-15): ONE line of status chips per run/group. Since
 * fix-report-overview this is a THIN WRAPPER over the unified
 * TorStatusCounts (variant="chip" name="hide" — pixel for pixel the
 * old pill row, except Total gains its Σ glyph, DESIGN §2a/§5.3);
 * what stays HERE is the wrapper's own vocabulary: the counts
 * sentence on the row itself (flaky included — it rides outside the
 * group), the flaky chip (flaky is NOT a status — it never rides
 * inside the counts group) and the live-patch flash the host keys on
 * its `flash` prop.
 *
 * The chip anatomy's law now lives in TorStatusCount (the ruling's
 * one-component law): the FILLED status capsule (fix-status-styles;
 * the ink law fix-b2-tokens B2-01, gated by
 * web/tests/statusContrast.spec.ts) holding Allure's own
 * TreeItemIcon status glyph in the fixed square icon box, plus the
 * count numeral. Total leads in the NEUTRAL capsule with the Σ
 * glyph (total never takes a status fill). Clusters read WORST FIRST;
 * tabular figures; zero counters render no chip.
 */
import { computed, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import TorStatusCounts from '@/components/status/TorStatusCounts.vue'
import type { Counts } from '@/api/types'

const props = withDefaults(
  defineProps<{ counts: Counts; flash?: number }>(),
  { flash: 0 },
)

// ── FLASH ON CHANGE ONLY (S-L, §8.5/§6.2: never on FIRST PAINT) ──────
// The host keys the flash prop on its live-patch sequence; a row that
// MOUNTS with a stale nonzero sequence (a keyed remount mid-burst, a
// surface restored from a kept-alive state) must not pulse — motion
// marks CHANGE, and first paint is not a change. The mount value is
// remembered once; every value after it flashes (the :key below still
// remounts the span so consecutive changes REPLAY the pulse).
const mountedFlash = ref(props.flash)
const flashOn = computed(() => props.flash > 0 && props.flash !== mountedFlash.value)

const SEGMENTS = [
  { key: 'failed', label: 'failed' },
  { key: 'broken', label: 'broken' },
  { key: 'passed', label: 'passed' },
  { key: 'skipped', label: 'skipped' },
  { key: 'unknown', label: 'unknown' },
] as const

/** inline chips: only non-zero statuses, worst first */
const runs = computed(() =>
  SEGMENTS.map((s) => ({ ...s, n: props.counts[s.key] })).filter((p) => p.n > 0),
)
/** the screen-reader summary mirrors the visual order — Total leads,
 *  the flaky count (retries that disagreed) rides AFTER the status
 *  chips, never unlabeled */
const summary = computed(() => {
  const parts = [`${props.counts.total} total`]
  for (const r of runs.value) parts.push(`${r.n} ${r.label}`)
  if (props.counts.flaky) parts.push(`${props.counts.flaky} flaky`)
  return `Run totals: ${parts.join(', ')}`
})
</script>

<template>
  <div
    class="counters"
    role="img"
    :aria-label="summary"
  >
    <span
      :key="props.flash"
      class="nums"
      :class="{ flash: flashOn }"
    ><!-- ONE LINE (fix-run-totals-design): the row never wraps and
         never collides with its neighbors — min-width:0 up the chain,
         nowrap, overflow hidden; the aria summary above always names
         every count, so a clipped tail never hides information. -->
      <TorStatusCounts
        v-if="runs.length"
        class="cb-counts"
        :counts="counts"
        variant="chip"
        name="hide"
      />
      <span
        v-else
        class="none"
      >0 results</span>
      <span
        v-if="counts.flaky"
        class="flaky"
        title="flaky (retries disagreed)"
      ><!-- the amber data mark wears its glyph (the report chips' bomb
           — the app's flaky vocabulary) so the bare number never reads
           as a capsule that lost its fill --><span
          class="fglyph"
          aria-hidden="true"
        ><PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
        /></span><span class="sr-only">flaky </span>{{ counts.flaky }}</span>
    </span>
  </div>
</template>

<style scoped>
.counters {
  display: inline-flex;
  align-items: center;
  min-width: 0;
}
/* the ONE line (the owner's both-lines complaint, kept): never wraps,
 * clips its tail honestly when a cell is too narrow. position:
 * relative anchors the flaky mark's absolutely-positioned sr-only
 * INSIDE this clip box — an unanchored sr-only lands at its static
 * position in the clipped tail and grows the document's scrollable
 * area (found by the 390 sweep) */
.nums {
  position: relative;
  display: inline-flex;
  gap: 6px;
  align-items: center;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
  min-width: 0;
  overflow: hidden;
}
/* the group IS the pill row now (name=hide = the old capsule row,
 * pixel for pixel); it flexes to the clip law above */
.nums .cb-counts {
  min-width: 0;
}
/* the flaky mark: the amber unstable family (P1-4/P2) — an exact
 * count, no tilde. The QUIET chip grammar (DESIGN.md: subtle bg +
 * text + border, the report rp-chip.flaky's own tokens): an
 * annotation riding the capsule row without ever reading as a sixth
 * STATUS fill — and never a bare number that looks like a capsule
 * that lost its background (critic rounds 1+2) */
.flaky {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  min-height: 20px;
  padding: 0 7px;
  border: 1px solid var(--tor-status-unstable-border);
  border-radius: var(--tor-radius-pill);
  background: var(--tor-status-unstable-bg-subtle);
  color: var(--tor-status-unstable-text);
  font-size: var(--tor-text-min);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  flex: none;
}
.fglyph {
  display: inline-flex;
  align-items: center;
  flex: none;
}
.fglyph :deep(svg) {
  width: 12px;
  height: 12px;
}
/* the lone amber number names itself for screen readers (after-walk N4);
 * sighted users get the same name from the title tooltip */
.flaky .sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  clip-path: inset(50%);
  white-space: nowrap;
  border: 0;
}
.none {
  color: var(--color-text-muted);
}
/* LIVE-PATCH FLASH (ux-overhaul P2): the host keys this span on its
 * flash sequence — every live progress patch replays a soft accent
 * pulse on the counts (a keyed remount restarts the animation);
 * reduced-motion: none, per the motion law */
@keyframes tor-counter-flash {
  0% {
    background: var(--color-accent-bg-subtle);
  }
  100% {
    background: transparent;
  }
}
.nums.flash {
  animation: tor-counter-flash var(--tor-motion-slow) var(--tor-ease-out);
  border-radius: var(--tor-radius-control);
}
@media (prefers-reduced-motion: reduce) {
  .nums.flash {
    animation: none;
  }
}
</style>
