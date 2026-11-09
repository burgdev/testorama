<script setup lang="ts">
/**
 * SignatureTab (DETAIL V2 §3.2, F4): the Signature surface, a tab —
 * never a dialog (Q10: the owner's word). Read first, then compare,
 * then change:
 *
 *   A. Matching on — the precedence law in one sentence
 *   B. the signature lines — status, message, BOTH trace windows
 *      (entry + root-cause), each tagged [matching key] / [info only]
 *      in text plus glyph; the "⋯ N frames between" gap note when
 *      computable from the raw sample; hover/focus a window line
 *      highlights its raw line in D
 *   C. the fingerprint inputs — every input of the hash, the FULL
 *      hash with Copy (never a tooltip), the generated regexes
 *   D. the raw sample — the message via the report's TracebackView
 *      (assertOnly) plus the trace as line-addressable mono rows,
 *      collapsed, "Show all"
 *   E. same root cause — the fast-merge surface; until the
 *      fingerprint round's backend lands (V2-B1) it renders its honest
 *      placeholder, and a suggestion's candidate defect renders as the
 *      one real row (Merge into this defect = confirm as merge)
 *   F. the pattern override — the moved Pattern tab (A8/A9 unchanged:
 *      the always-on editor, the split pin, MergeDefects)
 *
 * SignaturePopover retires into this tab; nothing here is readable
 * only in a tooltip (the v2 copy law).
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { DefectOccurrenceView, ResultDetail } from '@/api/types'
import { relTime } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
import TracebackView from '@/components/report/TracebackView.vue'
import { fetchResultDoc } from '@/components/report/resultDoc'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import { takeSplitHandoff } from '@/components/defects/compare/splitHandoff'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import type { DefectOccurrence } from '@/api/types'
import {
  generatePatterns,
  type RootCauseGroupView,
  type SignatureDefect,
  type SignaturePattern,
  type SignatureSuggestion,
} from '@/components/defects/signature'

const props = defineProps<{
  project: string
  /** exactly one of the two subjects is set (the view's subject union) */
  defect?: SignatureDefect | null
  suggestion?: SignatureSuggestion | null
  occurrences: DefectOccurrence[]
  /** the merge target picker's feed (the registry rows, section F) */
  mergeCandidates: SignatureDefect[]
  openSuggestions: SignatureSuggestion[]
  /** the pre-merged pattern a "Broaden pattern" toast handed over */
  prefill?: SignaturePattern | null
  /** the shared-by-root-cause group (the fingerprint-scope lane's
   *  feed): the section E rows + the fast-merge verb */
  rootCauseGroup?: RootCauseGroupView | null
  /** a root-cause fast merge is in flight */
  fastMerging?: boolean
  /** the `e` key's counter: each bump focuses the editor */
  openHint: number
  /** opens MergeDefects (the `m` key / the overflow's Merge…) */
  mergeHint: number
}>()

const emit = defineEmits<{
  changed: []
  'prefill-consumed': []
  'review-queue': []
  /** a suggestion's one real root-cause row: confirm as merge */
  'confirm-merge': []
  /** fast merge armed: merge every listed root-cause twin into THIS
   *  defect (the atomic endpoint, one call per twin — the view owns it) */
  'fast-merge': [memberIds: string[]]
}>()

const toast = useToastStore()
const auth = useAuthStore()

const isDefect = computed(() => !!props.defect)
const sig = computed(() => props.defect?.signature ?? props.suggestion?.signature ?? null)
const generated = computed(
  () =>
    props.defect?.generatedPattern ??
    (props.suggestion?.signature ? generatePatterns(props.suggestion.signature) : null),
)

// --- A. the matching-on sentence -------------------------------------------

const matchingSentence = computed(() => {
  const ov = props.defect?.patternOverride
  if (props.defect && props.defect.matchSource === 'override')
    return `Matches on a pattern override${ov?.updatedBy ? ` by ${ov.updatedBy}` : ''}${ov?.updatedAt ? `, ${relTime(ov.updatedAt)}` : ''}. Overrides match first; the computed fingerprint below is unclaimed.`
  const subject = props.defect ? 'defect' : 'suggestion'
  return `Matches on its computed fingerprint: status, the first message line, and the top ${sig.value?.trace?.length ?? 0} trace frames. Anchor: top (the project default). Confirming this ${subject} keeps that claim.`
})

// --- B. the signature lines + both windows -----------------------------------

/** normalized lines shown in the mono block (the hashed truth) */
const messageLines = computed(() => sig.value?.message ?? [])
const entryFrames = computed(() => sig.value?.trace ?? [])

/** raw frames parsed from the raw sample's trace (loose heuristic:
 *  a line carrying a file:line shape; never a guess when the trace is
 *  absent) */
function parseFrames(trace: string): string[] {
  return trace
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l.length > 0 && /:\d+/.test(l))
}

/** the root-cause window: the STORED bottom-anchored raise chain when
 *  the wire carries it (the fingerprint-scope round), else the raw
 *  sample's last 3 frame-shaped lines (the honest degrade for subjects
 *  predating the column) */
const rootCauseFrames = computed(() => {
  const stored = sig.value?.rootCause
  if (stored?.length) return stored
  const frames = parseFrames(rawTrace.value)
  return frames.slice(-3)
})

/** the frames-between count, computable only when both windows sit in
 *  the same raw frame list (the v2 law: omitted, never guessed) */
const framesBetween = computed(() => {
  const frames = parseFrames(rawTrace.value)
  const entry = entryFrames.value.length
  const root = rootCauseFrames.value.length
  if (!frames.length || !entry || !root) return null
  const gap = frames.length - entry - root
  return gap > 0 ? gap : null
})

/** hover/focus link (B → D): the hovered window line's file:line
 *  prefix locates its raw line (matched by substring, never guessed) */
const hoveredFrame = ref('')

function frameKey(line: string): string {
  const m = /^(\S+:\d+)/.exec(line.trim())
  return m ? m[1]! : ''
}

function rawIndexOf(frame: string): number {
  const key = frameKey(frame)
  if (!key) return -1
  return rawTraceLines.value.findIndex((l) => l.includes(key))
}

function onFrameHover(line: string, on: boolean) {
  hoveredFrame.value = on ? line : hoveredFrame.value === line ? '' : ''
}

function rawLineHighlighted(i: number, line: string): boolean {
  if (!hoveredFrame.value) return false
  const key = frameKey(hoveredFrame.value)
  return !!key && i === rawIndexOf(hoveredFrame.value) && line.includes(key)
}

// --- C. the fingerprint inputs ------------------------------------------------

const fingerprint = computed(() => props.defect?.fingerprint ?? props.suggestion?.fingerprint ?? '')

const anchorLabel = computed(() => {
  const n = entryFrames.value.length
  return `top ${n} frame${n === 1 ? '' : 's'} (the project default)`
})

/** the maintainer note (v2 §3.2 C footer): shown to project maintainers
 *  only — the auth profile's whoami rows carry the roles */
const isMaintainer = computed(() => {
  const p = auth.profile?.projects?.find((x) => x.project === props.project)
  return !!p?.roles?.some((r) => r === 'maintainer' || r === 'admin')
})

async function copy(value: string, what: string) {
  try {
    await navigator.clipboard.writeText(value)
    toast.success(`${what} copied.`)
  } catch {
    toast.info('Copy is unavailable in this context.')
  }
}

// --- D. the raw sample ----------------------------------------------------------

const rawMessage = computed(
  () => props.defect?.message ?? props.suggestion?.sampleMessage ?? '',
)
const rawTrace = computed(() => {
  const fromDoc = doc.value?.error?.trace
  return props.suggestion?.sampleTrace ?? (isDefect.value ? (fromDoc ?? '') : '')
})
const rawTraceLines = computed(() =>
  rawTrace.value
    .split('\n')
    .map((l) => l)
    .filter((l, i, arr) => l.trim().length > 0 || (i > 0 && i < arr.length - 1)),
)

/** the newest occurrence's document feeds the defect's raw sample */
const doc = ref<ResultDetail | null>(null)
const docLoading = ref(false)
let dseq = 0

watch(
  () => [props.project, props.defect?.id] as const,
  async ([, id]) => {
    doc.value = null
    if (!id) return
    const mySeq = ++dseq
    try {
      const res = await api<{ data: DefectOccurrenceView[] }>(
        `/api/v1/projects/${props.project}/defects/${id}/occurrences`,
        { params: { order: 'desc', limit: 1 } },
      )
      const r = res.data[0]
      if (!r || mySeq !== dseq) return
      docLoading.value = true
      const loaded = await fetchResultDoc(props.project, r.testrunId, r.resultId)
      if (mySeq === dseq) doc.value = loaded
    } catch {
      /* the raw sample degrades to the stored message */
    } finally {
      if (mySeq === dseq) docLoading.value = false
    }
  },
  { immediate: true },
)

const showAllRaw = ref(false)
const RAW_COLLAPSE = 12
const rawShown = computed(() =>
  showAllRaw.value ? rawTraceLines.value : rawTraceLines.value.slice(0, RAW_COLLAPSE),
)

// --- E. same root cause: the REAL sibling feed (the fingerprint-scope
//     lane's rootCauseGroup) + the fast merge (T2, consequence first) --------

const rootCauseTwins = computed(() => props.rootCauseGroup?.defects ?? [])

/** the armed merge set ('' = unarmed): row picks, checkbox selections,
 *  or the whole list — all through the same two-step confirm */
const armMergeIds = ref<string[]>([])
const selectedSiblings = ref<Set<string>>(new Set())

function armMergeRow(id: string) {
  armMergeIds.value = [id]
}

function armMergeAll() {
  armMergeIds.value = rootCauseTwins.value.map((m) => m.id)
}

function armMergeSelected() {
  const ids = [...selectedSiblings.value]
  if (ids.length) armMergeIds.value = ids
}

function toggleSibling(id: string) {
  const next = new Set(selectedSiblings.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedSiblings.value = next
}

function fireFastMerge() {
  const ids = armMergeIds.value
  armMergeIds.value = []
  selectedSiblings.value = new Set()
  if (ids.length) emit('fast-merge', ids)
}

/** the confirm's consequence sentence (the house pattern: consequence
 *  first, specific numbers) */
const mergeConsequence = computed(() => {
  const n = armMergeIds.value.length
  const target = props.defect?.title ?? 'this defect'
  return [
    `Merge ${n === 1 ? `"${rootCauseTwins.value.find((m) => m.id === armMergeIds.value[0])?.title ?? 'this defect'}"` : `${n} defects`} into "${target}".`,
    '• Each stops matching; its occurrences re-attach here (or re-enter triage when no single pattern covers both shapes honestly).',
    '• This defect\u2019s pattern broadens to keep them attached.',
  ]
})

/** a suggestion's one real row: the pinned merge candidate (confirm as
 *  merge into that defect). The sibling LIST itself needs its
 *  suggestion twin (V2-B1's second half). */
const candidate = computed(() => {
  const s = props.suggestion
  if (!s || s.kind !== 'fingerprint' || s.confidence !== 'medium' || !s.defectId) return null
  return { id: s.defectId }
})

// --- F. the pattern override (the moved Pattern tab, defects only) -----------------

const nudgeMerge = ref(0)

const splitPins = ref<DefectOccurrence[]>([])

watch(
  () => props.defect?.id,
  (id) => {
    if (!id) {
      splitPins.value = []
      return
    }
    const h = takeSplitHandoff(id)
    splitPins.value = h ? [...h.occurrences] : []
  },
  { immediate: true },
)

function removeSplitPin(rid: string) {
  splitPins.value = splitPins.value.filter((o) => o.resultId !== rid)
}

const splitPhrase = computed(
  () => `${splitPins.value.length} occurrence${splitPins.value.length === 1 ? '' : 's'} pinned for split`,
)
</script>

<template>
  <div
    class="sig"
    data-testid="signature-tab"
  >
    <!-- ══ A. Matching on ══ -->
    <section
      class="s-sec"
      aria-label="Matching on"
      data-testid="signature-matching"
    >
      <h3 class="s-h">
        Matching on
      </h3>
      <p class="s-sentence">
        {{ matchingSentence }}
      </p>
    </section>

    <template v-if="sig">
      <!-- ══ B. the signature lines: both windows, both tags ══ -->
      <section
        class="s-sec"
        aria-label="The signature lines"
        data-testid="signature-lines"
      >
        <h3 class="s-h">
          The signature lines
        </h3>
        <div class="s-mono-block">
          <div class="s-line">
            <span class="s-num" />
            <span class="s-key">status</span>
            <span class="s-val">{{ sig.status || '(none)' }}</span>
          </div>
          <div
            v-for="(l, i) in messageLines"
            :key="'m' + i"
            class="s-line"
          >
            <span class="s-num tor-nums">{{ i + 1 }}</span>
            <span class="s-key">{{ i === 0 ? 'message' : ' ' }}</span>
            <span class="s-val">{{ l }}</span>
          </div>

          <!-- the ENTRY window: what the fingerprint hashes (top-anchored
               today) -->
          <div class="s-window">
            <div class="s-window-head">
              <span class="s-window-label">Entry window · top {{ entryFrames.length }} frames</span>
              <span
                class="s-tag key"
                data-testid="signature-window-tag-entry"
              ><TorIcon
                name="key"
                :size="11"
              /> matching key</span>
            </div>
            <div
              v-for="(l, i) in entryFrames"
              :key="'e' + i"
              class="s-line frame"
              :class="{ lit: hoveredFrame === l }"
              tabindex="0"
              @mouseenter="onFrameHover(l, true)"
              @mouseleave="onFrameHover(l, false)"
              @focus="onFrameHover(l, true)"
              @blur="onFrameHover(l, false)"
            >
              <span class="s-num tor-nums">{{ i + 1 }}</span>
              <span class="s-val">{{ l }}</span>
            </div>
            <p
              v-if="framesBetween !== null"
              class="s-gap tor-nums"
            >
              ⋯ {{ framesBetween }} frame{{ framesBetween === 1 ? '' : 's' }} between (in the raw trace below)
            </p>
          </div>

          <!-- the ROOT-CAUSE window: shown, never the matching key -->
          <div
            v-if="rootCauseFrames.length"
            class="s-window"
          >
            <div class="s-window-head">
              <span class="s-window-label">Root-cause window · bottom {{ rootCauseFrames.length }} frames</span>
              <span
                class="s-tag info"
                data-testid="signature-window-tag-root"
              ><TorIcon
                name="info"
                :size="11"
              /> info only</span>
            </div>
            <div
              v-for="(l, i) in rootCauseFrames"
              :key="'r' + i"
              class="s-line frame"
              :class="{ lit: hoveredFrame === l }"
              tabindex="0"
              @mouseenter="onFrameHover(l, true)"
              @mouseleave="onFrameHover(l, false)"
              @focus="onFrameHover(l, true)"
              @blur="onFrameHover(l, false)"
            >
              <span class="s-num tor-nums">{{ i + 1 }}</span>
              <span class="s-val">{{ l }}</span>
            </div>
            <p class="s-note">
              Root-cause window (the raise chain, bottom-anchored): info only, not the matching key.
            </p>
          </div>
          <p
            v-else
            class="s-note"
          >
            No raw trace to derive a root-cause window from: it arrives with the raw sample below.
          </p>
        </div>
      </section>

      <!-- ══ C. the fingerprint inputs ══ -->
      <section
        class="s-sec"
        aria-label="Fingerprint inputs"
        data-testid="signature-inputs"
      >
        <h3 class="s-h">
          Fingerprint inputs
        </h3>
        <dl class="s-dl">
          <div>
            <dt>Formula</dt>
            <dd>status + message + trace window (test case not included)</dd>
          </div>
          <div>
            <dt>Status</dt>
            <dd class="tor-mono">
              {{ sig.status || '(none)' }}
            </dd>
          </div>
          <div>
            <dt>Message lines</dt>
            <dd class="tor-nums">
              {{ messageLines.length }}
            </dd>
          </div>
          <div>
            <dt>Trace frames</dt>
            <dd class="tor-nums">
              {{ entryFrames.length }}, deduped surviving frames, vendor frames excluded
            </dd>
          </div>
          <div>
            <dt>Anchor</dt>
            <dd>{{ anchorLabel }}</dd>
          </div>
          <div>
            <dt>Normalization</dt>
            <dd class="tor-mono s-wrap">
              &lt;n&gt; &lt;uuid&gt; &lt;ts&gt; &lt;hex&gt; &lt;dur&gt; collapse before hashing, so the same failure matches under fresh noise
            </dd>
          </div>
          <div v-if="fingerprint">
            <dt>Fingerprint</dt>
            <dd class="s-hash-row">
              <code class="tor-mono s-wrap">{{ fingerprint }}</code>
              <button
                class="s-copy"
                type="button"
                data-testid="signature-copy-fingerprint"
                @click="copy(fingerprint, 'Fingerprint')"
              >
                Copy
              </button>
            </dd>
          </div>
          <template v-if="generated">
            <div v-if="generated.message">
              <dt>Message regex</dt>
              <dd class="s-hash-row">
                <code class="tor-mono s-wrap">{{ generated.message }}</code>
                <button
                  class="s-copy"
                  type="button"
                  data-testid="signature-copy-message-re"
                  @click="copy(generated.message, 'Message regex')"
                >
                  Copy
                </button>
              </dd>
            </div>
            <div v-if="generated.trace">
              <dt>Trace regex</dt>
              <dd class="s-hash-row">
                <code class="tor-mono s-wrap">{{ generated.trace }}</code>
                <button
                  class="s-copy"
                  type="button"
                  data-testid="signature-copy-trace-re"
                  @click="copy(generated.trace, 'Trace regex')"
                >
                  Copy
                </button>
              </dd>
            </div>
          </template>
        </dl>
        <p
          v-if="isMaintainer"
          class="s-note"
        >
          Change the anchor or test case scoping in Project settings › Triage. A change needs
          testorama admin fingerprint-recompute.
        </p>
      </section>

      <!-- ══ D. the raw sample ══ -->
      <section
        class="s-sec"
        aria-label="Raw sample"
        data-testid="signature-raw"
      >
        <h3 class="s-h">
          Raw sample
        </h3>
        <p
          v-if="!rawMessage && !rawTraceLines.length"
          class="s-note"
        >
          No sample retained: this subject predates signature transparency.
        </p>
        <template v-else>
          <TracebackView
            v-if="rawMessage"
            :message="rawMessage"
            variant="block"
            assert-only
            testid="signature-raw-message"
          />
          <div
            v-if="rawTraceLines.length"
            class="s-raw-block"
            data-testid="signature-raw-trace"
          >
            <div
              v-for="(l, i) in rawShown"
              :key="i"
              class="s-line raw"
              :class="{ lit: rawLineHighlighted(i, l) }"
            >
              <span class="s-num tor-nums">{{ i + 1 }}</span>
              <span class="s-val">{{ l }}</span>
            </div>
            <button
              v-if="rawTraceLines.length > RAW_COLLAPSE"
              class="s-copy"
              type="button"
              data-testid="signature-raw-show-all"
              @click="showAllRaw = !showAllRaw"
            >
              {{ showAllRaw ? 'Show less' : `Show all (${rawTraceLines.length} lines)` }}
            </button>
          </div>
        </template>
      </section>
    </template>
    <p
      v-else
      class="s-note"
    >
      No stored signature: this subject was recorded before signature
      transparency, or carries no failure text.
    </p>

    <!-- ══ E. same root cause: the REAL sibling feed when the wire has
         it, the honest placeholder when it does not ══ -->
    <section
      class="s-sec"
      aria-label="Same root cause"
      data-testid="signature-root-cause"
    >
      <h3 class="s-h">
        Same root cause<template v-if="rootCauseTwins.length">
          ({{ rootCauseGroup?.defectTotal ?? rootCauseTwins.length }})
        </template>
      </h3>
      <template v-if="isDefect && rootCauseTwins.length">
        <p class="s-note">
          These failures share the root-cause window but differ in the entry window or message,
          so they matched as separate defects.
        </p>
        <p
          v-if="rootCauseGroup?.openSuggestions"
          class="s-note tor-nums"
          data-testid="root-cause-twins"
        >
          {{ rootCauseGroup.openSuggestions }} open suggestion{{ rootCauseGroup.openSuggestions === 1 ? '' : 's' }}
          {{ rootCauseGroup.openSuggestions === 1 ? 'rides' : 'ride' }} the same chain
          ({{ rootCauseGroup.openSuggestionOccurrences }} occurrence{{ rootCauseGroup.openSuggestionOccurrences === 1 ? '' : 's' }}).
        </p>
        <ul class="s-twins">
          <li
            v-for="m in rootCauseTwins"
            :key="m.id"
            class="s-twin"
            :data-testid="`root-cause-row-${m.id}`"
          >
            <input
              type="checkbox"
              class="s-twin-check"
              :checked="selectedSiblings.has(m.id)"
              :aria-label="`Select ${m.title} for merge`"
              @change="toggleSibling(m.id)"
            >
            <span class="s-twin-main">
              <span class="s-twin-line1">
                <DefectStatusGlyph :status="m.state" />
                <span class="s-twin-title">{{ m.title }}</span>
              </span>
              <span class="s-twin-line2 tor-nums">{{ m.occurrences }}× · {{ m.caseCount }} test case{{ m.caseCount === 1 ? '' : 's' }}</span>
            </span>
            <button
              class="s-verb"
              type="button"
              :disabled="fastMerging"
              :data-testid="`root-cause-merge-here-${m.id}`"
              @click="armMergeRow(m.id)"
            >
              Merge here
            </button>
          </li>
        </ul>
        <div class="s-twin-bar">
          <button
            class="s-verb"
            type="button"
            :disabled="fastMerging"
            data-testid="root-cause-fast-merge"
            @click="armMergeAll"
          >
            Merge {{ rootCauseTwins.length }} into this defect
          </button>
          <button
            v-if="selectedSiblings.size"
            class="s-verb"
            type="button"
            :disabled="fastMerging"
            data-testid="root-cause-merge-selected"
            @click="armMergeSelected"
          >
            Merge selected here ({{ selectedSiblings.size }})
          </button>
        </div>
        <!-- the T2 confirm: consequence first, one verb, no undo -->
        <div
          v-if="armMergeIds.length"
          class="s-confirm"
          data-testid="root-cause-fast-merge-confirm"
        >
          <p
            v-for="(line, i) in mergeConsequence"
            :key="i"
            class="s-confirm-line"
          >
            {{ line }}
          </p>
          <div class="s-confirm-row">
            <button
              class="s-verb primary"
              type="button"
              :disabled="fastMerging"
              data-testid="root-cause-fast-merge-go"
              @click="fireFastMerge"
            >
              {{ fastMerging ? 'Merging…' : 'Merge them' }}
            </button>
            <button
              class="s-verb"
              type="button"
              data-testid="root-cause-fast-merge-cancel"
              @click="armMergeIds = []"
            >
              Cancel
            </button>
          </div>
        </div>
      </template>
      <template v-else-if="!isDefect && candidate">
        <p class="s-note">
          These failures share the root-cause window but differ in the entry window or message,
          so they matched as separate defects.
        </p>
        <ul class="s-rows">
          <li data-testid="signature-root-candidate">
            <span class="s-row-main">
              <span class="tor-mono">{{ candidate.id.slice(0, 14) }}</span>
              <span class="s-row-meta tor-nums">the pinned merge candidate</span>
            </span>
            <button
              class="s-verb"
              type="button"
              data-testid="signature-merge-into-candidate"
              @click="emit('confirm-merge')"
            >
              Merge into this defect
            </button>
          </li>
        </ul>
      </template>
      <p
        v-else
        class="s-note"
        data-testid="signature-root-placeholder"
      >
        Root-cause matching arrives with the fingerprint round.
      </p>
    </section>

    <!-- ══ F. the pattern override (defects only; the moved Pattern tab) ══ -->
    <div
      v-if="isDefect && defect"
      class="s-sec"
      data-testid="defect-pattern"
    >
      <h3 class="s-h">
        <span
          class="s-chip"
          :class="{ ovr: defect.matchSource === 'override' }"
          data-testid="pattern-source-chip"
          :title="defect.matchSource === 'override'
            ? 'Human pattern override: overrides match first, computed fingerprints after; the abandoned fingerprint is unclaimed'
            : 'Computed fingerprint matching: message + trace normalized-identical'"
        >{{ defect.matchSource === 'override' ? 'override' : 'computed' }}</span>
        Pattern override
      </h3>
      <!-- the compare rail's split handoff, taken on mount: the
           occurrences the triager wants SPLIT OFF, in sight until saved
           or removed — never a silent prefill -->
      <div
        v-if="splitPins.length"
        class="s-split"
        data-testid="split-pin-strip"
      >
        <div class="s-split-head">
          <span
            class="s-split-n tor-nums"
            data-testid="split-pin-count"
          >{{ splitPhrase }}</span>
          <span class="s-split-sub">from the compare view</span>
        </div>
        <ul class="s-split-rows">
          <li
            v-for="o in splitPins"
            :key="o.resultId"
            :data-testid="`split-pin-rid-${o.resultId}`"
            :title="o.resultId"
          >
            <span class="s-split-rid tor-mono">{{ o.resultId.slice(0, 8) }}</span>
            <button
              class="s-split-x"
              type="button"
              :data-testid="`split-pin-remove-${o.resultId}`"
              :aria-label="`Remove ${o.resultId.slice(0, 8)} from the split set`"
              title="Remove from the split set"
              @click="removeSplitPin(o.resultId)"
            >
              <TorIcon
                name="x"
                :size="12"
              />
            </button>
          </li>
        </ul>
        <p class="s-split-hint">
          Narrow the pattern until these stop matching: they lead the
          preview below, and each goes back to the Queue on save.
        </p>
      </div>
      <PatternEditor
        :project="project"
        :defect="defect"
        :occurrences="occurrences"
        :open-suggestions="openSuggestions"
        :prefill="prefill"
        :split-occurrences="splitPins"
        :open-hint="openHint"
        @changed="emit('changed')"
        @prefill-consumed="emit('prefill-consumed')"
        @review-queue="emit('review-queue')"
        @open-merge="nudgeMerge++"
      />
      <MergeDefects
        :project="project"
        :defect="defect"
        :candidates="mergeCandidates"
        :open-hint="mergeHint + nudgeMerge"
        @merged="emit('changed')"
      />
    </div>
  </div>
</template>

<style scoped>
.sig {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  padding-bottom: var(--tor-space-4);
  min-width: 0;
}
.s-sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.s-h {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.s-sentence {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
.s-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
/* the mono block: line-numbered gutter, wrapping, never clipped */
.s-mono-block,
.s-raw-block {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  overflow-x: auto;
}
.s-line {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  min-width: 0;
}
.s-line .s-val {
  overflow-wrap: anywhere;
  min-width: 0;
}
.s-num {
  flex: none;
  width: 3ch;
  text-align: right;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  user-select: none;
}
.s-key {
  flex: none;
  color: var(--color-text-secondary);
}
/* the windows: tags are text + glyph, never color alone */
.s-window {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: var(--tor-space-2);
  padding-top: var(--tor-space-2);
  border-top: 1px dashed var(--color-border-default);
}
.s-window-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.s-window-label {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: none;
}
.s-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-2xs);
}
.s-tag.key {
  border: 1px solid var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.s-tag.info {
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
}
/* a window line: focusable (the hover/focus link into D), the lit
   state is an opacity tint, 120ms, never a layout change */
.s-line.frame {
  border-radius: var(--tor-radius-control);
  padding: 0 var(--tor-space-1);
  cursor: default;
}
.s-line.frame.lit,
.s-line.raw.lit {
  background: var(--color-accent-bg-subtle);
  transition: background-color 120ms cubic-bezier(0.25, 1, 0.5, 1);
}
.s-line.frame:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.s-gap {
  margin: 2px 0 0 calc(3ch + var(--tor-space-2));
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
}
/* the inputs dl */
.s-dl {
  margin: 0;
  display: grid;
  grid-template-columns: minmax(120px, max-content) minmax(0, 1fr);
  gap: var(--tor-space-1) var(--tor-space-3);
}
.s-dl dt {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  padding-top: 2px;
}
.s-dl dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  min-width: 0;
}
.s-wrap {
  overflow-wrap: anywhere;
}
.s-hash-row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  min-width: 0;
}
.s-hash-row code {
  flex: 1;
  min-width: 0;
  color: var(--color-text-secondary);
}
.s-copy {
  flex: none;
  height: 22px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  white-space: nowrap;
}
.s-copy:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.s-copy:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* section E rows */
.s-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.s-rows li {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) 0;
  border-bottom: 1px solid var(--color-border-subtle);
  flex-wrap: wrap;
}
.s-rows li:last-child {
  border-bottom: 0;
}
/* the sibling list: the two-line registry grammar */
.s-twins {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.s-twin {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  min-width: 0;
}
.s-twin:hover {
  background: var(--color-control-bg-hover);
}
.s-twin-check {
  flex: none;
  accent-color: var(--color-intent-primary-bg);
}
.s-twin-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}
.s-twin-line1 {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.s-twin-title {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
.s-twin-line2 {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.s-twin-bar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  padding-top: var(--tor-space-2);
}
/* the T2 inline confirm: consequence first, amber data-mark frame */
.s-confirm {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
}
.s-confirm-line {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.s-confirm-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.s-verb.primary {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.s-row-main {
  display: inline-flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  min-width: 0;
  flex: 1;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.s-row-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.s-verb {
  flex: none;
  height: 26px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.s-verb:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.s-verb:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* section F */
.s-chip {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  text-transform: none;
  letter-spacing: 0;
  white-space: nowrap;
}
.s-chip.ovr {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* the pinned-for-split strip (the seam's consume side) */
.s-split {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.s-split-head {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.s-split-n {
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  font-weight: 600;
}
.s-split-sub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.s-split-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.s-split-rows li {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 4px 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  font-size: var(--tor-text-2xs);
}
.s-split-rid {
  color: var(--color-text-secondary);
  letter-spacing: 0.02em;
}
.s-split-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.s-split-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.s-split-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.s-split-hint {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
</style>
