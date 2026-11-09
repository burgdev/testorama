<script setup lang="ts">
/**
 * StepRows (milestone 2, Awesome parity rework): the test body rendered
 * like web-awesome's TrStep/TrBodyItems — one row per step:
 *   [chevron (expandable, hover-revealed)] [TreeItemIcon] [name] [params]
 * with hairline separators between siblings, 32px min-height rows, row
 * hover, and nested content indented under its parent (Awesome's
 * `padding-left: 24px` + border-top pattern). The status ICON (the
 * package's TreeItemIcon) replaces the old StatusLabel pill — the exact
 * atom Awesome's step rows use, and the sonnet critique's #4 (the failed
 * StatusLabel rendered a flag-shaped ribbon, unlike the compact icon row
 * Awesome shows).
 *
 * Step parameters render as quiet mono rows under the step name when
 * expanded (Awesome's TrStepParameters: a one-column MetadataList), not
 * chips — quieter than the old secondary-skin Tag pills.
 *
 * Attachment children ride the same `steps` array (type:'attachment' +
 * link) and render AttachmentChip's row form (inline open via the served
 * mount).
 *
 * Expansion (stepExpansion.ts, the awesome port): the vendored report's
 * default policy `expand_failed_only` — every step on the path to a
 * failed/broken step starts OPEN; user toggles are remembered PER RESULT
 * and survive switching results and back (user order: exactly as in
 * allure awesome, read from their stepTreeExpansion.ts).
 */
import type { ViewerStep } from '@/api/types'
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { ArrowButton, TreeItemIcon, allureIcons, SvgIcon } from '@allurereport/web-components/core'
import AttachmentChip from './AttachmentChip.vue'
import TracebackView from './TracebackView.vue'
import { expansionOf } from './stepExpansion'


const props = withDefaults(
  defineProps<{
    steps: ViewerStep[]
    testrunId: string
    resultId: string
    /** the stable identity the per-result expansion state keys on —
     *  switching results and back KEEPS the user's place (awesome parity) */
    resultUid: string
    /** true at the section's top level (roots default OPEN — the oracle's
     * first-level-only render), false in nested recursion */
    root?: boolean
  }>(),
  { root: true },
)

function isAttachment(s: ViewerStep): boolean {
  return s.type === 'attachment' && !!s.link
}

function paramText(v: unknown): string {
  return String(v ?? '')
}

/** Counts all nested steps under `step` recursively (Awesome's
 * countDescendantSteps — exact source parity) */
function countDescendantSteps(step: ViewerStep): number {
  return (step.steps ?? []).reduce((count: number, child: ViewerStep) => {
    if (child.type === 'attachment') return count
    return count + 1 + countDescendantSteps(child)
  }, 0)
}

/** Counts all nested attachments recursively (Awesome's
 * countDescendantAttachments — exact source parity) */
function countDescendantAttachments(step: ViewerStep): number {
  return (step.steps ?? []).reduce((count: number, child: ViewerStep) => {
    if (child.type === 'attachment') return count + 1
    return count + countDescendantAttachments(child)
  }, 0)
}

/** step duration from start/stop when the doc carries them (the current
 * synthesis drops step timings — "unknown" is the honest answer, exactly
 * what the vendored pane shows for the same data) */
function stepDuration(step: ViewerStep): string {
  const st = (step as ViewerStep & { start?: number; stop?: number }).start
  const sp = (step as ViewerStep & { start?: number; stop?: number }).stop
  if (typeof st === 'number' && typeof sp === 'number' && sp > st) {
    const ms = sp - st
    if (ms < 1000) return `${Math.round(ms)}ms`
    return `${(ms / 1000).toFixed(ms < 10000 ? 1 : 0)}s`
  }
  return ''
}


/** per-result expansion (stepExpansion.ts): the awesome policy
 * (expand_failed_only — the full path to a failed step starts open) with
 * user toggles remembered PER RESULT, surviving result switches */
const expansion = computed(() => expansionOf(props.resultUid))

const rows = computed(() => {
  return props.steps.map((step, i) => {
    return { step, open: expansion.value.isOpen(step, i, props.root) }
  })
})

function toggleStep(step: ViewerStep, index: number) {
  expansion.value.toggle(step, index)
}
</script>

<template>
  <ul class="rows">
    <li
      v-for="(row, i) in rows"
      :key="row.step.stepId || `${i}-${row.step.name}`"
      class="row"
    >
      <!-- attachment child: a full-width row (Awesome's TrAttachment) -->
      <AttachmentChip
        v-if="isAttachment(row.step)"
        :testrun-id="testrunId"
        :result-id="resultId"
        :link="row.step.link!"
      />

      <!-- step with children -->
      <details
        v-else-if="row.step.steps?.length"
        class="step"
        :open="row.open || undefined"
        
        data-testid="step-branch"
      >
        <summary
          class="step-head"
          @click.prevent="toggleStep(row.step, i)"
        >
          <span
            class="step-caret"
            aria-hidden="true"
          >
            <PreactIsland
              :comp="ArrowButton"
              :island-props="{ isOpened: row.open, iconSize: 'xs', buttonSize: 'xs' }"
            />
          </span>
          <PreactIsland
            class="step-icon"
            :comp="TreeItemIcon"
            :island-props="{ status: row.step.status || 'unknown' }"
          />
          <!-- their TrStepHeader pattern: a sequential Code-style index
               after the status icon (user round 13: read their code) -->
          <span class="step-index tor-nums">{{ i + 1 }}</span>
          <span
            class="step-name"
            :title="row.step.name"
          >{{ row.step.name }}</span>
          <!-- TrStepInfo (Awesome source, exact): recursive step count
               with ↳ icon, attachment count with 📎 icon, duration. Pinned
               FIXED at the far right; the hover-revealed expand arrow is the
               FIRST child here and sits absolutely to the LEFT of the
               counts, so the numbers never jump when it fades in (user
               round 7: [title …] [arrow on hover] [↳ N] [📎 N] [duration]). -->
          <span class="step-info">
            
            <span
              v-if="countDescendantSteps(row.step)"
              class="step-info-item"
            >
              <PreactIsland
                class="step-info-icon"
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsCornerDownRight, size: 'xs' }"
              />
              <span class="step-info-num">{{ countDescendantSteps(row.step) }}</span>
            </span>
            <span
              v-if="countDescendantAttachments(row.step)"
              class="step-info-item"
            >
              <PreactIsland
                class="step-info-icon"
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineFilesFileAttachment2, size: 'xs' }"
              />
              <span class="step-info-num">{{ countDescendantAttachments(row.step) }}</span>
            </span>
            <span class="step-info-dur">{{ stepDuration(row.step) || 'unknown' }}</span>
          </span>
        </summary>
        <div
          v-if="row.step.parameters?.length"
          class="step-params"
        >
          <span
            v-for="p in row.step.parameters"
            :key="p.name"
            class="step-param"
          ><span class="step-param-name">{{ p.name }}</span>: {{ paramText(p.value) }}</span>
        </div>
        <!-- the step's OWN failure (slice 5): the shared TracebackView,
             inline variant: clamped, toggle + download + fullscreen in
             the strip. Dark until the synthesized doc carries step
             statusDetails (reports lane pickup). -->
        <TracebackView
          v-if="row.step.statusDetails?.message || row.step.statusDetails?.trace"
          class="step-error"
          :message="row.step.statusDetails?.message"
          :trace="row.step.statusDetails?.trace"
          variant="inline"
          :testid="`step-error-${i}`"
        />
        <div class="step-content">
          <StepRows
            :steps="row.step.steps!"
            :testrun-id="testrunId"
            :result-id="resultId"
            :result-uid="resultUid"
            :root="false"
          />
        </div>
      </details>

      <!-- leaf step (no children to collapse) -->
      <div
        v-else
        class="step-head leaf"
        data-testid="step-leaf"
      >
        <PreactIsland
          class="step-icon"
          :comp="TreeItemIcon"
          :island-props="{ status: row.step.status || 'unknown' }"
        />
        <span class="step-index tor-nums">{{ i + 1 }}</span>
        <span
          class="step-name"
          :title="row.step.name"
        >{{ row.step.name }}</span>
        <span
          v-if="row.step.parameters?.length"
          class="step-params-inline"
        >{{ row.step.parameters.map((p) => `${p.name}: ${paramText(p.value)}`).join(' · ') }}</span>
      </div>
    </li>
  </ul>
</template>

<style scoped>
/* Awesome's pattern: rows are separated by hairlines, content indents
 * under its parent — flat rules, never nested boxes */
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.row {
  min-width: 0;
}
.row + .row {
  border-top: 1px solid var(--color-border-subtle);
}
/* measured from the vendored pane (per-section sweep S7): padding
 * 4/8/4/6, gap 4, min-height 32 */
.step-head {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  min-height: 32px;
  /* round 14 (verifier B): more breathing room — theirs is airier */
  padding: 6px 8px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.step-head.leaf {
  cursor: default;
  padding-left: 26px; /* caret(14) + gap(4) + icon-offset — aligns with branches */
}
.step-head:not(.leaf):hover {
  background: var(--color-row-bg-hover);
}
details.step > summary.step-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
details.step > summary.step-head::-webkit-details-marker {
  display: none;
}
.step-caret {
  flex: none;
  display: inline-flex;
}
.step-caret :deep(.preact-island) {
  display: inline-flex;
}
/* the far-right expand arrow: hidden at rest, shown on hover/open — the
 * row's expandability announces itself (user round 7, Awesome parity) */
/* their Code-size-s index: mono, muted, tight */
.step-index {
  flex: none;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  min-width: 12px;
  text-align: center;
}
/* step meta: pinned to the far right and FIXED — margin-left:auto eats the
 * free space so the counts sit at the pane edge. position:relative so the
 * hover arrow can anchor to its left edge. */
.step-info {
  position: relative;
  margin-left: auto;
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text-secondary);
}
.step-info-item {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.step-info-icon {
  display: inline-flex;
  color: var(--color-icon-secondary, var(--color-text-muted));
}
.step-info-icon :deep(.preact-island),
.step-info-icon :deep(svg) {
  display: inline-flex;
}
.step-info-num {
  font-size: var(--tor-text-xs);
}
.step-info-dur {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  min-width: 48px;
  text-align: right;
}
/* the expand arrow: absolutely anchored just LEFT of the counts, OUT of
 * flow — it can never push the numbers sideways. Hidden at rest, fades in
 * on row hover (Awesome's step affordance, user round 7). */

.step-head:hover 

.step-icon {
  flex: none;
  display: inline-flex;
  /* measured: their status icon slot is 24x20 (padding 2px 4px inside) */
  width: 24px;
  height: 20px;
  align-items: center;
  color: var(--color-text-primary);
}
.step-icon :deep(.preact-island),
.step-icon :deep(svg) {
  display: inline-flex;
}
.step-name {
  font-size: var(--tor-text-sm);
  padding-left: 4px;
  color: var(--color-text-primary);
  /* user round 16: long names get … not two lines; full name on hover */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
  flex: 0 1 auto;
}
/* step parameters: quiet mono rows under the name (Awesome's
 * TrStepParameters), never loud chips */
.step-params {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 0 8px 8px 40px;
  min-width: 0;
}
.step-param {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.step-param-name {
  color: var(--color-text-muted);
}
.step-params-inline {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
/* nested rows indent one step under their parent with a guide LINE
 * (user round 7: Awesome's steps show lines) */
.step-content {
  padding-left: 24px;
  min-width: 0;
  position: relative;
}
.step-content:before {
  content: '';
  position: absolute;
  left: 10px;
  top: 0;
  bottom: 8px;
  width: 1px;
  background: var(--color-border-default);
}
.step-content > .rows {
  padding-top: 4px;
  padding-bottom: 8px;
}
</style>
