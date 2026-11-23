<script setup lang="ts">
/**
 * The TorResourceState section: the ladder's top rung — one component
 * for absent (404), errored and back-affordance states, derived from
 * the resource kind or overridden per surface.
 */
import TorResourceState from '@/components/ui/TorResourceState.vue'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-resource-state"
  >
    <h2>TorResourceState</h2>
    <p class="sec-note">
      The one page-state component: derived titles from the kind, an explicit override for router 404s, and the optional in-content way back.
    </p>

    <h3>Derived from the error</h3>
    <div class="pane">
      <TorResourceState
        kind="Test run"
        :error="{ status: 404 }"
      />
    </div>

    <h3>Explicit (the router 404) + the way back</h3>
    <div class="pane">
      <TorResourceState
        title="Page not found"
        hint="The link may be stale — the run or case it pointed at is gone."
        back-label="Back to test runs"
        back-to="/"
      />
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
