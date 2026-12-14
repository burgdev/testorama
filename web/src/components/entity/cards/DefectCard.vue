<script setup lang="ts">
/**
 * The defect card (§3.5): DefectTooltip's body, generalized — the
 * state pill (DefectStatusGlyph, the one defect-state mark), the
 * title, and the occurrence count · category facts. The frame
 * (EntityCard) owns the header/skeleton/failed/footer anatomy; this
 * card owns ONLY the defect's facts and the open route.
 */
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useSpaceNav } from '@/lib/spaceNav'
import { useEntityFetch, type EntityDataMap } from '../useEntityFetch'
import EntityCard from '../EntityCard.vue'
import DefectStatusGlyph from '../DefectStatusGlyph.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'

const props = defineProps<{
  id: string
  project: string
  /** data already in hand (the card contract's `data`) — no fetch */
  data?: EntityDataMap['defect'] | null
  /** the wire pair's state (TorEntityId's `state` prop) — rides the
   *  frame's failed line when the fetch fails (the pair's own facts,
   *  DefectTooltip's contract; the opus-review fix round) */
  state?: string
}>()

const { data, loading, error } = useEntityFetch('defect', () => props.id, () => props.project, () => props.data)

const { projectParams } = useSpaceNav()
const route = computed<RouteLocationRaw>(() => ({
  name: 'defect-detail',
  params: { ...projectParams(props.project), defectId: props.id },
}))

/** the facts line: "7 occurrences · category api" (§3.5) */
const facts = computed(() => {
  const d = data.value
  if (!d) return []
  const occ = `${d.occurrences} occurrence${d.occurrences === 1 ? '' : 's'}`
  return d.category ? [occ, `category ${d.category}`] : [occ]
})
</script>

<template>
  <EntityCard
    :id="id"
    kind="defect"
    :loading="loading"
    :error="error"
    :state="state"
    open-in="Defects"
    :route="route"
  >
    <template v-if="data">
      <DefectStatusGlyph
        :status="data.state"
        variant="pill"
      />
      <p class="def-card-title">
        {{ data.title || '' }}
      </p>
      <TorMetaLine
        class="def-card-facts"
        :items="facts"
      />
    </template>
  </EntityCard>
</template>

<style scoped>
.def-card-title {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.def-card-facts {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
</style>
