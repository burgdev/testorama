<script setup lang="ts">
/**
 * QueueDetail (OWNER RULING 2 / U1+U2): the triage suggestion's detail
 * pane in the unified registry — the detail half of the retired
 * QueueLane, unchanged in its tier logic. The ruling: "the detail
 * content is for all almost the same. Queue needs confirm and a…"
 * — the PRIMARY VERB is Confirm (its label follows the tier: Verify for
 * verify rows, Merge for message-tier rows), and the §1.3 T1/T2 tiers
 * ride exactly where they did:
 *
 *   - confirm-as-new: T2 strip when the suggestion has more than one
 *     occurrence, otherwise T0 immediate (§1.3 #1);
 *   - message-tier merge: the T2 strip carries the #2 copy, and the
 *     shell's toast offers Broaden pattern (handed to the target's
 *     PatternEditor);
 *   - dismiss: T2 with the optional note field (§1.3 #3), with the
 *     verify-kind variant.
 *
 * A row-level Confirm button arms the strip here via `arm` (U2: the
 * row's verb selects the row AND presents the consequence first —
 * never a silent fire).
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { HistoryItem, ListEnvelope } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import { shortRunId } from '@/lib/runIdentity'
import StatusChip from '@/components/StatusChip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import { queueVerb } from '@/components/defects/registryRows'
import {
  generatePatterns,
  type SignatureSuggestion,
} from '@/components/defects/signature'

const props = defineProps<{
  project: string
  suggestion: SignatureSuggestion
  /** id of the in-flight action (disables its controls) */
  acting: string
  /** arm the confirm path on mount/next change (U2: a row verb that
   *  needs its T2 strip opens it here) */
  arm?: 'confirm' | null
}>()

const emit = defineEmits<{
  confirm: [s: SignatureSuggestion]
  dismiss: [s: SignatureSuggestion, note: string]
  'open-defect': [id: string]
}>()

/** the suggestion popover's generated pair: suggestions carry the stored
 *  signature, the regex pair is generated client-side (the GeneratePatterns
 *  port) — identical to what the created defect will carry */
function suggestionGenerated(s: SignatureSuggestion) {
  return s.signature ? generatePatterns(s.signature) : { message: '', trace: '' }
}

/** message-tier rows (confidence medium, candidate linked) are one-click
 *  MERGES on the confirm endpoint: attach + case link, no fingerprint rewrite */
const queueMerge = computed(() => {
  const s = props.suggestion
  return s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
})
/** the fingerprint-tier, no-candidate row: confirm creates a new defect */
const confirmAsNew = computed(() => {
  const s = props.suggestion
  return s.kind === 'fingerprint' && s.confidence !== 'medium' && !s.defectId
})
/** §1.3 #1: T2 when the suggestion has more than one occurrence */
const confirmNeedsStrip = computed(
  () => confirmAsNew.value && (props.suggestion.occurrences ?? 0) > 1,
)
const verb = computed(() => queueVerb(props.suggestion))
const confirmTitle = computed(() => {
  const s = props.suggestion
  if (s.kind === 'verify')
    return 'Verify the defect: the withinDays bound passed without N consecutive green runs'
  if (queueMerge.value)
    return 'One-click merge: attach this occurrence, link the case, policy-mute it. The fingerprint is not rewritten.'
  return `Confirm: create the known defect, link the case, attach, policy-mute (${s.category})`
})

// --- the T2 strips (§1.3 #1/#2/#3): armed in place, never a modal -------

const strip = ref<'' | 'confirm' | 'merge' | 'dismiss'>('')
const note = ref('')
/** the merge candidate's title (fetched on arm; the id prefix degrades) */
const candidateTitle = ref('')
let candSeq = 0

async function armMerge(s: SignatureSuggestion) {
  strip.value = 'merge'
  note.value = ''
  candidateTitle.value = s.defectId!.slice(0, 10)
  const mySeq = ++candSeq
  try {
    const res = await api<{ data: { defect: { title: string } } }>(
      `/api/v1/projects/${props.project}/defects/${s.defectId}`,
    )
    if (mySeq === candSeq) candidateTitle.value = res.data.defect.title
  } catch {
    /* the id prefix stands in */
  }
}

function onConfirmClick() {
  const s = props.suggestion
  if (queueMerge.value) {
    void armMerge(s)
    return
  }
  if (confirmNeedsStrip.value) {
    strip.value = 'confirm'
    note.value = ''
    return
  }
  emit('confirm', s)
}

function onDismissClick() {
  strip.value = 'dismiss'
  note.value = ''
}

function confirmStrip() {
  const s = props.suggestion
  if (!s) return
  const which = strip.value
  strip.value = ''
  if (which === 'dismiss') emit('dismiss', s, note.value)
  else emit('confirm', s)
}

/** a suggestion switch resets the armed strips; a row-verb arm presents
 *  the consequence path for the NEW row (U2) */
watch(
  () => props.suggestion?.id,
  () => {
    strip.value = ''
    note.value = ''
    if (props.arm === 'confirm') onConfirmClick()
  },
  { immediate: true },
)

/** §1.3 #1: the occurrences count; the across-<k>-cases clause needs a
 *  per-suggestion case count the payload does not carry (dropped, never
 *  invented) */
const confirmStripLines = computed(() => {
  const s = props.suggestion
  if (!s) return []
  return [
    `Create defect "${s.sampleMessage?.split('\n')[0]?.slice(0, 60) || s.id.slice(0, 12)}" from this failure shape.`,
    `• ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attach now.`,
    '• Future failures with the same signature attach automatically and skip triage.',
  ]
})

/** §1.3 #2: the old callout's promise, as the strip */
const mergeStripLines = computed(() => {
  const s = props.suggestion
  if (!s) return []
  return [
    `Attach this failure to "${candidateTitle.value}" and link case ${(s.caseId || '').slice(0, 14)}.`,
    "• The defect's pattern does not change: the next failure of this shape arrives as a suggestion again.",
    '• To make this permanent, broaden the pattern on the defect.',
  ]
})

/** §1.3 #3: the reminting copy (consumer-verified: the fingerprint
 *  unique index is partial on state='open', so a dismissed row never
 *  blocks a fresh suggestion); verify-kind rows pin to their anchor */
const dismissStripLines = computed(() => {
  const s = props.suggestion
  if (!s) return []
  if (s.kind === 'verify')
    return ['Keep waiting for evidence. This row does not come back for the same fix.']
  return [
    `Dismiss this suggestion. The ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} stay unassigned.`,
    'A later failure of the same shape opens a new suggestion.',
  ]
})

const affected = ref<HistoryItem[]>([])
const affectedLoading = ref(false)
let affSeq = 0

watch(
  () => [props.project, props.suggestion?.caseId],
  async ([, caseId]) => {
    affected.value = []
    if (!caseId) return
    const mySeq = ++affSeq
    affectedLoading.value = true
    try {
      const env = await api<ListEnvelope<HistoryItem>>(
        `/api/v1/projects/${props.project}/testcases/${caseId}/results`,
        { params: { limit: 8, order: 'created:desc' } },
      )
      if (mySeq === affSeq) affected.value = env.data
    } catch {
      /* the history is context, not a gate — the pane renders without it */
    } finally {
      if (mySeq === affSeq) affectedLoading.value = false
    }
  },
  { immediate: true },
)

/** the row's merge candidate, when the wire pins one (the kind token) */
const kindToken = computed(() => {
  const s = props.suggestion
  if (s.kind === 'verify') return 'verify suggestion'
  if (queueMerge.value) return 'fingerprint suggestion · merge candidate'
  return `${s.kind} suggestion`
})
</script>

<template>
  <div
    class="qdetail"
    data-testid="triage-detail"
  >
    <div class="detail-head">
      <div class="detail-head-main">
        <DefectStatusGlyph status="queue" />
        <span class="kind-token">{{ kindToken }}</span>
        <StatusChip :status="suggestion.sampleStatus || 'unknown'" />
      </div>
      <div class="qactions">
        <button
          class="btn primary"
          type="button"
          :disabled="acting === suggestion.id"
          :title="confirmTitle"
          data-testid="triage-confirm"
          @click="onConfirmClick"
        >
          {{ verb }}
        </button>
        <button
          class="btn"
          type="button"
          :disabled="acting === suggestion.id"
          data-testid="triage-dismiss"
          @click="onDismissClick"
        >
          Dismiss
        </button>
      </div>
    </div>

    <!-- the T2 strips (§1.3 #1/#2/#3), in place under the actions -->
    <ConsequenceStrip
      v-if="strip === 'confirm'"
      label="Confirm this suggestion as a new defect"
      testid="queue-confirm-strip"
      verb="Create defect"
      verb-testid="queue-confirm-strip-ok"
      primary
      :busy="acting === suggestion.id"
      @confirm="confirmStrip"
      @cancel="strip = ''"
    >
      <template #consequence>
        <p
          v-for="(line, i) in confirmStripLines"
          :key="i"
          class="t2-copy"
        >
          {{ line }}
        </p>
      </template>
    </ConsequenceStrip>
    <ConsequenceStrip
      v-if="strip === 'merge'"
      label="Confirm the merge into the candidate defect"
      testid="queue-merge-strip"
      :verb="`Merge into &quot;${candidateTitle}&quot;`"
      verb-testid="queue-merge-strip-ok"
      primary
      :busy="acting === suggestion.id"
      @confirm="confirmStrip"
      @cancel="strip = ''"
    >
      <template #consequence>
        <p
          v-for="(line, i) in mergeStripLines"
          :key="i"
          class="t2-copy"
        >
          {{ line }}
        </p>
      </template>
    </ConsequenceStrip>
    <ConsequenceStrip
      v-if="strip === 'dismiss'"
      label="Confirm dismissing this suggestion"
      testid="queue-dismiss-strip"
      verb="Dismiss"
      verb-testid="queue-dismiss-strip-ok"
      primary
      :busy="acting === suggestion.id"
      @confirm="confirmStrip"
      @cancel="strip = ''"
    >
      <template #consequence>
        <p
          v-for="(line, i) in dismissStripLines"
          :key="i"
          class="t2-copy"
        >
          {{ line }}
        </p>
      </template>
      <template #fields>
        <label class="dn-field">
          <span>Note (optional)</span>
          <input
            v-model="note"
            type="text"
            maxlength="200"
            data-testid="queue-dismiss-note"
          >
        </label>
      </template>
    </ConsequenceStrip>

    <p class="dmsg">
      {{ suggestion.sampleMessage || '(no sample message)' }}
    </p>

    <dl
      v-if="suggestion.kind !== 'verify'"
      class="dfacts"
    >
      <div>
        <dt>Fingerprint</dt>
        <dd class="tor-mono">
          {{ suggestion.fingerprint || suggestion.id }}
        </dd>
      </div>
      <div v-if="suggestion.signature">
        <dt>Signature</dt>
        <dd>
          <SignaturePopover
            variant="suggestion"
            :signature="suggestion.signature"
            :generated="suggestionGenerated(suggestion)"
            :sample-message="suggestion.sampleMessage"
            :sample-trace="suggestion.sampleTrace"
            :merge-candidate-id="suggestion.defectId ?? ''"
          />
        </dd>
      </div>
      <div>
        <dt>Occurrences</dt>
        <dd class="tor-nums">
          {{ suggestion.occurrences }}× · first {{ relTime(suggestion.firstSeenAt) }}
          · last {{ relTime(suggestion.lastSeenAt) }}
        </dd>
      </div>
      <div>
        <dt>Category</dt>
        <dd>{{ suggestion.category }}</dd>
      </div>
      <div>
        <dt>Case</dt>
        <dd>
          <router-link
            class="tor-mono dlink"
            :to="{ name: 'case-detail', params: { project: project, caseId: suggestion.caseId } }"
          >{{ suggestion.caseId.slice(0, 14) }}</router-link>
        </dd>
      </div>
    </dl>

    <!-- verify rows: the defect, not a case, is the subject -->
    <dl
      v-if="suggestion.kind === 'verify'"
      class="dfacts"
    >
      <div>
        <dt>Defect</dt>
        <dd>
          <button
            class="dlink"
            type="button"
            title="open the defect"
            @click="emit('open-defect', suggestion.defectId || '')"
          >
            {{ suggestion.defectId }}
          </button>
        </dd>
      </div>
      <div>
        <dt>Decision</dt>
        <dd>Verify now, or dismiss to keep waiting (never re-surfaces on this fix)</dd>
      </div>
    </dl>

    <details
      v-if="suggestion.sampleTrace"
      class="dtrace"
    >
      <summary>Sample trace</summary>
      <pre class="tor-mono">{{ suggestion.sampleTrace }}</pre>
    </details>

    <section
      class="affected"
      aria-label="Affected results"
    >
      <h3>Affected results <span class="tor-nums affected-n">{{ affected.length }}</span></h3>
      <p
        v-if="affectedLoading"
        class="affected-note"
      >
        loading runs…
      </p>
      <p
        v-else-if="!affected.length"
        class="affected-note"
      >
        No retained runs for this case yet.
      </p>
      <ul
        v-else
        class="arows"
        data-testid="triage-affected"
      >
        <li
          v-for="h in affected"
          :key="h.id"
          class="arow"
        >
          <StatusLabel :status="h.status" />
          <router-link
            class="arow-testrun tor-mono"
            :to="{ name: 'testrun-report', params: { project: project, testrunId: h.testrun.id }, hash: `#${h.id}` }"
            :title="`open this exact test in ${h.testrun.externalRef ? `${h.testrun.externalRef} (${h.testrun.id})` : h.testrun.id}`"
          >{{ h.testrun.externalRef || h.testrun.title || shortRunId(h.testrun.id) }}</router-link>
          <span
            v-if="h.message"
            class="arow-msg"
            :title="h.message"
          >{{ h.message }}</span>
          <span class="arow-meta tor-nums">{{ humanDuration(h.duration) }} · {{ relTime(h.createdAt) }}</span>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.qdetail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-5);
  max-width: 78ch;
}
.detail-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  justify-content: space-between;
  flex-wrap: wrap;
}
.detail-head-main {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  flex-wrap: wrap;
}
.kind-token {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.qactions {
  display: flex;
  gap: 6px;
}
.dlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.dlink:hover {
  text-decoration: underline;
}
.dfacts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--tor-space-2) var(--tor-space-4);
  margin: var(--tor-space-2) 0;
  padding: var(--tor-space-3) 0 0;
  border-top: 1px solid var(--color-border-subtle);
}
.dfacts dt {
  font-size: var(--tor-text-xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  margin-bottom: 2px;
}
.dfacts dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.affected {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
}
.affected h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.t2-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.dn-field {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.dn-field span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.dn-field input {
  flex: 1;
  min-width: 180px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.dn-field input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dmsg {
  margin: var(--tor-space-2) 0;
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.dtrace summary {
  cursor: pointer;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.dtrace pre {
  margin: var(--tor-space-2) 0 0;
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  max-height: 200px;
  overflow: auto;
  white-space: pre-wrap;
}
.affected-n {
  color: var(--color-text-secondary);
  font-weight: 400;
}
.affected-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.arows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.arow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.arow:last-child {
  border-bottom: 0;
}
.arow-testrun {
  color: var(--color-link-text);
  text-decoration: none;
  white-space: nowrap;
}
.arow-testrun:hover {
  text-decoration: underline;
}
.arow-msg {
  flex: 1;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.arow-meta {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.btn {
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
</style>
