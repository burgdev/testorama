<script setup lang="ts">
/**
 * The TorDialog section: the act rung — a form with actions, the
 * dirty guard's inline ask, and a TorPopover INSIDE the dialog (the
 * containment proof: a picker over a modal layer stays reachable —
 * the S2 bare-layer test repeated through the real wrapper).
 *
 * The form's Name field is a TorInput (the ds follow-up of
 * 2026-11-26): a filled field clears on the first Esc and the dialog
 * stays; the next Esc closes it.
 */
import { ref } from 'vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorInput from '@/components/ui/TorInput.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

const formOpen = ref(false)
const dirtyOpen = ref(false)
const infoOpen = ref(false)
const stackOpen = ref(false)
const stackInnerOpen = ref(false)
const stackPopOpen = ref(false)
const name = ref('')
const bio = ref('')

/** the dirty demo: any text in the field is unsaved input */
function dirty(): boolean {
  return bio.value.trim() !== 'seed'
}

function onBioInput(ev: Event): void {
  bio.value = (ev.target as HTMLTextAreaElement).value
}

function saveForm(): void {
  name.value = ''
  formOpen.value = false
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-dialog"
  >
    <h2>TorDialog</h2>
    <p class="sec-note">
      The act rung: a form or an irreversible confirmation. NModal under the layer stack (trap/auto-focus off),
      never in the URL (Back still closes it), the inline ask on dirty input (the demo names what is lost: "Discard the unsaved note?").
    </p>

    <h3>A form dialog</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-dialog-form-open"
        @click="formOpen = true"
      >
        Open the form dialog
      </button>
      <span class="hint">Esc · Back · the × close; focus returns to this button. A filled Name clears on the first Esc (the dialog stays)</span>
    </div>

    <h3>The dirty guard</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-dialog-dirty-open"
        @click="dirtyOpen = true"
      >
        Open the dirty dialog
      </button>
      <span class="hint">edit the field, then Esc/Back — the inline ask, never a native confirm</span>
    </div>

    <!-- the form dialog: first field autofocus, sticky footer actions,
         full screen at ≤640 (§7.7) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorDialog v-model:open="formOpen" transient title="Create a saved filter" data-testid="sg-dialog-form">
      <div class="fields">
        <label class="field">
          <span>Name</span>
          <TorInput
            v-model="name"
            autofocus
            placeholder="nightly flaky set"
            data-testid="sg-dialog-form-name"
          />
        </label>
        <label class="field">
          <span>Shares</span>
          <TorInput
            model-value="project"
            disabled
          />
        </label>
        <!-- THE CONTAINMENT PROOF (task N.1): a TorPopover inside a real
             dialog — the picker lives in its OWN layer container above
             the modal, never inert, never trapped (S2's bare-layer test
             repeated through the wrapper) -->
        <div class="field">
          <TorPopover
            v-model:open="infoOpen"
            label="What a saved filter is"
            placement="top"
          >
            <template #trigger="{ props: tprops }">
              <button
                type="button"
                class="tor-btn ghost small"
                data-testid="sg-dialog-popover-open"
                v-bind="tprops"
              >
                What is this?
              </button>
            </template>
            <p class="pop-note">
              A saved filter is a named RSQL predicate pinned to the filter bar. It never leaves this project.
            </p>
          </TorPopover>
        </div>
      </div>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost small"
          @click="formOpen = false"
        >
          Cancel
        </button>
        <button
          type="button"
          class="tor-btn primary small"
          data-testid="sg-dialog-form-save"
          @click="saveForm()"
        >
          Create
        </button>
      </template>
    </TorDialog>

    <!-- the dirty dialog: the inline ask wired through the layer
         stack's dirty contract -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorDialog v-model:open="dirtyOpen" transient title="Edit the profile note" :dirty="dirty" dirty-label="Discard the unsaved note?" data-testid="sg-dialog-dirty">
      <div class="fields">
        <label class="field">
          <span>Note (edit me, then press Esc)</span>
          <textarea
            v-model="bio"
            rows="3"
            data-testid="sg-dialog-dirty-input"
            @input="onBioInput"
          >seed</textarea>
        </label>
      </div>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost small"
          @click="dirtyOpen = false"
        >
          Cancel
        </button>
      </template>
    </TorDialog>

    <h3>A popover inside the dialog</h3>
    <div class="pane">
      <span class="hint">
        open the form dialog, then its info popover — the picker stays reachable over the inert background
        (the S2 containment proof, through the real wrapper)
      </span>
    </div>
    <h3>The stack (a confirm inside a form)</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-dialog-stack-open"
        @click="stackOpen = true"
      >
        Open the nested pair
      </button>
      <span class="hint">dialog → dialog → popover: three layers, three Esc presses, three Back presses</span>
    </div>

    <!-- the nested pair: the ds-nav-back-race journey's three non-URL
         layers in one stack (dialog-1 modal, dialog-2 modal over it,
         popover non-modal above both) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorDialog v-model:open="stackOpen" transient title="Delete the filter set?" :width="480" data-testid="sg-dialog-stack-1">
      <p>Deleting removes the saved filter from every list on this project.</p>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost small"
          @click="stackOpen = false"
        >
          Keep
        </button>
        <button
          type="button"
          class="tor-btn danger small"
          data-testid="sg-dialog-stack-confirm"
          @click="stackInnerOpen = true"
        >
          Delete
        </button>
      </template>
    </TorDialog>
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorDialog v-model:open="stackInnerOpen" transient title="Really delete?" :width="400" data-testid="sg-dialog-stack-2">
      <p>This is the last chance.</p>
      <div class="stack-pop">
        <TorPopover
          v-model:open="stackPopOpen"
          label="What deletion does"
        >
          <template #trigger="{ props: tprops }">
            <button
              type="button"
              class="tor-btn ghost small"
              data-testid="sg-dialog-stack-pop"
              v-bind="tprops"
            >
              What happens?
            </button>
          </template>
          <p class="pop-note">
            The runs stay; only the named filter goes.
          </p>
        </TorPopover>
      </div>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost small"
          @click="stackInnerOpen = false"
        >
          Cancel
        </button>
      </template>
    </TorDialog>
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
.stack-pop {
  margin-top: var(--tor-space-2);
}
.fields {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.field {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  font-size: var(--tor-text-sm);
}
.field textarea {
  padding: var(--tor-space-1) var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
}
</style>
