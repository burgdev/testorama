<script setup lang="ts">
/**
 * NavInfoItem (openspec add-ux-overhaul, lane G2+G3+G4): the version /
 * build stamp in the rail's tail group — the tail's last row, under
 * Storage and Settings.
 *
 * EXPANDED (G3, the user ruling): the stamp is INLINE TEXT — the (i)
 * info glyph + the short "sha · HH:MM UTC" in mono, muted, ellipsized
 * to one line. NOT a button: no tooltip round trip, nothing to
 * toggle; the full string is the Settings → About stamp. (Owner round
 * 2026-11-09: "Do not use question mark icon, but (i) info" — the
 * concept is `info`, never `help`.)
 *
 * MINI (G4): an icon-only button whose popover opens to the RIGHT of
 * the icon — outside the 56px rail, over the content pane — so it can
 * never clip against the rail's edge or the viewport's right side
 * (the old in-rail tooltip's two failure modes).
 *
 * The PIN model (fix round): hover and focus only PREVIEW the popover;
 * a click PINS it, the next click (or Escape, or a tap away) unpins
 * and closes. One gesture must never both open and close: a touch tap
 * arrives as pointerenter → focus → click and keyboard Enter rides a
 * focus-preview, so a bare "click toggles" closed what the SAME
 * gesture had just opened (the verifier's opens-then-closes finding).
 * Touch taps skip the preview paths entirely (pointerType guard) —
 * the tap owns the toggle.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{
  /** the mini rail renders the button + popover form */
  mini?: boolean
}>()

/* widen the generated literals (string, not '' / 'dev'): the committed
 * buildInfo default is the falsy literal '' and the truthy branch would
 * narrow to never — the generator stamps arbitrary strings at build time */
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

// the SHORT form drops " UTC" (fix-nav-selectors' impeccable round:
// the rail's 220px row clipped the stamp mid-token — the timezone
// rides the title's full form; HH:MM alone stays whole)
const short = computed(() => (buildTs ? `${buildSha} · ${buildTs.slice(11, 16)}` : buildSha))
const full = computed(() =>
  buildTs ? `${buildSha} built ${buildTs.replace('T', ' ').replace('Z', ' UTC')}` : 'dev build (no build stamp)',
)

const open = ref(false)
/** pinned = a click opened it; previews (hover/focus) never pin */
const pinned = ref(false)
/** the pointer kind of the last pointerdown ON the button: a touch
 * tap's transit events (focus, and the compat enter) must not preview
 * — the tap's own click owns the toggle */
let touchGesture = false

const root = ref<HTMLElement | null>(null)

/** click/Enter: preview → PIN (the click OPENS, never closes); pinned →
 * close; closed → open + pin */
function toggle() {
  touchGesture = false // gesture over: later focus events are real intent
  if (open.value && !pinned.value) {
    pinned.value = true
    return
  }
  open.value = !open.value
  pinned.value = open.value
}
/** hover/focus PREVIEW (no pin) */
function show() {
  open.value = true
}
/** close from any opener: unpinned too (Escape, tap-away) */
function dismiss() {
  open.value = false
  pinned.value = false
}
function onPointerEnter(e: PointerEvent) {
  if (e.pointerType === 'touch') return // the tap's click owns touch
  show()
}
function onPointerLeave() {
  if (!pinned.value) open.value = false
}
function onPointerDown(e: PointerEvent) {
  touchGesture = e.pointerType === 'touch'
}
/** a cancelled touch (scroll takes the gesture → pointercancel, no
 * click) must not leave touchGesture latched: the next keyboard focus
 * on a hybrid device would be swallowed as transit (Opus re-verify I3).
 * pointerup is safe: the transit focus already fired between down/up. */
function onGestureEnd() {
  touchGesture = false
}
function onFocus() {
  if (touchGesture) return // the tap's focus is transit, not intent
  show()
}
function onBlur() {
  if (!pinned.value) open.value = false
}
/** Escape closes from ANYWHERE while open (fix round): a hover-opened
 * popover has no focused element to carry the keydown, so a CAPTURE
 * listener on the document answers — and only while open, so every
 * other Escape layer (overlays, keymaps) keeps its turn otherwise. */
function onDocKeydown(e: KeyboardEvent) {
  if (!open.value || e.key !== 'Escape') return
  dismiss()
  e.stopPropagation()
}
/** tap-away closes: a pointerdown outside the item while open. CAPTURE
 * phase on purpose: dismissal must not depend on children cooperating —
 * a chart or widget that stopPropagation()s its own pointerdown (the
 * dashboards surface does) must not be able to hide an outside tap */
function onDocPointerDown(e: PointerEvent) {
  if (!open.value) return
  if (root.value && e.target instanceof Node && !root.value.contains(e.target)) dismiss()
}
onMounted(() => {
  document.addEventListener('keydown', onDocKeydown, true)
  document.addEventListener('pointerdown', onDocPointerDown, true)
})
onBeforeUnmount(() => {
  document.removeEventListener('keydown', onDocKeydown, true)
  document.removeEventListener('pointerdown', onDocPointerDown, true)
})
</script>

<template>
  <li
    ref="root"
    class="nav-info"
    :class="{ mini: props.mini }"
  >
    <!-- expanded (G3): inline text, never a button. ON THE GRID
         (fix-nav-selectors): the (i) glyph sits in the slot column
         [16..40] like every rail glyph (the old right-anchored row put
         it at x≈192 — the one-grid violation), the stamp reads left
         from the label column, muted, ellipsized to one line -->
    <span
      v-if="!props.mini"
      class="nav-info-text tor-mono"
      data-testid="nav-info-text"
      :title="full"
    >
      <span class="nav-info-slot">
        <TorIcon
          name="info"
          :size="18"
        />
      </span>
      <span class="nav-info-stamp">{{ short }}</span>
    </span>
    <!-- mini (G4): icon button + right-anchored popover -->
    <button
      v-else
      class="nav-info-btn"
      type="button"
      aria-describedby="nav-build-tip"
      :aria-expanded="open"
      :aria-label="`Build info: ${short}`"
      data-testid="nav-info-btn"
      @click="toggle"
      @pointerdown="onPointerDown"
      @pointerup="onGestureEnd"
      @pointercancel="onGestureEnd"
      @pointerenter="onPointerEnter"
      @pointerleave="onPointerLeave"
      @focus="onFocus"
      @blur="onBlur"
    >
      <!-- (i) info, not the question mark (owner round 2026-11-09) — the
           18px glyph grid, centered on the rail's true centerline via the
           32px hit target -->
      <TorIcon
        name="info"
        :size="18"
      />
    </button>
    <!-- MINI ONLY (fix round): the expanded rail has no button, so an
         always-rendered tooltip span sat in the a11y tree as an orphan
         (opacity 0, described by nothing). In mini it stays mounted
         while hidden — aria-describedby must resolve whenever
         assistive tech reads it; visually it fades in right of the
         icon (opacity/transform only, 0ms under reduced motion) -->
    <span
      v-if="props.mini"
      id="nav-build-tip"
      class="nav-info-tip tor-mono"
      role="tooltip"
      data-testid="nav-build-tip"
      :class="{ shown: open }"
    >{{ full }}</span>
  </li>
</template>

<style scoped>
.nav-info {
  position: relative; /* the popover anchor */
}
/* the inline stamp (G3): mono, muted, ellipsized to the one line. ON
 * THE GRID (fix-nav-selectors): the glyph rides a 24px slot inset 8px
 * (the slot column [16..40]), the stamp reads left from the label
 * column — the same anatomy as every nav row, so the rail's last row
 * anchors the grid at the bottom too */
.nav-info-text {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 12px;
  width: 100%;
  padding: 8px 10px 8px 8px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.nav-info-slot {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: var(--tor-nav-slot);
  height: var(--tor-nav-slot);
}
.nav-info-stamp {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the mini button: the tail's icon rows' shape and sizing — anchored
   on the centerline like every row (8px sidenav padding + this 4px
   margin put the 32px target's center at the slot column's 28).
   THE STATE-CONSTANT ROW (fix-nav-round3, owner: "Icons move up a bit
   in mini view"): the expanded stamp row is 40px (8+24+8 like every
   row); the bare 32px button made the mini tail 8px shorter, and the
   bottom-pinned tail rode that shift — Storage/Settings climbed 8px
   on every toggle. The 4px block margins grow the row back to the
   one row height in both states */
.nav-info-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  margin-block: 4px;
  margin-inline-start: 4px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  transition:
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.nav-info-btn:hover,
.nav-info-btn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.nav-info-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* the popover (G4): RIGHT of the icon, over the content pane — outside
   the rail box, so the rail's edge and the viewport's right side can
   never clip it; width capped to the viewport minus the rail. WRAPS
   (fix round): nowrap spilled past max-width at 320px — long stamps
   now wrap, breaking anywhere the sha demands.
   WIDTH LAW (owner round 2026-11-09, "the server info tooltip is
   vertical"): `left: calc(100% + 10px)` places the box BEYOND its
   containing block, so the shrink-to-fit formula's "available width"
   is NEGATIVE and resolves to the preferred MINIMUM — which
   `overflow-wrap: anywhere` makes ONE CHARACTER. One character per
   line is the vertical text the owner saw. `width: max-content`
   overrides shrink-to-fit (capped by max-width) so the box always
   sizes to its text and wraps only at the cap. And it NEVER pushes:
   position absolute keeps it out of the tail's flow — the three
   bottom rows cannot move when it opens (owner: "it is not allowed
   to move up or down").
   THE CAP (fix-nav-round3, owner: "Info tooltip is two lines (increase
   width) in mini view"): the 280px cap sat UNDER the standard stamp's
   one-line width ("sha built YYYY-MM-DD HH:MM UTC" ≈ 295px at mono
   12px) — the box wrapped mid-stamp. 400 keeps the standard stamp on
   ONE line and still caps an oversized stamp instead of spilling. */
.nav-info-tip {
  position: absolute;
  left: calc(100% + 10px);
  bottom: 0;
  width: max-content;
  max-width: min(400px, calc(100vw - 80px));
  padding: 5px 9px; /* no token: the 5/9 popover inset matches the text-2xs cap, not the 4/8 scale */
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-md);
  font-size: var(--tor-text-2xs);
  line-height: 1.5;
  color: var(--color-text-secondary);
  white-space: normal;
  overflow-wrap: anywhere;
  opacity: 0;
  transform: translateX(-2px);
  pointer-events: none;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out), transform var(--tor-motion-fast) var(--tor-ease-out);
}
.nav-info-tip.shown {
  opacity: 1;
  transform: translateX(0);
}
@media (prefers-reduced-motion: reduce) {
  .nav-info-tip {
    transition: none;
  }
}
</style>
