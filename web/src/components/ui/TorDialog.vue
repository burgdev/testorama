<script setup lang="ts">
/**
 * THE dialog primitive (add-design-system S-N, DESIGN.md §7.4/§7.5
 * rung 4): acting — a form, a multi-field creation, a confirmation
 * whose consequence is global or irreversible. Never read-only
 * content (reading is a peek, a pane or a fullscreen); short help is
 * the licensed exception. The browser's native dialogs are banned
 * everywhere (L18).
 *
 * THE ENGINE (§7.3): NModal with `:trap-focus="false"`
 * `:auto-focus="false"` `:animated="false"`, teleported into the
 * layer's OWN body container (`data-tor-layer`); the stack owns Esc,
 * the inert set, focus on open/return. Naive's trap is off because
 * trap and inert do not agree once a popover teleports outside the
 * modal's card (a picker inside a dialog must keep working — S2's
 * containment contract, repeated here through the real wrapper).
 *
 * THE URL LAW (§7.4): a dialog is NEVER in the URL — a shared link
 * must never open a half-filled form. Back still closes it (§7.3: the
 * stack intercepts the traversal, closes one layer, cancels the
 * navigation). The `transient` prop documents the type (L19's marker)
 * and exists for the template law, not as a switch.
 *
 * THE DIRTY GUARD (§7.3): a layer may declare `dirty()`. Esc, Back,
 * Forward, a route push or a backdrop tap on a dirty layer shows the
 * INLINE "Discard changes?" ask inside the dialog (never a native
 * browser dialog). "Keep editing" declines (the traversal stays cancelled);
 * "Discard" closes and — when the block owed a replay (§7.3's rule) —
 * the stack's dirty-discard hook re-issues the blocked traversal.
 *
 * COMPACT (§7.7, ≤640): full screen — header (title · ×), scrolling
 * body, sticky action footer above the safe area (`form` styling is
 * the default posture; pass slots and let the breakpoints work).
 */
import { computed, nextTick, onBeforeUnmount, ref, useAttrs, useId, watch } from 'vue'
import { NModal } from 'naive-ui'
import {
  popLayer,
  pushLayer,
  resolveDirtyAsk,
  type LayerHandle,
} from '@/components/ui/layers'
import TorIcon from '@/components/ui/TorIcon.vue'

/** the exit fade (§6.2 reveal tier): exit is the next-faster duration,
 * opacity only; the layer pops when it ends (focus return + container
 * removal land then) */
const EXIT_MS = 120

const props = withDefaults(
  defineProps<{
    /** the controlled show (v-model:open) — the HOST owns it; every
     *  user close path funnels through `update:open` */
    open: boolean
    /** the heading (the dialog's accessible name) */
    title: string
    /** dialogs are transient by TYPE (§7.4): never URL-backed. The
     *  prop is the template marker (L19), not a switch */
    transient?: boolean
    /** max panel width on ≥641 (§7.7: 560 forms / 640 filter dialogs) */
    width?: number
    /** declare unsaved input (§7.3's dirty guard): Esc/Back/push/
     *  backdrop on a dirty dialog shows the inline ask */
    dirty?: (() => boolean) | undefined
    /** the mask tap closes (§7.3's backdrop tap — the default);
     *  pass `false` and only the explicit paths (×, Esc, the
     *  actions, the dirty ask) ever close the dialog */
    maskClosable?: boolean
    /** the ask's wording (default "Discard changes?") */
    dirtyLabel?: string
    /** READ-ONLY reference content (the help dialogs; AF-1, fix-mobile-
     *  report-regressions): the panel cap rises from 640 to
     *  min(80dvh, 880px) so the sheet reads in one piece, and the body
     *  wears the scroll-shadow affordance (a soft edge where more content
     *  hides). FORMS keep the 640 cap — a form that tall is a layout bug. */
    reading?: boolean
  }>(),
  { transient: true, width: 560, dirty: undefined, dirtyLabel: 'Discard changes?', maskClosable: true, reading: false },
)

const emit = defineEmits<{
  (e: 'update:open', open: boolean): void
  (e: 'close'): void
  (e: 'discard'): void
}>()

// the testid passthrough owns the attrs; NModal must not also smear
// them onto its body wrapper
defineOptions({ inheritAttrs: false })

const uid = useId().replace(/[^a-zA-Z0-9-]/g, '')
const panelId = `tor-dlg-${uid}`
const titleId = `${panelId}-t`

const panelEl = ref<HTMLElement | null>(null)
const closing = ref(false)
const askVisible = ref(false)
const teleportTarget = ref<HTMLElement | null>(null)
// NOT a ref (a ref would deep-proxy the entry; the stack's identity
// checks need the raw object — the TorPopover lesson)
let layer: LayerHandle | null = null
let closingEntry: LayerHandle | null = null
let exitTimer: ReturnType<typeof setTimeout> | undefined

const dirtyNow = computed(() => props.dirty?.() ?? false)

/** the mask tap — Naive emits `on-mask-click` through the
 *  clickoutside directive for ANY press outside this dialog's own
 *  panel, INCLUDING one inside a surface stacked above it (a nested
 *  dialog's body or mask, a picker's panel): found live by the
 *  ds-nav-back-race journey, where clicking inside dialog-2 closed
 *  dialog-1 underneath. The guard tests the event TARGET against
 *  the MASK NODE itself, never layer membership (the S6b finding,
 *  fix-tordialog-mask): this dialog's own mask is part of its
 *  layer's chrome, so a layerOf check on the mask resolved to the
 *  dialog's OWN layer and genuine mask taps never closed anything.
 *  Only a target on this dialog's mask is a mask tap — every other
 *  outside press (a stacked surface, the page behind) is inert. */
function onMaskClick(ev: MouseEvent): void {
  if (!props.maskClosable) return
  const mask = panelEl.value?.closest('.n-modal-container')?.querySelector('.n-modal-mask')
  if (!mask || !(ev.target instanceof Element) || !mask.contains(ev.target)) return
  requestClose()
}

/** THE INLINE ASK (§7.3), shown from ANY path — the owner's × and mask
 *  through requestClose, the stack's Esc / Back / Forward through the
 *  layer's onDirtyAsk: the SAFE action takes the focus, and Keep editing
 *  puts it back where the user was (the TorSheet contract; the fix
 *  round's evidence run found the stack's path showing the bar and
 *  leaving focus in the field) */
let askReturnFocus: HTMLElement | null = null
function showAsk(): void {
  if (!askVisible.value) {
    askReturnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
    askVisible.value = true
  }
  void nextTick(() => {
    panelEl.value?.querySelector<HTMLButtonElement>('[data-ask-keep]')?.focus()
  })
}

/** every USER close path funnels here: a dirty dialog shows the inline
 *  ask instead (§7.3); otherwise the host closes through v-model */
function requestClose(): void {
  // THE EXIT RACE (fix round 3): during the 120ms leave the layer is
  // gone but the mask / × are still on screen — no second ask, no
  // second close
  if (!layer) return
  if (dirtyNow.value) {
    showAsk()
    return
  }
  beginClose()
}

/** the leave: keep the panel mounted through the 120ms opacity fade,
 *  emit the v-model close, pop the layer when it ends (the stack's
 *  focus return + the dirty-discard replay hook fire there) */
function beginClose(): void {
  const entry = layer
  if (!entry) return
  layer = null
  askVisible.value = false
  closing.value = true
  closingEntry = entry
  clearTimeout(exitTimer)
  exitTimer = setTimeout(() => {
    exitTimer = undefined
    closing.value = false
    closingEntry = null
    emit('update:open', false)
    emit('close')
    popLayer(entry)
  }, EXIT_MS)
}

function onKeep(): void {
  const entry = layer
  askVisible.value = false
  if (entry) resolveDirtyAsk(entry, 'keep')
  void nextTick(() => {
    // back where the user was (the field they were in), else the panel
    const back = askReturnFocus
    askReturnFocus = null
    if (back && back.isConnected && panelEl.value?.contains(back)) back.focus()
    else panelEl.value?.focus()
  })
}

function onDiscard(): void {
  const entry = layer
  askVisible.value = false
  askReturnFocus = null
  if (entry) resolveDirtyAsk(entry, 'discard')
  emit('discard')
  beginClose()
}

/** open: register the MODAL layer, move focus to the first field (or
 *  the panel — its heading is the labelled name), own the mask tap */
function openNow(): void {
  if (layer) return
  const entry = pushLayer({
    id: panelId,
    modal: true,
    urlBacked: false,
    focusOnOpen: true,
    container: 'viewport',
    dirty: props.dirty,
    onDirtyAsk: () => showAsk(),
    close: () => requestClose(),
  })
  layer = entry
  teleportTarget.value = entry.root
  askVisible.value = false // a fresh open never inherits an earlier ask
  askReturnFocus = null
  void nextTick(() => {
    const first = panelEl.value?.querySelector<HTMLElement>('[autofocus]')
    ;(first ?? panelEl.value)?.focus()
  })
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen && !layer && !closing.value) openNow()
    // a HOST-driven close (Save, Cancel after the ask): the layer must
    // still pop — funnel through beginClose when the stack has one
    else if (!isOpen && layer) beginClose()
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  clearTimeout(exitTimer)
  if (layer) {
    const entry = layer
    layer = null
    popLayer(entry)
  }
  if (closingEntry) {
    const entry = closingEntry
    closingEntry = null
    popLayer(entry)
  }
})

const panelStyle = computed(() => ({ maxWidth: `${props.width}px` }))
/** the host's data-testid lands on the PANEL (NModal drops unknown
 *  attrs onto its body wrapper) — the default keeps the stable id */
const panelTestid = computed(() => String(useAttrs()['data-testid'] ?? 'tor-dialog'))
</script>

<template>
  <NModal
    :show="open || closing"
    :to="teleportTarget ?? undefined"
    :trap-focus="false"
    :auto-focus="false"
    :mask-closable="false"
    :close-on-esc="false"
    display-directive="if"
    @mask-click="onMaskClick"
  >
    <div
      :id="panelId"
      ref="panelEl"
      class="tor-dlg"
      :class="{ 'tor-dlg-closing': closing, 'tor-dlg-reading': reading }"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="titleId"
      :data-testid="panelTestid"
      tabindex="-1"
      :style="panelStyle"
    >
      <header class="tor-dlg-bar">
        <span
          :id="titleId"
          class="tor-dlg-title"
        >{{ title }}</span>
        <button
          type="button"
          class="tor-dlg-x tor-hit tor-hit-square"
          data-testid="tor-dialog-close"
          :aria-label="`Close ${title}`"
          @click="requestClose()"
        >
          <TorIcon
            name="x"
            :size="14"
          />
        </button>
      </header>
      <div
        class="tor-dlg-body"
        data-testid="tor-dialog-body"
      >
        <slot />
      </div>
      <footer
        v-if="$slots.footer"
        class="tor-dlg-foot"
      >
        <slot name="footer" />
      </footer>
      <!-- THE INLINE DIRTY ASK (§7.3): never a native confirm. ONE look
           with TorSheet — the shared .tor-ask rules in base.css (the
           danger strip, the rise-in, the hit targets) -->
      <div
        v-if="askVisible"
        class="tor-ask tor-dlg-ask"
        data-testid="tor-dialog-ask"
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
  </NModal>
</template>

<style scoped>
/* the panel: the overlay surface, reveal-tier motion (opacity + the
 * pop scale through tokens; §6.2) — Naive's own animation is off */
.tor-dlg {
  display: flex;
  flex-direction: column;
  width: calc(100vw - var(--tor-space-6));
  max-height: min(640px, calc(100dvh - var(--tor-space-8)));
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-overlay);
  color: var(--color-text-primary);
  outline: none;
  animation: tor-pop-in var(--tor-motion-base) var(--tor-ease-out);
}
.tor-dlg-closing {
  animation: none;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-in);
}
.tor-dlg-bar {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tor-dlg-title {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.tor-dlg-x {
  flex: none;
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
.tor-dlg-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tor-dlg-body {
  /* flex-basis AUTO (fix-audit-cluster-3, the P0 collapse): the
   * desktop panel is content-sized (only max-height caps it — no
   * definite height), so a `1 1 0` body had NO free space to grow
   * into and collapsed to its 24px padding (the 640×71 sliver at
   * 820/1440; ≤640 was fine only because compact sets a definite
   * 100dvh). Basis auto sizes the body to its content, shrink +
   * overflow-y keep the 640 cap scrolling, grow still fills the
   * compact full-screen posture. */
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  padding: var(--tor-space-3);
  overscroll-behavior: contain;
}
.tor-dlg-foot {
  flex: none;
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
}
/* READING dialogs (AF-1): the 640 cap hid 98px of the filter-help sheet
 * (the Built-in fields paragraph cut mid-line, the dates + Precedence
 * paragraphs below the fold with nothing saying so). The cap rises and
 * the body shows its scrollability: the classic scroll-shadow pair —
 * `local` layers (cover the shadows at the content's own ends) over
 * `scroll` layers (fixed to the viewport edge) — a soft edge appears
 * ONLY on the side that still holds content. Pure CSS, no JS state. */
.tor-dlg-reading {
  max-height: min(80dvh, 880px);
}
.tor-dlg-reading .tor-dlg-body {
  background:
    linear-gradient(var(--color-bg-overlay) 30%, transparent) top / 100% 24px no-repeat local,
    linear-gradient(transparent, var(--color-bg-overlay) 70%) bottom / 100% 24px no-repeat local,
    linear-gradient(to bottom, color-mix(in oklab, var(--color-text-primary) 14%, transparent), transparent) top / 100% 8px no-repeat scroll,
    linear-gradient(to top, color-mix(in oklab, var(--color-text-primary) 14%, transparent), transparent) bottom / 100% 8px no-repeat scroll;
}
/* the inline ask: alert semantics, and ONE look with TorSheet — the
 * SHARED .tor-ask rules in base.css (the danger surface and border, the
 * 600 label, the rise-in, the 44px coarse-pointer hit targets). This
 * panel declares nothing of its own for it (the old scoped trio was
 * the sheet's copy-paste origin: bg-raised, the default border, and a
 * Discard in browser chrome) */
/* COMPACT (§7.7 ≤640): full screen — the header scrolls OFF, the
 * action footer stays sticky above the safe area */
@media (max-width: 640px) {
  .tor-dlg {
    width: 100vw;
    max-width: none;
    height: 100dvh;
    max-height: none;
    border-radius: 0;
    border: 0;
  }
  .tor-dlg-body {
    padding: var(--tor-space-3) var(--tor-space-3)
      calc(var(--tor-space-3) + env(safe-area-inset-bottom));
  }
  .tor-dlg-foot {
    position: sticky;
    bottom: 0;
    padding-bottom: calc(var(--tor-space-2) + env(safe-area-inset-bottom));
    background: var(--color-bg-overlay);
  }
}
</style>
