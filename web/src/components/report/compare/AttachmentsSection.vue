<script setup lang="ts">
/**
 * AttachmentsSection (add-compare-structure 7, the Opus review's
 * "unify or retire"): the ONE attachments-compare disclosure BOTH
 * compare surfaces mount — the run-pairing page's diff pane AND the
 * direct-compare view. Before this component each surface carried its
 * own header grammar (the page's collapsed disclosure vs the direct
 * view's static header with the green identical check — a third,
 * divergent chrome). The direct view stays (it is the only home for
 * same-run pairs: the pairing API refuses base==current), but its
 * surfaces are the shared grammar, never a fork.
 *
 * The C2 fold law: collapsible and COLLAPSED per default (attachments
 * are the heaviest bodies) — the header row carries the "N changed"
 * chip or the muted "= identical" mark, and the fold opens onto C1's
 * AttachmentCompare (rows differences-first, identical rows grouped,
 * collapsed).
 */
import { computed, ref, useId } from 'vue'
import type { AttachmentPair } from './attachmentPairing'
import AttachmentCompare from './AttachmentCompare.vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'

const props = defineProps<{
  pairs: AttachmentPair[]
}>()

/** identical attachments: every pair identical (the C1 pairing law) */
const attachmentsIdentical = computed(
  () => props.pairs.length > 0 && props.pairs.every((p) => p.identical),
)
/** the changed count in the section header's vocabulary: content
 *  differs + one-sided rows are the differences */
const attachmentsChanged = computed(
  () => props.pairs.filter((p) => p.onlyBase || p.onlyCurrent || p.contentChanged).length,
)

const attOpen = ref(false)
const attBodyId = useId()
/** the C2 fold law: the fold is ALWAYS the aria-controls target; a
 *  closed fold is inert + visibility:hidden (out of the tab order and
 *  the a11y tree while the geometry animates) */
const attFoldProps = computed(() => ({
  id: attBodyId,
  role: 'region',
  'aria-label': 'Attachments comparison body',
  inert: !attOpen.value || undefined,
}))
</script>

<template>
  <section
    class="attsec"
    :class="{ open: attOpen }"
    aria-label="Attachments comparison"
  >
    <div class="attsec-head">
      <button
        type="button"
        class="attsec-toggle"
        :aria-expanded="attOpen"
        :aria-controls="attBodyId"
        data-testid="cmp-att-toggle"
        @click="attOpen = !attOpen"
      >
        <span
          class="attsec-chev"
          aria-hidden="true"
        ><PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 'xs' }"
        /></span>
        <span class="attsec-title">Attachments</span>
        <span
          v-if="attachmentsIdentical"
          class="attsec-same"
        >= identical</span>
        <span
          v-else
          class="attsec-changed tor-nums"
        >{{ attachmentsChanged }} changed</span>
      </button>
    </div>
    <div
      class="attsec-fold"
      :class="{ open: attOpen }"
      v-bind="attFoldProps"
    >
      <div class="attsec-body">
        <AttachmentCompare :pairs="pairs" />
      </div>
    </div>
  </section>
</template>

<style scoped>
.attsec {
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
.attsec-head {
  display: flex;
  align-items: center;
  min-height: 34px;
  padding-right: var(--tor-space-2);
}
.attsec-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
  min-height: 34px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-1);
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.attsec-toggle:hover {
  background: var(--color-row-bg-hover);
}
.attsec-toggle:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.attsec-chev {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  color: var(--color-text-muted);
}
.attsec-chev :deep(.preact-island),
.attsec-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.attsec:not(.open) .attsec-chev :deep(svg) {
  transform: rotate(-90deg);
}
.attsec-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
/* sameness is a muted text mark (never green — that reads "passed") */
.attsec-same {
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
/* "changed" is a DIFF mark, not a status — the diff amber, never the
 * salmon broken hue it used to borrow */
.attsec-changed {
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
}
/* the fold: the house C2 disclosure law */
.attsec-fold {
  visibility: hidden;
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s linear var(--tor-motion-base);
}
.attsec-fold.open {
  visibility: visible;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s;
}
.attsec-body {
  overflow: hidden;
  min-height: 0;
  min-width: 0;
  padding: 0 var(--tor-space-3) var(--tor-space-3);
}
@media (prefers-reduced-motion: reduce) {
  .attsec-fold,
  .attsec-fold.open,
  .attsec-chev :deep(svg) {
    transition: none;
  }
}
</style>
