<script setup lang="ts">
/**
 * The TorCollapsible section: the fold — titled, optional count
 * badge, the chevron animates the reveal (grid-rows + opacity tokens).
 */
import TorCollapsible from '@/components/ui/TorCollapsible.vue'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-collapsible"
  >
    <h2>TorCollapsible</h2>
    <p class="sec-note">
      The one fold: a titled section that opens and closes (the report's metadata folds, the globals fold) — the count badge is optional; the header is the whole click target (aria-expanded + aria-controls).
    </p>

    <div class="pane">
      <TorCollapsible
        title="Fixture fold"
        :count="4"
        open
      >
        <p class="sec-note">
          The content reveals with the motion tokens; the closed body leaves the tab order (inert + visibility), and Esc never closes a fold — it is not a layer.
        </p>
      </TorCollapsible>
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
</style>
