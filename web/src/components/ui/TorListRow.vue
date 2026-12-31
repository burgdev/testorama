<script setup lang="ts">
/**
 * TorListRow (add-ui-page-anatomy, task 1.1; design 2): THE row of the
 * List and the Workspace, a SLOT CONTAINER with no fixed order and no
 * fixed line form. Six named slots (status, id, title, meta, counts,
 * actions); the host decides which render, in what order, and on which
 * of the row's lines, through `lines`: the recipe, one or two arrays of
 * slot names in VISUAL order (the binding the chapter names).
 *
 *   no recipe            one line, the canonical order
 *   [[a, b], [c]]        two lines: a then b on line 1, c on line 2
 *   a slot left out      follows the named ones on line 1 (nothing
 *                        silently drops; the chapter says so)
 *
 * THE TWO HEIGHTS (stated so a virtualized host passes the tier's value
 * as useVirtualList's estimate): the ONE-LINE height, --tor-row-height
 * (34 at the root, 32 inside .tor-type-v1), for `as="tr"` in a List
 * table at 1024 and up (dense reads the compact height token when the
 * ladder grows one; today it has none, so dense reads the same; under a
 * coarse pointer the table row stands 45, the floor's own arithmetic); the
 * TWO-LINE height, a 36px floor with a measured pitch of 38px: the
 * List tables' narrow forms (Test runs' and Milestones', with
 * `separated`; the case row wore it in lane A2's round 0 and moved to
 * the hang). A taller two-line row is the `tall` variant (52px, 44px at
 * 640 and below: the defect row's, RegistryRow.vue:577 and :880, the
 * owner's ask 9), never a min-height in the host file (L30's CSS arm).
 * THE TWO COMBINE: a tall hanging row reads the TALL floor (52, 44 at
 * 640 and below) with the hang's lead column and inset, since the tall
 * rules follow the hang's (task 5, the A2 code review's item 2: the
 * combination was unspecified and silently read 38).
 *
 * THE TIER SWITCH IS THE LIST TABLES' ONLY: below 1024 a List table's
 * body renders as the two-line `as="li"` form with hairline
 * separators (`separated`); a Workspace row never switches, its line
 * form being its host's. `as="tr"` renders the named slots as td
 * cells in the recipe's order, or the host's own cells verbatim when
 * the default slot is used (a table's columns exceed six names).
 *
 * `href` makes the row the link (a stretched RouterLink over the row;
 * ids inside are action="none", the host's law): the parts stay the
 * row's content, the link its name. `selected` wears the shared
 * .tor-row-on band and the 2px inset accent in --tor-row-accent (the
 * host sets the accent per row, in its status colour).
 *
 * THE HANG (`hang`, fix round 1 of the anatomy's lane A2, the master's
 * ruling; optional, off by default, no existing row changes): a two-line
 * row whose first line leads with parts BEFORE the title (the case row:
 * the status and the index) may hang those parts in a LEAD column that
 * spans both lines, so line 2 starts at the title's x and the lead reads
 * as one column down the list, each second line under its own name
 * (the before's hand row had this geometry; the plain form starts line
 * 2 flush with the row, and a fn: line there reads as the next row's).
 * The hanging row wears the chapter's two-line geometry WITH ITS AIR
 * BETWEEN ROWS: the 38px floor, and a --tor-space-1 inset above and below
 * the lines, so a row's second line sits nearer its own title than the
 * next row's. A recipe whose title leads line 1, or that has no title
 * on line 1, has nothing to hang and renders the plain form. A LEAD
 * SLOT THE HOST DOES NOT PROVIDE hangs nothing (task 5, the A2 code
 * review's item 1: the lead rendered an empty part, a stray 4px, for a
 * slot left out; the lines' guard is the lead's too), and a lead of no
 * provided part is no lead: the row renders the plain form.
 *
 * A11Y: the row's accessible name separates its parts: each part is
 * its own element and the root is labelled by the parts in VISUAL
 * order (the registry's treeitem law, structural; aria-labelledby reads
 * the id order, so the hang's lead wrapper changes nothing in the name);
 * `actions` is left out of the name (a verb is not a fact). Hover is
 * background only, no zebra. The meta and id slots read --tor-text-min
 * (the content floor).
 */
import { computed, useId, useSlots } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./torListRow.types, where every language tool resolves it */
export type { TorListRowSlot } from '@/components/ui/torListRow.types'

/** the canonical order (the one line when no recipe is given) */
const CANON: readonly TorListRowSlot[] = ['status', 'id', 'title', 'meta', 'counts', 'actions']

const props = withDefaults(
  defineProps<{
    /** the shared .tor-row-on band and the 2px inset accent */
    selected?: boolean
    /** the row is the link (li form): a stretched RouterLink over the row */
    href?: RouteLocationRaw
    /** the compact height when the ladder grows one; today the same height */
    dense?: boolean
    /** li by default; tr renders the slots as td cells */
    as?: 'li' | 'tr'
    /** the recipe: one or two lines of slot names, in visual order */
    lines?: readonly (readonly TorListRowSlot[])[]
    /** default: the 36px two-line floor (the List tables' narrow forms); tall: the defect row's (52 / 44 at 640), over the hang's floor too when both are set */
    variant?: 'default' | 'tall'
    /** the narrow List form's hairline between rows (border-subtle) */
    separated?: boolean
    /** two-line rows: the parts line 1 places before the title hang in a
     *  lead column spanning both lines (line 2 starts at the title's x) */
    hang?: boolean
  }>(),
  { selected: false, href: undefined, dense: false, as: 'li', lines: undefined, variant: 'default', separated: false, hang: false },
)

const slots = useSlots()
const uid = useId()

/** the recipe, resolved: one or two lines, the host's order; a slot the
 *  recipe leaves out but the host provides follows on line 1 */
const recipe = computed<readonly (readonly TorListRowSlot[])[]>(() => {
  const given = (props.lines ?? []).filter((l) => l.length > 0).slice(0, 2).map((l) => [...l])
  const base = given.length ? given : [[...CANON]]
  const placed = new Set(base.flat())
  const left = CANON.filter((s) => !placed.has(s) && slots[s])
  if (left.length) base[0] = [...base[0]!, ...left]
  return base
})

const twoLine = computed(() => props.as === 'li' && recipe.value.length > 1)

/** THE HANG's lead: line 1's parts before the title, when the row hangs
 *  and is two-line; empty (the plain form) when the title leads line 1
 *  or is not on it at all, or when nothing precedes it */
const lead = computed<readonly TorListRowSlot[]>(() => {
  if (!props.hang || !twoLine.value) return []
  const first = recipe.value[0]!
  const at = first.indexOf('title')
  // only the parts the host provides hang: a slot left out is no part
  // (no empty element, no gap in the lead column)
  return at > 0 ? first.slice(0, at).filter((s) => slots[s]) : []
})
/** the title's place on line 1 (the lead is everything before it) */
const titleAt = computed(() => recipe.value[0]!.indexOf('title'))
/** line 1 without the lead (the hanging form's first grid row): from the
 *  title on, so a lead slot the host left out is not carried back in */
const leadless = computed<readonly TorListRowSlot[]>(() =>
  lead.value.length ? recipe.value[0]!.slice(titleAt.value) : recipe.value[0]!,
)

/** the lines as rendered: the hanging form's first line is line 1
 *  without its lead (the lead is its own grid column); the plain form
 *  renders the recipe as it is */
const renderedLines = computed<readonly (readonly TorListRowSlot[])[]>(() =>
  lead.value.length ? [leadless.value, ...recipe.value.slice(1)] : recipe.value,
)

/** the tr form: one row of cells, every provided slot in the recipe's order */
const cells = computed(() => {
  const seen = new Set<TorListRowSlot>()
  const out: TorListRowSlot[] = []
  for (const s of recipe.value.flat()) {
    if (!seen.has(s) && slots[s]) {
      seen.add(s)
      out.push(s)
    }
  }
  return out
})

const partId = (s: TorListRowSlot) => `tor-row-${uid}-${s}`

/** the accessible name: the parts in VISUAL order, the actions left out */
const labelledby = computed(() =>
  recipe.value
    .flat()
    .filter((s) => s !== 'actions' && slots[s])
    .map(partId)
    .join(' '),
)

const cls = computed(() => ({
  'tor-row-on': props.selected,
  'tor-list-row-tr': props.as === 'tr',
  'is-dense': props.dense,
  'is-two-line': twoLine.value,
  'tor-list-row-tall': props.variant === 'tall',
  'tor-list-row-sep': props.separated,
  'tor-list-row-hang': lead.value.length > 0,
}))
</script>

<template>
  <li
    v-if="as === 'li'"
    class="tor-list-row tor-ring-inset"
    :class="cls"
    :aria-labelledby="labelledby || undefined"
  >
    <RouterLink
      v-if="href"
      :to="href"
      class="tor-list-row-link"
      :aria-labelledby="labelledby || undefined"
    />
    <!-- THE HANG's lead: line 1's parts before the title, one column
         spanning both lines (the hanging form only) -->
    <span
      v-if="lead.length > 0"
      class="tor-list-row-lead"
    >
      <span
        v-for="name in lead"
        :id="partId(name)"
        :key="name"
        class="tor-list-row-part"
        :class="`tor-list-row-${name}`"
      ><slot :name="name" /></span>
    </span>
    <div
      v-for="(line, li) in renderedLines"
      :key="li"
      class="tor-list-row-line"
    >
      <template
        v-for="name in line"
        :key="name"
      >
        <span
          v-if="$slots[name]"
          :id="partId(name)"
          class="tor-list-row-part"
          :class="`tor-list-row-${name}`"
        ><slot :name="name" /></span>
      </template>
    </div>
  </li>
  <tr
    v-else
    class="tor-list-row"
    :class="cls"
  >
    <slot v-if="$slots.default" />
    <template v-else>
      <td
        v-for="name in cells"
        :key="name"
        class="tor-list-row-cell"
        :class="`tor-list-row-${name}`"
      >
        <slot :name="name" />
      </td>
    </template>
  </tr>
</template>

<style scoped>
/* THE ROW BOX: a column of lines (one line is a column of one), the
 * Cases row's padding (0 12px 0 8px) and 6px gap */
.tor-list-row {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 2px;
  min-height: var(--tor-row-height);
  padding: 0 var(--tor-space-3) 0 var(--tor-space-2);
  min-width: 0;
  list-style: none;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  /* the two lines read the table's leading (the Cases row's pitch): with
   * the body's 1.45 the two-line row measures 41, not the master's 38 */
  line-height: var(--tor-lh-table);
}
/* hover = background only, no zebra (the registry's hover token); the
 * selected band and its hover are base.css's .tor-row-on, and win */
.tor-list-row:hover {
  background: var(--color-row-bg-hover);
}
/* THE TWO-LINE HEIGHT: the 36px floor (the List tables' narrow forms) */
.tor-list-row.is-two-line {
  min-height: 36px;
}
/* the narrow List form's hairline between rows; the first row of a
 * list wears none */
.tor-list-row.tor-list-row-sep {
  border-top: 1px solid var(--color-border-subtle);
}
.tor-list-row.tor-list-row-sep:first-child {
  border-top: 0;
}
/* THE HANG (`hang`, optional): the row becomes a two-column grid, the
 * LEAD (line 1's parts before the title) in the first column spanning
 * both lines and each line in the second, so line 2 starts at the
 * title's x. The hanging row is the chapter's two-line geometry with
 * its air BETWEEN rows: the 38px floor and a --tor-space-1 inset above
 * and below the lines, so a row's second line sits nearer its own title
 * than the next row's. The plain form is unchanged (36px floor, no
 * inset): every other row renders as it did */
.tor-list-row-hang.is-two-line {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  grid-auto-rows: min-content;
  align-items: center;
  align-content: center;
  column-gap: 6px;
  row-gap: 2px;
  min-height: 38px;
  padding-top: var(--tor-space-1);
  padding-bottom: var(--tor-space-1);
}
/* THE TALL VARIANT: the defect row's two lines (52px; 44px at 640 and
 * below, the owner's ask 9), a primitive-owned height, never the
 * host's min-height. AFTER the hang's rule on purpose: equal
 * specificity, so a tall HANGING row reads the tall floor (the taller
 * one wins) and keeps the hang's lead column and inset */
.tor-list-row.tor-list-row-tall {
  min-height: 52px;
}
.tor-list-row-lead {
  grid-column: 1;
  grid-row: 1 / span 2;
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
  min-width: 0;
}
.tor-list-row-hang > .tor-list-row-line {
  grid-column: 2;
}
.tor-list-row-line {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.tor-list-row-part {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
  flex: none;
  min-width: 0;
}
/* the title takes the rest of its line and ellipsizes; the host may
 * clip its front instead (the defect row's rtl pair) in its own slot */
.tor-list-row-title {
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* META and ID read the content floor (the contract's letter) */
.tor-list-row-id,
.tor-list-row-meta {
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
.tor-list-row-meta {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the counts and the actions end the line; the verb sits above the
 * stretched link so it stays its own control */
.tor-list-row-counts {
  margin-left: auto;
}
.tor-list-row-actions {
  margin-left: auto;
  position: relative;
  z-index: 1;
}
.tor-list-row-counts + .tor-list-row-actions {
  margin-left: 0;
}
/* THE STRETCHED LINK: the row is the link; the box paints nothing, the
 * global focus ring draws around the row */
.tor-list-row-link {
  position: absolute;
  inset: 0;
}
/* THE ONE-LINE HEIGHT: `as="tr"` in a List table at 1024 and up reads
 * --tor-row-height (34 at the root, 32 inside .tor-type-v1); dense
 * reads the compact height token when the ladder grows one, and the
 * same height until then (the contract's own else) */
.tor-list-row-tr,
.tor-list-row-tr.is-dense {
  display: table-row;
  height: var(--tor-row-height);
  min-height: 0;
  padding: 0;
  gap: 0;
  list-style: none;
}
.tor-list-row-cell {
  padding: 0 var(--tor-space-2);
  vertical-align: middle;
}
.tor-list-row-cell.tor-list-row-id,
.tor-list-row-cell.tor-list-row-meta {
  font-size: var(--tor-text-min);
}
@media (max-width: 640px) {
  /* the compact tall row: the tighter INLINE inset only (its block inset
   * is none today, and a hanging row keeps its air above and below) */
  .tor-list-row.tor-list-row-tall {
    min-height: 44px;
    padding-inline: var(--tor-space-2);
  }
}
/* THE ROW THAT IS A CONTROL STANDS 44 under a coarse pointer (openspec
 * fix-touch-floors R7), by the share its stretched link gets: the box is
 * 45, one more than the floor, because a row wears a 1px hairline (this
 * primitive's `separated`, or its host's own) and the link starts inside
 * it. The tall variant keeps its own floors. THE TABLE ROW STANDS 45 TOO
 * (openspec fix-touch-floors-rest, lot 5): the wide tables' rows on Test
 * runs, Projects, Storage and Defects, whose links answered 19 and whose
 * controls hung past the 34 px row; the cells are real table cells, so a
 * row still grows to its tallest content */
@media (pointer: coarse) {
  .tor-list-row:not(.tor-list-row-tall):not(.tor-list-row-tr) {
    min-height: 45px;
  }
  .tor-list-row-tr,
  .tor-list-row-tr.is-dense {
    height: 45px;
  }
}
</style>
