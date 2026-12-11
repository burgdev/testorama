<script setup lang="ts">
/**
 * THE sheet primitive (add-design-system S-N, DESIGN.md §7.4/§7.5
 * rung 3): the compact master-detail surface — the master list IS the
 * page and the selection rides a full-width drawer beside/below it.
 * Generalizes `DetailSheet` (which becomes its re-export shim; the
 * `detail-sheet`/`detail-sheet-back` testids are the report/defects/
 * cases contract and ride along unchanged).
 *
 * THE OPEN STATE IS THE URL (§7.4): the sheet is open exactly when
 * the URL says a selection exists — the host derives `open` from the
 * route (push on open, replace on step means hardware Back closes
 * the sheet with zero new state). The component is CONTROLLED: every
 * close path — Back, Escape, the backdrop tap, the `← Back` button —
 * emits `close` and the HOST writes the URL. `urlKey` documents the
 * bound key (the L19 marker); a view-state sheet passes `view-state`
 * and Back closes it through the LAYER STACK instead (the §7.3
 * traversal intercept).
 *
 * THE ENGINE (§7.3): NDrawer with `:trap-focus="false"`
 * `:auto-focus="false"`, teleported into the layer's OWN body
 * container; the stack owns Esc, the inert set, focus return.
 * THE LANDING IS TWO STEPS (fix-popover-engine-retake, item 3): the
 * stack lands the layer's CONTAINER in the push itself (the push makes
 * `#app` inert; a focus left there would fall to the body, outside every
 * layer), and the sheet lands its OWN one tick after the open — the
 * FRAME (it carries the `pane-keydown` binding; the arrows were dead from
 * the open while the focus rested on the container one level above it),
 * only while the focus still rests on that container (a payload's
 * mount-time landing stands), with `preventScroll` (a landing never
 * scrolls). The frame paints no ring, like every landing element of the
 * house (`.tor-dlg`, `.tor-fs`, `.tor-pop`).
 * `placement="right"` (the DetailSheet posture) or `"bottom"` (the
 * compact menu sheet — the BottomBar "more" pattern).
 *
 * THE DRAWER LAWS (the DetailSheet heritage): the header is the
 * `← Back · title · actions` row; the payload owns its scroll
 * (native-scrollbar, unpadded); the body pads the home-indicator
 * band; reduced motion drops the slide for opacity.
 *
 * THE TITLE IS THE HOST'S TO GIVE (openspec unify-defects-runs-anatomy,
 * M11): `title` is optional. Given, the bar carries it as today;
 * withheld, no `.tor-sheet-title` renders and the bar carries the back
 * and the actions slot only, the actions keeping their place at the
 * bar's right (the title's spacer becomes `margin-left: auto` on
 * `.tor-sheet-actions`). The `label` names the dialog either way. The
 * defect sheet withholds it: its own h2 is the one title, so the bar
 * never says it twice.
 *
 * THE DIRTY GUARD (§7.3 — ported from TorDialog, the design-system
 * follow-up of 2026-11-26: the authoring GUI chose the dialog for
 * exactly this): a host declares `dirty()` and EVERY close path — Esc,
 * the mask tap, the `← Back` row, the bottom sheet's ×, hardware Back
 * and Forward — shows the INLINE "Discard changes?" ask inside the
 * sheet (never a native confirm) instead of closing. Keep editing
 * declines and puts focus back where the user was; Discard closes and
 * emits `discard`.
 *
 * HOW DISCARD CLOSES depends on what OWES the close (the stack's
 * `dirtyAskReplayOwed`, the precise form of the probe the board draft
 * reads):
 *  - a Back over a dirty URL-backed sheet, or a blocked Forward, is
 *    closed BY THE REPLAYED TRAVERSAL (§7.3: "the traversal itself is
 *    what closes it"): the sheet pops its layer, popLayer fires the
 *    stack's discard hook (the binding's settle-then-go(delta)), and
 *    this sheet emits NO close — a host URL write here would race the
 *    replay and mint or replace a history entry (the never-a-push law);
 *  - everything else owes nothing — Esc, the mask, the Back row, a
 *    blocked page push, a Back over a view-state sheet — and the
 *    Discard IS the close: the sheet emits `close` and the host writes
 *    the URL as it does for every other close path.
 *  THE FALLBACK WINS (the fix round's P2-6, the master's ruling): the
 *  replay path needs BOTH the layer and a wired discard hook — popLayer
 *  is what fires the hook. Without either (a standalone host, a harness
 *  that never ran App.vue's wiring; a layer already gone) nothing would
 *  ever tell the host, and it would be left with an on-screen sheet
 *  that has no layer — no Esc, no inert. Then the owed Discard is the
 *  close like any un-owed one: a host is never abandoned.
 */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { NDrawer } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import {
  dirtyAskReplayOwed,
  dirtyDiscardHookInstalled,
  popLayer,
  popLayerKeepingRoot,
  pushLayer,
  layerOf,
  resolveDirtyAsk,
  type LayerHandle,
} from '@/components/ui/layers'

const props = withDefaults(
  defineProps<{
    /** the URL-derived open state (controlled: the host owns it) */
    open: boolean
    /** the header's title (the selected thing's name); withheld, the
     * bar carries the back and the actions only (the payload's own
     * heading is the title) */
    title?: string
    /** the dialog's accessible name */
    label?: string
    /** the Back affordance's accessible label */
    backLabel?: string
    /** names where Back goes ("Tests" → `‹ Tests`); absent = plain Back */
    backName?: string
    /** right (the master-detail posture) or bottom (the menu sheet) */
    placement?: 'right' | 'bottom'
    /** the query key this sheet's selection lives in (the §7.4 URL
     *  law's marker — documentation and the template law, L19) */
    urlKey?: string
    /** a view-state sheet (not URL-backed): Back closes it through the
     *  layer stack's traversal intercept instead of the navigation */
    viewState?: boolean
    /** the right placement's width (CSS width; the compact
     *  master-detail default is 100%) */
    width?: string
    /** the bottom placement's height */
    height?: string
    /** declare unsaved input (§7.3's dirty guard — the TorDialog
     *  contract): every close path shows the inline ask instead */
    dirty?: (() => boolean) | undefined
    /** the ask's wording */
    dirtyLabel?: string
  }>(),
  {
    title: undefined,
    label: 'Details',
    backLabel: 'Back',
    backName: undefined,
    placement: 'right',
    urlKey: undefined,
    viewState: false,
    width: '100%',
    height: 'auto',
    dirty: undefined,
    dirtyLabel: 'Discard changes?',
  },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'discard'): void
  (e: 'pane-keydown', ev: KeyboardEvent): void
}>()

/** the layer: a MODAL sheet (§7.5's table — the compact sheet IS a
 *  layer; inert background, Esc closes to the overview). URL-backed
 *  by default: Back closes it through the navigation itself. */
let layer: LayerHandle | null = null
const teleportTarget = ref<HTMLElement | null>(null)
const frameEl = ref<HTMLElement | null>(null)
const askVisible = ref(false)
/** where the user was when the ask appeared: Keep editing puts focus
 *  back there (the field they were in), else on the frame */
let askReturnFocus: HTMLElement | null = null

/** THE INLINE ASK (§7.3): shown, focus lands on the SAFE action */
function showAsk(): void {
  if (!askVisible.value) {
    askReturnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
    askVisible.value = true
  }
  void nextTick(() => {
    const keep = frameEl.value?.querySelector<HTMLButtonElement>('[data-ask-keep]')
    keep?.focus()
  })
}

/** every USER close path funnels here: a dirty sheet asks instead
 *  (§7.3); otherwise the host closes through `close` */
function requestClose(): void {
  // THE EXIT RACE (fix round 3, P1): during the leave the layer is gone
  // and the mask / back row / × are still on screen — a tap then must
  // neither re-show the ask (it would greet the NEXT open) nor emit a
  // second close
  if (!props.open || !layer) return
  if (props.dirty?.()) {
    showAsk()
    return
  }
  emit('close')
}

function onKeep(): void {
  const entry = layer
  askVisible.value = false
  if (entry) resolveDirtyAsk(entry, 'keep')
  void nextTick(() => {
    const back = askReturnFocus
    askReturnFocus = null
    if (back && back.isConnected && frameEl.value?.contains(back)) back.focus()
    else frameEl.value?.focus()
  })
}

/** Discard: a REPLAY-OWED ask (a Back over this URL-backed sheet, a
 *  blocked Forward) is closed by the replay — pop the layer so
 *  popLayer fires the stack's discard hook, and emit no close (the
 *  header). Anything else owes nothing: this Discard IS the close. */
function onDiscard(): void {
  const entry = layer
  askVisible.value = false
  askReturnFocus = null
  // THE FALLBACK WINS (the header): the replay reaches the host ONLY
  // through popLayer's hook — no layer or no hook, and the host would
  // keep `open` true over a sheet that is out of the stack
  if (entry && dirtyAskReplayOwed(entry) && dirtyDiscardHookInstalled()) {
    layer = null
    // the teleport target STAYS on the popped root (see the close branch:
    // nulling it parked Naive's container on <body> and made the next
    // open inert); the sheet leaves the screen with the Discard, and the
    // replayed traversal is what tells the host
    closeLayer(entry)
  } else {
    emit('close')
  }
  emit('discard')
}

/* ── THE EXIT (the fix round's P2-3 — a regression of the landing,
 * restored) ──────────────────────────────────────────────────────────
 *
 * Measured on the pre-landing tree (d2ca8b2a): a closed sheet slid out
 * over ~200ms and its mask faded (Naive's own leave: the drawer's
 * `slide-in-from-*-transition-leave`, the mask's fade — NDrawer has no
 * `animated` prop in 2.45, so `:animated="false"` switches nothing
 * off). It played by accident, on the container the close re-teleported
 * to <body>. The landing kept that container on the popped root (the
 * second-open fix) — and the root went with the pop, so the exit played
 * in a detached tree and the sheet simply vanished (22ms after the
 * click at the landing).
 *
 * Restored on purpose: the LAYER leaves the stack at once (inert lifts,
 * focus returns, Esc is free, the hooks fire — nothing waits on the
 * animation) while the popped ROOT outlives the drawer's leave, and is
 * released when NDrawer reports `after-leave` (a cap timer backstops a
 * leave that never reports). Normal motion only: under
 * prefers-reduced-motion the root goes with the pop — nothing plays. */
const EXIT_CAP_MS = 400
let releaseRoot: (() => void) | null = null
let releaseTimer: ReturnType<typeof setTimeout> | undefined

function prefersReducedMotion(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/** every close path's pop (the host's close, the owed Discard) */
function closeLayer(entry: LayerHandle): void {
  // an exit still waiting from an earlier close: let its root go now
  clearTimeout(releaseTimer)
  const earlier = releaseRoot
  releaseRoot = null
  earlier?.()
  if (prefersReducedMotion()) {
    popLayer(entry)
    return
  }
  releaseRoot = popLayerKeepingRoot(entry)
  if (releaseRoot) releaseTimer = setTimeout(releaseRoot, EXIT_CAP_MS)
}

function onDrawerAfterLeave(): void {
  clearTimeout(releaseTimer)
  const release = releaseRoot
  releaseRoot = null
  release?.()
}

watch(
  () => props.open,
  (open) => {
    if (open && !layer) {
      const entry = pushLayer({
        id: `tor-sheet-${props.placement}`,
        modal: true,
        urlBacked: !props.viewState,
        focusOnOpen: true,
        container: 'viewport',
        // READ LIVE (the fix round's P2-5): the stack keeps this function
        // for the sheet's whole life, so it must read the PROP, not a
        // snapshot of it — a host that swaps or drops its `dirty` while
        // the sheet is open is obeyed by the ask and by the Back guard
        // alike (at the landing this captured `props.dirty` once)
        dirty: () => props.dirty?.() ?? false,
        onDirtyAsk: () => showAsk(),
        close: () => requestClose(),
      })
      layer = entry
      teleportTarget.value = entry.root
      // a fresh open never inherits an earlier ask
      askVisible.value = false
      askReturnFocus = null
      // THE SECOND STEP of the landing (the header; fix-popover-engine-
      // retake, item 3): the push landed the container; the frame — one
      // level below it, the element the pane's keys ride — is focused one
      // tick later, after the teleport, and only while the focus STILL
      // rests on the container: a payload that lands its own field on its
      // mount keeps it (the two-step law one level down). Never NDrawer's
      // `role="dialog"` panel: the keydown binding is the frame's, inside
      // that panel. A closed-again sheet (the layer gone, or `open` false
      // by this tick) lands nothing; `preventScroll`: a landing never
      // scrolls (item 1's law).
      void nextTick(() => {
        if (layer !== entry || !props.open) return
        if (document.activeElement !== entry.root) return
        frameEl.value?.focus({ preventScroll: true })
      })
    } else if (!open && layer) {
      const entry = layer
      layer = null
      // THE TELEPORT TARGET STAYS on the closed layer's root (the
      // TorDialog precedent; a pre-existing defect, found by the
      // ds-followups evidence run and A/B'd at HEAD): nulling it made
      // NDrawer fall back to `body` and keep its container mounted there
      // between opens — a plain body child that the NEXT open's
      // `recomputeInert()` (inside pushLayer, before the new target is
      // set) marked inert; the container then moved into the new layer
      // root carrying the attribute, and the SECOND open of any sheet
      // was unclickable. The popped root is a fine parking place.
      askVisible.value = false
      askReturnFocus = null
      closeLayer(entry)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  clearTimeout(releaseTimer)
  releaseRoot?.()
  releaseRoot = null
  if (layer) {
    const entry = layer
    layer = null
    popLayer(entry)
  }
})

/** the mask tap — ONLY a press on THIS sheet's own mask node (the
 *  TorDialog twin's S6b finding, met again by the fix round's pin: a
 *  bottom sheet's mask tap did NOTHING — measured live on the landing's
 *  tree). With the mask on (the sheet's default) NDrawer emits
 *  `mask-click` from the mask's own click handler, so the event already
 *  names the target; the old `layerOf(target)` guard read the mask as
 *  "inside a layer" — the sheet's OWN — and swallowed every genuine
 *  tap. Should a host turn the mask off, Naive's clickoutside fallback
 *  fires for any outside press, and a press inside a layer stacked
 *  above (an action popover pinned in the payload) is not a mask tap. */
function onMaskClick(ev: MouseEvent): void {
  if (!layer) return // the leave: the mask is still clickable, the sheet is not open
  if (!(ev.target instanceof Element)) return
  const mask = frameEl.value?.closest('.n-drawer-container')?.querySelector('.n-drawer-mask')
  if (mask) {
    if (!mask.contains(ev.target)) return // the mask is on: only its own node is a mask tap
  } else if (layerOf(ev.target)) {
    return // the mask is off: a press inside a layer stacked above is not a mask tap
  }
  requestClose()
}

/* fix-mobile-report heritage: while a full-screen detail sheet is
 * open, the app chrome (topbar + bottom bar) steps aside at the
 * compact tier — the sheet IS the page. The class rides <html> so the
 * shell (App.vue, a different subtree) keys its compact rules off it
 * without prop drilling. Only the RIGHT full-width posture is "the
 * page"; a bottom menu sheet keeps the chrome. */
watch(
  () => props.open && props.placement === 'right' && props.width === '100%',
  (full) => document.documentElement.classList.toggle('tor-detail-open', full),
  { immediate: true },
)
onBeforeUnmount(() => document.documentElement.classList.remove('tor-detail-open'))
</script>

<template>
  <!-- bare NDrawer (never NDrawerContent): attrs land on the
       role="dialog" panel; the slot rides the content wrapper
       UNPADDED (native-scrollbar: the payload owns its scroll);
       display-directive "if" so a closed sheet costs no DOM. -->
  <NDrawer
    :show="open"
    :placement="placement"
    :width="placement === 'right' ? width : undefined"
    :height="placement === 'bottom' ? height : undefined"
    :to="teleportTarget ?? undefined"
    :trap-focus="false"
    :auto-focus="false"
    :animated="false"
    :close-on-esc="false"
    :mask-closable="false"
    native-scrollbar
    :aria-label="label"
    data-testid="detail-sheet"
    :content-style="{
      height: '100%',
      display: 'flex',
      flexDirection: 'column',
      minWidth: 0,
    }"
    @mask-click="onMaskClick"
    @after-leave="onDrawerAfterLeave"
  >
    <div
      ref="frameEl"
      class="tor-sheet-frame"
      :class="[
        placement === 'bottom' ? 'tor-sheet-menu' : 'tor-sheet-side',
        { 'tor-sheet-asking': askVisible },
      ]"
      tabindex="-1"
      @keydown="emit('pane-keydown', $event)"
    >
      <!-- the drag handle row: the bottom menu sheet's grabber -->
      <div
        v-if="placement === 'bottom'"
        class="tor-sheet-grab"
        aria-hidden="true"
      />
      <header
        class="tor-sheet-bar"
        :class="{ 'no-title': !title }"
      >
        <button
          v-if="placement === 'right'"
          type="button"
          class="tor-sheet-back tor-hit"
          data-testid="detail-sheet-back"
          :aria-label="backName ? `Back to ${backName}` : backLabel"
          :title="backName ? `Back to ${backName}` : backLabel"
          @click="requestClose()"
        >
          <TorIcon
            name="chevron-left"
            :size="14"
          />
          <span>{{ backName ?? 'Back' }}</span>
        </button>
        <span
          v-if="title"
          class="tor-sheet-title"
          :title="title"
        >{{ title }}</span>
        <!-- the actions cluster IS the right pane's bar (the report:
             pager · prev/next · ↗ external) — slotted by the host so
             the affordances stay the host's truth -->
        <div class="tor-sheet-actions">
          <slot name="actions" />
        </div>
        <button
          v-if="placement === 'bottom'"
          type="button"
          class="tor-sheet-x tor-hit"
          :aria-label="backLabel"
          @click="requestClose()"
        >
          <TorIcon
            name="x"
            :size="14"
          />
        </button>
      </header>
      <!-- the payload owns the scroll; this wrapper only flexes it
           full-height and pads the home-indicator band -->
      <div class="tor-sheet-body">
        <slot />
      </div>
      <!-- THE INLINE DIRTY ASK (§7.3, the TorDialog contract): never a
           native confirm; the safe action takes the focus. ONE look with
           the dialog — the shared .tor-ask rules in base.css (the danger
           strip, the rise-in, the hit targets); this sheet adds only its
           home-indicator band -->
      <div
        v-if="askVisible"
        class="tor-ask tor-sheet-ask"
        data-testid="tor-sheet-ask"
        role="alertdialog"
        :aria-label="dirtyLabel"
      >
        <span class="tor-ask-text">{{ dirtyLabel }}</span>
        <span class="tor-ask-actions">
          <button
            type="button"
            class="tor-btn ghost small tor-hit"
            data-ask-keep
            @click="onKeep()"
          >
            Keep editing
          </button>
          <button
            type="button"
            class="tor-btn danger small tor-hit"
            data-ask-discard
            @click="onDiscard()"
          >
            Discard
          </button>
        </span>
      </div>
    </div>
  </NDrawer>
</template>

<style scoped>
/* the frame is a LANDING element (item 3: the sheet focuses it one tick
 * after the open) and paints no ring, like every landing element of the
 * house (`.tor-dlg`, `.tor-fs`, `.tor-pop`): a ring forced on the frame
 * paints no pixel outside its box — the drawer clips it — in either theme
 * or modality (measured on the nav's More menu at 390) */
.tor-sheet-frame {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  outline: none;
  background: var(--color-bg-primary);
}
.tor-sheet-grab {
  flex: none;
  align-self: center;
  width: 36px;
  height: 4px;
  margin: var(--tor-space-2) auto 0;
  border-radius: var(--tor-radius-pill);
  background: var(--color-border-default);
}
/* the header IS the wide pane's rightbar grammar (detail-chrome's
 * .rp-rightbar: the 40px action row, quiet border, pane background) */
.tor-sheet-bar {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px; /* the 40px row + the touch floor (§2.6 ≥40px) */
  padding: var(--tor-space-1) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.tor-sheet-back,
.tor-sheet-x {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  min-height: 32px;
  padding: 0 var(--tor-space-2) 0 6px;
  /* GHOST (fix-mobile-report-regressions task 5, the owner: "Why do many
   * buttons have a bg"): nothing painted at rest — the 1px transparent
   * border keeps the box identical in every state; hover/active carry
   * the control tint */
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.tor-sheet-back:hover,
.tor-sheet-back:active,
.tor-sheet-x:hover,
.tor-sheet-x:active {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tor-sheet-x {
  width: 32px;
  justify-content: center;
  padding: 0;
}
/* THE FLOOR (unify-defects-runs-anatomy's fix round, the master's ruling:
 * the 44px touch floor is a law for every registry control): the bar's
 * back and close wear the hit pseudo; the close is 44 wide on a coarse
 * pointer (the back is as wide as its words) */
@media (pointer: coarse) {
  .tor-sheet-x {
    width: 44px;
  }
}
.tor-sheet-title {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.tor-sheet-actions {
  flex: none;
  display: flex;
  align-items: center;
  gap: 4px;
}
/* without a title the actions keep their place at the bar's right: the
 * title's spacer becomes the cluster's own auto margin (M11) */
.tor-sheet-bar.no-title .tor-sheet-actions {
  margin-left: auto;
}
.tor-sheet-body {
  /* flex-basis AUTO (fix-audit-cluster-3, the P0 empty sheets): the
   * bottom placement's drawer height is `auto`, so the frame's
   * height:100% resolves against an indefinite parent and a `1 1 0`
   * body had no free space — the body collapsed to a literal 0px
   * with all 52 menu items mounted but invisible. Basis auto sizes
   * the body to its content; the side placement (definite height)
   * still fills and its payload still owns the scroll. */
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  /* the payload rides the scroll; the inset keeps the home indicator
   * off the content's last row (§2.6) */
  padding-bottom: env(safe-area-inset-bottom);
}
.tor-sheet-side .tor-sheet-body > :deep(*) {
  flex: 1 1 0;
  min-height: 0;
}
/* THE INLINE ASK: the strip's look is the SHARED .tor-ask (base.css —
 * one look with TorDialog: the danger surface and border, the 600 label,
 * the rise-in, the hit targets); it owns the safe-area band while it
 * shows (the body's own band would otherwise open a gap above it) */
.tor-sheet-asking .tor-sheet-body {
  padding-bottom: 0;
}
.tor-sheet-ask {
  padding-bottom: calc(var(--tor-space-2) + env(safe-area-inset-bottom));
}
@media (pointer: coarse) {
  /* the shared bar grows to host the 44px hit inset — so does the band */
  .tor-sheet-ask {
    padding-bottom: calc(var(--tor-space-3) + env(safe-area-inset-bottom));
  }
}
/* THE BOTTOM MENU SHEET (fix-audit-cluster-3): the frame caps at the
 * viewport (a 52-item menu must not overflow off-screen) and the
 * BODY owns the scroll — payloads ride flex-none at their natural
 * height, so short menus size to content and long ones scroll inside
 * the capped sheet. */
.tor-sheet-menu {
  max-height: min(85dvh, calc(100dvh - var(--tor-space-4)));
}
.tor-sheet-menu .tor-sheet-body {
  overflow-y: auto;
  overscroll-behavior: contain;
}
.tor-sheet-menu .tor-sheet-body > :deep(*) {
  flex: none;
}
</style>

<style>
/* UNSCOPED on purpose (the BottomBar precedent): NDrawer portals its
 * panel outside scoped reach.
 *
 * WHAT ACTUALLY MOVES (measured in the fix round on this tree and the
 * one before it — the old note here said the slide was OFF; it never
 * was): NDrawer has no `animated` prop in 2.45, so `:animated="false"`
 * on the tag switches nothing off and Naive's own slide IS on. The
 * ENTER is Naive's 0.3s slide-in (from the right, the bottom placement
 * from below) beside the frame's token preset below (the rise: §6.2's
 * spatial tier, 320ms; the 80ms fade under reduced motion). The EXIT
 * is Naive's 0.2s slide-out with the mask's fade, playing in the popped
 * root that outlives the leave (the EXIT block in the script); under
 * reduced motion the script drops the root with the pop, so nothing
 * plays.
 *
 * THE SCRIM (fix-audit-cluster-3, finding 4): Naive paints the same
 * 30%-black mask in both schemes — a measured ~31% relative dim in
 * each, but over the near-black dark canvas (#0e1414) that is a
 * 17/255 absolute change the eye (and the audit's vision pass) reads
 * as fully transparent, while light's 71/255 reads as the intended
 * light dim. The dark mask steps to 55% black so the sheet reads as
 * a LAYER over dimmed content in both themes. */
.n-drawer-container .tor-sheet-frame {
  animation: tor-rise-in var(--tor-motion-slow) var(--tor-ease-move);
}
.n-drawer-container .n-drawer-mask {
  background: rgba(0, 0, 0, 0.3);
}
:root[data-theme='dark'] .n-drawer-container .n-drawer-mask {
  background: rgba(0, 0, 0, 0.55);
}
@media (prefers-reduced-motion: reduce) {
  .n-drawer-container .tor-sheet-frame {
    animation: tor-fade-in var(--tor-motion-instant) var(--tor-ease-out);
  }
}
</style>
