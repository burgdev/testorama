<script lang="ts">
import { defineComponent, h, onMounted, ref } from 'vue'
import { latePart } from '@/lib/latePart'

/** what holds the text's place while it is on the way. A Retry takes its own
 *  button with it, so the frame that replaces it hands focus to the dialog's
 *  panel (the nearest focusable frame) */
const HeldHelp = defineComponent({
  setup() {
    const frame = ref<HTMLElement>()
    onMounted(() => {
      if (document.activeElement !== document.body) return
      frame.value?.closest<HTMLElement>('[tabindex="-1"]')?.focus()
    })
    return () => h('div', { ref: frame, 'aria-busy': 'true' })
  },
})

const LateFilterHelpBody = latePart(() => import('@/components/filter/FilterHelpBody.vue'), {
  held: HeldHelp,
  failed: 'The filter syntax help did not load',
})
</script>

<script setup lang="ts">
/**
 * Filter syntax help (RSQL/FIQL) — ported from the PoC's FilterHelpDialog
 * (the dialog the user praised), adapted to Testorama's field vocabulary:
 * built-in testrun fields + project properties + verdict/lifecycle/status.
 *
 * S6b (§7.8's ladder verdict: "engine only, TorDialog" — the licensed
 * help dialog): the layer stack owns Esc, focus, the inert set and the
 * mask tap; this component owns NO key handling and NO trap of its own
 * (the useFocusTrap heritage is retired, L17). The host drives `open`
 * through the v-model; every close path lands on `update:open`.
 *
 * The dialog stays with the filter and opens at the press; only its TEXT
 * (`filter/FilterHelpBody.vue`) is asked for, at the first open (openspec
 * fix-ci-journey-shards-and-cases-budget).
 */
import TorDialog from '@/components/ui/TorDialog.vue'

defineProps<{ open: boolean }>()
const emit = defineEmits<{ 'update:open': [open: boolean] }>()
</script>

<template>
  <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: transient rides the tag line -->
  <TorDialog transient reading :open="open" title="Filter syntax (RSQL)" :width="640" data-testid="filter-help-dialog" @update:open="(v: boolean) => !v && emit('update:open', false)">
    <LateFilterHelpBody class="help-room" />
  </TorDialog>
</template>

<style scoped>
/* the text's room at the desktop width, for the held frame, the error and the
 * text alike: the landing does not move the dialog. Compact is full screen */
.help-room {
  min-height: 540px;
}
</style>
