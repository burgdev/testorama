<script setup lang="ts">
/**
 * The TorErrorState section: the page-level failure (role=alert, the
 * guidance sentence, the retry verb), and the state with a cited
 * reference: a server correlation id shown whole as sent between the
 * title and the hint (fix-alpha3-key-and-error-contract), and the state
 * whose host fills `actions` because asking again cannot cure the failure
 * (simplify-filter-field).
 */
import TorErrorState from '@/components/ui/TorErrorState.vue'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-error-state"
  >
    <h2>TorErrorState</h2>
    <p class="sec-note">
      The page state ladder's ERROR rung — a failed surface with a retry verb; errors are never swallowed.
    </p>

    <div class="pane">
      <TorErrorState
        message="Test runs did not load"
        guidance="The server closed the stream. Check the connection and retry."
      />
    </div>
    <h3>With a correlation id (a 5xx)</h3>
    <div class="pane">
      <TorErrorState
        message="Projects unavailable: server error (500)"
        correlation-id="4895250ed57b"
        guidance="Quote the correlation id when reporting this."
      />
    </div>
    <h3>With the host's verbs (asking again cannot cure it)</h3>
    <div class="pane">
      <TorErrorState
        message="This filter cannot be read"
        guidance="Unknown filter field &quot;flavor&quot;"
      >
        <template #actions>
          <button
            class="tor-btn ghost tor-hit"
            type="button"
          >
            Edit filter
          </button>
          <button
            class="tor-btn ghost tor-hit"
            type="button"
          >
            Clear filter
          </button>
        </template>
      </TorErrorState>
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
  font-size: var(--tor-text-sm);
}
.pane {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
</style>
