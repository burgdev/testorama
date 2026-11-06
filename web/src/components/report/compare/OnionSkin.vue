<script setup lang="ts">
/**
 * OnionSkin (openspec add-report-v3, C1): the ONE custom image-compare
 * mode Allure's ImageDiff lacks — both screenshots stacked and
 * cross-faded by a blend slider (the visual-testing "onion skin":
 * 0 = base fully opaque, 100 = current fully opaque). This is the
 * custom component the change's design explicitly budgets ("custom
 * only for what Allure lacks", specs/compare "custom OnionSkin").
 *
 * Everything else about image compare stays upstream (ImageDiff's
 * side-by-side/overlay-with-curtain/diff); this component only adds
 * the overlap mode. Native range input = keyboard-complete by
 * construction (arrows walk the blend, Home/End snap).
 */
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** object URLs of the two sides (caller owns revocation) */
    baseUrl: string
    currentUrl: string
    /** blend position 0-100 (50 = even mix) */
    blend?: number
    testid?: string
  }>(),
  { blend: 50, testid: 'onion-skin' },
)

const emit = defineEmits<{ (e: 'update:blend', v: number): void }>()

const blend = computed(() => props.blend)
const currentOpacity = computed(() => blend.value / 100)
const baseOpacity = computed(() => 1 - blend.value / 100)

function onInput(ev: Event) {
  emit('update:blend', Number((ev.target as HTMLInputElement).value))
}
</script>

<template>
  <div
    class="onion"
    :data-testid="testid"
  >
    <div class="onion-stage">
      <img
        class="onion-img base"
        :src="baseUrl"
        :style="{ opacity: baseOpacity }"
        alt="Base screenshot"
        draggable="false"
      >
      <img
        class="onion-img current"
        :src="currentUrl"
        :style="{ opacity: currentOpacity }"
        alt="Current screenshot"
        draggable="false"
      >
    </div>
    <div class="onion-ctl">
      <span class="onion-label">Base</span>
      <input
        class="onion-range"
        type="range"
        min="0"
        max="100"
        step="1"
        :value="blend"
        aria-label="Blend between the base and current screenshots"
        :data-testid="`${testid}-blend`"
        @input="onInput"
      >
      <span class="onion-label">Current</span>
      <span
        class="onion-value tor-nums"
        aria-hidden="true"
      >{{ blend }}%</span>
    </div>
  </div>
</template>

<style scoped>
.onion {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.onion-stage {
  position: relative;
  display: flex;
  justify-content: center;
  background: var(--tor-chip-bg);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  /* a generous aspect floor so the stack keeps room while images load */
  min-height: 120px;
}
.onion-img {
  max-width: 100%;
  max-height: 70vh;
  object-fit: contain;
}
.onion-img.base,
.onion-img.current {
  position: absolute;
  inset: 0;
  margin: auto;
}
.onion-ctl {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 0 var(--tor-space-1);
}
.onion-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.onion-range {
  flex: 1;
  min-width: 0;
  accent-color: var(--color-intent-primary-bg);
}
.onion-range:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}
.onion-value {
  flex: none;
  min-width: 3.5ch;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  text-align: right;
}
</style>
