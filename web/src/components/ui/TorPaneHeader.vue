<script setup lang="ts">
/**
 * TorPaneHeader (add-ui-page-anatomy, task 1.1; design 2): the
 * Workspace's pane head, and the Settings family's topic heading at
 * level 2. The title rule is --tor-text-md / 600 / 1.3 on BOTH levels
 * (the fix-one-shell D3 ruling): level 1 is the page h1, level 2 an h2
 * of the same size, never larger.
 *
 * TWO ROWS AT LEVEL 1, the master's form (the report's rp-headrow over
 * rp-titleblock, TestRunReportView.vue:3265 and :3414; Cases' headrow
 * over titleblock, CasesView.vue:884 and :1000): the TOP row holds the
 * back link and `nav` at the left, a spacer, the one TorLiveDot and
 * `actions` at the right; the TITLE row beneath holds the h1 with its
 * count and meta. An empty nav renders nothing, so a pane with no back
 * link and no verb leads with nothing (Defects). At level 2 the header
 * is the one title row: a top row renders only for a back link, a verb
 * or actions, and a live dot at level 2 sits in the title row (the one
 * row stays one).
 *
 * THE COUNT LINE: the count through pluralize, then the `meta` facts
 * through TorMetaLine ("4 defects · 2 open · 2 suggested", design 5;
 * the contract's rows read "the h1 with its count and meta", so `meta`
 * rides here as it does on TorPageHeader). Level 2 never repeats level
 * 1's count: the host's law.
 *
 * THE INSET (`inset`, task 5; the opus UI review of lane F's round 1,
 * R1: three hosts compensated the title row's 12px): `pane` (the
 * default) is the masters' 4 above, 12 at the sides, 8 below, meeting
 * the list rows' inset in a flush pane; `edge` drops the 12 at the sides
 * so the head sits at its container's content edge, its block rhythm kept
 * (a pane with a gutter of its own: the Defects overview, which hung the
 * head into its pane's gutter by that padding); `none` drops all of it
 * (a container that supplies the gutter and the spacing itself: a card's
 * topic head, the Settings topics, which zeroed the title row through
 * :deep). The three are the tree's three postures; each host keeps its
 * pixels.
 *
 * THE VERB: the back link and the nav slot's verb buttons wear one
 * rule (the report's .rp-back: secondary, sm/500, a 28px minimum). A
 * host verb adds `class="tor-pane-header-verb"` to its button; the
 * back link is the primitive's own element.
 *
 * The surface's chrome (a raised background, the rule under the head
 * the report paints because its list scrolls under it) is the HOST's:
 * the primitive owns the type rule and the two rows' geometry.
 */
import { computed, useSlots } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import type { MetaLineItem } from '@/components/ui/TorPageHeader.vue'
import { pluralize, type CountSpec } from '@/lib/plural'

const props = defineProps<{
  title: string
  /** 1: the left pane, the page h1; 2: the right pane or a Settings topic, an h2 at the same size */
  level: 1 | 2
  /** "42 test cases": level 2 never repeats level 1's count */
  count?: CountSpec
  /** the breakdown after the count ("2 open", "2 suggested") */
  meta?: MetaLineItem[]
  /** "‹ Run report": a RouterLink leading the top row */
  back?: { label: string; to: RouteLocationRaw }
  /** the one TorLiveDot (spring pulse) before the actions */
  live?: boolean
  /** the inset the rows carry: `pane` the masters' 4/12/8 (meets the list
   *  rows' inset); `edge` none at the sides, the block rhythm kept (a pane
   *  with a gutter of its own); `none` no inset at all (a container that
   *  supplies the gutter and the spacing: a card's topic head) */
  inset?: 'pane' | 'edge' | 'none'
}>()

const slots = useSlots()

const present = (it: MetaLineItem): it is string | number => typeof it === 'number' || (typeof it === 'string' && it !== '')

const countItems = computed<MetaLineItem[]>(() => {
  const items: MetaLineItem[] = []
  if (props.count) items.push(pluralize(props.count.n, props.count.noun))
  if (props.meta) items.push(...props.meta)
  return items
})
const hasCountLine = computed(() => countItems.value.some(present))

/** the top row holds the back link, the verb and the controls; at
 *  level 1 the live dot rides it too (the master's form), at level 2
 *  the dot sits in the title row so the header stays the one row */
const hasTop = computed(() => Boolean(props.back || slots.nav || slots.actions))
const topRenders = computed(() => hasTop.value || (props.live && props.level === 1))
const inlineLive = computed(() => Boolean(props.live && props.level === 2 && !hasTop.value))
</script>

<template>
  <header
    class="tor-pane-header"
    :class="{
      'tor-pane-header-l2': level === 2,
      'tor-pane-header-inset-edge': inset === 'edge',
      'tor-pane-header-inset-none': inset === 'none',
    }"
  >
    <div
      v-if="topRenders"
      class="tor-pane-header-top"
    >
      <RouterLink
        v-if="back"
        :to="back.to"
        class="tor-pane-header-verb tor-hit"
        :aria-label="`Back to ${back.label}`"
      >
        <span
          class="tor-pane-header-backmark"
          aria-hidden="true"
        >‹</span>
        <span>{{ back.label }}</span>
      </RouterLink>
      <div
        v-if="$slots.nav"
        class="tor-pane-header-nav"
      >
        <slot name="nav" />
      </div>
      <span class="tor-pane-header-spacer" />
      <TorLiveDot
        v-if="live"
        state="live"
      />
      <div
        v-if="$slots.actions"
        class="tor-pane-header-actions"
      >
        <slot name="actions" />
      </div>
    </div>
    <div
      class="tor-pane-header-titlerow"
      :class="{ 'has-inline-live': inlineLive }"
    >
      <div class="tor-pane-header-text">
        <component
          :is="level === 1 ? 'h1' : 'h2'"
          class="tor-pane-header-title"
          :class="{ 'has-count': hasCountLine }"
          :title="title"
        >
          {{ title }}
        </component>
        <p
          v-if="hasCountLine"
          class="tor-pane-header-count tor-nums"
          data-testid="tor-pane-header-count"
        >
          <TorMetaLine :items="countItems" />
        </p>
      </div>
      <TorLiveDot
        v-if="inlineLive"
        state="live"
      />
    </div>
  </header>
</template>

<style scoped>
.tor-pane-header {
  min-width: 0;
}
/* THE TOP ROW: the master's headrow (44px minimum, 4/8 padding) */
.tor-pane-header-top {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2);
}
.tor-pane-header-nav {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
  min-width: 0;
}
.tor-pane-header-spacer {
  flex: 1;
}
/* the actions cluster: the live dot, then the slot's controls, at most
 * one TorToolbarMore among them (L33) */
.tor-pane-header-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--tor-space-1);
  min-width: 0;
}
/* THE TITLE ROW: the master's titleblock (4/12/8); with the level-2
 * inline live dot it is a row: the text block, then the dot */
.tor-pane-header-titlerow {
  padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2);
  min-width: 0;
}
.tor-pane-header-titlerow.has-inline-live {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.tor-pane-header-text {
  min-width: 0;
}
/* THE PANE TITLE RULE (L27's one source): the report's .rp-title,
 * verbatim: md/600/1.3, two lines at most */
.tor-pane-header-title {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow: hidden;
  overflow-wrap: anywhere;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.tor-pane-header-title.has-count {
  margin-bottom: 4px;
}
/* the count line: sm on secondary, tabular figures; the master's 3px
 * under it (the report's .rp-sub) */
.tor-pane-header-count {
  margin: 0 0 3px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* THE VERB RULE (the report's .rp-back): the back link, and any nav
 * verb a host marks with the class */
.tor-pane-header-verb,
.tor-pane-header-nav :deep(.tor-pane-header-verb) {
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
.tor-pane-header-verb:hover,
.tor-pane-header-nav :deep(.tor-pane-header-verb:hover) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the back mark: the single left angle the copy ruling names ("‹ Run
 * report"); a glyph, never a typed arrow */
.tor-pane-header-backmark {
  color: var(--color-text-muted);
}
/* focus: the global :focus-visible outline (§5.1.7), no local ring */
/* THE COMPACT TIER (the master's 640 block: Cases' headrow diets to
 * 40px with a 2/4 padding and a 4px gap) */
@media (max-width: 640px) {
  .tor-pane-header-top {
    min-height: 40px;
    padding: 2px var(--tor-space-1);
    gap: var(--tor-space-1);
  }
}
/* THE INSET (`inset`): `pane` is the masters' 4/12/8 above; `edge` drops
 * the 12 at the sides (the head at its container's content edge, its
 * block rhythm kept); `none` drops all of it (the host's container
 * supplies the gutter and the spacing). After the compact block on
 * purpose, and one class heavier, so each holds at every tier */
.tor-pane-header.tor-pane-header-inset-edge .tor-pane-header-top,
.tor-pane-header.tor-pane-header-inset-edge .tor-pane-header-titlerow {
  padding-inline: 0;
}
.tor-pane-header.tor-pane-header-inset-none .tor-pane-header-top,
.tor-pane-header.tor-pane-header-inset-none .tor-pane-header-titlerow {
  padding: 0;
}
</style>
