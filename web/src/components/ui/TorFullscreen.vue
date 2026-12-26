<script setup lang="ts">
/**
 * THE fullscreen primitive (add-design-system S-N, DESIGN.md §7.4/
 * §7.5 rung 5): immersing in ONE artifact that needs the whole
 * viewport — a long traceback, an attachment, a description, a big
 * chart. "If you could drop it in an `<img>` or a code block, it is
 * fullscreen; if it has its own navigation, it is zen" (§7.5).
 *
 * THE URL LAW (§7.4): the state is SHAREABLE — `?fs=<kind>:<key>`
 * through `composables/useOverlayRoute.ts` ("look at this trace" is a
 * link). The host derives `open` from the route; `url-key="fs"` is
 * the marker (L19) and the documentation. The component is
 * CONTROLLED: every close path emits `close` and the host writes the
 * URL (the composable's closeOverlay).
 *
 * THE ENGINE (§7.3): NOT Naive — a hand-rolled fixed overlay in the
 * layer's OWN body container (the whole viewport IS the panel). A
 * MODAL layer: inert background, Esc closes (the stack's one owner),
 * focus moves to the heading on open and returns to the opener (the
 * "Open fullscreen" button) on close.
 *
 * THE WINDOWED FORM (openspec fix-attachment-viewer-ux, R2): a host may
 * ask for the rung drawn as a window over the page (`windowed`): from 1024
 * up a box of 90 % by 80 % of the window on a dimmed page, with Maximize
 * and a press outside that closes; below that the whole viewport as ever.
 * It stays this rung — the URL key, the modal layer, Escape, Back, the
 * focus and the growth are the same. A resize changes the form alone.
 *
 * THE MOTION (§7.5's spatial tier): the fullscreen GROWS from the
 * source element's rect — transform only (translate + scale from the
 * anchor rect to the full viewport), the move curve, 320ms; the exit
 * shrinks back. Reduced motion: the 80ms opacity fade (§6.4's token
 * block re-steps it). The anchor rect comes from
 * `takePendingRect()` (the composable captured it at open time).
 */
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { popLayer, pushLayer, retakeLayer, takePendingRect, type LayerHandle } from '@/components/ui/layers'
import TorIcon from '@/components/ui/TorIcon.vue'
import { useViewport } from '@/lib/viewport'

/** the exit's duration: the layer pops when the SHRINK (the slow
 *  motion token, 320ms — the same duration the panel's transition
 *  uses) has fully run; the opacity fade rides the fast token inside
 *  it. The fix-round ruling: popping at the fast 120ms cut the
 *  320ms shrink to its first third. */
const EXIT_MS = 320

const props = withDefaults(
  defineProps<{
    /** the URL-derived open state (controlled: the host owns it —
     *  `useOverlayRoute().isOpen`) */
    open: boolean
    /** the query key the fullscreen state lives in (§7.4's URL law;
     *  the L19 marker) */
    urlKey?: string
    /** the artifact's heading (the accessible name; focus target) */
    title: string
    /** extra context beside the title (the entity name, a meta line) */
    subtitle?: string
    /** draw it as a window over the page where the window has room */
    windowed?: boolean
  }>(),
  { urlKey: 'fs', subtitle: undefined, windowed: false },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'pane-keydown', ev: KeyboardEvent): void
}>()

const { wide } = useViewport()
/** the windowed form is on screen: asked for, and there is room */
const inWindow = computed(() => props.windowed && wide.value)
/** the window given the whole viewport: a glance, not a place — never in
 *  the URL, forgotten with the close */
const maximized = ref(false)

/** A PRESS OUTSIDE CLOSES when it BEGAN outside: a text selection dragged
 *  from the file and released past the edge is no wish to close */
let pressedOutside = false
function onScrimClick(): void {
  // the scrim outlives the close by the shrink: a click on it then is not
  // one more close (under the full-size view it would close that too)
  if (pressedOutside && props.open) emit('close')
  pressedOutside = false
}

/** the same for a second press on Close while the panel shrinks */
function onCloseClick(): void {
  if (props.open) emit('close')
}

const uid = useId().replace(/[^a-zA-Z0-9-]/g, '')
const panelId = `tor-fs-${uid}`
const titleId = `${panelId}-t`

const panelEl = ref<HTMLElement | null>(null)
const teleportTarget = ref<HTMLElement | null>(null)
const closing = ref(false)
/** the grow animation's start rect (null = the plain reveal) */
const fromStyle = ref<{ transform: string; borderRadius?: string } | null>(null)
/** the start rect is being set on a panel already in the page: no motion */
const placing = ref(false)
// NOT a ref (the stack's identity checks need the raw object)
let layer: LayerHandle | null = null
let closingEntry: LayerHandle | null = null
let exitTimer: ReturnType<typeof setTimeout> | undefined

/** the grow animation's from-rect (kept for the exit shrink; null =
 *  the plain reveal — no anchor was known at open time) */
let openRect: DOMRect | null = null
/** the panel's own box, transforms aside (the offsets ignore them): the
 *  viewport, or the window the windowed form draws */
function panelBox(): { left: number; top: number; width: number; height: number } {
  const el = panelEl.value
  return el?.offsetWidth
    ? { left: el.offsetLeft, top: el.offsetTop, width: el.offsetWidth, height: el.offsetHeight }
    : { left: 0, top: 0, width: window.innerWidth, height: window.innerHeight }
}

/** the FLIP: from the anchor rect to the panel's box — translate + scale
 *  (transform only, §6.5); the host's surface stays untouched.
 *  THE GROW MATH (the fix-round ruling): with transform-origin
 *  TOP-LEFT, the translate must carry the anchor's own top-left
 *  corner — `translate(rect.left, rect.top)`. The old negated
 *  centre-delta translate placed the scaled panel at the anchor's
 *  MIRROR POINT through the viewport centre, so a bottom-right
 *  opener grew from the top-left and vice versa. */
function styleFromRect(rect: DOMRect): { transform: string; transformOrigin: string } {
  const to = panelBox()
  const sx = to.width > 0 ? rect.width / to.width : 1
  const sy = to.height > 0 ? rect.height / to.height : 1
  return {
    transform: `translate(${rect.left - to.left}px, ${rect.top - to.top}px) scale(${sx}, ${sy})`,
    transformOrigin: 'top left',
  }
}

function openNow(): void {
  if (layer) return
  openRect = takePendingRect()
  maximized.value = false
  // a window's box is known once it is in the page (below); the whole
  // viewport is known now
  const inPage = !!openRect && props.windowed
  fromStyle.value = openRect && !inPage ? styleFromRect(openRect) : null
  const entry = pushLayer({
    id: panelId,
    modal: true,
    urlBacked: true,
    focusOnOpen: true,
    close: () => requestClose(),
  })
  layer = entry
  teleportTarget.value = entry.root
  // §7.5: focus on open = the artifact's heading (the panel is
  // labelled by it); the stack returns focus to the opener on close
  void nextTick(() => {
    panelEl.value?.focus()
    if (openRect && inPage) {
      placing.value = true
      fromStyle.value = styleFromRect(openRect)
    }
  })
  if (openRect) {
    requestAnimationFrame(() => {
      // clear the from-style so the panel transitions to identity
      requestAnimationFrame(() => {
        placing.value = false
        fromStyle.value = null
      })
    })
  }
}

/** user close paths: fullscreen has no dirty contract (an artifact
 *  viewer); every path emits and the host drops `?fs=` */
function requestClose(): void {
  emit('close')
}

function beginClose(): void {
  const entry = layer
  if (!entry) return
  layer = null
  closing.value = true
  closingEntry = entry
  // shrink back toward the anchor the fullscreen grew from (the
  // open-time rect; a plain reveal just fades)
  fromStyle.value = openRect ? styleFromRect(openRect) : null
  clearTimeout(exitTimer)
  exitTimer = setTimeout(() => {
    exitTimer = undefined
    closing.value = false
    closingEntry = null
    popLayer(entry)
  }, EXIT_MS)
}

watch(
  () => props.open,
  (isOpen) => {
    // THE RETAKE (the S6 fix round, mirroring TorPopover's opus-review
    // fix): `open` flipping TRUE again while the exit shrink is still
    // running (a deep-link seed's base-entry dance, a fast Back-
    // Forward) must CANCEL the close and take the layer back — the
    // old guard (`!closing.value`) skipped the open, the timer popped
    // the layer, and the panel sat closed under a truthy `open` prop
    if (isOpen && closing.value) {
      const entry = closingEntry
      if (entry) {
        clearTimeout(exitTimer)
        exitTimer = undefined
        closing.value = false
        closingEntry = null
        layer = entry
        maximized.value = false
        retakeLayer(entry)
        // re-grow from the same anchor (the shrink reverses — the
        // transform-only law holds; no second layer is ever pushed)
        fromStyle.value = openRect ? styleFromRect(openRect) : null
        requestAnimationFrame(() => {
          requestAnimationFrame(() => {
            fromStyle.value = null
          })
        })
      }
      return
    }
    if (isOpen && !layer) openNow()
    else if (!isOpen && layer) beginClose()
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  clearTimeout(exitTimer)
  for (const entry of [layer, closingEntry]) {
    if (entry) popLayer(entry)
  }
  layer = null
  closingEntry = null
})

const panelStyle = computed(() =>
  closing.value && fromStyle.value
    ? { ...fromStyle.value, transition: `transform var(--tor-motion-slow) var(--tor-ease-move), opacity var(--tor-motion-fast) var(--tor-ease-in)` }
    : fromStyle.value
      ? { ...fromStyle.value, transition: placing.value ? 'none' : 'transform var(--tor-motion-slow) var(--tor-ease-move)' }
      : { transition: 'transform var(--tor-motion-slow) var(--tor-ease-move)' },
)
</script>

<template>
  <Teleport :to="teleportTarget ?? 'body'">
    <!-- the dimmed page around a window: a press on it closes -->
    <div
      v-if="inWindow && (open || closing)"
      class="tor-fs-scrim"
      :class="{ 'tor-fs-closing': closing }"
      data-testid="tor-fullscreen-scrim"
      @pointerdown="pressedOutside = true"
      @click="onScrimClick"
    />
    <div
      v-if="open || closing"
      :id="panelId"
      ref="panelEl"
      class="tor-fs"
      :class="{
        'tor-fs-closing': closing,
        'tor-fs-windowed': windowed,
        'tor-fs-window': inWindow,
        'tor-fs-max': inWindow && maximized,
      }"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="titleId"
      data-testid="tor-fullscreen"
      tabindex="-1"
      :style="panelStyle"
      @keydown="emit('pane-keydown', $event)"
      @pointerdown="pressedOutside = false"
    >
      <header class="tor-fs-bar">
        <span class="tor-fs-heading">
          <span
            :id="titleId"
            class="tor-fs-title"
          >{{ title }}</span>
          <span
            v-if="subtitle"
            class="tor-fs-sub"
          >{{ subtitle }}</span>
        </span>
        <span class="tor-fs-actions">
          <slot name="actions" />
          <button
            v-if="inWindow"
            type="button"
            class="tor-fs-x tor-fs-max-btn"
            data-testid="tor-fullscreen-max"
            :aria-label="maximized ? 'Restore' : 'Maximize'"
            :title="maximized ? 'Restore' : 'Maximize'"
            @click="maximized = !maximized"
          >
            <TorIcon
              :name="maximized ? 'exit-fullscreen' : 'fullscreen'"
              :size="14"
            />
          </button>
          <button
            type="button"
            class="tor-fs-x"
            data-testid="tor-fullscreen-close"
            :aria-label="`Close ${title}`"
            @click="onCloseClick"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </span>
      </header>
      <!-- the artifact owns the scroll; overscroll contained (§7.3's
           scroll law — the layer's own scroller, never the page) -->
      <div
        class="tor-fs-body"
        data-testid="tor-fullscreen-body"
      >
        <slot />
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
/* the fullscreen: the whole viewport IS the panel — a modal surface
 * with the overlay background, entering by the grow transform (the
 * inline style carries the from-rect; the class below is the rest) */
.tor-fs {
  position: fixed;
  inset: 0;
  z-index: 1;
  /* the growth's from-rect is computed for this origin, and its inline style
   * goes while the transform still runs */
  transform-origin: top left;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
  outline: none;
  will-change: transform;
}
.tor-fs-closing {
  opacity: 0;
}
/* ── the windowed form: a box in the middle of the viewport (the panel stays
 * `fixed; inset: 0`, the margins centre it), over the dimmed page */
.tor-fs-window {
  margin: auto;
  width: 90%;
  height: max(80%, min(320px, 100%));
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pane);
  box-shadow: var(--tor-shadow-overlay);
  overflow: hidden;
}
/* Maximize: the whole viewport, the form a phone has */
.tor-fs-max {
  width: 100%;
  height: 100%;
  border: 0;
  border-radius: 0;
}
.tor-fs-scrim {
  position: fixed;
  inset: 0;
  z-index: 1;
  background: var(--tor-scrim);
  transition: opacity var(--tor-motion-fast) var(--tor-ease-in);
  animation: tor-fade-in var(--tor-motion-base) var(--tor-ease-out);
}
.tor-fs-windowed .tor-fs-body {
  scrollbar-width: thin;
  scrollbar-color: var(--color-border-strong) transparent;
}
/* every control of a windowed host's header takes a finger */
@media (pointer: coarse) {
  .tor-fs-windowed .tor-fs-x,
  .tor-fs-windowed .tor-fs-max-btn {
    width: 44px;
    height: 44px;
  }
}
.tor-fs-bar {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.tor-fs-heading {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
}
.tor-fs-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.tor-fs-sub {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.tor-fs-actions {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.tor-fs-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.tor-fs-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tor-fs-body {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-4) var(--tor-space-4)
    calc(var(--tor-space-4) + env(safe-area-inset-bottom));
  /* NO width cap on the body: it is the viewport's width, and the
   * content owns its measure. A reading surface caps its own column
   * (the hosts' `min(760px, 100%)` and kin, the 75ch reading law of
   * DESIGN.md's typography section) and an artifact takes the width it
   * declares. A `fit-content` max-width here sized the body BY its
   * content, so every `width: 100%` inside it was cyclic
   * (a percentage of a box measured through that same percentage): the
   * ECharts modal's body measured its padding alone, 24px, and its
   * canvas drew 0 by 540 at 1440x900; a traceback's column shrank to
   * its longest line. */
  min-width: 0;
  width: 100%;
}
</style>
