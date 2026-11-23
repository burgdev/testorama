<script lang="ts">
/**
 * THE connection states the ONE dot speaks (S-L, §8.5) — the same
 * union `stores/live.ts`'s ConnState carries, restated here so the
 * primitive stays store-free (L5: hosts pass `:state="live.conn"`).
 */
export type LiveDotState = 'idle' | 'connecting' | 'live' | 'reconnecting' | 'polling'
</script>

<script setup lang="ts">
/**
 * THE live dot (add-design-system S-L, DESIGN.md §8.5): the ONE dot
 * that says whether live updates flow. The surfaces that show
 * liveness adopt it (the runs list header, the report toolbar); there
 * is NO separate shell dot — App.vue never renders one, and a surface
 * that shows liveness shows exactly this.
 *
 * THE STATES (the accent-energy ruling: spring is "alive"):
 *  - `live` — the spring dot PULSING (the shared `.tor-live-dot`
 *    ambient carrier in base.css; ring 1→2.2 over the ambient cycle);
 *  - `connecting` — a muted dot, static (no promise yet);
 *  - `reconnecting` / `polling` — a muted dot plus "Live updates
 *    paused, retrying" (the §8.5 copy; RefreshStaleNote's
 *    `reconnecting` variant is the sentence, the dot is the mark);
 *  - `idle` — nothing rendered (no connection is owned).
 *
 * REDUCED MOTION (§5.2/§6.4): the carrier's animation is off in the
 * ONE reduce block in base.css — the dot is solid, and the state WORD
 * appears next to it ("live", "paused") because the loop no longer
 * carries the meaning.
 *
 * The dot is SILENT: state changes are not announced (connection
 * flapping would be chatter — the paired note carries the sentence
 * when a surface wants it). It names itself: role="img" + the state
 * label, plus a title for pointer users.
 */
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** the connection state (stores/live.ts ConnState shape) */
    state: LiveDotState
    /** label override (default: the state's fixed copy) */
    label?: string
    /** testid override (default `tor-live-dot`) */
    testid?: string
  }>(),
  { label: undefined, testid: undefined },
)

interface DotFace {
  cls: string
  label: string
  word: string
}

/** what each state looks like: the carrier class (pulse) only when
 *  live; the muted classes are this component's own quiet marks */
const face = computed<DotFace>(() => {
  switch (props.state) {
    case 'live':
      return { cls: 'tor-live-dot', label: 'Live', word: 'live' }
    case 'connecting':
      return { cls: 'is-muted', label: 'Connecting live updates', word: 'connecting' }
    case 'reconnecting':
    case 'polling':
      return { cls: 'is-muted', label: 'Live updates paused, retrying', word: 'paused' }
    default:
      return { cls: '', label: '', word: '' }
  }
})
const ariaLabel = computed(() => props.label ?? face.value.label)
</script>

<template>
  <span
    v-if="props.state !== 'idle'"
    class="tor-livedot"
    :data-testid="props.testid ?? 'tor-live-dot'"
    :data-state="props.state"
    role="img"
    :aria-label="ariaLabel"
    :title="ariaLabel"
  >
    <span
      class="tor-livedot-dot"
      :class="face.cls"
      aria-hidden="true"
    />
    <!-- the reduced-motion word (§5.2): hidden while the pulse speaks,
         shown when the loop is off -->
    <span
      class="tor-livedot-word"
      aria-hidden="true"
    >{{ face.word }}</span>
  </span>
</template>

<style scoped>
.tor-livedot {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
/* the dot itself: 8px, size/shape only — the COLOR comes from the
 *  state: live wears the shared `.tor-live-dot` carrier (spring +
 *  pulse — its background must never be overridden from here: a
 *  scoped rule would out-specify the global carrier class and grey
 *  out the live dot, the bug the visual evidence round caught),
 *  the paused states go muted. No private keyframes (L12) */
.tor-livedot-dot {
  width: 8px;
  height: 8px;
  flex: none;
  border-radius: 50%;
}
.tor-livedot-dot.is-muted {
  background: var(--color-icon-muted);
}
/* the word rides along for reduced-motion users only */
.tor-livedot-word {
  display: none;
}
@media (prefers-reduced-motion: reduce) {
  .tor-livedot-word {
    display: inline;
  }
}
</style>
