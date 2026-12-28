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
 * BELOW 1024, ONE WRAPPING ROW at level 1 (openspec
 * unify-defects-runs-anatomy, Q3): the h1 first, then the top row's
 * parts at its right in their order (the back link, `nav`, the live
 * dot, `actions`); the top row, as one cluster, wraps under the title
 * right-aligned when it does not fit beside it (as TorPageHeader's
 * actions do), and the count line renders under that row, spanning its
 * width. The separate top row renders from 1024 up only. The DOM is one
 * for both tiers (the rule is CSS: the wrappers turn to `display:
 * contents` and their children order themselves), so the report, Cases,
 * Defects and the three compare views move together through this one
 * rule. Level 2 is unchanged.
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
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
import { pluralize, type CountSpec } from '@/lib/plural'

const props = defineProps<{
  /** an EMPTY title renders no title element (the count line and the top
   *  row render as they do): the report's Defects tab, where the tab is
   *  the title */
  title: string
  /** 1: the left pane, the page h1; 2: the right pane or a Settings topic, an h2 at the same size */
  level: 1 | 2
  /** the title's size (openspec unify-defects-runs-look, Q1 (a), RULED by
   *  the owner's word of 2026-12-07): `md` (the default: the pane's own
   *  rule, every host but one) or `xl`, at level 1 the page h1's rule
   *  (TorPageHeader's: --tor-text-xl / 600 / tight, one line, an
   *  ellipsis), the List's own size, for a Workspace member whose head
   *  must read beside the List's (Defects). Level 2 ignores it: an h2 is
   *  never larger than the level-1 title */
  size?: 'md' | 'xl'
  /** "42 test cases": level 2 never repeats level 1's count */
  count?: CountSpec
  /** the count is not read yet (openspec fix-loading-states, R2): the
   *  count line's place is held by one block of its own height. A count
   *  passed is drawn all the same: the host passes none until its read
   *  has answered */
  counting?: boolean
  /** no count because the first read FAILED: the line's place stays
   *  held, empty (no block), so the error state lands where the rows go */
  unread?: boolean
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
const held = computed(() => (!!props.counting || !!props.unread) && !props.count)
const hasCountLine = computed(() => !held.value && countItems.value.some(present))

/** the top row holds the back link, the verb and the controls; at
 *  level 1 the live dot rides it too (the master's form), at level 2
 *  the dot sits in the title row so the header stays the one row */
const hasTop = computed(() => Boolean(props.back || slots.nav || slots.actions))
const topRenders = computed(() => hasTop.value || (props.live && props.level === 1))
const inlineLive = computed(() => Boolean(props.live && props.level === 2 && !hasTop.value))
/** the page h1's size: level 1 only (level 2 never outgrows level 1) */
const xl = computed(() => props.size === 'xl' && props.level === 1)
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
          v-if="title"
          :class="{ 'has-count': hasCountLine || held, 'tor-pane-header-title-xl': xl }"
          :title="title"
        >
          {{ title }}
        </component>
        <!-- the held line has a name of its own: it is no count line -->
        <p
          v-if="held"
          class="tor-pane-header-count"
          data-testid="tor-pane-header-counting"
          aria-hidden="true"
        >
          &nbsp;<span
            v-if="!unread"
            class="tor-pane-header-block tor-shimmer"
          />
        </p>
        <p
          v-else-if="hasCountLine"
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
/* `size="xl"` at level 1 (openspec unify-defects-runs-look, Q1 (a)): the
 * page h1's rule, TorPageHeader's verbatim: --tor-text-xl / 600 / tight,
 * ONE line, an ellipsis. One class heavier than the base rule, so it
 * holds at every tier; level 2 never wears it (the template guards) */
.tor-pane-header-title.tor-pane-header-title-xl {
  display: block;
  font-size: var(--tor-text-xl);
  letter-spacing: var(--tor-tracking-tight);
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow-wrap: normal;
  -webkit-line-clamp: unset;
}
/* the count line: sm on secondary, tabular figures; the master's 3px
 * under it (the report's .rp-sub) */
.tor-pane-header-count {
  margin: 0 0 3px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* the held count line: the line's own box, the block inside it */
.tor-pane-header-block {
  display: inline-block;
  width: 12ch;
  height: 10px;
  border-radius: var(--tor-radius-control);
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
/* THE ACTIONS ARE NEVER THE PART THAT IS CUT (openspec improve-run-view
 * R2): from 1024 up a level-1 head's actions cluster keeps its full width
 * and ends inside the header's box. When the top row has too little room
 * the nav gives way, never the menu */
@media (min-width: 1024px) {
  .tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-actions {
    flex: none;
  }
}
/* BELOW 1024, ONE WRAPPING ROW at level 1 (openspec
 * unify-defects-runs-anatomy, Q3): the header is a wrapping flex row;
 * the two wrappers turn to display: contents so the h1, the top row and
 * the count line are its items. The h1 leads (order 0) and may shrink
 * (it clamps at two lines); the top row follows as ONE cluster at the
 * right (order 1, margin-left auto) and wraps under the title
 * right-aligned when it does not fit (its own parts wrap inside it the
 * same way); the count line is last and spans the row (order 2, basis
 * 100%). After the compact block on purpose, one class heavier, so it
 * holds at 640 and below too; the inset postures keep their letter on
 * the header itself (the wrappers carry no box to pad any more) */
@media (max-width: 1023px) {
  .tor-pane-header:not(.tor-pane-header-l2) {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    column-gap: var(--tor-space-2);
    row-gap: var(--tor-space-1);
    padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2);
  }
  .tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-titlerow,
  .tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-text {
    display: contents;
  }
  .tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-title {
    order: 0;
    flex: 0 1 auto;
    min-width: 0;
    margin: 0;
  }
  .tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-top {
    order: 1;
    margin-left: auto;
    min-width: 0;
    min-height: 0;
    padding: 0;
    flex-wrap: wrap;
    justify-content: flex-end;
  }
  .tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-count {
    order: 2;
    flex: 0 0 100%;
    margin: 0;
  }
  .tor-pane-header.tor-pane-header-inset-edge:not(.tor-pane-header-l2) {
    padding-inline: 0;
  }
  .tor-pane-header.tor-pane-header-inset-none:not(.tor-pane-header-l2) {
    padding: 0;
  }
}

/* unify-defects-runs-anatomy, P6: on a coarse pointer the one row's
 * .tor-hit controls draw 44px bands, 6px past a 32px control (8px past a
 * 28px verb, which the row centres 2px lower); at the 4px top padding the
 * shell's top bar above the pane covers the band's top, so below 1024 the
 * row takes 6px there. Fine pointers keep 4px */
@media (max-width: 1023px) and (pointer: coarse) {
  .tor-pane-header:not(.tor-pane-header-l2):not(.tor-pane-header-inset-none) {
    padding-top: var(--tor-space-1-5);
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
