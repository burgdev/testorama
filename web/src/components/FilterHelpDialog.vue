<script setup lang="ts">
/**
 * Filter syntax help (RSQL/FIQL) — ported from the PoC's FilterHelpDialog
 * (the dialog the user praised), adapted to Testorama's field vocabulary:
 * built-in testrun fields + project properties + verdict/lifecycle/status.
 *
 * ux-overhaul F3 (the overlay half of major #10): the overlay runs the
 * focus-trap contract through useFocusTrap — focus lands on the close
 * control when it opens, Tab wraps the dialog, Esc closes, and focus
 * returns to the help trigger (the dialog mounts on open, so the
 * capture happens in onMounted).
 */
import { onMounted, ref } from 'vue'
import { useFocusTrap } from '@/composables/useFocusTrap'

const emit = defineEmits<{ close: [] }>()

const panelEl = ref<HTMLElement | null>(null)
const { rememberTrigger, focusPanel, restoreTrigger, trapTab } = useFocusTrap({
  panel: panelEl,
  active: () => true,
  // fix-round MUST 2: Esc goes through close() — the bare emit
  // skipped restoreTrigger, so Esc was the one exit that dropped focus
  // on the body instead of returning it to the help trigger
  onEscape: () => close(),
})

onMounted(() => {
  rememberTrigger()
  void focusPanel()
})

function close() {
  emit('close')
  // focus returns after the parent unmounts this dialog: restoreTrigger
  // must run while the trigger is still reachable, so order matters
  restoreTrigger()
}

const ROWS: { op: string; what: string; example: string }[] = [
  { op: ';', what: 'AND: every condition must match', example: 'branch==main;verdict==failed' },
  { op: ',', what: 'OR: any condition may match', example: 'verdict==failed,verdict==broken' },
  { op: '( )', what: 'grouping', example: '(verdict==failed,verdict==broken);branch==main' },
  { op: '==  !=', what: 'equals / not equals', example: 'lifecycle!=live' },
  { op: '=ge= =le= =gt= =lt=', what: 'comparison (>= <= > <)', example: 'failed=gt=0' },
  { op: '=in=', what: 'one of a list', example: 'env=in=(qa,stage)' },
  { op: '=out=', what: 'none of a list', example: 'env=out=(qa,stage)' },
  { op: "''", what: 'quote values with special characters', example: "zone=='east-1'" },
]
</script>

<template>
  <div
    class="backdrop"
    @click.self="close"
  >
    <div
      ref="panelEl"
      class="dialog"
      role="dialog"
      aria-modal="true"
      aria-label="Filter syntax help"
      tabindex="-1"
      @keydown.tab="trapTab"
    >
      <div class="dialog-head">
        <h3>Filter syntax (RSQL)</h3>
        <button
          class="dlg-x"
          type="button"
          aria-label="Close help"
          data-testid="filter-help-close"
          @click="close"
        >
          ×
        </button>
      </div>
      <div class="dialog-body">
        <p>
          Filters run over every testrun dimension: built-in fields plus the properties your uploads
          carry (branch, env, device, anything). Fields and values autocomplete in the filter bar;
          the chip builder covers AND conditions. Use
          <span class="tor-mono">,</span> and <span class="tor-mono">( )</span> in power mode (the
          terminal icon) when you need OR or grouping.
        </p>
        <table class="ops">
          <tbody>
            <tr
              v-for="r in ROWS"
              :key="r.op"
            >
              <th><code>{{ r.op }}</code></th>
              <td>{{ r.what }}</td>
              <td>
                <code class="tor-mono">{{ r.example }}</code>
              </td>
            </tr>
          </tbody>
        </table>
        <p>
          Built-in fields: <span class="tor-mono">verdict</span>,
          <span class="tor-mono">lifecycle</span>, <span class="tor-mono">branch</span>,
          <span class="tor-mono">build_name</span>, <span class="tor-mono">external_ref</span>,
          <span class="tor-mono">started</span>, <span class="tor-mono">finished</span>,
          <span class="tor-mono">duration</span>, and the counters
          (<span class="tor-mono">passed</span>, <span class="tor-mono">failed</span>,
          <span class="tor-mono">broken</span>, <span class="tor-mono">skipped</span>,
          <span class="tor-mono">total</span>, <span class="tor-mono">flaky</span>).
          <span class="tor-mono">started</span> / <span class="tor-mono">finished</span> accept
          <span class="tor-mono">YYYY-MM-DD</span> dates:
          <span class="tor-mono">finished=ge=2026-01-01</span>.
        </p>
        <p>
          Precedence: <span class="tor-mono">;</span> (AND) binds tighter than
          <span class="tor-mono">,</span> (OR). A run missing a filtered property is excluded, not an
          error.
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.backdrop {
  position: fixed;
  inset: 0;
  /* ABOVE the filter expand dialog's own backdrop (torf-backdrop, 90:
   * fix-report-defects-ux task 7 — the dialog footer's Help opened
   * UNDER the dialog at equal z because the teleported filter dialog
   * lands later in the DOM; the bar's question-mark button only
   * worked because no dialog was open). */
  z-index: 110;
  background: color-mix(in oklab, var(--color-bg-canvas) 60%, transparent);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 8vh var(--tor-space-4) var(--tor-space-4);
}
.dialog {
  width: 640px;
  max-width: 100%;
  max-height: 80vh;
  overflow: auto;
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-overlay);
  padding: var(--tor-space-4);
}
.dialog:focus {
  outline: none;
}
.dialog-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--tor-space-3);
}
.dialog-head h3 {
  margin: 0;
  font-size: var(--tor-text-lg);
}
.dlg-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-lg);
  cursor: pointer;
  padding: 2px 8px;
  border-radius: var(--tor-radius-control);
}
.dlg-x:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.dlg-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dialog-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 75ch;
}
.ops {
  border-collapse: collapse;
  width: 100%;
}
.ops th {
  text-align: left;
  font-weight: 500;
  padding: 4px 12px 4px 0;
  vertical-align: top;
  white-space: nowrap;
}
.ops td {
  padding: 4px 12px 4px 0;
  vertical-align: top;
}
.ops code {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
</style>
