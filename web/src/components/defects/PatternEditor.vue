<script setup lang="ts">
/**
 * PatternEditor (openspec add-defect-view-refactoring, DESIGN-REDESIGN
 * A8/A9): the ALWAYS-ON pattern editor on the Pattern tab — there is no
 * hidden Edit step, the fields are the editor. Full-width mono fields
 * (RegexField: in-house syntax highlighting, bracket matching, RE2
 * wavy underlines) that grow to fit; a collapsible regex helper with
 * insert chips, escape and generalize-selection; the two preview
 * layers — a LIVE browser preview (debounced, client JS over the
 * defect's own occurrences) and the EXACT server check (POST
 * pattern/preview: wouldDetach / wouldAbsorb / wouldAlsoMatch); and a
 * save that runs the server check FIRST, states its consequences from
 * the server's counts, then shows the result strip in place — the
 * strip is stamped for the exact draft it checked, and ANY edit after
 * it disarms the strip (the copy never describes a different draft).
 * The A9 scope note sits under the editor permanently.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import StatusChip from '@/components/StatusChip.vue'
import TorIcon from '@/components/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import {
  compileClient,
  effectivePattern,
  escapeLiteral,
  RE2_DIVERGENT,
  type OccurrenceRow,
  type SignatureDefect,
  type SignaturePattern,
  type SignatureSuggestion,
} from './signature'
import RegexField from './pattern/RegexField.vue'
import RegexHelper from './pattern/RegexHelper.vue'
import ServerPreviewComp from './pattern/ServerPreview.vue'
import type { ServerPreviewData } from './pattern/ServerPreview.vue'
import { evaluatePreview, type PreviewRow } from './pattern/previewMatch'
import { re2Why } from './pattern/regexTokens'

const props = withDefaults(
  defineProps<{
    project: string
    defect: SignatureDefect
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
  { openSuggestions: () => [], prefill: null, splitOccurrences: () => [], openHint: 0 },
)
const emit = defineEmits<{
  changed: []
  'prefill-consumed': []
  'review-queue': []
  'open-merge': []
}>()
const toastStore = useToastStore()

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
/** the saved strip's numbers: the PUT answer + the pre-save also-match.
 *  In-component state only: "survives reload" means it stays through
 *  the IN-COMPONENT refresh after emit('changed') — the updatedAt
 *  watcher below re-syncs the drafts and keeps this strip in place
 *  until the next edit. A page reload, a remount or switching defects
 *  clears it; persisting that would need a defect store (none exists
 *  today), so the honest reading is exactly that in-place lifetime. */
const savedResult = ref<{ detached: number; attached: number; absorbed: number; alsoMatch: number } | null>(null)

// --- the re-triage progress surface (fix-defect-runs-parity, ask #3):
//     the save kicks an async pass over the project's failures; the
//     editor polls the defect detail's retriage field and states it
//     here (done/total while running, the counts when finished), plus
//     the manual re-run verb (the same save with the current pattern —
//     the pass is idempotent through the wrote-gates) ------------------
const retriage = ref<{
  state: string
  total: number
  scanned: number
  attached: number
  moved: number
} | null>(null)
const rerunning = ref(false)
let retriageTimer: ReturnType<typeof setTimeout> | null = null

function stopRetriagePoll() {
  if (retriageTimer) {
    clearTimeout(retriageTimer)
    retriageTimer = null
  }
}

async function pollRetriage() {
  stopRetriagePoll()
  try {
    const res = await api<{ data: { retriage?: { state: string; total: number; scanned: number; attached: number; moved: number } } }>(
      `/api/v1/projects/${props.project}/defects/${props.defect.id}`,
    )
    const st = res.data.retriage ?? null
    retriage.value = st
    if (st && st.state === 'running') {
      retriageTimer = setTimeout(() => void pollRetriage(), 1000)
    }
  } catch {
    /* the poll is decoration over the pass — a failed read just stops it */
  }
}

/** the manual re-run: PUT the CURRENT pattern — the same verb as a
 *  save (idempotent for an unchanged pair) with the pass re-kicked */
async function rerunRetriage() {
  if (rerunning.value) return
  rerunning.value = true
  try {
    await api(`/api/v1/projects/${props.project}/defects/${props.defect.id}/pattern`, {
      method: 'PUT',
      body: { message: current.value.message, trace: current.value.trace },
    })
    toastStore.success('Re-triage pass started over the project’s failures.')
    emit('changed')
    void pollRetriage()
  } catch (err) {
    toastStore.error(`Re-triage not started: ${(err as Error).message}`)
  } finally {
    rerunning.value = false
  }
}

const retriageCopy = computed(() => {
  const st = retriage.value
  if (!st) return ''
  if (st.state === 'running')
    return `Re-triage: ${st.scanned}/${st.total} failure${st.total === 1 ? '' : 's'} re-checked…`
  if (st.state === 'failed') return 'Re-triage pass failed. Run it again.'
  if (st.state === 'done') {
    const bits: string[] = []
    if (st.attached) bits.push(`${st.attached} attached`)
    if (st.moved) bits.push(`${st.moved} moved here from other defects`)
    return bits.length
      ? `Re-triage finished: ${bits.join(', ')} under the saved pattern.`
      : 'Re-triage finished: the project’s failures already agree with the saved pattern.'
  }
  return ''
})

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

const current = computed(() => effectivePattern(props.defect))
const overridden = computed(() => props.defect.matchSource === 'override')
const bothEmpty = computed(() => !draftMsg.value && !draftTrace.value)
const msgInvalid = computed(() => draftMsg.value !== '' && compileClient(draftMsg.value).invalid)
const traceInvalid = computed(() => draftTrace.value !== '' && compileClient(draftTrace.value).invalid)
const browserLimited = computed(() => msgInvalid.value || traceInvalid.value)
const msgRe2 = computed(() => re2Why(draftMsg.value))
const traceRe2 = computed(() => re2Why(draftTrace.value))
const re2Blocked = computed(() => msgRe2.value !== null || traceRe2.value !== null)
const dirty = computed(
  () => draftMsg.value !== current.value.message || draftTrace.value !== current.value.trace,
)
const canSave = computed(
  () => dirty.value && !bothEmpty.value && !re2Blocked.value && !saving.value && !checking.value,
)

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
  if (d > 0) bits.push(`Narrow the pattern of "${props.defect.title}".`)
  else if (a > 0) bits.push(`Broaden the pattern of "${props.defect.title}".`)
  else bits.push(`Change the pattern of "${props.defect.title}".`)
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
      `• would also match ${also.count} failure${also.count === 1 ? '' : 's'} of the last 20 runs owned by ${also.defects === 1 ? '1 other defect' : `${also.defects} other defects`}. Saving re-triages the project: the ones this pattern claims first move here (the audit records every move).`,
    )
  if (!overridden.value) {
    bits.push(
      'This defect stops fingerprint-matching: from now on the human pattern is authoritative and the abandoned fingerprint shape is unclaimed (no resurrection).',
    )
  }
  bits.push(
    'Saving re-triages the project’s failures through the updated pattern: unattached matches attach, and occurrences it now outranks move here with audit.',
  )
  if (props.defect.occurrences > 5000)
    bits.push(
      `This defect has ${props.defect.occurrences} occurrences; saving may take a while and briefly delays imports.`,
    )
  return bits.join(' ')
})

/** the verb: the stronger promise leads (detached rows named first) */
const saveVerb = computed(() => {
  if (!serverPreview.value) return 'Save pattern'
  if (serverPreview.value.wouldDetach.count) return 'Save and split'
  if (serverPreview.value.wouldAbsorb.count) return 'Save and absorb'
  return 'Save override'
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
  draftMsg.value = current.value.message
  draftTrace.value = current.value.trace
  saveArmed.value = false
  clearArmed.value = false
  serverPreview.value = null
  serverError.value = null
  savedDraftMsg.value = ''
  savedDraftTrace.value = ''
}

// --- the live corpus: one batched sample load per defect load ------------------

async function loadRows() {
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

onMounted(() => {
  void loadRows()
  schedulePreview()
})
onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  stopRetriagePoll()
})

watch(
  () => props.defect.id,
  () => {
    reset()
    savedResult.value = null // a different defect: the last save's strip goes
    void loadRows().then(schedulePreview)
  },
)

// a reload of the SAME defect (our own save's emit('changed') among
// them): the drafts re-sync to the fresh current, the post-save
// RESULT STRIP stays in place until the human edits again (A9)
watch(
  () => props.defect.updatedAt,
  () => {
    draftMsg.value = current.value.message
    draftTrace.value = current.value.trace
    saveArmed.value = false
    clearArmed.value = false
    serverPreview.value = null
    serverError.value = null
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
// draft that drifts from current retires the last save's result strip
watch([draftMsg, draftTrace, rows], () => {
  if (
    savedResult.value &&
    (draftMsg.value !== current.value.message || draftTrace.value !== current.value.trace)
  )
    savedResult.value = null
  schedulePreview()
})

// the armed strip describes the CHECKED draft, nothing else: any edit
// that makes the check stale disarms the confirm (the verb would
// otherwise PUT a draft the server never checked, under consequences
// computed for a different one — review fix: the stale save gate)
watch(previewStale, (stale) => {
  if (stale && saveArmed.value) saveArmed.value = false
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
  if (checking.value || bothEmpty.value || re2Blocked.value) return
  checking.value = true
  serverError.value = null
  // stamp the draft THIS request checks, captured BEFORE the request:
  // an edit landing while the check is in flight must leave the
  // answer stamped for the draft it was computed from — never claim
  // the old result describes the new draft (review fix: wrong-draft
  // check stamp)
  const checkedDraft = { message: draftMsg.value, trace: draftTrace.value }
  try {
    const res = await api<{ data: ServerPreviewData }>(
      `/api/v1/projects/${props.project}/defects/${props.defect.id}/pattern/preview`,
      { method: 'POST', body: { message: checkedDraft.message, trace: checkedDraft.trace } },
    )
    serverPreview.value = res.data
    savedDraftMsg.value = checkedDraft.message
    savedDraftTrace.value = checkedDraft.trace
  } catch (err) {
    serverPreview.value = null
    serverError.value = (err as Error).message
  } finally {
    checking.value = false
  }
  return serverPreview.value
}

/** SAVE RUNS THE SERVER CHECK FIRST (A8 #4): the strip's copy is the
 *  server's count, never the browser's estimate — and it only arms
 *  for the draft that was just checked (an edit during the in-flight
 *  check leaves the answer stale; the strip stays away until the
 *  human re-runs the gate on the new draft) */
async function onSaveClick() {
  if (!canSave.value) return
  const checked = await checkOnServer()
  if (checked && !previewStale.value) saveArmed.value = true
}

async function save() {
  if (!canSave.value || previewStale.value) return
  saving.value = true
  try {
    const res = await api<{ data: { detached: number; absorbed: number; attached: number; retriageStarted?: boolean } }>(
      `/api/v1/projects/${props.project}/defects/${props.defect.id}/pattern`,
      { method: 'PUT', body: { message: draftMsg.value, trace: draftTrace.value } },
    )
    const { detached, absorbed, attached } = res.data
    savedResult.value = {
      detached,
      absorbed,
      attached,
      alsoMatch: serverPreview.value?.wouldAlsoMatch.count ?? 0,
    }
    if (res.data.retriageStarted) void pollRetriage()
    // the §1.3 #13 after-copy: where the detached rows went + the jump
    if (detached)
      toastStore.success(`${detached} occurrence${detached === 1 ? '' : 's'} went to the Queue.`, {
        label: 'Review',
        run: () => emit('review-queue'),
      })
    else if (attached)
      toastStore.success(`${attached} failure${attached === 1 ? '' : 's'} attached from absorbed suggestions.`)
    else toastStore.success('Pattern saved: occurrences unchanged')
    serverPreview.value = null
    emit('changed')
  } catch (err) {
    toastStore.error(`Pattern not saved: ${(err as Error).message}`)
  } finally {
    saving.value = false
    saveArmed.value = false
  }
}

async function clearOverride() {
  saving.value = true
  try {
    await api(`/api/v1/projects/${props.project}/defects/${props.defect.id}/pattern`, {
      method: 'DELETE',
    })
    toastStore.success('Override cleared: computed fingerprint matching is restored')
    emit('changed')
  } catch (err) {
    toastStore.error(`Override not cleared: ${(err as Error).message}`)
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
    <p
      v-if="!defect.signature && !overridden"
      class="pat-hint"
    >
      No stored signature on this defect: the pattern starts empty (an
      override can be written from scratch).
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
      An override needs at least one regex (message or trace).
    </p>

    <RegexHelper
      :active="activeField !== null"
      :selection="selection"
      :context="selectionCtx"
      @insert="onInsert"
      @escape-selection="onEscapeSelection"
      @generalize-selection="onGeneralizeSelection"
    />

    <!-- A9: when patterns are evaluated, permanently in sight -->
    <p
      class="pat-scope"
      data-testid="pattern-scope-note"
    >
      Applies to new uploads, this defect’s own occurrences, open Queue
      suggestions, and, through the re-triage pass a save triggers, the
      project’s failures: matches attach, and occurrences this pattern
      now outranks move here (with audit).
    </p>

    <!-- LIVE layer: the browser's own evaluation, debounced -->
    <div
      class="pat-preview"
      data-testid="browser-preview"
    >
      <h4>
        Browser preview
        <span class="h3-note">client JS over the occurrences below · not the engine that saves</span>
      </h4>
      <p
        v-if="rowsLoading"
        class="pat-hint"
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
        No retained occurrences to preview.
      </p>
      <template v-else>
        <p class="pat-hint">
          {{ matchCount }} of {{ evaluated.length }} previewed occurrences match the draft;
          {{ detachCount }} {{ detachCount === 1 ? 'would fall out' : 'would fall out' }} on save.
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
                :size="11"
              />
              <template v-else>·</template>
            </span>
            <div class="pat-row-main">
              <span class="pat-row-msg tor-mono">
                <template v-if="r.span && r.side">{{ r.line.slice(0, r.span[0]) }}<mark class="pat-span">{{ r.line.slice(r.span[0], r.span[1]) }}</mark>{{ r.line.slice(r.span[1]) }}</template>
                <template v-else>{{ r.line || '(no message)' }}</template>
              </span>
            </div>
            <StatusChip
              :status="r.occ.status || 'unknown'"
              class="pat-status"
            />
            <span
              v-if="splitIds.has(r.occ.resultId)"
              class="pat-splitmark"
              data-testid="browser-preview-splitmark"
              title="pinned for split (from the compare view): leads the preview"
            >split</span>
            <span class="pat-row-meta tor-nums">case {{ r.occ.caseId.slice(0, 8) }}</span>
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

    <!-- EXACT layer: the server check, on click -->
    <div class="pat-server">
      <button
        class="btn"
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
      >Compiling with the save's engine…</span>
      <p
        v-if="serverError"
        class="pat-err"
        data-testid="pattern-server-error"
        role="alert"
      >
        Server check failed: {{ serverError }}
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
      <button
        v-if="!saveArmed"
        class="btn primary"
        type="button"
        :disabled="!canSave"
        data-testid="pattern-save"
        @click="onSaveClick"
      >
        {{ checking ? 'Checking…' : 'Save pattern' }}
      </button>
      <button
        v-if="overridden && !clearArmed"
        class="btn"
        type="button"
        :disabled="saving"
        data-testid="pattern-clear"
        @click="clearArmed = true"
      >
        Clear
      </button>
      <button
        v-if="defect.generatedPattern && (draftMsg !== defect.generatedPattern.message || draftTrace !== defect.generatedPattern.trace)"
        class="btn ghost"
        type="button"
        data-testid="pattern-reset-generated"
        @click="draftMsg = defect.generatedPattern!.message; draftTrace = defect.generatedPattern!.trace"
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

    <!-- the re-triage progress surface (fix-defect-runs-parity): the
         pass the save kicked, done/total while running, the counts when
         finished; the manual re-run verb rides the same strip -->
    <div
      v-if="retriage && retriage.state !== 'idle'"
      class="pat-retriage"
      data-testid="pattern-retriage"
      role="status"
    >
      <template v-if="retriage.state === 'running'">
        <span class="pat-reti-copy">{{ retriageCopy }}</span>
        <span
          class="pat-reti-bar"
          role="progressbar"
          :aria-valuenow="retriage.scanned"
          :aria-valuemax="Math.max(retriage.total, 1)"
          aria-label="Re-triage progress"
        ><span
          class="pat-reti-fill"
          :style="{ width: `${Math.min(100, Math.round((retriage.scanned / Math.max(retriage.total, 1)) * 100))}%` }"
        /></span>
      </template>
      <template v-else>
        <span class="pat-reti-copy">{{ retriageCopy }}</span>
        <button
          class="btn"
          type="button"
          :disabled="rerunning"
          data-testid="pattern-retriage-rerun"
          title="Replay the project's failures through the saved pattern (idempotent): matches attach, moves carry audit"
          @click="rerunRetriage"
        >{{ rerunning ? 'Starting…' : 'Re-run re-triage' }}</button>
      </template>
    </div>

    <!-- inline confirms (never a modal): the copy is the SERVER's count -->
    <ConsequenceStrip
      v-if="saveArmed"
      label="Confirm the pattern override"
      testid="pattern-save-confirm"
      :copy="consequence"
      :verb="saveVerb"
      verb-testid="pattern-save-confirm-ok"
      primary
      :busy="saving"
      :verb-disabled="!canSave || previewStale"
      @confirm="save"
      @cancel="saveArmed = false"
    />
    <ConsequenceStrip
      v-if="clearArmed"
      label="Confirm clearing the pattern override"
      testid="pattern-clear-confirm"
      :copy="`Return &quot;${defect.title}&quot; to computed fingerprint matching. Occurrences the override split off are not merged back; they stay in the Queue for a human.`"
      verb="Clear override"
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
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
  height: 100%;
  border-radius: var(--tor-radius-pill);
  background: var(--color-intent-primary-bg);
  transition: width 200ms cubic-bezier(0.25, 1, 0.5, 1);
}
@media (prefers-reduced-motion: reduce) {
  .pat-reti-fill {
    transition: none;
  }
}
</style>
