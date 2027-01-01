<script setup lang="ts">
/**
 * SignatureTab (DETAIL V2 §3.2 F4 → V3-C, DESIGN-DETAIL-V3 §4): the
 * compacted Signature surface. Read first, then compare, then change —
 * in FOUR sections plus a disclosure (the ~1400px scroll the owner hit
 * folds to about 420px; nothing is lost, it is folded):
 *
 *   1. Matching on   the precedence law in ONE sentence + the source
 *                    chip (computed / override) and the anchor words
 *   2. Matching key  the ONE Labels grid (key column 140px, value
 *                    right, 4px row gaps — R12): status, message, the
 *                    entry frames (the [matching key] tag sits in the
 *                    KEY column under the key word), the root-cause
 *                    window ([info only] tag, its title carries the
 *                    law sentence), the full fingerprint with Copy,
 *                    and the noise-removed row. The old "signature
 *                    lines" + "fingerprint inputs" sections merged
 *                    here; formula/message-lines/trace-frames counts
 *                    folded into the Matching-on sentence.
 *   3. Sample        ONE error renderer: the report's ResultErrorBlock
 *                    (V3 §2, ask 2: "exactly the same traceback
 *                    component, no different style"). The in-house
 *                    line list, its collapse law and the hover-link
 *                    are deleted by design.
 *   4. Same root cause  36px tree rows (state icon, title, N×, Merge
 *                    here revealed on hover/focus); the checkbox bar
 *                    appears only once a row is checked.
 *   5. Pattern override  a DISCLOSURE, closed by default (Q4, the
 *                    owner's scroll complaint outranks ratified A8
 *                    "always-on"): opens on `e`, a Broaden-pattern
 *                    prefill, a compare split handoff, or the merge
 *                    picker; the open state persists per session.
 *                    When open, the full A8/A9 editor renders
 *                    unchanged, with the generated regexes (the
 *                    editor's starting point) above it.
 *
 * Nothing here is readable only in a tooltip (the v2 copy law): the
 * fingerprint and both windows render in full.
 */
import { computed, ref, watch } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import { api } from '@/api/client'
import type { DefectOccurrenceView, ResultDetail } from '@/api/types'
import { relTime } from '@/lib/format'
import { shortId } from '@/lib/entityId'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import { fetchResultDoc } from '@/components/report/resultDoc'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import { takeSplitHandoff } from '@/components/defects/compare/splitHandoff'
import DefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'
import type { DefectOccurrence } from '@/api/types'
import {
  generatePatterns,
  type DraftPatternState,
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
   *  feed): the section 4 rows + the fast-merge verb */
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
  /** draft mode (add-confirm-with-pattern): the suggestion editor's
   *  live answer, relayed to the confirm sites */
  'draft-change': [state: DraftPatternState]
}>()

const auth = useAuthStore()

const isDefect = computed(() => !!props.defect)
const toastStore = useToastStore()

// --- the fingerprint registry (openspec fix-suggestion-lifecycle S5):
//     the defect's CLAIMED shapes beside its own: every claim a
//     confirm-into, a message-tier merge or a defect merge wrote, with
//     the remove verb (the split: the claim dies, the shape's
//     occurrences re-enter triage, a future failure asks again) ------
interface FingerprintClaimRow {
  fingerprint: string
  defectId: string
  source: string
  createdBy: string
  createdAt: number
  seedResultId?: string
  sampleMessage?: string
  own?: boolean
}
const claims = ref<FingerprintClaimRow[]>([])
const claimsLoading = ref(false)
const removeArmedFp = ref('')
const removingFp = ref(false)

async function loadClaims() {
  if (!props.defect) return
  claimsLoading.value = true
  try {
    const res = await api<{ data: FingerprintClaimRow[] }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/defects/${encodeURIComponent(props.defect.id)}/fingerprints`,
    )
    claims.value = res.data ?? []
  } catch {
    claims.value = [] // the registry is additive context; a failed read keeps the tab quiet
  } finally {
    claimsLoading.value = false
  }
}
watch(() => props.defect?.id, () => void loadClaims(), { immediate: true })

const claimedShapes = computed(() => claims.value.filter((c) => !c.own))

const sourceLabel: Record<string, string> = {
  'confirm-into': 'confirmed into this defect',
  'merge-candidate': 'merged by message',
  'defect-merge': 'merged in a defect merge',
}

/** the claim's human-readable name: the seed failure's first line;
 *  the 64-char hash is metadata for the title attribute, never the
 *  primary text (the UX review's P1-8) */
function claimName(c: FingerprintClaimRow): string {
  return c.sampleMessage || `shape ${c.fingerprint.slice(0, 12)}…`
}

/** the claim's full provenance line for the title attribute */
function claimTitle(c: FingerprintClaimRow): string {
  const bits = [c.fingerprint]
  if (c.seedResultId) bits.push(`from result ${c.seedResultId}`)
  return bits.join(' · ')
}

/** the split's consequence, in the strip's two-bullet grammar */
function removeCopy(): string[] {
  return [
    '• The defect keeps the occurrences already attached; the shape\'s next failures stop routing here and ask again in the queue.',
    '• The defect\'s own pattern and fingerprint are untouched - edit those on the Signature tab instead.',
  ]
}

async function removeClaim(c: FingerprintClaimRow) {
  if (removingFp.value || !props.defect) return
  removingFp.value = true
  try {
    await api(
      `/api/v1/projects/${encodeURIComponent(props.project)}/defects/${encodeURIComponent(props.defect.id)}/fingerprints/${encodeURIComponent(c.fingerprint)}`,
      { method: 'DELETE', body: {} },
    )
    toastStore.success('Claim removed: the shape splits back into triage.')
    removeArmedFp.value = ''
    emit('changed')
    await loadClaims()
  } catch (err) {
    toastStore.error(`Claim not removed: ${(err as Error).message}`)
  } finally {
    removingFp.value = false
  }
}
const sig = computed(() => props.defect?.signature ?? props.suggestion?.signature ?? null)
const generated = computed(
  () =>
    props.defect?.generatedPattern ??
    (props.suggestion?.signature ? generatePatterns(props.suggestion.signature) : null),
)

/** the root-cause law, stated once here and carried as the [info only]
 *  tag's title (V3 §4.2: the explainer sentence folds, never dies) */
const ROOT_CAUSE_LAW =
  'Root-cause window (the raise chain, bottom-anchored): info only, not the matching key.'

// --- 1. Matching on: one sentence + the source chip -----------------------------

/** the source chip: human pattern / computed (the precedence at a
 *  glance; the wire's 'override' value is the old model's word — the
 *  reader sees what it means, never the migration's vocabulary) */
const matchSource = computed(() =>
  props.defect && props.defect.matchSource === 'override' ? 'human pattern' : 'computed',
)

const matchingSentence = computed(() => {
  const n = entryFrames.value.length
  const frames = n ? `the top ${n} trace frame${n === 1 ? '' : 's'}` : 'no trace frames'
  const ov = props.defect?.patternOverride
  if (props.defect && props.defect.matchSource === 'override')
    return `Matches on a human pattern${ov?.updatedBy ? ` by ${ov.updatedBy}` : ''}${ov?.updatedAt ? `, ${relTime(ov.updatedAt)}` : ''}. It matches before computed signatures; the signature it replaced stays free.`
  const subject = props.defect ? 'defect' : 'suggestion'
  return `Status, the first message line and ${frames}. Anchor: top (the project default). Test case not included. Confirming this ${subject} keeps that claim.`
})

// --- 2. Matching key: the ONE Labels grid (R12) ----------------------------------

/** the stored, normalized lines (the hashed truth) */
const messageLines = computed(() => sig.value?.message ?? [])
const entryFrames = computed(() => sig.value?.trace ?? [])

/** raw frames parsed from the sample's trace (loose heuristic: a line
 *  carrying a file:line shape; never a guess when the trace is absent) */
function parseFrames(trace: string): string[] {
  return trace
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l.length > 0 && /:\d+/.test(l))
}

/** the root-cause window: the STORED bottom-anchored raise chain when
 *  the wire carries it (the fingerprint-scope round), else the sample's
 *  last 3 frame-shaped lines (the honest degrade for subjects
 *  predating the column) */
const rootCauseFrames = computed(() => {
  const stored = sig.value?.rootCause
  if (stored?.length) return stored
  const frames = parseFrames(rawTrace.value)
  return frames.slice(-3)
})

/** the frames-between count, computable only when the entry window
 *  sits in the same raw frame list (the v2 law: omitted, never
 *  guessed) — kept inline after the last entry frame */
const framesBetween = computed(() => {
  const frames = parseFrames(rawTrace.value)
  const entry = entryFrames.value.length
  const root = rootCauseFrames.value.length
  if (!frames.length || !entry || !root) return null
  const gap = frames.length - entry - root
  return gap > 0 ? gap : null
})

const fingerprint = computed(() => props.defect?.fingerprint ?? props.suggestion?.fingerprint ?? '')

/** the maintainer tail (v2 §3.2): shown to project maintainers only —
 *  the auth profile's whoami rows carry the roles */
const isMaintainer = computed(() => {
  const p = auth.profile?.projects?.find((x) => x.project === props.project)
  return !!p?.roles?.some((r) => r === 'maintainer' || r === 'admin')
})

// (the copy verbs are TorCopyButton in the template — the ONE copy
// UI, its feedback contract and its layer-aware fallback; S4)

// --- 3. Sample: the report's ONE error renderer (V3 §2) --------------------------

const rawMessage = computed(() => props.defect?.message ?? props.suggestion?.sampleMessage ?? '')
const rawTrace = computed(() => {
  const fromDoc = doc.value?.error?.trace
  return props.suggestion?.sampleTrace ?? (isDefect.value ? (fromDoc ?? '') : '')
})

/** the newest occurrence's document feeds the defect's sample */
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
      /* the sample degrades to the stored message */
    } finally {
      if (mySeq === dseq) docLoading.value = false
    }
  },
  { immediate: true },
)

// --- 4. Same root cause: compact 36px rows + the fast merge (T2) -----------------

const rootCauseTwins = computed(() => props.rootCauseGroup?.defects ?? [])

/** the armed merge set ('' = unarmed): row picks or checkbox
 *  selections — all through the same two-step confirm */
const armMergeIds = ref<string[]>([])
const selectedSiblings = ref<Set<string>>(new Set())

const anySiblingChecked = computed(() => selectedSiblings.value.size > 0)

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

// --- 5. Pattern override: the disclosure (Q4) ------------------------------------

const PATTERN_OPEN_KEY = 'testorama.defects.patternOpen'

/** closed by default (Q4); the open state persists per session */
const patternOpen = ref((() => {
  try {
    return sessionStorage.getItem(PATTERN_OPEN_KEY) === '1'
  } catch {
    return false
  }
})())

function setPatternOpen(open: boolean) {
  patternOpen.value = open
  try {
    sessionStorage.setItem(PATTERN_OPEN_KEY, open ? '1' : '0')
  } catch {
    /* private mode: the state simply does not persist */
  }
}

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
    // Q4: a compare split handoff OPENS the disclosure (the pins are
    // addressed to the editor behind it)
    if (splitPins.value.length) setPatternOpen(true)
  },
  { immediate: true },
)

/** the summary line's byline: whose pattern this is */
const patternByline = computed(() => {
  const ov = props.defect?.patternOverride
  if (props.defect?.matchSource === 'override' && ov)
    return `pattern by ${ov.updatedBy || 'someone'}${ov.updatedAt ? `, ${relTime(ov.updatedAt)}` : ''}`
  return 'computed signature'
})

// the auto-opens: `e`, a Broaden-pattern prefill, the merge picker
watch(
  () => props.prefill,
  (p) => {
    if (p) setPatternOpen(true)
  },
  { immediate: true },
)
watch(
  () => props.openHint,
  (h) => {
    if (h) setPatternOpen(true)
  },
)
watch(
  () => props.mergeHint + nudgeMerge.value,
  (h) => {
    if (h) setPatternOpen(true)
  },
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
    <!-- ══ 1. Matching on ══ -->
    <section
      class="sec"
      aria-label="Matching on"
      data-testid="signature-matching"
    >
      <h3 class="sec-h">
        Matching on
        <span
          class="src-chip"
          :class="{ ovr: matchSource === 'human pattern' }"
          data-testid="pattern-source-chip"
          :title="matchSource === 'human pattern'
            ? 'A human pattern routes failures here before computed signatures; the shape it replaced stays unclaimed'
            : 'Computed signature matching: message + trace normalized-identical'"
        >{{ matchSource }}</span>
      </h3>
      <p class="sec-sentence">
        {{ matchingSentence }}
      </p>
    </section>

    <template v-if="sig">
      <!-- ══ 2. Matching key: the ONE Labels grid ══ -->
      <section
        class="sec"
        aria-label="Matching key"
        data-testid="signature-matching-key"
      >
        <h3 class="sec-h">
          Matching key
        </h3>
        <dl class="kgrid">
          <div class="krow">
            <dt>Status</dt>
            <dd class="tor-mono">
              {{ sig.status || '(none)' }}
            </dd>
          </div>
          <div
            v-if="messageLines.length"
            class="krow"
          >
            <dt>Message</dt>
            <dd class="kmono">
              <div
                v-for="(l, i) in messageLines"
                :key="'m' + i"
                class="kline"
              >
                {{ l }}
              </div>
            </dd>
          </div>
          <div
            v-if="entryFrames.length"
            class="krow"
          >
            <!-- the [matching key] tag sits in the KEY column, under the
                 key word (V3 §4.2), never on its own line -->
            <dt>
              Entry frames
              <span
                class="ktag key"
                data-testid="signature-window-tag-entry"
                title="What the fingerprint hashes: the top-anchored trace window"
              ><TorIcon
                name="key"
                :size="12"
              /> matching key</span>
            </dt>
            <dd class="kmono">
              <div
                v-for="(l, i) in entryFrames"
                :key="'e' + i"
                class="kline"
              >
                <span class="knum tor-nums">{{ i + 1 }}</span>{{ l }}
              </div>
              <p
                v-if="framesBetween !== null"
                class="kgap tor-nums"
              >
                ⋯ {{ framesBetween }} frame{{ framesBetween === 1 ? '' : 's' }} between (in the sample below)
              </p>
              <p class="knote tor-nums">
                {{ entryFrames.length }} deduped surviving frame{{ entryFrames.length === 1 ? '' : 's' }}, vendor frames excluded
              </p>
            </dd>
          </div>
          <div
            v-if="rootCauseFrames.length"
            class="krow"
          >
            <dt>
              Root-cause
              <span
                class="ktag info"
                data-testid="signature-window-tag-root"
                :title="ROOT_CAUSE_LAW"
              ><TorIcon
                name="info"
                :size="12"
              /> info only</span>
            </dt>
            <dd class="kmono">
              <div
                v-for="(l, i) in rootCauseFrames"
                :key="'r' + i"
                class="kline"
              >
                <span class="knum tor-nums">{{ i + 1 }}</span>{{ l }}
              </div>
            </dd>
          </div>
          <p
            v-else
            class="sec-note"
          >
            No raw trace to derive a root-cause window from.
          </p>
          <div
            v-if="fingerprint"
            class="krow"
          >
            <dt>Fingerprint</dt>
            <dd class="kcopy-row">
              <code class="tor-mono kwrap">{{ fingerprint }}</code>
              <TorCopyButton
                :text="fingerprint"
                aria-label="Copy fingerprint"
                data-testid="signature-copy-fingerprint"
              />
            </dd>
          </div>
          <!-- the fingerprint registry (fix-suggestion-lifecycle S5): the
               CLAIMED shapes beside the defect's own; the remove verb is
               the split (the consequence stated before it fires) -->
          <div
            v-if="isDefect"
            class="krow"
          >
            <dt>Claimed shapes</dt>
            <dd
              class="kclaims"
              data-testid="signature-fingerprint-claims"
            >
              <p
                v-if="claimsLoading && !claims.length"
                class="knote"
                aria-busy="true"
              >
                Loading claims…
              </p>
              <p
                v-else-if="!claimedShapes.length"
                class="knote"
              >
                None. Confirming a suggestion INTO this defect, a message-tier
                merge, or a defect merge claims a shape here so its future
                failures route to this defect.
              </p>
              <ul
                v-else
                class="kclaims-list"
              >
                <li
                  v-for="c in claimedShapes"
                  :key="c.fingerprint"
                  class="kclaim"
                  data-testid="signature-fingerprint-claim"
                >
                  <span
                    class="kclaim-name"
                    :title="claimTitle(c)"
                  >{{ claimName(c) }}</span>
                  <span class="kclaim-meta">{{ sourceLabel[c.source] ?? c.source }}{{ c.createdBy ? ` · by ${c.createdBy}` : '' }} · {{ relTime(c.createdAt) }}</span>
                  <button
                    v-if="removeArmedFp !== c.fingerprint"
                    class="kcopy tor-hit"
                    type="button"
                    title="The split: release the claim, the shape's occurrences re-enter triage"
                    data-testid="signature-fingerprint-claim-remove"
                    @click="removeArmedFp = c.fingerprint"
                  >
                    Remove
                  </button>
                  <!-- the split's strip (the UX review's P1-7): the shared
                       consequence grammar - focus on open, Enter confirms,
                       Esc cancels - full width under the claim -->
                  <ConsequenceStrip
                    v-if="removeArmedFp === c.fingerprint"
                    class="kclaim-strip"
                    :label="`Remove claim on &quot;${claimName(c)}&quot;`"
                    testid="signature-fingerprint-claim-strip"
                    :copy="removeCopy().join(' ')"
                    verb="Remove claim"
                    verb-testid="signature-fingerprint-claim-remove-ok"
                    :busy="removingFp"
                    @confirm="removeClaim(c)"
                    @cancel="removeArmedFp = ''"
                  />
                </li>
              </ul>
            </dd>
          </div>
          <div class="krow">
            <dt>Noise removed</dt>
            <dd>
              <span class="kmono kwrap">&lt;n&gt; &lt;uuid&gt; &lt;ts&gt; &lt;hex&gt; &lt;dur&gt; before hashing, so the same failure matches under fresh noise.</span>
              <span
                v-if="isMaintainer"
                class="knote"
              >Maintainers: Project settings › Triage. A change needs testorama admin fingerprint-recompute.</span>
            </dd>
          </div>
          <!-- a suggestion's pattern starts client-generated (nothing
               stored exists to edit); the grid keeps the generated
               regexes + Copy, and the DRAFT editor below (section 5's
               suggestion twin) edits them onto the confirm -->
          <template v-if="!isDefect && generated">
            <div
              v-if="generated.message"
              class="krow"
            >
              <dt>Message regex</dt>
              <dd class="kcopy-row">
                <code class="tor-mono kwrap">{{ generated.message }}</code>
                <TorCopyButton
                  :text="generated.message"
                  aria-label="Copy message regex"
                  data-testid="signature-copy-message-re"
                />
              </dd>
            </div>
            <div
              v-if="generated.trace"
              class="krow"
            >
              <dt>Trace regex</dt>
              <dd class="kcopy-row">
                <code class="tor-mono kwrap">{{ generated.trace }}</code>
                <TorCopyButton
                  :text="generated.trace"
                  aria-label="Copy trace regex"
                  data-testid="signature-copy-trace-re"
                />
              </dd>
            </div>
          </template>
        </dl>
      </section>

      <!-- ══ 3. Sample: the report's one error renderer ══ -->
      <section
        class="sec"
        aria-label="Sample"
        data-testid="signature-raw"
      >
        <h3 class="sec-h">
          Sample
        </h3>
        <p
          v-if="!rawMessage && !rawTrace"
          class="sec-note"
        >
          No sample retained: this subject predates signature transparency.
        </p>
        <ResultErrorBlock
          v-else
          :status="sig.status || 'failed'"
          :message="rawMessage"
          :trace="rawTrace"
        />
      </section>
    </template>
    <p
      v-else
      class="sec-note"
    >
      No stored signature: this subject was recorded before signature
      transparency, or carries no failure text.
    </p>

    <!-- ══ 4. Same root cause: compact rows ══ -->
    <template v-if="isDefect && rootCauseTwins.length">
      <section
        class="sec"
        aria-label="Same root cause"
        data-testid="signature-root-cause"
      >
        <h3 class="sec-h">
          Same root cause
          <PreactIsland
            :comp="Counter"
            :island-props="{ count: rootCauseGroup?.defectTotal ?? rootCauseTwins.length, size: 's' }"
          />
        </h3>
        <p class="sec-note">
          These failures share the root-cause window but differ in the entry window or message,
          so they matched as separate defects. {{ ROOT_CAUSE_LAW }}
        </p>
        <p
          v-if="rootCauseGroup?.openSuggestions"
          class="sec-note tor-nums"
          data-testid="root-cause-twins"
        >
          {{ rootCauseGroup.openSuggestions }} open suggestion{{ rootCauseGroup.openSuggestions === 1 ? '' : 's' }}
          {{ rootCauseGroup.openSuggestions === 1 ? 'rides' : 'ride' }} the same chain
          ({{ rootCauseGroup.openSuggestionOccurrences }} occurrence{{ rootCauseGroup.openSuggestionOccurrences === 1 ? '' : 's' }}).
        </p>
        <ul class="trows">
          <li
            v-for="m in rootCauseTwins"
            :key="m.id"
            class="trow"
            :class="{ picked: selectedSiblings.has(m.id) }"
            :data-testid="`root-cause-row-${m.id}`"
          >
            <span class="tcheck">
              <label class="tor-hit tor-hit-square tor-hit-box">
                <input
                  type="checkbox"
                  :checked="selectedSiblings.has(m.id)"
                  :aria-label="`Select ${m.title} for merge`"
                  @change="toggleSibling(m.id)"
                >
              </label>
            </span>
            <DefectStatusGlyph
              :status="m.state"
              :show-label="false"
            />
            <span
              class="ttitle"
              :title="m.title"
            >{{ m.title }}</span>
            <span class="tcount tor-nums">{{ m.occurrences }}×</span>
            <span class="tcases tor-nums">{{ m.caseCount }} test case{{ m.caseCount === 1 ? '' : 's' }}</span>
            <span class="tverbs">
              <button
                class="tverb tor-hit"
                type="button"
                :disabled="fastMerging"
                :data-testid="`root-cause-merge-here-${m.id}`"
                @click="armMergeRow(m.id)"
              >
                Merge here
              </button>
            </span>
          </li>
        </ul>
        <!-- the selection bar: only once a row is checked (§4.3) -->
        <div
          v-if="anySiblingChecked"
          class="tbar"
        >
          <button
            class="tverb tor-hit"
            type="button"
            :disabled="fastMerging"
            data-testid="root-cause-fast-merge"
            @click="armMergeAll"
          >
            Merge {{ rootCauseTwins.length }} into this defect
          </button>
          <button
            class="tverb tor-hit"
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
          class="tconfirm"
          data-testid="root-cause-fast-merge-confirm"
        >
          <p
            v-for="(line, i) in mergeConsequence"
            :key="i"
            class="tconfirm-line"
          >
            {{ line }}
          </p>
          <div class="tconfirm-row">
            <button
              class="tverb primary tor-hit"
              type="button"
              :disabled="fastMerging"
              data-testid="root-cause-fast-merge-go"
              @click="fireFastMerge"
            >
              {{ fastMerging ? 'Merging…' : 'Merge them' }}
            </button>
            <button
              class="tverb tor-hit"
              type="button"
              data-testid="root-cause-fast-merge-cancel"
              @click="armMergeIds = []"
            >
              Cancel
            </button>
          </div>
        </div>
      </section>
    </template>
    <section
      v-else-if="!isDefect && candidate"
      class="sec"
      aria-label="Same root cause"
      data-testid="signature-root-cause"
    >
      <h3 class="sec-h">
        Same root cause
      </h3>
      <p class="sec-note">
        These failures share the root-cause window but differ in the entry window or message,
        so they matched as separate defects.
      </p>
      <ul class="trows">
        <li
          class="trow"
          data-testid="signature-root-candidate"
        >
          <span class="ttitle tor-mono">{{ shortId('defect', candidate.id) }}</span>
          <span class="tmeta tor-nums">the pinned merge candidate</span>
          <span class="tverbs">
            <button
              class="tverb tor-hit"
              type="button"
              data-testid="signature-merge-into-candidate"
              @click="emit('confirm-merge')"
            >
              Merge into this defect
            </button>
          </span>
        </li>
      </ul>
    </section>
    <!-- the one-line placeholder: no heading of its own (§4.3) -->
    <p
      v-else
      class="sec-note"
      data-testid="signature-root-placeholder"
    >
      Same root cause: arrives with the fingerprint round.
    </p>

    <!-- ══ 5. Pattern override: a disclosure, closed by default (Q4) ══ -->
    <div
      v-if="isDefect && defect"
      class="sec"
      data-testid="defect-pattern"
    >
      <button
        type="button"
        class="pat-toggle tor-ring-inset"
        :aria-expanded="patternOpen"
        :aria-controls="'pattern-body'"
        data-testid="pattern-disclosure-toggle"
        @click="setPatternOpen(!patternOpen)"
      >
        <span
          class="pat-caret"
          :class="{ open: patternOpen }"
          aria-hidden="true"
        ><TorIcon
          name="chevron-down"
          :size="12"
        /></span>
        <span class="pat-title">Custom pattern</span>
        <span class="pat-byline">{{ patternByline }}</span>
        <span class="pat-hint">Edit pattern (e)</span>
      </button>
      <div
        v-if="patternOpen"
        id="pattern-body"
        class="pat-body"
      >
        <!-- the generated regexes: the editor's starting point (V3 §4.2
             moves them here from the old inputs section; Copy stays) -->
        <div
          v-if="generated"
          class="pat-gen"
        >
          <p class="pat-gen-h">
            Generated from this signature (the editor's starting point)
          </p>
          <div
            v-if="generated.message"
            class="kcopy-row"
          >
            <code class="tor-mono kwrap">{{ generated.message }}</code>
            <TorCopyButton
              :text="generated.message"
              aria-label="Copy message regex"
              data-testid="signature-copy-message-re"
            />
          </div>
          <div
            v-if="generated.trace"
            class="kcopy-row"
          >
            <code class="tor-mono kwrap">{{ generated.trace }}</code>
            <TorCopyButton
              :text="generated.trace"
              aria-label="Copy trace regex"
              data-testid="signature-copy-trace-re"
            />
          </div>
        </div>
        <!-- the compare rail's split handoff, taken on mount: the
             occurrences the triager wants SPLIT OFF, in sight until saved
             or removed — never a silent prefill -->
        <div
          v-if="splitPins.length"
          class="split"
          data-testid="split-pin-strip"
        >
          <div class="split-head">
            <span
              class="split-n tor-nums"
              data-testid="split-pin-count"
            >{{ splitPhrase }}</span>
            <span class="split-sub">from the compare view</span>
          </div>
          <ul class="split-rows">
            <li
              v-for="o in splitPins"
              :key="o.resultId"
              :data-testid="`split-pin-rid-${o.resultId}`"
              :title="o.resultId"
            >
              <span class="split-rid tor-mono">{{ shortId('result', o.resultId) }}</span>
              <button
                class="split-x tor-hit"
                type="button"
                :data-testid="`split-pin-remove-${o.resultId}`"
                :aria-label="`Remove ${shortId('result', o.resultId)} from the split set`"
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
          <p class="split-hint">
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

    <!-- ══ 5 (a suggestion's twin): the DRAFT pattern disclosure
         (add-confirm-with-pattern) — the SAME PatternEditor in draft
         mode: no defect id, the browser preview runs against the
         suggestion's own sample, no save verb (the edit rides the
         confirm). The owner's ask: "Why can I only edit the signature
         for confirmed defects and not suggested?" — this is the edit
         surface for the not-yet-confirmed. The merge tier and the
         scope/verify kinds keep their own verbs; the draft is for the
         plain create (the same law the server pins) ══ -->
    <div
      v-else-if="suggestion && suggestion.kind === 'fingerprint' && suggestion.confidence !== 'medium' && !suggestion.defectId"
      class="sec"
      data-testid="suggestion-pattern"
    >
      <button
        type="button"
        class="pat-toggle tor-ring-inset"
        :aria-expanded="patternOpen"
        aria-controls="pattern-body"
        data-testid="pattern-disclosure-toggle"
        @click="setPatternOpen(!patternOpen)"
      >
        <span
          class="pat-caret"
          :class="{ open: patternOpen }"
          aria-hidden="true"
        ><TorIcon
          name="chevron-down"
          :size="12"
        /></span>
        <span class="pat-title">Pattern at confirm</span>
        <span class="pat-byline">draft: the edit rides the confirm</span>
        <span class="pat-hint">Edit pattern (e)</span>
      </button>
      <div
        v-if="patternOpen"
        id="pattern-body"
        class="pat-body"
      >
        <PatternEditor
          :project="project"
          :draft="suggestion"
          :occurrences="[]"
          :open-hint="openHint"
          @draft-change="(st) => emit('draft-change', st)"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
/* the .tabpanel rhythm (R12): 12px between sections, 6px head to
 * content; the panel's own padding lives on the shared .tabpanel */
.sig {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.sec {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}
/* section heads: sentence case, sm/600 (R12) — NO uppercase small caps
 * anywhere in the defect view */
.sec-h {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.sec-sentence {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
.sec-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
/* the source chip (computed / override) */
.src-chip {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  white-space: nowrap;
}
.src-chip.ovr {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* the ONE Labels grid (R12): key 140px left, value right, 4px row
 * gaps; dt is never stacked over dd */
.kgrid {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.krow {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr);
  gap: 0 var(--tor-space-3);
  min-width: 0;
  align-items: start;
}
.kgrid dt {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  padding-top: 1px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  align-items: flex-start;
}
.kgrid dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  min-width: 0;
}
/* frame lines: mono xs, plain, numbered 1..N, no gutter rule; nothing
 * focusable or hoverable (V3 §4.2) */
.kmono {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.kline {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
  min-width: 0;
}
.knum {
  display: inline-block;
  width: 3ch;
  margin-right: var(--tor-space-1);
  text-align: right;
  color: var(--color-text-muted);
  user-select: none;
}
.kgap {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  font-family: var(--tor-font-mono);
}
.knote {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* the claimed-shapes list (fix-suggestion-lifecycle S5): mono hashes,
 * quiet provenance, the split's two-step remove */
.kclaims {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.kclaims-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.kclaim {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.kclaim-name {
  min-width: 0;
  max-width: 360px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.kclaim-strip {
  flex-basis: 100%;
}
.kclaim-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.kclaim-sentence {
  flex-basis: 100%;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  line-height: var(--tor-lh-body);
}
/* the window tags: in the KEY column, under the key word; text plus
 * glyph, never color alone */
.ktag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  cursor: help;
}
.ktag.key {
  border: 1px solid var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.ktag.info {
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
}
.kwrap {
  overflow-wrap: anywhere;
}
.kcopy-row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  min-width: 0;
}
.kcopy-row code {
  flex: 1;
  min-width: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.kcopy {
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
.kcopy:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* ── 4. the 36px twin rows ── */
.trows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.trow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 36px;
  padding: 0 var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  min-width: 0;
}
.trow:hover {
  background: var(--color-control-bg-hover);
}
/* the checkbox slot: shown on row hover/focus, and on every row once
 * one is checked (the bulk-select law, R5); the slot keeps its width
 * so rows align */
.tcheck {
  flex: none;
  width: 16px;
  display: inline-flex;
  justify-content: center;
}
.tcheck input {
  accent-color: var(--color-intent-primary-bg);
  opacity: 0;
  pointer-events: none;
  margin: 0;
}
.trow:hover .tcheck input,
.trow:focus-within .tcheck input,
.trow.picked .tcheck input {
  opacity: 1;
  pointer-events: auto;
}
.ttitle {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.tcount {
  flex: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  min-width: 4ch;
  text-align: right;
}
.tcases {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
.tmeta {
  flex: 1;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* Merge here: a ghost verb revealed on hover/focus — always in the
 * accessibility tree (X8), never clipped away */
.tverbs {
  flex: none;
  display: inline-flex;
}
.tverb {
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  white-space: nowrap;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.trow:hover .tverb,
.trow:focus-within .tverb,
.tbar .tverb,
.tconfirm .tverb {
  opacity: 1;
}
@media (prefers-reduced-motion: reduce) {
  .tverb {
    transition: none;
  }
}
.tverb:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tverb:focus-visible {
  opacity: 1;
  
  
}
.tverb:disabled {
  opacity: 0.55;
  cursor: default;
}
.tverb.primary {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* the selection bar (only once a row is checked) */
.tbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  padding-top: var(--tor-space-2);
}
/* the T2 inline confirm: consequence first, amber data-mark frame */
.tconfirm {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
}
.tconfirm-line {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.tconfirm-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
/* ── 5. the pattern disclosure (Q4) ── */
.pat-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  padding: 6px 4px;
  margin-left: -4px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.pat-toggle:hover {
  background: var(--tor-chip-bg);
}
.pat-caret {
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.pat-caret:not(.open) {
  transform: rotate(-90deg);
}
@media (prefers-reduced-motion: reduce) {
  .pat-caret {
    transition: none;
  }
}
.pat-title {
  flex: none;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.pat-byline {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.pat-hint {
  flex: none;
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* the reveal: the shared tor-rise-in preset (opacity + 4px rise,
 * 200ms) — token motion, instant under reduced motion; never height */
.pat-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
  animation: tor-rise-in var(--tor-motion-base) var(--tor-ease-out);
}
@media (prefers-reduced-motion: reduce) {
  .pat-body {
    animation: none;
  }
}
/* the generated regexes (the editor's starting point) */
.pat-gen {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.pat-gen-h {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the pinned-for-split strip (the seam's consume side) */
.split {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.split-head {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.split-n {
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  font-weight: 600;
}
.split-sub {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
.split-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.split-rows li {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 4px 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  font-size: var(--tor-text-2xs);
}
.split-rid {
  color: var(--color-text-secondary);
}
.split-x {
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
.split-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.split-hint {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* openspec fix-touch-floors-rest: the split strip's cross stands 44
   * wide with its band, the strip's lines 22 apart */
  .split-x {
    min-width: 44px;
  }
  /* the cross's box is its own room: two chips to a line at 390 */
  .split-rows li {
    gap: 0;
    padding-right: 0;
  }
  .split-rows {
    row-gap: 22px;
  }
  .pat-toggle {
    min-height: 44px;
  }
  /* the twin rows stand one floor tall, so each row's checkbox (the
   * square) and verb (the band) answer 44 inside the row; the bar under the
   * rows stands 12 px off the last row, its verbs' bands included */
  .trow {
    height: 44px;
  }
  .tbar {
    padding-top: var(--tor-space-3);
    row-gap: var(--tor-space-6);
  }
  /* a claimed shape's Remove: its band needs the row one floor tall */
  .kclaim {
    min-height: 44px;
  }
  /* openspec fix-touch-rest (item 6e): a copy verb's row likewise, or the
   * next row's Remove takes the foot of Copy fingerprint's band */
  .kcopy-row {
    min-height: 44px;
    padding-top: 10px;
  }
  .krow:has(> .kcopy-row) > dt {
    padding-top: 11px;
  }
}
</style>
