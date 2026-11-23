<script setup lang="ts">
/** Error state: what happened + what to do next, retry affordance. */
import TorIcon from '@/components/ui/TorIcon.vue'

defineProps<{ message: string; guidance?: string }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div
    class="state"
    role="alert"
  >
    <div
      class="state-icon"
      aria-hidden="true"
    >
      <TorIcon
        name="alert"
        :size="20"
      />
    </div>
    <p class="state-title">
      {{ message }}
    </p>
    <p
      v-if="guidance"
      class="state-hint"
    >
      {{ guidance }}
    </p>
    <button
      class="retry"
      type="button"
      @click="emit('retry')"
    >
      <TorIcon
        name="refresh"
        :size="13"
      /> Retry
    </button>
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
}
.state-icon {
  color: var(--color-intent-danger-text);
}
.state-title {
  margin: 0;
  font-size: var(--tor-text-base);
  color: var(--color-text-primary);
  max-width: 56ch;
  overflow-wrap: anywhere;
}
.state-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 52ch;
}
.retry {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: var(--tor-space-2);
  padding: 5px 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  cursor: pointer;
}
.retry:hover {
  background: var(--color-control-bg-hover);
}
</style>
