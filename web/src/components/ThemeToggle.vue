<script setup lang="ts">
import { computed } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { useTheme, type ThemeMode } from '@/composables/useTheme'

const { mode, resolved, set } = useTheme()

const NEXT: Record<ThemeMode, ThemeMode> = { system: 'light', light: 'dark', dark: 'system' }
const LABEL: Record<ThemeMode, string> = { system: 'Theme: system', light: 'Theme: light', dark: 'Theme: dark' }

const icon = computed(() => (mode.value === 'system' ? 'monitor' : mode.value === 'light' ? 'sun' : 'moon'))

function click() {
  set(NEXT[mode.value])
}
</script>

<template>
  <button
    class="theme-toggle tor-hit tor-hit-square"
    type="button"
    :title="LABEL[mode]"
    :aria-label="`${LABEL[mode]} (currently ${resolved}); click for ${LABEL[NEXT[mode]].replace('Theme: ', '')}`"
    @click="click"
  >
    <TorIcon :name="icon" />
  </button>
</template>

<style scoped>
.theme-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-icon-secondary);
  cursor: pointer;
  transition:
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.theme-toggle:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
</style>
