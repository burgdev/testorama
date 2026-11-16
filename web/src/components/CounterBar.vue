<script setup lang="ts">
/**
 * Counter bar → the RUN TOTALS row (fix-run-totals-design, owner round
 * 2026-11-15): ONE line of status chips per run/group — the segmented
 * bar is GONE (the old design answered every host with two lines
 * saying the same thing; proportion now lives where it already lived:
 * the hosts' pass-rate figure, the overview donut — the awesome
 * summary widget carries no bar either, the parity call).
 *
 * The chip anatomy (the design pass, oracle = the awesome summary
 * widget's counts row): the FILLED status capsule (fix-status-styles,
 * owner round 2026-11-11; the ink law fix-b2-tokens B2-01, gated by
 * web/tests/statusContrast.spec.ts) holding Allure's own TreeItemIcon
 * status glyph — the tree's icon set, never a hand-rolled mark —
 * inside a FIXED SQUARE icon box so every glyph centers identically
 * (the raw unicode-looking pills shared no optical baseline), plus
 * the count numeral. Total leads in the NEUTRAL capsule (the report
 * status row's law: total never takes a status fill). Clusters read
 * WORST FIRST (failed, broken, passed, skipped, unknown — the
 * package's own TreeStatusBar order); tabular figures; zero counters
 * render no chip; the screen-reader order equals the visual order.
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, TreeItemIcon, allureIcons } from '@allurereport/web-components/core'
import type { Counts } from '@/api/types'

const props = withDefaults(
  defineProps<{ counts: Counts; flash?: number }>(),
  { flash: 0 },
)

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
      class="nums tor-nums"
      :class="{ flash: props.flash > 0 }"
    ><!-- ONE LINE (fix-run-totals-design): the row never wraps and
         never collides with its neighbors — min-width:0 up the chain,
         nowrap, overflow hidden; the aria summary above always names
         every count, so a clipped tail never hides information. -->
      <template v-if="runs.length">
        <!-- Total leads, NEUTRAL (owner law: total never takes a status
             fill — the report status row's grammar, the rp-badge.total
             recipe) -->
        <span
          class="pill total"
          title="total results"
        ><span class="tor-nums">{{ counts.total }}</span></span>
        <span
          v-for="r in runs"
          :key="r.key"
          class="pill"
          :class="r.key"
          :title="`${r.n} ${r.label}`"
        ><!-- the status chip: the FILLED capsule + the tree's own
             status glyph in the fixed icon box + the count. The glyph
             reads currentColor so its stroke follows the capsule's
             per-status ink (dark on the passed green, near-white on
             the AA fills) — shape beside the color, never hue-alone.
             aria-hidden: the container's role=img summary already
             names every count. --><span
            class="glyph"
            :class="r.key"
            aria-hidden="true"
          ><PreactIsland
            :comp="TreeItemIcon"
            :island-props="{ status: r.key }"
          /></span><span class="tor-nums">{{ r.n }}</span></span>
      </template>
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
/* the ONE line: never wraps (the owner's both-lines complaint), clips
 * its tail honestly when a cell is too narrow */
/* the ONE line: never wraps (the owner's both-lines complaint), clips
 * its tail honestly when a cell is too narrow. position: relative
 * anchors the flaky mark's absolutely-positioned sr-only INSIDE this
 * clip box — an unanchored sr-only lands at its static position in
 * the clipped tail and grows the document's scrollable area (found by
 * the 390 sweep) */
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
/* THE CHIP (fix-status-styles; the ink law fix-b2-tokens B2-01):
 * opaque status fill + the per-status ON-BG ink, pill radius (the
 * filled grammar). Every status rule reads its OWN -bg/-on-bg pair
 * from brand.css (>= 4.5:1 measured, gated by
 * web/tests/statusContrast.spec.ts): the numeral takes whichever ink
 * (near-white or dark) clears 4.5 on that fill — passed's Allure-true
 * green carries the DARK ink, the AA-darkened fills the near-white
 * (the base .pill color is the fallback for a status not listed
 * here). The glyph + the container's role=img summary are the
 * never-hue-alone redundancy. */
.pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 20px;
  padding: 0 7px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-min);
  font-weight: 600;
  line-height: 1;
  color: var(--tor-status-on-fill);
  flex: none;
}
.pill.total {
  /* the neutral capsule (rp-badge.total's recipe): Total never takes a
   * status fill — text-primary 10% over the pane, dark text in light /
   * light text in dark */
  background: color-mix(in oklab, var(--color-text-primary) 10%, var(--color-bg-primary));
  color: var(--color-text-primary);
}
.pill.failed {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.pill.broken {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-on-bg);
}
.pill.passed {
  background: var(--color-status-passed-bg);
  color: var(--color-status-passed-on-bg);
}
.pill.skipped {
  background: var(--color-status-skipped-bg);
  color: var(--color-status-skipped-on-bg);
}
.pill.unknown {
  background: var(--color-status-unknown-bg);
  color: var(--color-status-unknown-on-bg);
}
/* THE ICON BOX (fix-run-totals-design): a FIXED SQUARE — the same
 * geometry for every glyph, flex-centered, so the drawn shapes (a
 * massless dash, a thin check, a bottom-weighted bang) all center
 * identically. The glyph is Allure's own TreeItemIcon (the tree's
 * status icon set) with its disc quieted to a bare stroke — the
 * .pglyph currentColor pattern; the package's own per-status stroke
 * calibration (failed thins to 1.75) rides along untouched. */
.glyph {
  --tree-item-icon-padding: 0;
  --tree-item-icon-bg: transparent;
  --tree-item-icon-fg: currentColor;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 14px;
  height: 14px;
}
.glyph :deep(.preact-island),
.glyph :deep(svg) {
  display: block;
  width: 14px;
  height: 14px;
}
/* the optical nudge, MEASURED (4x zoom probe): the bang glyphs' mass
 * sits HIGH — the heavy stem dominates while the dot is tiny, so a
 * bounding-box centering still reads high; the marks ride DOWN a
 * fraction onto the digits' optical midline. The check, the cross and
 * the dash measured centered and stay put */
.glyph.broken :deep(svg) {
  transform: translateY(0.8px);
}
.glyph.unknown :deep(svg) {
  transform: translateY(0.5px);
}
/* the flaky mark: the report chips' bomb glyph at the row's scale,
 * stroke on the amber text color */
.fglyph {
  display: inline-flex;
  align-items: center;
  flex: none;
}
.fglyph :deep(svg) {
  width: 12px;
  height: 12px;
}
.flaky {
  /* the amber unstable family (P1-4/P2) — an exact count, no tilde.
   * The QUIET chip grammar (DESIGN.md: subtle bg + text + border,
   * the report rp-chip.flaky's own tokens): an annotation riding the
   * capsule row without ever reading as a sixth STATUS fill — and
   * never a bare number that looks like a capsule that lost its
   * background (critic rounds 1+2) */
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
