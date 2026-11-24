<script setup lang="ts">
/**
 * The TorInlineForm section: the one well-and-field grammar — a
 * filled well on the SURFACE ramp, secondary labels/hints, every
 * field one control fill. Pure fixtures (no API, no store).
 */
import { ref } from 'vue'
import { NSelect } from 'naive-ui'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'

const name = ref('')
const key = ref('')
const kind = ref<'label' | 'property'>('label')
const kindOptions = [
  { label: 'Label', value: 'label' },
  { label: 'Property', value: 'property' },
]
const submitted = ref('')
function submit(): void {
  submitted.value = name.value.trim() || '(empty name — the consumer validates)'
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-inline-form"
  >
    <h2>TorInlineForm</h2>
    <p class="sec-note">
      The one inline-form well: raised surface + dashed border (a container, never a control fill), labels secondary 500, hints secondary 400 — quieter text is a token step, never opacity.
    </p>

    <h3>The well</h3>
    <div class="pane">
      <TorInlineForm
        title="Add a source"
        data-testid="sg-iff"
        @submit="submit"
      >
        <label class="tor-iff-field">
          <span>Name <em>(required)</em></span>
          <input
            v-model="name"
            class="tor-iff-in"
            type="text"
            maxlength="128"
            placeholder="Requirements, PRs, change requests…"
            data-testid="sg-iff-name"
          >
        </label>
        <label class="tor-iff-field">
          <span>Property key <em>(regex, empty = whole value)</em></span>
          <input
            v-model="key"
            class="tor-iff-in tor-mono"
            type="text"
            placeholder="REQ-\d+"
            data-testid="sg-iff-key"
          >
        </label>
        <label class="tor-iff-field">
          <span>Kind</span>
          <NSelect
            v-model:value="kind"
            :options="kindOptions"
            data-testid="sg-iff-kind"
          />
        </label>
        <template #actions>
          <button
            class="primary"
            type="button"
            data-testid="sg-iff-add"
            @click="submit"
          >
            Add source
          </button>
        </template>
      </TorInlineForm>
      <p
        v-if="submitted"
        class="done-note"
      >submitted: {{ submitted }}</p>
    </div>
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
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-muted);
}
.sec-note {
  margin: 0;
  max-width: 75ch;
  color: var(--color-text-secondary);
}
.pane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
/* the section's own demo button (the consumer's primary grammar is
 * the zone's, not the primitive's) */
.primary {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.done-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
