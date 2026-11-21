<script setup lang="ts">
/**
 * SuggestionOverview (DETAIL V2 §4, the suggestion Overview body): the
 * sample failure (the report's ONE error block, V3 §2), first/last
 * seen, the candidate-defect card (the merge tier), the "Confirming
 * creates…" consequence preview, and the signature summary that opens
 * the Signature tab.
 */
import { computed } from 'vue'
import { relTime } from '@/lib/format'
import { shortDefectId } from '@/lib/defectIdentity'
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
}>()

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
    return `Confirming attaches this failure to "${props.candidateTitle || s.defectId!.slice(0, 10)}" and links the case. The pattern does not change.`
  return `Confirming creates the known defect, links the case, attaches its ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} and policy-mutes it.`
})

const sigLine = computed(() => props.suggestion.signature?.message?.[0] ?? '')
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
