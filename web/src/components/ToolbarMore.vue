<script setup lang="ts">
/**
 * ToolbarMore (fable Block 0 R5, §2.4 compact toolbars): at the compact
 * tier a list toolbar's SECONDARY actions collapse behind a ⋯ trigger —
 * the shell's More grammar (BottomBar's aria-expanded trigger, the
 * MilestonesTable row menu's .pop.menu house popover) — while the
 * primary actions stay inline. Toggle items carry their state as the
 * check glyph (never color alone); the menu owns the overlay laws
 * (§2.6): Escape closes, a pointerdown outside closes, focus returns
 * to the trigger.
 *
 * Rendered in place (absolute under the trigger): toolbars sit outside
 * every [data-scroll] scroller, so no paint containment traps the
 * popover — the milestones ROW menu is the one that teleports (its
 * table scroller is contained; see MilestonesTable).
 */
import { computed, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue'
import TorIcon from '@/components/TorIcon.vue'

/** one menu row: a verb or a view toggle (on → the check glyph) */
export interface ToolbarMoreItem {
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
  items: ToolbarMoreItem[]
  testid?: string
}>()

const open = ref(false)
const rootEl = useTemplateRef<HTMLElement>('rootEl')
const triggerEl = useTemplateRef<HTMLButtonElement>('triggerEl')

const anyOff = computed(() => props.items.some((it) => it.on))

function toggle() {
  open.value = !open.value
}

/** fire one item: close first (the menu is a means, not a place), hand
 *  focus back to the trigger (§2.6), then run the verb */
function fire(it: ToolbarMoreItem) {
  if (it.disabled) return
  open.value = false
  triggerEl.value?.focus()
  it.action()
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    open.value = false
    triggerEl.value?.focus()
  }
}

/** a pointerdown outside closes (the popover law; the hand-rolled row
 *  menus predate it — new surfaces ship it) */
function onDocPointerdown(e: PointerEvent) {
  if (!rootEl.value?.contains(e.target as Node)) open.value = false
}

watch(open, (v) => {
  if (v) document.addEventListener('pointerdown', onDocPointerdown)
  else document.removeEventListener('pointerdown', onDocPointerdown)
})

onBeforeUnmount(() => document.removeEventListener('pointerdown', onDocPointerdown))
</script>

<template>
  <div
    ref="rootEl"
    class="tmore"
    @keydown="onKeydown"
  >
    <button
      ref="triggerEl"
      class="tmore-btn"
      type="button"
      :aria-expanded="open"
      aria-haspopup="menu"
      :aria-label="label"
      :data-testid="testid"
      @click="toggle"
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
    <div
      v-if="open"
      class="pop menu"
      role="menu"
      :aria-label="label"
    >
      <button
        v-for="it in items"
        :key="it.key"
        type="button"
        class="menu-item"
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
          :size="13"
        />
        <span class="mi-label">{{ it.label }}</span>
        <TorIcon
          v-if="it.on"
          class="mi-check"
          name="check"
          :size="13"
        />
      </button>
    </div>
  </div>
</template>

<style scoped>
.tmore {
  position: relative;
  display: inline-flex;
}
.tmore-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  position: relative;
  width: var(--tor-control-h);
  height: var(--tor-control-h);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.tmore-btn:hover,
.tmore-btn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tmore-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
/* the house popover (MilestonesTable's .pop.menu grammar, verbatim) */
.pop.menu {
  position: absolute;
  right: 0;
  top: calc(100% + 4px);
  z-index: 25;
  min-width: 200px;
  padding: var(--tor-space-1);
  display: flex;
  flex-direction: column;
  gap: 1px;
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-overlay);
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
.menu-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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
