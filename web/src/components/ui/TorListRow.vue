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
 * ladder grows one; today it has none, so dense reads the same); the
 * TWO-LINE height, a 36px floor with a measured pitch of 38px, the
 * Cases row's geometry (CasesView.vue:1910, :402, :406). A taller
 * two-line row is the `tall` variant (52px, 44px at 640 and below: the
 * defect row's, RegistryRow.vue:577 and :880, the owner's ask 9), never
 * a min-height in the host file (L30's CSS arm).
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
 * A11Y: the row's accessible name separates its parts: each part is
 * its own element and the root is labelled by the parts in VISUAL
 * order (the registry's treeitem law, structural); `actions` is left
 * out of the name (a verb is not a fact). Hover is background only, no
 * zebra. The meta and id slots read --tor-text-min (the content floor).
 */
import { computed, useId, useSlots } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'

export type TorListRowSlot = 'status' | 'id' | 'title' | 'meta' | 'counts' | 'actions'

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
    /** default: the Cases row's geometry; tall: the defect row's (52 / 44 at 640) */
    variant?: 'default' | 'tall'
    /** the narrow List form's hairline between rows (border-subtle) */
    separated?: boolean
  }>(),
  { selected: false, href: undefined, dense: false, as: 'li', lines: undefined, variant: 'default', separated: false },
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
    <div
      v-for="(line, li) in recipe"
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
/* THE TWO-LINE HEIGHT: the Cases row's floor */
.tor-list-row.is-two-line {
  min-height: 36px;
}
/* THE TALL VARIANT: the defect row's two lines (52px; 44px at 640 and
 * below, the owner's ask 9), a primitive-owned height, never the
 * host's min-height */
.tor-list-row.tor-list-row-tall {
  min-height: 52px;
}
/* the narrow List form's hairline between rows; the first row of a
 * list wears none */
.tor-list-row.tor-list-row-sep {
  border-top: 1px solid var(--color-border-subtle);
}
.tor-list-row.tor-list-row-sep:first-child {
  border-top: 0;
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
  .tor-list-row.tor-list-row-tall {
    min-height: 44px;
    padding: 0 var(--tor-space-2);
  }
}
</style>
