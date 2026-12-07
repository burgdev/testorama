<script setup lang="ts">
/**
 * TorToolbarMore (fable Block 0 R5, §2.4 compact toolbars): at the compact
 * tier a list toolbar's SECONDARY actions collapse behind a ⋯ trigger —
 * the shell's More grammar (BottomBar's aria-expanded trigger, the
 * MilestonesTable row menu's .pop.menu house popover) — while the
 * primary actions stay inline. Toggle items carry their state as the
 * check glyph (never color alone).
 *
 * S6b: the ENGINE is TorPopover (L4/L15's one owner — outside-close,
 * Esc and the focus return ride the layer stack; §7.8's ladder row:
 * "right rung, TorPopover"); the menu's own anatomy (the house
 * .pop.menu rows) is the content and is unchanged.
 */
import { computed, ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

/** one menu row: a verb or a view toggle (on → the check glyph) */
export interface TorToolbarMoreItem {
  key: string
  label: string
  icon?: string
  /** toggle state — rendered as the trailing check, like the pressed
   *  quick chips (glyph + label, never hue-only) */
  on?: boolean
  disabled?: boolean
  title?: string
  testid?: string
  action: () => void
}

const props = defineProps<{
  /** the trigger's accessible name, e.g. "Test runs toolbar, more actions" */
  label: string
  items: TorToolbarMoreItem[]
  testid?: string
}>()

const open = ref(false)
const anyOff = computed(() => props.items.some((it) => it.on))

/** fire one item: close first (the menu is a means, not a place), then
 * run the verb — the stack returns focus to the trigger (§2.6) */
function fire(it: TorToolbarMoreItem) {
  if (it.disabled) return
  open.value = false
  it.action()
}
</script>

<template>
  <TorPopover
    v-model:open="open"
    kind="menu"
    :label="label"
    placement="bottom-end"
  >
    <template #trigger="{ props: tp }">
      <button
        v-bind="tp"
        class="tmore-btn tor-hit"
        type="button"
        :aria-label="label"
        :data-testid="testid"
      >
        <TorIcon
          name="more"
          :size="16"
        />
        <!-- the quiet state dot: a toggle is ON behind this menu (the
             check glyphs live inside; the trigger says it at rest) -->
        <span
          v-if="anyOff"
          class="tmore-on"
          aria-hidden="true"
        />
      </button>
    </template>
    <div
      class="pop menu"
      data-testid="tmore-menu"
    >
      <button
        v-for="it in items"
        :key="it.key"
        type="button"
        class="menu-item tor-ring-inset"
        role="menuitem"
        :disabled="it.disabled"
        :title="it.title"
        :data-testid="it.testid"
        @click="fire(it)"
      >
        <TorIcon
          v-if="it.icon"
          class="mi-icon"
          :name="it.icon"
          :size="14"
        />
        <span class="mi-label">{{ it.label }}</span>
        <TorIcon
          v-if="it.on"
          class="mi-check"
          name="check"
          :size="14"
        />
      </button>
    </div>
  </TorPopover>
</template>

<style scoped>
.tmore {
  display: inline-flex;
}
.tmore-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  position: relative;
  width: 26px;
  height: 26px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
}
/* THE FLOOR (unify-defects-runs-anatomy's fix round, the master's ruling:
 * the 44px touch floor is a law for every registry control, the one menu
 * trigger's width with it): the hit pseudo is as wide as the control, and
 * a 26px icon button is 26 wide on a phone; on a coarse pointer the
 * trigger stands 44 WIDE (its .tor-hit band is already 44 high): the box
 * keeps its height, so the head's row does not grow (the List master's
 * own benefits with it) */
@media (pointer: coarse) {
  .tmore-btn {
    min-width: 44px;
  }
}
.tmore-btn:hover,
.tmore-btn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the ON-state dot (a toggle is active behind the menu) */
.tmore-on {
  position: absolute;
  top: 3px;
  right: 3px;
  width: 5px;
  height: 5px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-intent-primary-bg);
}
/* the house menu rows (MilestonesTable's .pop.menu grammar, verbatim;
 * S6b: TorPopover owns the surface — this is the CONTENT, and the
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
.menu-item:hover:not(:disabled),
.menu-item:focus-visible {
  background: var(--color-control-bg-hover);
}
.menu-item:disabled {
  color: var(--color-text-muted);
  cursor: not-allowed;
}
.mi-icon {
  color: var(--color-text-muted);
  flex: none;
}
.mi-label {
  flex: 1;
}
.mi-check {
  color: var(--color-nav-item-text-active);
  flex: none;
}
</style>
