<script lang="ts">
/** the sort keys and their words: the table's heads (TestRunTable) and
 *  this control name a column the same way */
export type SortKey = 'created' | 'start' | 'total' | 'verdict' | 'external_ref' | 'success_ratio'

export const SORT_LABEL: Record<SortKey, string> = {
  created: 'Created',
  start: 'Started',
  total: 'Run totals',
  verdict: 'Verdict',
  external_ref: 'Test run',
  success_ratio: 'Pass rate',
}
</script>

<script setup lang="ts">
/**
 * RunSortMenu (simplify-phone-lists R2): the Test runs list's one sort
 * control below 1024, where the table's sortable heads are not there to
 * press (the opus UI review's P1-3, the master's ruling): at the control's
 * height, sentence case ("Sort: Started ↓"), opening a TorPopover menu
 * with the sort keys (Created, the list's default order, then the five
 * column verbs) and the direction. The direction is an ARROW on the closed
 * control (the second fix round's P2: the chevrons read as carets, the
 * Group by trigger's dropdown and the open menu's state).
 *
 * It was the first strip inside the list's card (TestRunTable); it now
 * stands in the page's quick row, so it also stands where the card does
 * not: while the list loads, when it is empty and when its filter is
 * refused. The host decides the tier and the grouping.
 */
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { popoverKey } from '@/lib/popoverKey'

const props = defineProps<{
  /** the ?order= value, "<key>:<asc|desc>" */
  order: string
}>()

const emit = defineEmits<{
  'update:order': [value: string]
}>()

/** THE SORT MENU: Created first, the list's default order
 *  (created:desc), then the five column keys in the table's order. The
 *  control must be able to NAME the default (the review's finding: the
 *  strip showed no current sort there) and the reader must be able to come
 *  back to it, which the table's columns never offered */
const SORT_MENU: readonly SortKey[] = ['created', 'verdict', 'external_ref', 'start', 'total', 'success_ratio']

const currentSort = computed<{ key: string; dir: 'asc' | 'desc' } | null>(() => {
  const m = props.order.match(/^([a-z_]+):(asc|desc)$/)
  return m ? { key: m[1] as string, dir: m[2] as 'asc' | 'desc' } : null
})

const sortOpen = ref(false)
/** the menu's choices in DOM order: the keys, then the direction pair */
const menuEl = useTemplateRef<HTMLElement>('menuEl')
const choices = (): HTMLElement[] => [...(menuEl.value?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? [])]
const onMenuKey = popoverKey(choices)
/** opening moves the focus to the chosen key (the keys stand first, so
 *  the first checked item is the key), else to the first */
watch(sortOpen, (on) => {
  if (!on) return
  void nextTick(() => {
    const items = choices()
    ;(items.find((b) => b.getAttribute('aria-checked') === 'true') ?? items[0])?.focus({ preventScroll: true })
  })
})
/** the current key: the order's (an unknown key reads as the default) */
const sortKey = computed<SortKey>(() => {
  const k = currentSort.value?.key
  return k && k in SORT_LABEL ? (k as SortKey) : 'created'
})
const sortDir = computed<'asc' | 'desc'>(() => currentSort.value?.dir ?? 'desc')
/** the control's name (its aria-label and tooltip): the key, then the
 *  direction in words; the visible arrow (the registry's `back` glyph,
 *  turned: .sortctl-dir below) is the direction */
const sortName = computed(
  () => `Sort: ${SORT_LABEL[sortKey.value]}, ${sortDir.value === 'asc' ? 'ascending' : 'descending'}`,
)

/** a menu pick: a new key opens descending (the th's first click), the
 *  current key flips (its second); the menu is a means, not a place */
function pickSort(key: SortKey) {
  sortOpen.value = false
  const cur = currentSort.value
  const dir = cur?.key === key && cur.dir === 'desc' ? 'asc' : 'desc'
  emit('update:order', `${key}:${dir}`)
}

/** the direction pair: the current key, the chosen way */
function setSortDir(dir: 'asc' | 'desc') {
  sortOpen.value = false
  emit('update:order', `${sortKey.value}:${dir}`)
}
</script>

<template>
  <span
    class="run-sort"
    data-testid="testrun-sort"
  >
    <TorPopover
      v-model:open="sortOpen"
      kind="menu"
      label="Sort the test runs"
      placement="bottom-start"
    >
      <template #trigger="{ props: sp }">
        <button
          v-bind="sp"
          type="button"
          class="sortctl tor-hit"
          :aria-label="sortName"
          :title="sortName"
          data-testid="testrun-sort-trigger"
        >
          <TorIcon
            name="sort"
            :size="14"
          />
          <span class="sortctl-text">Sort: <span class="sortctl-key">{{ SORT_LABEL[sortKey] }}</span></span>
          <!-- THE DIRECTION IS AN ARROW (the second fix round's P2): the
               registry's `back` glyph turned by the direction (the
               cv-swap-icon pattern); a plain down or up arrow is not
               in the registry and TorIcon is frozen, named for S7 -->
          <TorIcon
            class="sortctl-dir"
            :class="{ asc: sortDir === 'asc' }"
            name="back"
            :size="12"
          />
        </button>
      </template>
      <div
        ref="menuEl"
        class="pop menu"
        data-testid="testrun-sort-menu"
        @keydown="onMenuKey"
      >
        <button
          v-for="key in SORT_MENU"
          :key="key"
          type="button"
          class="menu-item tor-ring-inset"
          role="menuitemradio"
          :aria-checked="sortKey === key"
          :data-testid="`sort-${key}`"
          @click="pickSort(key)"
        >
          <span class="mi-label">{{ SORT_LABEL[key] }}</span>
          <TorIcon
            v-if="sortKey === key"
            class="mi-check"
            name="check"
            :size="14"
          />
        </button>
        <!-- the direction pair: the current key, the chosen way (the
             check glyph carries the state, never hue alone) -->
        <div
          class="sort-dir"
          role="group"
          aria-label="Direction"
        >
          <button
            type="button"
            class="menu-item dir-item tor-ring-inset"
            role="menuitemradio"
            :aria-checked="sortDir === 'desc'"
            data-testid="sort-dir-desc"
            @click="setSortDir('desc')"
          >
            <TorIcon
              class="dir-ico"
              name="back"
              :size="12"
            />
            <span class="mi-label">Descending</span>
            <TorIcon
              v-if="sortDir === 'desc'"
              class="mi-check"
              name="check"
              :size="14"
            />
          </button>
          <button
            type="button"
            class="menu-item dir-item tor-ring-inset"
            role="menuitemradio"
            :aria-checked="sortDir === 'asc'"
            data-testid="sort-dir-asc"
            @click="setSortDir('asc')"
          >
            <TorIcon
              class="dir-ico asc"
              name="back"
              :size="12"
            />
            <span class="mi-label">Ascending</span>
            <TorIcon
              v-if="sortDir === 'asc'"
              class="mi-check"
              name="check"
              :size="14"
            />
          </button>
        </div>
      </div>
    </TorPopover>
  </span>
</template>

<style scoped>
.run-sort {
  display: inline-flex;
  flex: none;
}
/* the control: the toolbar cluster grammar (one height, radius and
 * padding with every control; TorGroupByPicker's trigger), sentence
 * case, the key in the primary word; the gap is the space token (the
 * opus UI review's P2: never a raw 7px) */
.sortctl {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
  cursor: pointer;
}
.sortctl:hover,
.sortctl:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.sortctl-key {
  color: var(--color-text-primary);
}
/* THE DIRECTION ARROW (the second fix round's P2): the registry's `back`
 * glyph is a plain arrow pointing left; turned a quarter it is the
 * direction: down for descending (the default), up for ascending. The
 * island is display: contents (TorIcon), so the turn applies to the
 * glyph (the cv-swap-icon pattern). INTERIM: a plain arrow of its own
 * (`arrow-down` / `arrow-up`, Lucide's ArrowDown / ArrowUp: Allure has
 * no such glyph) belongs in TorIcon's registry, which is frozen (S7's);
 * the two names replace `back` and the turns then */
.sortctl-dir,
.dir-ico {
  color: var(--color-text-muted);
  flex: none;
}
.sortctl-dir :deep(svg),
.dir-ico :deep(svg) {
  transform: rotate(-90deg);
}
.sortctl-dir.asc :deep(svg),
.dir-ico.asc :deep(svg) {
  transform: rotate(90deg);
}
/* the menu CONTENT (the house menu rows, TorToolbarMore's .pop.menu
 * grammar verbatim: TorPopover owns the surface and the engine; the
 * negative margin eats the panel's padding so the row inset reads as
 * the house grammar) */
.pop.menu {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 200px;
  margin: calc(var(--tor-space-3) * -1);
  padding: var(--tor-space-1);
}
.menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  color: var(--color-text-primary);
  background: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.menu-item:hover,
.menu-item:focus-visible {
  background: var(--color-control-bg-hover);
}
.mi-label {
  flex: 1;
}
.mi-check {
  color: var(--color-nav-item-text-active);
  flex: none;
}
/* the direction pair under the keys: separated by the hairline, the
 * same rows */
.sort-dir {
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin-top: var(--tor-space-1);
  padding-top: var(--tor-space-1);
  border-top: 1px solid var(--color-border-subtle);
}
</style>
