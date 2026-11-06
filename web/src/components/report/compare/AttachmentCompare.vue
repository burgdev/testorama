<script setup lang="ts">
/**
 * AttachmentCompare (openspec add-report-v3, C1): the LIST-level
 * attachment-compare PRIMITIVE — paired rows in, one compare surface
 * out. This is the component C4's page (and C2's compare-section
 * restyle) composes; it is deliberately NOT a page: no run selectors,
 * no fetching of its own, no routing. The pairing arrives ready-made
 * from attachmentPairing.pairAttachments (pure, testable) so callers
 * decide where sides come from.
 */
import type { AttachmentPair } from './attachmentPairing'
import AttachmentPairView from './AttachmentPairView.vue'

withDefaults(
  defineProps<{
    pairs: AttachmentPair[]
    /** section label for assistive tech (the caller's heading carries
     *  the visual copy; this keeps the list addressable) */
    label?: string
  }>(),
  { label: 'Attachment comparison' },
)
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
      v-for="p in pairs"
      :key="p.key"
      :pair="p"
    />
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
</style>
