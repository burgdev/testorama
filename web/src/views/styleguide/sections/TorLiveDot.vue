<script setup lang="ts">
/**
 * The TorLiveDot section: the ONE dot and its connection states —
 * spring pulse = live, muted = connecting / paused (retrying), idle
 * renders nothing. No shell dot exists; the surfaces that show
 * liveness adopt exactly this component.
 */
import { ref } from 'vue'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import type { LiveDotState } from '@/components/ui/torLiveDot.types'

const state = ref<LiveDotState>('live')
const STATES: { id: LiveDotState; note: string }[] = [
  { id: 'live', note: 'spring + pulse — updates flow' },
  { id: 'connecting', note: 'muted, static — dialing' },
  { id: 'reconnecting', note: 'muted — "Live updates paused, retrying"' },
  { id: 'polling', note: 'muted — the polling fallback, same sentence' },
  { id: 'idle', note: 'nothing rendered — no connection owned' },
]
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-live-dot"
  >
    <h2>TorLiveDot</h2>
    <p class="sec-note">
      The one dot that says whether live updates flow. A surface that shows liveness shows exactly this
      (never its own dot, never a shell-wide dot). Under reduced motion the pulse is off and the state word
      rides next to the solid dot.
    </p>

    <h3>Every state</h3>
    <div class="pane">
      <div
        v-for="s in STATES"
        :key="s.id"
        class="state-row"
      >
        <span
          class="state-slot"
          :data-testid="`sg-dot-${s.id}`"
        ><TorLiveDot :state="s.id" /></span>
        <code class="state-name">{{ s.id }}</code>
        <span class="hint">{{ s.note }}</span>
      </div>
    </div>

    <h3>Interactive (as a host binds it)</h3>
    <div class="pane">
      <div class="state-pick">
        <button
          v-for="s in STATES"
          :key="s.id"
          type="button"
          class="tor-btn ghost small"
          :aria-pressed="state === s.id"
          :data-testid="`sg-dot-pick-${s.id}`"
          @click="state = s.id"
        >
          {{ s.id }}
        </button>
      </div>
      <span
        class="host-line"
        data-testid="sg-dot-live"
      >Testruns <TorLiveDot :state="state" /></span>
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
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.sec-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 75ch;
}
.pane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.state-row {
  display: grid;
  grid-template-columns: 90px 110px 1fr;
  align-items: center;
  gap: var(--tor-space-2);
}
.state-slot {
  display: inline-flex;
  justify-content: center;
}
.state-name {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.state-pick {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.host-line {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: var(--tor-text-sm);
}
</style>
