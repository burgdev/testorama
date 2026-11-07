<script setup lang="ts">
/**
 * StateStepper (openspec add-defect-view-refactoring §1.1 + §2.3,
 * slice S1): the COMPONENT HOME for the defect state presentation in
 * the detail header. S1 is the shell split, no behavior change: this
 * renders exactly the state chip the monolithic detail header carried
 * (the plain chip, closed states muted). S2 (workflows) replaces the
 * internals with the designed stepper — a row of the five state chips,
 * the current chip filled, allowed transitions as buttons so the state
 * machine's 409 is impossible to trigger from the UI.
 */
defineProps<{
  state: string
}>()

const CLOSED_STATES = ['fixed', 'verified', 'invalid']
</script>

<template>
  <span
    class="state-chip"
    :class="{ closed: CLOSED_STATES.includes(state) }"
  >{{ state }}</span>
</template>

<style scoped>
.state-chip {
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  border: 1px solid var(--color-border-default);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.state-chip.closed {
  color: var(--color-text-muted);
  border-color: var(--color-border-subtle);
}
</style>
