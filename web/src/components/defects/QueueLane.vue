<script setup lang="ts">
/**
 * QueueLane (openspec add-defect-view-refactoring §2.3, slice S1):
 * the triage queue's master-detail, moved verbatim out of DefectsView
 * (1217-1448 in the monolith) — the suggestion list on the left, the
 * full context pane on the right (confirm/dismiss, the message-tier
 * merge callout, the signature popover, the affected-results history).
 * The shell owns the queue data, the optimistic actions and the URL
 * state; this lane renders and emits. Every class, testid and aria
 * attribute is the monolith's own.
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { HistoryItem, ListEnvelope } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import StatusChip from '@/components/StatusChip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import EmptyState from '@/components/EmptyState.vue'
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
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
  dismiss: [s: SignatureSuggestion]
  'open-defect': [id: string]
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
      <ul
        v-else
        class="qlist"
      >
        <li
          v-for="q in queue"
          :key="q.id"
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
              @click="emit('confirm', selectedSuggestion)"
            >
              {{ confirmLabel }}
            </button>
            <button
              class="btn"
              type="button"
              :disabled="acting === selectedSuggestion.id"
              data-testid="triage-dismiss"
              @click="emit('dismiss', selectedSuggestion)"
            >
              Dismiss
            </button>
          </div>
        </div>

        <p class="dmsg">
          {{ selectedSuggestion.sampleMessage || '(no sample message)' }}
        </p>

        <!-- message-tier rows are one-click merges: state exactly what the
             confirm endpoint does (attach + link) and does not (rewrite) -->
        <div
          v-if="queueMerge"
          class="merge-callout"
          data-testid="queue-merge-callout"
        >
          <p class="mc-title">
            Merge candidate <span class="qkind">medium confidence</span>
          </p>
          <p class="mc-copy">
            Same normalized message as
            <button
              class="dlink"
              type="button"
              title="open the defect in the Defects lane"
              @click="emit('open-defect', selectedSuggestion.defectId || '')"
            >
              defect {{ selectedSuggestion.defectId!.slice(0, 10) }}
            </button>,
            different surviving trace frames. Merge attaches this occurrence,
            links the case, and policy-mutes the case for the defect (the
            mute lifts when the defect is fixed or voided); it never rewrites
            the defect's fingerprint. If the candidate was closed as invalid
            meanwhile, the server refuses the merge. To absorb this shape
            going forward, edit the defect's pattern.
          </p>
        </div>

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
                :title="`open this exact test in ${h.testrun.externalRef || h.testrun.id}`"
              >{{ h.testrun.externalRef || h.testrun.title || h.testrun.id.slice(0, 14) }}</router-link>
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
.merge-callout {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.mc-title {
  margin: 0 0 4px;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-intent-primary-text);
  display: flex;
  align-items: center;
  gap: 6px;
}
.mc-copy {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.mc-copy .dlink {
  font-family: var(--tor-font-mono);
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
