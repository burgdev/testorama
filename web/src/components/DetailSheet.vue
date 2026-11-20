<script setup lang="ts">
/**
 * DetailSheet (fable Block 0 R3, §2.3 THE SHEET PATTERN): the shared
 * compact master-detail surface. Below the wide tier the master list
 * IS the page and a selection pushes the detail as a full-screen
 * drawer — "placement right, width 100%" — whose header is the law's
 * `← Back · title · actions` row. The first consumer is the report
 * (TestRunReportView: the #res_ selection); defects and compare adopt
 * it in R6.
 *
 * THE OPEN STATE IS THE URL (the pattern's law, verbatim: "the sheet
 * is open exactly when the URL says a result/defect is selected; the
 * existing push-on-open / replace-on-step rule means hardware Back
 * closes the sheet with zero new state"). This component is therefore
 * CONTROLLED: `open` is derived by the host from the route, and every
 * close path — the Back button, Escape, the backdrop tap — emits
 * `close` and the HOST clears the URL. It never touches the router
 * itself, so a host whose sheet is view state (the report's Overview
 * sheet) uses the same component with its own flag.
 *
 * The drawer laws it owns (§2.6): NDrawer's defaults carry the focus
 * trap, Escape, scroll-lock and the mask; the opener gets focus back
 * on close; `prefers-reduced-motion` drops the slide for opacity; the
 * body pads the home-indicator band (env(safe-area-inset-bottom)).
 */
import { onBeforeUnmount, watch } from 'vue'
import { NDrawer } from 'naive-ui'
import TorIcon from '@/components/TorIcon.vue'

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
  }>(),
  { label: 'Details', backLabel: 'Back' },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'pane-keydown', ev: KeyboardEvent): void
}>()

/** the drawer law (§2.6): the opener gets focus back. Captured at
 *  open (the tree row, the failure-group button — whoever had focus),
 *  refocused on the drawer's after-leave, exactly like the More
 *  sheet's trigger return (BottomBar). */
let opener: HTMLElement | null = null
watch(
  () => props.open,
  (open) => {
    if (open) opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
    /* fix-mobile-report (the owner's ask 4: "maybe even remove top
     * navbar completely in test detail view"): while a full-screen
     * detail sheet is open, the app chrome (topbar + bottom bar)
     * steps aside at the compact tier — the sheet IS the page, and
     * the dimmed chrome behind the mask never shows through. The
     * class rides <html> so the shell (App.vue, a different subtree)
     * can key its compact rules off it without prop drilling. */
    document.documentElement.classList.toggle('tor-detail-open', open)
  },
)

onBeforeUnmount(() => {
  document.documentElement.classList.remove('tor-detail-open')
})

function onAfterLeave() {
  opener?.focus()
  opener = null
}
</script>

<template>
  <!-- bare NDrawer (the More-sheet pattern, never NDrawerContent):
       attrs land on the role="dialog" panel; the slot rides the
       content wrapper UNPADDED (native-scrollbar: the payload owns its
       scroll — a nested Naive scrollbar would fight it); display-
       directive "if" (default) so a closed sheet costs no DOM. -->
  <NDrawer
    :show="open"
    placement="right"
    width="100%"
    native-scrollbar
    :aria-label="label"
    data-testid="detail-sheet"
    :content-style="{
      height: '100%',
      display: 'flex',
      flexDirection: 'column',
      minWidth: 0,
    }"
    @update:show="(v: boolean) => { if (!v) emit('close') }"
    @after-leave="onAfterLeave"
  >
    <div
      class="ds-frame"
      @keydown="emit('pane-keydown', $event)"
    >
      <header class="ds-bar">
        <button
          type="button"
          class="ds-back"
          data-testid="detail-sheet-back"
          :aria-label="backLabel"
          :title="backLabel"
          @click="emit('close')"
        >
          <TorIcon
            name="chevron-left"
            :size="14"
          />
          <span>Back</span>
        </button>
        <span
          class="ds-title"
          :title="title"
        >{{ title }}</span>
        <!-- the actions cluster IS the right pane's bar (the report:
             pager · prev/next · ↗ external) — slotted by the host so
             the affordances stay the host's truth -->
        <div class="ds-actions">
          <slot name="actions" />
        </div>
      </header>
      <!-- the payload (the report's ReportDetailBody) owns the scroll;
           this wrapper only flexes it full-height and pads the
           home-indicator band (§2.6) -->
      <div class="ds-body">
        <slot />
      </div>
    </div>
  </NDrawer>
</template>

<style scoped>
.ds-frame {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  background: var(--color-bg-primary);
}
/* the header IS the wide pane's rightbar grammar (detail-chrome's
 * .rp-rightbar: the 40px action row, quiet border, pane background) */
.ds-bar {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px; /* the 40px row + the touch floor (§2.6 ≥40px) */
  padding: var(--tor-space-1) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.ds-back {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  min-height: 32px;
  padding: 0 var(--tor-space-2) 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.ds-back:hover {
  background: var(--color-control-bg-hover);
}
.ds-back:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ds-title {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.ds-actions {
  flex: none;
  display: flex;
  align-items: center;
  gap: 4px;
}
.ds-body {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  /* the payload rides the scroll; the inset keeps the home indicator
   * off the content's last row (§2.6) */
  padding-bottom: env(safe-area-inset-bottom);
}
.ds-body > :deep(*) {
  flex: 1 1 0;
  min-height: 0;
}
</style>

<style>
/* UNSCOPED on purpose (the BottomBar precedent): NDrawer portals its
 * panel to body, outside scoped reach. The reduced-motion law (§2.6):
 * no slide, opacity only — identical to the More sheet's rule. */
@media (prefers-reduced-motion: reduce) {
  .n-drawer-container .n-drawer,
  .n-drawer-container .n-drawer-mask {
    transition: none !important;
  }
}
</style>
