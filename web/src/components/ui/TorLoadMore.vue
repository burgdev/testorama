<script setup lang="ts">
/**
 * THE pager footer (add-design-system S2, DESIGN.md §2.3 + §5.2): one
 * copy for the ~20 hand-rolled "load more" footers (§1.5 — five copy
 * variants, two retry states, the rest swallowing errors).
 *
 * THE ANATOMY (§5.2): a ghost "Load more" + the mono counter
 * "120 of 4,812" (`.tor-nums` + toLocaleString); while loading the
 * LABEL STAYS and a 12px spinner fades in at the leading edge (never
 * a text swap to "loading…"); errors read "Did not load. Retry" with
 * the retry inline.
 */
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** how many items are rendered now */
    shown: number
    /** the full count (hidden when equal to shown) */
    total: number
    loading?: boolean
    /** error text from the failed page load (drives the retry row) */
    error?: string | null
    /** verb override for surfaces that page by time ("Load older runs") */
    label?: string
  }>(),
  { loading: false, error: null, label: 'Load more' },
)

const emit = defineEmits<{ 'load-more': []; retry: [] }>()

const count = computed(() => `${props.shown.toLocaleString()} of ${props.total.toLocaleString()}`)
const visible = computed(() => props.shown < props.total)
</script>

<template>
  <div
    v-if="visible || error"
    class="tor-more"
  >
    <template v-if="error">
      <span
        class="tor-more-err"
        role="alert"
      >Did not load. {{ error }}</span>
      <button
        class="tor-btn ghost small"
        type="button"
        data-testid="tor-more-retry"
        @click="emit('retry')"
      >
        Retry
      </button>
    </template>
    <template v-else>
      <button
        class="tor-btn ghost small tor-more-btn"
        type="button"
        :disabled="loading"
        :aria-busy="loading || undefined"
        data-testid="tor-more"
        @click="emit('load-more')"
      >
        <!-- the 12px spinner fades in at the leading edge while the
             label stays (§5.2) — never a text swap -->
        <span
          v-if="loading"
          class="tor-more-spin tor-spin"
          aria-hidden="true"
        />
        {{ label }}
      </button>
      <span
        class="tor-more-count tor-mono tor-nums"
        data-testid="tor-more-count"
      >{{ count }}</span>
    </template>
  </div>
</template>

<style scoped>
.tor-more {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-3) 0;
}
.tor-more-btn {
  gap: 6px;
}
/* the spinner: the SHARED carrier (.tor-spin rides base.css's keyframe
 * + the reduced-motion block — L10/L12: no local durations, no local
 * keyframes) */
.tor-more-spin {
  width: 12px;
  height: 12px;
  border-radius: var(--tor-radius-pill);
  border: 1.5px solid var(--color-border-default);
  border-top-color: var(--color-text-secondary);
}
.tor-more-count {
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
.tor-more-err {
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
}
</style>
