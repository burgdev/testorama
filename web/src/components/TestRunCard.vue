<script setup lang="ts">
/** Live testrun card: identity, lifecycle pulse, counters, freshness. */
import type { TestRunItem } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'

import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import { shortId } from '@/lib/entityId'

defineProps<{ testrun: TestRunItem; now?: number }>()
const emit = defineEmits<{ open: [id: string] }>()
</script>

<template>
  <article
    class="card"
    :class="{ live: testrun.lifecycle === 'live' }"
    tabindex="0"
    :data-testrun="testrun.id"
    @click="emit('open', testrun.id)"
    @keydown.enter.prevent="emit('open', testrun.id)"
  >
    <header class="card-head">
      <TorStatusLabel :status="testrun.verdict || 'unknown'" />
      <span
        v-if="testrun.lifecycle === 'live'"
        class="livetag"
      ><span
        class="tor-live-dot"
        aria-hidden="true"
      /> {{ testrun.uploading ? 'uploading' : 'live' }}</span>
      <span class="time tor-nums">{{ relTime(testrun.startedAt || testrun.createdAt, now) }}</span>
    </header>
    <h3
      class="card-ref tor-mono"
      :title="testrun.externalRef || testrun.title || testrun.id"
    >
      {{ testrun.externalRef || testrun.title || shortId('run', testrun.id) }}
    </h3>
    <p
      v-if="testrun.title && testrun.externalRef"
      class="card-title"
    >
      {{ testrun.title }}
    </p>
    <TorCounterBar
      class="card-counters"
      :counts="testrun.counters"
    />
    <footer class="card-foot tor-nums">
      <span
        v-if="testrun.startedAt"
        class="dur"
      >{{ humanDuration((testrun.uploading || !testrun.endedAt ? Date.now() : testrun.endedAt) - testrun.startedAt) }}</span>
      <span
        v-if="testrun.lifecycle === 'live'"
        class="seq"
      >{{ testrun.counters.total }} results</span>
      <!-- "explicit" is the ordinary finish: no reason to name, as in the
           runs table and the report -->
      <span
        v-else-if="testrun.finishReason && testrun.finishReason !== 'explicit'"
        class="reason"
      >{{ testrun.finishReason }}</span>
    </footer>
  </article>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  box-shadow: var(--tor-shadow-sm);
  cursor: pointer;
  min-width: 0;
  transition: border-color var(--tor-motion-fast) var(--tor-ease-out);
}
.card:hover {
  border-color: var(--color-border-default);
}
.card-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0; /* flex child: shrink, never drive the card wide (D4) */
}
.card-head > * {
  min-width: 0;
}
/* fix-live-label-contrast: the live word reads the accent text pair,
 * 7.91:1 light and 8.21:1 dark on the card's primary surface; "live"
 * and "uploading" share the rule, and the dot keeps the pulse */
.livetag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  font-weight: 500;
}
.time {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.card-ref {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-counters {
  align-self: stretch;
}
.card-foot {
  display: flex;
  gap: var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  min-width: 0;
}
.card-foot > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
