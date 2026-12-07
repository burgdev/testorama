<script setup lang="ts">
/**
 * TorFilterBar (add-ui-page-anatomy, task 1.1; design 2): the filter
 * rows of the List and the Workspace, in the report's order
 * (rp-controls): SEARCH, then QUICK, then STATUS. Three slots, and the
 * primitive never imports a filter: the host places its one TorFilter
 * in `search` (L5: ui/ imports ui/ and lib/ only; TorFilter is
 * components/filter/), its quick chips or quick row in `quick`, its
 * TorStatusCounts in `status`. An empty slot renders no row: a List
 * with no counts shows the search row and the body follows.
 *
 * THE SEARCH ROW: --tor-control-h (32) at --tor-filter-gap, wrapped in
 * a `role="search"` landmark (label it when a page carries two: the
 * `label` prop is its accessible name).
 *
 * BELOW 1024 the rows wrap per the filter geometry: a wrapped chip
 * line is --tor-filter-line tall (the token height plus the gap).
 *
 * L29 IN DEV: after every render the bar counts the filter roots
 * inside its search row (TorFilter's roots carry the `tor-filter`
 * testid, the journeys' contract) and warns when there is more than
 * one: the drift D1 and lane B retire (the shell's filter beside the
 * page's, the text bar beside the structured one). The law itself is
 * the scan (designSystemLaw's tag-stack walk); this is its dev-time
 * echo, and it never blocks.
 */
import { onBeforeUnmount, onMounted, ref } from 'vue'

withDefaults(defineProps<{ label?: string }>(), { label: undefined })

const rootEl = ref<HTMLElement | null>(null)

/** the dev echo of L29: more than one filter root in the search row */
function guardL29() {
  if (!import.meta.env.DEV || !rootEl.value) return
  const n = rootEl.value.querySelectorAll('.tor-filter-bar-search [data-testid="tor-filter"]').length
  if (n > 1) console.warn(`[TorFilterBar] the search slot takes exactly one TorFilter (L29); this bar renders ${n}`)
}

let mo: MutationObserver | undefined
onMounted(() => {
  guardL29()
  if (typeof MutationObserver !== 'undefined' && rootEl.value) {
    // a filter added later (a host's v-if flipping) is caught too
    mo = new MutationObserver(() => guardL29())
    mo.observe(rootEl.value, { childList: true, subtree: true })
  }
})
onBeforeUnmount(() => mo?.disconnect())
</script>

<template>
  <div
    ref="rootEl"
    class="tor-filter-bar"
  >
    <div
      v-if="$slots.search"
      class="tor-filter-bar-search"
      role="search"
      :aria-label="label"
    >
      <slot name="search" />
    </div>
    <div
      v-if="$slots.quick"
      class="tor-filter-bar-quick"
    >
      <slot name="quick" />
    </div>
    <div
      v-if="$slots.status"
      class="tor-filter-bar-status"
    >
      <slot name="status" />
    </div>
  </div>
</template>

<style scoped>
.tor-filter-bar {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
/* THE COARSE GAP (openspec unify-defects-runs-anatomy, M3): on a coarse
 * pointer a row's .tor-hit controls draw 44px bands over 32px boxes,
 * reaching 6px past each edge, and a touch strip owns that reach as
 * padding; at --tor-space-2 two rows' bands would overlap, so the rows
 * sit --tor-space-3 apart there. Fine pointers keep --tor-space-2 */
@media (pointer: coarse) {
  .tor-filter-bar {
    gap: var(--tor-space-3);
  }
}
/* THE SEARCH ROW: the control height at the filter gap (the one-height
 * law: the bar is exactly --tor-control-h) */
.tor-filter-bar-search {
  display: flex;
  align-items: center;
  gap: var(--tor-filter-gap);
  min-height: var(--tor-control-h);
  min-width: 0;
}
/* the quick chips and the counts: rows at the filter gap */
.tor-filter-bar-quick,
.tor-filter-bar-status {
  display: flex;
  align-items: center;
  gap: var(--tor-filter-gap);
  min-width: 0;
}
/* BELOW 1024 the rows wrap per the filter geometry: each wrapped chip
 * line is --tor-filter-line (24 + 4) tall */
@media (max-width: 1023px) {
  .tor-filter-bar-quick,
  .tor-filter-bar-status {
    flex-wrap: wrap;
    row-gap: var(--tor-filter-gap);
  }
}
</style>
