<script setup lang="ts">
/**
 * The TorLoadMore section: idle, loading (label stays + spinner),
 * error (inline retry) and done (the footer is gone).
 */
import { ref } from 'vue'
import TorLoadMore from '@/components/ui/TorLoadMore.vue'
import { FIXTURE_PAGER } from '../fixtures'

const shown = ref(FIXTURE_PAGER.shown)
const loading = ref(false)
const error = ref<string | null>(null)

function loadMore(): void {
  loading.value = true
  error.value = null
  setTimeout(() => {
    loading.value = false
    // every other click fails — the retry state shows deterministically
    if ((shown.value / FIXTURE_PAGER.shown) % 2 === 0) error.value = 'The server closed the stream.'
    else shown.value = Math.min(FIXTURE_PAGER.total, shown.value + 1200)
  }, 600)
}

function retry(): void {
  error.value = null
  shown.value = Math.min(FIXTURE_PAGER.total, shown.value + 1200)
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-load-more"
  >
    <h2>TorLoadMore</h2>
    <p class="sec-note">
      One copy for every pager: ghost "Load more" + the mono counter; loading keeps the label; errors retry inline.
    </p>

    <h3>Interactive</h3>
    <div class="pane">
      <TorLoadMore
        :shown="shown"
        :total="FIXTURE_PAGER.total"
        :loading="loading"
        :error="error"
        @load-more="loadMore()"
        @retry="retry()"
      />
    </div>

    <h3>Loading · error · done</h3>
    <div class="pane">
      <TorLoadMore
        :shown="FIXTURE_PAGER.shown"
        :total="FIXTURE_PAGER.total"
        loading
      />
    </div>
    <div class="pane">
      <TorLoadMore
        :shown="FIXTURE_PAGER.shown"
        :total="FIXTURE_PAGER.total"
        error="Connection lost."
      />
    </div>
    <div class="pane">
      <TorLoadMore
        :shown="FIXTURE_PAGER.shownDone"
        :total="FIXTURE_PAGER.total"
      />
      <span class="done-note">everything loaded — the footer is gone</span>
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
.done-note {
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
</style>
