<script setup lang="ts">
/**
 * SuggestionOverview (DETAIL V2 §4, the suggestion Overview body): the
 * sample failure (the report's ONE error block, V3 §2), first/last
 * seen, the candidate-defect card (the merge tier), the "Confirming
 * creates…" consequence preview, and the signature summary that opens
 * the Signature tab.
 */
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime, shortDate } from '@/lib/format'
import { shortDefectId, shortSuggestionId } from '@/lib/defectIdentity'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import type { SignatureSuggestion } from '@/components/defects/signature'

const props = defineProps<{
  project: string
  suggestion: SignatureSuggestion
  /** the candidate defect's title (fetched by the view; '' degrades) */
  candidateTitle?: string
}>()

const emit = defineEmits<{
  'open-defect': [id: string]
  'open-signature': []
  confirm: []
  /** the row changed server-side (the reopen): the host refetches when
   *  it listens (fix-suggestion-lifecycle S3) */
  changed: []
}>()

const toast = useToastStore()
const reopening = ref(false)

/** the reopen (S3): a dismissed row flips back open; the quiet history
 *  stays on the row. Self-performing (the queue row's own verb); a
 *  this-run hide clears with the same call. */
async function reopen() {
  if (reopening.value) return
  reopening.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue/${encodeURIComponent(props.suggestion.id)}/reopen`, {
      method: 'POST',
      body: {},
    })
    toast.success('Reopened: the shape surfaces again.')
    emit('changed')
  } catch (err) {
    toast.error(`Reopen failed: ${(err as Error).message}`)
  } finally {
    reopening.value = false
  }
}

const isMerge = computed(
  () =>
    props.suggestion.kind === 'fingerprint' &&
    props.suggestion.confidence === 'medium' &&
    !!props.suggestion.defectId,
)

/** the §1.3 #1 consequence preview (the strip states it again before
 *  the verb fires — this is the overview's plain-words version) */
const consequencePreview = computed(() => {
  const s = props.suggestion
  if (s.kind === 'verify') return 'Verifying records the human decision now instead of waiting for the green-run count.'
  if (isMerge.value)
    return `Confirming attaches this failure to "${props.candidateTitle || s.defectId!.slice(0, 10)}" and links the case. The pattern does not change; the shape is claimed for the future (its next failures route to the same defect).`
  return `Confirming creates the known defect, links the case, attaches its ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} and policy-mutes it.`
})

const sigLine = computed(() => props.suggestion.signature?.message?.[0] ?? '')

/** the sticky dismiss's ledger, one honest sentence (fix-
 *  suggestion-lifecycle S3 + the UX review's P2): the who/when, the
 *  resurface rule in the DESIGN.md short-date form, and the quiet
 *  count - parts joined, never a dangling separator */
const quietLedger = computed(() => {
  const s = props.suggestion
  const parts: string[] = []
  if (s.state === 'dismissed') {
    parts.push('dismissed')
    if (s.resolvedBy) parts.push(`by ${s.resolvedBy}`)
    if (s.resolvedAt) parts.push(shortDate(s.resolvedAt))
    parts.push(s.dismissedUntil ? `resurfaces after ${shortDate(s.dismissedUntil)}` : 'until reopened')
  }
  if (s.dismissedSeen) parts.push(`${s.dismissedSeen} quiet failure${s.dismissedSeen === 1 ? '' : 's'} since dismissal`)
  return parts.join(' · ')
})
</script>

<template>
  <div class="sov">
    <section
      class="s-sec"
      aria-label="Sample failure"
      data-testid="overview-latest-failure"
    >
      <h3 class="s-h">
        Sample failure
      </h3>
      <p
        v-if="!suggestion.sampleMessage && !suggestion.sampleTrace"
        class="s-note"
      >
        No sample retained for this suggestion.
      </p>
      <!-- V3 §2: ONE error renderer — the report's own block (the
           sample's status drives the tint) -->
      <ResultErrorBlock
        v-else
        :status="suggestion.sampleStatus || suggestion.signature?.status || 'failed'"
        :message="suggestion.sampleMessage || ''"
        :trace="suggestion.sampleTrace || ''"
      />
    </section>

    <section
      class="s-sec"
      aria-label="First and last seen"
    >
      <h3 class="s-h">
        Seen
      </h3>
      <p class="s-facts tor-nums">
        first {{ relTime(suggestion.firstSeenAt) }} · last {{ relTime(suggestion.lastSeenAt) }}
        · {{ suggestion.occurrences }} failure{{ suggestion.occurrences === 1 ? '' : 's' }}
      </p>
      <!-- the sticky dismiss's honest ledger (fix-suggestion-lifecycle
           S3): the quiet counter and the resurface rule stay visible, and
           the reopen is one verb away -->
      <p
        v-if="suggestion.state === 'dismissed' || suggestion.dismissedSeen"
        class="s-facts tor-nums"
        data-testid="suggestion-quiet-ledger"
      >
        {{ quietLedger }}
      </p>
      <button
        v-if="suggestion.state === 'dismissed'"
        class="s-open"
        type="button"
        :disabled="reopening"
        data-testid="suggestion-reopen"
        @click="reopen"
      >
        {{ reopening ? 'Reopening…' : 'Reopen' }}
      </button>
      <p
        v-if="suggestion.splitFromDefect"
        class="s-facts tor-nums"
        data-testid="suggestion-split-lineage"
      >
        split from <span
          class="tor-mono"
          :title="suggestion.splitFromDefect"
        >{{ shortDefectId(suggestion.splitFromDefect) }}</span> · re-entered triage when its pattern narrowed
      </p>
      <p
        v-if="suggestion.absorbedInto"
        class="s-facts tor-nums"
        data-testid="suggestion-absorbed-redirect"
      >
        folded into <span
          class="tor-mono"
          :title="suggestion.absorbedInto"
        >{{ shortSuggestionId(suggestion.absorbedInto) }}</span> under the current fingerprint formula
      </p>
    </section>

    <section
      v-if="isMerge && suggestion.defectId"
      class="s-sec"
      aria-label="Candidate defect"
      data-testid="suggestion-candidate"
    >
      <h3 class="s-h">
        Candidate defect
      </h3>
      <p class="s-cand">
        <button
          class="s-link"
          type="button"
          @click="emit('open-defect', suggestion.defectId!)"
        >
          {{ candidateTitle || shortDefectId(suggestion.defectId) }}
        </button>
        Same normalized message, different surviving trace: confirming
        merges (attach + case link), never rewriting its fingerprint.
      </p>
    </section>

    <section class="s-sec">
      <h3 class="s-h">
        Confirming
      </h3>
      <p class="s-sentence">
        {{ consequencePreview }}
      </p>
    </section>

    <section class="s-sec">
      <h3 class="s-h">
        Signature
      </h3>
      <p
        v-if="sigLine"
        class="s-sig tor-mono"
      >
        {{ sigLine }}
      </p>
      <p class="s-note">
        Matches on its computed fingerprint.
      </p>
      <button
        class="s-open"
        type="button"
        data-testid="overview-open-signature"
        @click="emit('open-signature')"
      >
        Open signature →
      </button>
    </section>
  </div>
</template>

<style scoped>
/* R12: the .tabpanel rhythm — 12px between sections, 6px head to
 * content; sentence-case sm/600 heads, no uppercase small caps */
.sov {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.s-sec {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.s-h {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.s-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.s-facts {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.s-sentence {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
.s-cand {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
.s-link {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
}
.s-link:hover {
  text-decoration: underline;
}
.s-link:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: var(--tor-radius-control);
}
.s-sig {
  margin: 0 0 var(--tor-space-1);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.s-open {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.s-open:hover {
  text-decoration: underline;
}
.s-open:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: var(--tor-radius-control);
}
</style>
