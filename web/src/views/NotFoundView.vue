<script setup lang="ts">
import { useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'

const router = useRouter()
</script>

<template>
  <EmptyState
    title="Nothing at this address"
    hint="The link may be stale; the server serves the app shell for every path and the router could not match this one."
  >
    <button
      class="home"
      type="button"
      @click="router.push('/')"
    >
      Go to Test runs
    </button>
  </EmptyState>
</template>

<style scoped>
.home {
  margin-top: var(--tor-space-2);
  padding: 6px 16px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.home:hover {
  background: var(--color-control-bg-hover);
}
</style>
