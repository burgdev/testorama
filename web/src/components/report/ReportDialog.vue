<script setup lang="ts">
/**
 * ReportDialog (openspec add-ui-refactor, D0.4): the report opens
 * IN-PLACE — a docked split panel (default) or the fullscreen overlay —
 * and its BODY is the composed style view (ReportStyleView: tree + list
 * + the tabbed detail; one implementation, three mounts — pane, dialog,
 * standalone style URL). The runs context (filters, selection, scroll)
 * survives untouched: opening and closing only mounts and unmounts this
 * overlay, the route never changes.
 *
 * Chrome (D0.2 — TestOps glue lives AROUND the view): fullscreen toggle,
 * external-link button (canonical report URL, target=_blank) and close.
 * Esc closes; focus moves into the dialog on open and returns to the
 * opener on close. Pane-expand opens the same dialog with
 * layout=single + the result preselected (the detail, full width).
 */
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import ReportStyleView from '@/views/ReportStyleView.vue'

const props = defineProps<{
  /** the testrun whose report renders (the composed style view body) */
  testrunId: string
  /** full report (tree + list + detail) or single-test detail-only */
  layout?: 'full' | 'single'
  /** layout=single preselection (the pane-expand target) */
  resultId?: string
  /** dialog accessible name */
  title: string
  /** canonical standalone URL for the external-link button */
  externalHref: string
}>()

const emit = defineEmits<{ close: [] }>()

const fullscreen = ref(false)
const closeBtn = ref<HTMLButtonElement | null>(null)
let restoreFocus: HTMLElement | null = null

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.stopPropagation()
    emit('close')
    return
  }
  // Focus trap (review finding 1): aria-modal must mean Tab cannot escape
  // into the background app — cycle within the card. Runs from both the
  // card-level binding and the window capture listener (target resolution
  // via closest). Note: keys pressed INSIDE the iframe never reach the
  // parent document (finding 2 — Esc relay via shell postMessage, ledgered).
  // Focus trap runs ONLY in fullscreen (modal); split view is
  // deliberately NON-modal — focus may move to the runs context.
  if (e.key === 'Tab' && fullscreen.value) {
    const card = (e.target instanceof HTMLElement ? e.target : null)?.closest('.rd-card')
    if (!card) return
    const focusables = Array.from(
      card.querySelectorAll<HTMLElement>('a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])'))
    if (focusables.length === 0) return
    const first = focusables[0]!
    const last = focusables[focusables.length - 1]!
    const active = document.activeElement
    if (e.shiftKey && (active === first || active === card || active === document.body)) {
      e.preventDefault()
      last.focus()
    } else if (!e.shiftKey && (active === last || active === document.body)) {
      e.preventDefault()
      first.focus()
    }
  }
}

onMounted(() => {
  restoreFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
  window.addEventListener('keydown', onKeydown, true)
  void nextTick(() => closeBtn.value?.focus())
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown, true)
  restoreFocus?.focus()
})

</script>

<template>
  <Teleport to="body">
    <!-- SPLIT (default): docked right panel, NO backdrop — the runs
         context beside it stays visible + interactive (that is the
         point of split view); non-modal: Esc closes, no focus trap.
         FULLSCREEN: the near-full overlay with modal semantics
         (backdrop, aria-modal, focus trap). -->
    <div
      v-if="!fullscreen"
      class="rd-docked"
      data-testid="report-dialog-split"
    >
      <div
        class="rd-card rd-docked-card"
        role="dialog"
        :aria-label="props.title"
      >
        <header class="rd-bar">
          <span class="rd-title">{{ props.title }}</span>
          <div class="rd-actions">
            <button
              class="rd-btn"
              type="button"
              title="Fullscreen"
              data-testid="report-dialog-fullscreen"
              @click="fullscreen = true"
            >
              <TorIcon
                name="fullscreen"
                :size="14"
              />
              <span class="tor-sr">Fullscreen report</span>
            </button>
            <a
              class="rd-btn"
              :href="props.externalHref"
              target="_blank"
              rel="noopener"
              title="Open the standalone report in a new tab"
              data-testid="report-dialog-external"
            >
              <TorIcon
                name="external"
                :size="14"
              />
              <span>Open standalone</span>
            </a>
            <button
              ref="closeBtn"
              class="rd-btn"
              type="button"
              title="Close (Esc)"
              data-testid="report-dialog-close"
              @click="emit('close')"
            >
              <TorIcon
                name="x"
                :size="14"
              />
              <span class="tor-sr">Close report dialog</span>
            </button>
          </div>
        </header>
        <div class="rd-body">
          <ReportStyleView
            :testrun-id="props.testrunId"
            :layout="props.layout ?? 'full'"
            :result-id="props.resultId"
          />
        </div>
      </div>
    </div>
    <!-- FULLSCREEN (overhaul item 5): the composed detail as an NModal —
         the description/traceback fullscreen pattern, replacing the old
         custom CSS overlay. Focus trap, Esc, backdrop via naive-ui. -->
    <NModal
      :show="fullscreen"
      data-testid="report-dialog"
      @update:show="(v: boolean) => { if (!v) { fullscreen = false; emit('close') } }"
    >
      <div
        v-if="fullscreen"
        class="rd-card rd-fullscreen"
        role="dialog"
        aria-modal="true"
        :aria-label="props.title"
      >
        <header class="rd-bar">
          <span class="rd-title">{{ props.title }}</span>
          <div class="rd-actions">
            <button
              class="rd-btn"
              type="button"
              :aria-pressed="fullscreen"
              :title="fullscreen ? 'Exit fullscreen' : 'Fullscreen'"
              data-testid="report-dialog-fullscreen"
              @click="fullscreen = !fullscreen"
            >
              <TorIcon
                :name="fullscreen ? 'exit-fullscreen' : 'fullscreen'"
                :size="14"
              />
              <span class="tor-sr">{{ fullscreen ? 'Exit fullscreen' : 'Fullscreen' }}</span>
            </button>
            <a
              class="rd-btn"
              :href="props.externalHref"
              target="_blank"
              rel="noopener"
              title="Open the standalone report in a new tab"
              data-testid="report-dialog-external"
            >
              <TorIcon
                name="external"
                :size="14"
              />
              <span>Open standalone</span>
            </a>
            <button
              ref="closeBtn"
              class="rd-btn"
              type="button"
              title="Close (Esc)"
              data-testid="report-dialog-close"
              @click="emit('close')"
            >
              <TorIcon
                name="x"
                :size="14"
              />
              <span class="tor-sr">Close report dialog</span>
            </button>
          </div>
        </header>
        <div class="rd-body">
          <ReportStyleView
            :testrun-id="props.testrunId"
            :layout="props.layout ?? 'full'"
            :result-id="props.resultId"
          />
        </div>
      </div>
    </NModal>
  </Teleport>
</template>

<style scoped>

/* SPLIT default (D0 round 2): docked right panel — the runs context
 * stays visible and interactive beside it (non-modal). */
.rd-docked {
  position: fixed;
  inset: 0 0 0 auto;
  width: min(720px, 50vw);
  z-index: 80;
  pointer-events: none;
  display: flex;
}
.rd-docked-card {
  pointer-events: auto;
  width: 100%;
  height: 100dvh;
  border-radius: 0;
  border-width: 0 0 0 1px;
}

/* body-level fixed overlay: out of the shell's flow entirely — it cannot
 * grow any document- or pane-level scrollbar (per-pane scroll law) */
.rd-backdrop {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: flex;
  align-items: center;
  justify-content: center;
  background: color-mix(in oklab, var(--color-bg-canvas) 72%, transparent);
  backdrop-filter: blur(2px);
}
.rd-card {
  display: flex;
  flex-direction: column;
  width: min(1400px, 94vw);
  height: 92dvh;
  border-radius: var(--tor-radius-pane);
  border: 1px solid var(--color-border-default);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
  overflow: hidden;
}
/* the NModal fullscreen: fills the overlay with a small margin —
 * the NModal provides the backdrop; this card fills it */
.rd-fullscreen {
  width: calc(100vw - 32px);
  height: calc(100dvh - 32px);
  max-width: 1600px;
}
.rd-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  flex: none;
}
.rd-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rd-actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  flex: none;
}
.rd-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-decoration: none;
  cursor: pointer;
}
.rd-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rd-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rd-btn[aria-pressed='true'] {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rd-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
</style>
