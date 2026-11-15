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
        :name="t.kind === 'error' ? 'alert' : t.kind === 'success' ? 'check' : 'help'"
        :size="14"
      />
      <span class="toast-text">{{ t.text }}</span>
      <button
        v-if="t.action"
        class="toast-action"
        type="button"
        :data-testid="`toast-action-${t.action.label.toLowerCase()}`"
        @click="store.runAction(t.id)"
      >
        {{ t.action.label }}
      </button>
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
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-md);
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
  border-color: var(--color-intent-danger-border);
}
.toast.error > :first-child {
  color: var(--color-intent-danger-text);
}
.toast.success > :first-child {
  color: var(--color-intent-success-text);
}
.toast-text {
  flex: 1;
  overflow-wrap: anywhere;
}
.toast-action {
  flex: none;
  align-self: center;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  cursor: pointer;
}
.toast-action:hover,
.toast-action:focus-visible {
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
}
.toast-action:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.toast-close {
  border: 0;
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
  padding: 2px;
  border-radius: var(--tor-radius-control);
}
.toast-close:hover {
  color: var(--color-text-primary);
}
</style>
