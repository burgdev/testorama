<script setup lang="ts">
/**
 * PatternEditor (openspec add-defect-pattern-ui): the editable-regex form
 * per defect. Prefilled from the defect's effective pattern (override
 * when set, else generated); save PUTs the override with the consequence
 * stated in an inline confirm strip (rows that fall out re-enter triage;
 * open suggestions the pattern covers are absorbed; while overridden the
 * computed fingerprint is unclaimed); clear DELETEs back to computed
 * matching. The split preview evaluates the draft exactly like the
 * server (halfway form, empty side = wildcard) against the real failure
 * text of the most recent occurrences BEFORE any save. No modals: inline
 * confirms for a state-changing move, toasts carry the server's
 * detached/absorbed counts back.
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { DefectOccurrence } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import StatusChip from '@/components/StatusChip.vue'
import TorIcon from '@/components/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import {
  compileClient,
  effectivePattern,
  patternMatches,
  re2Unsupported,
  RE2_DIVERGENT,
  type OccurrenceRow,
  type SignatureDefect,
  type SignaturePattern,
  type SignatureSuggestion,
} from './signature'

const props = withDefaults(
  defineProps<{
    project: string
    defect: SignatureDefect
    occurrences: DefectOccurrence[]
    /** the queue's open suggestions: the absorb (broaden) preview feed */
    openSuggestions?: SignatureSuggestion[]
    /** a pre-merged pattern handed over by a Broaden-pattern toast
     *  (§1.3 #2): the editor opens on it once, then it is consumed */
    prefill?: SignaturePattern | null
    /** increment to open the editor from outside (the `e` key) */
    openHint?: number
  }>(),
  { openSuggestions: () => [], prefill: null, openHint: 0 },
)
const emit = defineEmits<{ changed: []; 'prefill-consumed': []; 'review-queue': [] }>()
const toast = useToastStore()

/** preview bound: the most recent occurrences whose failure text is fetched */
const PREVIEW_LIMIT = 12

const open = ref(false)
const draftMsg = ref('')
const draftTrace = ref('')
const saveArmed = ref(false)
const clearArmed = ref(false)
const saving = ref(false)

const rows = ref<OccurrenceRow[]>([])
const rowsLoading = ref(false)
let rowSeq = 0

const current = computed(() => effectivePattern(props.defect))
const overridden = computed(() => props.defect.matchSource === 'override')
const bothEmpty = computed(() => !draftMsg.value && !draftTrace.value)
const msgInvalid = computed(() => draftMsg.value !== '' && compileClient(draftMsg.value).invalid)
const traceInvalid = computed(() => draftTrace.value !== '' && compileClient(draftTrace.value).invalid)
const browserLimited = computed(() => msgInvalid.value || traceInvalid.value)
/** constructs the SERVER will reject outright (probe-verified: RE2 hard-errors
 *  on lookarounds and backreferences): flagged live, save blocked */
const msgRe2 = computed(() => re2Unsupported(draftMsg.value))
const traceRe2 = computed(() => re2Unsupported(draftTrace.value))
const re2Blocked = computed(() => msgRe2.value !== null || traceRe2.value !== null)
const dirty = computed(
  () => draftMsg.value !== current.value.message || draftTrace.value !== current.value.trace,
)
const canSave = computed(
  () => dirty.value && !bothEmpty.value && !re2Blocked.value && !saving.value,
)

/** the preview's honest evidence base: suppressed while the browser cannot
 *  compile the draft (an RE2-valid/JS-invalid pattern would otherwise show
 *  EVERY row as falling out) */
const previewable = computed(() => !browserLimited.value && !re2Blocked.value)
const evaluated = computed(() => (previewable.value ? rows.value.filter((r) => r.loaded) : []))
const unpreviewable = computed(() => rows.value.filter((r) => !r.loaded).length)
const splitRows = computed(() =>
  evaluated.value.filter(
    (r) => !patternMatches(draftMsg.value, draftTrace.value, r.message, r.trace),
  ),
)
/** the absorb (broaden) preview: open fingerprint suggestions the
 *  draft covers — they are absorbed and confirmed on save (§1.3 #14) */
const absorbRows = computed(() => {
  if (!previewable.value) return []
  return props.openSuggestions.filter(
    (s) =>
      s.kind === 'fingerprint' &&
      s.state === 'open' &&
      !!s.sampleMessage &&
      patternMatches(draftMsg.value, draftTrace.value, s.sampleMessage ?? '', s.sampleTrace ?? ''),
  )
})
const scopeNote = computed(() =>
  props.occurrences.length > PREVIEW_LIMIT
    ? ` the ${PREVIEW_LIMIT} most recent of ${props.occurrences.length} retained occurrences`
    : ` all ${props.occurrences.length} retained occurrence${props.occurrences.length === 1 ? '' : 's'}`,
)

/** the save-confirm consequence, derived from the preview evidence —
 *  the §1.3 #13/#14 exact copy, decided by preview: a draft rows fall
 *  out of = the split copy; open suggestions it covers = the broaden
 *  group; both kinds of change show both groups */
const consequence = computed(() => {
  const bits: string[] = []
  const x = previewable.value ? splitRows.value.length : 0
  const y = previewable.value ? evaluated.value.length : 0
  const a = previewable.value ? absorbRows.value.length : 0
  if (x > 0) bits.push(`Narrow the pattern of "${props.defect.title}".`)
  else if (a > 0) bits.push(`Broaden the pattern of "${props.defect.title}".`)
  else bits.push(`Change the pattern of "${props.defect.title}".`)
  if (x > 0)
    bits.push(
      `• ${x} of ${y} previewed occurrences no longer match and go back to the Queue as new suggestions.`,
    )
  if (previewable.value && unpreviewable.value)
    bits.push(`• ${unpreviewable.value} occurrences could not be checked (pruned by retention).`)
  if (x > 0) bits.push('• Failures of the old shape will never re-attach here; they arrive as suggestions.')
  if (a > 0) {
    bits.push(
      `• ${a} open suggestion${a === 1 ? ' it covers is' : 's it covers are'} absorbed and confirmed.`,
    )
    bits.push('• Future failures of those shapes attach here without triage.')
  }
  if (!previewable.value) {
    bits.push('Saving re-matches this defect\'s occurrences on the server.')
    bits.push(
      `The browser cannot evaluate this regex, so the preview is unavailable; the server validates it on save. ${RE2_DIVERGENT} mean different things in the browser preview even when they compile.`,
    )
  }
  if (!overridden.value) {
    bits.push(
      'This defect stops fingerprint-matching: from now on the human pattern is authoritative and the abandoned fingerprint shape is unclaimed (no resurrection).',
    )
  }
  // §1.4: the re-match cost warning above 5k occurrences (a warning,
  //  never a block)
  if (props.defect.occurrences > 5000)
    bits.push(
      `This defect has ${props.defect.occurrences} occurrences; saving may take a while and briefly delays imports.`,
    )
  return bits.join(' ')
})

/** the verb: the stronger promise leads (detached rows named first) */
const saveVerb = computed(() => {
  if (previewable.value && splitRows.value.length) return 'Save and split'
  if (previewable.value && absorbRows.value.length) return 'Save and absorb'
  return 'Save override'
})

function reset() {
  draftMsg.value = current.value.message
  draftTrace.value = current.value.trace
  saveArmed.value = false
  clearArmed.value = false
}

watch(
  () => [props.defect.id, props.defect.updatedAt],
  () => {
    open.value = false
    reset()
  },
)

/** a handed-over pre-merged pattern (the §1.3 #2 Broaden-pattern
 *  follow-up): the editor opens on it once, then the caller consumes */
watch(
  () => props.prefill,
  (p) => {
    if (!p) return
    draftMsg.value = p.message
    draftTrace.value = p.trace
    saveArmed.value = false
    clearArmed.value = false
    open.value = true
    void loadRows()
    emit('prefill-consumed')
  },
  { immediate: true },
)

/** the `e` key (§2.5): open the editor */
watch(
  () => props.openHint,
  () => {
    if (!props.openHint) return
    openEditor()
  },
)

function openEditor() {
  reset()
  open.value = true
  void loadRows()
}

/** fetches the failure text of the most recent occurrences (the per-result
 *  document endpoint) so the preview evaluates the real thing */
async function loadRows() {
  const mySeq = ++rowSeq
  const recent = props.occurrences.slice(0, PREVIEW_LIMIT)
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
      : { occ: recent[i], message: '', trace: '', loaded: false },
  )
  rowsLoading.value = false
}

function firstLine(text: string, max = 90): string {
  const l = text.split('\n')[0] ?? ''
  return l.length > max ? l.slice(0, max) + '…' : l
}

async function save() {
  if (!canSave.value) return
  saving.value = true
  try {
    const res = await api<{ data: { detached: number; absorbed: number } }>(
      `/api/v1/projects/${props.project}/defects/${props.defect.id}/pattern`,
      { method: 'PUT', body: { message: draftMsg.value, trace: draftTrace.value } },
    )
    const { detached, absorbed } = res.data
    // the §1.3 #13 after-copy: where the detached rows went + the jump
    if (detached)
      toast.success(`${detached} occurrence${detached === 1 ? '' : 's'} went to the Queue.`, {
        label: 'Review',
        run: () => emit('review-queue'),
      })
    else if (absorbed)
      toast.success(`${absorbed} suggestion${absorbed === 1 ? '' : 's'} absorbed and confirmed.`)
    else toast.success('Pattern saved: occurrences unchanged')
    open.value = false
    emit('changed')
  } catch (err) {
    toast.error(`Pattern not saved: ${(err as Error).message}`)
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
    toast.success('Override cleared: computed fingerprint matching is restored')
    open.value = false
    emit('changed')
  } catch (err) {
    toast.error(`Override not cleared: ${(err as Error).message}`)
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
    <!-- quiet view: what matches today + the way in -->
    <div
      v-if="!open"
      class="pated-quiet"
    >
      <p class="pat-line">
        <span class="pat-k">matching</span>
        <template v-if="overridden && defect.patternOverride">
          human pattern override
          <span
            v-if="defect.patternOverride.updatedBy"
            class="pat-when"
          >by {{ defect.patternOverride.updatedBy }}</span>
        </template>
        <template v-else>
          computed fingerprint (message + trace normalized-identical)
        </template>
      </p>
      <div class="pated-actions">
        <button
          class="btn"
          type="button"
          data-testid="pattern-edit-open"
          @click="openEditor"
        >
          <TorIcon
            name="pencil"
            :size="11"
          />
          Edit pattern
        </button>
        <button
          v-if="overridden"
          class="btn ghost"
          type="button"
          data-testid="pattern-clear-open"
          @click="clearArmed = true"
        >
          Clear override
        </button>
      </div>
    </div>

    <template v-else>
      <p
        v-if="!defect.signature && !overridden"
        class="pat-hint"
      >
        No stored signature on this defect: the pattern starts empty (an
        override can be written from scratch).
      </p>

      <div class="pat-field">
        <label
          class="pat-label"
          :for="`pat-msg-${defect.id}`"
        >Message regex <span class="pat-sub">(empty = wildcard)</span></label>
        <input
          :id="`pat-msg-${defect.id}`"
          v-model="draftMsg"
          class="pat-input tor-mono"
          type="text"
          spellcheck="false"
          autocomplete="off"
          data-testid="pattern-msg-input"
          :aria-invalid="msgInvalid"
          :aria-describedby="msgInvalid ? `pat-msg-err-${defect.id}` : undefined"
        >
        <p
          v-if="msgInvalid"
          :id="`pat-msg-err-${defect.id}`"
          class="pat-err"
          role="alert"
        >
          The browser cannot parse this regex. RE2-only syntax may still be
          accepted by the server; otherwise saving fails with its error.
        </p>
        <p
          v-if="msgRe2"
          class="pat-err"
          data-testid="pattern-msg-re2"
          role="alert"
        >
          The server's engine (RE2) does not support {{ msgRe2 }}: saving will
          be rejected. Rewrite the pattern without them.
        </p>
      </div>
      <div class="pat-field">
        <label
          class="pat-label"
          :for="`pat-trace-${defect.id}`"
        >Trace regex <span class="pat-sub">(ordered frames; empty = wildcard)</span></label>
        <input
          :id="`pat-trace-${defect.id}`"
          v-model="draftTrace"
          class="pat-input tor-mono"
          type="text"
          spellcheck="false"
          autocomplete="off"
          data-testid="pattern-trace-input"
          :aria-invalid="traceInvalid"
          :aria-describedby="traceInvalid ? `pat-trace-err-${defect.id}` : undefined"
        >
        <p
          v-if="traceInvalid"
          :id="`pat-trace-err-${defect.id}`"
          class="pat-err"
          role="alert"
        >
          The browser cannot parse this regex. RE2-only syntax may still be
          accepted by the server; otherwise saving fails with its error.
        </p>
        <p
          v-if="traceRe2"
          class="pat-err"
          data-testid="pattern-trace-re2"
          role="alert"
        >
          The server's engine (RE2) does not support {{ traceRe2 }}: saving will
          be rejected. Rewrite the pattern without them.
        </p>
      </div>
      <p
        v-if="bothEmpty"
        class="pat-err"
      >
        An override needs at least one regex (message or trace).
      </p>

      <!-- the split preview: which rows re-enter triage under the draft -->
      <div
        class="pat-preview"
        data-testid="split-preview"
      >
        <h4>
          Split preview
          <span class="h3-note">evaluated like the server, before saving</span>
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
          data-testid="split-preview-unavailable"
        >
          Preview unavailable: browser regex limits ({{ RE2_DIVERGENT }} also
          mean different things in the browser). The server validates and
          re-matches on save.
        </p>
        <p
          v-else-if="!rows.length"
          class="pat-hint"
        >
          No retained occurrences to preview.
        </p>
        <template v-else-if="splitRows.length">
          <p class="pat-hint">
            {{ splitRows.length }} of {{ evaluated.length }} previewed rows will
            re-enter the matching order on save (they may attach to another
            defect or open as new suggestions):
          </p>
          <ul
            class="pat-rows"
            data-testid="split-preview-rows"
          >
            <li
              v-for="r in splitRows"
              :key="r.occ.resultId"
              class="pat-row"
            >
              <StatusChip :status="r.occ.status || 'unknown'" />
              <div class="pat-row-main">
                <span
                  class="pat-row-msg tor-mono"
                  :title="r.message || '(no message)'"
                >{{ firstLine(r.message) || '(no message)' }}</span>
                <span
                  v-if="r.trace"
                  class="pat-row-tr tor-mono"
                  :title="r.trace"
                >{{ firstLine(r.trace, 80) }}</span>
              </div>
              <span class="pat-row-meta tor-nums">case {{ r.occ.caseId.slice(0, 8) }}</span>
            </li>
          </ul>
        </template>
        <p
          v-else
          class="pat-hint"
          data-testid="split-preview-clear"
        >
          All {{ evaluated.length }} previewed rows stay claimed by the draft pattern.
        </p>
        <p
          v-if="scopeNote"
          class="pat-hint"
        >
          Preview scope:{{ scopeNote }}.
        </p>
        <p
          v-if="previewable && unpreviewable"
          class="pat-hint"
        >
          + {{ unpreviewable }} not previewable (retention-pruned); the server
          re-matches every occurrence on save.
        </p>
      </div>

      <div class="pated-actions">
        <button
          v-if="!saveArmed"
          class="btn primary"
          type="button"
          :disabled="!canSave"
          data-testid="pattern-save"
          @click="saveArmed = true"
        >
          Save pattern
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
        <button
          class="btn ghost"
          type="button"
          :disabled="saving"
          @click="open = false; reset()"
        >
          Cancel
        </button>
      </div>
    </template>

    <!-- inline confirms (never a modal): outside the branches so the quiet
         view's Clear arms the strip too. The shared ConsequenceStrip
         (add-defect-view-refactoring §1.2) carries the frame; the copy is
         the §1.3 #13/#14 exact text, decided by the preview -->
    <ConsequenceStrip
      v-if="saveArmed"
      label="Confirm the pattern override"
      testid="pattern-save-confirm"
      :copy="consequence"
      :verb="saveVerb"
      verb-testid="pattern-save-confirm-ok"
      primary
      :busy="saving"
      :verb-disabled="!canSave"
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
.pated-quiet {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.pat-line {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.pat-k {
  display: inline-block;
  min-width: 76px;
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.pat-when {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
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
.pat-field {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.pat-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.pat-sub {
  color: var(--color-text-muted);
}
.pat-input {
  height: 30px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
}
.pat-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.pat-input[aria-invalid='true'] {
  border-color: var(--color-status-failed-border, var(--color-intent-danger));
}
.pat-err {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.pat-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.pat-preview {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.pat-preview h4 {
  margin: 0;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.pat-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.pat-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 4px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
}
.pat-row:last-child {
  border-bottom: 0;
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
.pat-row-tr {
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pat-row-meta {
  color: var(--color-text-muted);
  white-space: nowrap;
}
</style>
