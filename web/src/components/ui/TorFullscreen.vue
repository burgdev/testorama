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
  }>(),
  { urlKey: 'fs', subtitle: undefined },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'pane-keydown', ev: KeyboardEvent): void
}>()

const uid = useId().replace(/[^a-zA-Z0-9-]/g, '')
const panelId = `tor-fs-${uid}`
const titleId = `${panelId}-t`

const panelEl = ref<HTMLElement | null>(null)
const teleportTarget = ref<HTMLElement | null>(null)
const closing = ref(false)
/** the grow animation's start rect (null = the plain reveal) */
const fromStyle = ref<{ transform: string; borderRadius?: string } | null>(null)
// NOT a ref (the stack's identity checks need the raw object)
let layer: LayerHandle | null = null
let closingEntry: LayerHandle | null = null
let exitTimer: ReturnType<typeof setTimeout> | undefined

/** the grow animation's from-rect (kept for the exit shrink; null =
 *  the plain reveal — no anchor was known at open time) */
let openRect: DOMRect | null = null
/** the FLIP: from the anchor rect to the viewport — translate + scale
 *  (transform only, §6.5); the host's surface stays untouched.
 *  THE GROW MATH (the fix-round ruling): with transform-origin
 *  TOP-LEFT, the translate must carry the anchor's own top-left
 *  corner — `translate(rect.left, rect.top)`. The old negated
 *  centre-delta translate placed the scaled panel at the anchor's
 *  MIRROR POINT through the viewport centre, so a bottom-right
 *  opener grew from the top-left and vice versa. */
function styleFromRect(rect: DOMRect): { transform: string; transformOrigin: string } {
  const vw = window.innerWidth
  const vh = window.innerHeight
  const sx = vw > 0 ? rect.width / vw : 1
  const sy = vh > 0 ? rect.height / vh : 1
  return {
    transform: `translate(${rect.left}px, ${rect.top}px) scale(${sx}, ${sy})`,
    transformOrigin: 'top left',
  }
}

function openNow(): void {
  if (layer) return
  openRect = takePendingRect()
  fromStyle.value = openRect ? styleFromRect(openRect) : null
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
  void nextTick(() => panelEl.value?.focus())
  if (openRect) {
    requestAnimationFrame(() => {
      // clear the from-style so the panel transitions to identity
      requestAnimationFrame(() => {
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
      ? { ...fromStyle.value, transition: 'transform var(--tor-motion-slow) var(--tor-ease-move)' }
      : { transition: 'transform var(--tor-motion-slow) var(--tor-ease-move)' },
)
</script>

<template>
  <Teleport :to="teleportTarget ?? 'body'">
    <div
      v-if="open || closing"
      :id="panelId"
      ref="panelEl"
      class="tor-fs"
      :class="{ 'tor-fs-closing': closing }"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="titleId"
      data-testid="tor-fullscreen"
      tabindex="-1"
      :style="panelStyle"
      @keydown="emit('pane-keydown', $event)"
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
            type="button"
            class="tor-fs-x"
            data-testid="tor-fullscreen-close"
            :aria-label="`Close ${title}`"
            @click="emit('close')"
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
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
  outline: none;
  will-change: transform;
}
.tor-fs-closing {
  opacity: 0;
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
