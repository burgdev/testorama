<script setup lang="ts">
/** Live launch card: identity, lifecycle pulse, counters, freshness. */
import type { LaunchItem } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import StatusChip from './StatusChip.vue'
import CounterBar from './CounterBar.vue'

defineProps<{ launch: LaunchItem; now?: number }>()
const emit = defineEmits<{ open: [id: string] }>()
</script>

<template>
  <article
    class="card"
    :class="{ live: launch.lifecycle === 'live' }"
    tabindex="0"
    :data-launch="launch.id"
    @click="emit('open', launch.id)"
    @keydown.enter.prevent="emit('open', launch.id)"
  >
    <header class="card-head">
      <StatusChip
        :status="launch.lifecycle === 'live' ? 'unknown' : (launch.verdict || 'unknown')"
        compact
      />
      <span
        v-if="launch.lifecycle === 'live'"
        class="livetag"
      ><span
        class="tor-live-dot"
        aria-hidden="true"
      /> live</span>
      <span class="time tor-nums">{{ relTime(launch.startedAt || launch.createdAt, now) }}</span>
    </header>
    <h3 class="card-ref tor-mono">
      {{ launch.externalRef || launch.title || launch.id }}
    </h3>
    <p
      v-if="launch.title && launch.externalRef"
      class="card-title"
    >
      {{ launch.title }}
    </p>
    <CounterBar
      class="card-counters"
      :counts="launch.counters"
      :bar-width="'100%'"
    />
    <footer class="card-foot tor-nums">
      <span
        v-if="launch.startedAt"
        class="dur"
      >{{ humanDuration((launch.endedAt ?? Date.now()) - launch.startedAt) }}</span>
      <span
        v-if="launch.lifecycle === 'live'"
        class="seq"
      >{{ launch.counters.total }} results</span>
      <span
        v-else-if="launch.finishReason"
        class="reason"
      >{{ launch.finishReason }}</span>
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
  cursor: pointer;
  min-width: 0;
  transition: border-color var(--tor-motion-fast) var(--tor-ease-out);
}
.card:hover {
  border-color: var(--color-border-default);
}
.card:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.livetag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--tor-live-pulse);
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
.card-counters :deep(.bar) {
  height: 8px;
  border-radius: 4px;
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
