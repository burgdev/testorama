<script setup lang="ts">
/** Inline refresh-failure note (ux-overhaul blocker #2, lane B): a
 * failed live/background/poll refresh KEEPS the loaded data; this note
 * says what failed and offers the retry. It is never a data-emptying
 * error state: ErrorState stays reserved for surfaces with NOTHING
 * loaded (full-page replacement), this note rides ABOVE the stale but
 * still-shown data. Intent warning, never a status hue (status colors
 * only ever mean status). */
import TorIcon from './TorIcon.vue'

defineProps<{
  /** what failed, in copy: "the testrun list", "this report"… */
  subject: string
  /** the transport/API error text */
  reason: string
}>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <p
    class="stale-note"
    role="status"
    data-testid="stale-note"
  >
    <TorIcon
      class="stale-note-icon"
      name="alert"
      :size="13"
    />
    <span class="stale-note-text">
      Could not refresh {{ subject }}: {{ reason }}.
      <span class="stale-note-hint">Showing the last loaded data.</span>
    </span>
    <button
      type="button"
      class="stale-note-retry"
      data-testid="stale-note-retry"
      @click="emit('retry')"
    >
      <TorIcon
        name="refresh"
        :size="12"
      />
      Retry
    </button>
  </p>
</template>

<style scoped>
/* quiet warning strip: full border + subtle tint (never a side
 * stripe), one row, retry on the right */
.stale-note {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  margin: 0;
  padding: 6px var(--tor-space-3);
  border: 1px solid var(--color-intent-warning-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-warning-bg-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.stale-note-icon {
  flex: none;
  align-self: center;
  color: var(--color-intent-warning-text);
}
.stale-note-text {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
.stale-note-hint {
  color: var(--color-text-muted);
}
.stale-note-retry {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  align-self: center;
  padding: 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.stale-note-retry:hover,
.stale-note-retry:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.stale-note-retry:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>
