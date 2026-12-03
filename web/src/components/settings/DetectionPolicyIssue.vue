<script setup lang="ts">
/**
 * One guard issue of the detection policy, rendered where it belongs
 * (add-ui-page-anatomy task 4.F, the UI review of round 1, item 2;
 * design 10: a value failing the client's check shows its error AT THE
 * FIELD). The guard names the field each issue is about: an issue about
 * a row (Active types, Matching type, Fallback, Suggestions) renders
 * inside that row's InheritableSetting body, directly under its control,
 * and the control is marked aria-invalid while it has one. The issues
 * about the whole policy (`field === 'body'`: the unresolved candidates,
 * the byte cap) stay in the form's foot list. The Retry rides the issue
 * that carries it (the failed candidates read); nothing else does.
 *
 * One markup for both places (the rows and the foot): the text span the
 * specs read by testid, and the Retry button when the issue has one.
 */
import { COPY, type GuardIssue } from './detectionPolicy'

defineProps<{ issue: GuardIssue }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <p
    class="dp-issue"
    :data-field="issue.field"
  >
    <span
      class="dp-issue-text"
      data-testid="detection-policy-issue"
    >{{ issue.message }}</span>
    <button
      v-if="issue.retry"
      type="button"
      class="tor-btn small ghost tor-ring-inset tor-hit dp-issue-retry"
      data-testid="detection-policy-issues-retry"
      @click="emit('retry')"
    >
      {{ COPY.retry }}
    </button>
  </p>
</template>

<style scoped>
/* the form's issue recipe: xs, the danger ink, one line beside its Retry
   at desktop (the text wraps below only when the line is too narrow) */
.dp-issue {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-3);
  margin: var(--tor-space-1) 0 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-intent-danger-text);
  max-width: 72ch;
}
.dp-issue-text {
  flex: 1 1 16ch;
  min-width: 0;
}
</style>
