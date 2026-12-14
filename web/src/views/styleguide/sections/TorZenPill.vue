<script lang="ts">
/** MODULE scope: the mount counter the no-remount proof reads — a
 *  REMOUNT would re-run onMounted and bump the value; staying put
 *  keeps it. Per-section module state, exactly like the popover
 *  outside-click registry's module block. */
let mountTotal = 0
</script>

<script setup lang="ts">
/**
 * The TorZenPill section: zen on the harness surface — the pill (the
 * idle fade), the `f` key, Esc, and Back. `/_styleguide` is born
 * zen-capable (§7.4's table, ZEN_ROUTES): it is the one zen surface
 * inside S-N's zone, so the ds-nav-zen/flags journeys run here.
 *
 * THE MOUNT COUNTER (§7.6's no-remount proof): this section's root
 * carries `data-tor-mount="<n>"` from a module counter incremented in
 * onMounted (plus `data-tor-mount-total`, the module total). The
 * journeys toggle zen every way (the pill, `f`, Esc, Back, a pushed
 * ?zen=1) and assert the values never change — a remount would build
 * a fresh node without them. The DESIGN's "test builds" gate does not
 * exist as a build flag (vite.config is outside this slice's zone);
 * the attributes are inert in every build and always emitted — the
 * deviation is recorded in the lane report.
 */
import { onMounted, ref } from 'vue'
import TorZenPill from '@/components/ui/TorZenPill.vue'
import { useZen } from '@/composables/useZen'

const zen = useZen()

const mountN = ref<string | null>(null)
const mountTotalAttr = ref<string | null>(null)
onMounted(() => {
  mountTotal += 1
  mountN.value = String(mountTotal)
  mountTotalAttr.value = String(mountTotal)
})
</script>

<template>
  <section
    class="sec"
    :data-tor-mount="mountN"
    :data-tor-mount-total="mountTotalAttr"
    data-testid="sg-section-tor-zen-pill"
  >
    <h2>TorZenPill</h2>
    <p class="sec-note">
      Zen's one explicit exit: top right (bottom right above the safe area on compact), idle-faded to 40%
      after 2s, always in the tab order. Enter through the toolbar button, the f key, or a pushed ?zen=1;
      exit through the pill, f, Esc (no layer above), or Back. The shell hides its chrome — the surface
      never remounts.
    </p>

    <h3>Enter and exit</h3>
    <div class="pane">
      <button
        type="button"
        class="tor-btn ghost small"
        :aria-pressed="zen.active.value"
        data-testid="sg-zen-toggle"
        @click="zen.toggle()"
      >
        {{ zen.active.value ? 'Exit zen' : 'Enter zen' }}
      </button>
      <span
        class="hint"
        data-testid="sg-zen-state"
      >zen: {{ zen.active.value ? 'active' : 'off' }}</span>
    </div>

    <h3>The pill (while zen is active)</h3>
    <div class="pane">
      <span class="hint">
        the live pill renders in the shell (top right) whenever zen is on — this copy is the section's
        preview, wired to the same exit
      </span>
      <TorZenPill
        testid="sg-zen-pill-preview"
        @exit="zen.exit()"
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
  flex-wrap: wrap;
}
/* the pill is fixed-positioned; inside the section it would escape the
 * pane — pin it in flow for the preview copy */
.pane :deep(.tor-zen-pill) {
  position: static;
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
