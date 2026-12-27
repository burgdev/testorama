<script setup lang="ts">
/**
 * THE copy control (add-design-system S2, DESIGN.md §2.3 + §5.2):
 * the one clipboard UI — `lib/clipboard.ts` (S1's layer-aware
 * fallback) does the copying; THIS owns the feedback contract:
 *
 *  - the icon crossfades Copy → Check (120ms, token-driven);
 *  - the label slot keeps its width (both labels stacked in ONE grid
 *    cell, opacity swap — "Copy"/"Copied" never jump the layout);
 *  - the polite live region `#tor-live` says "Copied" / "Copy failed"
 *    (layers.announce) — NO toast for copy, ever (§4.2 copy law);
 *  - the state reverts after 1600ms;
 *  - the button itself is the clipboard `anchor` (S1's law: the
 *    execCommand fallback textarea mounts inside the button's
 *    `[data-tor-layer]`, so a copy from inside a dialog works over
 *    plain http — the MyTokens case).
 *
 * Law L3 (designSystemLaw): every async-clipboard API call belongs
 * to lib/clipboard.ts; every copy UI is this component.
 */
import { onBeforeUnmount, ref } from 'vue'
import { copyText } from '@/lib/clipboard'
import { announce } from '@/components/ui/layers'
import TorIcon from '@/components/ui/TorIcon.vue'

/** the revert delay (§5.2): 1600ms of "Copied", then back to Copy */
const REVERT_MS = 1600

const props = withDefaults(
  defineProps<{
    /** the text placed on the clipboard (the FULL id, a URL, a token) */
    text: string
    /** the idle label; hidden in icon-only mode */
    label?: string
    /** icon-only presentation (dense rows, card headers) */
    iconOnly?: boolean
    /** the announce + done label */
    doneLabel?: string
    /** the failure announce + label */
    failLabel?: string
    /** override the button's accessible name (e.g. "Copy test run id") */
    ariaLabel?: string
    /** override the title (default: the aria label) */
    title?: string
    /** disable (nothing to copy — an absent value) */
    disabled?: boolean
  }>(),
  { label: 'Copy', iconOnly: false, doneLabel: 'Copied', failLabel: 'Copy failed' },
)

const state = ref<'idle' | 'done' | 'fail'>('idle')
let revertTimer: ReturnType<typeof setTimeout> | undefined
const btn = ref<HTMLButtonElement | null>(null)
async function onActivate(): Promise<void> {
  if (props.disabled) return
  const ok = await copyText(props.text, btn.value)
  state.value = ok ? 'done' : 'fail'
  announce(ok ? props.doneLabel : props.failLabel)
  clearTimeout(revertTimer)
  revertTimer = setTimeout(() => {
    state.value = 'idle'
  }, REVERT_MS)
}

onBeforeUnmount(() => clearTimeout(revertTimer))
</script>

<template>
  <button
    ref="btn"
    class="tor-copy tor-hit"
    :class="[`is-${state}`, { 'tor-copy-io tor-hit-square': iconOnly }]"
    type="button"
    :data-state="state"
    data-testid="tor-copy"
    :aria-label="ariaLabel ?? (iconOnly ? label : undefined)"
    :title="title ?? (ariaLabel ?? (iconOnly ? label : undefined))"
    :disabled="disabled || !text"
    @click="onActivate()"
  >
    <span
      class="tor-copy-icons"
      aria-hidden="true"
    >
      <!-- both glyphs stacked in one grid cell; the opacity swap is the
           crossfade (no layout, token duration, off under reduce) -->
      <TorIcon
        class="tor-copy-i1"
        name="copy"
        :size="12"
      />
      <TorIcon
        class="tor-copy-i2"
        name="check"
        :size="12"
      />
    </span>
    <span
      v-if="!iconOnly"
      class="tor-copy-labels"
    >
      <!-- aria-hidden on the INACTIVE label (the opus-review fix
           round): both spans were hidden by opacity only, so the
           button's accessible name read "Copy Copied" -->
      <span
        class="tor-copy-l1"
        :aria-hidden="state !== 'idle'"
      >{{ label }}</span>
      <span
        class="tor-copy-l2"
        :aria-hidden="state === 'idle'"
      >{{ state === 'fail' ? failLabel : doneLabel }}</span>
    </span>
  </button>
</template>

<style scoped>
.tor-copy {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 24px;
  padding: 0 8px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-min);
  line-height: 1;
  cursor: pointer;
}
.tor-copy:hover:not(:disabled) {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.tor-copy:disabled {
  opacity: 0.45;
  cursor: default;
}
/* focus: the global :focus-visible outline (§5.1.7) — no local ring */
.tor-copy-io {
  padding: 0;
  width: 24px;
  justify-content: center;
}
/* the icon crossfade cell: both glyphs share the grid area.
 * W5-1 (fix-mobile-report-regressions): TorIcon's root is a
 * `display: contents` PreactIsland wrapper — it has no box, so neither
 * its opacity nor its grid placement ever applied, and the two SVGs
 * (its real children) auto-placed into two rows: the check RESTED
 * VISIBLE below the copy glyph. The rules bind to the rendered SVGs
 * through the wrapper classes: one grid cell, the check's REST state is
 * explicit (opacity 0), the swap is the crossfade. */
.tor-copy-icons {
  position: relative;
  display: inline-grid;
  width: 12px;
  height: 12px;
}
.tor-copy-icons :deep(svg) {
  grid-area: 1 / 1;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.tor-copy-icons :deep(.tor-copy-i1 svg) {
  opacity: 1;
}
.tor-copy-icons :deep(.tor-copy-i2 svg) {
  opacity: 0;
  color: var(--color-intent-success-text);
}
.tor-copy.is-done .tor-copy-icons :deep(.tor-copy-i1 svg),
.tor-copy.is-fail .tor-copy-icons :deep(.tor-copy-i1 svg) {
  opacity: 0;
}
.tor-copy.is-done .tor-copy-icons :deep(.tor-copy-i2 svg) {
  opacity: 1;
}
.tor-copy.is-fail .tor-copy-icons :deep(.tor-copy-i2 svg) {
  opacity: 1;
  color: var(--color-intent-danger-text);
}
/* the width-stable label cell: idle and done labels share the area */
.tor-copy-labels {
  position: relative;
  display: inline-grid;
}
.tor-copy-l1,
.tor-copy-l2 {
  grid-area: 1 / 1;
  justify-self: start;
  white-space: nowrap;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.tor-copy-l2 {
  opacity: 0;
  color: var(--color-intent-success-text);
}
.tor-copy.is-done .tor-copy-l1,
.tor-copy.is-fail .tor-copy-l1 {
  opacity: 0;
}
.tor-copy.is-done .tor-copy-l2,
.tor-copy.is-fail .tor-copy-l2 {
  opacity: 1;
}
.tor-copy.is-fail .tor-copy-l2 {
  color: var(--color-intent-danger-text);
}
</style>
