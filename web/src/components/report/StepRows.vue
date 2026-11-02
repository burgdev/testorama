<script setup lang="ts">
/**
 * StepRows (openspec add-ui-refactor, web slice 2): the composed pane's
 * test body — Vue-recursive step rows, one design-system island per atom
 * (StatusLabel for the step verdict, Tag for parameter chips). The
 * package's Tree-family components were NOT used on purpose: their props
 * are undocumented in the .d.ts shims (the continuation brief's explicit
 * gotcha — islands per atom achieve the viewer-consistent look without
 * guessing at undocumented APIs).
 *
 * Attachment children ride the same `steps` array (type:'attachment' +
 * link) — exactly the shape internal/reports convertSteps emits — and
 * render AttachmentChip (inline open via the served mount).
 *
 * Collapse heuristic (carried from the retired hand-built pane, web-brand
 * review): everything up to and including the first failed/broken step
 * starts OPEN — the cause is visible without a wall of expanded noise.
 */
import type { ViewerStep } from '@/api/types'
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { StatusLabel, Tag } from '@allurereport/web-components/core'
import AttachmentChip from './AttachmentChip.vue'

const props = defineProps<{
  steps: ViewerStep[]
  testrunId: string
  resultId: string
}>()

function isAttachment(s: ViewerStep): boolean {
  return s.type === 'attachment' && !!s.link
}

function isFailed(s: ViewerStep): boolean {
  return s.status === 'failed' || s.status === 'broken'
}

function paramText(v: unknown): string {
  return String(v ?? '')
}

/** open by default up to and including the first failed/broken step —
 * the cause is visible without a wall of expanded noise after it */
const rows = computed(() => {
  let seenFailure = false
  return props.steps.map((step) => {
    const open = !seenFailure
    if (isFailed(step)) seenFailure = true
    return { step, open }
  })
})
</script>

<template>
  <ul class="rows">
    <li
      v-for="(row, i) in rows"
      :key="row.step.stepId || `${i}-${row.step.name}`"
      class="row"
    >
      <!-- attachment child -->
      <AttachmentChip
        v-if="isAttachment(row.step)"
        :testrun-id="testrunId"
        :result-id="resultId"
        :link="row.step.link!"
      />

      <!-- step row -->
      <details
        v-else-if="row.step.steps?.length"
        class="step"
        :open="row.open || undefined"
        data-testid="step-branch"
      >
        <summary class="step-head">
          <PreactIsland
            :comp="StatusLabel"
            :island-props="{ status: row.step.status || 'unknown', children: row.step.status || 'unknown' }"
          />
          <span class="step-name">{{ row.step.name }}</span>
          <PreactIsland
            v-for="p in row.step.parameters ?? []"
            :key="p.name"
            class="step-param"
            :comp="Tag"
            :island-props="{ skin: 'secondary', children: `${p.name}: ${paramText(p.value)}` }"
          />
        </summary>
        <StepRows
          :steps="row.step.steps!"
          :testrun-id="testrunId"
          :result-id="resultId"
        />
      </details>

      <!-- leaf step (no children to collapse) -->
      <div
        v-else
        class="step-head leaf"
        data-testid="step-leaf"
      >
        <PreactIsland
          :comp="StatusLabel"
          :island-props="{ status: row.step.status || 'unknown', children: row.step.status || 'unknown' }"
        />
        <span class="step-name">{{ row.step.name }}</span>
        <PreactIsland
          v-for="p in row.step.parameters ?? []"
          :key="p.name"
          class="step-param"
          :comp="Tag"
          :island-props="{ skin: 'secondary', children: `${p.name}: ${paramText(p.value)}` }"
        />
      </div>
    </li>
  </ul>
</template>

<style scoped>
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.row {
  min-width: 0;
}
.step-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  flex-wrap: wrap;
  padding: 2px 4px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.step-head.leaf {
  cursor: default;
  padding-left: 0;
}
details.step > summary.step-head {
  padding-left: var(--tor-space-1);
}
details.step > summary.step-head:hover {
  background: var(--tor-chip-bg);
}
details.step > summary.step-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
details.step > summary.step-head::-webkit-details-marker {
  display: none;
}
details.step > summary.step-head::before {
  content: '▸';
  font-size: 10px;
  color: var(--color-text-muted);
  flex: none;
}
details.step[open] > summary.step-head::before {
  content: '▾';
}
.step-name {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
  min-width: 0;
}
.step-param {
  flex: none;
  max-width: 240px;
}
.step-param :deep(.preact-island) {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* nested rows indent one step under their parent */
details.step .rows {
  padding-left: var(--tor-space-4);
  border-left: 1px solid var(--color-border-subtle);
  margin-left: 6px;
}
</style>
