<script setup lang="ts">
/**
 * DefectLifecycleTrack (DESIGN-DETAIL-V3 §3.4): the lifecycle as a
 * small labeled track, rendered READ-ONLY. The path is shown WHERE YOU
 * CHANGE STATE (the Change-state popover hosts one) and once on the
 * Overview rail (titled Lifecycle), so the path can be learned without
 * opening a menu. It is never a ladder of buttons: StateStepper retired
 * with its five equal chips and band captions, and no track node is
 * ever an affordance.
 *
 * Anatomy: four nodes in one line (New, Open, Fixed, verifying, Closed:
 * fixed), the current node filled with the accent and captioned "You
 * are here"; the not-a-defect exit sits BELOW the line, carried by its
 * "from any state" words — never as a fifth step and never as a
 * connector under one node (the sweep's M5: a stem under New read as
 * exit-only-from-New, a false branch; the track is capped ~560px so
 * the four nodes read as one compact path, not sparse dots).
 */
import { computed } from 'vue'
import { pathFor, stateLabel } from '@/components/defects/workflow'

const props = defineProps<{
  /** the wire state (new|known|fixed|verified|invalid) */
  state: string
}>()

const nodes = computed(() => pathFor(props.state))
const current = computed(() => nodes.value.find((n) => n.current) ?? null)
/** the exit is the current position only on a hand-closed invalid */
const exitCurrent = computed(() => props.state === 'invalid')
const ariaLabel = computed(
  () =>
    `Lifecycle: ${stateLabel(props.state)}. Path: New, then Open, then Fixed, verifying, then Closed: fixed. ` +
    'Closed: not a defect is reachable from any state.',
)
</script>

<template>
  <div
    class="ltrack"
    role="img"
    :aria-label="ariaLabel"
    data-testid="lifecycle-track"
  >
    <div class="ltrack-row">
      <template
        v-for="(n, i) in nodes"
        :key="n.state"
      >
        <span
          v-if="i"
          class="ltrack-line"
          :class="{ done: i <= nodes.findIndex((x) => x.state === state) }"
          aria-hidden="true"
        />
        <span
          class="ltrack-node"
          :class="{ current: n.current }"
          :data-node="n.state"
        >
          <span
            class="ltrack-dot"
            aria-hidden="true"
          />
          <span class="ltrack-word">{{ n.label }}</span>
        </span>
      </template>
    </div>
    <div class="ltrack-exit">
      <span
        class="ltrack-node"
        :class="{ current: exitCurrent }"
        :data-node="'invalid'"
      >
        <span
          class="ltrack-dot"
          aria-hidden="true"
        />
        <span class="ltrack-word">{{ stateLabel('invalid') }}</span>
        <span class="ltrack-note">from any state</span>
      </span>
    </div>
    <p
      v-if="current"
      class="ltrack-here"
      data-testid="lifecycle-you-are-here"
    >
      You are here: <span class="ltrack-here-word">{{ current.label }}</span>
    </p>
  </div>
</template>

<style scoped>
.ltrack {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
  /* M5: the path reads as one compact learnable track — capped, never
   * stretched across a wide tab as sparse dots */
  max-width: 560px;
}
.ltrack-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.ltrack-node {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: none;
  max-width: 132px;
}
.ltrack-dot {
  box-sizing: border-box;
  flex: none;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid var(--color-border-strong);
  background: var(--color-bg-primary);
}
.ltrack-word {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ltrack-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
/* the connector between sequential nodes; "done" = travel up to the
 * current node (quietly tinted, never a status hue) */
.ltrack-line {
  flex: 1 1 18px;
  min-width: 12px;
  height: 2px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-border-default);
}
.ltrack-line.done {
  background: var(--color-border-strong);
}
/* the current node: filled with the accent ("you are here", never a
 * status hue), label promoted to 600 */
.ltrack-node.current .ltrack-dot {
  border-color: var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  box-shadow: 0 0 0 2px var(--color-accent-bg-subtle);
}
.ltrack-node.current .ltrack-word {
  color: var(--color-text-primary);
  font-weight: 600;
}
/* the exit branch: below the line, NEVER a fifth step in the sequence.
 * Its label never truncates (M5: the ellipsis cut the exit word next
 * to the words that explain it) — no max-width, no ellipsis, nowrap */
.ltrack-exit {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding-left: 26px;
}
.ltrack-exit .ltrack-node {
  max-width: none;
}
.ltrack-exit .ltrack-word {
  white-space: nowrap;
  overflow: visible;
  text-overflow: clip;
}
.ltrack-here {
  margin: 2px 0 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.ltrack-here-word {
  color: var(--color-text-primary);
  font-weight: 600;
}
</style>
