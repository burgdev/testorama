<script setup lang="ts">
/**
 * PatternEditor (openspec add-defect-view-refactoring, DESIGN-REDESIGN
 * A8/A9; add-custom-patterns: the customs evolution): the ALWAYS-ON
 * pattern editor on the Pattern tab — there is no hidden Edit step, the
 * fields are the editor. Full-width mono fields (RegexField: in-house
 * syntax highlighting, bracket matching, RE2 wavy underlines) that grow
 * to fit; a collapsible regex helper with insert chips, escape and
 * generalize-selection; the preview layers — a LIVE browser preview
 * (debounced, client JS over the defect's own occurrences), the EXACT
 * server check (the narrowing buckets + the tier-0 breadth numbers),
 * and a save that runs the checks FIRST, states its consequences from
 * the server's counts, then shows the result strip in place — the
 * strip is stamped for the exact draft it checked, and ANY edit after
 * it disarms the strip (the copy never describes a different draft).
 * The A9 scope note sits under the editor permanently.
 *
 * THE CUSTOMS WORLD (add-custom-patterns, the deprecated per-defect
 * PUT/DELETE retired from the UI): the pair saves through the tier-0
 * authoring surface (/projects/{id}/custom-patterns) with this defect
 * as the reference — mode replace|supplement, the auto-merge toggle
 * (the 2×2, CustomRuleControls), priority — and the MANDATORY breadth
 * preview gates the save: a pair matching >10% of the project's
 * failures needs the explicit confirm (the numbers ride the strip;
 * a racing 409 re-asks). The no-backfill law is stated where the old
 * re-run button sat: the optional backfill (start/status/cancel,
 * below consumer priority) is the pattern's replay, offered on
 * zero-match patterns. Several customs targeting one defect is the
 * registry section's business: the per-defect editor refuses to
 * guess which row "the" pattern is (the same 409 the delegated verb
 * gives).
 *
 * DRAFT MODE (openspec add-confirm-with-pattern): mounted with `draft`
 * (a suggestion) instead of `defect`, the SAME editor runs with NO
 * defect id on a suggestion's confirm path — nothing stored exists to
 * edit yet, so the browser preview evaluates the draft against the
 * suggestion's own sample, the server layer and every save/clear verb
 * stay away, and each edit is reported upward (draft-change) so the
 * confirm site can carry the pair on the confirm request and refuse
 * an edit that cannot ride (both sides empty / RE2-rejected).
 *
 *  THE PERSISTED DRAFT (openspec fix-suggestion-lifecycle S4): the
 * client-only draft retires onto the ROW. In draft mode the editor
 * prefills from the row's stored draftPattern, a Save-draft verb
 * PATCHes the current pair onto the row (the empty pair clears), and
 * ANY confirm that creates a defect picks the row's draft as the born
 * override - the edit survives the tab, the reload and the next
 * reader. The live draft-change emit keeps flowing: confirm sites may
 * still carry the explicit pair (the explicit wins when both exist).
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { shortId } from '@/lib/entityId'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import CustomRuleControls from '@/components/defects/CustomRuleControls.vue'
import {
  breadthNumbers,
  createCustomPattern,
  DEDUP_MESSAGE,
  dedupExistingId,
  deleteCustomPattern,
  isBreadthRefusal,
  isDedupRefusal,
  listCustomPatterns,
  patternBackfillStatus,
  patternShortId,
  previewCustomPattern,
  releaseSentence,
  startPatternBackfill,
  updateCustomPattern,
  cancelPatternBackfill,
  type CustomPattern,
  type CustomPatternMode,
  type CustomPatternPreview,
  type PatternBackfillStatus,
} from '@/components/defects/customPatterns'
import {
  compileClient,
  effectivePattern,
  escapeLiteral,
  generatePatterns,
  RE2_DIVERGENT,
  type DraftPatternState,
  type OccurrenceRow,
  type SignatureDefect,
  type SignaturePattern,
  type SignatureSuggestion,
} from './signature'
import RegexField from './pattern/RegexField.vue'
import RegexHelper from './pattern/RegexHelper.vue'
import ServerPreviewComp from './pattern/ServerPreview.vue'
import type { ServerPreviewData } from './pattern/serverPreview.types'
import { evaluatePreview, type PreviewRow } from './pattern/previewMatch'
import { re2Why } from './pattern/regexTokens'
import { announce } from '@/components/ui/layers'

const props = withDefaults(
  defineProps<{
    project: string
    /** the defect under edit — absent in draft mode */
    defect?: SignatureDefect | null
    /** DRAFT MODE: a suggestion's confirm path runs the editor with NO
     *  defect id (the edit rides the confirm request itself) */
    draft?: SignatureSuggestion | null
    occurrences: OccurrenceRow['occ'][]
    /** the queue's open suggestions (the absorb bucket's feed) */
    openSuggestions?: SignatureSuggestion[]
    /** a pre-merged pattern handed over by a Broaden-pattern toast:
     *  the editor takes it once, then it is consumed */
    prefill?: SignaturePattern | null
    /** the compare rail's pinned-for-split set (the seam feed, live:
     *  strip removals shrink it): leads the preview corpus in pin
     *  order so the triager sees exactly what would detach — a pinned
     *  occurrence can sit outside the recent window, so its own row
     *  (not the detail's) supplies the testrunId its doc needs */
    splitOccurrences?: OccurrenceRow['occ'][]
    /** bump to focus the editor (the `e` key) */
    openHint?: number
  }>(),
  { defect: null, draft: null, openSuggestions: () => [], prefill: null, splitOccurrences: () => [], openHint: 0 },
)
const emit = defineEmits<{
  changed: []
  'prefill-consumed': []
  'review-queue': []
  'open-merge': []
  /** draft mode: the live answer for the confirm site (what a confirm
   *  would carry; id-scoped to the suggestion under edit) */
  'draft-change': [state: DraftPatternState]
}>()
const toastStore = useToastStore()

// --- the persisted draft (fix-suggestion-lifecycle S4): the row's
//     stored pair, the save verb's state ---------------------------------
const draftSaving = ref(false)
const draftSaved = ref(false)

async function saveRowDraft() {
  if (isDraft.value && !draftSaving.value && props.draft && !re2Blocked.value) {
    draftSaving.value = true
    try {
      await api(`/api/v1/projects/${props.project}/triage/queue/${encodeURIComponent(props.draft.id)}`, {
        method: 'PATCH',
        body: { draftPattern: { message: draftMsg.value, trace: draftTrace.value } },
      })
      draftSaved.value = true
      toastStore.success(
        draftMsg.value || draftTrace.value
          ? 'Draft saved on the row: any confirm that creates a defect uses it.'
          : 'Draft cleared on the row.',
      )
    } catch (err) {
      toastStore.error(`Draft not saved: ${(err as Error).message}`)
    } finally {
      draftSaving.value = false
    }
  }
}

/** preview bound: the detail's own occurrences (newest first, 50) */
const PREVIEW_LIMIT = 50
/** the live preview's debounce (ms) */
const DEBOUNCE_MS = 250

/** the pinned-for-split ids (a Set for the row mark + the dedup) */
const splitIds = computed(() => new Set(props.splitOccurrences.map((o) => o.resultId)))

/** the corpus the preview loads: the pinned split set FIRST (pin
 *  order = oldest first, the editor's sample order), then the newest
 *  occurrences, deduped, capped at PREVIEW_LIMIT docs */
function corpus(): OccurrenceRow['occ'][] {
  const rest = props.occurrences.filter((o) => !splitIds.value.has(o.resultId))
  return [...props.splitOccurrences, ...rest].slice(0, PREVIEW_LIMIT)
}

const draftMsg = ref('')
const draftTrace = ref('')
const saveArmed = ref(false)
const clearArmed = ref(false)
const saving = ref(false)
const checking = ref(false)
const serverPreview = ref<ServerPreviewData | null>(null)
const serverError = ref<string | null>(null)
/** the error's own frame: the dedup 409 reads as its own sentence
 *  (U8), every other failure keeps the check-failure frame */
const serverErrorIsDedup = ref(false)
/** the saved strip's numbers: the PUT answer + the pre-save also-match.
 *  In-component state only: "survives reload" means it stays through
 *  the IN-COMPONENT refresh after emit('changed') — the updatedAt
 *  watcher below re-syncs the drafts and keeps this strip in place
 *  until the next edit. A page reload, a remount or switching defects
 *  clears it; persisting that would need a defect store (none exists
 *  today), so the honest reading is exactly that in-place lifetime. */
const savedResult = ref<{ detached: number; attached: number; absorbed: number; alsoMatch: number } | null>(null)

// --- the customs world (add-custom-patterns): the tier-0 row this
//     editor saves through, its 2×2 drafts, the breadth gate, and the
//     optional backfill (the re-run verb's replacement) -----------------

/** the single active custom targeting this defect (null = none yet:
 * the save creates one with this defect as the reference) */
const customRule = ref<CustomPattern | null>(null)
/** how many customs target this defect — 2+ refuses to guess the row
 * (the delegated verb's own law; the registry section owns the many) */
const customsMany = ref(false)
const customsLoading = ref(false)
/** the 2×2 + priority drafts (reset from the row; defaults mirror the
 * delegated world: replace + auto-merge on + priority 0) */
const ruleMode = ref<CustomPatternMode>('replace')
const ruleAutoMerge = ref(true)
const rulePriority = ref(0)
/** the breadth answer + the draft it describes (the save gate's law:
 * the strip never describes a different draft) */
const breadth = ref<CustomPatternPreview | null>(null)
const breadthMsg = ref('')
const breadthTrace = ref('')
/** the breadth confirm's armed state (the 10% dialog, inline) */
const breadthArmed = ref(false)
/** the optional backfill job's live status + the start verb's state */
const backfill = ref<PatternBackfillStatus | null>(null)
const backfillStarting = ref(false)
let backfillTimer: ReturnType<typeof setTimeout> | null = null

function stopBackfillPoll() {
  if (backfillTimer) {
    clearTimeout(backfillTimer)
    backfillTimer = null
  }
}

/** the defect's tier-0 rows: exactly one = the editor's subject;
 * none = the save creates; several = the registry's business */
async function loadCustoms() {
  if (isDraft.value || !props.defect) return
  customsLoading.value = true
  try {
    const all = await listCustomPatterns(props.project)
    const mine = all.filter(
      (p) => p.targetDefectId === props.defect!.id && p.active,
    )
    customsMany.value = mine.length > 1
    const row = mine.length === 1 ? mine[0]! : null
    if (row) {
      const rowChanged = row.id !== customRule.value?.id
      // THE PREFILL-RACE FIX (round 3's P0): reset() fills the drafts
      // at setup, BEFORE this fetch resolves — capture what the drafts
      // mirrored BEFORE the row lands, then let the row's pair take
      // over. Only a draft still PRISTINE against the old basePair
      // re-syncs: a human edit already in flight (the fetch raced the
      // typing) keeps its text and reads dirty against the row — the
      // pre-fix alternative let the GENERATED pair sit beside the
      // row's 2×2, and a priority-only save PUT that generated pair
      // onto the row, silently replacing its regex.
      const prevPair = basePair.value
      const pristine =
        draftMsg.value === prevPair.message && draftTrace.value === prevPair.trace
      customRule.value = row
      // the drafts always mirror the row (an external edit re-syncs
      // them; after our own save the values are already equal)
      ruleMode.value = row.mode
      ruleAutoMerge.value = row.autoMerge
      rulePriority.value = row.priority
      if (pristine && (draftMsg.value !== row.messageRe || draftTrace.value !== row.traceRe)) {
        draftMsg.value = row.messageRe
        draftTrace.value = row.traceRe
      }
      if (rowChanged) {
        backfill.value = null
        void pollBackfillOnce()
      }
    } else {
      customRule.value = null
      backfill.value = null
    }
  } catch {
    /* the customs read is context, not a gate: a failed fetch leaves
     * the editor on its create path; the save's own answer corrects */
  } finally {
    customsLoading.value = false
  }
}

/** U14: announce only the state CHANGES (start/finish/fail/cancel)
 *  through the polite #tor-live region — the 1s poll ticks never
 *  re-announce */
function setBackfill(st: PatternBackfillStatus) {
  const prev = backfill.value
  backfill.value = st
  const prevLive = prev?.state ?? 'idle'
  if (prevLive === st.state) return
  if (st.state === 'running' && prevLive === 'idle')
    announce('Backfill started: re-checking past failures in the background.')
  else if (st.state !== 'running' && prevLive === 'running') announce(backfillWords(st))
}

async function pollBackfillOnce() {
  if (!customRule.value) return
  try {
    const st = await patternBackfillStatus(props.project, customRule.value.id)
    setBackfill(st)
    if (st.state === 'running') {
      backfillTimer = setTimeout(() => void pollBackfillOnce(), 1000)
    }
  } catch {
    /* the poll is decoration over the job — a failed read stops it */
  }
}

/** the backfill state's words (one vocabulary for the line and the
 *  announcement; sentence case) */
function backfillWords(st: PatternBackfillStatus): string {
  if (st.state === 'running')
    return `Backfill: ${st.scanned}/${st.total} failure${st.total === 1 ? '' : 's'} re-checked\u2026 ${st.attached} attached, ${st.customLinks} evidence link${st.customLinks === 1 ? '' : 's'}`
  if (st.state === 'done')
    return `Backfill finished: ${st.attached} attached, ${st.customLinks} evidence link${st.customLinks === 1 ? '' : 's'} written.`
  if (st.state === 'failed') return `Backfill failed: ${st.error || 'the pass stopped'}.`
  if (st.state === 'canceled') return 'Backfill canceled after the current chunk.'
  return ''
}

/** the backfill copy: the job's live state in words */
const backfillCopy = computed(() => {
  const st = backfill.value
  if (!st || st.state === 'idle') return ''
  return backfillWords(st)
})

/** THE ZERO-MATCH CTA (the owner's observability ask): a pattern with
 * no written links offers the optional replay — and a canceled or
 * failed run offers the RERUN again (U14: a partial run is
 * rerunnable, resumable by design) */
const backfillOffered = computed(() => {
  if (!customRule.value || backfill.value?.state === 'running') return false
  if (customRule.value.matchCount === 0) return true
  return backfill.value?.state === 'canceled' || backfill.value?.state === 'failed'
})

async function runBackfill() {
  if (!customRule.value || backfillStarting.value) return
  backfillStarting.value = true
  try {
    const st = await startPatternBackfill(props.project, customRule.value.id)
    setBackfill(st)
    announce('Backfill started: re-checking past failures in the background.')
    stopBackfillPoll()
    if (st.state === 'running') backfillTimer = setTimeout(() => void pollBackfillOnce(), 1000)
  } catch (err) {
    toastStore.error(`Backfill not started: ${(err as Error).message}`)
  } finally {
    backfillStarting.value = false
  }
}

async function cancelBackfill() {
  if (!customRule.value) return
  try {
    setBackfill(await cancelPatternBackfill(props.project, customRule.value.id))
    announce('Backfill canceled after the current chunk.')
    stopBackfillPoll()
  } catch (err) {
    toastStore.error(`Backfill not canceled: ${(err as Error).message}`)
  }
}
const rows = ref<OccurrenceRow[]>([])
const rowsLoading = ref(false)
const previewRows = ref<PreviewRow[]>([])
let rowSeq = 0
let debounceTimer: ReturnType<typeof setTimeout> | null = null

const msgField = ref<InstanceType<typeof RegexField> | null>(null)
const traceField = ref<InstanceType<typeof RegexField> | null>(null)
/** which field holds focus (chips act on it) + its selection */
const activeField = ref<'message' | 'trace' | null>(null)
const selection = ref('')
/** the selection's immediate surroundings in its field: feeds the
 *  generalize chip's mid-word \b handling */
const selectionCtx = ref<{ before: string; after: string }>({ before: '', after: '' })

const current = computed(() => (isDraft.value ? draftCurrent.value : effectivePattern(props.defect!)))
/** the pair the drafts mirror: the tier-0 ROW's pair once a custom
 *  targets this defect (the editor edits THAT rule), else the
 *  generated/current pair (the create path's starting point) */
const basePair = computed(() =>
  isDraft.value || !customRule.value
    ? current.value
    : { message: customRule.value.messageRe, trace: customRule.value.traceRe },
)
const overridden = computed(() => !isDraft.value && props.defect!.matchSource === 'override')

// --- draft mode (add-confirm-with-pattern): the subject is a SUGGESTION
//     — the generated pair from its stored signature is the starting
//     point, the sample is the preview corpus, the edit rides the confirm

/** draft mode: no defect id, the edit rides the confirm request */
const isDraft = computed(() => !!props.draft)
/** the draft's starting point: the generated pair from the suggestion's
 *  stored signature (empty pair when the row predates transparency) */
const draftCurrent = computed<SignaturePattern>(
  () => (props.draft?.signature ? generatePatterns(props.draft.signature) : { message: '', trace: '' }),
)
/** the subject under edit (defect id or suggestion id): keys the resets
 *  and the watchers on a subject switch */
const subjectId = computed(() => (isDraft.value ? props.draft!.id : props.defect!.id))
/** the reset-to-generated target (the defect's payload pair, or the
 *  draft's generated pair in draft mode) */
const generatedRef = computed(() => (isDraft.value ? draftCurrent.value : props.defect?.generatedPattern ?? null))
const bothEmpty = computed(() => !draftMsg.value && !draftTrace.value)
const msgInvalid = computed(() => draftMsg.value !== '' && compileClient(draftMsg.value).invalid)
const traceInvalid = computed(() => draftTrace.value !== '' && compileClient(draftTrace.value).invalid)
const browserLimited = computed(() => msgInvalid.value || traceInvalid.value)
const msgRe2 = computed(() => re2Why(draftMsg.value))
const traceRe2 = computed(() => re2Why(draftTrace.value))
const re2Blocked = computed(() => msgRe2.value !== null || traceRe2.value !== null)
const ruleDirty = computed(() => {
  const row = customRule.value
  if (!row) return ruleMode.value !== 'replace' || !ruleAutoMerge.value || rulePriority.value !== 0
  return (
    ruleMode.value !== row.mode || ruleAutoMerge.value !== row.autoMerge || rulePriority.value !== row.priority
  )
})
const dirty = computed(
  () =>
    // round 3's P0: the pair's dirty reads against the ROW the editor
    // saves through (basePair), never the generated pair — a custom
    // rule present means the editor edits THAT rule
    draftMsg.value !== basePair.value.message ||
    draftTrace.value !== basePair.value.trace ||
    ruleDirty.value,
)
const canSave = computed(
  () =>
    !isDraft.value &&
    dirty.value &&
    !bothEmpty.value &&
    !re2Blocked.value &&
    !saving.value &&
    !checking.value &&
    !customsMany.value,
)

/** the draft's live answer for the confirm site: what a confirm would
 *  carry — the pair once edited, and whether the edit can ride at all
 *  (both sides empty or RE2-rejected cannot; the confirm refuses).
 *  Declared AFTER the validity computeds it reads: its immediate watch
 *  evaluates during setup, so a hoisted read would TDZ. */
const draftState = computed<DraftPatternState | null>(() => {
  const s = props.draft
  if (!s) return null
  const edited = dirty.value ? { message: draftMsg.value, trace: draftTrace.value } : null
  return {
    suggestionId: s.id,
    pattern: edited,
    invalid: !!edited && (bothEmpty.value || re2Blocked.value),
  }
})
/** emitted only once the drafts are initialized (reset() at setup):
 *  the immediate watch evaluates at REGISTRATION, before reset() has
 *  prefilled the drafts — the pre-reset empty strings would emit one
 *  transient invalid state on every draft-mode mount */
let draftSettled = false
watch(draftState, (st) => {
  if (st && draftSettled) emit('draft-change', st)
}, { immediate: true })

/** the live layer's honest evidence base: suppressed while the browser
 *  cannot compile the draft (an RE2-valid/JS-invalid pattern would
 *  otherwise show EVERY row as falling out) or while RE2 rejects it */
const previewable = computed(() => !browserLimited.value && !re2Blocked.value)
const evaluated = computed(() => (previewable.value ? previewRows.value.filter((r) => r.loaded) : []))
const matchCount = computed(() => evaluated.value.filter((r) => r.match).length)
const detachCount = computed(() => evaluated.value.length - matchCount.value)
const unpreviewable = computed(() => previewRows.value.filter((r) => !r.loaded).length)
const scopeNote = computed(() => {
  const pinned = props.splitOccurrences.length
  const base = props.occurrences.length > PREVIEW_LIMIT
    ? `the ${PREVIEW_LIMIT} most recent of ${props.occurrences.length} retained occurrences`
    : `all ${props.occurrences.length} retained occurrence${props.occurrences.length === 1 ? '' : 's'}`
  return pinned ? `${pinned} pinned for split first, then ${base}` : base
})
/** is the armed strip's server answer already for this draft? */
const previewStale = computed(
  () =>
    serverPreview.value !== null &&
    (draftMsg.value !== savedDraftMsg.value || draftTrace.value !== savedDraftTrace.value),
)
const savedDraftMsg = ref('')
const savedDraftTrace = ref('')

/** the save-confirm consequence, from the SERVER's counts (never the
 *  browser's estimate): the §1.3 #13/#14 shapes over the three buckets */
const consequence = computed(() => {
  if (!serverPreview.value) return 'Checking on the server…'
  const d = serverPreview.value.wouldDetach.count
  const a = serverPreview.value.wouldAbsorb.count
  const also = serverPreview.value.wouldAlsoMatch
  const bits: string[] = []
  if (d > 0) bits.push(`Narrow the pattern of "${props.defect?.title ?? 'this defect'}".`)
  else if (a > 0) bits.push(`Broaden the pattern of "${props.defect?.title ?? 'this defect'}".`)
  else bits.push(`Change the pattern of "${props.defect?.title ?? 'this defect'}".`)
  if (d > 0)
    bits.push(
      `• ${d} occurrence${d === 1 ? '' : 's'} of this defect ${d === 1 ? 'no longer matches' : 'no longer match'} and ${d === 1 ? 'goes' : 'go'} back to the Queue as new suggestions.`,
    )
  if (a > 0)
    bits.push(
      `• ${a} open suggestion${a === 1 ? ' it covers is' : 's it covers are'} absorbed and confirmed; their failures attach here.`,
    )
  if (also.count > 0)
    bits.push(
      `• would also match ${also.count} failure${also.count === 1 ? '' : 's'} of the last 20 runs owned by ${also.defects === 1 ? '1 other defect' : `${also.defects} other defects`}. Saving changes none of them; the optional backfill moves the ones this pattern claims.`,
    )
  // the 2×2's words ride the confirm (CustomRuleControls states the
  // live sentence beside the fields; here the SAVE's consequence)
  if (ruleMode.value === 'supplement')
    bits.push(
      ruleAutoMerge.value
        ? 'New failures that match keep their own defect and also show this defect as evidence beside it.'
        : 'New failures that match keep their own defect and open a suggestion on this defect for you to confirm.',
    )
  else if (!ruleAutoMerge.value)
    bits.push(
      'New failures that match open a suggestion on this defect for you to confirm; nothing attaches until you do.',
    )
  if (!overridden.value && ruleMode.value === 'replace') {
    bits.push(
      'This defect stops matching on its own signature: the human pattern takes over, and failures of the shape it used to match open fresh suggestions.',
    )
  }
  bits.push(
    'Saving applies the pattern to new failures, this defect’s own occurrences and the suggestions it covers; no past failure elsewhere moves until the optional backfill runs.',
  )
  if ((props.defect?.occurrences ?? 0) > 5000)
    bits.push(
      `This defect has ${props.defect!.occurrences} occurrences; saving may take a while and briefly delays imports.`,
    )
  return bits.join(' ')
})

/** U6: the breadth strip carries the FULL consequence — the riskiest
 *  save gets the most explanation (the numbers, then the same
 *  consequence the save strip states, then the confirm ask) */
const breadthConsequence = computed(() => {
  const bits: string[] = []
  if (breadth.value) bits.push(breadthNumbers(breadth.value))
  bits.push(consequence.value)
  bits.push('This is above the 10% breadth line: confirm you want a pattern this wide, or narrow the regex.')
  return bits.join(' ')
})

/** U7: the clear consequence — the review's words, the routed count
 *  first (never "return to computed fingerprint matching") */
const clearCopy = computed(() =>
  releaseSentence(customRule.value?.matchCount ?? 0),
)

/** the verb: the stronger promise leads (detached rows named first) */
const saveVerb = computed(() => {
  if (!serverPreview.value) return 'Save pattern'
  if (serverPreview.value.wouldDetach.count) return 'Save and split'
  if (serverPreview.value.wouldAbsorb.count) return 'Save and absorb'
  return 'Save pattern'
})

/** the post-save strip: the server's own answer, in place (A9) */
const savedCopy = computed(() => {
  const r = savedResult.value
  if (!r) return ''
  const bits: string[] = []
  if (r.detached) bits.push(`${r.detached} detached`)
  if (r.attached) bits.push(`${r.attached} attached (from ${r.absorbed} absorbed suggestion${r.absorbed === 1 ? '' : 's'})`)
  if (r.alsoMatch) bits.push(`${r.alsoMatch} also-match elsewhere`)
  return `Saved. ${bits.length ? bits.join(', ') : 'occurrences unchanged'} · Runs tab updated`
})

function reset() {
  // the persisted-draft prefill (S4): the row's stored pair leads in
  // draft mode (the generated pair stays one Reset away); the row's
  // own draft is the starting point the last editor left behind.
  if (isDraft.value && props.draft?.draftPattern) {
    draftMsg.value = props.draft.draftPattern.message
    draftTrace.value = props.draft.draftPattern.trace
  } else {
    draftMsg.value = basePair.value.message
    draftTrace.value = basePair.value.trace
  }
  saveArmed.value = false
  clearArmed.value = false
  serverPreview.value = null
  serverError.value = null
  serverErrorIsDedup.value = false
  breadth.value = null
  breadthMsg.value = ''
  breadthTrace.value = ''
  breadthArmed.value = false
  savedDraftMsg.value = ''
  savedDraftTrace.value = ''
  draftSaved.value = false
}

// --- the live corpus: one batched sample load per subject load ---------------

/** the draft's preview corpus: the suggestion's own sample — no fetch,
 *  nothing else exists to evaluate against (the defect the confirm
 *  would create has no occurrences yet) */
function draftRows(): OccurrenceRow[] {
  const s = props.draft
  if (!s) return []
  return [
    {
      occ: { resultId: s.resultId, caseId: s.caseId, testrunId: '', status: s.sampleStatus || 'unknown', createdAt: s.lastSeenAt },
      message: s.sampleMessage ?? '',
      trace: s.sampleTrace ?? '',
      loaded: true,
    },
  ]
}

async function loadRows() {
  if (isDraft.value) {
    rowSeq++ // retire any in-flight defect fetch
    rows.value = draftRows()
    rowsLoading.value = false
    return
  }
  const mySeq = ++rowSeq
  const recent = corpus()
  rowsLoading.value = true
  const results = await Promise.allSettled(
    recent.map((occ) =>
      api<{ error?: { message?: string; trace?: string } }>(
        `/api/v1/projects/${props.project}/testruns/${occ.testrunId}/results/${occ.resultId}/document`,
      ).then((doc) => ({ occ, message: doc.error?.message ?? '', trace: doc.error?.trace ?? '', loaded: true })),
    ),
  )
  if (mySeq !== rowSeq) return
  rows.value = results.map((r, i) =>
    r.status === 'fulfilled'
      ? r.value
      : { occ: recent[i]!, message: '', trace: '', loaded: false },
  )
  rowsLoading.value = false
}

function schedulePreview() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    debounceTimer = null
    previewRows.value = evaluatePreview(rows.value, draftMsg.value, draftTrace.value)
  }, DEBOUNCE_MS)
}

// the always-on editor prefills at setup (no open step to reset it)
reset()
draftSettled = true // the drafts are real: draft-change may emit

onMounted(() => {
  void loadRows()
  schedulePreview()
  void loadCustoms()
})
onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  stopBackfillPoll()
})

watch(
  subjectId,
  () => {
    // the customs row of the PREVIOUS subject must be gone before the
    // reset prefill runs (round 3's P0): reset() reads basePair, which
    // must already point at the NEW subject's generated pair
    customRule.value = null
    customsMany.value = false
    backfill.value = null
    stopBackfillPoll()
    reset()
    savedResult.value = null // a different subject: the last save's strip goes
    void loadCustoms()
    void loadRows().then(schedulePreview)
  },
)

// a reload of the SAME defect (our own save's emit('changed') among
// them): the drafts re-sync to the fresh current, the post-save
// RESULT STRIP stays in place until the human edits again (A9).
// Draft mode has no reload channel (the suggestion's answer is the
// same row the parent already holds) — the watcher stays defect-only.
watch(
  () => props.defect?.updatedAt,
  () => {
    if (isDraft.value || !props.defect) return
    draftMsg.value = basePair.value.message
    draftTrace.value = basePair.value.trace
    saveArmed.value = false
    clearArmed.value = false
    serverPreview.value = null
    serverError.value = null
  serverErrorIsDedup.value = false
    breadth.value = null
    breadthArmed.value = false
    void loadCustoms()
    void loadRows().then(schedulePreview)
  },
)

// a strip removal re-prioritizes the corpus live (rows swap after the
// doc fetch; the [rows] watcher re-runs the preview)
watch(
  () => props.splitOccurrences,
  () => void loadRows(),
)

// the live layer re-evaluates on every draft change, debounced; a
// draft that drifts from the saved pair retires the last save's
// result strip (basePair — after a save it IS the saved row)
watch([draftMsg, draftTrace, rows], () => {
  if (
    savedResult.value &&
    (draftMsg.value !== basePair.value.message || draftTrace.value !== basePair.value.trace)
  )
    savedResult.value = null
  schedulePreview()
})

// the armed strip describes the CHECKED draft, nothing else: any edit
// that makes the check stale disarms the confirm (the verb would
// otherwise PUT a draft the server never checked, under consequences
// computed for a different one — review fix: the stale save gate)
watch(previewStale, (stale) => {
  if (stale) {
    // S6 (the code review): the breadth confirm disarms with the save
    // confirm — the armed strip describes the CHECKED draft, and the
    // stale hint + an armed strip never render as two strips at once
    saveArmed.value = false
    breadthArmed.value = false
  }
})

/** a handed-over pre-merged pattern (the Broaden-pattern follow-up):
 *  the editor takes it once, then the caller consumes */
watch(
  () => props.prefill,
  (p) => {
    if (!p) return
    draftMsg.value = p.message
    draftTrace.value = p.trace
    saveArmed.value = false
    clearArmed.value = false
    msgField.value?.focus()
    emit('prefill-consumed')
  },
  { immediate: true },
)

/** the `e` key (§2.5): focus the editor */
watch(
  () => props.openHint,
  () => {
    if (!props.openHint) return
    msgField.value?.focus()
  },
)

// the `e` key can arrive BEFORE the editor mounts (the pattern disclosure
// was closed when the hint bumped; the v-if mounts us afterwards) - focus a
// hint that is already non-zero at mount, not just later bumps (V3-C must)
onMounted(() => {
  if (props.openHint) msgField.value?.focus()
})

// --- the helper chips: routed to the focused field ------------------------------

/** the field's own selection report: feeds the helper's chips */
function onSelectionChange(which: 'message' | 'trace', sel: { start: number; end: number; text: string }) {
  activeField.value = which
  selection.value = sel.text
  const draft = which === 'trace' ? draftTrace.value : draftMsg.value
  selectionCtx.value = {
    before: sel.start > 0 ? (draft.slice(sel.start - 1, sel.start) ?? '') : '',
    after: draft.length > sel.end ? (draft.slice(sel.end, sel.end + 1) ?? '') : '',
  }
}

function onInsert(pattern: string) {
  const f = activeField.value === 'trace' ? traceField.value : msgField.value
  f?.insert(pattern)
}

function onEscapeSelection() {
  const f = activeField.value === 'trace' ? traceField.value : msgField.value
  if (!f) return
  const sel = f.selection()
  if (sel.end > sel.start) f.edit(sel.start, sel.end, escapeLiteral(draftOf().value.slice(sel.start, sel.end)))
}

function onGeneralizeSelection(pattern: string) {
  const f = activeField.value === 'trace' ? traceField.value : msgField.value
  if (!f) return
  const sel = f.selection()
  if (sel.end > sel.start) f.edit(sel.start, sel.end, pattern)
}

function draftOf() {
  return activeField.value === 'trace' ? draftTrace : draftMsg
}

// --- the server layer: exact preview + the save gate ----------------------------

async function checkOnServer() {
  if (checking.value || bothEmpty.value || re2Blocked.value || isDraft.value) return
  checking.value = true
  serverError.value = null
  serverErrorIsDedup.value = false
  // stamp the draft THIS request checks, captured BEFORE the request:
  // an edit landing while the check is in flight must leave the
  // answer stamped for the draft it was computed from — never claim
  // the old result describes the new draft (review fix: wrong-draft
  // check stamp)
  const checkedDraft = { message: draftMsg.value, trace: draftTrace.value }
  try {
    // BOTH checks ride the gate: the narrowing buckets (the
    // defect-scoped preview, the delegating alias) AND the tier-0
    // breadth numbers (the mandatory authoring preview — a named row
    // previews its edits, an unnamed pair validates and walks). They
    // are INDEPENDENT: a breadth read that fails degrades (the save's
    // own 409 re-asks with the numbers) and never takes the
    // narrowing answer down with it.
    const [narrowRes, breadthRes] = await Promise.allSettled([
      api<{ data: ServerPreviewData }>(
        `/api/v1/projects/${props.project}/defects/${props.defect!.id}/pattern/preview`,
        { method: 'POST', body: { message: checkedDraft.message, trace: checkedDraft.trace } },
      ),
      previewCustomPattern(props.project, {
        patternId: customRule.value?.id,
        messageRe: checkedDraft.message,
        traceRe: checkedDraft.trace,
      }),
    ])
    if (narrowRes.status === 'fulfilled') {
      serverPreview.value = narrowRes.value.data
      savedDraftMsg.value = checkedDraft.message
      savedDraftTrace.value = checkedDraft.trace
    } else {
      serverPreview.value = null
      serverError.value = String(narrowRes.reason instanceof Error ? narrowRes.reason.message : narrowRes.reason)
      serverErrorIsDedup.value = false
    }
    if (breadthRes.status === 'fulfilled') {
      breadth.value = breadthRes.value
      breadthMsg.value = checkedDraft.message
      breadthTrace.value = checkedDraft.trace
    } else {
      breadth.value = null
    }
    if (narrowRes.status === 'rejected' && breadthRes.status === 'rejected') {
      serverError.value = String(
        breadthRes.reason instanceof Error ? breadthRes.reason.message : breadthRes.reason,
      )
      serverErrorIsDedup.value = false
    }
  } finally {
    checking.value = false
  }
  return serverPreview.value
}

/** SAVE RUNS THE SERVER CHECKS FIRST (A8 #4 + the breadth gate):
 *  the strip's copy is the server's count, never the browser's
 *  estimate — and it only arms for the draft that was just checked
 *  (an edit during the in-flight check leaves the answer stale; the
 *  strip stays away until the human re-runs the gate on the new
 *  draft). A breadth answer above the 10% line arms the CONFIRM
 *  dialog instead (the numbers ride the strip); the save re-sends
 *  with confirmBreadth only after it. */
async function onSaveClick() {
  if (!canSave.value) return
  const checked = await checkOnServer()
  if (!checked || previewStale.value) return
  if (breadth.value?.needsConfirm) breadthArmed.value = true
  else saveArmed.value = true
}

async function save(confirmBreadth = false) {
  if (!canSave.value || previewStale.value) return
  saving.value = true
  try {
    const input = {
      messageRe: draftMsg.value,
      traceRe: draftTrace.value,
      mode: ruleMode.value,
      autoMerge: ruleAutoMerge.value,
      priority: rulePriority.value,
      confirmBreadth,
    }
    const row = customRule.value
      ? await updateCustomPattern(props.project, customRule.value.id, input)
      : await createCustomPattern(props.project, {
          ...input,
          targetDefectId: props.defect!.id,
        })
    customRule.value = row
    customsMany.value = false
    // the narrowing consequence, from the CHECK's counts (the customs
    // verbs answer the saved row, not the buckets — the check already
    // stated exactly what the save applies)
    const detached = serverPreview.value?.wouldDetach.count ?? 0
    const absorbed = serverPreview.value?.wouldAbsorb.count ?? 0
    const attached = serverPreview.value?.wouldAbsorb.count ?? 0
    savedResult.value = {
      detached,
      absorbed,
      attached,
      alsoMatch: serverPreview.value?.wouldAlsoMatch.count ?? 0,
    }
    // the §1.3 #13 after-copy: where the detached rows went + the jump
    if (detached)
      toastStore.success(`${detached} occurrence${detached === 1 ? '' : 's'} went to the Queue.`, {
        label: 'Review',
        run: () => emit('review-queue'),
      })
    else toastStore.success('Pattern saved: occurrences unchanged')
    serverPreview.value = null
    breadth.value = null
    breadthArmed.value = false
    emit('changed')
  } catch (err) {
    // the breadth race: failures landed between check and save — the
    // guard re-arms with the fresh numbers (the confirm is re-asked,
    // never bypassed)
    if (isBreadthRefusal(err)) {
      toastStore.error('The pattern grew broader since the check: confirm the breadth numbers to save.')
      await checkOnServer()
      if (breadth.value?.needsConfirm && !previewStale.value) breadthArmed.value = true
    } else if (isDedupRefusal(err)) {
      // U8: the product copy + the existing row's display id — never
      // the raw cpt_ ULID, never a "server check failed" frame
      const dup = dedupExistingId(err)
      serverErrorIsDedup.value = !!dup
      serverError.value = dup
        ? `${DEDUP_MESSAGE} (${patternShortId(dup)}). Edit it in the Custom patterns section of Defects.`
        : DEDUP_MESSAGE
    } else {
      toastStore.error(`Pattern not saved: ${(err as Error).message}`)
    }
  } finally {
    saving.value = false
    saveArmed.value = false
  }
}

async function clearOverride() {
  if (isDraft.value || !customRule.value) return // nothing to release
  saving.value = true
  try {
    await deleteCustomPattern(props.project, customRule.value.id)
    customRule.value = null
    toastStore.success('Pattern cleared: the results it routed return to normal matching.')
    emit('changed')
  } catch (err) {
    toastStore.error(`Pattern not cleared: ${(err as Error).message}`)
  } finally {
    saving.value = false
    clearArmed.value = false
  }
}
</script>

<template>
  <div
    class="pated"
    data-testid="pattern-editor"
  >
    <!-- round 3's P0: the editor NAMES the rule it edits — once the
         tier-0 row lands, the header carries its display id (the full
         id in the title); the fields below edit THAT rule's pair, not
         the generated starting point -->
    <p
      v-if="!isDraft && customRule"
      class="pat-rule"
      data-testid="pattern-rule-name"
      :title="customRule.id"
    >
      Editing custom pattern <span class="tor-nums">{{ patternShortId(customRule.id) }}</span> · reference: this defect
      <span class="pat-rule-sub">edits below save onto this rule’s pair</span>
    </p>
    <p
      v-if="!isDraft && !defect?.signature && !overridden"
      class="pat-hint"
    >
      No stored signature on this defect: the pattern starts empty (it
      can be written from scratch).
    </p>
    <p
      v-else-if="isDraft && !draft?.signature"
      class="pat-hint"
      data-testid="draft-pattern-empty-hint"
    >
      No stored signature on this suggestion: the draft pattern starts
      empty, and it needs at least one regex to ride the confirm.
    </p>

    <RegexField
      ref="msgField"
      v-model="draftMsg"
      label="Message regex"
      sub="(empty = wildcard)"
      testid="pattern-msg"
      :min-rows="2"
      placeholder="(?i)expected\s+ok\s+got\s+card_declined"
      :invalid="msgInvalid"
      @focus="activeField = 'message'"
      @selection-change="onSelectionChange('message', $event)"
    />
    <RegexField
      ref="traceField"
      v-model="draftTrace"
      label="Trace regex"
      sub="(ordered frames; empty = wildcard)"
      testid="pattern-trace"
      :min-rows="3"
      placeholder="(?i)at\s+shoptests\.checkout"
      :invalid="traceInvalid"
      @focus="activeField = 'trace'"
      @selection-change="onSelectionChange('trace', $event)"
    />

    <p
      v-if="bothEmpty"
      class="pat-err"
    >
      A pattern needs at least one regex (message or trace).
    </p>

    <RegexHelper
      :active="activeField !== null"
      :selection="selection"
      :context="selectionCtx"
      @insert="onInsert"
      @escape-selection="onEscapeSelection"
      @generalize-selection="onGeneralizeSelection"
    />

    <!-- THE CUSTOMS RULE BLOCK (add-custom-patterns): the 2×2 +
         priority for the tier-0 row this editor saves through, with
         this defect as the locked reference — and, when several
         customs target the defect, the honest refusal (the registry
         section owns the many; guessing a row here would mirror the
         delegated verb's 409) -->
    <p
      v-if="!isDraft && customsMany"
      class="pat-err"
      data-testid="pattern-customs-many"
      role="alert"
    >
      Several custom patterns route to this defect: the per-defect editor
      cannot guess which of them “the” pattern is. Edit them in the Custom
      patterns section of Defects.
    </p>
    <CustomRuleControls
      v-else-if="!isDraft"
      v-model:mode="ruleMode"
      v-model:auto-merge="ruleAutoMerge"
      v-model:priority="rulePriority"
      :match-count="customRule?.matchCount ?? null"
      :last-matched-at="customRule?.lastMatchedAt ?? null"
      :disabled="saving || checking"
    />

    <!-- A9: when patterns are evaluated, permanently in sight; in draft
         mode the same slot carries the draft's own law (what the confirm
         does with the edit) -->
    <p
      class="pat-scope"
      data-testid="pattern-scope-note"
    >
      <template v-if="isDraft">
        Draft for the confirm: the edited pair rides the confirm request. The defect the
        confirm creates is born with this pattern, and the signature it would have
        computed stays free. The preview below evaluates the draft against this suggestion’s sample.
      </template>
      <template v-else>
        A custom pattern with this defect as its reference: it matches before
        generated signatures and applies to new failures, this defect’s own
        occurrences and the open Queue suggestions it covers. Saving changes no
        past failure elsewhere; the optional backfill re-checks them. Occurrences
        the pattern narrows away still split off on save.
      </template>
    </p>

    <!-- LIVE layer: the browser's own evaluation, debounced -->
    <div
      class="pat-preview"
      data-testid="browser-preview"
    >
      <h4>
        Browser preview
        <span class="h3-note">{{ isDraft
          ? 'client JS over the suggestion’s sample · not the engine that saves'
          : 'client JS over the occurrences below · not the engine that saves' }}</span>
      </h4>
      <p
        v-if="rowsLoading"
        class="pat-hint"
        aria-busy="true"
      >
        Loading recent failure text…
      </p>
      <p
        v-else-if="!previewable"
        class="pat-hint"
        data-testid="browser-preview-unavailable"
      >
        {{ re2Blocked
          ? 'Preview unavailable: the server rejects this construct, so saving is blocked until it is rewritten.'
          : 'Preview unavailable: the browser cannot compile this regex (RE2-only syntax may still be accepted; Check on server evaluates it exactly).' }}
      </p>
      <p
        v-else-if="!previewRows.length"
        class="pat-hint"
      >
        {{ isDraft ? 'No sample retained to preview against.' : 'No retained occurrences to preview.' }}
      </p>
      <template v-else>
        <p class="pat-hint">
          {{ isDraft
            ? (matchCount === evaluated.length
              ? 'The suggestion’s sample matches the draft.'
              : 'The suggestion’s sample does NOT match the draft: the confirm would create a defect whose pattern does not claim its own first failure.')
            : `${matchCount} of ${evaluated.length} previewed occurrences match the draft; ${detachCount} ${detachCount === 1 ? 'would fall out' : 'would fall out'} on save.` }}
        </p>
        <ul
          class="pat-rows"
          data-testid="browser-preview-rows"
        >
          <li
            v-for="r in previewRows"
            :key="r.occ.resultId"
            class="pat-row"
            :data-testid="`browser-preview-row-${r.occ.resultId}`"
            :class="{ miss: r.loaded && !r.match }"
          >
            <span
              class="pat-mark"
              :class="r.loaded ? (r.match ? 'ok' : 'no') : 'na'"
              :title="r.loaded ? (r.match ? 'matches the draft' : 'does not match the draft') : 'failure text unavailable (retention-pruned)'"
            >
              <!-- the preview's tri-state mark: check / x from the ONE
                   registry; the unloaded middle is the · placeholder -->
              <TorIcon
                v-if="r.loaded"
                :name="r.match ? 'check' : 'x'"
                :size="12"
              />
              <template v-else>·</template>
            </span>
            <div class="pat-row-main">
              <span class="pat-row-msg tor-mono">
                <template v-if="r.span && r.side">{{ r.line.slice(0, r.span[0]) }}<mark class="pat-span">{{ r.line.slice(r.span[0], r.span[1]) }}</mark>{{ r.line.slice(r.span[1]) }}</template>
                <template v-else>{{ r.line || '(no message)' }}</template>
              </span>
            </div>
            <TorStatusChip
              :status="r.occ.status || 'unknown'"
              class="pat-status"
            />
            <span
              v-if="splitIds.has(r.occ.resultId)"
              class="pat-splitmark"
              data-testid="browser-preview-splitmark"
              title="pinned for split (from the compare view): leads the preview"
            >split</span>
            <span class="pat-row-meta tor-nums">case {{ shortId('case', r.occ.caseId) }}</span>
          </li>
        </ul>
        <p class="pat-hint">
          Preview scope: {{ scopeNote }}. {{ RE2_DIVERGENT }} mean different
          things here than on the server.
        </p>
        <p
          v-if="unpreviewable"
          class="pat-hint"
        >
          + {{ unpreviewable }} not previewable (retention-pruned); the
          server re-matches every occurrence on save.
        </p>
      </template>
    </div>

    <!-- EXACT layer: the server check, on click (defect mode only — the
         draft has no defect for the defect-scoped preview endpoint; the
         confirm's own 400 is the server gate for a draft) -->
    <div
      v-if="!isDraft"
      class="pat-server"
    >
      <button
        class="btn tor-hit"
        type="button"
        :disabled="checking || saving || bothEmpty || re2Blocked"
        data-testid="pattern-check-server"
        @click="checkOnServer"
      >
        Check on server
      </button>
      <span
        v-if="checking"
        class="pat-hint"
        aria-busy="true"
      >Compiling with the save's engine…</span>
      <p
        v-if="serverError"
        class="pat-err"
        data-testid="pattern-server-error"
        role="alert"
      >
        <template v-if="serverErrorIsDedup">
          {{ serverError }}
        </template>
        <template v-else>
          Server check failed: {{ serverError }}
        </template>
      </p>
      <ServerPreviewComp
        v-if="serverPreview && !previewStale"
        :result="serverPreview"
        @open-merge="emit('open-merge')"
      />
      <p
        v-else-if="serverPreview && previewStale"
        class="pat-hint"
      >
        The draft changed since this check.
      </p>
    </div>

    <div class="pated-actions">
      <!-- draft mode: no save — the edit rides the confirm (the server
           writes defect + pattern in ONE transaction), so only the
           reset-to-generated verb stays -->
      <button
        v-if="!saveArmed && !isDraft"
        class="btn primary tor-hit"
        type="button"
        :disabled="!canSave"
        data-testid="pattern-save"
        @click="onSaveClick"
      >
        {{ checking ? 'Checking…' : 'Save pattern' }}
      </button>
      <p
        v-if="isDraft"
        class="pat-hint"
        data-testid="draft-pattern-rides-confirm"
      >
        The edit rides the confirm: nothing is saved until the defect
        exists. Save the draft on the row to share it with the next
        reader; a confirm then applies it the moment the defect is created.
      </p>
      <button
        v-if="isDraft"
        class="btn primary tor-hit"
        type="button"
        :disabled="draftSaving || re2Blocked || (bothEmpty && !props.draft?.draftPattern)"
        :title="bothEmpty ? 'Clears the row’s stored draft' : 'PATCHes the pair onto the row; any confirm that creates a defect uses it'"
        data-testid="pattern-draft-save"
        @click="saveRowDraft"
      >
        {{ draftSaving ? 'Saving…' : draftSaved ? 'Draft saved' : 'Save draft on row' }}
      </button>
      <button
        v-if="customRule && !clearArmed"
        class="btn tor-hit"
        type="button"
        :disabled="saving"
        data-testid="pattern-clear"
        @click="clearArmed = true"
      >
        Clear
      </button>
      <button
        v-if="generatedRef && (draftMsg !== generatedRef.message || draftTrace !== generatedRef.trace)"
        class="btn ghost tor-hit"
        type="button"
        data-testid="pattern-reset-generated"
        @click="draftMsg = generatedRef!.message; draftTrace = generatedRef!.trace"
      >
        Reset to generated
      </button>
    </div>

    <!-- the post-save result strip (A9): in place, not only a toast -->
    <p
      v-if="savedResult"
      class="pat-saved"
      data-testid="pattern-saved-strip"
      role="status"
    >
      {{ savedCopy }}
    </p>

    <!-- the optional backfill surface (add-custom-patterns, §6): the
         zero-match CTA (the owner's observability ask) + the job's
         live progress + cancel — the retired re-run verb's
         replacement, stated in the no-backfill law's own words -->
    <div
      v-if="!isDraft && (backfillOffered || (backfill && backfill.state !== 'idle'))"
      class="pat-retriage"
      data-testid="pattern-backfill"
      role="status"
    >
      <template v-if="backfill && backfill.state === 'running'">
        <span class="pat-reti-copy">{{ backfillCopy }}</span>
        <span
          class="pat-reti-bar"
          role="progressbar"
          :aria-valuenow="backfill.scanned"
          :aria-valuemax="Math.max(backfill.total, 1)"
          aria-label="Pattern backfill progress"
        ><span
          class="pat-reti-fill"
          :style="{ transform: `scaleX(${Math.min(1, backfill.scanned / Math.max(backfill.total, 1))})` }"
        /></span>
        <button
          class="btn tor-hit"
          type="button"
          :disabled="backfillStarting"
          data-testid="pattern-backfill-cancel"
          title="Stop the backfill after the current chunk (a re-run resumes for free)"
          @click="cancelBackfill"
        >
          Cancel
        </button>
      </template>
      <template v-else-if="backfill && backfill.state !== 'idle'">
        <span class="pat-reti-copy">{{ backfillCopy }}</span>
        <button
          v-if="backfillOffered"
          class="btn tor-hit"
          type="button"
          :disabled="backfillStarting"
          data-testid="pattern-backfill-rerun"
          title="Replay the project's historical failures through this pattern (chunked, resumable, below consumer priority)"
          @click="runBackfill"
        >
          {{ backfillStarting ? 'Starting…' : 'Run backfill' }}
        </button>
      </template>
      <template v-else>
        <span class="pat-reti-copy">No failure has routed through this pattern yet: it attaches only new failures.</span>
        <button
          class="btn tor-hit"
          type="button"
          :disabled="backfillStarting"
          data-testid="pattern-backfill-run"
          title="Replay the project's historical failures through this pattern (chunked, resumable, below consumer priority)"
          @click="runBackfill"
        >
          {{ backfillStarting ? 'Starting…' : 'Run backfill' }}
        </button>
      </template>
    </div>

    <!-- inline confirms (never a modal): the copy is the SERVER's count -->
    <ConsequenceStrip
      v-if="saveArmed"
      label="Confirm the pattern"
      testid="pattern-save-confirm"
      :copy="consequence"
      :verb="saveVerb"
      verb-testid="pattern-save-confirm-ok"
      primary
      :busy="saving"
      :verb-disabled="!canSave || previewStale"
      @confirm="save()"
      @cancel="saveArmed = false"
    />
    <!-- the breadth confirm (the 10% dialog, inline — the numbers ride
         the strip; the save re-sends with confirmBreadth only after it) -->
    <ConsequenceStrip
      v-if="breadthArmed && breadth"
      label="Confirm the pattern breadth"
      testid="pattern-breadth-confirm"
      :copy="breadthConsequence"
      verb="Save the broad pattern"
      verb-testid="pattern-breadth-confirm-ok"
      primary
      :busy="saving"
      :verb-disabled="!canSave || previewStale"
      @confirm="save(true)"
      @cancel="breadthArmed = false"
    />
    <ConsequenceStrip
      v-if="clearArmed"
      label="Confirm clearing the pattern"
      testid="pattern-clear-confirm"
      :copy="clearCopy"
      verb="Clear pattern"
      verb-testid="pattern-clear-confirm-ok"
      :busy="saving"
      @confirm="clearOverride"
      @cancel="clearArmed = false"
    />
  </div>
</template>

<style scoped>
.pated {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.pat-rule {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.pat-rule .tor-nums {
  color: var(--color-text-primary);
}
.pat-rule-sub {
  margin-left: 6px;
  color: var(--color-text-muted);
}
.pated-actions {
  display: flex;
  align-items: center;
  gap: 6px;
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
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.btn.ghost {
  background: none;
}
.pat-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.pat-err {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.pat-scope {
  margin: 0;
  padding: 6px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.pat-preview,
.pat-server {
  display: flex;
  flex-direction: column;
  gap: 5px;
  align-items: flex-start;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.pat-preview h4 {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
.h3-note {
  font-weight: 400;
  text-transform: none;
  letter-spacing: 0;
  margin-left: 6px;
}
.pat-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  width: 100%;
}
.pat-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 3px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
}
.pat-row:last-child {
  border-bottom: 0;
}
.pat-row.miss .pat-row-msg {
  color: var(--color-text-secondary);
}
.pat-mark {
  flex: none;
  width: 14px;
  text-align: center;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.pat-mark.ok {
  color: var(--color-intent-success-text);
}
.pat-mark.no {
  color: var(--color-intent-danger-text);
}
.pat-row-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.pat-row-msg {
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pat-status {
  flex: none;
}
.pat-row-meta {
  color: var(--color-text-muted);
  white-space: nowrap;
}
.pat-splitmark {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}
.pat-saved {
  margin: 0;
  padding: 6px 10px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
}
/* the re-triage progress strip: the pass's live state + the manual
 * re-run; the bar animates width only, motion-safe */
.pat-retriage {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 6px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  font-size: var(--tor-text-xs);
}
.pat-reti-copy {
  color: var(--color-text-secondary);
}
.pat-reti-bar {
  flex: none;
  width: 160px;
  height: 6px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-control-bg);
  overflow: hidden;
}
.pat-reti-fill {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: var(--tor-radius-pill);
  background: var(--color-intent-primary-bg);
  transform-origin: left;
  /* §6.5: meters animate transform, never width */
  transition: transform var(--tor-motion-base) var(--tor-ease-out);
}
@media (prefers-reduced-motion: reduce) {
  .pat-reti-fill {
    transition: none;
  }
}
/* fix-touch-floors (G): the verbs wrap, so their lines part by what two
 * 44px bands need */
@media (pointer: coarse) {
  .pated-actions {
    row-gap: var(--tor-space-4);
  }
}
/* openspec fix-touch-rest (item 6i): the Regex helper's band, closed, needs
 * room over the Replace switch */
@media (pointer: coarse) {
  .pated > .rxh {
    margin-bottom: var(--tor-space-3);
  }
}
/* fix-touch-floors, lot 3: the editor's other verbs, measured on the
 * defect's Signature tab */
@media (pointer: coarse) {
  /* "Check on server" stands over its answer: its band ends above it */
  .pat-server {
    gap: var(--tor-space-3);
  }
}
</style>
