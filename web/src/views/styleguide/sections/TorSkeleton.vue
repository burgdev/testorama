<script setup lang="ts">
/**
 * The TorSkeleton section: the loading rung in its six shapes — the
 * fill and the shimmer are base.css's `.tor-shimmer` (no private
 * keyframes, L12).
 */
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-skeleton"
  >
    <h2>TorSkeleton</h2>
    <p class="sec-note">
      The page state ladder's LOADING rung, in the shape of what comes: the blocks are aria-hidden beside the word "Loading…", the shimmer is the one ambient carrier.
    </p>

    <h3>Table, the default (8 rows; below 1024 it draws the rows form)</h3>
    <div class="pane">
      <TorSkeleton />
    </div>

    <h3>Three rows (a short panel)</h3>
    <div class="pane">
      <TorSkeleton :rows="3" />
    </div>

    <h3>Rows (a list in a pane)</h3>
    <div class="pane">
      <TorSkeleton
        shape="rows"
        :rows="3"
      />
    </div>

    <h3>Detail</h3>
    <div class="pane">
      <TorSkeleton shape="detail" />
    </div>

    <h3>Lines (6)</h3>
    <div class="pane">
      <TorSkeleton
        shape="lines"
        :rows="6"
      />
    </div>

    <h3>Board</h3>
    <div class="pane">
      <TorSkeleton shape="board" />
    </div>

    <h3>Board, its head already drawn (the cards alone)</h3>
    <div class="pane">
      <TorSkeleton
        shape="board"
        :titled="false"
      />
    </div>

    <h3>Cards (the Projects overview from 1024 up)</h3>
    <div class="pane">
      <TorSkeleton
        shape="cards"
        :rows="4"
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
