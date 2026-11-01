<script setup lang="ts">
/** Shared empty / error / loading states (every view has all three). */
import TorIcon from './TorIcon.vue'

defineProps<{ title: string; hint?: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <!-- Empty -->
  <div class="state">
    <div
      class="state-icon"
      aria-hidden="true"
    >
      <TorIcon
        name="dot"
        :size="20"
      />
    </div>
    <p class="state-title">
      {{ title }}
    </p>
    <p
      v-if="hint"
      class="state-hint"
    >
      {{ hint }}
    </p>
    <slot />
  </div>
</template>

<style scoped>
.state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-8) var(--tor-space-6);
  text-align: center;
  color: var(--color-text-secondary);
}
.state-icon {
  color: var(--color-icon-muted);
}
.state-title {
  margin: 0;
  font-size: var(--tor-text-base);
  color: var(--color-text-primary);
}
.state-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  max-width: 46ch;
}
</style>
