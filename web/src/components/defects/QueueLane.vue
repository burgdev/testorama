<script setup lang="ts">
/**
 * QueueLane (openspec add-defect-view-refactoring §2.3 + §1.3 #1-#3,
 * slice S2): the triage queue's master-detail. The list gains bulk
 * select; the detail pane's confirm/dismiss become tiered:
 *
 *   - confirm-as-new: T2 strip when the suggestion has more than one
 *     occurrence, otherwise T0 immediate (§1.3 #1);
 *   - message-tier merge: the T2 strip carries the #2 copy (the old
 *     callout became the strip), and the shell's toast offers
 *     Broaden pattern (handed to the target's PatternEditor);
 *   - dismiss: T2 with the optional note field (§1.3 #3; the
 *     reminting copy is verified against the consumer's partial
 *     open-state unique index), with the verify-kind variant;
 *   - bulk: Confirm/Dismiss via POST /triage/queue/bulk (the endpoint
 *     takes no category action; Category… is therefore absent), T1
 *     under the threshold, the T2 strip at 10 or more.
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { HistoryItem, ListEnvelope } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import { shortRunId } from '@/lib/runIdentity'
import StatusChip from '@/components/StatusChip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import EmptyState from '@/components/EmptyState.vue'
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import {
  BULK_T2_THRESHOLD,
} from '@/components/defects/workflow'
import {
  generatePatterns,
  type SignatureSuggestion,
} from '@/components/defects/signature'

const props = defineProps<{
  project: string
  queue: SignatureSuggestion[]
  /** the selected suggestion id (the URL's s key) */
  selected: string
  /** id of the in-flight action (disables its controls) */
  acting: string
}>()

const emit = defineEmits<{
  select: [id: string]
  confirm: [s: SignatureSuggestion]
  dismiss: [s: SignatureSuggestion, note: string]
  'open-defect': [id: string]
  bulk: [action: 'confirm' | 'dismiss', ids: string[]]
}>()

const selectedSuggestion = computed(
  () => props.queue.find((s) => s.id === props.selected) ?? null,
)

/** the suggestion popover's generated pair: suggestions carry the stored
 *  signature, the regex pair is generated client-side (the GeneratePatterns
 *  port) — identical to what the created defect will carry */
function suggestionGenerated(s: SignatureSuggestion) {
  return s.signature ? generatePatterns(s.signature) : { message: '', trace: '' }
}

/** message-tier rows (confidence medium, candidate linked) are one-click
 *  MERGES on the confirm endpoint: attach + case link, no fingerprint rewrite */
const queueMerge = computed(() => {
  const s = selectedSuggestion.value
  return !!s && s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
})
/** the fingerprint-tier, no-candidate row: confirm creates a new defect */
const confirmAsNew = computed(() => {
  const s = selectedSuggestion.value
  return !!s && s.kind === 'fingerprint' && s.confidence !== 'medium' && !s.defectId
})
/** §1.3 #1: T2 when the suggestion has more than one occurrence */
const confirmNeedsStrip = computed(
  () => confirmAsNew.value && (selectedSuggestion.value?.occurrences ?? 0) > 1,
)
const confirmLabel = computed(() => {
  const s = selectedSuggestion.value
  if (!s) return 'Confirm'
  if (s.kind === 'verify') return 'Verify'
  if (queueMerge.value) return 'Merge'
  return 'Confirm'
})
const confirmTitle = computed(() => {
  const s = selectedSuggestion.value
  if (!s) return ''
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
  const s = selectedSuggestion.value
  if (!s) return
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
  const s = selectedSuggestion.value
  if (!s) return
  const which = strip.value
  strip.value = ''
  if (which === 'dismiss') emit('dismiss', s, note.value)
  else emit('confirm', s)
}

/** §1.3 #1: the occurrences count; the across-<k>-cases clause needs a
 *  per-suggestion case count the payload does not carry (dropped, never
 *  invented) */
const confirmStripLines = computed(() => {
  const s = selectedSuggestion.value
  if (!s) return []
  return [
    `Create defect "${s.sampleMessage?.split('\n')[0]?.slice(0, 60) || s.id.slice(0, 12)}" from this failure shape.`,
    `• ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attach now.`,
    '• Future failures with the same signature attach automatically and skip triage.',
  ]
})

/** §1.3 #2: the old callout's promise, as the strip */
const mergeStripLines = computed(() => {
  const s = selectedSuggestion.value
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
  const s = selectedSuggestion.value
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
  () => [props.project, selectedSuggestion.value?.caseId],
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

// --- bulk (§1.3): T1 under the threshold, the T2 strip at/above it -------

const selectedIds = ref<Set<string>>(new Set())
const bulkStrip = ref<'' | 'confirm' | 'dismiss'>('')
const selectedCount = computed(() => selectedIds.value.size)
const isT2 = computed(() => selectedCount.value >= BULK_T2_THRESHOLD)

function toggleBulk(s: SignatureSuggestion, on: boolean) {
  const next = new Set(selectedIds.value)
  if (on) next.add(s.id)
  else next.delete(s.id)
  selectedIds.value = next
}

/** selection survives reloads only for rows still shown */
watch(
  () => props.queue,
  (q) => {
    const shown = new Set(q.map((s) => s.id))
    selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
  },
)

function onBulk(action: 'confirm' | 'dismiss') {
  if (!selectedCount.value) return
  if (isT2.value) {
    bulkStrip.value = action
    return
  }
  emit('bulk', action, [...selectedIds.value])
  selectedIds.value = new Set()
}

function confirmBulkStrip() {
  const action = bulkStrip.value
  bulkStrip.value = ''
  if (!action || !selectedCount.value) return
  emit('bulk', action, [...selectedIds.value])
  selectedIds.value = new Set()
}

const bulkCopy = computed(() => {
  const n = selectedCount.value
  const verb = bulkStrip.value === 'confirm' ? 'Confirm' : 'Dismiss'
  const tail =
    bulkStrip.value === 'confirm'
      ? 'Each creates or attaches a defect and mutes its case.'
      : 'The failures stay unassigned; a later failure of the same shape opens a new suggestion.'
  return `${verb} ${n} suggestion${n === 1 ? '' : 's'}. ${tail}`
})
</script>

<template>
  <!-- QUEUE: master-detail: list left, full context right -->
  <div
    class="master-detail"
    data-testid="triage-queue"
  >
    <div class="master">
      <!-- quiet lane empty (ux-overhaul P2): no second watermark here -->
      <p
        v-if="!queue.length"
        class="lane-empty"
        data-testid="queue-lane-empty"
      >
        Queue is empty: nothing is waiting for a triage decision.
      </p>
      <template v-else>
        <div
          v-if="selectedCount"
          class="bulkbar"
          data-testid="queue-bulk-bar"
        >
          <span class="tor-nums">{{ selectedCount }} selected</span>
          <button
            class="btn"
            type="button"
            :disabled="acting === 'bulk'"
            data-testid="queue-bulk-confirm"
            @click="onBulk('confirm')"
          >
            Confirm
          </button>
          <button
            class="btn"
            type="button"
            :disabled="acting === 'bulk'"
            data-testid="queue-bulk-dismiss"
            @click="onBulk('dismiss')"
          >
            Dismiss
          </button>
          <button
            class="btn ghost"
            type="button"
            @click="selectedIds = new Set()"
          >
            Clear
          </button>
        </div>
        <ConsequenceStrip
          v-if="bulkStrip"
          :label="`Confirm the bulk ${bulkStrip}`"
          testid="queue-bulk-strip"
          :copy="bulkCopy"
          :verb="`${bulkStrip === 'confirm' ? 'Confirm' : 'Dismiss'} ${selectedCount} suggestions`"
          verb-testid="queue-bulk-confirm-verb"
          primary
          @confirm="confirmBulkStrip"
          @cancel="bulkStrip = ''"
        />
        <ul class="qlist">
          <li
            v-for="q in queue"
            :key="q.id"
            class="qitem-li"
          >
            <input
              type="checkbox"
              class="checkbox"
              :checked="selectedIds.has(q.id)"
              :aria-label="`Select suggestion ${q.sampleMessage || q.id}`"
              aria-keyshortcuts="x Shift+X"
              @change="toggleBulk(q, ($event.target as HTMLInputElement).checked)"
            >
            <button
              class="qitem"
              type="button"
              :class="{ on: q.id === selected }"
              :data-suggestion="q.id"
              :aria-current="q.id === selected ? 'true' : undefined"
              @click="emit('select', q.id)"
            >
              <span class="qkind">{{ q.kind }}</span>
              <span class="qname">{{ q.sampleMessage || q.id.slice(0, 24) }}</span>
              <span class="qmeta tor-nums">
                {{ q.occurrences }}× · {{ relTime(q.lastSeenAt) }}
              </span>
            </button>
          </li>
        </ul>
      </template>
    </div>

    <div
      class="detail"
      data-testid="triage-detail"
    >
      <template v-if="selectedSuggestion">
        <div class="detail-head">
          <div class="detail-head-main">
            <span class="qkind">{{ selectedSuggestion.kind }} suggestion</span>
            <StatusChip
              :status="selectedSuggestion.sampleStatus || 'unknown'"
            />
          </div>
          <div class="qactions">
            <button
              class="btn primary"
              type="button"
              :disabled="acting === selectedSuggestion.id"
              :title="confirmTitle"
              data-testid="triage-confirm"
              @click="onConfirmClick"
            >
              {{ confirmLabel }}
            </button>
            <button
              class="btn"
              type="button"
              :disabled="acting === selectedSuggestion.id"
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
          :busy="acting === selectedSuggestion.id"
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
          :busy="acting === selectedSuggestion.id"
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
          :busy="acting === selectedSuggestion.id"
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
          {{ selectedSuggestion.sampleMessage || '(no sample message)' }}
        </p>

        <dl
          v-if="selectedSuggestion.kind !== 'verify'"
          class="dfacts"
        >
          <div>
            <dt>Fingerprint</dt>
            <dd class="tor-mono">
              {{ selectedSuggestion.fingerprint || selectedSuggestion.id }}
            </dd>
          </div>
          <div v-if="selectedSuggestion.signature">
            <dt>Signature</dt>
            <dd>
              <SignaturePopover
                variant="suggestion"
                :signature="selectedSuggestion.signature"
                :generated="suggestionGenerated(selectedSuggestion)"
                :sample-message="selectedSuggestion.sampleMessage"
                :sample-trace="selectedSuggestion.sampleTrace"
                :merge-candidate-id="selectedSuggestion.defectId ?? ''"
              />
            </dd>
          </div>
          <div>
            <dt>Occurrences</dt>
            <dd class="tor-nums">
              {{ selectedSuggestion.occurrences }}× · first {{ relTime(selectedSuggestion.firstSeenAt) }}
              · last {{ relTime(selectedSuggestion.lastSeenAt) }}
            </dd>
          </div>
          <div>
            <dt>Category</dt>
            <dd>{{ selectedSuggestion.category }}</dd>
          </div>
          <div>
            <dt>Case</dt>
            <dd>
              <router-link
                class="tor-mono dlink"
                :to="{ name: 'case-detail', params: { project: project, caseId: selectedSuggestion.caseId } }"
              >{{ selectedSuggestion.caseId.slice(0, 14) }}</router-link>
            </dd>
          </div>
        </dl>

        <!-- verify rows: the defect, not a case, is the subject -->
        <dl
          v-if="selectedSuggestion.kind === 'verify'"
          class="dfacts"
        >
          <div>
            <dt>Defect</dt>
            <dd>
              <button
                class="dlink"
                type="button"
                title="open the defect in the Defects lane"
                @click="emit('open-defect', selectedSuggestion.defectId || '')"
              >
                {{ selectedSuggestion.defectId }}
              </button>
            </dd>
          </div>
          <div>
            <dt>Decision</dt>
            <dd>Verify now, or dismiss to keep waiting (never re-surfaces on this fix)</dd>
          </div>
        </dl>

        <details
          v-if="selectedSuggestion.sampleTrace"
          class="dtrace"
        >
          <summary>Sample trace</summary>
          <pre class="tor-mono">{{ selectedSuggestion.sampleTrace }}</pre>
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
      </template>
      <EmptyState
        v-else
        title="Nothing selected"
        hint="Pick a suggestion on the left to see its full context."
      />
    </div>
  </div>
</template>

<style scoped>
/* the queue lane keeps the monolith's static master-detail grid (the
 * resizable split is the registry|detail split, §2.4) */
.master-detail {
  display: grid;
  grid-template-columns: minmax(360px, 3fr) 2fr;
  gap: var(--tor-space-4);
  align-items: start;
}
@media (max-width: 1080px) {
  .master-detail {
    grid-template-columns: 1fr;
  }
}
.master,
.detail {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
}
/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the detail pane's empty state */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.bulkbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-intent-primary-text);
  flex-wrap: wrap;
}
.bulkbar .btn {
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
}
.qitem-li {
  display: flex;
  align-items: flex-start;
  gap: 6px;
}
.qitem-li .checkbox {
  margin-top: 10px;
  accent-color: var(--color-intent-primary-bg);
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
  flex-direction: column;
  gap: 2px;
  min-width: 0;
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
  margin: var(--tor-space-3) 0;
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
.qlist {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.qitem {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  width: 100%;
  padding: var(--tor-space-2);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.qitem:hover {
  background: var(--color-row-bg-hover);
}
.qitem:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.qitem.on {
  background: var(--tor-row-selected);
}
.qname {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.qmeta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.qkind {
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.qactions {
  display: flex;
  gap: 6px;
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
.btn.ghost {
  background: none;
}
</style>
