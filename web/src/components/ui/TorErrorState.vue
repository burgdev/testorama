<script setup lang="ts">
/** Error state: what happened + what to do next, retry affordance. A failure
 *  that asking again cannot cure fills `actions` with its own verbs, which
 *  stand in Retry's place (openspec simplify-filter-field). */
import TorIcon from '@/components/ui/TorIcon.vue'

defineProps<{
  message: string
  guidance?: string
  /** an opaque reference the reader cites back: a server correlation id,
   *  shown WHOLE as the server sent it (never cut, never re-cast into an
   *  entity id's prefix-plus-tail — it is the log's key, not a citable
   *  entity), in the id type, the same string in `title`
   *  (fix-alpha3-key-and-error-contract) */
  correlationId?: string
}>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div
    class="state"
    role="alert"
  >
    <div
      class="state-icon"
      aria-hidden="true"
    >
      <TorIcon
        name="alert"
        :size="20"
      />
    </div>
    <p class="state-title">
      {{ message }}
    </p>
    <p
      v-if="correlationId"
      class="state-ref"
    >
      Correlation id
      <code
        class="state-id tor-mono tor-nums"
        :title="correlationId"
      >{{ correlationId }}</code>
    </p>
    <p
      v-if="guidance"
      class="state-hint"
    >
      {{ guidance }}
    </p>
    <div
      v-if="$slots.actions"
      class="state-actions"
    >
      <slot name="actions" />
    </div>
    <button
      v-else
      class="retry tor-hit"
      type="button"
      @click="emit('retry')"
    >
      <TorIcon
        name="refresh"
        :size="14"
      /> Retry
    </button>
  </div>
</template>

<style scoped>
.state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-8) var(--tor-space-6);
  text-align: center;
}
.state-icon {
  color: var(--color-intent-danger-text);
}
.state-title {
  margin: 0;
  font-size: var(--tor-text-base);
  color: var(--color-text-primary);
  max-width: 56ch;
  overflow-wrap: anywhere;
}
.state-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 52ch;
  overflow-wrap: anywhere;
}
.state-ref {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 52ch;
}
/* the id: whole on one line, the id type (mono, tabular); the line wraps
   before the id ever breaks */
.state-id {
  color: var(--color-text-primary);
  white-space: nowrap;
}
/* the host's verbs: Retry's place and spacing */
.state-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-2);
}
.retry {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: var(--tor-space-2);
  padding: 5px 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  cursor: pointer;
}
.retry:hover {
  background: var(--color-control-bg-hover);
}
</style>
