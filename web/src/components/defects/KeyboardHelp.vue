<script setup lang="ts">
/**
 * KeyboardHelp (openspec add-defect-view-refactoring §2.5 → S4's
 * engine migration): the `?` cheat sheet — now a TorDialog whose rows
 * are GENERATED from the one key registry (`keyHelp()`), so the sheet
 * can never document a key that does nothing (the feature-check law,
 * §8.3: "KeyboardHelp stops being hand-written"). The hand-written
 * DEFECTS_KEYMAP sections retired with the window listener: the
 * registry's own labels are the sheet's truth.
 *
 * The engine is TorDialog (§7.8's ladder verdict: the licensed help
 * dialog): the layer stack owns Esc, focus and containment — this
 * component owns NO key handling of its own. Groups render in the
 * registry's order: the top layer's bindings (when a modal is open —
 * not this one), the surface ("On this page"), then the global
 * grammar ("Everywhere").
 */
import { nextTick, ref, watch } from 'vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import { keyHelp, registerKey, type HelpGroup } from '@/components/ui/keys'
import { openLayers } from '@/components/ui/layers'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()

/** the registry snapshot, taken on every open (the bindings' `when`
 *  gates fold in: `f` documents itself as mark-fixed while a defect is
 *  open, and the sheet never lists an inert key) */
const groups = ref<HelpGroup[]>([])

/** THE DIALOG'S OWN `?` (the licensed toggle): under a modal layer the
 *  registry yields every surface and global binding (the dialog owns
 *  the keyboard), so the close-on-? rides a LAYER binding on the
 *  help dialog's own layer — one key, one action, still the toggle */
let offHelpKey: (() => void) | null = null
watch(
  () => props.open,
  (open) => {
    if (open) {
      groups.value = keyHelp()
      void nextTick(() => {
        const stack = openLayers()
        const top = stack[stack.length - 1]
        if (!top?.modal) return
        offHelpKey = registerKey({
          id: 'defects:help-close',
          key: '?',
          scope: 'layer',
          layer: top,
          label: 'close this cheat sheet',
          run: () => emit('close'),
        })
      })
    } else {
      offHelpKey?.()
      offHelpKey = null
    }
  },
  { immediate: true },
)
</script>

<template>
  <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: transient rides the tag line -->
  <TorDialog transient reading :open="open" title="Keyboard" :width="480" data-testid="keyboard-help" @update:open="(v: boolean) => !v && emit('close')">
    <!-- X11 (DESIGN-DETAIL-V3 §7): the cheat sheet is the new home of
         the explainer the canvas subtitle used to carry (R1 removed it
         from the page): one quiet intro, same copy, no em dash -->
    <p class="khelp-intro">
      One registry: defects, triage suggestions and mutes, filtered by status.
      Confirm suggestions, move defects through their states, demute cases:
      every action states its consequence first.
    </p>
    <div
      v-for="g in groups"
      :key="g.group"
      class="khelp-sec"
    >
      <h4>{{ g.group }}</h4>
      <dl>
        <template
          v-for="e in g.entries"
          :key="e.keys"
        >
          <dt><kbd>{{ e.keys }}</kbd></dt>
          <dd>{{ e.label }}</dd>
        </template>
      </dl>
    </div>
  </TorDialog>
</template>

<style scoped>
.khelp-intro {
  margin: 0 0 var(--tor-space-2);
  color: var(--color-text-secondary);
  line-height: var(--tor-lh-body);
}
.khelp-sec h4 {
  margin: var(--tor-space-2) 0 4px;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
/* m7 (the Opus sweep): ONE shared grid template for every section —
 * the fixed first track fits the widest keycap so all dl grids align */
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
