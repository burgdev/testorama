<script setup lang="ts">
/**
 * OverviewTab (openspec add-defect-view-refactoring, redesign A3/A5/A6):
 * the defect detail's default tab — the surface a triager lands on.
 *
 *   - the LATEST FAILURE: the newest occurrence's result document,
 *     rendered by the report's own TracebackView (Allure component
 *     reuse — the same failure surface a run report shows);
 *   - CREATED FROM / LAST FOUND as RESULT links (A6): the case name
 *     links to the report's #rid hash, the RUN- short id links to the
 *     run, the run title tail and a relative age ride along. The
 *     embedded detail occurrence lacks caseName/runTitle, so the two
 *     keyset limit-1 rows from GET /defects/{id}/occurrences feed the
 *     sentence (embedded data is the graceful fallback);
 *   - the CLOSES-WHEN sentence (A5: "Verification" renamed — the
 *     outcome, not the mechanism) plus the Edit popover holding the
 *     per-defect override fields ("Use project default" replaces
 *     "Inherit");
 *   - the compact timeline strip (§2.4): one bar per run that
 *     exercised the defect's cases, red = this defect hit, green dot =
 *     a linked case passed;
 *   - the mutes summary and the fingerprint chip.
 */
import { computed, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type {
  DefectOccurrence,
  DefectOccurrenceView,
  DefectTimelineTick,
  EffectiveResolution,
  Mute,
  ResultDetail,
} from '@/api/types'
import { absTime, relTime } from '@/lib/format'
import { reportRoutePath, resultReportPath } from '@/lib/reportUrls'
import { runNameTail, shortRunId } from '@/lib/runIdentity'
import { fetchResultDoc } from '@/components/report/resultDoc'
import { useToastStore } from '@/stores/toast'
import TracebackView from '@/components/report/TracebackView.vue'
import type { SignatureDefect } from '@/components/defects/signature'

const props = defineProps<{
  project: string
  defect: SignatureDefect
  /** the embedded occurrences (the provenance fallback) */
  occurrences: DefectOccurrence[]
  mutes: Mute[]
  resolutionPolicy?: EffectiveResolution
}>()

const emit = defineEmits<{
  /** the override was saved/cleared: the parent refetches the detail */
  'policy-saved': []
}>()

const toast = useToastStore()

// --- provenance: the enriched first/last rows (A6) ----------------------------

interface EndRow {
  resultId: string
  testrunId: string
  caseName?: string
  runTitle?: string
  createdAt: number
}

/** the embedded fallback for an end (no caseName/runTitle there) */
function embeddedEnd(which: 'first' | 'last'): EndRow | null {
  const occs = props.occurrences
  if (!occs.length) return null
  let pick = occs[0]!
  for (const o of occs) {
    if (which === 'first' ? o.createdAt < pick.createdAt : o.createdAt > pick.createdAt) pick = o
  }
  return { resultId: pick.resultId, testrunId: pick.testrunId, createdAt: pick.createdAt }
}

const firstRow = ref<EndRow | null>(null)
const lastRow = ref<EndRow | null>(null)
const timeline = ref<DefectTimelineTick[]>([])
const timelineLoading = ref(false)

async function fetchEnd(order: 'asc' | 'desc'): Promise<EndRow | null> {
  try {
    const res = await api<{ data: DefectOccurrenceView[] }>(
      `/api/v1/projects/${props.project}/defects/${props.defect.id}/occurrences`,
      { params: { order, limit: 1 } },
    )
    const r = res.data[0]
    if (!r) return null
    return {
      resultId: r.resultId,
      testrunId: r.testrunId,
      caseName: r.caseName,
      runTitle: r.runTitle,
      createdAt: r.createdAt,
    }
  } catch {
    return embeddedEnd(order === 'asc' ? 'first' : 'last')
  }
}

// --- the latest failure: the newest occurrence's result document --------------

const failureDoc = ref<ResultDetail | null>(null)
const failureLoading = ref(false)

const latest = computed(() => lastRow.value ?? embeddedEnd('last'))

// --- one guarded refresh for the whole tab -------------------------------------

let seq = 0
async function loadOverview() {
  const mySeq = ++seq
  const d = props.defect
  timelineLoading.value = true
  const [first, last, ticks] = await Promise.all([
    fetchEnd('asc'),
    fetchEnd('desc'),
    api<{ data: DefectTimelineTick[] }>(
      `/api/v1/projects/${props.project}/defects/${d.id}/timeline`,
      { params: { runs: 30 } },
    )
      .then((r) => r.data)
      .catch(() => [] as DefectTimelineTick[]),
  ])
  if (mySeq !== seq || props.defect.id !== d.id) return
  firstRow.value = first
  lastRow.value = last
  timeline.value = ticks
  timelineLoading.value = false
  // the latest failure's document rides the enriched last row
  const target = last ?? embeddedEnd('last')
  if (!target) {
    failureDoc.value = null
    return
  }
  failureLoading.value = true
  try {
    const doc = await fetchResultDoc(props.project, target.testrunId, target.resultId)
    if (mySeq !== seq || props.defect.id !== d.id) return
    failureDoc.value = doc
  } catch {
    if (mySeq === seq) failureDoc.value = null
  } finally {
    if (mySeq === seq) failureLoading.value = false
  }
}

watch(
  () => [props.project, props.defect.id, props.defect.updatedAt] as const,
  () => void loadOverview(),
  { immediate: true },
)

// --- the A6 provenance sentence parts -------------------------------------------

function endBits(row: EndRow | null) {
  if (!row) return null
  return {
    row,
    caseLink: resultReportPath(props.project, row.testrunId, row.resultId),
    runLink: reportRoutePath(props.project, row.testrunId),
    short: shortRunId(row.testrunId),
    tail: runNameTail(row.runTitle),
    when: relTime(row.createdAt),
    at: absTime(row.createdAt),
  }
}
const created = computed(() => endBits(firstRow.value))
const lastFound = computed(() => endBits(lastRow.value))

// --- the Closes-when sentence (A5) ----------------------------------------------

/** the source tail: whose rule this is */
const SOURCE_TAIL: Record<string, string> = {
  override: 'This defect.',
  project: 'Project default.',
  global: 'Global default.',
  default: 'Built-in default.',
}

const closesWhen = computed(() => {
  const eff = props.resolutionPolicy
  if (!eff) return null
  const p = eff.policy
  // the exempt sentence stands ALONE: a human reopen is not any plane's
  // default, so it never tails "Project default." (A5's exact copy)
  if (eff.exempt)
    return { parts: ['Auto-close is off: a person reopened it. Verify or invalidate to end this.'], tail: '' }
  const tail = SOURCE_TAIL[eff.source] ?? eff.source
  if (p.mode === 'occurrence') {
    const n = p.n ?? 3
    // the bound is part of the SAME sentence (A5: "… of its cases
    // within N days."), never its own "Within N days."
    const parts: (string | { bold: string })[] = [
      'Closes after ',
      { bold: `${n} green run${n === 1 ? '' : 's'} in a row` },
      p.withinDays ? ` of its cases within ${p.withinDays} days.` : ' of its cases.',
    ]
    return { parts, tail }
  }
  if (p.mode === 'quietWindow') {
    // 0 days is honest: the sentence carries the number, never a
    // "several days" guess
    const days = p.withinDays ?? 0
    return {
      parts: ['Closes after ', { bold: `${days} day${days === 1 ? '' : 's'} without this failure` }, '.'],
      tail,
    }
  }
  return { parts: ['Closes only when someone verifies it.'], tail }
})

// --- the per-defect override editor (A5 popover) --------------------------------

const ovMode = ref<'' | 'manual' | 'occurrence' | 'quietWindow'>('')
const ovN = ref<number | null>(null)
const ovDays = ref<number | null>(null)
const ovSaving = ref(false)

watch(
  () => props.defect,
  (d) => {
    const ov = d?.resolutionOverride
    ovMode.value = (ov?.mode as typeof ovMode.value) ?? ''
    ovN.value = ov?.n ?? null
    ovDays.value = ov?.withinDays ?? null
  },
  { immediate: true },
)

const ovDirty = computed(() => {
  const ov = props.defect.resolutionOverride
  return (
    JSON.stringify({ m: ovMode.value, n: ovN.value, d: ovDays.value }) !==
    JSON.stringify({ m: ov?.mode ?? '', n: ov?.n ?? null, d: ov?.withinDays ?? null })
  )
})

async function saveOverride() {
  ovSaving.value = true
  try {
    if (!ovMode.value) {
      // "Use project default" is an explicit selection, and the DELETE
      // is the API's one true clear: a PUT here would only STORE an
      // empty override — a lying plane that claims provenance while
      // contributing nothing (the empty-PUT path does not exist)
      await api(`/api/v1/projects/${props.project}/defects/${props.defect.id}/resolution-policy`, {
        method: 'DELETE',
      })
      toast.success('This defect uses the project close rule again')
    } else {
      // only the fields the chosen mode reads — never the leftovers
      // of the override the popover opened on
      const body: Record<string, unknown> = { mode: ovMode.value }
      if (ovMode.value === 'occurrence' && typeof ovN.value === 'number') body.n = ovN.value
      if (
        (ovMode.value === 'occurrence' || ovMode.value === 'quietWindow') &&
        typeof ovDays.value === 'number'
      )
        body.withinDays = ovDays.value
      await api(`/api/v1/projects/${props.project}/defects/${props.defect.id}/resolution-policy`, {
        method: 'PUT',
        body,
      })
      toast.success('Close rule set for this defect')
    }
    emit('policy-saved')
  } catch (err) {
    toast.error(`Close rule not saved: ${(err as Error).message}`)
  } finally {
    ovSaving.value = false
  }
}

// --- the timeline strip (§2.4, compact) -------------------------------------------

/** oldest → newest, left → right; the API answers newest first */
const stripTicks = computed(() => [...timeline.value].reverse())
const stripMax = computed(() => Math.max(1, ...stripTicks.value.map((t) => t.occurrences)))

function tickTitle(t: DefectTimelineTick): string {
  const bits = [
    `${shortRunId(t.testrunId)}${t.runTitle ? ` · ${t.runTitle}` : ''}`,
    t.branch ? `branch ${t.branch}` : '',
    t.occurrences
      ? `${t.occurrences} with this defect${t.evidence ? ' · a case still passed' : ''}`
      : t.evidence
        ? 'no failure · a case passed'
        : 'no failure',
    absTime(t.at),
  ]
  return bits.filter(Boolean).join(' · ')
}

// --- the mutes summary + fingerprint chip ------------------------------------------

const mutesSummary = computed(() => {
  const n = props.mutes.length
  if (!n) return 'No cases muted.'
  const allFixed = props.mutes.every((m) => m.defectId)
  const withUntil = props.mutes.filter((m) => m.until)
  const qualifier = allFixed
    ? 'until fixed'
    : withUntil.length === n
      ? `until ${relTime(withUntil[0]!.until)}`
      : ''
  return `${n} case${n === 1 ? '' : 's'} muted${qualifier ? ` ${qualifier}` : ''}`
})
</script>

<template>
  <div class="ov">
    <!-- the latest failure: the report's own traceback surface -->
    <section
      class="ov-sec"
      aria-label="Latest failure"
      data-testid="overview-latest-failure"
    >
      <h3 class="ov-h">
        Latest failure
      </h3>
      <p
        v-if="failureLoading"
        class="ov-note"
      >
        loading the latest failure…
      </p>
      <p
        v-else-if="!latest"
        class="ov-note"
      >
        No retained failure for this defect.
      </p>
      <template v-else-if="failureDoc">
        <p
          v-if="lastFound"
          class="ov-when"
        >
          from
          <router-link
            class="ov-link"
            :to="lastFound.caseLink"
            :title="`open this result (${lastFound.row.resultId})`"
          >{{ lastFound.row.caseName || lastFound.row.resultId.slice(0, 14) }}</router-link>
          <span class="ov-mono"> · {{ lastFound.when }}</span>
        </p>
        <TracebackView
          :message="failureDoc.error?.message ?? defect.message ?? ''"
          :trace="failureDoc.error?.trace ?? ''"
          variant="block"
          testid="overview-failure"
        />
      </template>
      <p
        v-else
        class="ov-note"
      >
        The latest failure's document is unavailable
        <template v-if="lastFound">
          — open
          <router-link
            class="ov-link"
            :to="lastFound.caseLink"
          >the result</router-link> in its run report
        </template>.
      </p>
    </section>

    <!-- provenance as RESULT links (A6) -->
    <section
      class="ov-sec"
      aria-label="Provenance"
      data-testid="overview-provenance"
    >
      <h3 class="ov-h">
        Provenance
      </h3>
      <dl class="ov-ends">
        <template v-if="created">
          <dt>Created from</dt>
          <dd>
            <router-link
              class="ov-link ov-case"
              :to="created.caseLink"
              :title="`open this exact result (${created.row.resultId})`"
            >{{ created.row.caseName || created.row.resultId.slice(0, 14) }}</router-link>
            <span> in </span>
            <router-link
              class="ov-link ov-mono"
              :to="created.runLink"
              :title="`open the test run (${created.row.testrunId})`"
            >{{ created.short }}</router-link>
            <span
              v-if="created.row.runTitle"
              class="ov-meta"
            > · {{ created.row.runTitle }}</span>
            <span
              v-else-if="created.tail"
              class="ov-meta"
            > · {{ created.tail }}</span>
            <span
              class="ov-meta"
              :title="created.at"
            > · {{ created.when }}</span>
          </dd>
        </template>
        <template v-if="lastFound">
          <dt>Last found</dt>
          <dd>
            <router-link
              class="ov-link ov-case"
              :to="lastFound.caseLink"
              :title="`open this exact result (${lastFound.row.resultId})`"
            >{{ lastFound.row.caseName || lastFound.row.resultId.slice(0, 14) }}</router-link>
            <span> in </span>
            <router-link
              class="ov-link ov-mono"
              :to="lastFound.runLink"
              :title="`open the test run (${lastFound.row.testrunId})`"
            >{{ lastFound.short }}</router-link>
            <span
              v-if="lastFound.row.runTitle"
              class="ov-meta"
            > · {{ lastFound.row.runTitle }}</span>
            <span
              class="ov-meta"
              :title="lastFound.at"
            > · {{ lastFound.when }}</span>
          </dd>
        </template>
        <p
          v-if="!created && !lastFound"
          class="ov-note"
        >
          No retained occurrences for this defect.
        </p>
      </dl>
    </section>

    <!-- the Closes-when sentence (A5) + the Edit popover -->
    <section
      v-if="closesWhen"
      class="ov-sec"
      aria-label="Close rule"
      data-testid="overview-closes-when"
    >
      <h3 class="ov-h">
        Closes when
      </h3>
      <div class="ov-sentence-row">
        <p class="ov-sentence">
          <template
            v-for="(part, i) in closesWhen.parts"
            :key="i"
          >
            <strong v-if="typeof part === 'object'">{{ part.bold }}</strong><template v-else>
              {{ part }}
            </template>
          </template>
          <span
            v-if="closesWhen.tail"
            class="ov-meta"
          >{{ ` ${closesWhen.tail}` }}</span>
        </p>
        <details class="ov-edit">
          <summary
            class="ov-edit-btn"
            title="Change when this defect closes by itself"
            data-testid="closes-when-edit"
          >
            Edit
          </summary>
          <div class="ov-pop">
            <p class="ov-pop-label">
              This defect
            </p>
            <NSelect
              :value="ovMode || null"
              :options="[
                { label: 'Use project default', value: '' },
                { label: 'Occurrence', value: 'occurrence' },
                { label: 'Manual', value: 'manual' },
                { label: 'Quiet window', value: 'quietWindow' },
              ]"
              size="small"
              class="ov-select"
              aria-label="Close rule for this defect"
              data-testid="resolution-override-mode"
              @update:value="(v: string | null) => (ovMode = (v ?? '') as typeof ovMode)"
            />
            <label
              v-if="ovMode === 'occurrence'"
              class="ov-field"
            >
              N
              <input
                v-model.number="ovN"
                class="ov-input tor-nums"
                type="number"
                min="1"
                max="50"
                aria-label="Consecutive green runs for this defect"
              >
            </label>
            <label
              v-if="ovMode === 'occurrence' || ovMode === 'quietWindow'"
              class="ov-field"
            >
              days
              <input
                v-model.number="ovDays"
                class="ov-input tor-nums"
                type="number"
                min="0"
                max="3650"
                :aria-label="ovMode === 'quietWindow' ? 'Quiet window days for this defect' : 'Bound in days for this defect (0 = unbounded)'"
              >
            </label>
            <button
              class="ov-btn"
              type="button"
              :disabled="ovSaving || !ovDirty"
              data-testid="resolution-override-save"
              @click="saveOverride"
            >
              Save
            </button>
          </div>
        </details>
      </div>
    </section>

    <!-- the compact timeline strip (§2.4) -->
    <section
      class="ov-sec"
      aria-label="Occurrences by run"
      data-testid="overview-timeline"
    >
      <h3 class="ov-h">
        Occurrences by run
      </h3>
      <p
        v-if="timelineLoading"
        class="ov-note"
      >
        loading the run timeline…
      </p>
      <div
        v-else-if="stripTicks.length"
        class="ov-strip"
        role="img"
        :aria-label="`${stripTicks.length} recent runs; ${timeline.reduce((a, t) => a + t.occurrences, 0)} occurrences`"
      >
        <span
          v-for="t in stripTicks"
          :key="t.testrunId"
          class="ov-tick"
          :class="{ hit: t.occurrences > 0, pass: t.evidence }"
          :title="tickTitle(t)"
        ><span
          class="ov-bar"
          :style="{ height: `${Math.max(3, Math.round((t.occurrences / stripMax) * 22))}px` }"
        /></span>
      </div>
      <p
        v-else
        class="ov-note"
      >
        No recent runs exercised this defect's cases.
      </p>
    </section>

    <!-- mutes summary + fingerprint chip -->
    <section
      class="ov-sec ov-facts"
      aria-label="Mutes and fingerprint"
    >
      <p
        class="ov-mutes"
        data-testid="overview-mutes-summary"
      >
        {{ mutesSummary }}
      </p>
      <code
        v-if="defect.fingerprint"
        class="fp-chip tor-mono"
        :title="defect.fingerprint"
        data-testid="overview-fingerprint"
      >{{ defect.fingerprint }}</code>
    </section>
  </div>
</template>

<style scoped>
.ov {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  padding-bottom: var(--tor-space-4);
}
.ov-sec {
  min-width: 0;
}
.ov-h {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.ov-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.ov-when {
  margin: 0 0 var(--tor-space-2);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.ov-link {
  color: var(--color-link-text);
  text-decoration: none;
}
.ov-link:hover {
  text-decoration: underline;
}
.ov-case {
  font-weight: 500;
}
.ov-mono {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
}
.ov-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* provenance rows */
.ov-ends {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.ov-ends dt {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.ov-ends dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
/* the Closes-when sentence */
.ov-sentence-row {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 6px;
}
.ov-sentence {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
}
.ov-sentence strong {
  font-weight: 600;
}
.ov-edit {
  position: relative;
  display: inline-flex;
}
.ov-edit-btn {
  list-style: none;
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.ov-edit-btn::-webkit-details-marker {
  display: none;
}
.ov-edit-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ov-edit-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ov-pop {
  position: absolute;
  left: 0;
  top: calc(100% + 6px);
  z-index: 20;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, var(--tor-radius-control));
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
  width: max-content;
  max-width: min(480px, 90vw);
}
.ov-pop-label {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the mode select's fixed footprint (was a raw inline width; a
 * --tor-popover-select-w token would need the tokens.css owner) */
.ov-select {
  width: 190px;
}
.ov-field {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.ov-input {
  height: 28px;
  width: 64px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.ov-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ov-btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ov-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ov-btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.ov-btn.ghost {
  background: none;
}
/* the compact strip: one bar per run, oldest left */
.ov-strip {
  display: flex;
  align-items: flex-end;
  gap: 3px;
  height: 26px;
  padding: 2px 0;
  overflow-x: auto;
}
.ov-tick {
  display: inline-flex;
  flex-direction: column;
  justify-content: flex-end;
  width: 6px;
  height: 100%;
  position: relative;
}
.ov-bar {
  display: block;
  width: 100%;
  border-radius: 1px;
  background: var(--color-border-strong);
}
.ov-tick.hit .ov-bar {
  background: var(--tor-seg-failed);
}
.ov-tick.pass::before {
  content: '';
  position: absolute;
  top: 0;
  left: 50%;
  width: 4px;
  height: 4px;
  margin-left: -2px;
  border-radius: var(--tor-radius-pill);
  background: var(--tor-seg-passed);
}
/* mutes + fingerprint row */
.ov-facts {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
}
.ov-mutes {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.fp-chip {
  display: inline-block;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: middle;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
</style>
