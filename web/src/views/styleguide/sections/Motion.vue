<script setup lang="ts">
/**
 * The motion patterns section (§6.2's living demos — also the 60fps
 * probe's surface, §6.5): the FLIP reorder (`<TransitionGroup
 * name="tor-move">`, transform only), the expand/collapse (the height
 * SNAPS, the revealed content fades + rises 4px), and the reveal tier
 * (the popover open — the entity-card motion).
 */
import { ref } from 'vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import FixtureCard from '../FixtureCard.vue'

const names = ['login suite', 'api smoke', "flaky e2e's", 'perf bench', 'unit sweep', 'contract tests']
const order = ref(names.map((_, i) => i))
const desc = ref(false)

function flip(): void {
  desc.value = !desc.value
  order.value = [...order.value].sort((a, b) => (desc.value ? b - a : a - b))
}

const expanded = ref<Record<number, boolean>>({ 1: true })
function toggle(i: number): void {
  expanded.value = { ...expanded.value, [i]: !expanded.value[i] }
}

const popOpen = ref(false)
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-motion"
  >
    <h2>Motion patterns</h2>
    <p class="sec-note">
      Transform and opacity only, tokens everywhere, reduced motion re-steps the whole ladder from one block. Nothing animates layout.
    </p>

    <h3>FLIP reorder (tor-move, 320ms move curve)</h3>
    <div class="pane">
      <button
        class="tor-btn ghost small"
        type="button"
        data-testid="sg-flip-sort"
        @click="flip()"
      >
        Sort {{ desc ? 'ascending' : 'descending' }}
      </button>
      <TransitionGroup
        name="tor-move"
        tag="ul"
        class="flip-list"
      >
        <li
          v-for="i in order"
          :key="i"
          class="flip-row"
        >
          <span class="tor-nums">{{ i + 1 }}</span>
          <span>{{ names[i] }}</span>
          <span class="tor-meta-sep-inline">·</span>
          <span class="tor-nums">{{ (i + 1) * 7 }} tests</span>
        </li>
      </TransitionGroup>
    </div>

    <h3>Expand/collapse (the height snaps; content fades + rises)</h3>
    <div class="pane">
      <ul class="flip-list">
        <li
          v-for="i in [0, 1, 2]"
          :key="i"
          class="exp-row"
        >
          <button
            class="exp-btn tor-row-on"
            :class="{ 'is-on': expanded[i] }"
            type="button"
            :data-testid="`sg-expand-${i}`"
            @click="toggle(i)"
          >
            <span>{{ names[i] }}</span>
            <span class="exp-count tor-nums">{{ (i + 1) * 3 }}</span>
          </button>
          <div
            v-if="expanded[i]"
            class="exp-body"
          >
            <p>Steps, error fold and the run context appear here. The container's height changes instantly; only the content animates.</p>
          </div>
        </li>
      </ul>
    </div>

    <h3>Reveal (the popover open: 200ms opacity + scale 0.98 + 4px rise)</h3>
    <div class="pane">
      <TorPopover
        v-model:open="popOpen"
        label="Fixture defect card"
        :width="340"
      >
        <template #trigger="{ props }">
          <button
            v-bind="props"
            class="tor-btn ghost small"
            type="button"
            data-testid="sg-motion-card"
          >
            Open the fixture card
          </button>
        </template>
        <FixtureCard kind="defect" />
      </TorPopover>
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
.flip-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  position: relative;
}
.flip-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  height: var(--tor-row-height);
  padding: 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
  background: var(--color-bg-primary);
}
.tor-meta-sep-inline {
  margin: 0 6px;
  color: var(--color-text-muted);
}
.exp-row {
  border-bottom: 1px solid var(--color-border-subtle);
}
.exp-btn {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  height: var(--tor-row-height);
  padding: 0 var(--tor-space-2);
  border: 0;
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  cursor: pointer;
}
.exp-btn:hover {
  background: var(--color-control-bg-hover);
}
.exp-count {
  color: var(--color-text-muted);
}
/* the height SNAPS (no height animation — §6.2); the revealed content
 * fades + rises on the reveal preset */
.exp-body {
  animation: tor-rise-in var(--tor-motion-base) var(--tor-ease-out);
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-3);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.exp-body p {
  margin: 0;
}
</style>
