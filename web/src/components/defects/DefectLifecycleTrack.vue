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
 * THE LEGEND (fix-defect-icon-system §2a.4): every node renders its
 * state's own glyph from the circle grammar at 12px — past and future
 * nodes sit in --color-text-muted, the current node in its lane tone
 * beside the existing bold word. The track teaches the same marks the
 * rows and pills use (one system), the not-a-defect exit included.
 * No new motion (the current-node emphasis stays the static tone +
 * weight it always was).
 */
import { computed } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { DEFECT_STATE_GLYPH } from '@/lib/glyphs'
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

/** the current node's lane tone → the tone's text token (the muted
 *  neutral tones never reach here: a current node is one of the five
 *  path/exit states, all of which carry a lane hue) */
const TONE_TEXT: Record<string, string> = {
  failed: 'var(--color-status-failed-text)',
  unstable: 'var(--tor-status-unstable-text)',
  passed: 'var(--color-status-passed-text)',
  skipped: 'var(--color-status-skipped-text)',
}
function nodeTone(s: string): string | undefined {
  return TONE_TEXT[DEFECT_STATE_GLYPH[s as keyof typeof DEFECT_STATE_GLYPH]?.tone ?? '']
}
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
          <TorIcon
            class="ltrack-glyph"
            :class="{ current: n.current }"
            :name="DEFECT_STATE_GLYPH[n.state].icon"
            :size="12"
            :style="n.current ? { color: nodeTone(n.state) } : undefined"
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
        <TorIcon
          class="ltrack-glyph"
          :class="{ current: exitCurrent }"
          :name="DEFECT_STATE_GLYPH.invalid.icon"
          :size="12"
          :style="exitCurrent ? { color: nodeTone('invalid') } : undefined"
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
.ltrack-glyph {
  flex: none;
  color: var(--color-text-muted);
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
/* the current node: its lane tone (inline, from the tone table) + the
 * existing bold word ("you are here" — §2a.4 makes the track the
 * legend of the circle grammar; the CSS fallback is the readable
 * primary ink, never a hue) */
.ltrack-glyph.current {
  color: var(--color-text-primary);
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
/* M13 (unify-defects-runs-anatomy): below 1024 the track wraps ONE
 * state per line, glyph and word whole; the exit takes its own line
 * (the column already gives it one) and the connectors hide: a wrapped
 * connector joins nothing. From 1024 the track is the one row above */
@media (max-width: 1023px) {
  .ltrack-row {
    flex-direction: column;
    align-items: flex-start;
    gap: 3px;
  }
  .ltrack-line {
    display: none;
  }
  .ltrack-node {
    max-width: none;
  }
  .ltrack-word {
    overflow: visible;
    text-overflow: clip;
  }
  .ltrack-exit {
    padding-left: 0;
  }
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
