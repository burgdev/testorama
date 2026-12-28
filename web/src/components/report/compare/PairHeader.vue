<script setup lang="ts">
/**
 * PairHeader (openspec add-compare-refinements, the Opus review S2+S3):
 * the ONE compact pair header shared by BOTH compare presentations
 * (Diff mode's section stack and Side by side's two detail columns) —
 * three lines and nothing else:
 *
 *   1. base status → current status · transition · durations (the
 *      delta rides the durations; 0ms and tiny deltas (under 50ms or
 *      under 10% of the base) hide — sameness is not a signal), with
 *      the pair pager on the right
 *   2. the case name
 *   3. the full id, only when it differs from the name
 *
 * The Base/Current side labels live in titles/aria only (the arrow
 * gives the direction); ←/→ step the pair list from anywhere inside
 * the header (the report reader's law).
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { StatusLabel } from '@allurereport/web-components/core'
import {
  TRANSITIONS,
  durationDeltaText,
  pairName,
  pairSubtitle,
  signedDuration,
  type ComparePairW,
} from './comparePage'
import type { ResultItem } from '@/api/types'

const props = defineProps<{
  pair: ComparePairW
  names: Map<string, ResultItem>
  neighbors?: { prev?: ComparePairW; next?: ComparePairW; index: number; total: number }
}>()

const emit = defineEmits<{
  step: [dir: -1 | 1]
}>()

const title = computed(() => pairName(props.pair, props.names))
/** the full id renders only when it adds information (S2: three lines
 *  max) */
const subtitle = computed(() => {
  const sub = pairSubtitle(props.pair, props.names)
  return sub && sub !== title.value ? sub : ''
})

/** the status chips read the lowercase palette word (L36,
 *  add-ui-page-anatomy task 4.D: the capitalizing retired here, the
 *  file's one swap; Allure's StatusLabel renders its children
 *  verbatim, so the word is the status itself) */

/** the durations line: shown only when the DELTA is worth a look (the
 *  tiny-delta law); the title carries the raw numbers always */
const delta = computed(() => durationDeltaText(props.pair.base?.duration, props.pair.current?.duration))
const durationsTitle = computed(() => {
  const b = props.pair.base ? `base ${Math.round(props.pair.base.duration)}ms` : 'not in the base run'
  const c = props.pair.current ? `current ${Math.round(props.pair.current.duration)}ms` : 'not in the current run'
  return `${b} → ${c}`
})

function onKeydown(e: KeyboardEvent) {
  if (!props.neighbors) return
  if (e.key === 'ArrowLeft') {
    e.preventDefault()
    emit('step', -1)
  } else if (e.key === 'ArrowRight') {
    e.preventDefault()
    emit('step', 1)
  }
}
</script>

<template>
  <header
    class="ph"
    data-testid="pair-header"
    @keydown="onKeydown"
  >
    <div class="ph-lin1">
      <span class="ph-statuses">
        <span
          class="ph-side"
          :title="pair.base ? `Base: ${pair.base.status}` : 'not in the base run'"
        >
          <PreactIsland
            v-if="pair.base"
            class="ph-status"
            :comp="StatusLabel"
            :island-props="{ status: pair.base.status, children: pair.base.status }"
          />
          <span
            v-else
            class="ph-absent"
          >not in the base run</span>
        </span>
        <span
          class="ph-arrow"
          aria-hidden="true"
        >→</span>
        <span
          class="ph-side"
          :title="pair.current ? `Current: ${pair.current.status}` : 'not in the current run'"
        >
          <PreactIsland
            v-if="pair.current"
            class="ph-status"
            :comp="StatusLabel"
            :island-props="{ status: pair.current.status, children: pair.current.status }"
          />
          <span
            v-else
            class="ph-absent"
          >not in the current run</span>
        </span>
      </span>
      <span
        class="ph-class"
        :title="`transition: ${TRANSITIONS[pair.transition].label}`"
      >{{ TRANSITIONS[pair.transition].label }}</span>
      <span
        v-if="delta"
        class="ph-dur tor-nums"
        :title="durationsTitle"
      >{{ signedDuration(pair.base!.duration).replace('+', '') }} → {{ signedDuration(pair.current!.duration).replace('+', '') }} ({{ delta }})</span>

      <span class="ph-spacer" />
      <span
        v-if="neighbors"
        class="ph-pager tor-nums"
      >
        <button
          type="button"
          class="ph-pager-btn tor-hit"
          :disabled="!neighbors.prev"
          title="Previous pair (←)"
          aria-label="Previous pair"
          data-testid="cmp-pair-prev"
          @click="emit('step', -1)"
        >‹</button>
        <span
          class="ph-pager-pos"
          data-testid="cmp-pair-pos"
        >{{ neighbors.index }} / {{ neighbors.total }}</span>
        <button
          type="button"
          class="ph-pager-btn tor-hit"
          :disabled="!neighbors.next"
          title="Next pair (→)"
          aria-label="Next pair"
          data-testid="cmp-pair-next"
          @click="emit('step', 1)"
        >›</button>
      </span>
    </div>
    <!-- M4 (fix-compare-unified): the mode's OWN line 2 — history's
         run identity line, matrix's parameter delta chips, defect's two
         names. The names are identical on both sides in history and
         matrix, so the slot carries the mode's "what differs" instead;
         the default (no slot) keeps the case name + full id lines. -->
    <slot
      v-if="$slots.pairline"
      name="pairline"
    />
    <template v-else>
      <h2
        class="ph-title"
        :title="title"
      >
        {{ title }}
      </h2>
      <p
        v-if="subtitle"
        class="ph-sub tor-mono"
        :title="subtitle"
      >
        {{ subtitle }}
      </p>
    </template>
  </header>
</template>

<style scoped>
.ph {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-2) var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.ph-lin1 {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
  flex-wrap: wrap;
}
.ph-statuses {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.ph-side {
  display: inline-flex;
  align-items: center;
  min-width: 0;
}
.ph-status {
  font-size: var(--tor-text-xs);
}
.ph-absent {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  font-style: italic;
}
.ph-arrow {
  color: var(--color-text-muted);
}
.ph-class {
  padding: 0 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  white-space: nowrap;
}
.ph-dur {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.ph-spacer {
  flex: 1;
}
.ph-pager {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
/* M12 (fix-status-contrast): the pair stepper gets a 24x24 minimum
 * HIT area (WCAG 2.5.8, the audit's compare prev/next finding) — the
 * box grows, the arrow icon never does */
.ph-pager-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  line-height: 1;
  cursor: pointer;
}
.ph-pager-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ph-pager-btn:disabled {
  opacity: 0.4;
  cursor: default;
}
.ph-pager-pos {
  min-width: 56px;
  text-align: center;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.ph-title {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.ph-sub {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* fix-touch-floors, lot 2 (R5): previous and next stand side by side,
 * each 44 wide */
@media (pointer: coarse) {
  .ph-pager-btn {
    min-width: 44px;
  }
}
</style>
