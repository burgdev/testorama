<script setup lang="ts">
/**
 * StepTree: the single-test view's steps — a nested list of steps
 * (status dot + name + parameters) with attachment children inline
 * (viewer attachment links stream from the per-result mount). Collapsed
 * by default below the first failed step's siblings: everything up to
 * and including the first failure stays open, later branches collapse.
 */
import { computed } from 'vue'
import type { ViewerStep } from '@/api/types'
import TorIcon from './TorIcon.vue'

const props = defineProps<{
  steps: ViewerStep[]
  /** per-result viewer mount root — attachment URLs resolve under it */
  viewerBase: string
}>()

/** steps are attachment children when they carry a `link` */
function isAttachment(s: ViewerStep): boolean {
  return s.type === 'attachment' && !!s.link
}

function isFailed(s: ViewerStep): boolean {
  return s.status === 'failed' || s.status === 'broken'
}

/** open by default up to and including the first failed step — the cause
 *  is visible without a wall of expanded noise after it */
const withOpen = computed(() => {
  let seenFailure = false
  return props.steps.map((s) => {
    const open = !seenFailure
    if (isFailed(s)) seenFailure = true
    return { step: s, open }
  })
})
</script>

<template>
  <ul class="tree">
    <li
      v-for="node in withOpen"
      :key="node.step.stepId || node.step.name"
    >
      <!-- attachment child: inline link chip -->
      <a
        v-if="isAttachment(node.step)"
        class="att"
        :href="`${viewerBase}/data/attachments/${node.step.link!.id}`"
        target="_blank"
        rel="noopener"
      >
        <TorIcon
          :name="node.step.link!.contentType?.startsWith('image/') ? 'image' : 'file'"
          :size="12"
        />
        {{ node.step.link!.name || node.step.link!.originalFileName || 'attachment' }}
      </a>

      <!-- step: status dot + name (+ params) -->
      <template v-else>
        <details
          class="step"
          :open="node.open"
        >
          <summary class="step-head">
            <span
              class="tor-status-dot"
              :class="node.step.status || 'unknown'"
              aria-hidden="true"
            />
            <span class="step-name">{{ node.step.name }}</span>
            <span
              v-if="node.step.status"
              class="step-status"
              :class="node.step.status"
            >{{ node.step.status }}</span>
            <span
              v-for="p in node.step.parameters ?? []"
              :key="p.name"
              class="step-param tor-mono"
            >{{ p.name }}={{ String(p.value ?? '') }}</span>
          </summary>
          <StepTree
            v-if="node.step.steps?.length"
            :steps="node.step.steps"
            :viewer-base="viewerBase"
          />
        </details>
      </template>
    </li>
  </ul>
</template>

<style scoped>
.tree {
  list-style: none;
  margin: 0;
  padding: 0 0 0 var(--tor-space-2);
  border-left: 1px solid var(--color-border-subtle);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.step {
  min-width: 0;
}
.step-head {
  display: flex;
  align-items: baseline;
  gap: 7px;
  padding: 2px 4px;
  border-radius: var(--tor-control-radius);
  cursor: pointer;
  list-style: none;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  flex-wrap: wrap;
}
.step-head::-webkit-details-marker {
  display: none;
}
.step-head:hover {
  background: var(--color-row-bg-hover);
}
.step-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.step-name {
  overflow-wrap: anywhere;
}
.step-status {
  font-size: 11px;
  color: var(--color-text-muted);
}
.step-status.failed,
.step-status.broken {
  color: var(--color-status-failed-text);
}
.step-status.passed {
  color: var(--color-status-passed-text);
}
.step-param {
  font-size: 11px;
  color: var(--color-text-muted);
  overflow-wrap: anywhere;
}
.step .tree {
  margin-top: 2px;
}
.att {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin: 1px 0 1px 15px;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-control-radius);
  background: var(--tor-chip-bg);
  color: var(--color-link-text);
  font-size: var(--tor-text-xs);
  text-decoration: none;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.att:hover {
  background: var(--color-control-bg-hover);
}
</style>
