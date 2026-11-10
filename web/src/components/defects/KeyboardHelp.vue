<script setup lang="ts">
/**
 * KeyboardHelp (openspec add-defect-view-refactoring §2.5, slice S2 →
 * ux-overhaul #10's keymap half): the `?` cheat-sheet popover — the
 * whole keyboard map in one quiet panel. An inline popover, never a
 * modal: no backdrop, Esc or `?` closes it.
 *
 * ONE truth (the keymap consolidation): the sections render
 * DEFECTS_KEYMAP verbatim — keymap.ts is the same structure the
 * shell's dispatcher implements, so the sheet can never document a key
 * that does nothing (the feature-check law). This component owns NO
 * key handling of its own: the shell's Esc ladder's first rung closes
 * the sheet, wherever focus sits.
 *
 * Focus discipline (lane F's contract, consumed via useFocusTrap's
 * remember/focus/restore primitives): the sheet takes focus when it
 * opens (the audit: it never did) and hands it back to the opener on
 * close. Tab wrap and a window Esc listener are deliberately NOT used
 * here — a non-modal popover keeps the page's Tab order, and Esc has
 * exactly one owner (the ladder).
 */
import { ref, watch } from 'vue'
import { useFocusTrap } from '@/composables/useFocusTrap'
import TorIcon from '@/components/TorIcon.vue'
import { DEFECTS_KEYMAP } from '@/components/defects/keymap'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()

const panelEl = ref<HTMLElement | null>(null)
const { rememberTrigger, focusPanel, restoreTrigger } = useFocusTrap({
  panel: panelEl,
  active: () => props.open,
})

watch(
  () => props.open,
  (open) => {
    if (open) {
      rememberTrigger()
      void focusPanel()
    } else {
      restoreTrigger()
    }
  },
)
</script>

<template>
  <div
    v-if="open"
    ref="panelEl"
    class="khelp"
    role="dialog"
    aria-label="Keyboard shortcuts"
    tabindex="-1"
    data-testid="keyboard-help"
  >
    <div class="khelp-head">
      <h3>Keyboard</h3>
      <button
        class="khelp-x"
        type="button"
        aria-label="Close the keyboard shortcuts"
        @click="emit('close')"
      >
        <TorIcon
          name="x"
          :size="13"
        />
      </button>
    </div>
    <!-- X11 (DESIGN-DETAIL-V3 §7): the cheat sheet is the new home of
         the explainer the canvas subtitle used to carry (R1 removed it
         from the page): one quiet intro, same copy, no em dash -->
    <p class="khelp-intro">
      One registry: defects, triage suggestions and mutes, filtered by status.
      Confirm suggestions, move defects through their states, demute cases:
      every action states its consequence first.
    </p>
    <div
      v-for="s in DEFECTS_KEYMAP"
      :key="s.title"
      class="khelp-sec"
    >
      <h4>{{ s.title }}</h4>
      <dl>
        <template
          v-for="[k, what] in s.rows"
          :key="k"
        >
          <dt><kbd>{{ k }}</kbd></dt>
          <dd>{{ what }}</dd>
        </template>
      </dl>
    </div>
  </div>
</template>

<style scoped>
.khelp {
  position: absolute;
  top: 8px;
  right: 8px;
  z-index: 40;
  width: 300px;
  max-height: 70vh;
  overflow-y: auto;
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
  font-size: var(--tor-text-xs);
}
.khelp:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.khelp-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--tor-space-2);
}
.khelp-intro {
  margin: 0 0 var(--tor-space-2);
  color: var(--color-text-secondary);
  line-height: var(--tor-lh-body);
}
.khelp-head h3 {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.khelp-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.khelp-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.khelp-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.khelp-sec h4 {
  margin: var(--tor-space-2) 0 4px;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
/* m7 (the Opus sweep): ONE shared grid template for every section —
 * the old auto column measured each section's own keys, so
 * Everywhere's descriptions started ~50px left of Registry's and
 * Detail's. The fixed first track fits the widest key in the map
 * (Shift+X / Shift+C keycaps) so all three dl grids align */
.khelp-sec dl {
  display: grid;
  grid-template-columns: 3.75rem 1fr;
  gap: 2px var(--tor-space-2);
  margin: 0;
}
.khelp-sec dt {
  white-space: nowrap;
}
.khelp-sec dd {
  margin: 0;
  color: var(--color-text-secondary);
}
kbd {
  display: inline-block;
  min-width: 18px;
  padding: 0 5px;
  border: 1px solid var(--color-border-default);
  border-bottom-width: 2px;
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-2xs);
  text-align: center;
  color: var(--color-text-secondary);
}
</style>
