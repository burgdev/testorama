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
 * `placement="right"` (the DetailSheet posture) or `"bottom"` (the
 * compact menu sheet — the BottomBar "more" pattern).
 *
 * THE DRAWER LAWS (the DetailSheet heritage): the header is the
 * `← Back · title · actions` row; the payload owns its scroll
 * (native-scrollbar, unpadded); the body pads the home-indicator
 * band; reduced motion drops the slide for opacity.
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
 */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { NDrawer } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import { dirtyAskReplayOwed, popLayer, pushLayer, layerOf, resolveDirtyAsk, type LayerHandle } from '@/components/ui/layers'

const props = withDefaults(
  defineProps<{
    /** the URL-derived open state (controlled: the host owns it) */
    open: boolean
    /** the header's title (the selected thing's name) */
    title: string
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
  if (entry && dirtyAskReplayOwed(entry)) {
    layer = null
    // the teleport target STAYS on the popped root (see the close branch:
    // nulling it parked Naive's container on <body> and made the next
    // open inert); the sheet leaves the screen with the Discard, and the
    // replayed traversal is what tells the host
    popLayer(entry)
  } else {
    emit('close')
  }
  emit('discard')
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
        dirty: props.dirty,
        onDirtyAsk: () => showAsk(),
        close: () => requestClose(),
      })
      layer = entry
      teleportTarget.value = entry.root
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
      popLayer(entry)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (layer) {
    const entry = layer
    layer = null
    popLayer(entry)
  }
})

/** the mask tap — a click landing inside ANY registered layer above
 *  the sheet (an action popover pinned in the payload) is not a mask
 *  tap (the clickoutside directive fires for it; the TorDialog twin) */
function onMaskClick(ev: MouseEvent): void {
  if (ev.target instanceof Element && layerOf(ev.target)) return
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
      <header class="tor-sheet-bar">
        <button
          v-if="placement === 'right'"
          type="button"
          class="tor-sheet-back"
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
          class="tor-sheet-x"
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
           native confirm; the safe action takes the focus -->
      <div
        v-if="askVisible"
        class="tor-sheet-ask"
        data-testid="tor-sheet-ask"
        role="alertdialog"
        :aria-label="dirtyLabel"
      >
        <span class="tor-sheet-ask-text">{{ dirtyLabel }}</span>
        <span class="tor-sheet-ask-actions">
          <button
            type="button"
            class="tor-btn ghost small"
            data-ask-keep
            @click="onKeep()"
          >
            Keep editing
          </button>
          <button
            type="button"
            class="tor-btn danger small"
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
.tor-sheet-frame {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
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
/* THE INLINE ASK (the TorDialog contract): the bar closes the frame,
 * on the raised surface over the default border — and it owns the
 * safe-area band while it shows (the body's own band would otherwise
 * open a gap above it) */
.tor-sheet-asking .tor-sheet-body {
  padding-bottom: 0;
}
.tor-sheet-ask {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3)
    calc(var(--tor-space-2) + env(safe-area-inset-bottom));
  border-top: 1px solid var(--color-border-default);
  background: var(--color-bg-raised);
}
.tor-sheet-ask-text {
  flex: 1 1 auto;
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.tor-sheet-ask-actions {
  display: flex;
  gap: var(--tor-space-2);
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
 * panel outside scoped reach. The reveal preset (base.css) carries
 * the panel: the slide is Naive's own and it is OFF above; the frame
 * fades+rises through the token preset instead, reduced-motion
 * included (§6.2: spatial tier, 320ms; §6.4: the 80ms fade).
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
