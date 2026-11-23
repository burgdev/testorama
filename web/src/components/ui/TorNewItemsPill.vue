<script setup lang="ts">
/**
 * THE new-items pill (add-design-system S-L, DESIGN.md §8.5 row 2):
 * the "3 new testruns · Show" affordance — rows arriving from
 * background refreshes NEVER shift the user's view; they wait here
 * until the user asks for them. ONE per list surface.
 *
 * NEVER AUTO-REVEAL: nothing but this pill's click reveals the rows —
 * scrolling back to the list top does not, a later refresh landing
 * direct (the user was at top) does not touch the buffer either. The
 * click emits `reveal`; the host merges the drained rows
 * (`useLiveList().reveal()`) and the pill scrolls to the arrival
 * anchor.
 *
 * PLACEMENT: sticky at the TOP of the list's scroll container, dead
 * center (the first child of the scroller — `position: sticky; top:
 * 4px` keeps it reachable while the user is scrolled down). It rides
 * the shared `tor-pop` reveal preset and announces count changes
 * into the polite `#tor-live` region ("3 new testruns") so the
 * arrival is heard even before it is seen.
 *
 * ROUTER-FREE, STORE-FREE (L5): count + noun in, `reveal` out — the
 * decision machinery lives in `composables/useLiveList.ts`.
 */
import { watch } from 'vue'
import { announce } from '@/components/ui/layers'

const props = withDefaults(
  defineProps<{
    /** how many rows are waiting (0 renders nothing) */
    count: number
    /** the plural noun for the copy: "3 new testruns · Show" */
    noun: string
    /** the singular noun: "1 new testrun · Show" */
    nounSingular?: string
    /** testid override (default `tor-new-items-pill`) */
    testid?: string
  }>(),
  { nounSingular: undefined, testid: undefined },
)

const emit = defineEmits<{ (e: 'reveal'): void }>()

/** the pill's appearance/growth is status: announce politely into the
 *  ONE live region (every count change — the number moved) */
watch(
  () => props.count,
  (n) => {
    if (n > 0) announce(`${n} new ${n === 1 ? (props.nounSingular ?? props.noun) : props.noun}`)
  },
  { immediate: true },
)
</script>

<template>
  <Transition name="tor-pop">
    <button
      v-if="props.count > 0"
      type="button"
      class="tor-new-items"
      :data-testid="props.testid ?? 'tor-new-items-pill'"
      :data-count="props.count"
      @click="emit('reveal')"
    >
      {{ props.count }} new {{ props.count === 1 ? (props.nounSingular ?? props.noun) : props.noun }} · Show
    </button>
  </Transition>
</template>

<style scoped>
/* sticky top-center of the list's scroller: the host mounts the pill
 * as the scroller's FIRST child. Token motion only (the shared
 * tor-pop preset carries the reveal); the flash a direct insert gets
 * belongs to the ROW (§6.2 data tier), never to the pill */
.tor-new-items {
  position: sticky;
  top: var(--tor-space-1);
  z-index: 5;
  display: flex;
  justify-content: center;
  /* shrink-to-fit + auto margins: one centered pill that never
   * stretches to the scroller's width — a block-level button at
   * 390px would go full-width and wrap its copy (the evidence
   * round's finding) */
  width: fit-content;
  margin: 0 auto var(--tor-space-2);
  white-space: nowrap;
  min-height: 32px;
  padding: 0 var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-pill);
  background: var(--color-bg-overlay);
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  box-shadow: var(--tor-shadow-overlay);
  cursor: pointer;
}
.tor-new-items:hover {
  background: var(--color-accent-bg-subtle);
}
/* no private focus rule: the GLOBAL ring in base.css (1px/
 * --tor-focus-offset, L14's one-ring law) is the pill's ring too */
</style>
