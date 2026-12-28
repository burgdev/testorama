<script setup lang="ts">
/**
 * The TorStatusCount section: ONE chip — the filled capsule with the
 * Allure status glyph in the fixed square icon box plus the numeral.
 */
import TorStatusCount from '@/components/ui/TorStatusCount.vue'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-status-count"
  >
    <h2>TorStatusCount</h2>
    <p class="sec-note">
      The single status chip TorStatusCounts composes its row from — also usable alone inside a slotted host (the filter rows wrap these in their own buttons).
    </p>

    <div class="pane">
      <div class="row">
        <TorStatusCount
          status="failed"
          :count="12"
        />
        <TorStatusCount
          status="broken"
          :count="3"
        />
        <TorStatusCount
          status="passed"
          :count="4100"
        />
        <TorStatusCount
          status="skipped"
          :count="64"
        />
        <TorStatusCount
          status="total"
          :count="4182"
        />
      </div>
    </div>

    <h3>Not read yet ("Failed, loading"), and a failed read (no block)</h3>
    <div class="pane">
      <div class="row">
        <TorStatusCount status="failed" />
        <TorStatusCount status="passed" />
        <TorStatusCount status="total" />
        <TorStatusCount
          status="failed"
          unread
        />
      </div>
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
