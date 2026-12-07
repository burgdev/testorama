<script setup lang="ts">
/**
 * The TorMetaLine section: the separator law (only between present
 * items) and the .tor-empty-note T1 class it shares panels with.
 */
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import { FIXTURE_EMPTY_NOTES, FIXTURE_META } from '../fixtures'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-meta-line"
  >
    <h2>TorMetaLine</h2>
    <p class="sec-note">
      Facts join through here, never a typed "·" — a separator only between two present items, so the dangling-dot bug is impossible.
    </p>

    <h3>Full · holes · empty</h3>
    <div class="pane">
      <TorMetaLine :items="FIXTURE_META.full" />
      <TorMetaLine :items="FIXTURE_META.holes" />
      <TorMetaLine :items="FIXTURE_META.empty" />
      <span class="done-note">the third line renders nothing at all</span>
    </div>

    <h3>Wrapped in a narrow box: the line never starts on a dot</h3>
    <div class="pane">
      <div
        class="narrow"
        data-testid="sg-meta-narrow"
      >
        <TorMetaLine :items="FIXTURE_META.long" />
      </div>
      <span class="done-note">the separator rides with the fact it follows: a wrapped line may end on a dot, never start on one</span>
    </div>

    <h3>A rich item through the item slot</h3>
    <div class="pane">
      <div
        class="narrow wide-box"
        data-testid="sg-meta-rich"
      >
        <TorMetaLine :items="['3 open', { key: 'pill' }, false, 'last seen 2m ago']">
          <template #item="{ item }">
            <span
              v-if="item.key === 'pill'"
              class="sg-pill"
            >Open</span>
          </template>
        </TorMetaLine>
      </div>
      <span class="done-note">a { key } item renders its slot between the same separators; a dropped item takes none</span>
    </div>

    <h3>.tor-empty-note (the T1 rung below a page state)</h3>
    <div class="pane">
      <p
        v-for="note in FIXTURE_EMPTY_NOTES"
        :key="note"
        class="tor-empty-note"
      >
        {{ note }}
      </p>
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
.narrow {
  width: 120px;
  border: 1px dashed var(--color-border-subtle);
  padding: var(--tor-space-1);
}
.wide-box {
  width: auto;
}
.sg-pill {
  display: inline-block;
  padding: 0 6px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-min);
}
.done-note {
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
</style>
