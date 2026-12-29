<script setup lang="ts">
/**
 * MergeDefects (openspec add-defect-pattern-ui + add-defect-view-
 * refactoring §1.3 #16, slice S2; fix-defect-list-ux): merge-two-
 * defects through the ATOMIC endpoint (POST /defects/{id}/merge,
 * runClientMerge): one transaction — (1) the TARGET's pattern
 * broadens to claim the source's shape (covered suggestions absorb
 * confirmed, with their results attached), (2) the SOURCE's pattern
 * voids (occurrences re-match — pinned to the target when already
 * covered, fingerprint unclaims, no resurrection), (3) optional
 * retire. A not-representable union detaches honestly: those
 * occurrences re-queue as suggestions titled from their message
 * heads (the merge-stray law — never a bare hash).
 *
 * The strip carries the §1.3 #16 copy with the counts computed; the
 * toasts name what re-queued and why.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { runClientMerge } from '@/components/defects/workflow'
import {
  effectivePattern,
  mergeOutcome,
  type SignatureDefect,
} from './signature'

const props = defineProps<{
  project: string
  defect: SignatureDefect
  /** other defects eligible as merge targets (open set, self excluded) */
  candidates: SignatureDefect[]
  /** increment to open from outside (the header overflow's Merge…) */
  openHint?: number
}>()
const emit = defineEmits<{ merged: [] }>()
const toast = useToastStore()

const open = ref(false)
const targetId = ref<string | null>(null)
const retire = ref(true)
const merging = ref(false)

watch(
  () => props.openHint,
  () => {
    open.value = true
  },
)

// the `m` key can arrive BEFORE this picker mounts (the pattern disclosure
// closed, the hint bumped, the v-if mounts us afterwards) - honor a hint
// that is already non-zero at mount, not just later bumps (V3-C review must)
onMounted(() => {
  if (props.openHint) open.value = true
})

const target = computed(() => props.candidates.find((c) => c.id === targetId.value) ?? null)
const mergeVerb = computed(() =>
  target.value ? `Merge into "${target.value.title}"` : 'Merge',
)
const targetOptions = computed(() =>
  props.candidates.map((c) => ({
    label: `${c.title} (${c.state}, ${c.occurrences}×)`,
    value: c.id,
  })),
)

/** can one pattern pair represent the union? (for the strip's bullets) */
const outcome = computed(() =>
  target.value ? mergeOutcome(effectivePattern(target.value), effectivePattern(props.defect)) : null,
)

/** the strip copy with computed counts; the first bullet is honest
 *  about the wildcard case where no single pair can combine */
const stripCopy = computed(() => {
  const src = props.defect
  const tgt = target.value
  if (!tgt) return []
  const bits = [
    `Merge "${src.title}" into "${tgt.title}".`,
    outcome.value?.reason === 'opposite-wildcards'
      ? `• No single pattern can cover both shapes ("${tgt.title}" is NOT broadened): "${src.title}" only stops matching, and its occurrences re-enter triage as suggestions.`
      : `• "${tgt.title}" pattern broadens to cover both shapes; suggestions it covers absorb confirmed.`,
    `• ${src.occurrences} occurrence${src.occurrences === 1 ? '' : 's'} of "${src.title}" re-attach to "${tgt.title}".`,
    `• "${src.title}" stops matching${retire.value ? ' and is invalidated.' : '.'}`,
    'One atomic save: it lands whole or nothing changes.',
  ]
  return bits
})

async function merge() {
  const src = props.defect
  const tgt = target.value
  if (!tgt || merging.value) return
  merging.value = true
  try {
    const res = await runClientMerge(props.project, src, tgt, retire.value)
    // the honest outcome copies, each naming what re-queued and why —
    // the merge-stray lesson (fix-defect-list-ux): a detached
    // occurrence the union cannot cover comes back as a SUGGESTION
    // (titled from its message head), and the human must know that
    // is where it went
    if (res.reason === 'opposite-wildcards') {
      toast.info(
        `Merged into "${tgt.title}", but no single pattern can cover both shapes: it was NOT broadened. ${res.detached} occurrence${res.detached === 1 ? '' : 's'} re-entered triage and may open new suggestions.`,
      )
    } else if (res.reason === 'target-patternless') {
      toast.info(
        `Merged into "${tgt.title}": the target matches by fingerprint, so there is no pattern to broaden. ${res.detached} occurrence${res.detached === 1 ? '' : 's'} re-entered triage and may open new suggestions.`,
      )
    } else if (res.reason === 'already-covered') {
      toast.success(
        `Merged into "${tgt.title}": the target already claims this defect's shape, its occurrences stayed attached. ${res.absorbed} suggestion${res.absorbed === 1 ? '' : 's'} absorbed.`,
      )
    } else {
      toast.success(
        `Merged into "${tgt.title}": the pattern now claims both shapes, ${res.detached} occurrence${res.detached === 1 ? '' : 's'} re-matched, ${res.absorbed} suggestion${res.absorbed === 1 ? '' : 's'} absorbed.`,
      )
    }
    open.value = false
    emit('merged')
  } catch (err) {
    toast.error(`Merge failed: ${(err as Error).message}`)
  } finally {
    merging.value = false
  }
}
</script>

<template>
  <div
    class="dmerge"
    data-testid="merge-defects"
  >
    <div
      v-if="!open"
      class="dmerge-quiet"
    >
      <button
        class="btn tor-hit"
        type="button"
        aria-keyshortcuts="m"
        data-testid="merge-open"
        @click="open = true"
      >
        <TorIcon
          name="link"
          :size="12"
        />
        Merge into another defect…
      </button>
    </div>
    <template v-else>
      <p
        v-if="!candidates.length"
        class="dmerge-hint"
      >
        No other open defects to merge into.
      </p>
      <template v-else>
        <div class="dmerge-field">
          <label
            class="dmerge-label"
            :for="`merge-target-${defect.id}`"
          >Merge into</label>
          <NSelect
            :id="`merge-target-${defect.id}`"
            :value="targetId"
            :options="targetOptions"
            size="small"
            placeholder="Pick the target defect"
            aria-label="Merge target defect"
            data-testid="merge-target"
            @update:value="(v: string | null) => (targetId = v)"
          />
        </div>
        <!-- the shared ConsequenceStrip (add-defect-view-refactoring
             §1.2) carries the frame; the copy is §1.3 #16 with the
             counts computed, plus the two-saves warning while the S0
             atomic endpoint is pending -->
        <ConsequenceStrip
          label="Confirm the merge"
          testid="merge-strip"
          primary
          :verb="mergeVerb"
          verb-testid="merge-confirm"
          :busy="merging"
          :verb-disabled="!target"
          @confirm="merge"
          @cancel="open = false"
        >
          <template #consequence>
            <ol class="dmerge-plan">
              <li
                v-for="(line, i) in stripCopy"
                :key="i"
              >
                {{ line }}
              </li>
            </ol>
            <p class="dmerge-warn">
              When a wildcard sits on opposite sides of the two shapes (for example a
              trace-only target and a message-only source), no single pattern pair can
              claim both: the merge then only voids this defect, and its occurrences
              re-enter triage as suggestions titled from their failure messages.
              Triage them from the Suggested list.
            </p>
          </template>
          <template #fields>
            <label class="dmerge-retire tor-hit">
              <input
                v-model="retire"
                type="checkbox"
                data-testid="merge-retire"
              >
              Close the emptied defect as invalid
            </label>
          </template>
        </ConsequenceStrip>
      </template>
    </template>
  </div>
</template>

<style scoped>
.dmerge {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
/* fix-touch-floors, lot 3: the verb stands under the pattern's "Save
 * pattern"; their bands need 16 between them */
@media (pointer: coarse) {
  .dmerge {
    margin-top: var(--tor-space-1);
  }
}
.dmerge-quiet {
  display: flex;
}
.dmerge-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.dmerge-field {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.dmerge-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.dmerge-plan {
  margin: 0;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 3px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.dmerge-warn {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.dmerge-retire {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
</style>
