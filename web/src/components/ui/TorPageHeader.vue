<script setup lang="ts">
/**
 * TorPageHeader (add-ui-page-anatomy, task 1.1; design 2): THE page
 * header of the List, the Board and the Settings family. One `<header>`
 * with exactly one h1 at the page-title rule (--tor-text-xl / 600 /
 * --tor-tracking-tight; L27: no view copies the rule), the count line
 * under it ("7 test runs" through the one pluralize helper, then the
 * breakdown through TorMetaLine: the total first, design 5), the
 * primary action and the TorToolbarMore right-aligned in `actions`
 * (wrapping under the title below 1024), the description on one line
 * UNDER the title row.
 *
 * ONE ROW (simplify-phone-lists, R1): `oneRow` changes the form below
 * 1024 alone. The title and the actions share one wrapping row, the
 * actions at its right, and the count line stands under both across the
 * full width; actions that do not fit wrap under the title, still right
 * aligned. The count line takes no part in the fit (it has a line of its
 * own), so a count that changes while a list loads moves neither. One
 * DOM, so the form is CSS alone, as TorPaneHeader's compact form is: the
 * text block steps out of the layout (display: contents). From 1024 up
 * the prop changes nothing. Its one wearer is the Test runs list.
 *
 * THE ORDER (the opus UI review's F4): the description row is the
 * title row's SIBLING inside the header, never a line of the text
 * block. The row is align-items: flex-end, so whatever ends the text
 * block is what the actions bottom-align with: with the description
 * inside it, a page with a description dropped its actions onto the
 * description line (Milestones' "New milestone" sat under the "2
 * milestones" line). Now the count line ends the text block, the
 * actions sit on its line, and the description runs under both.
 *
 * CUT FROM the List master (TestRunsView.vue's .head / .title /
 * .subtitle / .actions, :1325 to :1343) and Milestones' three-line
 * description (D9: one line through the description slot).
 *
 * SLOTS. nav: above the title (the Board's tab strip). actions: the
 * primary action first, then TorToolbarMore; the SLOT brings the menu,
 * the header renders none of its own. description: one line,
 * ellipsized; when the text overflows (measured, never assumed: a
 * short description shows no trigger) a "?" trigger opens the whole
 * sentence in a TorPopover.
 *
 * SPACING BELOW: --tor-space-4, the List master's page gap
 * (TestRunsView.vue's .testruns). The header owns it: a page that
 * stacks its rows with a gap sets none between the header and the row
 * under it (the chapter says so).
 *
 * THE TITLE stays on one line and ellipsizes (the spec's phone
 * scenario); the full text rides `title` only while it is cut.
 */
import { computed, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { pluralize, type CountSpec } from '@/lib/plural'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./torPageHeader.types, where every language tool resolves it */
export type { MetaLineItem } from '@/components/ui/torPageHeader.types'

const props = withDefaults(
  defineProps<{
    title: string
    /** "7 test runs": the total, spelled through pluralize */
    count?: CountSpec
    /** the breakdown after the count ("2 open", "2 suggested"), or the page's own facts */
    meta?: MetaLineItem[]
    /** h1 by default (Lists, the Board, Settings); 2 changes the element only */
    level?: 1 | 2
    /** below 1024 the title and the actions share one row, the count under both */
    oneRow?: boolean
    /** the count is not read yet (openspec fix-loading-states, R2): the
     *  count line's place is held by one block of its own height. A
     *  count passed is drawn all the same: the host passes none until
     *  its read has answered */
    counting?: boolean
    /** no count because the first read FAILED: the line's place stays
     *  held, empty (no block), so the error state lands where the rows go */
    unread?: boolean
  }>(),
  { count: undefined, meta: undefined, level: 1, oneRow: false, counting: false, unread: false },
)

const descOpen = ref(false)

const present = (it: MetaLineItem): it is string | number => typeof it === 'number' || (typeof it === 'string' && it !== '')

/** the count line: the count first, then the meta facts, one separator
 *  law (TorMetaLine's: only between two present items) */
const countItems = computed<MetaLineItem[]>(() => {
  const items: MetaLineItem[] = []
  if (props.count) items.push(pluralize(props.count.n, props.count.noun))
  if (props.meta) items.push(...props.meta)
  return items
})
const hasCountLine = computed(() => countItems.value.some(present))

/** does the element's content overflow its box (an ellipsis is shown)?
 *  Measured on mount, on resize and when the content changes; jsdom
 *  reports 0 for both widths, so a test sets them on the prototype. */
function useTruncated(el: Ref<HTMLElement | null>) {
  const truncated = ref(false)
  let ro: ResizeObserver | undefined
  const measure = () => {
    const node = el.value
    if (node) truncated.value = node.scrollWidth - node.clientWidth > 1
  }
  watch(
    el,
    (node) => {
      ro?.disconnect()
      if (!node) return
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(() => measure())
        ro.observe(node)
        if (node.parentElement) ro.observe(node.parentElement)
      }
      measure()
    },
    { immediate: true, flush: 'post' },
  )
  onBeforeUnmount(() => ro?.disconnect())
  return truncated
}

const titleEl = ref<HTMLElement | null>(null)
const titleCut = useTruncated(titleEl)
const descEl = ref<HTMLElement | null>(null)
const descCut = useTruncated(descEl)
</script>

<template>
  <header
    class="tor-page-header"
    :class="{ 'is-one-row': oneRow }"
  >
    <div
      v-if="$slots.nav"
      class="tor-page-header-nav"
    >
      <slot name="nav" />
    </div>
    <div class="tor-page-header-row">
      <div class="tor-page-header-text">
        <component
          :is="level === 1 ? 'h1' : 'h2'"
          ref="titleEl"
          class="tor-page-header-title"
          :title="titleCut ? title : undefined"
        >
          {{ title }}
        </component>
        <!-- the held line has a name of its own: it is no count line -->
        <p
          v-if="(counting || unread) && !count"
          class="tor-page-header-count tor-page-header-counting"
          data-testid="tor-page-header-counting"
          aria-hidden="true"
        >
          &nbsp;<span
            v-if="!unread"
            class="tor-page-header-block tor-shimmer"
          />
        </p>
        <p
          v-else-if="hasCountLine"
          class="tor-page-header-count tor-nums"
          data-testid="tor-page-header-count"
        >
          <TorMetaLine :items="countItems" />
        </p>
      </div>
      <div
        v-if="$slots.actions"
        class="tor-page-header-actions"
        role="toolbar"
        :aria-label="`${title} toolbar`"
      >
        <slot name="actions" />
      </div>
    </div>
    <!-- THE DESCRIPTION ROW: the title row's sibling (the text block
         ends on the count line, so the actions bottom-align with it) -->
    <div
      v-if="$slots.description"
      class="tor-page-header-descrow"
    >
      <span
        ref="descEl"
        class="tor-page-header-desc"
      ><slot name="description" /></span>
      <!-- THE HOST passes the engine's shift AND caps its content first
           (fix-phone-tier-report-and-picker-defects, item 5; the design-system
           mobile panel widths law): as wide as the viewport at 390 ([-12,
           378]), the shift alone would move the overhang to the other edge
           ([8, 398], the page widened); the cap on the content's own rule
           (the card grammar, 92vw, ungated) caps the panel and the shift
           keeps it at the gutter ([19, 378]) -->
      <TorPopover
        v-if="descCut"
        v-model:open="descOpen"
        kind="dialog"
        label="Description"
        placement="bottom-start"
        shift-into-view
      >
        <template #trigger="{ props: tp }">
          <button
            v-bind="tp"
            type="button"
            class="tor-page-header-more tor-hit tor-hit-square"
            aria-label="Show the full description"
            data-testid="tor-page-header-desc-more"
          >
            <TorIcon
              name="help"
              :size="14"
            />
          </button>
        </template>
        <p class="tor-page-header-desc-full">
          <slot name="description" />
        </p>
      </TorPopover>
    </div>
  </header>
</template>

<style scoped>
.tor-page-header {
  min-width: 0;
  margin-block-end: var(--tor-space-4);
}
/* the nav row (the Board's tab strip): above the title, its own gap */
.tor-page-header-nav {
  margin-block-end: var(--tor-space-3);
}
/* the title row: the text block and the actions cluster; flex-end, so
 * the actions bottom-align with the count line (the text block's last
 * line). The description row is OUTSIDE the row (its sibling), so a
 * description never becomes the line the actions hang from */
.tor-page-header-row {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--tor-space-4);
  flex-wrap: wrap;
}
.tor-page-header-text {
  flex: 1 1 auto;
  min-width: 0;
  max-width: 100%;
}
/* THE PAGE-TITLE RULE (L27's one source outside the master): the List
 * master's .title, verbatim */
.tor-page-header-title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the count line: sm on secondary with tabular figures (the spec's
 * letter; TorMetaLine paints the same rule on its items) */
.tor-page-header-count {
  margin: 2px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* the held count line: the line's own box (the text's line height), the
 * block inside it */
.tor-page-header-block {
  display: inline-block;
  width: 12ch;
  height: 10px;
  border-radius: var(--tor-radius-control);
}
/* the description: ONE line at a readable measure under the title row,
 * the header's full width; the rest behind the "?" trigger (measured) */
.tor-page-header-descrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  margin-top: var(--tor-space-1);
  min-width: 0;
}
.tor-page-header-desc {
  flex: 0 1 auto;
  min-width: 0;
  max-width: 72ch;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* THE CAP (fix-phone-tier-report-and-picker-defects, item 5; the
 * design-system mobile panel widths law: a panel without a content-sized
 * grammar spans at least 90vw at the <=640 tier — 92vw is the landed
 * width — and a host whose content is as wide as the viewport caps it
 * FIRST, for the shift alone moves the overhang to the other edge): the
 * New-dashboard form's own arithmetic — 92vw less the card's chrome (the
 * card's padding twice and its border twice, 26px), so the PANEL is the
 * 92vw and the shift keeps it at the 8px gutter. UNGATED, on this rule:
 * the cap is the NARROWER of the two widths wherever the landed pair
 * applied it — the measure here is 480px (60ch at the popover's text
 * size), under the 562.8 the cap reaches at the 640 line, so below the
 * line both forms give the cap (92vw − 26 crosses the measure at 550:
 * the cap below it, the measure from it up) and from the line up both
 * give the measure; measured with long content at 390, 615, 616, 640
 * and 1440, the box identical before and after (fix round 1, the UI
 * review's F1: the primitive keeps the house's one line; the New-dashboard
 * form needs its own tier because its tier's width is the WIDER one). */
.tor-page-header-desc-full {
  margin: 0;
  max-width: min(60ch, calc(92vw - 2 * var(--tor-space-3) - 2px));
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
/* the "?" trigger: the quiet 26px ghost of the toolbar's more button
 * (TorToolbarMore's .tmore-btn geometry) */
.tor-page-header-more {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 26px;
  height: 26px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.tor-page-header-more:hover,
.tor-page-header-more:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the actions: one cluster at the control gap, the primary first, then
 * the more menu (the slot's order); never wrapping on its own at the
 * wide tiers (the List master's B0R2 law) */
.tor-page-header-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--tor-control-gap);
  flex: 0 0 auto;
  flex-wrap: nowrap;
}
/* BELOW 1024 the actions sit UNDER the title, right-aligned, and the
 * title keeps its whole line (the spec's phone scenario); the
 * description row follows the whole row there (under the actions). The
 * column never wraps: a wrapping column sizes its line by the content's
 * max-content width and the text block would overflow the row */
@media (max-width: 1023px) {
  .tor-page-header-row {
    flex-direction: column;
    align-items: stretch;
    flex-wrap: nowrap;
  }
  .tor-page-header-actions {
    flex-wrap: wrap;
  }
  /* ONE ROW (simplify-phone-lists, R1): the title and the actions on one
   * wrapping row, the count under both. The title's basis is its own text
   * and it may shrink to the row (the ellipsis); actions that do not fit
   * beside it take the next line, and wrap among themselves when they are
   * wider than the row */
  .is-one-row .tor-page-header-row {
    flex-direction: row;
    flex-wrap: wrap;
    align-items: center;
    column-gap: var(--tor-space-2);
    row-gap: var(--tor-space-1);
  }
  .is-one-row .tor-page-header-text {
    display: contents;
  }
  .is-one-row .tor-page-header-title {
    flex: 0 1 auto;
    min-width: 0;
  }
  .is-one-row .tor-page-header-actions {
    order: 1;
    flex: 0 1 auto;
    min-width: 0;
    margin-left: auto;
  }
  .is-one-row .tor-page-header-count {
    order: 2;
    flex: 0 0 100%;
    margin: 0;
  }
}
</style>
