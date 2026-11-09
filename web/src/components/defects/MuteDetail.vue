<script setup lang="ts">
/**
 * MuteDetail (OWNER RULING 2 / U1+U2): the mute's detail pane in the
 * unified registry — the retired MutesLane's row, promoted to a pane so
 * every row kind gets the same right half. The primary verb is Demute
 * (the ruling's word: "mute a 'demute' button"), T0 immediate with the
 * optimistic removal + rollback the lane already had (the shell owns
 * the action). Defect-driven mutes state their law: they lift by
 * themselves when their defect closes.
 */
import { computed } from 'vue'
import { relTime } from '@/lib/format'
import type { Mute } from '@/api/types'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'

const props = defineProps<{
  mute: Mute
  /** id of the in-flight action (disables its controls) */
  acting: string
}>()

const emit = defineEmits<{
  demute: [m: Mute]
  'open-defect': [id: string]
}>()

const driven = computed(() => !!props.mute.defectId)
/** the honest kind token for the line-2 grammar */
const kindToken = computed(() =>
  driven.value ? 'defect-driven mute · lifts when the defect closes' : 'manual case mute',
)
</script>

<template>
  <div
    class="mdetail"
    data-testid="mute-detail"
  >
    <div class="detail-head">
      <div class="detail-head-main">
        <DefectStatusGlyph status="muted" />
        <span class="mname tor-mono">{{ mute.caseName || mute.caseId.slice(0, 14) }}</span>
      </div>
      <button
        class="btn primary"
        type="button"
        :disabled="acting === mute.id"
        data-testid="mute-demute"
        @click="emit('demute', mute)"
      >
        Demute
      </button>
    </div>

    <p class="kind-token">
      {{ kindToken }}<template v-if="mute.until">
        · expires {{ relTime(mute.until) }}
      </template>
    </p>

    <dl class="mfacts">
      <div>
        <dt>Reason</dt>
        <dd>{{ mute.reason }}</dd>
      </div>
      <div>
        <dt>Muted by</dt>
        <dd>{{ mute.createdBy }} · {{ relTime(mute.createdAt) }}</dd>
      </div>
      <div>
        <dt>Case</dt>
        <dd>
          <router-link
            class="tor-mono dlink"
            :to="{ name: 'case-detail', params: { project: mute.projectId, caseId: mute.caseId } }"
          >{{ mute.caseId.slice(0, 14) }}</router-link>
        </dd>
      </div>
      <div v-if="mute.defectId">
        <dt>Defect</dt>
        <dd>
          <button
            class="dlink"
            type="button"
            title="open the driving defect"
            @click="emit('open-defect', mute.defectId!)"
          >
            {{ mute.defectId.slice(0, 14) }}
          </button>
        </dd>
      </div>
    </dl>

    <p class="law">
      While muted, this case's failures stay recorded on runs and defects but
      stop failing test run verdicts. Demuting is immediate: the next failure
      fails verdicts again.
    </p>
  </div>
</template>

<style scoped>
.mdetail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-5);
  max-width: 72ch;
}
.detail-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  justify-content: space-between;
  flex-wrap: wrap;
}
.detail-head-main {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.mname {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.kind-token {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.mfacts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--tor-space-2) var(--tor-space-4);
  margin: var(--tor-space-2) 0;
  padding: var(--tor-space-3) 0 0;
  border-top: 1px solid var(--color-border-subtle);
}
.mfacts dt {
  font-size: var(--tor-text-xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  margin-bottom: 2px;
}
.mfacts dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.dlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.dlink:hover {
  text-decoration: underline;
}
.law {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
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
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
