<script setup lang="ts">
/**
 * AppearanceSection (add-settings-redesign §3.1/§3.2): theme, density,
 * reduced motion — the instant-apply rows. Every value is a registered
 * account pref through the ONE store (theme additionally mirrors into
 * the design system's own key on apply — see the registry's note).
 * Density wires --tor-row-height (34/28) on the root; motion 'reduced'
 * forces the reduced-motion tokens.
 */
import { computed, watchEffect } from 'vue'
import { usePref } from '@/stores/prefs'
import SettingRow from './SettingRow.vue'

const theme = usePref('theme')
const density = usePref('density')
const motion = usePref('motion')

/** density → the row-height token (R2 wires the full token pass; the
 *  root var lands the 34/28 switch the token system reads) */
watchEffect(() => {
  document.documentElement.style.setProperty('--tor-row-height', density.value.value === 'compact' ? '28px' : '34px')
})
/** motion 'reduced' forces the reduced-motion tokens (the same
 *  attribute base.css's media query drives) */
const forcedReduced = computed(() => motion.value.value === 'reduced')
watchEffect(() => {
  document.documentElement.classList.toggle('tor-force-reduced-motion', forcedReduced.value)
})
</script>

<template>
  <section
    class="appearance"
    aria-label="Appearance"
  >
    <div class="rows">
      <SettingRow
        label="Theme"
        help="Follow the system setting, or pin light or dark."
      >
        <div
          class="segmented"
          role="radiogroup"
          aria-label="Theme"
          data-testid="pref-theme"
        >
          <button
            v-for="opt in ['system', 'light', 'dark'] as const"
            :key="opt"
            type="button"
            role="radio"
            :aria-checked="theme.value.value === opt"
            class="tor-ring-inset tor-hit"
            :class="{ on: theme.value.value === opt }"
            @click="theme.set(opt)"
          >
            {{ opt === 'system' ? 'Follow system' : opt === 'light' ? 'Light' : 'Dark' }}
          </button>
        </div>
      </SettingRow>
      <SettingRow
        label="Density"
        help="Comfortable rows, or compact for more on screen."
      >
        <div
          class="segmented"
          role="radiogroup"
          aria-label="Density"
          data-testid="pref-density"
        >
          <button
            v-for="opt in ['comfortable', 'compact'] as const"
            :key="opt"
            type="button"
            role="radio"
            :aria-checked="density.value.value === opt"
            class="tor-ring-inset tor-hit"
            :class="{ on: density.value.value === opt }"
            @click="density.set(opt)"
          >
            {{ opt === 'comfortable' ? 'Comfortable' : 'Compact' }}
          </button>
        </div>
      </SettingRow>
      <SettingRow
        label="Motion"
        help="Reduce animations and transitions."
      >
        <div
          class="segmented"
          role="radiogroup"
          aria-label="Motion"
          data-testid="pref-motion"
        >
          <button
            v-for="opt in ['system', 'reduced'] as const"
            :key="opt"
            type="button"
            role="radio"
            :aria-checked="motion.value.value === opt"
            class="tor-ring-inset tor-hit"
            :class="{ on: motion.value.value === opt }"
            @click="motion.set(opt)"
          >
            {{ opt === 'system' ? 'Follow system' : 'Reduced' }}
          </button>
        </div>
      </SettingRow>
    </div>
  </section>
</template>

<style scoped>
.appearance {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.section-desc {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 65ch;
}
.segmented {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.segmented button {
  appearance: none;
  border: none;
  background: transparent;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  padding: 0 var(--tor-space-4);
  height: var(--tor-control-h);
  cursor: pointer;
}
.segmented button + button {
  border-left: 1px solid var(--color-border-default);
}
.segmented button.on {
  background: var(--color-nav-item-bg-active, var(--color-control-bg-hover));
  color: var(--color-text-primary);
  font-weight: 600;
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the segmented switches: the clip box cut the bands, so it lets them
   * through and the end segments carry the corners it rounded */
  .segmented {
    overflow: visible;
  }
  .segmented button:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .segmented button:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
  /* the label keeps one line: a wrapped "Follow system" painted over the
   * border once the clip box let go (the UI review of lot 3, F-1) */
  .segmented button {
    white-space: nowrap;
  }
}
/* the switch needs about 250 px on one line: the row's phone form (its
 * label over its control) one tier up, where the control column is 204 */
@media (pointer: coarse) and (max-width: 1023px) {
  .rows :deep(.setting-row) {
    grid-template-columns: 1fr;
    gap: var(--tor-space-3);
  }
}
</style>
