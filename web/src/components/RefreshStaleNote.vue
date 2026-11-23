<script setup lang="ts">
/** Inline refresh-failure note (ux-overhaul blocker #2, lane B): a
 *  failed live/background/poll refresh KEEPS the loaded data; this note
 *  says what failed and offers the retry. It is never a data-emptying
 *  error state: ErrorState stays reserved for surfaces with NOTHING
 *  loaded (full-page replacement), this note rides ABOVE the stale but
 *  still-shown data. Intent warning, never a status hue (status colors
 *  only ever mean status).
 *
 *  THE THREE STATES (add-design-system S-L, §8.5 — one component,
 *  one inline-strip shape, three sentences):
 *  - `failed` (the original): "Could not refresh {subject}: {reason}.
 *    Showing the last loaded data. Retry" — something broke, the data
 *    on screen is stale but kept.
 *  - `reconnecting`: "Live updates paused, retrying. Showing the last
 *    loaded data. Refresh now" — the transport dropped and is
 *    retrying (the live store's reconnecting/polling states). Quieter
 *    by design: an interruption is expected, not an error — the
 *    neutral border carries it (the warning tint stays reserved for
 *    actual failure).
 *  - `conflict` (L.5, the unsaved-edit banner — the dirty law's
 *    cousin): "This {subject} changed while you were editing.
 *    Reload · Keep editing" — a live update arrived for the OPEN
 *    entity while the user had unsaved edits. NEVER an overwrite: the
 *    host wires `reload` to `useLiveEntity().reload()` and
 *    `keep-editing` to `.keepEditing()`.
 *  All three announce politely (role="status"): the strip sits where
 *  the user is working, so assertive interruption buys nothing.
 */
import { computed } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = withDefaults(
  defineProps<{
    /** the state's variant (default `failed`) */
    variant?: 'failed' | 'reconnecting' | 'conflict'
    /** what the note is about, in copy: failed — "the testrun list";
     *  conflict — "defect" ("This defect changed…") */
    subject: string
    /** the transport/API error text (failed only) */
    reason?: string
    /** the retry button's label override (default Retry / Refresh now) */
    retryLabel?: string
  }>(),
  { variant: 'failed', reason: undefined, retryLabel: undefined },
)
const emit = defineEmits<{ retry: []; reload: []; 'keep-editing': [] }>()

const isReconnecting = computed(() => props.variant === 'reconnecting')
const isConflict = computed(() => props.variant === 'conflict')
const actionLabel = computed(() => props.retryLabel ?? (isReconnecting.value ? 'Refresh now' : 'Retry'))
</script>

<template>
  <p
    class="stale-note"
    :class="{ quiet: isReconnecting }"
    role="status"
    data-testid="stale-note"
    :data-variant="props.variant"
  >
    <TorIcon
      class="stale-note-icon"
      :name="isConflict ? 'alert' : isReconnecting ? 'refresh' : 'alert'"
      :size="13"
    />
    <span class="stale-note-text">
      <template v-if="isConflict">
        This {{ subject }} changed while you were editing.
        <span class="stale-note-hint">Your edits are kept until you choose.</span>
      </template>
      <template v-else-if="isReconnecting">
        Live updates paused, retrying.
        <span class="stale-note-hint">Showing the last loaded data.</span>
      </template>
      <template v-else>
        Could not refresh {{ subject }}: {{ reason }}.
        <span class="stale-note-hint">Showing the last loaded data.</span>
      </template>
    </span>
    <template v-if="isConflict">
      <button
        type="button"
        class="stale-note-retry"
        data-testid="stale-note-reload"
        @click="emit('reload')"
      >
        Reload
      </button>
      <button
        type="button"
        class="stale-note-ghost"
        data-testid="stale-note-keep-editing"
        @click="emit('keep-editing')"
      >
        Keep editing
      </button>
    </template>
    <button
      v-else
      type="button"
      class="stale-note-retry"
      data-testid="stale-note-retry"
      @click="emit('retry')"
    >
      <TorIcon
        name="refresh"
        :size="12"
      />
      {{ actionLabel }}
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
/* the reconnecting variant is EXPECTED, not failed: the neutral
 * border carries it — the warning tint stays reserved for actual
 * failure (§8.5: an interruption is not an error) */
.stale-note.quiet {
  border-color: var(--color-border-default);
  background: var(--color-bg-raised);
}
.stale-note-icon {
  flex: none;
  align-self: center;
  color: var(--color-intent-warning-text);
}
.stale-note.quiet .stale-note-icon {
  color: var(--color-icon-muted);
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
/* the conflict pair: Reload is the verb (the filled intent), Keep
 * editing the decline — both stay in the strip's quiet register */
.stale-note-ghost {
  flex: none;
  align-self: center;
  padding: 2px 10px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.stale-note-ghost:hover,
.stale-note-ghost:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
</style>
