<script setup lang="ts">
/**
 * The TorFullscreen section: the artifact rung — URL-bound through
 * useOverlayRoute (`?fs=fixture:<key>`), growing from the opener's
 * rect. This is the harness's fixture fullscreen the ds-nav journeys
 * deep-link (?fs= → Back lands on the overview) and carry through
 * the flags journey (zen survives it).
 */
import { computed, ref } from 'vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import { useOverlayRoute } from '@/composables/useOverlayRoute'

const overlay = useOverlayRoute()
const opener = ref<HTMLElement | null>(null)
const windowOpener = ref<HTMLElement | null>(null)

const isOpen = computed(() => overlay.isOpen.value)
const title = computed(() =>
  overlay.overlay.value ? `Fixture ${overlay.overlay.value.kind}` : 'No artifact',
)
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-fullscreen"
  >
    <h2>TorFullscreen</h2>
    <p class="sec-note">
      The artifact rung: ONE artifact in the whole viewport — a traceback, an attachment, a description.
      The state is a shareable link (?fs=&lt;kind&gt;:&lt;key&gt;); Back closes it; the panel grows from
      the opener's rect (transform only, the move curve). The windowed form, which the attachment alone asks
      for, draws it in a window over the page from 1024 up.
    </p>

    <h3>The fixture artifact</h3>
    <div class="pane">
      <button
        ref="opener"
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-fs-open"
        @click="overlay.openOverlay('fixture', 'demo', opener)"
      >
        Open the fixture fullscreen
      </button>
      <button
        ref="windowOpener"
        type="button"
        class="tor-btn ghost small"
        data-testid="sg-fs-open-window"
        @click="overlay.openOverlay('fixture', 'window', windowOpener)"
      >
        Open it in a window
      </button>
      <span class="hint">fs state: {{ overlay.overlay.value ? `${overlay.overlay.value.kind}:${overlay.overlay.value.key}` : '— none' }}</span>
    </div>

    <!-- L19: the url-key marker rides the tag line -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorFullscreen url-key="fs" :windowed="overlay.overlay.value?.key === 'window'" :open="isOpen" :title="title" subtitle="the styleguide fixture" @close="overlay.closeOverlay()">
      <div class="fs-demo">
        <p class="hint">
          This artifact grew from the opener button's rect. Back or the × closes it; Esc closes it; focus
          returns to the opener.
        </p>
        <pre class="fs-artifact">Traceback (most recent call last):
  File "journey_charts.py", line 44, in render
    raise TimeoutError("the fixture trace — 40 lines in the real artifact")
TimeoutError: the fixture trace — 40 lines in the real artifact</pre>
      </div>
    </TorFullscreen>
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
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.fs-demo {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  max-width: 75ch;
}
.fs-artifact {
  margin: 0;
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-raised);
  overflow-x: auto;
  font-family: var(--font-mono, monospace);
  font-size: var(--tor-text-sm);
  line-height: 1.5;
}
</style>
