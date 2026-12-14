<script setup lang="ts">
/**
 * MilestoneRowMenu (S5, §3.6: the row menu): the ⋮ trigger and its
 * TorPopover menu (Rename, Merge into, the legal status transitions,
 * Delete), rendered by BOTH tier forms of MilestonesTable (the wide
 * table's actions cell and the narrow two-line row's actions slot: one
 * menu, written once). TorPopover owns the open/outside/Esc core (the
 * ONE engine, one listener); the arrow roving and the focus-into-menu
 * law live here. The HOST owns which row's menu is open (the one-open
 * grammar) and arms the verbs; each verb closes the menu through the
 * host (update:open false is the host's to emit).
 *
 * Focus return (fix-round MUST 3): the armed strips unmount their
 * triggers, so a cancel dropped focus on <body>; the host calls
 * focusTrigger() after the strip unmounts.
 *
 * THE TRIGGER IS NAMED (fix-a11y-floors-and-popovers, A11Y-1 / P13):
 * "Actions for <milestone name>" — the dashboards' own pattern ("Actions
 * for <board>"). An icon-only button without a name was axe's
 * `button-name`, critical, on every Milestones cell of the review.
 */
import { nextTick, ref, watch } from 'vue'
import type { MilestoneItem } from '@/api/types'
import { pluralize } from '@/lib/plural'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { transitionsOf } from './milestones'

/** `band`: the house's hit band (`tor-hit`) on the trigger — THE WIDE
 *  TIER's TABLE ALONE passes it (fix-narrow-tier-overflow, item 4b; the fix
 *  round: the two reviews' P1). The band's pseudo is 44 tall under a coarse
 *  pointer; beside the 44 wide box (base.css's coarse rule, keyed on the
 *  wide table's marker class) the trigger hits 44 by 44 there. Below 1024
 *  the rows are returned to the owner's TorListRow budget ruling (design 8):
 *  the narrow row's slot passes no `band`, its trigger hits the tip's 24 by
 *  24 (round 0 wore the class unconditionally: 24 by 34 under touch, ten
 *  pixels on a returned tier) */
const props = defineProps<{ milestone: MilestoneItem; open: boolean; band?: boolean }>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  (e: 'rename'): void
  (e: 'merge'): void
  (e: 'transition', to: string, label: string, hint: string): void
  (e: 'delete'): void
}>()

/** the OPEN panel's element (a FUNCTION ref: a string ref would do
 *  here too, no v-for wraps this component's own template) */
const menuEl = ref<HTMLElement | null>(null)
function setMenuEl(el: unknown) {
  menuEl.value = el instanceof HTMLElement ? el : null
}
const triggerEl = ref<HTMLButtonElement | null>(null)

const items = (): HTMLElement[] =>
  Array.from(menuEl.value?.querySelectorAll<HTMLElement>('button.menu-item:not(:disabled)') ?? [])

/** which end of the menu takes focus on open: the trigger's ↓/↑ say */
const focusEnd = ref<'first' | 'last'>('first')

/** opening moves focus INTO the menu (the popover law: the panel lives
 *  far from the trigger in tab order, so the arrows and Escape work
 *  where the user actually is); preventScroll keeps the browser's
 *  focus-scroll from fighting the panel's placement */
watch(
  () => props.open,
  (v) => {
    if (!v) return
    void nextTick(() => {
      const list = items()
      if (!list.length) return
      ;(focusEnd.value === 'first' ? list[0] : list[list.length - 1])!.focus({ preventScroll: true })
      focusEnd.value = 'first'
    })
  },
)

/** the trigger's ↓/↑ open focused at the matching end (WAI-ARIA menu
 *  keys — the report's actions-menu grammar) */
function openFrom(from: 'first' | 'last') {
  if (props.open) return
  focusEnd.value = from
  emit('update:open', true)
}

/** WAI-ARIA menu keys: ↑/↓ roam the items, Home/End jump; Escape is
 *  the layer stack's (§7.3's one owner — its close returns focus to
 *  the ⋮ trigger) */
function onMenuKeydown(e: KeyboardEvent) {
  const menu = e.currentTarget as HTMLElement | null
  const list = menu ? Array.from(menu.querySelectorAll<HTMLElement>('button.menu-item:not(:disabled)')) : []
  const idx = list.indexOf(document.activeElement as HTMLElement)
  const move = (to: number) => {
    e.preventDefault()
    list[Math.max(0, Math.min(list.length - 1, to))]?.focus()
  }
  if (e.key === 'ArrowDown') move(idx < 0 ? 0 : idx + 1)
  else if (e.key === 'ArrowUp') move(idx < 0 ? list.length - 1 : idx - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(list.length - 1)
}

/** the host hands focus back here after an armed strip unmounts */
function focusTrigger() {
  triggerEl.value?.focus()
}

/** the disabled verbs' reasons (a disabled control says why; the opus UI
 *  review's P2): Delete is refused while test runs are assigned, the
 *  count spelled through the ONE pluralize helper ("1 test run is
 *  assigned", never "1 runs are"); Merge into is refused on an archived
 *  milestone, and said so (before it was disabled with no reason) */
function deleteReason(m: MilestoneItem): string {
  if (m.runCount <= 0) return 'delete the milestone'
  return `${pluralize(m.runCount, 'test run')} ${m.runCount === 1 ? 'is' : 'are'} assigned: merge it instead`
}
const mergeReason = 'an archived milestone cannot merge: unarchive it first'
defineExpose({ focusTrigger })
</script>

<template>
  <span class="rowmenu">
    <!-- THE ROW MENU (S5, §3.6): TorPopover owns the open/outside/Esc
         core (one engine, one listener — the old hand-rolled teleport +
         document pointerdown + scroll tracking is gone); the trigger
         keeps its ⋮ identity for the armed strips' focus return -->
    <TorPopover
      :open="open"
      kind="menu"
      label="Milestone actions"
      placement="bottom-end"
      @update:open="(v: boolean) => emit('update:open', v)"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          ref="triggerEl"
          type="button"
          class="menu-trigger"
          :class="{ 'tor-hit': band }"
          :aria-label="`Actions for ${milestone.name}`"
          :data-testid="`milestone-menu-${milestone.name}`"
          @keydown.down.prevent="openFrom('first')"
          @keydown.up.prevent="openFrom('last')"
        >
          <TorIcon
            name="more"
            :size="14"
          />
        </button>
      </template>
      <div
        :ref="setMenuEl"
        class="pop menu"
        @keydown="onMenuKeydown"
      >
        <button
          type="button"
          class="menu-item"
          role="menuitem"
          @click="emit('rename')"
        >
          Rename…
        </button>
        <button
          type="button"
          class="menu-item"
          role="menuitem"
          :disabled="milestone.status === 'archived'"
          :title="milestone.status === 'archived' ? mergeReason : undefined"
          @click="emit('merge')"
        >
          Merge into…
        </button>
        <button
          v-for="t in transitionsOf(milestone.status)"
          :key="t.to"
          type="button"
          class="menu-item"
          role="menuitem"
          :title="t.hint"
          @click="emit('transition', t.to, t.label, t.hint)"
        >
          {{ t.label }}…
        </button>
        <button
          type="button"
          class="menu-item danger"
          role="menuitem"
          :disabled="milestone.runCount > 0"
          :title="deleteReason(milestone)"
          @click="emit('delete')"
        >
          Delete…
        </button>
      </div>
    </TorPopover>
  </span>
</template>

<style scoped>
.rowmenu {
  position: relative;
}
/* the ⋮ trigger: the quiet 24px icon button (the expand chevron's twin
 * in the host's sheet). THE HOUSE's BAND (fix-narrow-tier-overflow, item
 * 4b) IS THE WIDE TIER's ALONE: the `band` prop binds `tor-hit` — the wide
 * table's actions cell passes it, the narrow row's slot does not — and
 * under a coarse pointer base.css's rule (keyed on the wide table's marker
 * class) stands the trigger 44 wide with its height kept: 44 by 44 on the
 * tablet's table with the row unchanged. Below 1024 the two-line rows keep
 * the tip's 24 by 24, box AND hit (a band plus the wide box reads 44 by 24
 * and 44 by 34 there, the row's own lines eating the inset: returned with
 * the phone tier's floor, design 8). No floor in this sheet: the geometry
 * law keeps every table source on the tier lines' media */
.menu-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.menu-trigger:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
/* THE TIER REACHES THIS TRIGGER FROM ITS HOST (fix-narrow-tier-overflow,
 * item 4b): the 44 wide box is base.css's coarse rule,
 * `.milestones-wide-table .menu-trigger` — the marker class sits on the
 * wide tier's table alone (the table is `v-if="wide"`; the narrow tier is
 * a list), so the floor lands on the wide table's triggers and on none of
 * the narrow rows'; the band is the `band` prop's (the wide mount's). The
 * rule lived in the host's scoped sheet in round 0 (`.tbl
 * :deep(.menu-trigger)`); it moved to base.css so the table sources hold
 * the tier lines' media alone (listsScrollTables.spec.ts's geometry law) */
/* the menu's CONTENT inside TorPopover's panel: the primitive is the
 * ONE surface (its .tor-pop carries the overlay background, the border,
 * the radius, the shadow and the placement at the trigger), so this is
 * the house menu grammar (TorToolbarMore's .pop.menu, S6b: a column of
 * rows whose negative margin eats the panel's padding). Until task
 * 2.A1b the rule still carried the hand-rolled teleport's own placement
 * and surface (absolute, top 100%, its background, border and shadow):
 * inside the primitive that took the rows out of the panel's flow, so
 * the panel collapsed to its padding (a 26px empty square under the
 * trigger) and the rows floated below it as a second surface */
.pop.menu {
  min-width: 180px;
  margin: calc(var(--tor-space-3) * -1);
  padding: var(--tor-space-1);
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.menu-item {
  padding: 5px 10px;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  color: var(--color-text-primary);
  background: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.menu-item:hover {
  background: var(--color-control-bg-hover);
}
.menu-item.danger {
  color: var(--color-intent-danger-text);
}
.menu-item:disabled {
  color: var(--color-text-muted);
  cursor: not-allowed;
}
</style>
