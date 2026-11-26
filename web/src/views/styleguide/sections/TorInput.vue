<script setup lang="ts">
/**
 * The TorInput section: the ONE text field — every state, and THE LAW
 * live (a filled field clears on the first Esc; the next Esc is the
 * layer stack's). The Esc demo sits in a real TorDialog so the law is
 * shown with the layer it protects.
 */
import { ref } from 'vue'
import TorInput from '@/components/ui/TorInput.vue'
import TorDialog from '@/components/ui/TorDialog.vue'

const empty = ref('')
const filled = ref('nightly flaky set')
const disabled = ref('ci-nightly#1')
const readonly = ref('RUN-2S4RW67')
const secret = ref('tor_ab12cd34')
const optOut = ref('a value that survives Esc')
const demo = ref('')
const clears = ref(0)
const dialogOpen = ref(false)
const saved = ref('')

function onClear(): void {
  clears.value += 1
}

function save(): void {
  saved.value = demo.value.trim()
  demo.value = ''
  dialogOpen.value = false
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-input"
  >
    <h2>TorInput</h2>
    <p class="sec-note">
      The one text field: the control fill, the default border, the control radius. A filled field clears itself on the
      first Esc and the dialog stays open; the next Esc closes it. An empty field's Esc closes on the first press.
    </p>

    <h3>Every state</h3>
    <div
      class="pane states"
      data-testid="sg-input-states"
    >
      <label class="field">
        <span>Empty (placeholder)</span>
        <TorInput
          v-model="empty"
          placeholder="e.g. nightly flaky set"
          data-testid="sg-input-empty"
        />
      </label>
      <label class="field">
        <span>Filled</span>
        <TorInput
          v-model="filled"
          data-testid="sg-input-filled"
        />
      </label>
      <label class="field">
        <span>Read-only</span>
        <TorInput
          v-model="readonly"
          readonly
          data-testid="sg-input-readonly"
        />
      </label>
      <label class="field">
        <span>Disabled</span>
        <TorInput
          v-model="disabled"
          disabled
          data-testid="sg-input-disabled"
        />
      </label>
      <label class="field">
        <span>Password</span>
        <TorInput
          v-model="secret"
          type="password"
          autocomplete="off"
          data-testid="sg-input-password"
        />
      </label>
      <label class="field">
        <span>Monospace (a host class)</span>
        <TorInput
          model-value="verdict==failed;(os=='linux mac')"
          class="tor-mono"
          readonly
          data-testid="sg-input-mono"
        />
      </label>
      <label class="field">
        <span>Esc opt-out (the value survives Esc)</span>
        <TorInput
          v-model="optOut"
          :esc-clear="false"
          data-testid="sg-input-optout"
        />
      </label>
    </div>

    <h3>The law, live (in a real dialog)</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-input-dialog-open"
        @click="dialogOpen = true"
      >
        Open the form dialog
      </button>
      <span class="hint">
        type a name, then Esc: the field clears and the dialog stays; Esc again closes it. Clears so far:
        <strong
          class="tor-nums"
          data-testid="sg-input-clears"
        >{{ clears }}</strong>
        <template v-if="saved">
          · saved: <span data-testid="sg-input-saved">{{ saved }}</span>
        </template>
      </span>
    </div>

    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorDialog v-model:open="dialogOpen" transient title="Create a saved filter" data-testid="sg-input-dialog">
      <label class="field">
        <span>Name (type, then press Esc)</span>
        <TorInput
          v-model="demo"
          autofocus
          placeholder="e.g. nightly flaky set"
          data-testid="sg-input-demo"
          @clear="onClear"
        />
      </label>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost small"
          @click="dialogOpen = false"
        >
          Cancel
        </button>
        <button
          type="button"
          class="tor-btn primary small"
          data-testid="sg-input-save"
          @click="save"
        >
          Create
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
  flex-wrap: wrap;
}
.states {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  align-items: start;
}
.field {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  font-size: var(--tor-text-sm);
}
.field > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
