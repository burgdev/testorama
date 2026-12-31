<script setup lang="ts">
/**
 * OverviewTab (openspec add-defect-view-refactoring, redesign A3/A5/A6
 * → DETAIL V2 §3.1): the defect view's default tab.
 *
 *   MAIN column
 *   - the LATEST FAILURE: the newest occurrence's result document via
 *     the report's ONE error block (ResultErrorBlock, V3 §2 — same
 *     anatomy as the report by construction), header line "Last found
 *     <case> in RUN-… · #N · 2 h ago";
 *   - the compact timeline strip (per-run ticks), fed by the VIEW's
 *     timeline fetch (one feed serves the runs badge and this strip);
 *
 *   FACTS RAIL (two columns at ≥ 1100px container width, the v2 law)
 *   - Created from / Last found as RESULT links (A6);
 *   - the CLOSES-WHEN sentence (A5) plus the Edit popover;
 *   - SIGNATURE: the first message line in mono + "Matching on …" +
 *     "Open signature →" (replaces the clipped fingerprint chip: the
 *     full hash lives on the Signature tab, never a tooltip);
 *   - LINKS: type-icon chips (tracker glyph beside issue rows) or
 *     to the Issues tab;
 *   - MUTES summary.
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
import { absTime, relTime, runNameTail} from '@/lib/format'
import { reportRoutePath, resultReportPath } from '@/lib/reportUrls'
import { useSpaceNav } from '@/lib/spaceNav'
import { shortId } from '@/lib/entityId'

import { fetchResultDoc } from '@/components/report/resultDoc'
import { safeHref } from '@/lib/safeUrl'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorSection from '@/components/ui/TorSection.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import type { DefectLinkView, LinkTypeView } from '@/components/defects/links'
import { linkLabel, openIssueCount } from '@/components/defects/links'
import type { SignatureDefect } from '@/components/defects/signature'
import { timelineHead } from '@/components/defects/overview/defectOverview'

const props = defineProps<{
  project: string
  defect: SignatureDefect
  /** the embedded occurrences (the provenance fallback) */
  occurrences: DefectOccurrence[]
  mutes: Mute[]
  resolutionPolicy?: EffectiveResolution
  /** the view's timeline feed (one fetch serves the strip + the runs
   *  badge): ticks newest-first like the API answers */
  timeline?: DefectTimelineTick[]
  timelineLoading?: boolean
  /** the view's timeline read answered with no run (openspec
   *  simplify-defects-list, R7): false before the answer and after a
   *  failed one */
  timelineNone?: boolean
  /** the defect's typed links (the view's feed) */
  links?: DefectLinkView[]
  /** the org's link-type registry (icon + label lookup for the chips) */
  linkTypes?: LinkTypeView[]
}>()

const emit = defineEmits<{
  /** the override was saved/cleared: the parent refetches the detail */
  'policy-saved': []
  /** the rail's links into the view's tab set (the v2 law) */
  'open-signature': []
  'open-links': []
}>()

const toast = useToastStore()
const { projectParams } = useSpaceNav()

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

/** THE TAB'S OWN LOADING FACT (openspec fix-false-facts R7): the defect
 *  whose two end reads have answered. Until they have, once, for the open
 *  defect, neither section may say there is none; the timeline is another
 *  read and decides neither. A later read of the same defect raises
 *  nothing: what stands stays until it answers. */
const answeredFor = ref('')
const defectKey = computed(() => `${props.project}/${props.defect.id}`)
const endsLoading = computed(() => answeredFor.value !== defectKey.value)
/** an end whose read failed with nothing to fall back on */
const firstLost = ref(false)
const lastLost = ref(false)

async function fetchEnd(order: 'asc' | 'desc'): Promise<{ row: EndRow | null; lost: boolean }> {
  try {
    const res = await api<{ data: DefectOccurrenceView[] }>(
      `/api/v1/projects/${props.project}/defects/${props.defect.id}/occurrences`,
      { params: { order, limit: 1 } },
    )
    const r = res.data[0]
    if (!r) return { row: null, lost: false }
    return {
      row: {
        resultId: r.resultId,
        testrunId: r.testrunId,
        caseName: r.caseName,
        runTitle: r.runTitle,
        createdAt: r.createdAt,
      },
      lost: false,
    }
  } catch {
    const row = embeddedEnd(order === 'asc' ? 'first' : 'last')
    return { row, lost: !row }
  }
}

// --- the latest failure: the newest occurrence's result document --------------

const failureDoc = ref<ResultDetail | null>(null)
const failureLoading = ref(false)
/** the result whose document read has answered */
let docFor = ''

const latest = computed(() => lastRow.value ?? embeddedEnd('last'))

/** A DEFECT WITHOUT FAILURES SAYS IT ONCE (openspec
 *  simplify-defects-list, R7): Latest failure, the run strip and
 *  Provenance give way to one section only when every one of their reads
 *  has answered with none. One run in the timeline, something held, a
 *  read that failed or has not answered yet for this defect keeps the
 *  three */
const noFailures = computed(
  () =>
    !!props.timelineNone &&
    !endsLoading.value &&
    !firstRow.value &&
    !latest.value &&
    !firstLost.value &&
    !lastLost.value,
)

// --- one guarded refresh for the whole tab -------------------------------------

let seq = 0
/** the defect whose rows stand on screen */
let shownFor = ''
async function loadOverview() {
  const mySeq = ++seq
  const d = props.defect
  const key = defectKey.value
  if (key !== shownFor) {
    // another defect: the previous one's occurrences leave at once
    shownFor = key
    answeredFor.value = ''
    firstRow.value = null
    lastRow.value = null
    failureDoc.value = null
    failureLoading.value = false
    docFor = ''
  }
  const [first, last] = await Promise.all([fetchEnd('asc'), fetchEnd('desc')])
  if (mySeq !== seq || props.defect.id !== d.id) return
  firstRow.value = first.row
  lastRow.value = last.row
  firstLost.value = first.lost
  lastLost.value = last.lost
  answeredFor.value = key
  // the latest failure's document rides the enriched last row
  const target = last.row ?? embeddedEnd('last')
  if (!target) {
    failureDoc.value = null
    failureLoading.value = false
    return
  }
  // a re-read of the same result leaves the document standing
  failureLoading.value = docFor !== target.resultId
  try {
    const doc = await fetchResultDoc(props.project, target.testrunId, target.resultId)
    if (mySeq !== seq || props.defect.id !== d.id) return
    failureDoc.value = doc
  } catch {
    if (mySeq === seq) failureDoc.value = null
  } finally {
    if (mySeq === seq) {
      docFor = target.resultId
      failureLoading.value = false
    }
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
    caseLink: resultReportPath(props.project, row.testrunId, row.resultId, projectParams(props.project).spaceId),
    runLink: reportRoutePath(props.project, row.testrunId, projectParams(props.project).spaceId),
    short: shortId('run', row.testrunId),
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

// --- the timeline strip (§2.4, compact — the view's feed) ------------------------

/** oldest → newest, left → right; the API answers newest first */
const stripTicks = computed(() => [...(props.timeline ?? [])].reverse())
const stripMax = computed(() => Math.max(1, ...stripTicks.value.map((t) => t.occurrences)))
/** M14 (unify-defects-runs-anatomy): a strip whose every tick is zero
 *  draws no tick (a row of 3px stubs says nothing the head's "0 with
 *  this defect" does not); a strip with a hit keeps every tick */
const stripHasHit = computed(() => stripTicks.value.some((t) => t.occurrences > 0))

/** FX-2 (the sweep's M3): the head states BOTH numbers it draws, so
 *  the strip can never read as "11 occurrences" — the feed is runs,
 *  and only some of them carry this defect. Same two numbers the
 *  header dots and the Test runs badge read (one feed, one story). THE
 *  ONE LAW (openspec fix-grouping-control-and-defect-head, F4): the words
 *  and the count come from `timelineHead`, the detail header's lead-in's
 *  own function (one law for both); an empty feed keeps this label. */
const stripHead = computed(() => {
  const ticks = stripTicks.value
  if (!ticks.length) return 'Occurrences by run'
  return timelineHead(ticks)
})

function tickTitle(t: DefectTimelineTick): string {
  const bits = [
    `${shortId('run', t.testrunId)}${t.runTitle ? ` · ${t.runTitle}` : ''}`,
    t.branch ? `branch ${t.branch}` : '',
    t.occurrences
      ? `${t.occurrences} with this defect${t.evidence ? ' · a case still passed' : ''}`
      : t.evidence
        ? 'no failure · a linked case passed'
        : 'no failure · no linked case passed',
    absTime(t.at),
  ]
  return bits.filter(Boolean).join(' · ')
}

// --- the rail: signature, issues, mutes -------------------------------------------

/** the matching-on sentence in one line (the full story lives on the
 *  Signature tab — this is the rail's teaser, never a clipped value) */
const matchingOn = computed(() =>
  props.defect.matchSource === 'override'
    ? 'Matches on a pattern override.'
    : props.defect.matchSource === 'fallback'
      ? 'Matched via the declared fallback while the primary was down.'
      : 'Matches on its computed fingerprint.',
)

const firstMessageLine = computed(() => props.defect.message?.split('\n')[0] ?? '')

/** the tracker glyph name per tracker field (github/gitlab brand
 *  marks; anything else reads as a custom link) */
/** the rail chip model (add-defect-typed-links): the registry type's
 *  icon, with the tracker glyph riding the meta line for issue rows */
function chipIcon(l: DefectLinkView): string {
  return props.linkTypes?.find((t) => t.key === l.typeKey)?.icon ?? 'link'
}

function chipTracker(l: DefectLinkView): string {
  if (l.tracker === 'github' || l.tracker === 'gitlab') return l.tracker
  return ''
}

const mutesSummary = computed(() => {
  const n = props.mutes.length
  if (!n) return 'No test cases muted.'
  const allFixed = props.mutes.every((m) => m.defectId)
  const withUntil = props.mutes.filter((m) => m.until)
  const qualifier = allFixed
    ? 'until fixed'
    : withUntil.length === n
      ? `until ${relTime(withUntil[0]!.until)}`
      : ''
  return `${n} test case${n === 1 ? '' : 's'} muted${qualifier ? ` ${qualifier}` : ''}`
})
</script>

<template>
  <div class="ov">
    <!-- ══ MAIN column ══ -->
    <!-- the latest failure: the report's own traceback surface.
         D7 (add-ui-page-anatomy task 2.B): every section of this tab is
         a TorSection (ONE heading case, sm/600, sentence case; the rule
         between sections and the 16px rhythm are the primitive's); the
         section is named for assistive tech by its heading -->
    <!-- R7: one section where the three would each say "none" -->
    <TorSection
      v-if="noFailures"
      class="ov-sec"
      title="Failures"
      data-testid="overview-failures"
    >
      <p class="ov-note">
        No failures kept for this defect yet.
      </p>
    </TorSection>

    <TorSection
      v-if="!noFailures"
      class="ov-sec"
      title="Latest failure"
      data-testid="overview-latest-failure"
    >
      <p
        v-if="endsLoading || failureLoading"
        class="ov-note"
        aria-busy="true"
      >
        Loading the latest failure…
      </p>
      <p
        v-else-if="!latest"
        class="ov-note"
      >
        {{ lastLost ? 'The occurrences could not be loaded.' : 'No retained failure for this defect.' }}
      </p>
      <template v-else-if="failureDoc || defect.message">
        <p
          v-if="lastFound"
          class="ov-when"
        >
          Last found
          <router-link
            class="ov-link"
            :to="lastFound.caseLink"
            :title="`open this result (${lastFound.row.resultId})`"
          >{{ lastFound.row.caseName || shortId('result', lastFound.row.resultId) }}</router-link>
          in
          <router-link
            class="ov-link ov-mono tor-hit"
            :to="lastFound.runLink"
            :title="`open the test run (${lastFound.row.testrunId})`"
          >{{ lastFound.short }}</router-link><span
            v-if="lastFound.tail"
            class="ov-meta"
          > · {{ lastFound.tail }}</span><span
            class="ov-meta"
            :title="lastFound.at"
          > · {{ lastFound.when }}</span>
        </p>
        <!-- V3 §2 (ask 2): ONE error renderer — the report's own block,
             status tint and all; never a bare TracebackView again -->
        <ResultErrorBlock
          :status="failureDoc?.status || defect.signature?.status || 'failed'"
          :message="failureDoc?.error?.message ?? defect.message ?? ''"
          :trace="failureDoc?.error?.trace ?? ''"
        />
      </template>
      <p
        v-else
        class="ov-note"
      >
        The latest failure's document is unavailable. Open
        <template v-if="lastFound">
          <router-link
            class="ov-link"
            :to="lastFound.caseLink"
          >the result</router-link> in its run report
        </template>.
      </p>
    </TorSection>

    <!-- the compact timeline strip (§2.4): the head states BOTH numbers
         it draws (FX-2), so the section's name is that same sentence -->
    <TorSection
      v-if="!noFailures"
      class="ov-sec"
      :title="stripHead"
      data-testid="overview-timeline"
    >
      <p
        v-if="timelineLoading"
        class="ov-note"
        aria-busy="true"
      >
        Loading the run timeline…
      </p>
      <div
        v-else-if="stripHasHit"
        class="ov-strip"
        role="img"
        :aria-label="stripHead"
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
        v-else-if="!stripTicks.length"
        class="ov-note"
      >
        No recent runs exercised this defect's cases.
      </p>
    </TorSection>

    <!-- ══ the FACTS RAIL sections (top-to-bottom in one column;
         two columns at ≥ 1100px container width, the v2 law) ══ -->

    <!-- provenance as RESULT links (A6) -->
    <TorSection
      v-if="!noFailures"
      class="ov-sec ov-rail"
      title="Provenance"
      data-testid="overview-provenance"
    >
      <!-- the two ends in the report's Labels grid; the no-ends note
           stands OUTSIDE the dl (a p inside a dl is invalid HTML, and
           inside the grid it landed in the 140px label column and
           wrapped onto three lines: the UI review's P1-2) -->
      <p
        v-if="endsLoading"
        class="ov-note"
        aria-busy="true"
      >
        Loading the occurrences…
      </p>
      <template v-else>
        <dl class="ov-ends">
          <template v-if="created">
            <dt>Created from</dt>
            <dd>
              <router-link
                class="ov-link ov-case"
                :to="created.caseLink"
                :title="`open this exact result (${created.row.resultId})`"
              >{{ created.row.caseName || shortId('result', created.row.resultId) }}</router-link>
              <span> in </span>
              <router-link
                class="ov-link ov-mono tor-hit"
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
              >{{ lastFound.row.caseName || shortId('result', lastFound.row.resultId) }}</router-link>
              <span> in </span>
              <router-link
                class="ov-link ov-mono tor-hit"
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
        </dl>
        <p
          v-if="firstLost || lastLost"
          class="ov-note"
        >
          The occurrences could not be loaded.
        </p>
        <p
          v-else-if="!created && !lastFound"
          class="ov-note"
        >
          No retained occurrences for this defect.
        </p>
      </template>
    </TorSection>

    <!-- the Closes-when sentence (A5) + the Edit popover -->
    <TorSection
      v-if="closesWhen"
      class="ov-sec ov-rail"
      title="Closes when"
      data-testid="overview-closes-when"
    >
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
            <!-- m9 (the Opus sweep): the value binds ovMode DIRECTLY — a
                 defect on the project default ('') used to render as
                 null and Naive answered with its "Please Select"
                 placeholder, a dead-end label over a live option. ''
                 now matches its own option ("Use project default"),
                 and the placeholder names the act ("Pick a rule") as
                 the unreachable-but-honest fallback -->
            <NSelect
              :value="ovMode"
              placeholder="Pick a rule"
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
              class="ov-btn tor-hit"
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
    </TorSection>

    <!-- the SIGNATURE teaser (v2 §3.1: replaces the clipped chip) -->
    <TorSection
      class="ov-sec ov-rail"
      title="Signature"
      data-testid="overview-signature"
    >
      <p
        v-if="firstMessageLine"
        class="ov-sig-line tor-mono"
      >
        {{ firstMessageLine }}
      </p>
      <p class="ov-note">
        {{ matchingOn }}
      </p>
      <button
        class="ov-signature-link tor-hit"
        type="button"
        data-testid="overview-open-signature"
        @click="emit('open-signature')"
      >
        Open signature →
      </button>
    </TorSection>

    <!-- the LINKS line (v2 §3.1 reborn typed: chips or the honest empty
         state; the counter obeys the count law: open issue-type only,
         and it is the section's own count badge, nothing at 0) -->
    <TorSection
      class="ov-sec ov-rail"
      title="Links"
      :count="openIssueCount(links ?? [])"
      data-testid="overview-links"
    >
      <ul
        v-if="links?.length"
        class="ov-issues"
      >
        <li
          v-for="l in links"
          :key="l.id"
        >
          <a
            v-if="safeHref(l.url)"
            class="ov-issue-link tor-hit"
            :href="safeHref(l.url)"
            target="_blank"
            rel="noopener noreferrer"
            :title="l.title || l.url"
          ><TorIcon
            :name="chipIcon(l)"
            :size="12"
          /><TorIcon
            v-if="chipTracker(l)"
            class="ov-chip-tracker"
            :name="chipTracker(l)"
            :size="12"
          /><span class="ov-issue-label"> {{ linkLabel(l) }}</span></a>
          <span
            v-else
            class="ov-issue-link"
            :title="l.title || l.url"
          ><TorIcon
            :name="chipIcon(l)"
            :size="12"
          /><TorIcon
            v-if="chipTracker(l)"
            class="ov-chip-tracker"
            :name="chipTracker(l)"
            :size="12"
          /><span class="ov-issue-label"> {{ linkLabel(l) }}</span></span>
        </li>
      </ul>
      <button
        v-else
        class="ov-signature-link tor-hit"
        type="button"
        data-testid="overview-open-links"
        @click="emit('open-links')"
      >
        No links yet. Add one →
      </button>
    </TorSection>

    <!-- mutes summary: a bare fact line with no heading of its own (it
         stands in the rail's flow, one section rhythm under Links) -->
    <p
      class="ov-mutes ov-rail"
      data-testid="overview-mutes-summary"
    >
      {{ mutesSummary }}
    </p>
  </div>
</template>

<style scoped>
/* two columns at ≥ 1100px CONTAINER width (the v2 law: container
 * queries on the view root, never viewport media); the rail sections
 * flow top-to-bottom in the narrow case. D7: the section rhythm is
 * TorSection's own (16px and the rule between two plain sections, the
 * primitive's margin and padding), so the grid carries NO gap of its
 * own: a second rhythm under the first doubled the room (the head to
 * content is the primitive's 8px, the old R12 12/6 retired here) */
.ov {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0;
  align-items: start;
}
@container (min-width: 1100px) {
  .ov {
    grid-template-columns: minmax(0, 1fr) 320px;
  }
  .ov-rail {
    grid-column: 2;
  }
}
/* a section is the primitive's: its root is the grid child (the head,
 * the body, the rule and the min-width are TorSection's own; no host
 * heading or section rule: L32's one heading case. .ov-sec stays a
 * hook, .ov-rail the rail's column) */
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
/* provenance rows: the report's two-column Labels grid (R12) — key
 * left 140px, value right, 4px row gaps; dt is never stacked over dd */
.ov-ends {
  margin: 0;
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr);
  gap: 4px var(--tor-space-3);
  align-items: start;
}
.ov-ends dt {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  padding-top: 1px;
}
.ov-ends dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
  min-width: 0;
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
  border-radius: var(--tor-radius-popover);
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
  border-radius: var(--tor-radius-pill);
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
/* the signature teaser (never a clipped chip: the line wraps, the
 * story lives one click away) */
.ov-sig-line {
  margin: 0 0 var(--tor-space-1);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.ov-signature-link {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  /* the verb hugs its own text at the section's left edge: never the
   * width of its container (a flex column stretched it and centred
   * its label: the UI review's P2-2; the primitive's body is a block,
   * the line holds it there if a body ever flexes again) */
  align-self: flex-start;
}
.ov-signature-link:hover {
  text-decoration: underline;
}
.ov-signature-link:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
/* the tracker glyph inside a link chip (beside the type icon) */
.ov-chip-tracker {
  color: var(--color-text-muted);
  margin-left: -3px;
}
/* the issues chips */
.ov-issues {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-1);
}
.ov-issue-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  text-decoration: none;
}
.ov-issue-link:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-default);
}
/* the mutes line: a bare fact, one section rhythm under the section
 * before it (TorSection's 16px, no rule: it is a line, not a section) */
.ov-mutes {
  margin: var(--tor-space-4) 0 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
/* R3/R4 (the code pre-review): the run links are INLINE-BLOCK — a
 * wrapped inline link's .tor-hit band spans the union of its fragments
 * (under the error card's Copy button through the 8px seam: the later
 * sibling's band won 3.6px of the link's floor at 390/820), and a
 * hyphen-wrapped fragment pair put the box's centre between fragments
 * (the probe read 0). One box per link: the band matches the visible
 * link, and at a coarse pointer the box itself stands at the 44px floor
 * (the rail's Created from measured 26-28 tall) */
.ov-link.ov-mono {
  display: inline-block;
}
@media (pointer: coarse) {
  .ov-link.ov-mono {
    min-height: 44px;
  }
  /* openspec fix-touch-floors-rest, lot 6: the test's link in Created from and
   * Last found is a 44px box too, as its neighbour the run link (it wrapped
   * to two lines and the run link's box took 3 of its points) */
  .ov-link.ov-case {
    display: inline-block;
    min-height: 44px;
  }
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the issue chip lets its band through; its label does the clipping */
  .ov-issue-link {
    overflow: visible;
  }
  /* wrapped chips stand one floor apart: a 4 px gap let each band take
   * the lowest 6 px of the chip under it (the fix round, D-3) */
  .ov-issues {
    row-gap: var(--tor-space-6);
  }
  .ov-issue-label {
    min-width: 0;
    overflow: hidden;
  }
}
</style>
