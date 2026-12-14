<script setup lang="ts">
/**
 * TorDetailHeader (add-ui-page-anatomy, task 1.1; design 2): the Detail
 * archetype's header (case detail, the defect detail in the registry's
 * right pane, case metrics). The back link "‹ <Parent page name>" (the
 * plural for an entity list: "‹ Test cases", "‹ Defects"; the page's
 * own name otherwise), the title (h1 at the level-1 rule: xl/600/tight,
 * the Detail master's CaseDetailView.vue:861; h2 at md/600 in a pane:
 * the defect detail's R10 law), the entity id through TorEntityId
 * (`variant="chip"`, the FULL id in `title`: rule 7) when `id` and
 * `kind` are given (L31 decides whether a header without them is
 * lawful; the primitive renders none), a compact TorStatusChip inline
 * after the title when `status` is given (the lowercase palette word:
 * L36, the chip's own), the `meta` slot (a TorMetaLine), `actions`
 * (one primary, then TorToolbarMore: the slot brings it) and `tabs`
 * (the strip with the count badge after the label).
 *
 * THE TITLE WRAPS (overflow-wrap: anywhere): a case's name is read
 * whole, never clamped (the Detail master's rule).
 *
 * THE ROWS (task 5, the closeout; the opus UI review of lane A2's round
 * 2, item 4): level 1 (and level 2 WITH a back link) is the top row, the
 * back link at the left and the actions at the right, over the title
 * row. At LEVEL 2 WITHOUT `back` the actions JOIN THE TITLE ROW, at the
 * right of the title's line and over the meta's: in a split's right pane
 * the top row held the menu alone, about 25px of chrome between the
 * pane's pager row and the h2, where the hand head had the menu at the
 * end of the title row (its flex-start: the actions' top at the title
 * line's top). The title row is then a grid: the text and the meta in
 * the first column, the actions in the second.
 *
 * The spacing below the header is --tor-space-4, as TorPageHeader's.
 */
import { computed, onMounted } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import type { TorStatusKey } from '@/components/ui/torStatusCount.types'
import type { EntityKind } from '@/lib/entityId'

const props = withDefaults(
  defineProps<{
    title: string
    /** the FULL wire id; renders the chip only together with `kind` */
    id?: string
    kind?: EntityKind
    /** a compact chip inline after the title: the lowercase palette word */
    status?: { key: TorStatusKey }
    /** "‹ Test cases": the parent list's name */
    back?: { label: string; to: RouteLocationRaw }
    /** 1: the page's h1; 2: in a pane, an h2 at md/600 */
    level?: 1 | 2
  }>(),
  { id: undefined, kind: undefined, status: undefined, back: undefined, level: 1 },
)

/** at level 2 without `back` the actions join the title row (no top row
 *  for the menu alone); with a back link, or at level 1, the top row stays */
const actionsInline = computed(() => props.level === 2 && !props.back)

onMounted(() => {
  if (import.meta.env.DEV && props.id && !props.kind) {
    console.warn(`[TorDetailHeader] id "${props.id}" without kind: the chip needs both (AGENTS.md rule 7); rendering no id`)
  }
})
</script>

<template>
  <header
    class="tor-detail-header"
    :class="{ 'tor-detail-header-l2': level === 2, 'tor-detail-header-inline': actionsInline && $slots.actions }"
  >
    <div
      v-if="back || ($slots.actions && !actionsInline)"
      class="tor-detail-header-top"
    >
      <RouterLink
        v-if="back"
        :to="back.to"
        class="tor-detail-header-verb tor-hit"
        :aria-label="`Back to ${back.label}`"
      >
        <span
          class="tor-detail-header-backmark"
          aria-hidden="true"
        >‹</span>
        <span>{{ back.label }}</span>
      </RouterLink>
      <span class="tor-detail-header-spacer" />
      <div
        v-if="$slots.actions"
        class="tor-detail-header-actions"
        role="toolbar"
        :aria-label="`${title} actions`"
      >
        <slot name="actions" />
      </div>
    </div>
    <div class="tor-detail-header-titlerow">
      <div class="tor-detail-header-text">
        <component
          :is="level === 1 ? 'h1' : 'h2'"
          class="tor-detail-header-title"
        >
          {{ title }}
        </component>
        <TorEntityId
          v-if="id && kind"
          :id="id"
          :kind="kind"
          variant="chip"
          class="tor-detail-header-id"
        />
        <TorStatusChip
          v-if="status"
          :status="status.key"
          compact
          class="tor-detail-header-status"
        />
      </div>
      <div
        v-if="$slots.meta"
        class="tor-detail-header-meta"
      >
        <slot name="meta" />
      </div>
      <div
        v-if="$slots.actions && actionsInline"
        class="tor-detail-header-actions"
        role="toolbar"
        :aria-label="`${title} actions`"
      >
        <slot name="actions" />
      </div>
    </div>
    <div
      v-if="$slots.tabs"
      class="tor-detail-header-tabs"
    >
      <slot name="tabs" />
    </div>
  </header>
</template>

<style scoped>
.tor-detail-header {
  min-width: 0;
  margin-block-end: var(--tor-space-4);
}
/* THE TOP ROW: the back link at the left, the actions at the right (the
 * pane head's geometry, 44px minimum) */
.tor-detail-header-top {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2);
}
.tor-detail-header-spacer {
  flex: 1;
}
.tor-detail-header-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--tor-control-gap);
  min-width: 0;
}
.tor-detail-header-titlerow {
  padding: var(--tor-space-1) var(--tor-space-3);
  min-width: 0;
}
.tor-detail-header-text {
  min-width: 0;
}
/* THE DETAIL TITLE: level 1 at the page-title rule (xl/600/tight, the
 * Detail master's .title), WRAPPING whole; level 2 at the pane rule
 * (md/600), never larger than the page's h1. INLINE: the chips flow
 * after the title's last line, as the contract's "inline after the
 * title" reads; the heading's role is the element's, not its box */
.tor-detail-header-title {
  margin: 0;
  display: inline;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.tor-detail-header-l2 .tor-detail-header-title {
  font-size: var(--tor-text-md);
  letter-spacing: normal;
  line-height: 1.3;
}
/* THE INLINE CHIP'S GAP (the contract's): the id chip and the status
 * chip follow the title's last line, one step apart from the text and
 * from each other */
.tor-detail-header-id,
.tor-detail-header-status {
  margin-inline-start: var(--tor-space-2);
  vertical-align: middle;
}
.tor-detail-header-meta {
  margin-top: var(--tor-space-2);
  min-width: 0;
}
/* THE INLINE ACTIONS (level 2 without `back`): the title row is a grid,
 * the text and the meta in its first column and the actions in its
 * second, at the right of the title's line and over the meta's, their
 * top at the title line's top (the hand head's flex-start) */
.tor-detail-header-inline .tor-detail-header-titlerow {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  grid-template-areas:
    'text actions'
    'meta actions';
  column-gap: var(--tor-space-2);
  align-items: start;
}
.tor-detail-header-inline .tor-detail-header-text {
  grid-area: text;
}
.tor-detail-header-inline .tor-detail-header-meta {
  grid-area: meta;
}
.tor-detail-header-inline .tor-detail-header-actions {
  grid-area: actions;
  justify-self: end;
}
.tor-detail-header-tabs {
  margin-top: var(--tor-space-3);
  min-width: 0;
}
/* THE VERB RULE (TorPaneHeader's back link, the report's .rp-back) */
.tor-detail-header-verb {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 28px;
  padding: 2px 10px 2px 6px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  white-space: nowrap;
  text-decoration: none;
  cursor: pointer;
}
.tor-detail-header-verb:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tor-detail-header-backmark {
  color: var(--color-text-muted);
}
/* focus: the global :focus-visible outline (§5.1.7), no local ring */
@media (max-width: 640px) {
  .tor-detail-header-top {
    min-height: 40px;
    padding: 2px var(--tor-space-1);
    gap: var(--tor-space-1);
  }
}
</style>
