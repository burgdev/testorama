<script setup lang="ts">
/**
 * DefectComparePicker (openspec add-defect-view-refactoring, V3-D):
 * the compare TARGET PICKER behind the defect view's Compare action
 * (Shift+C). The advisor round's reuse law: no compare pane is
 * embedded here: the picker only picks a pair of the defect's runs
 * (latest two by default, the last-10 hit/miss dots as quick picks)
 * and LINKS into the composed compare surfaces:
 *
 *   Compare runs   the run-pairing page, Diff mode (unified)
 *   Side by side   the same pairing, ?mode=dual (two detail columns)
 *   vs             the defect's newest occurrence in each picked run
 *                  as one pair (CompareEntryView redirects into the
 *                  run-pairing page at the defect's case; the direct
 *                  two-doc diff is the fallback)
 *
 * The filter levels (all results / failing only / this defect's
 * results) are NOT rendered: the run-pairing page's filter is
 * component state with no URL param, so a linked level would be a dead
 * control (dropped with cause; the ledger lives in the change).
 *
 * Mounts in the defect view's strip slot region; Esc closes it (the
 * view's ladder). Fresh posture per open: each open re-mounts with the
 * latest-two default.
 */
import { computed, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import type { DefectOccurrence, DefectTimelineTick } from '@/api/types'

import { useSpaceNav } from '@/lib/spaceNav'
import TorIcon from '@/components/ui/TorIcon.vue'
import {
  applyDotPick,
  compareRuns,
  defaultPick,
  runOutcome,
  runOutcomeSentence,
  runCompareTarget,
  vsCompareTarget,
  vsSides,
} from '@/components/defects/compare/comparePicker'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  defectId: string
  /** the defect's run timeline (one tick per run, any order) */
  timeline: readonly DefectTimelineTick[]
  /** the timeline feed is in flight (the honest loading posture) */
  timelineLoading?: boolean
  /** the detail's occurrences feed (newest first; the vs sides) */
  occurrences: readonly DefectOccurrence[]
}>()

const emit = defineEmits<{ close: [] }>()

const { projectParams } = useSpaceNav()

// --- the run list + the pair --------------------------------------------------------

const runs = computed(() => compareRuns(props.timeline))
const pick = ref<{ baseId: string; currentId: string } | null>(defaultPick(runs.value))

// the timeline can arrive AFTER the picker opens (Shift+C during the
// feed's flight): seed the latest-two pair once it lands, and re-seed
// if a picked run disappears from the list (the V3-D review must -
// never the false "fewer than two runs" sentence for a defect with runs)
watch(
  runs,
  (r) => {
    if (!pick.value) {
      pick.value = defaultPick(r)
      return
    }
    if (!r.some((x) => x.testrunId === pick.value?.baseId) || !r.some((x) => x.testrunId === pick.value?.currentId)) {
      pick.value = defaultPick(r)
    }
  },
  { immediate: true },
)

const baseRun = computed(() => runs.value.find((r) => r.testrunId === pick.value?.baseId) ?? null)
const currentRun = computed(() => runs.value.find((r) => r.testrunId === pick.value?.currentId) ?? null)

/** one run's option label: title (or short id) + the outcome tail */
function runLabel(r: { testrunId: string; runTitle: string; occurrences: number; evidence: boolean }): string {
  const title = r.runTitle || shortId('run', r.testrunId) || r.testrunId
  return `${title} · ${runOutcomeSentence(r)}`
}

/** each side's options exclude the other side's pick (a pair is two
 *  different runs; the picker never offers the collapse) */
const baseOptions = computed(() =>
  runs.value
    .filter((r) => r.testrunId !== pick.value?.currentId)
    .map((r) => ({ label: runLabel(r), value: r.testrunId })),
)
const currentOptions = computed(() =>
  runs.value
    .filter((r) => r.testrunId !== pick.value?.baseId)
    .map((r) => ({ label: runLabel(r), value: r.testrunId })),
)

// --- the last-10 dots (the header dots' grammar: quick picks for current) ----------

const DOTS = 10
const dots = computed(() =>
  // oldest to newest, the header dots' reading order (time flows left
  // to right; the newest wears the active ring)
  runs.value
    .slice(0, DOTS)
    .reverse()
    .map((r) => {
      const outcome = runOutcome(r)
      return {
        run: r,
        // FX-2 (the sweep's M2): the header dots' honest grammar — hit
        // = failed tone, miss = passed tone, nopass = a NEUTRAL hollow
        // ring (never the violet unknown status hue), shape pairing
        // the tone so the dot is never color alone
        tone: outcome.kind === 'hit' ? 'failed' : outcome.kind === 'miss' ? 'passed' : 'nopass',
        hollow: outcome.kind === 'nopass',
        label: `${r.runTitle || shortId('run', r.testrunId)}: ${runOutcomeSentence(r)}`,
        active: r.testrunId === pick.value?.currentId,
      }
    }),
)

function onDot(runId: string) {
  if (!pick.value) return
  pick.value = applyDotPick(pick.value, runId)
}

// --- the three grammar links --------------------------------------------------------

const canPick = computed(() => !!pick.value && !!baseRun.value && !!currentRun.value)

const unifiedTarget = computed(() =>
  canPick.value && pick.value
    ? runCompareTarget(props.project, pick.value.baseId, pick.value.currentId, 'diff', projectParams(props.project).spaceId)
    : null,
)
const dualTarget = computed(() =>
  canPick.value && pick.value
    ? runCompareTarget(props.project, pick.value.baseId, pick.value.currentId, 'dual', projectParams(props.project).spaceId)
    : null,
)

/** the vs sides + their honest absence reason (never a dead control:
 *  a verb without a pair says WHY it cannot fire) */
const sides = computed(() =>
  pick.value ? vsSides(props.occurrences, pick.value.baseId, pick.value.currentId) : null,
)
const vsTarget = computed(() => (sides.value ? vsCompareTarget(props.project, sides.value, projectParams(props.project).spaceId) : null))
const vsDisabledReason = computed(() => {
  if (!sides.value || !vsTarget.value) {
    const neither = !sides.value?.base && !sides.value?.current
    const missing = neither
      ? 'either picked'
      : sides.value?.base
        ? 'the current'
        : 'the base'
    return `No retained occurrence of this defect in ${missing} run's loaded feed (the feed is capped at its page; compare the run pair instead).`
  }
  return ''
})
</script>

<template>
  <section
    class="cpick"
    aria-label="Compare runs"
    data-testid="defect-compare-picker"
  >
    <div class="cpick-head">
      <h3 class="cpick-title">
        Compare runs
      </h3>
      <p class="cpick-hint">
        Pick two runs this defect touched. Compare opens the whole run pairing; vs focuses this defect's case.
      </p>
      <button
        type="button"
        class="cpick-x tor-hit"
        aria-label="Close the compare picker"
        data-testid="defect-compare-picker-close"
        @click="emit('close')"
      >
        <TorIcon
          name="x"
          :size="14"
        />
      </button>
    </div>

    <!-- the honest empty case: fewer than two runs, no pair -->
    <p
      v-if="timelineLoading"
      class="cpick-empty"
      aria-busy="true"
    >
      Loading the defect's runs…
    </p>
    <p
      v-else-if="!canPick"
      class="cpick-empty"
    >
      This defect has fewer than two runs to compare yet.
    </p>

    <template v-else>
      <!-- the pair: base into current -->
      <div class="cpick-pair">
        <label class="cpick-field">
          <span>Base</span>
          <NSelect
            :value="pick?.baseId"
            :options="baseOptions"
            size="small"
            aria-label="Base run"
            data-testid="compare-base-run"
            @update:value="(v: string | null) => pick && v && (pick = { baseId: v, currentId: pick.currentId })"
          />
        </label>
        <span
          class="cpick-arrow"
          aria-hidden="true"
        ><TorIcon
          name="chevron-right"
          :size="14"
        /></span>
        <label class="cpick-field">
          <span>Current</span>
          <NSelect
            :value="pick?.currentId"
            :options="currentOptions"
            size="small"
            aria-label="Current run"
            data-testid="compare-current-run"
            @update:value="(v: string | null) => pick && v && (pick = { baseId: pick.baseId, currentId: v })"
          />
        </label>
      </div>

      <!-- the last-10 dots: quick picks for the current side -->
      <div
        class="cpick-dots"
        role="group"
        aria-label="Quick picks: the last 10 runs"
      >
        <button
          v-for="d in dots"
          :key="d.run.testrunId"
          type="button"
          class="cpick-dot tor-hit"
          :class="[`tone-${d.tone}`, { active: d.active }]"
          :aria-pressed="d.active"
          :title="d.label"
          :data-testid="`compare-dot-${d.run.testrunId}`"
          @click="onDot(d.run.testrunId)"
        >
          <span
            class="cpick-dot-core"
            :class="{ hollow: d.hollow }"
            aria-hidden="true"
          />
          <span class="tor-sr">{{ d.label }}{{ d.active ? ' (current)' : '' }}</span>
        </button>
      </div>

      <!-- the three grammar links (reuse: every landing is a link) -->
      <div class="cpick-verbs">
        <router-link
          class="btn tor-hit primary"
          :to="unifiedTarget!"
          data-testid="compare-open-unified"
          title="The run-pairing page: every changed result between the two runs"
        >Compare</router-link>
        <router-link
          class="btn tor-hit ghost"
          :to="dualTarget!"
          data-testid="compare-open-dual"
          title="The same pairing with both runs' details in two columns"
        >Side by side</router-link>
        <router-link
          v-if="vsTarget"
          class="btn tor-hit ghost"
          :to="vsTarget"
          data-testid="compare-open-vs"
          title="This defect's newest occurrence in each picked run, as one pair"
        >vs</router-link>
        <!-- the honest absent pair (never a dead control): the disabled
             verb EXPOSES its reason (X6: title is not read reliably) -->
        <button
          v-else
          class="btn tor-hit ghost"
          type="button"
          disabled
          aria-describedby="compare-vs-reason"
          :title="vsDisabledReason"
          data-testid="compare-open-vs"
        >
          vs
          <span
            id="compare-vs-reason"
            class="tor-sr"
          >{{ vsDisabledReason }}</span>
        </button>
      </div>
    </template>

    <!-- the defect's own compare surface (landed D4): the star pairing
         of every occurrence over time; the header Compare link's home -->
    <router-link
      class="cpick-all tor-hit"
      :to="{ name: 'defect-compare', params: { ...projectParams(project), defectId } }"
      data-testid="compare-open-defect-view"
    >All occurrences over time<span
      class="cpick-all-arrow"
      aria-hidden="true"
    ><TorIcon
      name="chevron-right"
      :size="12"
    /></span></router-link>
  </section>
</template>

<style scoped>
.cpick {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
}
.cpick-head {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
}
.cpick-title {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
}
.cpick-hint {
  margin: 0;
  flex: 1;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cpick-x {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.cpick-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cpick-empty {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
/* the pair row */
.cpick-pair {
  display: flex;
  align-items: flex-end;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.cpick-field {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 220px;
  flex: 1;
}
.cpick-field > span {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
.cpick-arrow {
  flex: none;
  display: inline-flex;
  align-items: center;
  padding-bottom: 7px;
  color: var(--color-text-muted);
}
/* the dots: the header hit/miss grammar (the timeline in miniature;
 * a connected run, the active pick wears the thicker ring). FX-2: NO
 * connecting line (the header dots' law) and the third state is a
 * NEUTRAL hollow ring, never the violet unknown status hue */
.cpick-dots {
  display: flex;
  align-items: center;
  gap: 6px;
}
.cpick-dot {
  position: relative;
  box-sizing: border-box;
  width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  padding: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
/* the header dots' anatomy: the 14px ring + the 6px core (a filled
 * dot claims an outcome; the hollow ring claims none), active = the
 * thicker ring (the current mark) */
.cpick-dot::after {
  content: '';
  box-sizing: border-box;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 2px solid currentColor;
}
.cpick-dot-core {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}
.cpick-dot-core.hollow {
  background: transparent;
}
.cpick-dot:hover::after,
.cpick-dot.active::after {
  border-width: 3px;
}
.cpick-dot.tone-failed {
  color: var(--color-status-failed-chart, var(--color-status-failed-chart-fill));
}
.cpick-dot.tone-passed {
  color: var(--color-status-passed-chart, var(--color-status-passed-chart-fill));
}
.cpick-dot.tone-nopass {
  color: var(--color-text-muted);
}
/* the verbs: the action-row button grammar */
.cpick-verbs {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
  text-decoration: none;
}
.btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.btn.ghost {
  background: none;
}
.btn:disabled {
  opacity: 0.45;
  cursor: default;
}
.btn:disabled:hover {
  background: none;
  color: var(--color-text-secondary);
}
/* the defect compare footer link */
.cpick-all {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  align-self: flex-start;
  color: var(--color-link-text);
  font-size: var(--tor-text-sm);
  text-decoration: none;
}
.cpick-all:hover {
  text-decoration: underline;
}
.cpick-all:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.cpick-all-arrow {
  display: inline-flex;
  align-items: center;
}
/* THE PICKER UNDER A FINGER (openspec fix-touch-floors-rest, lot 6): the
 * cross and the dots are icons alone and stand 44 WIDE by their box, their
 * height kept; the dots wrap, 22px between their lines (a 22px dot's band
 * reaches 11 over and under it, and the strip's own margin gives the lines
 * above and below the same room); the three verbs and All occurrences wear
 * the band, the verbs' line 8px over and under (28px paint), the footer link
 * 12px (21px). The picker's own gap stays the token's. The block stands after
 * the base rules: at their specificity the later `gap` wins */
@media (pointer: coarse) {
  .cpick-x,
  .cpick-dot {
    min-width: 44px;
  }
  .cpick-dots {
    flex-wrap: wrap;
    gap: 22px 0;
    margin-block: 11px;
  }
  .cpick-verbs {
    margin-block: 8px;
  }
  .cpick-all {
    margin-block: 12px;
  }
}
/* X8: the dot's outcome rides a visually hidden span (the tone never
 * carries the meaning alone) */
</style>
