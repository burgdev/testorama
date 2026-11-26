<script setup lang="ts">
/**
 * DetectorActivateDialog (openspec add-js-detector-runtime, Zone F): the
 * Activate verb's confirm. THE DIALOG RUNG is the right one (the
 * navigation ladder): activation is global (it reaches every project the
 * tier covers), off-screen (the re-keying runs in the background) and not
 * undoable (code is never edited in place; a new draft is the way back).
 *
 * Two states in one dialog: the ask (the consequence in product words, the
 * staleness re-check surfaced before the act) and, after the server
 * answered, the result (from the STRUCTURED answer: the number of projects
 * that re-key, never the raw message).
 *
 * THE ASK STATES THE POLICY CONDITION FIRST (the UX review's fix round):
 * activation changes which version a policy uses; only a project whose
 * policy lists the detector keys anything again. The ask promises no
 * effect it cannot keep, and the result's next step is the detection
 * policy EDITOR of this project (add-policy-picker §6): an in-app link
 * resolved through the router, with the activated detector's TYPE as the
 * focused row, in a new tab so the author's editor stays open. (The
 * guide's "Add the detector to a policy" section is the editor's own
 * help link now.) Activation ticks nothing: the user ticks and saves.
 *
 * THE REFUSALS: a 403 here is the re-check (access changed since the draft
 * was saved): the draft stays a draft and the copy says so; the kill
 * switch's 409 tells the section; anything else is what happened + what to
 * do next (errorText).
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { activateDetector, isRuntimeOff } from '@/api/detectors'
import type { Detector } from '@/api/types'
import { withFlags } from '@/lib/chromeFlags'
import { errorLine, errorText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { ACTIVATION_RECHECK_NOTE, RUNTIME_OFF_SHORT, activatedCopy, activatedFollowUp, activateCopy, policyLinkText } from './detectorCopy'

const props = withDefaults(
  defineProps<{
    open: boolean
    project: string
    /** the row whose current draft activates */
    row?: Detector | null
  }>(),
  { row: null },
)

const emit = defineEmits<{
  'update:open': [open: boolean]
  /** the activation landed: the trail changed under the list and the editor */
  activated: [row: Detector, reseedProjects: number]
  'runtime-off': []
}>()

const toast = useToastStore()
const route = useRoute()
const router = useRouter()

const busy = ref(false)
const result = ref<{ row: Detector; reseedProjects: number } | null>(null)
/** the refusal's one line (the house join, composed in script) */
const failure = ref('')

watch(
  () => props.open,
  () => {
    result.value = null
    failure.value = ''
    busy.value = false
  },
  { immediate: true },
)

const consequence = computed(() => (props.row ? activateCopy(props.row) : ''))

/** the policy editor's link on the step an activation leaves: this
 *  project's Detection policy topic with the activated row's TYPE focused
 *  (the policy stores types, never DET- ids), resolved through the
 *  router from the CURRENT query (the session flags survive) */
const policyHref = computed(() => {
  const r = result.value
  if (!r) return ''
  return router
    .resolve({ name: 'settings', query: withFlags(route, { scope: 'project', project: props.project, section: 'detection-policy', focus: r.row.type }) })
    .href
})
const policyLinkLabel = computed(() => (result.value ? policyLinkText(result.value.reseedProjects) : ''))

async function confirm(): Promise<void> {
  const row = props.row
  if (!row || busy.value || result.value) return
  busy.value = true
  failure.value = ''
  try {
    const answer = await activateDetector(props.project, row.id)
    result.value = { row: answer.data, reseedProjects: answer.reseedProjects }
    emit('activated', answer.data, answer.reseedProjects)
  } catch (err) {
    if (isRuntimeOff(err)) {
      toast.error(`Not activated: ${RUNTIME_OFF_SHORT}`)
      emit('runtime-off')
      emit('update:open', false)
      return
    }
    // THE RE-CHECK'S 403: the draft stays a draft (the product sentence
    // first, the server's own reason and guidance after it)
    failure.value =
      (err as { status?: unknown }).status === 403
        ? errorLine({ message: `Not activated: your access to this scope changed since the draft was saved. ${row.name} stays a draft. ${errorText(err).message}`, guidance: errorText(err).guidance })
        : errorLine(err, 'Not activated.')
  } finally {
    busy.value = false
  }
}

function resultLine(): string {
  const r = result.value
  return r ? activatedCopy(r.row, r.reseedProjects) : ''
}

function followUpLine(): string {
  const r = result.value
  return r ? activatedFollowUp(r.row, r.reseedProjects) : ''
}
</script>

<template>
  <TorDialog
    :open="open"
    title="Activate detector"
    :width="560"
    transient
    data-testid="detector-activate-dialog"
    @update:open="emit('update:open', $event)"
  >
    <!-- THE ASK: the policy condition first -->
    <div
      v-if="!result"
      class="dac"
      data-testid="detector-activate-ask"
    >
      <p
        v-if="row"
        class="dac-head tor-nums"
      >
        Activate <strong>{{ row.name }}</strong> ({{ row.type }})?
      </p>
      <p class="dac-copy">
        {{ consequence }}
      </p>
      <p class="dac-note">
        {{ ACTIVATION_RECHECK_NOTE }}
      </p>
      <p
        v-if="failure"
        class="dac-error"
        role="alert"
        data-testid="detector-activate-error"
      >
        {{ failure }}
      </p>
    </div>

    <!-- THE RESULT: from the structured count; the next step is this
         project's policy editor, the activated row focused -->
    <div
      v-else
      class="dac"
      role="status"
      data-testid="detector-activate-result"
    >
      <p class="dac-done">
        <span class="dac-done-icon"><TorIcon
          name="check"
          :size="16"
        /></span>
        <span>{{ resultLine() }}</span>
      </p>
      <p
        class="dac-note dac-follow"
        data-testid="detector-activate-follow-up"
      >
        {{ followUpLine() }}
        <a
          class="dac-link"
          :href="policyHref"
          target="_blank"
          rel="noopener noreferrer"
          data-testid="detector-activate-policy"
        >{{ policyLinkLabel }}</a>
      </p>
    </div>

    <template #footer>
      <button
        type="button"
        class="tor-btn ghost tor-ring-inset"
        data-testid="detector-activate-cancel"
        @click="emit('update:open', false)"
      >
        {{ result ? 'Close' : 'Cancel' }}
      </button>
      <button
        v-if="!result"
        type="button"
        class="tor-btn primary tor-ring-inset"
        :disabled="busy || !row"
        data-testid="detector-activate-ok"
        @click="confirm()"
      >
        {{ busy ? 'Activating…' : 'Activate detector' }}
      </button>
    </template>
  </TorDialog>
</template>

<style scoped>
.dac {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.dac-head,
.dac-copy,
.dac-note,
.dac-error,
.dac-done {
  margin: 0;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
}
.dac-head {
  font-weight: 500;
  color: var(--color-text-primary);
}
.dac-copy {
  color: var(--color-text-primary);
}
.dac-note {
  color: var(--color-text-secondary);
}
/* the policy link: the house link (base.css's `a` rules), leading to the
   editor's row; a new tab keeps the author's editor as it is. Focus is
   the ONE house ring (base.css's global :focus-visible), never a second. */
.dac-link {
  color: var(--color-text-primary);
  text-decoration: underline;
  text-underline-offset: 2px;
}
.dac-error {
  color: var(--color-intent-danger-text);
}
/* the result's mark: a glyph AND the sentence (status never color alone) */
.dac-done {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  color: var(--color-text-primary);
}
.dac-done-icon {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  margin-top: 1px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-intent-success-bg);
  color: var(--color-intent-success-on-bg);
}
</style>
