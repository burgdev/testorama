<script setup lang="ts">
/**
 * MergeDefects (openspec add-defect-pattern-ui + add-defect-view-
 * refactoring §1.3 #16, slice S2): merge-two-defects. The S0 atomic
 * endpoint (POST /defects/{id}/merge) does not exist yet, so the
 * ordered client composition runs (shared with the registry bulk bar
 * via runClientMerge): (1) the TARGET's pattern broadens to claim the
 * source's shape, (2) the SOURCE's pattern voids (occurrences re-match,
 * fingerprint unclaims, no resurrection), (3) optional retire.
 *
 * The strip carries the §1.3 #16 copy with the counts computed; the
 * non-atomic warning stays while S0 is pending, and a step-2 failure
 * toasts the exact state left behind (finding 8).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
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

/** the §1.3 #16 strip copy with computed counts; the first bullet is
 *  honest about the wildcard case where no single pair can combine */
const stripCopy = computed(() => {
  const src = props.defect
  const tgt = target.value
  if (!tgt) return []
  const bits = [
    `Merge "${src.title}" into "${tgt.title}".`,
    outcome.value?.reason === 'opposite-wildcards'
      ? `• No single pattern can cover both shapes ("${tgt.title}" is NOT broadened): "${src.title}" only stops matching, and its occurrences re-enter triage.`
      : `• "${tgt.title}" pattern broadens to cover both shapes.`,
    `• ${src.occurrences} occurrence${src.occurrences === 1 ? '' : 's'} of "${src.title}" re-attach to "${tgt.title}".`,
    `• "${src.title}" stops matching${retire.value ? ' and is invalidated.' : '.'}`,
    'This cannot be undone in one step.',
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
    if (res.reason === 'opposite-wildcards') {
      toast.info(
        `Not merged into one pattern: "${tgt.title}" was NOT broadened (the shapes' wildcard sides cannot combine honestly). ${res.detached} occurrence${res.detached === 1 ? '' : 's'} re-entered the matching order.`,
      )
    } else if (res.reason === 'already-covered') {
      toast.success(
        `Merged into "${tgt.title}": the target already claims this defect's shape. ${res.detached} occurrence${res.detached === 1 ? '' : 's'} re-matched. The emptied defect's fingerprint stays unclaimed.`,
      )
    } else {
      toast.success(
        `Merged into "${tgt.title}": ${res.detached} occurrence${res.detached === 1 ? '' : 's'} re-matched; the target pattern now claims this defect's shape. The emptied defect's fingerprint stays unclaimed.`,
      )
    }
    open.value = false
    emit('merged')
  } catch (err) {
    const e = err as Error & { stage?: string; broadened?: boolean }
    if (e.stage === 'broaden') {
      toast.error(`Target pattern not broadened: ${e.message}`)
    } else if (e.stage === 'void') {
      // finding 8: the exact state left behind, in the design's words
      const tgtName = tgt.title
      const srcName = src.title
      toast.error(
        `"${tgtName}" was broadened but "${srcName}" still matches. Retry merge or clear "${tgtName}"'s override.`,
      )
      emit('merged')
    } else {
      toast.error(`Merge failed: ${e.message}`)
    }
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
        class="btn"
        type="button"
        aria-keyshortcuts="m"
        data-testid="merge-open"
        @click="open = true"
      >
        <TorIcon
          name="link"
          :size="11"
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
              Two separate saves, not one: if the second fails, the target stays
              broadened (retry the merge or clear the target's override). And when a
              wildcard sits on opposite sides of the two shapes (for example a
              trace-only target and a message-only source), no single pattern pair
              can claim both: the merge then only voids this defect, and its
              occurrences re-enter triage.
            </p>
          </template>
          <template #fields>
            <label class="dmerge-retire">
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
