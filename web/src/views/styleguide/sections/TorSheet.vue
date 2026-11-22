<script setup lang="ts">
/**
 * The TorSheet section: the compact master-detail rung — URL-bound
 * through useSelectionRoute (push on open, replace on step, Back
 * closes), plus the bottom placement (the compact menu sheet) as a
 * view-state sheet (Back closes it through the layer stack).
 */
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import TorSheet from '@/components/ui/TorSheet.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { useSelectionRoute } from '@/composables/useSelectionRoute'

const route = useRoute()
const router = useRouter()

/** the URL-bound demo: the harness's own query key — the sheet is
 *  open exactly when ?sg-sheet= says so */
const sel = useSelectionRoute({ key: 'sg-sheet' })
const popOpen = ref(false)
const items = ['ci-nightly#1', 'live-run-44', 'api/login']
const title = computed(() => sel.selected.value || 'Overview')
const stepTarget = computed(() => items[(items.indexOf(sel.selected.value) + 1) % items.length] ?? '')

const bottomOpen = computed(() => route.query['sg-bottom'] === '1')
function openBottom(): void {
  void router.replace({ query: { ...route.query, 'sg-bottom': '1' } })
}
function closeBottom(): void {
  const q = { ...route.query }
  delete q['sg-bottom']
  void router.replace({ query: q })
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-sheet"
  >
    <h2>TorSheet</h2>
    <p class="sec-note">
      The compact master-detail rung: the list IS the page, the selection rides a full-width drawer. The open
      state is the URL — push on open, replace on step, hardware Back closes it.
    </p>

    <h3>URL-bound (right placement)</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-sheet-open"
        @click="sel.open(items[0] ?? '')"
      >
        Open a selection
      </button>
      <span class="hint">selected: {{ sel.selected.value || '— the overview state' }} — the step and close controls live INSIDE the sheet</span>
    </div>

    <h3>Bottom placement (the menu sheet)</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-sheet-bottom-open"
        @click="openBottom()"
      >
        Open the bottom sheet
      </button>
      <span class="hint">the BottomBar "more" pattern — a view-state layer, Esc closes</span>
    </div>

    <!-- L19: the url-key marker rides the tag line -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorSheet url-key="sg-sheet" :open="sel.isOpen.value" :title="title" label="Fixture selection" @close="sel.close()">
      <div class="sheet-demo">
        <p>
          The selected fixture:
          <strong data-testid="sg-sheet-selected">{{ sel.selected.value }}</strong>
        </p>
        <p class="hint">
          Back now closes this sheet (the URL drops ?sg-sheet=). Stepping REPLACED — one Back returns here
          however many items you stepped through.
        </p>
        <div>
          <button
            type="button"
            class="tor-btn ghost small"
            data-testid="sg-sheet-step"
            @click="sel.step(stepTarget)"
          >
            Step to the next item
          </button>
        </div>
        <!-- the ladder STACKS: an action popover inside the sheet (the
             ds-nav-order journey's rung: popover → sheet → zen) -->
        <div>
          <TorPopover
            v-model:open="popOpen"
            label="Sheet actions"
          >
            <template #trigger="{ props: tprops }">
              <button
                type="button"
                class="tor-btn ghost small"
                data-testid="sg-sheet-popover-open"
                v-bind="tprops"
              >
                Actions
              </button>
            </template>
            <p class="pop-note">
              A popover pinned INSIDE the sheet — Esc closes it before the sheet.
            </p>
          </TorPopover>
        </div>
      </div>
    </TorSheet>

    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorSheet url-key="sg-bottom" view-state placement="bottom" :open="bottomOpen" title="More" back-label="Close" @close="closeBottom()">
      <div class="sheet-demo bottom">
        <p>The compact menu sheet: content-sized (height auto), the grabber row, × in the header.</p>
      </div>
    </TorSheet>
  </section>
</template>

<style scoped>
.sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.sec h2 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
}
.sec h3 {
  margin: var(--tor-space-3) 0 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.sec-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 75ch;
}
.pane {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  flex-wrap: wrap;
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pop-note {
  margin: 0;
  max-width: 34ch;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.sheet-demo {
  padding: var(--tor-space-3);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.sheet-demo.bottom {
  padding-bottom: calc(var(--tor-space-3) + env(safe-area-inset-bottom));
}
</style>
