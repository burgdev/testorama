<script setup lang="ts">
/** Arrivals feed: newest first, pause/resume, drop counter while paused. */
import { storeToRefs } from 'pinia'
import { useLiveStore } from '@/stores/live'
import { relTime } from '@/lib/format'
import TorIcon from './TorIcon.vue'

const live = useLiveStore()
const { arrivals, paused, arrivalsDropped } = storeToRefs(live)

const EVENT_LABEL: Record<string, string> = {
  'result.ingested': 'result',
  'testrun.started': 'started',
  'testrun.finished': 'finished',
  closed: 'closed',
  started: 'started',
  finished: 'finished',
}
</script>

<template>
  <section
    class="feed"
    aria-label="Live arrivals"
  >
    <header class="feed-head">
      <h2 class="feed-title">
        Arrivals
      </h2>
      <button
        class="pause"
        type="button"
        :aria-pressed="paused"
        @click="live.setPaused(!paused)"
      >
        <TorIcon
          :name="paused ? 'play' : 'pause'"
          :size="12"
        />
        {{ paused ? 'Resume' : 'Pause' }}
      </button>
    </header>
    <p
      v-if="paused && arrivalsDropped"
      class="dropped"
    >
      {{ arrivalsDropped }} event{{ arrivalsDropped === 1 ? '' : 's' }} while paused
    </p>
    <ol
      v-if="arrivals.length"
      class="lines"
      aria-live="off"
    >
      <li
        v-for="(a, i) in arrivals"
        :key="`${a.at}-${i}`"
        class="line"
        :data-event="a.event"
      >
        <span
          class="tor-status-dot"
          :class="a.status ?? 'unknown'"
          aria-hidden="true"
        />
        <span
          class="line-name"
          :title="a.name ?? a.testrun"
        >{{ a.name ?? a.testrun }}</span>
        <span class="line-kind">{{ EVENT_LABEL[a.event] ?? a.event }}</span>
        <span class="line-time tor-nums">{{ relTime(a.at) }}</span>
      </li>
    </ol>
    <p
      v-else
      class="empty"
    >
      No arrivals yet. Results, testruns and lifecycle changes land here as they stream in.
    </p>
  </section>
</template>

<style scoped>
.feed {
  display: flex;
  flex-direction: column;
  min-height: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
}
.feed-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--tor-space-3) var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
}
.feed-title {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  letter-spacing: 0.01em;
}
.pause {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pause[aria-pressed='true'] {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  border-color: var(--color-nav-item-text-active);
}
.pause:hover {
  background: var(--color-control-bg-hover);
}
.dropped {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-4);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  border-bottom: 1px solid var(--color-border-subtle);
}
.lines {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-2);
  overflow-y: auto;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.line {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px var(--tor-space-2);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  animation: line-in var(--tor-motion-base) var(--tor-ease-out);
}
@keyframes line-in {
  from {
    opacity: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .line {
    animation: none;
  }
}
.line-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.line-kind {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.line-time {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.empty {
  margin: 0;
  padding: var(--tor-space-6) var(--tor-space-4);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
</style>
