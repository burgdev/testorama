<script setup lang="ts">
/**
 * TorStatusCounts (fix-report-overview DESIGN §2a): the counts ROW —
 * owns the name ladder (useNameFit) and provides the rung to its
 * TorStatusCount children through the data-rung attribute on this
 * element (the children's name/compact CSS keys off it via the
 * :deep rules below; slotted hosts — the filter rows — work the
 * same, DOM adjacency is all :deep needs).
 *
 * Content law: Total leads (neutral, never a status fill), then
 * worst-first (failed, broken, passed, skipped, unknown); unknown
 * shows only when > 0; flaky is NOT a status — it stays the quiet
 * amber chip outside the group (TorCounterBar's wrapper keeps it).
 *
 * Two hosts:
 *   default   the group renders its own row of TorStatusCount; a
 *             non-interactive group keeps TorCounterBar's role="img" +
 *             the counts sentence, the icons stay aria-hidden.
 *   slot      interactive hosts (the filter rows) render their own
 *             buttons wrapping TorStatusCount chips; the component
 *             never owns click behavior — a11y comes from the host.
 */
import { computed, ref, useSlots } from 'vue'
import { useNameFit, type NameFitRung } from '@/components/ui/useNameFit'
import TorStatusCount from '@/components/ui/TorStatusCount.vue'
import type { TorStatusKey } from '@/components/ui/torStatusCount.types'
import type { StatusCounts } from '@/components/ui/statusCounts'

const props = withDefaults(
  defineProps<{
    counts: StatusCounts
    variant?: 'chip' | 'stat'
    name?: 'show' | 'auto' | 'hide'
    statuses?: TorStatusKey[]
    total?: boolean
    zero?: 'omit' | 'show'
    overflow?: 'wrap' | 'scroll'
  }>(),
  {
    variant: 'chip',
    name: 'auto',
    statuses: () => ['failed', 'broken', 'passed', 'skipped', 'unknown'] as TorStatusKey[],
    total: true,
    zero: 'omit',
    overflow: 'wrap',
  },
)

const slots = useSlots()
const rowEl = ref<HTMLElement | null>(null)

/** the visible statuses: worst-first order, unknown only when > 0,
 *  zero-mode omit/show (filter rows show their zero statuses) */
const entries = computed(() => {
  const out: { status: TorStatusKey; n: number }[] = []
  if (props.total && (props.counts.total > 0 || props.zero === 'show')) {
    out.push({ status: 'total', n: props.counts.total })
  }
  for (const s of props.statuses) {
    if (s === 'total') continue
    const n = props.counts[s] ?? 0
    if (n > 0 || (props.zero === 'show' && s !== 'unknown')) out.push({ status: s, n })
  }
  return out
})

/** THE LADDER (§2a): 0 names+full · 1 names off · 2 +compact · 3 wrap.
 *  auto walks EVERY rung (0→1→2→3, the ruling's order — the live
 *  350px pane probe caught the [0,2] shortcut landing on compact
 *  while names-off alone fit); name='show' never takes the names-off
 *  rung; name='hide' starts past the names; overflow='scroll' hosts
 *  never wrap — they keep their scroller. */
const rungs = computed<NameFitRung[]>(() => {
  const r: NameFitRung[] = []
  if (props.name !== 'hide') r.push(0)
  if (props.name !== 'show') r.push(1)
  r.push(2)
  if (props.overflow !== 'scroll') r.push(3)
  return r
})
const rung = useNameFit(rowEl, {
  rungs: rungs.value,
  key: () => `${props.variant}:${entries.value.map((e) => `${e.status}:${e.n}`).join(',')}`,
})

/** the scroll-host parents observe the group's own element (their
 *  useScrollFades reads the scroller); the DOM stays the component's */
defineExpose({ rowEl })

/** the screen-reader summary mirrors the visual order (TorCounterBar's
 *  law): Total leads, every count named */
const summary = computed(() => {
  const parts = entries.value.map((e) => `${e.n.toLocaleString()} ${e.status === 'total' ? 'total' : e.status}`)
  return `Run totals: ${parts.join(', ')}`
})
</script>

<template>
  <div
    ref="rowEl"
    class="tor-status-counts"
    :class="[`v-${variant}`, `ov-${overflow}`]"
    :data-rung="rung"
    :data-name="name"
    :role="slots.default ? undefined : 'img'"
    :aria-label="slots.default ? undefined : summary"
  >
    <!-- the Allure divider: Total is split from the statuses by a 1px
         rule (stat variant only; hides at the wrap rung) -->
    <template v-if="!slots.default">
      <template
        v-for="(e, i) in entries"
        :key="e.status"
      >
        <TorStatusCount
          :status="e.status"
          :count="e.n"
          :variant="variant"
          :name="name"
        />
        <span
          v-if="variant === 'stat' && i === 0 && entries.length > 1"
          class="tsc-divider"
          aria-hidden="true"
        />
      </template>
    </template>
    <slot v-else />
  </div>
</template>

<style scoped>
.tor-status-counts {
  display: flex;
  flex-wrap: nowrap;
  align-items: flex-end;
  gap: 6px;
  min-width: 0;
  /* the ladder's single line: names/figures never wrap mid-word; the
   * wrap rung below is the ladder's honest answer, never mid-word
   * clipping. position:relative anchors the sr-only clones */
  position: relative;
  white-space: nowrap;
}
/* the stat row's rhythm: Allure's 16px item gap; the chip row keeps
 * TorCounterBar's 6px */
.tor-status-counts.v-stat {
  gap: 16px;
}
/* the scroll host's strip (the filter rows bring their own fade CSS;
 * this is only the geometry) */
.tor-status-counts.ov-scroll {
  overflow-x: auto;
  scrollbar-width: none;
  overscroll-behavior-x: contain;
  -webkit-overflow-scrolling: touch;
}
.tor-status-counts.ov-scroll::-webkit-scrollbar {
  display: none;
}
/* Allure's divider after Total (1e): a 1px vertical rule, the height
 * of the stat block's line */
.tsc-divider {
  flex: none;
  align-self: stretch;
  width: 1px;
  margin-block: 2px;
  background: var(--color-border-default);
}

/* ══ THE LADDER CSS (the group owns the rung; children + slotted
 * chips answer to it through :deep) ═══════════════════════════════
 * rung 1/2: ALL names hide together (a row with some names shown and
 * others hidden reads broken) — into the sr-only recipe, NEVER
 * display:none (hidden names stay SR-readable; the title carries the
 * same words for sighted users). name='show' is exempt: its ladder
 * skips the names-off rungs entirely */
.tor-status-counts:not([data-name='show'])[data-rung='1'] :deep(.tsc-name),
.tor-status-counts:not([data-name='show'])[data-rung='2'] :deep(.tsc-name) {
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
/* rung 2: compact numerals — the full figure goes sr-only (still
 * read, the honesty rule), the truncated alias shows */
.tor-status-counts[data-rung='2'] :deep(.tsc-full) {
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
.tor-status-counts[data-rung='2'] :deep(.tsc-compact) {
  display: inline;
}
.tor-status-counts:not([data-rung='2']) :deep(.tsc-compact) {
  display: none;
}
/* rung 3: WRAP — stat becomes Allure's 3-column grid (column-gap 20,
 * row-gap 12) and the divider hides; chip wraps with row-gap 6 */
.tor-status-counts.v-stat[data-rung='3'] {
  display: grid;
  grid-template-columns: repeat(3, max-content);
  column-gap: 20px;
  row-gap: 12px;
  white-space: normal;
}
.tor-status-counts.v-stat[data-rung='3'] .tsc-divider {
  display: none;
}
.tor-status-counts:not(.v-stat)[data-rung='3'] {
  flex-wrap: wrap;
  row-gap: 6px;
  white-space: normal;
}
</style>
