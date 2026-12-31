<script lang="ts">
/** MODULE scope (one per MODULE — not per instance; the opus-review
 *  fix round): the outside-pointerdown registry and the ONE document
 *  listener live here so N open popovers still register exactly one
 *  listener (§3.6's one-listener law — in <script setup> every
 *  instance got its own registry and its own listener).
 */
import type { LayerHandle } from '@/components/ui/layers'
import { layerOf } from '@/components/ui/layers'

interface OutsideReg {
  /** the registered layer — the descendant walk needs the handle,
 *  not just the container (M3a amended) */
  layer: LayerHandle
  root: HTMLElement
  trigger: HTMLElement | null
  close: () => void
}
const openRegs = new Set<OutsideReg>()
let docListener = false

function onDocPointerdown(event: PointerEvent): void {
  const target = event.target
  if (!(target instanceof Element)) return
  for (const reg of [...openRegs]) {
    if (reg.root.contains(target)) continue
    if (reg.trigger && reg.trigger.contains(target)) continue
    // a pointerdown inside a DESCENDANT layer is not outside this
    // popover either (M3a amended): every panel lives in its OWN
    // container now, so the child's panel is no longer inside this
    // popover's root — walk the target's layer ancestry instead
    let anc: LayerHandle | null = layerOf(target)
    let inDescendant = false
    while (anc && !inDescendant) {
      if (anc === reg.layer) inDescendant = true
      else anc = anc.parent
    }
    if (inDescendant) continue
    reg.close()
  }
}
</script>

<script setup lang="ts">
/**
 * THE popover engine (add-design-system S2, DESIGN.md §3.6): a thin
 * wrapper over NPopover that owns everything Naive leaves to the
 * caller. Replaces the 18 hand-rolled popovers (§1.2) as the zones
 * migrate; S3's entity card rides it.
 *
 * WHAT THE WRAPPER ADDS (the §3.6 list):
 *  - `:animated="false"` on NPopover (§3.6): Naive's own motion is
 *    OFF inside every wrapper — all motion is token-driven (the
 *    `tor-pop` enter preset; a 120ms opacity-only exit), so the
 *    reduced-motion token block covers it (L10).
 *  - THE TELEPORT TARGET IS OURS (§7.3 M3a, AMENDED by the opus-review
 *    fix round): EVERY popover renders in its OWN non-modal container —
 *    including one opened inside a modal layer. It is still that
 *    layer's CHILD for the sibling/parent rules, and the inert rule
 *    already exempts its container (a non-modal container above the
 *    top modal is never inert). The original "teleport into the
 *    parent's container" wording is RETIRED: it left the popover's
 *    own registered container EMPTY, and everything the stack keys on
 *    containers — the outside-pointerdown check, focus-on-close,
 *    layerOf — read the empty container, so a click inside the panel
 *    closed it, a third nesting level mis-parented, and Esc dropped
 *    focus to <body>.
 *  - dialog/menu/listbox semantics (`kind`), the trigger's aria wiring
 *    (`aria-expanded`/`haspopup`/`controls`) through the trigger slot.
 *  - Esc closes and returns focus to the trigger — through the LAYER
 *    STACK's one capture-phase listener (§7.3), never a local one.
 *  - Outside `pointerdown` closes: ONE document listener for the
 *    whole app (MODULE scope, shared by every instance), registered
 *    only while a popover is open (the 3N leak of DefectTooltip's
 *    per-instance listeners, fixed — and actually ONE, not one per
 *    instance).
 *  - SIBLINGS REPLACE, CHILDREN NEST (§3.4): opening closes any open
 *    popover with the same layer parent; a popover opened from inside
 *    an open layer nests above it and the parent stays open.
 *  - Route close: the layer is transient — the router binding's
 *    `closeTransient()` (§7.3) closes it on every confirmed route
 *    change. No router import here (the tier law, L5).
 *  - THE RESIZE RULE (§3.6): closes on a `visualViewport` WIDTH
 *    change (orientation, a desktop resize); repositions without
 *    closing on height-only or scale changes (the soft keyboard and
 *    the collapsing URL bar change only the height — closing a picker
 *    because its own input focused the keyboard is a bug).
 *  - Triggers: `click` toggles; `hover-click` previews on a MOUSE
 *    pointerenter (300ms in, 150ms out unless the pointer is in the
 *    content — per event, never a `(hover: hover)` media query: a
 *    hybrid laptop previews for the trackpad and pins on tap) and
 *    click PINS — including a click on an ALREADY-OPEN preview; a
 *    re-click during the exit fade CANCELS the close and, when the HOST
 *    began that close (its own `open` false: a pick), reports `update:open`
 *    true once more (fix-popover-engine-retake, item 2: the host's `open`
 *    reads false through that fade, and an unreported retake left a live
 *    layer under an unmounted panel — the ghost, a trigger answering
 *    nothing); a close the ENGINE began (Escape, Back, a route change, the
 *    trigger's own second click) reports nothing: the host's `open` never
 *    left true. The report is read from the prop AT THE RETAKE, however it
 *    came to read true: a host that sets its `open` true itself inside the
 *    fade is told nothing. `manual` is v-model only.
 *  - THE PREVIEW FOCUS LAW (§3.4, the opus-review fix round): a
 *    preview "does not take focus" — and it must not GIVE focus
 *    either. The layer's `opener` is registered only once the
 *    popover is PINNED (openNow(true)/pinOpen); a preview closes
 *    with `opener: null`, so the stack's body-focus return clause
 *    can never land focus on the trigger after a hover sweep (Space
 *    opening a card nobody focused, SRs announcing phantom focus).
 *    The trigger slot also exposes `pin` (pins + focuses from ANY
 *    open state — the ArrowDown entry: setting v-model open on an
 *    already-open preview is a no-op, so keyboard users need an
 *    explicit action).
 *  - Menu/listbox arrow roving is NOT here (§3.6): pickers keep their
 *    own roving; they adopt this component's open/close/outside/Esc
 *    core.
 *  - THE TAB CONTRACT (fix-a11y-floors-and-popovers, design 1 — R1: a
 *    popover sits right after its trigger in the Tab order; R2: focus
 *    leaving closes it; R3: `aria-modal` only where modal). Seven
 *    clauses, every kind, while a popover is PINNED (a hover preview
 *    keeps the preview focus law above and is outside the contract):
 *      K1  ESCAPE closes the topmost layer and returns focus to the
 *          trigger, through the layer stack's one capture-phase
 *          listener (`layers.ts` `onEsc`). No local Escape handler (L15).
 *      K2  OPENING PINNED (click, Enter, Space, the slot's `pin`) moves
 *          focus into the panel — WITH `preventScroll` (fix-popover-
 *          engine-retake, item 1: the follower places the panel one task
 *          after it mounts, and a plain focus on the unplaced panel
 *          scrolls a document that can scroll to the end of the body;
 *          `focusPanelInPlace` below carries the why). K5's entry keeps the plain
 *          focus: its panel is placed.
 *      K3  TAB OUT OF THE END: Tab from the panel's last tabbable
 *          control (or from a panel holding none, or from a non-tabbable
 *          child — a roving menu's item) closes the popover and lands on
 *          the first tabbable element after the trigger in document
 *          order, inside the trigger's own layer (the app outside every
 *          layer when the trigger sits in none), skipping inert and
 *          hidden elements. None found: the trigger.
 *      K4  SHIFT+TAB OUT OF THE START closes and returns focus to the
 *          trigger.
 *      K5  TAB FROM THE TRIGGER of an open `dialog` or `menu` enters the
 *          panel (its first tabbable control, else the panel); a
 *          `listbox` is exempt — a picker's field keeps focus while its
 *          list is open, and Tab there is the field's own. Shift+Tab from
 *          the trigger is never intercepted.
 *      K6  FOCUS LEAVING: a focus move from the panel OR the trigger to
 *          an element that is neither the trigger, nor the panel, nor
 *          this layer's container (Naive's nested select menus render in
 *          it), nor a descendant layer's container closes the popover
 *          and focus stays where it went. Focus moving to nothing (a
 *          removed node, the window losing focus) does not close it.
 *          The move's TARGET is read (`focusout` + `relatedTarget`),
 *          never a timer.
 *      K7  `aria-modal` only where modal: a popover panel never carries
 *          it (TorDialog, TorSheet and TorFullscreen's dialogs do).
 *    The handlers ride the two elements the popover owns — K3/K4/K6 on
 *    the panel element, K5/K6 on the trigger element through
 *    `addEventListener` while pinned — never a window or document
 *    keydown listener (L15), and never through the trigger slot props: a
 *    host may bind its own `@keydown` on the trigger
 *    (`MilestoneRowMenu.vue` does, for ArrowUp and ArrowDown) and a
 *    slot-prop handler would merge with it (`probeTrigger`).
 */
import { Comment, computed, Fragment, nextTick, onBeforeUnmount, ref, useId, useSlots, watch, type VNode } from 'vue'
import { NPopover, type PopoverPlacement } from 'naive-ui'
import {
  closeSiblings,
  popLayer,
  pushLayer,
  retakeLayer,
} from '@/components/ui/layers'

/** ── THE TAB CONTRACT's readers (fix-a11y-floors-and-popovers, design 1) ──
 * The tabbable candidates inside a root, in document order. */
const TABBABLE_SELECTOR = 'a[href], button, input, select, textarea, [tabindex], audio[controls], video[controls], summary'

/** does this candidate take focus? Not `tabindex="-1"`, not disabled
 *  (a control inside a disabled fieldset included), not inert, not
 *  `[hidden]`, not inside a `display: none` ancestor, not hidden by
 *  `visibility`, and painted — the rect check only where a layout engine
 *  exists (jsdom has none: every rect is empty there). */
function isTabbable(el: HTMLElement): boolean {
  if (el.getAttribute('tabindex') === '-1') return false
  if (el.matches(':disabled') || el.closest('[inert], [hidden]')) return false
  if (el instanceof HTMLInputElement && el.type === 'hidden') return false
  for (let a: HTMLElement | null = el; a; a = a.parentElement) {
    if (a.style.display === 'none' || (a === el && a.style.visibility === 'hidden')) return false
  }
  if (document.documentElement.clientWidth > 0 && el.getClientRects().length === 0) return false
  return true
}

function tabbablesIn(root: ParentNode): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(TABBABLE_SELECTOR)).filter(isTabbable)
}

/** THE STEP's reader (fix-switcher-overflow-tab-trap, design 3): a child
 *  that carries no `tabindex` attribute and is a scroll container with
 *  scrollable overflow on a scrolling axis (computed `overflow` auto or
 *  scroll). The HTML Standard counts a scrollable region among the
 *  focusable areas and leaves its Tab order to the user agent; Chromium
 *  since 132 and Firefox put one in the Tab order, Safari none. A keydown
 *  that targets such an element is the measure: the platform put the focus
 *  there, so the engine reads it as a step of the panel's order, not as a
 *  stop it cannot see (`tabindex` reads -1 on it: the platform cannot be
 *  asked). An explicit `tabindex` keeps the author's word. */
function isScrollStep(el: HTMLElement): boolean {
  if (el.hasAttribute('tabindex')) return false
  const cs = getComputedStyle(el)
  const scrolls = (v: string): boolean => v === 'auto' || v === 'scroll'
  return (scrolls(cs.overflowY) && el.scrollHeight > el.clientHeight) ||
    (scrolls(cs.overflowX) && el.scrollWidth > el.clientWidth)
}

/** hover preview timings (§3.4/§6.2): 300ms in, 150ms out */
const HOVER_IN_MS = 300
const HOVER_OUT_MS = 150
/** the exit opacity fade (§6.2 reveal tier): exit is the
 *  next-faster duration, opacity only */
const EXIT_MS = 120

const props = withDefaults(
  defineProps<{
    open: boolean
    trigger?: 'click' | 'hover-click' | 'manual'
    placement?: PopoverPlacement
    /** the aria semantics of the panel */
    kind?: 'dialog' | 'menu' | 'listbox'
    /** the panel's accessible name (its aria-label) */
    label: string
    /** fixed panel width (the entity card passes --tor-card-w); omit
     *  for content-sized menus */
    width?: number
    disabled?: boolean
    /** THE PANEL SHIFTS ITSELF INTO THE VIEWPORT (improve-dashboards-2
     *  R6.3, fix round 2; fix-popover-wrapper-overhang): Naive's
     *  follower's flip mirrors a placement and leaves the
     *  panel where it lands, so a fixed-width card near either side edge
     *  runs past it at a narrow viewport (fix-run-switcher-popover-390).
     *  With this prop the card's box is read once placed — and AGAIN
     *  while the panel is open, whenever the card's box changes (its own
     *  size, or the follower's re-placement of the wrapper:
     *  fix-popover-engine-retake, item 4, `watchShiftAgain`) — and
     *  the shift lands as an inline `translate` on the follower's
     *  WRAPPER (`.v-binder-follower-content`; the card rides it, so the
     *  page never widens past the viewport), bringing both edges inside
     *  the house's 8px gutter (the right edge first, then the left when
     *  the card is wider than the room). Hosts pass the prop, never
     *  reach for the card or the wrapper. */
    shiftIntoView?: boolean
  }>(),
  { trigger: 'click', placement: 'bottom-start', kind: 'dialog', disabled: false, width: undefined, shiftIntoView: false },
)

const emit = defineEmits<{
  'update:open': [open: boolean]
  /** true at the start of a close (the exit fade), false when the close is
   *  taken back and when it has ended: `update:open` comes at the end only */
  closing: [closing: boolean]
}>()
const slots = useSlots()

const triggerEl = ref<HTMLElement | null>(null)
const panelEl = ref<HTMLElement | null>(null)
const pinned = ref(false)
const closing = ref(false)
const teleportTarget = ref<HTMLElement | null>(null)
// NOT a ref: a ref would deep-proxy the entry (reactive), and the
// stack's indexOf(proxy) would miss the raw object — popLayer would
// no-op and the layer would leak. Nothing renders FROM this handle,
// so a plain let is the correct store.
let layer: LayerHandle | null = null
/** the layer whose exit fade is mid-flight (popped when it ends;
 *  re-taken by a cancel-exit re-click; popped on unmount so a
 *  mid-fade teardown cannot leak it) */
let closingEntry: LayerHandle | null = null
const uid = useId()
const panelId = `tor-pop-${uid.replace(/[^a-zA-Z0-9-]/g, '')}`

let hoverInTimer: ReturnType<typeof setTimeout> | undefined
let hoverOutTimer: ReturnType<typeof setTimeout> | undefined
let exitTimer: ReturnType<typeof setTimeout> | undefined

function setTriggerEl(el: unknown): void {
  triggerEl.value = el instanceof HTMLElement ? el : null
}

/** the trigger slot props: identity, aria and the mode's own event
 *  handlers — `v-bind` them onto the trigger element verbatim */
const triggerProps = computed<Record<string, unknown>>(() => {
  const base: Record<string, unknown> = {
    id: `${panelId}-t`,
    'aria-haspopup': props.kind,
    'aria-expanded': props.open,
    'aria-controls': props.open ? panelId : undefined,
    ref: setTriggerEl,
  }
  if (props.disabled) return base
  if (props.trigger === 'click') {
    base.onClick = () => {
      if (closing.value || !props.open) openNow(true)
      else closeNow()
    }
  } else if (props.trigger === 'hover-click') {
    base.onPointerenter = (e: PointerEvent) => {
      if (e.pointerType !== 'mouse') return // per EVENT, not per device (§3.4)
      clearTimeout(hoverOutTimer)
      if (props.open) return
      clearTimeout(hoverInTimer)
      hoverInTimer = setTimeout(() => openNow(false), HOVER_IN_MS)
    }
    base.onPointerleave = () => {
      clearTimeout(hoverInTimer)
      if (props.open && !pinned.value) scheduleHoverClose()
    }
    base.onClick = () => {
      if (props.open && pinned.value && !closing.value) closeNow()
      else openNow(true) // pins an open preview; cancels a closing exit
    }
  }
  return base
})

/** cancel a pending hover-out (the pointer entered the content — the
 * 150ms grace keeps the preview alive between trigger and panel) */
function cancelHoverClose(): void {
  clearTimeout(hoverOutTimer)
}

function scheduleHoverClose(): void {
  clearTimeout(hoverOutTimer)
  hoverOutTimer = setTimeout(() => {
    if (!pinned.value) closeNow()
  }, HOVER_OUT_MS)
}

/** THE ENGINE's OWN FOCUS ON ITS PANEL (fix-popover-engine-retake, item 1 —
 *  design 1): it carries `preventScroll`, at the open, at a pin and at a
 *  retake alike. The follower places the panel one task AFTER it mounts (this
 *  focus rides the flush promise, queued in `openNow`; vueuc's placement
 *  rides a watcher's own nextTick registered INSIDE the flush, so it runs
 *  one microtask later), and a PLAIN focus on the unplaced panel — its box
 *  at the end of the body, where the layer's container stands in flow —
 *  scrolls a document that can scroll: measured on the Settings General
 *  section, 467px at 390 with the panel off-screen above, at every width up
 *  to 1024. The panel's room is the follower's (L38: the engine owns its
 *  room) and a scroll is never the engine's intent; the option changes
 *  nothing where nothing would scroll (the placed panel of a pin or a
 *  retake). K5's entry (`focusPanelStart`) keeps the plain focus: its panel
 *  is placed, and revealing a control below the fold of a tall panel is the
 *  browser's own Tab semantics. */
function focusPanelInPlace(): void {
  panelEl.value?.focus({ preventScroll: true })
}

/** pin an open preview (a click on an already-open hover preview —
 * §3.4; the opus-review fix round: openNow early-returned here
 * before, so preview → click → leave closed a popover the reader
 * had just pinned) */
function pinOpen(): void {
  pinned.value = true
  clearTimeout(hoverInTimer)
  clearTimeout(hoverOutTimer)
  registerOpener(layer)
  armTrigger()
  void nextTick(focusPanelInPlace)
}

/** §3.4's focus law, the sweep bug's fix (the opus-review fix
 *  round): a PREVIEW pushes its layer with `opener: null` (a closing
 *  preview must never MOVE focus — the stack's body-focus return
 *  clause would otherwise land focus on the trigger after every
 *  sweep). Pinning registers the trigger as the opener so Esc and
 *  outside-close return focus per §3.4. layers.ts owns the field
 *  but exposes no setter (and is another lane's zone file) — the
 *  write is deliberate, onto the ONE entry this popover pushed. */
function registerOpener(entry: LayerHandle | null): void {
  if (!entry || !triggerEl.value) return
  ;(entry as unknown as { opener: HTMLElement | null }).opener = triggerEl.value
}

/** the trigger slot's PIN action: pin + focus from ANY open state —
 *  closed opens focused; an open preview pins; a pinned panel
 *  refocuses. Setting the v-model is NOT enough on an open preview
 *  (the watch never fires — open is already true; the review's
 *  ArrowDown repro), so keyboard consumers call this instead. */
function pin(): void {
  openNow(true)
}

/** open: register a NON-MODAL transient layer whose container IS the
 * teleport target (its OWN container — M3a amended), replace
 * same-parent siblings, arm the outside listener + viewport rule */
function openNow(focusPanel: boolean): void {
  if (props.disabled) return
  if (closing.value) {
    // a re-click DURING the exit fade cancels the close: the layer is
    // still in the stack — take it back (the 120ms lock used to
    // swallow the click; opus-review should-fix 11). The retake
    // UN-ARMS the stack's closeRequested flag (the fix-round
    // stale-flag ruling): a cancelled exit must not leave the entry
    // skipped by every later Back
    const entry = closingEntry
    if (!entry) return
    clearTimeout(exitTimer)
    exitTimer = undefined
    closing.value = false
    emit('closing', false)
    closingEntry = null
    layer = entry
    retakeLayer(entry)
    pinned.value = focusPanel
    if (focusPanel) {
      registerOpener(entry)
      armTrigger()
    }
    registerOutside()
    watchViewport()
    // THE RETAKE REPORTS TO A HOST THAT BEGAN THE CLOSE (fix-popover-engine-
    // retake, item 2 — design 2): read from the PROP here, however it came
    // to read true. A host that closed the popover itself (a pick:
    // `open.value = false`) reads false through the fade; the retake clears
    // `closing`, so `:show="open || closing"` would fall to false and
    // NPopover would unmount the panel UNDER the live layer — the ghost the
    // trigger could not clear. After a close the ENGINE began (Escape, Back,
    // a route change, the trigger's own second click) the prop still reads
    // true: nothing is reported, for a second true would run every
    // `@update:open` listener again for no state change (the milestone
    // picker's `onOpen(true)` clears its typed search). A host that sets its
    // `open` true ITSELF inside the fade reaches this branch through the
    // watcher with the prop already true: told nothing. The emit runs in
    // this handler, before the flush: the host's `open` is true again when
    // the panel's show is read, and the panel never unmounts.
    if (!props.open) emit('update:open', true)
    if (focusPanel) void nextTick(focusPanelInPlace)
    return
  }
  if (layer) {
    pinOpen() // already open (a preview): this click PINS it
    return
  }
  pinned.value = focusPanel
  const parent = layerOf(triggerEl.value)
  const entry = pushLayer({
    id: panelId,
    modal: false,
    urlBacked: false,
    parent,
    // a PREVIEW registers NO opener (the §3.4 preview focus law —
    // see registerOpener); pinning fills it in
    opener: focusPanel ? triggerEl.value : null,
    focusOnOpen: false,
    close: () => closeNow(),
  })
  layer = entry
  teleportTarget.value = entry.root // its OWN container, always (M3a amended)
  closeSiblings(parent, entry)
  emit('update:open', true)
  registerOutside()
  watchViewport()
  if (focusPanel) {
    armTrigger()
    void nextTick(focusPanelInPlace)
  }
}

/** close: the exit fade is REAL (§6.2; opus-review should-fix 11) —
 * the panel stays mounted (`.tor-pop-closing`, opacity only) through
 * the 120ms fade; the layer pops when it ends (focus return +
 * container removal land then). The stack's close paths (Esc, Back,
 * route change) arrive here too. */
function closeNow(): void {
  const entry = layer
  if (!entry) return
  layer = null
  disarmTrigger()
  clearTimeout(hoverInTimer)
  clearTimeout(hoverOutTimer)
  pinned.value = false
  closing.value = true
  emit('closing', true)
  closingEntry = entry
  unregisterOutside()
  unwatchViewport()
  exitTimer = setTimeout(() => {
    exitTimer = undefined
    closing.value = false
    closingEntry = null
    emit('update:open', false)
    emit('closing', false)
    popLayer(entry)
  }, EXIT_MS)
}

// v-model driven opens/closes (manual mode and programmatic control)
watch(
  () => props.open,
  (isOpen) => {
    if (isOpen && !layer) openNow(true)
    else if (!isOpen && layer) closeNow()
  },
)

// ── the outside registration (the registry + the ONE listener are
// MODULE scope — see the <script> block above; §3.6) ────────────────

function registerOutside(): void {
  const entry = layer
  if (!entry) return
  // `closeNow` is one function object per instance: the registry entry
  // is this instance's, removable by identity
  openRegs.add({ layer: entry, root: entry.root, trigger: triggerEl.value, close: closeNow })
  if (!docListener) {
    docListener = true
    document.addEventListener('pointerdown', onDocPointerdown)
  }
}

function unregisterOutside(): void {
  for (const reg of [...openRegs]) {
    if (reg.close === closeNow) openRegs.delete(reg)
  }
  if (openRegs.size === 0 && docListener) {
    docListener = false
    document.removeEventListener('pointerdown', onDocPointerdown)
  }
}

// ── the resize rule (§3.6): width change closes; height-only or
// scale changes reposition (Naive recomputes on a window resize) ─────

let vvWidth = 0
let vvListening = false

function onViewportResize(): void {
  const vv = window.visualViewport
  if (!vv) return
  const widthChanged = Math.abs(vv.width - vvWidth) > 0.5
  vvWidth = vv.width
  if (widthChanged) {
    // orientation or a desktop resize: the anchor may have moved
    // under the panel — close (§3.6)
    closeNow()
    return
  }
  // height-only (the soft keyboard, the collapsing URL bar) or a
  // pinch-zoom scale change: REPOSITION, never close — closing a
  // picker because its own input focused the keyboard is the bug the
  // rule exists for. Naive recomputes placement on a window resize.
  window.dispatchEvent(new Event('resize'))
}

function watchViewport(): void {
  if (vvListening || !window.visualViewport) return
  vvListening = true
  vvWidth = window.visualViewport.width
  window.visualViewport.addEventListener('resize', onViewportResize)
}

function unwatchViewport(): void {
  if (!vvListening) return
  vvListening = false
  window.visualViewport?.removeEventListener('resize', onViewportResize)
}

/** THE MERGED-LISTENER WARNING (fix-web-followups, design 6). A host that
 *  binds the trigger slot props AND its own listener for an event the
 *  primitive owns (the dead tags menu, fix-web-red-set's zone E) gets both
 *  MERGED by Vue into an array; naive-ui's Popover wraps the trigger's
 *  onClick and calls the original AS A FUNCTION, so the click throws
 *  before either handler runs, by pointer and by keyboard. The convention
 *  ("bind the trigger slot props verbatim", web/styleguide/TorPopover.md)
 *  becomes structural: a dev build warns ONCE per instance, naming the
 *  event, the cause and the fix. No repair: a host's second handler is a
 *  defect to SEE, not to hide. Production builds carry no check. */
let warnedMergedListener = false

/** The trigger vnode AS THE HOST'S SLOT RENDERS IT (the first vnode after
 *  naive-ui's own flatten: comments skipped, fragments unwrapped). */
function firstTriggerVNode(nodes: VNode[]): VNode | null {
  for (const node of nodes) {
    if (node.type === Comment) continue
    if (node.type === Fragment) {
      const inner = firstTriggerVNode(node.children as VNode[])
      if (inner) return inner
      continue
    }
    return node
  }
  return null
}

/** THE PROBE (dev builds; the flag is read when it runs, never at module
 *  load): the host's trigger slot is read as the trigger RENDERS (the
 *  `probe` slot binding below returns undefined and renders nothing). Two
 *  facts force the slot as the source: a slot may not be invoked outside
 *  a render (Vue warns), and the mounted element carries only naive-ui's
 *  clone, whose onClick it has already replaced by a wrapper closing over
 *  the original. Only events the primitive ITSELF bound are inspected, so
 *  a disabled popover (it binds no handler) never warns; one of its events
 *  arriving as an ARRAY is a second listener merged over its own. Runs on
 *  the trigger's first render and every re-render; a warned instance
 *  stays silent. */
function probeTrigger(): undefined {
  if (!import.meta.env.DEV || warnedMergedListener) return undefined
  const bound = triggerProps.value
  const events = Object.keys(bound).filter((key) => key.startsWith('on'))
  if (events.length === 0) return undefined
  const merged = firstTriggerVNode(slots.trigger?.({ props: bound, open: props.open, pin: pin }) ?? [])?.props
  if (!merged) return undefined
  for (const key of events) {
    if (!Array.isArray(merged[key])) continue
    warnedMergedListener = true
    const event = `${key.slice(2, 3).toLowerCase()}${key.slice(3)}`
    console.warn(
      `[TorPopover] This trigger binds its own "${event}" listener next to the one the trigger slot props carry. ` +
        'Vue merges the two into an array; naive-ui calls the trigger\'s click as a function, so a merged click throws before either handler runs (a merged hover listener runs beside the primitive\'s own). ' +
        'Drop the host listener and bind the slot props verbatim (watch the open state instead).',
    )
    break
  }
  return undefined
}

onBeforeUnmount(() => {
  clearTimeout(hoverInTimer)
  clearTimeout(hoverOutTimer)
  clearTimeout(exitTimer)
  disarmTrigger()
  if (layer) {
    const entry = layer
    layer = null
    popLayer(entry)
  }
  if (closingEntry) {
    // a teardown mid-fade: the entry never reached its timer's pop —
    // pop it HERE or it leaks (the fade no longer pops eagerly)
    const entry = closingEntry
    closingEntry = null
    popLayer(entry)
  }
  // drop this instance's outside registration (its root is gone)
  for (const reg of [...openRegs]) {
    if (!reg.root.isConnected) openRegs.delete(reg)
  }
  if (openRegs.size === 0 && docListener) {
    docListener = false
    document.removeEventListener('pointerdown', onDocPointerdown)
  }
  unwatchViewport()
})

function onPanelPointerleave(): void {
  if (props.trigger === 'hover-click' && props.open && !pinned.value) scheduleHoverClose()
}

// ── THE TAB CONTRACT (fix-a11y-floors-and-popovers, design 1; the
// clauses K3 to K6 — see the header). The handlers ride the panel
// element (below, in the template) and the trigger element (armed
// through addEventListener while the popover is PINNED) ──────────────

/** pinned, open and not mid-exit: the only state the contract speaks in */
function isPinned(): boolean {
  return pinned.value && layer !== null && !closing.value
}

function armTrigger(el: HTMLElement | null = triggerEl.value): void {
  el?.addEventListener('keydown', onTriggerKeydown)
  el?.addEventListener('focusout', onTriggerFocusout)
}

function disarmTrigger(el: HTMLElement | null = triggerEl.value): void {
  el?.removeEventListener('keydown', onTriggerKeydown)
  el?.removeEventListener('focusout', onTriggerFocusout)
}

// a trigger element REPLACED under an open popover (a re-keyed host
// node) takes the listeners along
watch(triggerEl, (el, prev) => {
  if (prev === el || !isPinned()) return
  disarmTrigger(prev)
  armTrigger(el)
})

/** the panel's first tabbable control, else the panel itself */
function focusPanelStart(): void {
  const panel = panelEl.value
  if (!panel) return
  ;(tabbablesIn(panel)[0] ?? panel).focus()
}

/** K5: Tab from the trigger of a pinned `dialog` or `menu` enters the
 *  panel. A `listbox` is exempt (a picker's field keeps focus while its
 *  list is open); Shift+Tab is never intercepted (the browser walks back
 *  over the page, and the trigger's focusout closes the popover). */
function onTriggerKeydown(e: KeyboardEvent): void {
  if (e.key !== 'Tab' || e.shiftKey || e.defaultPrevented || !isPinned()) return
  if (props.kind === 'listbox') return
  e.preventDefault()
  focusPanelStart()
}

function onTriggerFocusout(e: FocusEvent): void {
  onFocusLeave(e)
}

/** K6: the focus move's TARGET is read, never a timer. Focus moving to
 *  nothing (a removed node, the window losing focus) has no
 *  relatedTarget and closes nothing. The trigger, the panel, this
 *  layer's own container (Naive renders a nested select's menu there,
 *  in the popover body) and every DESCENDANT layer's container (a
 *  dialog opened from the panel — the walk `onDocPointerdown` uses) are
 *  not a leave. */
function onFocusLeave(e: FocusEvent): void {
  if (!isPinned()) return
  const to = e.relatedTarget
  if (!(to instanceof Element) || to === triggerEl.value) return
  if (panelEl.value?.contains(to)) return
  const own = layer
  if (!own) return
  if (own.root.contains(to)) return
  let anc: LayerHandle | null = layerOf(to)
  while (anc) {
    if (anc === own) return
    anc = anc.parent
  }
  closeNow()
}

/** K3: the first tabbable element after the trigger in document order,
 *  outside the trigger's own subtree, inside the trigger's own layer
 *  (the app outside every layer when the trigger sits in none); none:
 *  null (the caller lands on the trigger) */
function tabbableAfterTrigger(): HTMLElement | null {
  const trig = triggerEl.value
  const own = layer
  if (!trig || !own) return null
  const parent = own.parent
  const scope: HTMLElement = parent ? parent.root : document.body
  const candidates = tabbablesIn(scope).filter((el) => !(parent === null && el.closest('[data-tor-layer]')))
  for (const el of candidates) {
    if (trig.contains(el)) continue
    if (trig.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) return el
  }
  return null
}

/** K3 and K4 on the panel element. Focus sits on a tabbable control of
 *  the panel (the browser walks on INSIDE it until the last one), on
 *  the panel itself (Tab enters its first control when it holds one;
 *  Shift+Tab returns to the trigger), or on a non-tabbable child — a
 *  roving menu's item — (Tab and Shift+Tab leave: the ARIA menu
 *  pattern), or on a scroller the platform focused (a STEP: it takes its
 *  place among the controls by document position, so Tab is not
 *  intercepted while a control follows it and Shift+Tab while one
 *  precedes it; at the edges K3 and K4 apply). Leaving closes the
 *  popover and moves focus BEFORE the
 *  exit fade ends, so the stack's focus-return clause (it fires only
 *  when the popped layer still held focus) never overrides the landing. */
function onPanelKeydown(e: KeyboardEvent): void {
  if (e.key !== 'Tab' || e.defaultPrevented || !isPinned()) return
  const panel = panelEl.value
  if (!panel) return
  const list = tabbablesIn(panel)
  const target = e.target instanceof HTMLElement ? e.target : null
  const at = target ? list.indexOf(target) : -1
  // a step: the scroller the platform focused, no control; `before` is the
  // count of controls ahead of it in document order
  const step = target !== null && at === -1 && target !== panel && panel.contains(target) && isScrollStep(target)
  const before = step && target
    ? list.filter((c) => !!(c.compareDocumentPosition(target) & Node.DOCUMENT_POSITION_FOLLOWING)).length
    : 0
  if (e.shiftKey) {
    if (at > 0 || (step && before > 0)) return
    e.preventDefault()
    closeNow()
    triggerEl.value?.focus()
    return
  }
  if (at === -1 && target === panel && list.length > 0) return
  if (at !== -1 && at < list.length - 1) return
  if (step && before < list.length) return
  e.preventDefault()
  const next = tabbableAfterTrigger()
  closeNow()
  ;(next ?? triggerEl.value)?.focus()
}

// ── shiftIntoView: the wrapper's measured nudge ─────────────────────
// The shift is written on the follower's WRAPPER, never the card: the
// document's scrollable overflow takes the wrapper's post-transform box,
// so a card-only shift left the wrapper at the trigger's edge and the
// page wider than the screen. `translate` (the individual property),
// never `transform`: vueuc rewrites the wrapper's `transform` at every
// placement. The wrapper OUTLIVES the card (vueuc keeps it mounted
// once shown), so the card's unmount clears the held wrapper's translate.
const SHIFT_GUTTER = 8
// the read's PARKING offset: the placed wrapper sits at the trigger's
// edge, and ANY layout with it there (the read's own forced layout
// included) widens the document, and on a phone the layout viewport
// grows with it and shrinks back only ~200ms later. The wrapper is
// parked far left (negative overflow never scrolls) before the box is
// read, and the offset is added back to the read: the read stays the
// UN-shifted place, the page never sees the unshifted wrapper
const SHIFT_PARK = 10000
let shiftFrame = 0
let shiftWrapper: HTMLElement | null = null
let shiftObserver: MutationObserver | null = null
/** THE READ IS NEVER SINGLE (fix-popover-engine-retake, item 4 — design
 *  4): vueuc re-syncs the follower on fonts ready, on scroll and on resize,
 *  never on the CONTENT's own size, and one read left a card that grew or
 *  moved after it with the shift of its old box (measured: the page
 *  header's description popover with a 700px block appended after the open
 *  ended at [824, 1550] with the document widened to 1550 at 1440). While
 *  the panel is open the shift is therefore read AGAIN whenever the card's
 *  box changes: (a) the card's own size, a size observer on the card; (b)
 *  the follower's re-placement, the wrapper's `transform` (vueuc's write at
 *  every sync). The engine's OWN writes — the park and the shift, both
 *  `translate` on the same wrapper — never re-trigger the read: the
 *  placement callback compares the transform the last read read (a
 *  same-value transform is the engine's own echo or a sync that moved
 *  nothing); unfiltered, each read's two style writes are two mutation
 *  records and the chain runs in microtasks, never yielding a frame. No
 *  re-read while closing (the card fades where it stands, by law), the
 *  first read's timing and the arithmetic unchanged, the observers dropped
 *  at the unmount with the shift. */
let shiftCard: HTMLElement | null = null
let shiftStarted = 0
let shiftSizeObserver: ResizeObserver | null = null
let shiftPlaceObserver: MutationObserver | null = null
/** the follower's placement (`transform`) as the last read read it */
let shiftPlacement: string | null = null
/** the card whose re-read observers stand armed (once per measure) */
let shiftArmed: HTMLElement | null = null

function clearShift(): void {
  if (shiftWrapper) shiftWrapper.style.translate = ''
  shiftWrapper = null
}

/** stop every watcher of the shift — the frame fallback, the
 *  first-placement observer and the two re-read observers. The shift itself
 *  stays on the wrapper until the card unmounts (`clearShift`): a shifted
 *  card paints in place through the exit fade. */
function stopShiftWatch(): void {
  shiftObserver?.disconnect()
  shiftObserver = null
  shiftSizeObserver?.disconnect()
  shiftSizeObserver = null
  shiftPlaceObserver?.disconnect()
  shiftPlaceObserver = null
  shiftArmed = null
  shiftCard = null
  if (shiftFrame && typeof cancelAnimationFrame !== 'undefined') cancelAnimationFrame(shiftFrame)
  shiftFrame = 0
}

/** THE READ: parks the wrapper, reads the card's UN-shifted box and lands
 *  the shift (`measureShift` starts it; `reReadShift` runs it again while
 *  the panel is open). The first read waits for a box WITH width inside a
 *  PLACED follower (the card mounts boxless and unplaced: the positioner
 *  places it on the tick after the mount; a bound of ~0.5s covers a slow
 *  first placement) and reads on the FIRST such frame — in the frame's
 *  callback, before it paints: the card never paints at its un-shifted
 *  place (the final review's F3: the read used to wait for the enter
 *  animation to settle, and the card painted 200ms 84px past a 390
 *  viewport, then snapped). */
function readShift(): void {
  const el = shiftCard
  if (!el || panelEl.value !== el) return
  const follower = el.closest<HTMLElement>('.v-binder-follower-content')
  const placed = !follower || follower.hasAttribute('v-placement')
  // parked for the read (see SHIFT_PARK): a re-measure never derives
  // from a box a shift moved either
  if (follower && placed) follower.style.translate = `-${SHIFT_PARK}px 0`
  const parked = follower && placed ? SHIFT_PARK : 0
  const raw = el.getBoundingClientRect()
  if (!raw.width || !placed) {
    if (follower) follower.style.translate = ''
    if (performance.now() - shiftStarted < 500) shiftFrame = requestAnimationFrame(readShift)
    return
  }
  // (to a hundredth: adding the offset back must not leave float dust
  // for the ceil below to read as a pixel)
  const back = (x: number): number => Math.round((x + parked) * 100) / 100
  const box = { left: back(raw.left), right: back(raw.right), width: raw.width }
  // the enter keyframes scale the card about its centre (0.98 for its
  // first frames): the rect reads the SCALED box, so the layout box's
  // edges come back from the element's own width (jsdom lays nothing
  // out: offsetWidth reads 0 there and the stubbed rect is trusted)
  const inset = ((el.offsetWidth || box.width) - box.width) / 2
  const room = document.documentElement.clientWidth || window.innerWidth
  let shift = 0
  const over = box.right + inset - (room - SHIFT_GUTTER)
  if (over > 0) shift = -Math.ceil(over)
  const left = box.left - inset + shift
  // a half-pixel of tolerance: the corrected edges carry the scale's
  // rounding, and an 8.00 gutter must not read as 7.99 and gain a pixel
  if (left < SHIFT_GUTTER - 0.5) shift += Math.ceil(SHIFT_GUTTER - left)
  if (follower) {
    shiftWrapper = follower
    follower.style.translate = shift ? `${shift}px 0` : ''
  }
  // THE READ IS NEVER SINGLE: the placement this read read is the one the
  // re-read filter compares against, and from the first placed box on the
  // card is watched for a change of its box
  shiftPlacement = follower ? follower.style.transform : null
  watchShiftAgain(el, follower)
}

/** arm the re-read (a) on the card's own size and (b) on the follower's
 *  re-placement of the wrapper; once per measure (a re-read never re-arms:
 *  a size observer's first notification follows its observe, and re-arming
 *  from every read would chain frame to frame for the panel's life) */
function watchShiftAgain(el: HTMLElement, follower: HTMLElement | null): void {
  if (shiftArmed === el || closing.value) return
  shiftArmed = el
  if (typeof ResizeObserver !== 'undefined') {
    shiftSizeObserver = new ResizeObserver(() => reReadShift())
    shiftSizeObserver.observe(el)
  }
  if (follower && typeof MutationObserver !== 'undefined') {
    shiftPlaceObserver = new MutationObserver(() => {
      // the engine's own writes are `translate`: a style record that left
      // the follower's placement where the last read read it re-reads nothing
      if (follower.style.transform === shiftPlacement) return
      reReadShift()
    })
    shiftPlaceObserver.observe(follower, { attributes: true, attributeFilter: ['style'] })
  }
}

function reReadShift(): void {
  // no re-read while closing: the shift lives through the exit fade and the
  // card fades where it stands — a content shrinking under the fade must
  // not move it
  if (!shiftCard || closing.value) return
  readShift()
}

function measureShift(): void {
  const el = panelEl.value
  if (!props.shiftIntoView || !el || typeof requestAnimationFrame === 'undefined') return
  // a measure starts clean: an earlier frame loop, first-placement observer
  // and re-read observers of this or another card are stopped first
  stopShiftWatch()
  shiftStarted = performance.now()
  shiftCard = el
  // the placement lands in a task of vueuc's own and a layout can follow
  // it before the next frame: the wrapper's `v-placement` attribute is
  // watched (a microtask, ahead of any layout) and the read runs there;
  // the frame loop stays as the fallback
  const wrapper = el.closest<HTMLElement>('.v-binder-follower-content')
  if (wrapper && typeof MutationObserver !== 'undefined') {
    if (wrapper.hasAttribute('v-placement')) {
      readShift()
    } else {
      shiftObserver = new MutationObserver(() => {
        if (!wrapper.hasAttribute('v-placement')) return
        shiftObserver?.disconnect()
        shiftObserver = null
        readShift()
      })
      shiftObserver.observe(wrapper, { attributes: true, attributeFilter: ['v-placement'] })
    }
  }
  shiftFrame = requestAnimationFrame(readShift)
}

// the card binds one render AFTER open flips: the REF BINDING is the
// reliable trigger. The shift lives from its first placed measure until
// the panel UNMOUNTS: a close keeps it through the exit fade, so the
// card fades where it stands — never back past the edge it was shifted
// in from (the final review's F3: the open flip dropped it at the fade's
// start) — and the unmount alone resets it, on the wrapper held
watch(panelEl, (el) => {
  if (el && props.open) measureShift()
  else if (!el) {
    stopShiftWatch()
    clearShift()
  }
})
watch(
  () => props.open,
  (on) => {
    if (on) measureShift()
  },
)
onBeforeUnmount(() => {
  stopShiftWatch()
})

// the card carries the width alone: the shift rides the wrapper
const panelStyle = computed(() => {
  const style: Record<string, string> = {}
  if (props.width) style.width = `min(${props.width}px, calc(100vw - 16px))`
  return Object.keys(style).length ? style : undefined
})
</script>

<template>
  <NPopover
    :show="open || closing"
    trigger="manual"
    :animated="false"
    :placement="placement"
    :to="teleportTarget ?? undefined"
    :show-arrow="false"
    raw
  >
    <template #trigger>
      <slot
        name="trigger"
        :props="triggerProps"
        :open="open"
        :pin="pin"
        :probe="probeTrigger()"
      />
    </template>
    <div
      :id="panelId"
      ref="panelEl"
      class="tor-pop"
      :class="{ 'tor-pop-closing': closing }"
      :role="kind"
      :aria-label="label"
      tabindex="-1"
      :style="panelStyle"
      @keydown="onPanelKeydown"
      @focusout="onFocusLeave"
      @pointerenter="cancelHoverClose()"
      @pointerleave="onPanelPointerleave()"
    >
      <slot />
    </div>
  </NPopover>
</template>

<style scoped>
/* raw NPopover: our own surface — overlay bg, border, radius, the
 * FLOATING shadow (§5.1: shadow = on top, Esc closes it). A focused
 * child's ring composes through base.css's rule; the panel's own
 * shadow is painted here, never through a component-level token
 * declaration (the token-registry law). */
.tor-pop {
  display: block;
  padding: var(--tor-space-3);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-overlay);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  outline: none;
  animation: tor-pop-in var(--tor-motion-base) var(--tor-ease-out);
}
/* the exit: opacity only, the next-faster duration (§6.2); under
 * reduced motion the token block already re-stepped both durations to
 * the 80ms opacity fade */
.tor-pop-closing {
  animation: none;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-in);
}
</style>
