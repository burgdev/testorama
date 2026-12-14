<script setup lang="ts">
/**
 * TorSplitDivider (add-report-ux-refinements item 1): THE shared
 * separator for every resizable split view — the report's list|detail
 * split and the compare page's list|pair split wear this one
 * component, never their own separator CSS again.
 *
 * Style law (the user's pick, verbatim feedback 2026-11-07): the
 * COMPARE hover treatment — "move obvious" — with a thinner resting
 * line and a small centered drag handle (grip dots) visible on hover.
 * All visuals read the --tor-split-* tokens (brand.css); the component
 * adds NO colors of its own.
 *
 * Mechanics (Allure's own gutter is the oracle): pointer capture,
 * col-resize cursor, ←/→ step, Home/End the bounds, double-click AND
 * Enter reset, WAI-ARIA focusable separator with live values. The
 * component owns the INTERACTION; the WIDTH MODEL stays with each view
 * (the report counts the left pane in px, the compare page keeps a
 * ratio) — events carry everything the view needs:
 *
 *   resize(clientX)  a drag position (pointerdown jumps the line under
 *                    the pointer — grab-anywhere; every move follows)
 *   key(+1 | -1)     an arrow step in the view's own units
 *   bound('min' | 'max')  Home/End
 *   reset()          double-click or Enter (the view's default split)
 */
import { onBeforeUnmount, ref } from 'vue'

defineProps<{
  /** aria-label: names the pane the separator resizes */
  label: string
  /** aria triad in the VIEW's units (px or %) */
  min: number
  max: number
  now: number
  testid?: string
}>()

const emit = defineEmits<{
  resize: [clientX: number]
  key: [delta: 1 | -1]
  bound: [which: 'min' | 'max']
  reset: []
  dragend: []
}>()

const dragging = ref(false)

function onPointerDown(e: PointerEvent) {
  if (e.pointerType === 'mouse' && e.button !== 0) return
  dragging.value = true
  document.documentElement.classList.add('tor-split-dragging')
  try {
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  } catch {
    /* pointer capture unavailable (jsdom) — the move handler still runs */
  }
  emit('resize', e.clientX)
}

function onPointerMove(e: PointerEvent) {
  if (!dragging.value) return
  emit('resize', e.clientX)
}

function endDrag() {
  if (!dragging.value) return
  dragging.value = false
  document.documentElement.classList.remove('tor-split-dragging')
  emit('dragend')
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'ArrowLeft') {
    e.preventDefault()
    emit('key', -1)
  } else if (e.key === 'ArrowRight') {
    e.preventDefault()
    emit('key', 1)
  } else if (e.key === 'Home') {
    e.preventDefault()
    emit('bound', 'min')
  } else if (e.key === 'End') {
    e.preventDefault()
    emit('bound', 'max')
  } else if (e.key === 'Enter') {
    // keyboard parity for the double-click reset (the ARIA separator's
    // only discoverable action for a non-pointer user)
    e.preventDefault()
    emit('reset')
  }
}

onBeforeUnmount(() => {
  endDrag()
  document.documentElement.classList.remove('tor-split-dragging')
})
</script>

<template>
  <div
    class="tor-split"
    role="separator"
    aria-orientation="vertical"
    :aria-label="label"
    tabindex="0"
    :aria-valuemin="min"
    :aria-valuemax="max"
    :aria-valuenow="now"
    :data-testid="testid"
    :data-dragging="dragging || undefined"
    @pointerdown="onPointerDown"
    @pointermove="onPointerMove"
    @pointerup="endDrag"
    @pointercancel="endDrag"
    @lostpointercapture="endDrag"
    @dblclick="emit('reset')"
    @keydown="onKeydown"
  >
    <span
      class="tor-split-handle"
      aria-hidden="true"
    />
  </div>
</template>

<style scoped>
/* the hit area: the --tor-split-track grid track REACHED 5px into each
 * pane (a 16px grab zone); the visible line stays centered on the
 * boundary. Pointer capture keeps the drag alive across the panes. */
.tor-split {
  position: relative;
  z-index: 5;
  margin-inline: -5px;
  padding-inline: 5px;
  cursor: col-resize;
  touch-action: none; /* the drag owns touch pointers, no scroll steal */
  align-self: stretch;
  min-width: var(--tor-split-track);
}
/* the line: centered on the pane boundary; thinner at rest
 * (--tor-split-line-w, one step up from the old 1px hairline), the
 * accent + one step wider on hover/drag/focus — compare's obvious
 * "you can move this" treatment, everywhere */
.tor-split::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: var(--tor-split-line-w);
  background: var(--tor-split-line);
  transition:
    background var(--tor-motion-fast) var(--tor-ease-out),
    width var(--tor-motion-fast) var(--tor-ease-out);
}
.tor-split:hover::before,
.tor-split[data-dragging]::before,
/* S6 (L14): the global outline is the ONE ring — the accent line
 * widens as the mover affordance, never as a focus-ring replacement */
.tor-split:focus-visible::before {
  background: var(--tor-split-line-hover);
  width: var(--tor-split-line-hover-w);
}
/* the grip chip: a small centered handle that fades in on hover, drag
 * and keyboard focus — the "this moves" affordance the user asked for */
.tor-split-handle {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: var(--tor-split-handle-w);
  height: var(--tor-split-handle-h);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pill); /* pill — the one reserved pill use beside dots */
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-sm);
  opacity: 0;
  pointer-events: none;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
  /* grip dots: a 2-column dot lattice in currentColor territory —
   * muted at rest, the accent while the handle is revealed */
  background-image: radial-gradient(circle, var(--color-text-muted) 1.1px, transparent 1.4px);
  background-size: 5px 7px;
  background-position: center;
  background-repeat: repeat;
}
.tor-split:hover .tor-split-handle,
.tor-split[data-dragging] .tor-split-handle,
.tor-split:focus-visible .tor-split-handle {
  opacity: 1;
  border-color: var(--color-accent-border);
  background-image: radial-gradient(circle, var(--color-intent-primary-text) 1.1px, transparent 1.4px);
}
@media (prefers-reduced-motion: reduce) {
  .tor-split::before,
  .tor-split-handle {
    transition: none;
  }
}
</style>

<style>
/* the split drag, UNSCOPED: while dragging, every element under the
 * pointer reads col-resize and no text selection leaks — pointer
 * capture keeps the events, this keeps the cursor honest (both split
 * views share it; the report's old rp-split-dragging class is this,
 * renamed to the shared name). */
html.tor-split-dragging,
html.tor-split-dragging * {
  cursor: col-resize !important;
  user-select: none !important;
}
</style>
