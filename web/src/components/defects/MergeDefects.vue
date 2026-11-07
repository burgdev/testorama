<script setup lang="ts">
/**
 * MergeDefects (openspec add-defect-pattern-ui): merge-two-defects,
 * composed on the override API the backend exposes (there is no
 * dedicated merge endpoint by design: the archived spec's merge path is
 * the override ownership rule). The composition, stated in the confirm
 * copy and executed in order:
 *
 *   1. the TARGET's pattern is broadened to also claim the source's
 *      shape (PUT override, alternation of the two effective pairs);
 *   2. the SOURCE's pattern is voided (PUT an unmatchable override): its
 *      occurrences re-match, attaching to the target where the broadened
 *      pattern claims them, the rest re-entering triage;
 *   3. the source's computed fingerprint stays unclaimed while it is
 *      overridden (the no-resurrection rule).
 *
 * Order matters: broadening the target first means the voided source's
 * occurrences attach directly instead of bouncing through the queue.
 */
import { computed, ref } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
import {
  effectivePattern,
  mergeOutcome,
  NEVER_MATCH,
  type SignatureDefect,
} from './signature'

const props = defineProps<{
  project: string
  defect: SignatureDefect
  /** other defects eligible as merge targets (open set, self excluded) */
  candidates: SignatureDefect[]
}>()
const emit = defineEmits<{ merged: [] }>()
const toast = useToastStore()

const open = ref(false)
const targetId = ref<string | null>(null)
const retire = ref(true)
const merging = ref(false)

const target = computed(() => props.candidates.find((c) => c.id === targetId.value) ?? null)
const targetOptions = computed(() =>
  props.candidates.map((c) => ({
    label: `${c.title} (${c.state}, ${c.occurrences}×)`,
    value: c.id,
  })),
)

async function merge() {
  const src = props.defect
  const tgt = target.value
  if (!tgt || merging.value) return
  merging.value = true
  try {
    // 1. broaden the target first: the re-matched occurrences must meet
    //    an override that already claims their shape.
    const outcome = mergeOutcome(effectivePattern(tgt), effectivePattern(src))
    const merged = outcome.pattern
    if (merged) {
      try {
        await api(`/api/v1/projects/${props.project}/defects/${tgt.id}/pattern`, {
          method: 'PUT',
          body: {
            message: merged.message,
            trace: merged.trace,
            note: `merge ${src.id} into ${tgt.id}: pattern broadened to claim the merged shape`,
          },
        })
      } catch (err) {
        toast.error(`Target pattern not broadened: ${(err as Error).message}`)
        return
      }
    }
    // 2. void the source: occurrences detach and re-match (the target's
    //    fresh override claims the matching ones), the fingerprint unclaims.
    let detached = 0
    try {
      const res = await api<{ data: { detached: number } }>(
        `/api/v1/projects/${props.project}/defects/${src.id}/pattern`,
        {
          method: 'PUT',
          body: {
            message: NEVER_MATCH,
            trace: '',
            note: `merged into ${tgt.id}: pattern voided, fingerprint unclaimed (no resurrection)`,
          },
        },
      )
      detached = res.data.detached
    } catch (err) {
      toast.error(
        `This defect could not be emptied: ${(err as Error).message}` +
          (merged ? ' The target was already broadened; retry or edit its pattern.' : ''),
      )
      emit('merged')
      return
    }
    // 3. optional bookkeeping: retire the emptied defect.
    if (retire.value) {
      try {
        await api(`/api/v1/projects/${props.project}/defects/${src.id}/transition`, {
          method: 'POST',
          body: { to: 'invalid', note: `merged into ${tgt.id}` },
        })
      } catch (err) {
        toast.info(`Merge done, but retiring failed: ${(err as Error).message}`)
      }
    }
    if (outcome.reason === 'opposite-wildcards') {
      toast.info(
        `Not merged into one pattern: "${tgt.title}" was NOT broadened (the shapes' wildcard sides cannot combine honestly). ${detached} occurrence${detached === 1 ? '' : 's'} re-entered the matching order.`,
      )
    } else if (outcome.reason === 'already-covered') {
      toast.success(
        `Merged into "${tgt.title}": the target already claims this defect's shape. ${detached} occurrence${detached === 1 ? '' : 's'} re-matched. The emptied defect's fingerprint stays unclaimed.`,
      )
    } else {
      toast.success(
        `Merged into "${tgt.title}": ${detached} occurrence${detached === 1 ? '' : 's'} re-matched; the target pattern now claims this defect's shape. The emptied defect's fingerprint stays unclaimed.`,
      )
    }
    open.value = false
    emit('merged')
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
        <ol class="dmerge-plan">
          <li>
            If the two shapes combine, the target's pattern is broadened into an
            override that also claims this defect's shape; alternated sides also
            claim cross combinations of the two shapes' message and trace parts
            that neither defect had on its own. A computed target stops
            fingerprint-matching: from then on the override is authoritative
            and the target's old fingerprint is unclaimed.
          </li>
          <li>
            This defect's pattern is voided: its occurrences re-match, attaching
            to the target where its pattern claims them; any it cannot claim
            re-enter the matching order (another defect may claim them, or they
            open as suggestions).
          </li>
          <li>
            This defect's computed fingerprint stays unclaimed: failures of the
            abandoned shape open fresh suggestions, they never re-attach (no
            resurrection).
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
        <label class="dmerge-retire">
          <input
            v-model="retire"
            type="checkbox"
            data-testid="merge-retire"
          >
          Close the emptied defect as invalid
        </label>
        <div class="dmerge-actions">
          <button
            class="btn primary"
            type="button"
            :disabled="merging || !target"
            data-testid="merge-confirm"
            @click="merge"
          >
            {{ target ? `Merge into "${target.title}"` : 'Merge' }}
          </button>
          <button
            class="btn ghost"
            type="button"
            :disabled="merging"
            @click="open = false"
          >
            Cancel
          </button>
        </div>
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
.dmerge-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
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
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
