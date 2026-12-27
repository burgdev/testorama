<script setup lang="ts">
/** a late part whose code could not be fetched (openspec
 *  improve-web-performance, ruling R6): the section's own error with Retry,
 *  in the box the part would have filled */
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

defineProps<{ message: string; pane?: boolean }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div
    v-if="pane"
    class="late-failed-pane"
  >
    <TorErrorState
      :message="message"
      @retry="emit('retry')"
    />
  </div>
  <div
    v-else
    class="late-failed"
  >
    <!-- the outer box takes the host's class and size (and its `display`),
         the inner one places the message in it -->
    <div class="late-failed-body">
      <p
        class="late-failed-text"
        role="alert"
      >
        {{ message }}
      </p>
      <button
        type="button"
        class="late-retry tor-hit tor-ring-inset"
        @click="emit('retry')"
      >
        <TorIcon
          name="refresh"
          :size="14"
        />
        Retry
      </button>
    </div>
  </div>
</template>

<style scoped>
.late-failed-pane {
  min-width: 0;
}
.late-failed {
  min-width: 0;
}
.late-failed-body {
  display: flex;
  height: 100%;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.late-failed-text {
  margin: 0;
  /* the section's own error colour, as a failed read wears it
   * (att-text-err): a failure never reads as a hint */
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
}
.late-retry {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 11px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.late-retry:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
</style>
