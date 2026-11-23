<script setup lang="ts">
/**
 * The case card (§3.5): the full dotted name (the name-fallback law),
 * the last status chip, the owner, and the flaky/muted marks — the
 * suppression words, never bare glyphs (status never color alone).
 */
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { shortId } from '@/lib/entityId'
import { useSpaceNav } from '@/lib/spaceNav'
import { useEntityFetch, type EntityDataMap } from '../useEntityFetch'
import EntityCard from '../EntityCard.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'

const props = defineProps<{
  id: string
  project: string
  /** data already in hand (the card contract's `data`) — no fetch */
  data?: EntityDataMap['case'] | null
}>()

const { data, loading, error } = useEntityFetch('case', () => props.id, () => props.project, () => props.data)

const { projectParams } = useSpaceNav()
const route = computed<RouteLocationRaw>(() => ({
  name: 'case-detail',
  params: { ...projectParams(props.project), caseId: props.id },
}))

/** the name-fallback law (§3.7.3): fullName || name || shortId */
const title = computed(() => data.value?.fullName || data.value?.name || shortId('case', props.id))
const status = computed(() => data.value?.currentStatus || '')
/** "ada · flaky · muted · 412 runs" — the owner first, then the marks
 *  (words, never color-only glyphs), then the run count */
const facts = computed(() => {
  const c = data.value
  if (!c) return []
  const out: Array<string | false> = [c.ownerName || c.ownerId || false, c.flaky && 'flaky', c.muted && 'muted']
  if (c.runs) out.push(`${c.runs.toLocaleString()} runs`)
  return out
})
</script>

<template>
  <EntityCard
    :id="id"
    kind="case"
    :loading="loading"
    :error="error"
    open-in="Test cases"
    :route="route"
  >
    <template v-if="data">
      <p class="case-card-title">
        {{ title }}
      </p>
      <div class="case-card-line">
        <TorStatusChip
          v-if="status"
          :status="status"
        />
      </div>
      <TorMetaLine
        class="case-card-facts"
        :items="facts"
      />
    </template>
  </EntityCard>
</template>

<style scoped>
.case-card-title {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.case-card-line {
  display: flex;
  align-items: center;
}
.case-card-facts {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
</style>
