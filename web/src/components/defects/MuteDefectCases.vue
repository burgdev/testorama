<script setup lang="ts">
/**
 * MuteDefectCases (openspec add-defect-view-refactoring §1.3 #17, slice
 * S2): the T2 "Mute affected cases…" strip — the reason prefilled
 * `Known defect: <title>`, an expiry chooser and the case checklist
 * (all linked cases checked by default). The consequence is stated
 * with counts before the verb unlocks it.
 *
 * Until-fixed expiry is HIDDEN, not degraded: POST /mutes takes no
 * defectId yet (the S0 extension routes it into the defect-driven
 * lift path). A plain-expiry "Until fixed" mute would silently NOT
 * lift when the defect closes, which is a lie in a chip; the option
 * returns with S0.
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'

import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { shortId } from '@/lib/entityId'
import type { MuteCaseRow } from './muteDefectCases.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./muteDefectCases.types, where every language tool resolves it */
export type { MuteCaseRow } from './muteDefectCases.types'

const props = defineProps<{
  project: string
  /** the reason prefill names the defect ("Known defect: <title>") */
  defectTitle: string
  cases: MuteCaseRow[]
}>()

const emit = defineEmits<{ done: [muted: number]; close: [] }>()
const toast = useToastStore()

type Expiry = '7d' | '30d' | 'custom'
const expiry = ref<Expiry>('7d')
const customDate = ref('')
const reason = ref(`Known defect: ${props.defectTitle}`)
const checked = ref<Set<string>>(new Set())
const sending = ref(false)

watch(
  () => props.cases,
  (cases) => {
    checked.value = new Set(cases.map((c) => c.caseId))
  },
  { immediate: true },
)
watch(
  () => props.defectTitle,
  (t) => {
    reason.value = `Known defect: ${t}`
  },
)

const checkedCases = computed(() => props.cases.filter((c) => checked.value.has(c.caseId)))
const verb = computed(() => `Mute ${checkedCases.value.length} case${checkedCases.value.length === 1 ? '' : 's'}`)

const untilMs = computed(() => {
  const DAY = 86_400_000
  if (expiry.value === '7d') return Date.now() + 7 * DAY
  if (expiry.value === '30d') return Date.now() + 30 * DAY
  if (expiry.value === 'custom' && customDate.value) {
    const t = new Date(`${customDate.value}T23:59:59`).getTime()
    return Number.isFinite(t) ? t : 0
  }
  return 0
})

/** the design's expiry sentences: "Mutes lift on <date>." (Until fixed
 *  joins with S0, when POST /mutes accepts defectId) */
const expirySentence = computed(() => {
  const ms = untilMs.value
  if (!ms) return 'Mutes lift on the chosen date.'
  return `Mutes lift on ${new Date(ms).toLocaleDateString()}.`
})

const copy = computed(
  () =>
    `Mute ${checkedCases.value.length} case${checkedCases.value.length === 1 ? '' : 's'}. Their failures stop failing test runs and verdicts. ${expirySentence.value}`,
)

function toggle(caseId: string, on: boolean) {
  const next = new Set(checked.value)
  if (on) next.add(caseId)
  else next.delete(caseId)
  checked.value = next
}

async function mute() {
  if (!checkedCases.value.length || sending.value) return
  sending.value = true
  try {
    await api(`/api/v1/projects/${props.project}/mutes`, {
      method: 'POST',
      body: {
        caseIds: checkedCases.value.map((c) => c.caseId),
        reason: reason.value,
        until: untilMs.value || undefined,
      },
    })
    toast.success(`Muted ${checkedCases.value.length} case${checkedCases.value.length === 1 ? '' : 's'}.`)
    emit('done', checkedCases.value.length)
  } catch (err) {
    toast.error(`Mutes not created: ${(err as Error).message}`)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <ConsequenceStrip
    :label="`Mute the cases of ${defectTitle}`"
    testid="mute-cases-strip"
    :verb="verb"
    verb-testid="mute-cases-confirm"
    primary
    :busy="sending"
    :verb-disabled="!checkedCases.length"
    @confirm="mute"
    @cancel="emit('close')"
  >
    <template #consequence>
      <p class="mc-copy">
        {{ copy }}
      </p>
    </template>
    <template #fields>
      <label class="mc-field mc-reason">
        <span>Reason</span>
        <input
          v-model="reason"
          type="text"
          maxlength="200"
          data-testid="mute-reason"
        >
      </label>
      <div
        class="mc-field"
        role="radiogroup"
        aria-label="Mute expiry"
      >
        <span>Expiry</span>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="7d"
          name="mute-expiry"
        > 7 days</label>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="30d"
          name="mute-expiry"
        > 30 days</label>
        <label class="tor-hit"><input
          v-model="expiry"
          type="radio"
          value="custom"
          name="mute-expiry"
          data-testid="mute-expiry-custom"
        > <input
          v-model="customDate"
          type="date"
          :disabled="expiry !== 'custom'"
          aria-label="Custom expiry date"
          data-testid="mute-expiry-date"
        ></label>
        <!-- Until fixed returns with S0 (POST /mutes defectId): a
             plain-expiry stand-in would promise a lift it cannot run -->
      </div>
      <fieldset
        v-if="cases.length"
        class="mc-cases"
        data-testid="mute-case-list"
      >
        <legend>Cases</legend>
        <label class="tor-hit"
          v-for="c in cases"
          :key="c.caseId"
        >
          <input
            type="checkbox"
            :checked="checked.has(c.caseId)"
            @change="toggle(c.caseId, ($event.target as HTMLInputElement).checked)"
          >
          {{ c.fullName || shortId('case', c.caseId) }}
        </label>
      </fieldset>
    </template>
  </ConsequenceStrip>
</template>

<style scoped>
.mc-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.mc-field {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.mc-field > span {
  min-width: 48px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.mc-reason input {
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
.mc-field input[type='date'] {
  height: 26px;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.mc-field input[type='date']:disabled {
  opacity: 0.55;
}
.mc-cases {
  display: flex;
  flex-direction: column;
  gap: 3px;
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3) 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  max-height: 150px;
  overflow-y: auto;
}
.mc-cases legend {
  padding: 0 4px;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
.mc-cases label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
</style>
