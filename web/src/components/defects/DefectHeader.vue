<script setup lang="ts">
/**
 * DefectHeader (openspec add-defect-view-refactoring §2.3, slice S1):
 * the defect detail's header block, moved verbatim out of DefectsView
 * — the state presentation (StateStepper's S1 home) beside the title
 * and the facts line. S2 adds the action bar and the inline rename on
 * this same component; every class and testid here is the monolith's.
 */
import { relTime } from '@/lib/format'
import type { SignatureDefect } from '@/components/defects/signature'
import StateStepper from '@/components/defects/StateStepper.vue'

defineProps<{
  defect: SignatureDefect
}>()
</script>

<template>
  <div class="detail-head">
    <StateStepper :state="defect.state" />
    <div class="detail-head-main">
      <p class="dtitle-main">
        {{ defect.title }}
      </p>
      <p class="dsub">
        <!-- 23×-vs-8 (ux-overhaul P2): occurrences is the ALL-TIME
             counter; the Test runs section below lists only runs
             that still RETAIN one — two different numbers, now
             labeled as such -->
        {{ defect.category }} · {{ defect.occurrences }}× all-time · updated
        {{ relTime(defect.updatedAt) }}
      </p>
    </div>
  </div>
</template>

<style scoped>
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
.dtitle-main {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.dsub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
