<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { useToastStore } from '@/stores/toast'
import TorIcon from './TorIcon.vue'

const store = useToastStore()
const { toasts } = storeToRefs(store)
</script>

<template>
  <div
    class="toast-region"
    role="status"
    aria-live="polite"
  >
    <div
      v-for="t in toasts"
      :key="t.id"
      class="toast"
      :class="t.kind"
      data-testid="toast"
    >
      <TorIcon
        :name="t.kind === 'error' ? 'alert' : t.kind === 'success' ? 'star' : 'help'"
        :size="14"
      />
      <span class="toast-text">{{ t.text }}</span>
      <button
        class="toast-close"
        type="button"
        aria-label="Dismiss"
        @click="store.dismiss(t.id)"
      >
        <TorIcon
          name="x"
          :size="12"
        />
      </button>
    </div>
  </div>
</template>

<style scoped>
.toast-region {
  position: fixed;
  bottom: var(--tor-space-6);
  right: var(--tor-space-6);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  z-index: 60;
  max-width: min(420px, calc(100vw - 48px));
}
.toast {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  padding: 10px 12px;
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-default);
  box-shadow:
    0 4px 16px rgb(0 0 0 / 12%),
    0 1px 3px rgb(0 0 0 / 8%);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  animation: toast-in var(--tor-motion-base) var(--tor-ease-out);
}
@keyframes toast-in {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
}
.toast.error {
  border-color: var(--color-status-failed-border);
}
.toast.error > :first-child {
  color: var(--color-status-failed-text);
}
.toast.success > :first-child {
  color: var(--color-status-passed-text);
}
.toast-text {
  flex: 1;
  overflow-wrap: anywhere;
}
.toast-close {
  border: 0;
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
  padding: 2px;
  border-radius: 3px;
}
.toast-close:hover {
  color: var(--color-text-primary);
}
</style>
