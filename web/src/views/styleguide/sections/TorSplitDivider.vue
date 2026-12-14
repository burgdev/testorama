<script setup lang="ts">
/**
 * The TorSplitDivider section: the keyboard-resizable pane separator
 * (the aria triad in the VIEW's units; the host owns the geometry —
 * the divider reports clientX, arrows, bounds and resets).
 */
import { ref } from 'vue'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'

const bodyEl = ref<HTMLElement | null>(null)
const size = ref(280)
const MIN = 180
const MAX = 420

function clamp(n: number): number {
  return Math.min(MAX, Math.max(MIN, n))
}

function onResize(clientX: number): void {
  const r = bodyEl.value?.getBoundingClientRect()
  if (!r) return
  size.value = clamp(clientX - r.left)
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-split-divider"
  >
    <h2>TorSplitDivider</h2>
    <p class="sec-note">
      The one split separator: focus it and the arrow keys resize in the view's units, Home/End snap to the rails, double-click resets. The host owns the sizes — the divider emits the intent.
    </p>

    <div
      ref="bodyEl"
      class="pane split"
    >
      <div
        class="half"
        :style="{ flexBasis: size + 'px' }"
      >
        left pane ({{ size }}px)
      </div>
      <TorSplitDivider
        label="Resize the fixture panes"
        :min="MIN"
        :max="MAX"
        :now="size"
        @resize="onResize"
        @key="(d: 1 | -1) => (size = clamp(size + d * 16))"
        @bound="(w: 'min' | 'max') => (size = w === 'min' ? MIN : MAX)"
        @reset="size = 280"
      />
      <div class="half grow">
        right pane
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
.sec-note {
  margin: 0;
  max-width: 75ch;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.pane.split {
  display: flex;
  height: 160px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.half {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  flex: none;
}
.half.grow {
  flex: 1;
}
</style>
