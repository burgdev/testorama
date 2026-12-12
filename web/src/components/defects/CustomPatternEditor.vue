<script setup lang="ts">
/**
 * CustomPatternEditor (openspec add-custom-patterns, the UI task 2):
 * the LIGHT customs editor the registry section mounts — the pair
 * (RegexField + the helper chips), the 2×2 block (CustomRuleControls),
 * the MANDATORY breadth preview with the 10% confirm carrying the
 * numbers, and the save/delete verbs against the tier-0 authoring
 * surface. The Signature tab's editor is PatternEditor (the same
 * world plus the occurrence corpus, the narrowing check and the split
 * pins); this one carries the registry rows: a standalone create (no
 * reference: the pattern-born defect lands in the same save) or a
 * row edit with its reference fixed.
 *
 * THE GATES: the save runs the breadth check first and only arms for
 * the draft it checked (an edit disarms, the PatternEditor law); a
 * needsConfirm answer arms the breadth strip (the numbers ride it) —
 * the save re-sends with confirmBreadth only after it; a racing 409
 * re-asks, never bypasses; the dedup 409 surfaces inline (the message
 * names the existing pattern).
 *
 * THE ACCEPT MODE (openspec add-plugin-supplied-rules, task 6; design
 * R-R10): opened on a plugin's proposal (`lifecycle` proposed or
 * auto_merged) the editor is prefilled with the proposal's pair and its
 * save is the ACCEPT (POST .../accept, never a create, never a PATCH):
 * the human becomes the rule's author and the create path's whole law
 * runs on the final shape. The Delete verb is absent on every
 * plugin-origin row (a deleted proposal returns at the plugin's next
 * start; the verb that keeps it away is revoke, in the section). The
 * 409 pattern-not-a-proposal (a second accept, a row that moved on)
 * reads in product words and the section re-reads (`refresh`). Every
 * confirm verb says Accept in this mode (round 3's P2-6: the breadth
 * strip read "Save"); Escape cancels the editor (the strips own their
 * Esc first) and the section returns focus to the row's Accept.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import { shortId } from '@/lib/entityId'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import CustomRuleControls from '@/components/defects/CustomRuleControls.vue'
import RegexField from '@/components/defects/pattern/RegexField.vue'
import RegexHelper from '@/components/defects/pattern/RegexHelper.vue'
import {
  compileClient,
  escapeLiteral,
} from '@/components/defects/signature'
import {
  acceptCustomPattern,
  breadthNumbers,
  createCustomPattern,
  DEDUP_MESSAGE,
  dedupExistingId,
  deleteCustomPattern,
  isBreadthRefusal,
  isDedupRefusal,
  isNotAProposalRefusal,
  isPluginOrigin,
  NOT_A_PROPOSAL_MESSAGE,
  patternShortId,
  previewCustomPattern,
  releaseSentence,
  ruleSentence,
  updateCustomPattern,
  type CustomPattern,
  type CustomPatternMode,
  type CustomPatternPreview,
} from '@/components/defects/customPatterns'
import { re2Why } from '@/components/defects/pattern/regexTokens'

const props = defineProps<{
  project: string
  /** the row under edit; null = a standalone create */
  pattern?: CustomPattern | null
}>()

const emit = defineEmits<{
  /** the row landed (create, edit or accept) */
  saved: [row: CustomPattern]
  /** the row was deleted */
  deleted: [id: string]
  /** the dedup 409 named an existing row: open it (the section's verb) */
  'open-existing': [id: string]
  /** the row moved on under the editor (a 409 pattern-not-a-proposal):
   *  the section re-reads its list; the id is the row's */
  refresh: [id: string]
  cancel: []
}>()

const toastStore = useToastStore()

const isEdit = computed(() => !!props.pattern)
const standalone = computed(() => !props.pattern?.targetDefectId)
/** the accept mode: the row under the editor is a plugin's proposal */
const isAccept = computed(() => props.pattern?.lifecycle === 'proposed' || props.pattern?.lifecycle === 'auto_merged')
/** a plugin-origin row (any lifecycle): Delete is never offered on it */
const isPluginRow = computed(() => !!props.pattern && isPluginOrigin(props.pattern))
/** the verb's words for the commit, by mode */
const commitVerb = computed(() => (isAccept.value ? 'Accept pattern' : isEdit.value ? 'Save pattern' : 'Create pattern'))
/** the breadth confirm's verb: the same act's word in every strip (round
 *  3's P2-6: "Save the broad pattern" under an Accept pattern) */
const breadthVerb = computed(() => (isAccept.value ? 'Accept the broad pattern' : 'Save the broad pattern'))

const draftMsg = ref('')
const draftTrace = ref('')
const ruleMode = ref<CustomPatternMode>('replace')
const ruleAutoMerge = ref(true)
const rulePriority = ref(0)

function reset() {
  const row = props.pattern
  draftMsg.value = row?.messageRe ?? ''
  draftTrace.value = row?.traceRe ?? ''
  ruleMode.value = row?.mode ?? 'replace'
  ruleAutoMerge.value = row?.autoMerge ?? true
  rulePriority.value = row?.priority ?? 0
  breadth.value = null
  breadthMsg.value = ''
  breadthTrace.value = ''
  breadthArmed.value = false
  saveArmed.value = false
  serverError.value = ''
  dedupId.value = ''
}
watch(() => props.pattern?.id, () => reset())
onMounted(() => reset())

const bothEmpty = computed(() => !draftMsg.value && !draftTrace.value)
const msgInvalid = computed(() => draftMsg.value !== '' && compileClient(draftMsg.value).invalid)
const traceInvalid = computed(() => draftTrace.value !== '' && compileClient(draftTrace.value).invalid)
const msgRe2 = computed(() => re2Why(draftMsg.value))
const traceRe2 = computed(() => re2Why(draftTrace.value))
const re2Blocked = computed(() => msgRe2.value !== null || traceRe2.value !== null)

const dirty = computed(() => {
  const row = props.pattern
  // an accept commits the proposal AS PROPOSED or with edits: never
  // blocked for being unchanged (the verb is the accept itself)
  if (!row || isAccept.value) return true
  return (
    draftMsg.value !== row.messageRe ||
    draftTrace.value !== row.traceRe ||
    ruleMode.value !== row.mode ||
    ruleAutoMerge.value !== row.autoMerge ||
    rulePriority.value !== row.priority
  )
})
const canSave = computed(() => dirty.value && !bothEmpty.value && !re2Blocked.value && !saving.value && !checking.value)

// --- the helper chips (routed to the focused field) ---------------------

const msgField = ref<InstanceType<typeof RegexField> | null>(null)
const traceField = ref<InstanceType<typeof RegexField> | null>(null)
const activeField = ref<'message' | 'trace' | null>(null)
const selection = ref('')
const selectionCtx = ref<{ before: string; after: string }>({ before: '', after: '' })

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
  const draft = activeField.value === 'trace' ? draftTrace.value : draftMsg.value
  if (sel.end > sel.start) f.edit(sel.start, sel.end, escapeLiteral(draft.slice(sel.start, sel.end)))
}

function onGeneralizeSelection(pattern: string) {
  const f = activeField.value === 'trace' ? traceField.value : msgField.value
  if (!f) return
  const sel = f.selection()
  if (sel.end > sel.start) f.edit(sel.start, sel.end, pattern)
}

// --- the breadth gate -----------------------------------------------------

const breadth = ref<CustomPatternPreview | null>(null)
const breadthMsg = ref('')
const breadthTrace = ref('')
const breadthArmed = ref(false)
const checking = ref(false)
const serverError = ref('')
/** the dedup 409's existing pattern (rendered as its display form; the
 *  open verb targets the full id) */
const dedupId = ref('')
const saving = ref(false)
const saveArmed = ref(false)
const deleteArmed = ref(false)
/** the verbs the strips are armed from: the strips' Cancel and Escape
 *  return focus to them (the actions row is v-if'd away while a strip
 *  is armed, so the verb that armed it is re-mounted: focus would
 *  otherwise fall to the body) */
const commitBtn = ref<HTMLButtonElement | null>(null)
const deleteBtn = ref<HTMLButtonElement | null>(null)
/** the editor's root: the refused save's focus reads its error verb or
 *  its message field from it (fix-web-followups, design 3) */
const rootEl = ref<HTMLElement | null>(null)

/** THE STRIPS' FOCUS LAW (the UI reviews of record, round 3 and round
 *  5: Escape or Cancel on the accept, save and breadth confirms dropped
 *  focus to the body): the strip closes and the verb that armed it
 *  takes focus back, the commit verb for the save and breadth strips
 *  (both are armed from it), Delete for the delete strip. A success
 *  never calls it: the section owns focus after a landed save.
 *  A DISABLED verb cannot take focus (focus() is a no-op on it, and the
 *  strip that held focus is gone: the body again; sonnet's review of
 *  record, round 6, N2): the draft can turn unsavable under an armed
 *  strip without going stale (the 2x2 block put back to the row's own
 *  shape: not dirty, the checked answer not stale), so the message
 *  field takes focus instead. */
async function cancelStrip(which: 'save' | 'breadth' | 'delete') {
  if (which === 'delete') deleteArmed.value = false
  else if (which === 'breadth') breadthArmed.value = false
  else saveArmed.value = false
  await nextTick()
  const verb = (which === 'delete' ? deleteBtn : commitBtn).value
  if (verb && !verb.disabled) verb.focus({ preventScroll: true })
  else msgField.value?.focus()
}

/** is the armed answer for THIS draft? (the stale gate's law) */
const breadthStale = computed(
  () =>
    breadth.value !== null &&
    (draftMsg.value !== breadthMsg.value || draftTrace.value !== breadthTrace.value),
)

/** S6 (the code review): an edit that makes the checked answer stale
 *  disarms EVERY armed strip — the verb would otherwise PUT a draft
 *  the server never checked, under consequences computed for a
 *  different one, and the stale hint + the armed strip never render
 *  as two strips at once */
watch(breadthStale, (stale) => {
  if (stale) {
    saveArmed.value = false
    breadthArmed.value = false
  }
})

async function checkBreadth() {
  if (checking.value || bothEmpty.value || re2Blocked.value) return null
  checking.value = true
  serverError.value = ''
  const checkedDraft = { message: draftMsg.value, trace: draftTrace.value }
  try {
    breadth.value = await previewCustomPattern(props.project, {
      patternId: props.pattern?.id,
      messageRe: checkedDraft.message,
      traceRe: checkedDraft.trace,
    })
    breadthMsg.value = checkedDraft.message
    breadthTrace.value = checkedDraft.trace
  } catch (err) {
    breadth.value = null
    serverError.value = (err as Error).message
  } finally {
    checking.value = false
  }
  return breadth.value
}

/** the save's confirm copy: the numbers + the 2×2 in product words */
const consequence = computed(() => {
  const bits: string[] = []
  if (breadth.value) bits.push(breadthNumbers(breadth.value))
  else bits.push('Checking how many past failures look like this first: the strip only arms for the checked draft.')
  bits.push(ruleSentence(standalone.value, ruleMode.value, ruleAutoMerge.value, targetName.value))
  if (isAccept.value) bits.push('Accepting makes you its author.')
  else if (!isEdit.value) bits.push('Saving creates the pattern and its defect together.')
  return bits.join(' ')
})

/** U6: the breadth strip carries the FULL consequence — the riskiest
 *  save gets the most explanation (the numbers, the routing sentence,
 *  the creates-a-defect line, then the confirm ask) */
const breadthConsequence = computed(() => {
  const bits: string[] = []
  if (breadth.value) bits.push(breadthNumbers(breadth.value))
  bits.push(ruleSentence(standalone.value, ruleMode.value, ruleAutoMerge.value, targetName.value))
  if (isAccept.value) bits.push('Accepting makes you its author.')
  else if (!isEdit.value) bits.push('Saving creates the pattern and its defect together.')
  bits.push('This is above the 10% breadth line: confirm you want a pattern this wide, or narrow the regex.')
  return bits.join(' ')
})

async function onSaveClick() {
  if (!canSave.value) return
  const checked = await checkBreadth()
  if (!checked || breadthStale.value) return
  if (checked.needsConfirm) breadthArmed.value = true
  else saveArmed.value = true
}

async function save(confirmBreadth = false) {
  if (!canSave.value) return
  saving.value = true
  const row = props.pattern
  // the dedup 409 refused the save: focus follows the refusal once the
  // re-render settled and `saving` cleared (below the finally)
  let refused = false
  try {
    // STANDALONE (the review's finding 1): a row with no target sends
    // NEITHER mode NOR autoMerge — the server's 2×2 law answers 400 to
    // autoMerge on standalone, and mode is meaningless without a ref
    // (the spec's ruling). A create already omits autoMerge; an EDIT
    // must too (pre-fix: every standalone edit PATCHed autoMerge:true
    // and could never save).
    const standalone = !props.pattern?.targetDefectId
    const input = {
      messageRe: draftMsg.value,
      traceRe: draftTrace.value,
      ...(standalone ? {} : { mode: ruleMode.value, autoMerge: ruleAutoMerge.value }),
      priority: rulePriority.value,
      confirmBreadth,
    }
    const landed = row
      ? isAccept.value
        ? await acceptCustomPattern(props.project, row.id, input)
        : await updateCustomPattern(props.project, row.id, input)
      : await createCustomPattern(props.project, { ...input, autoMerge: undefined })
    toastStore.success(
      isAccept.value
        ? 'Pattern accepted: you are its author now.'
        : row
          ? 'Pattern saved.'
          : 'Pattern created: its defect is born with it.',
    )
    breadthArmed.value = false
    saveArmed.value = false
    emit('saved', landed)
  } catch (err) {
    if (isNotAProposalRefusal(err)) {
      // the row moved on under the editor (a second accept, a revoke in
      // another tab): the product words, every strip disarmed, and the
      // section re-reads its list (the row reads as it is now)
      saveArmed.value = false
      breadthArmed.value = false
      serverError.value = NOT_A_PROPOSAL_MESSAGE
      emit('refresh', row?.id ?? '')
    } else if (isBreadthRefusal(err)) {
      toastStore.error('The pattern grew broader since the check: confirm the breadth numbers to save.')
      await checkBreadth()
      // ONE strip at a time (the review's finding 2): the racing 409
      // resolves the save ask and re-arms ONLY the breadth strip —
      // pre-fix both rendered and the plain Create re-sent without
      // confirmBreadth into another 409.
      saveArmed.value = false
      if (breadth.value?.needsConfirm && !breadthStale.value) breadthArmed.value = true
    } else if (isDedupRefusal(err)) {
      // U8: the product copy + a verb that opens the existing row —
      // never the raw cpt_ ULID, never a "server check failed" frame.
      // Round 3's P1-2: the armed confirm RESOLVES under the error —
      // the Create/Save verb and its strip never stay armed beside a
      // refused save (the reader re-runs the gate after the edit)
      saveArmed.value = false
      breadthArmed.value = false
      dedupId.value = dedupExistingId(err)
      serverError.value = DEDUP_MESSAGE
      refused = true
    } else {
      toastStore.error(`Pattern not saved: ${(err as Error).message}`)
    }
  } finally {
    saving.value = false
  }
  if (refused) {
    // ONE tick: the error's verb mounts with `dedupId` in the same tick
    // the strip leaves; the focus reads it after it exists
    await nextTick()
    focusRefusedSave()
  }
}

/** THE REFUSED SAVE'S FOCUS (fix-web-followups, design 3): the dedup
 *  409 disarms the strip whose verb held focus, and that verb unmounts
 *  with the strip, so focus fell to the body. Once the re-render settled
 *  it lands on the error's OWN verb when the refusal named the existing
 *  row, else on the message field (the reader's next edit): never the
 *  body. The error is a role=alert, announced without focus. The commit
 *  verb is NOT the landing (it re-runs the gate into the same refusal);
 *  the other refusals keep their owners (not-a-proposal hands focus to
 *  the section through `refresh`, the breadth 409 re-arms its strip and
 *  ConsequenceStrip focuses its own verb on mount, a generic failure
 *  leaves the strip armed with its verb focused). */
function focusRefusedSave(): void {
  const root = rootEl.value
  if (!root) return
  const verb = root.querySelector<HTMLElement>('[data-testid="custom-pattern-dedup"] button')
  const field = root.querySelector<HTMLElement>('[data-testid="custom-pattern-msg-input"]')
  ;(verb ?? field)?.focus()
}

async function remove() {
  if (!props.pattern) return
  saving.value = true
  try {
    await deleteCustomPattern(props.project, props.pattern.id)
    toastStore.success('Pattern deleted: the results it routed return to normal matching.')
    emit('deleted', props.pattern.id)
  } catch (err) {
    toastStore.error(`Pattern not deleted: ${(err as Error).message}`)
  } finally {
    saving.value = false
    deleteArmed.value = false
  }
}

/** the reference chip's words (edit mode only; a create here is standalone) */
const targetWords = computed(() => {
  const row = props.pattern
  if (!row?.targetDefectId) return ''
  return `Reference: ${row.targetTitle || row.targetDefectId}`
})

/** the routing sentence's subject (U4: the product words name the
 *  target by its display id) */
const targetName = computed(() => {
  const row = props.pattern
  if (!row?.targetDefectId) return 'this defect'
  return shortId('defect', row.targetDefectId)
})

/** the accept hint: the proposal's provenance and what the accept does */
const acceptHint = computed(() => {
  const row = props.pattern
  const key = row?.ruleKey ? ` (key ${row.ruleKey})` : ''
  const who = row?.proposedBy ? row.proposedBy.replace(/^plugin:/, '') : ''
  return `Proposed by plugin ${who}${key}. Accepting makes you its author: the same checks as a new pattern run on the final shape you see, and its defect is born with it unless it exists already.`
})

/** U7: the delete consequence, the review's words — the routed count
 *  first, then the standalone tail */
const deleteCopy = computed(() =>
  releaseSentence(props.pattern?.matchCount ?? 0, standalone.value),
)

/** Esc cancels the ACCEPT editor (round 3's P1-4: the section returns
 *  focus to the row's Accept). The strips own their own Esc and stop it
 *  before it climbs here; the create and edit editors keep the stack's
 *  Esc, which is not this law's. */
function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || !isAccept.value || e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  e.stopPropagation()
  emit('cancel')
}

/** U8: the dedup row's display id (never the raw ULID in the message) */
const dedupDisplay = computed(() => (dedupId.value ? patternShortId(dedupId.value) : ''))
</script>

<template>
  <div
    ref="rootEl"
    class="cpe"
    data-testid="custom-pattern-editor"
    @keydown="onKeydown"
  >
    <p
      v-if="isAccept"
      class="cpe-hint"
      data-testid="custom-pattern-accept-hint"
    >
      {{ acceptHint }}
    </p>
    <p
      v-else-if="!isEdit"
      class="cpe-hint"
      data-testid="custom-pattern-create-hint"
    >
      A standalone pattern: no signature reference. Saving creates its own
      defect together with it, and new failures that match go straight to that defect.
    </p>
    <p
      v-else-if="targetWords"
      class="cpe-hint"
      data-testid="custom-pattern-ref"
      :title="pattern?.targetDefectId"
    >
      {{ targetWords }}
      <TorEntityId
        :id="pattern!.targetDefectId!"
        kind="defect"
        :state="pattern?.targetState"
        class="cpe-refid"
      />
      <template v-if="pattern?.targetState">
        · {{ pattern.targetState }}
      </template>
    </p>

    <RegexField
      ref="msgField"
      v-model="draftMsg"
      label="Message regex"
      sub="(empty = wildcard)"
      testid="custom-pattern-msg"
      :min-rows="2"
      :invalid="msgInvalid"
      @focus="activeField = 'message'"
      @selection-change="onSelectionChange('message', $event)"
    />
    <RegexField
      ref="traceField"
      v-model="draftTrace"
      label="Trace regex"
      sub="(ordered frames; empty = wildcard)"
      testid="custom-pattern-trace"
      :min-rows="3"
      :invalid="traceInvalid"
      @focus="activeField = 'trace'"
      @selection-change="onSelectionChange('trace', $event)"
    />
    <p
      v-if="bothEmpty"
      class="cpe-err"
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

    <CustomRuleControls
      v-model:mode="ruleMode"
      v-model:auto-merge="ruleAutoMerge"
      v-model:priority="rulePriority"
      :standalone="standalone"
      :match-count="pattern?.matchCount ?? null"
      :last-matched-at="pattern?.lastMatchedAt ?? null"
      :disabled="saving || checking"
    />

    <div
      v-if="!saveArmed && !breadthArmed && !deleteArmed"
      class="cpe-actions"
    >
      <button
        v-if="!saveArmed && !breadthArmed"
        ref="commitBtn"
        class="tor-btn primary"
        type="button"
        :disabled="!canSave"
        :data-testid="isAccept ? 'custom-pattern-accept' : 'custom-pattern-save'"
        @click="onSaveClick"
      >
        {{ checking ? 'Checking…' : commitVerb }}
      </button>
      <button
        class="tor-btn ghost small tor-ring-inset"
        type="button"
        :disabled="checking || saving || bothEmpty || re2Blocked"
        data-testid="custom-pattern-check"
        title="Check on the server how many past failures look like this"
        @click="checkBreadth"
      >
        Check breadth
      </button>
      <button
        v-if="isEdit && !deleteArmed && !isPluginRow"
        ref="deleteBtn"
        class="tor-btn ghost small tor-ring-inset"
        type="button"
        :disabled="saving"
        data-testid="custom-pattern-delete"
        @click="deleteArmed = true"
      >
        Delete
      </button>
      <button
        class="tor-btn ghost small tor-ring-inset"
        type="button"
        data-testid="custom-pattern-cancel"
        @click="emit('cancel')"
      >
        Cancel
      </button>
    </div>

    <!-- the breadth numbers, in place (the check's honest answer) —
         HIDDEN while a strip is armed (round 3's P1-4: the strip
         carries the numbers; the word-for-word double never renders) -->
    <p
      v-if="breadth && !breadthStale && !saveArmed && !breadthArmed"
      class="cpe-breadth tor-nums"
      data-testid="custom-pattern-breadth"
      :class="{ warn: breadth.needsConfirm }"
    >
      {{ breadthNumbers(breadth) }}
      <template v-if="breadth.needsConfirm">
        Above the 10% breadth line: saving asks for an explicit confirm.
      </template>
      <template v-else-if="breadth.historicalMatchCount">
        · this pattern matched {{ breadth.historicalMatchCount }} time{{ breadth.historicalMatchCount === 1 ? '' : 's' }} so far<template v-if="breadth.lastMatchedAt">
          , last {{ relTime(breadth.lastMatchedAt) }}
        </template>
      </template>
    </p>
    <p
      v-else-if="breadth && breadthStale"
      class="cpe-hint"
    >
      The draft changed since this check.
    </p>
    <p
      v-if="serverError"
      class="cpe-err"
      data-testid="custom-pattern-error"
      role="alert"
    >
      {{ serverError }}
      <template v-if="dedupDisplay">
        <!-- round 3's P1-3: one unbreakable token — the display id
             never wraps between its prefix and tail -->
        (<span class="tor-nums cpe-dedup-id">{{ dedupDisplay }}</span>)
      </template>
    </p>
    <div
      v-if="dedupId"
      class="cpe-dedup"
      data-testid="custom-pattern-dedup"
    >
      <button
        class="tor-btn ghost small tor-ring-inset"
        type="button"
        @click="emit('open-existing', dedupId)"
      >
        Show the existing pattern
      </button>
    </div>

    <ConsequenceStrip
      v-if="saveArmed"
      :label="isAccept ? 'Confirm accepting the proposal' : 'Confirm the custom pattern'"
      :testid="isAccept ? 'custom-pattern-accept-confirm' : 'custom-pattern-save-confirm'"
      :copy="consequence"
      :verb="commitVerb"
      :verb-testid="isAccept ? 'custom-pattern-accept-confirm-ok' : 'custom-pattern-save-confirm-ok'"
      primary
      tone="plain"
      :busy="saving"
      :verb-disabled="!canSave || breadthStale"
      @confirm="save()"
      @cancel="cancelStrip('save')"
    />
    <ConsequenceStrip
      v-if="breadthArmed && breadth"
      label="Confirm the pattern breadth"
      testid="custom-pattern-breadth-confirm"
      :copy="breadthConsequence"
      :verb="breadthVerb"
      verb-testid="custom-pattern-breadth-confirm-ok"
      primary
      :busy="saving"
      :verb-disabled="!canSave || breadthStale"
      @confirm="save(true)"
      @cancel="cancelStrip('breadth')"
    />
    <ConsequenceStrip
      v-if="deleteArmed"
      label="Confirm deleting the custom pattern"
      testid="custom-pattern-delete-confirm"
      :copy="deleteCopy"
      verb="Delete pattern"
      verb-testid="custom-pattern-delete-confirm-ok"
      :busy="saving"
      @confirm="remove"
      @cancel="cancelStrip('delete')"
    />
  </div>
</template>

<style scoped>
.cpe {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.cpe-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cpe-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.cpe-breadth {
  margin: 0;
  padding: 6px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cpe-breadth.warn {
  border-color: var(--color-intent-warning-border, var(--color-border-default));
  color: var(--color-text-primary);
}
.cpe-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
/* the buttons ride the base families (.tor-btn primary/ghost/small) —
 * no local button chrome (the design-system law); the ref id renders
 * through TorEntityId's own sizing (no local font override) */
.cpe-dedup {
  display: flex;
}
.cpe-dedup-id {
  white-space: nowrap;
}
</style>
