<script setup lang="ts">
/**
 * The TorSheet section: the compact master-detail rung — URL-bound
 * through useSelectionRoute (push on open, replace on step, Back
 * closes), plus the bottom placement (the compact menu sheet) as a
 * view-state sheet (Back closes it through the layer stack), plus the
 * DIRTY GUARD (the ds follow-up of 2026-11-26: the TorDialog contract
 * ported — every close path asks before it discards unsaved input), plus
 * a sheet WITHOUT a title (openspec unify-defects-runs-anatomy, M11: the
 * bar carries the back and the actions only; the payload's heading is
 * the one title).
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

/** M11: the untitled sheet, a view-state layer opened from the URL */
const untitledOpen = computed(() => route.query['sg-untitled'] === '1')
function openUntitled(): void {
  void router.replace({ query: { ...route.query, 'sg-untitled': '1' } })
}
function closeUntitled(): void {
  const q = { ...route.query }
  delete q['sg-untitled']
  void router.replace({ query: q })
}

const bottomOpen = computed(() => route.query['sg-bottom'] === '1')
function openBottom(): void {
  void router.replace({ query: { ...route.query, 'sg-bottom': '1' } })
}
function closeBottom(): void {
  const q = { ...route.query }
  delete q['sg-bottom']
  void router.replace({ query: q })
}

/** the dirty-guard demo: a URL-bound sheet whose note is unsaved input.
 *  Hardware Back over it is the interesting path — its Discard is
 *  closed BY THE REPLAYED TRAVERSAL (the URL drops ?sg-dirty=), never
 *  by the host's own close. */
const SEED = 'the saved note'
const dirtyOpen = computed(() => route.query['sg-dirty'] === '1')
const note = ref(SEED)
const discards = ref(0)
function openDirty(): void {
  note.value = SEED
  void router.replace({ query: { ...route.query, 'sg-dirty': '1' } })
}
function closeDirty(): void {
  const q = { ...route.query }
  delete q['sg-dirty']
  void router.replace({ query: q })
}
function noteDirty(): boolean {
  return dirtyOpen.value && note.value !== SEED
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

    <h3>A sheet without a title</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-sheet-untitled-open"
        @click="openUntitled()"
      >
        Open the untitled sheet
      </button>
      <span class="hint">no title given: "‹ Defects" and the actions only; the heading inside is the one title</span>
    </div>

    <h3>The dirty guard</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-sheet-dirty-open"
        @click="openDirty()"
      >
        Open the dirty sheet
      </button>
      <span class="hint">
        edit the note, then Esc / the mask / ← Back / hardware Back — the inline ask; Keep editing returns to the
        field. Discards: <strong
          class="tor-nums"
          data-testid="sg-sheet-dirty-discards"
        >{{ discards }}</strong>
      </span>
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

    <!-- M11 (openspec unify-defects-runs-anatomy): a sheet WITHOUT a title:
         the bar carries the back and the actions only; the payload's own
         heading is the one title -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorSheet url-key="sg-untitled" view-state :open="untitledOpen" back-name="Defects" label="Defect overview" data-testid="sg-sheet-untitled" @close="closeUntitled()">
      <div class="sheet-demo">
        <h2 class="sg-sheet-heading">
          Overview
        </h2>
        <p class="hint">
          No title was given: the bar reads "‹ Defects" alone, and the heading above is the sheet's one title.
        </p>
      </div>
    </TorSheet>

    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorSheet url-key="sg-bottom" view-state placement="bottom" :open="bottomOpen" title="More" back-label="Close" @close="closeBottom()">
      <div class="sheet-demo bottom">
        <p>The compact menu sheet: content-sized (height auto), the grabber row, × in the header.</p>
      </div>
    </TorSheet>

    <!-- the dirty-guard demo (the TorDialog contract): `dirty` guards
         EVERY close path; the ask renders inside the sheet -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorSheet url-key="sg-dirty" :open="dirtyOpen" title="Edit the note" label="Edit the sheet note" back-name="Overview" :dirty="noteDirty" dirty-label="Discard the unsaved note?" data-testid="sg-sheet-dirty" @close="closeDirty()" @discard="discards += 1">
      <div class="sheet-demo">
        <label class="sheet-field">
          <span>Note (edit me, then press Esc)</span>
          <textarea
            v-model="note"
            rows="4"
            data-testid="sg-sheet-dirty-note"
          />
        </label>
        <p class="hint">
          Esc, the mask, ← Back and hardware Back all ask before this sheet closes with an unsaved note. Hardware
          Back's Discard is closed by the replayed traversal itself.
        </p>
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
.sg-sheet-heading {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-md);
  font-weight: 600;
}
.sheet-field {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  font-size: var(--tor-text-sm);
}
.sheet-field > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.sheet-field textarea {
  padding: var(--tor-space-1) var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  resize: vertical;
}
</style>
