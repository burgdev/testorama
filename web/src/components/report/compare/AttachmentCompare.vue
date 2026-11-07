<script setup lang="ts">
/**
 * AttachmentCompare (openspec add-report-v3, C1; add-compare-refinements
 * task 1 + the Opus review §3): the LIST-level attachment-compare
 * PRIMITIVE — paired rows in, one compare surface out. This is the
 * component C4's page (and C2's compare-section restyle) composes; it
 * is deliberately NOT a page: no run selectors, no fetching of its
 * own, no routing. The pairing arrives ready-made from
 * attachmentPairing.pairAttachments (pure, testable) so callers decide
 * where sides come from.
 *
 * ROW ORDER (the same-vs-different rule: a difference gets the first
 * position): content-differs pairs first, then one-sided pairs, then
 * the identical ones — folded into ONE quiet collapsible group ("N
 * identical attachments", collapsed by default) instead of a wall of
 * identical rows that buries the differences.
 */
import { computed, ref, useId } from 'vue'
import type { AttachmentPair } from './attachmentPairing'
import AttachmentPairView from './AttachmentPairView.vue'
import { PreactIsland } from '@/lib/preactIsland'
import { allureIcons, SvgIcon } from '@allurereport/web-components/core'

const props = withDefaults(
  defineProps<{
    pairs: AttachmentPair[]
    /** section label for assistive tech (the caller's heading carries
     *  the visual copy; this keeps the list addressable) */
    label?: string
  }>(),
  { label: 'Attachment comparison' },
)

/** differences first (content differs, then one-sided) in the pairing's
 *  own document order; identical rows group at the end */
const differing = computed(() =>
  props.pairs.filter((p) => p.contentChanged || p.onlyBase || p.onlyCurrent),
)
const identical = computed(() => props.pairs.filter((p) => p.identical))

/** the identical group's own disclosure (the C2 grammar; collapsed by
 *  default — sameness is a count, not a wall) */
const sameOpen = ref(false)
const sameBodyId = useId()
const sameFoldProps = computed(() => ({
  id: sameBodyId,
  role: 'region',
  'aria-label': 'Identical attachments',
  inert: !sameOpen.value || undefined,
}))
</script>

<template>
  <div
    class="att-cmp"
    :aria-label="label"
    data-testid="attachment-compare"
  >
    <p
      v-if="!pairs.length"
      class="att-cmp-empty"
    >
      No attachments on either side.
    </p>
    <AttachmentPairView
      v-for="p in differing"
      :key="p.key"
      :pair="p"
    />
    <section
      v-if="identical.length"
      class="att-cmp-same"
      :class="{ open: sameOpen }"
    >
      <button
        type="button"
        class="att-cmp-same-toggle"
        :aria-expanded="sameOpen"
        :aria-controls="sameBodyId"
        data-testid="att-same-toggle"
        @click="sameOpen = !sameOpen"
      >
        <span
          class="att-cmp-same-chev"
          aria-hidden="true"
        ><PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 'xs' }"
        /></span>
        <span class="att-cmp-same-label tor-nums">{{ identical.length }} identical {{ identical.length === 1 ? 'attachment' : 'attachments' }}</span>
        <span
          v-if="!sameOpen"
          class="att-cmp-same-hint"
        >inspect</span>
      </button>
      <div
        class="att-cmp-same-fold"
        :class="{ open: sameOpen }"
        v-bind="sameFoldProps"
      >
        <div class="att-cmp-same-body">
          <AttachmentPairView
            v-for="p in identical"
            :key="p.key"
            :pair="p"
          />
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.att-cmp {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.att-cmp-empty {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
/* the identical group: quiet by law (a count, not a wall) */
.att-cmp-same-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 28px;
  padding: 2px 4px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.att-cmp-same-toggle:hover {
  background: var(--color-row-bg-hover);
  color: var(--color-text-secondary);
}
.att-cmp-same-toggle:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.att-cmp-same-chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
}
.att-cmp-same-chev :deep(.preact-island),
.att-cmp-same-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.att-cmp-same:not(.open) .att-cmp-same-chev :deep(svg) {
  transform: rotate(-90deg);
}
.att-cmp-same-hint {
  margin-left: auto;
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.att-cmp-same-fold {
  visibility: hidden;
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s linear var(--tor-motion-base);
}
.att-cmp-same-fold.open {
  visibility: visible;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s;
}
.att-cmp-same-body {
  overflow: hidden;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding-top: var(--tor-space-2);
}
@media (prefers-reduced-motion: reduce) {
  .att-cmp-same-fold,
  .att-cmp-same-fold.open,
  .att-cmp-same-chev :deep(svg) {
    transition: none;
  }
}
</style>
