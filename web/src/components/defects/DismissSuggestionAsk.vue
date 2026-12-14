<script setup lang="ts">
/**
 * DismissSuggestionAsk (openspec fix-suggestion-lifecycle S3, the
 * owner's ruling verbatim: "we should probably distinguish between
 * just dismiss for this run or ignore in future .. (should ask on a
 * dismiss)"). The dismiss ASK on the ConsequenceStrip grammar (the
 * consequence is stated before the verb unlocks; never a modal):
 *
 *  - "For this run" (only where a run context exists): the row stays
 *    OPEN, hidden from exactly that run's pending feed; later runs
 *    surface it again.
 *  - "Ignore in future": the row goes dismissed but stays LIVE: new
 *    failures bump it silently (the quiet counter stays visible) and
 *    no fresh suggestion mints. "Until reopened" is the indefinite
 *    default; a date resurfaces the row on its own.
 *
 * The optional note rides the triage log either way. The caller keeps
 * its own refetch on `done`.
 */
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import type { TriageSuggestion } from '@/api/types'
import { useToastStore } from '@/stores/toast'

import { shortDate } from '@/lib/format'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  suggestion: TriageSuggestion
  /** the run context: present on run-scoped surfaces (the run page,
   *  a result's defects tab); absent on the registry, where the
   *  this-run answer has no meaning */
  runId?: string
}>()

const emit = defineEmits<{ done: []; close: [] }>()
const toast = useToastStore()

type Mode = 'run' | 'future'
const mode = ref<Mode>(props.runId ? 'run' : 'future')
type Expiry = 'indefinite' | '7d' | '30d' | 'custom'
const expiry = ref<Expiry>('indefinite')
const customDate = ref('')
const note = ref('')
const sending = ref(false)

const shortSuggestion = computed(() => shortId('suggestion', props.suggestion.id))

const untilMs = computed(() => {
  const DAY = 86_400_000
  if (mode.value !== 'future') return 0
  if (expiry.value === '7d') return Date.now() + 7 * DAY
  if (expiry.value === '30d') return Date.now() + 30 * DAY
  if (expiry.value === 'custom' && customDate.value) {
    const t = new Date(`${customDate.value}T23:59:59`).getTime()
    return Number.isFinite(t) ? t : 0
  }
  return 0
})

/** a verify-kind row dismisses on its anchor (add-resolution-policies):
 *  neither the run hide nor the sticky future applies — the row simply
 *  never comes back for the same fix. The ask renders its copy and no
 *  scope rows. */
const isVerify = computed(() => props.suggestion.kind === 'verify')

/** the consequence sentence: what happens now, what happens on the next
 *  failure, and the way back (errors say what to do next; so do asks) */
const consequence = computed(() => {
  if (isVerify.value) return 'Keep waiting for evidence. This row does not come back for the same fix.'
  const first = props.suggestion.sampleMessage?.split('\n')[0] ?? shortSuggestion.value
  const shape = first.length > 72 ? `${first.slice(0, 72)}…` : first
  if (mode.value === 'run') {
    return `Hides "${shape}" from this run's pending list only. The ${props.suggestion.occurrences} failure${props.suggestion.occurrences === 1 ? '' : 's'} stay unassigned; the next failing run surfaces the suggestion again.`
  }
  if (untilMs.value) {
    return `The ${props.suggestion.occurrences} failure${props.suggestion.occurrences === 1 ? '' : 's'} stay unassigned. New failures of "${shape}" stay quiet and the suggestion resurfaces on its own after ${shortDate(untilMs.value)}.`
  }
  return `The ${props.suggestion.occurrences} failure${props.suggestion.occurrences === 1 ? '' : 's'} stay unassigned. New failures of "${shape}" stay quiet (never a new suggestion); reopen it any time from the Dismissed filter in Defects.`
})

/** tomorrow's ISO date: the date floor (a resurface date in the past
 *  would flip the row open on the very next failure — surprising, and
 *  indistinguishable from never having dismissed) */
const minDate = computed(() => new Date(Date.now() + 86_400_000).toISOString().slice(0, 10))

const verb = computed(() => {
  if (isVerify.value) return 'Keep waiting'
  if (mode.value === 'run') return 'Dismiss for this run'
  return untilMs.value ? 'Ignore until the date' : 'Ignore in future'
})

/** the custom-date gate: choosing On without a date is a half-answer,
 *  never a silent fall-back to never (P1-4) */
const verbDisabled = computed(() => !isVerify.value && mode.value === 'future' && expiry.value === 'custom' && !customDate.value)

async function dismiss() {
  if (sending.value) return
  sending.value = true
  try {
    await api(
      `/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue/${encodeURIComponent(props.suggestion.id)}/dismiss`,
      {
        method: 'POST',
        body: isVerify.value
          ? {}
          : {
              note: note.value || undefined,
              mode: mode.value,
              runId: mode.value === 'run' ? props.runId : undefined,
              until: mode.value === 'future' && untilMs.value ? untilMs.value : undefined,
            },
      },
    )
    toast.info(mode.value === 'run' ? `Dismissed for this run (${shortSuggestion.value}).` : `Ignored in future (${shortSuggestion.value}).`, {
      label: 'Undo',
      run: async () => {
        try {
          await api(`/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue/${encodeURIComponent(props.suggestion.id)}/reopen`, {
            method: 'POST',
            body: {},
          })
          toast.success(`Reopened (${shortSuggestion.value}).`)
          emit('done')
        } catch (err) {
          toast.error(`Undo failed: ${(err as Error).message}`)
        }
      },
    })
    emit('done')
  } catch (err) {
    toast.error(`Dismiss failed: ${(err as Error).message}`)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <ConsequenceStrip
    :label="`Dismiss ${shortSuggestion}`"
    testid="dismiss-ask-strip"
    :verb="verb"
    verb-testid="dismiss-ask-confirm"
    primary
    :busy="sending"
    :verb-disabled="verbDisabled"
    @confirm="dismiss"
    @cancel="emit('close')"
  >
    <template #consequence>
      <p
        class="da-copy"
        aria-live="polite"
        data-testid="dismiss-ask-consequence"
      >
        {{ consequence }}
      </p>
    </template>
    <template #fields>
      <div
        v-if="!isVerify"
        class="da-field"
        role="radiogroup"
        aria-label="Dismiss scope"
      >
        <span>Scope</span>
        <label class="tor-hit"
          v-if="runId"
        ><input
          v-model="mode"
          type="radio"
          value="run"
          name="dismiss-scope"
          data-testid="dismiss-ask-mode-run"
        > For this run</label>
        <label class="tor-hit"><input
          v-model="mode"
          type="radio"
          value="future"
          name="dismiss-scope"
          data-testid="dismiss-ask-mode-future"
        > Ignore in future</label>
      </div>
      <div
        v-if="mode === 'future' && !isVerify"
        class="da-field"
        role="radiogroup"
        aria-label="Resurface"
      >
        <span>Resurface</span>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="indefinite"
          name="dismiss-expiry"
          data-testid="dismiss-ask-until-reopened"
        > Never (until reopened)</label>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="7d"
          name="dismiss-expiry"
        > After 7 days</label>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="30d"
          name="dismiss-expiry"
        > After 30 days</label>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="custom"
          name="dismiss-expiry"
          data-testid="dismiss-ask-until-custom"
        > On <input
          v-model="customDate"
          type="date"
          :min="minDate"
          aria-label="Resurface date"
          data-testid="dismiss-ask-until-date"
          @focus="expiry = 'custom'"
          @change="expiry = 'custom'"
        ></label>
      </div>
      <label
        v-if="!isVerify"
        class="da-field da-note"
      >
        <span>Note</span>
        <input
          v-model="note"
          type="text"
          maxlength="200"
          placeholder="Optional, saved in the triage log"
          data-testid="dismiss-ask-note"
        >
      </label>
    </template>
  </ConsequenceStrip>
</template>

<style scoped>
.da-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.da-field {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.da-field > span {
  min-width: 64px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.da-field label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
}
.da-field input[type='date'] {
  height: 26px;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.da-field input[type='date']:disabled {
  opacity: 0.55;
}
.da-note input {
  flex: 1;
  min-width: 200px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
</style>
