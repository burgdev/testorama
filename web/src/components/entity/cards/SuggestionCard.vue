<script setup lang="ts">
/**
 * The suggestion card (§3.5): the sample message (the queue row's
 * line-1) and the candidate defect as a NESTED TorEntityId
 * action="none" — an id inside a card never opens a second card
 * (§3.4: one open per level; the defect id is a citation, not a
 * trigger). Open goes to the registry with the row selected (?s=).
 */
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useSpaceNav } from '@/lib/spaceNav'
import { useEntityFetch, type EntityDataMap } from '../useEntityFetch'
import EntityCard from '../EntityCard.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'

const props = defineProps<{
  id: string
  project: string
  /** data already in hand (the card contract's `data`) — no fetch */
  data?: EntityDataMap['suggestion'] | null
}>()

const { data, loading, error } = useEntityFetch('suggestion', () => props.id, () => props.project, () => props.data)

const { projectParams } = useSpaceNav()
const route = computed<RouteLocationRaw>(() => ({
  name: 'defects',
  params: projectParams(props.project),
  query: { s: props.id },
}))

/** the sample message: the first line, never the whole trace */
const message = computed(() => (data.value?.sampleMessage ?? '').split('\n')[0] ?? '')
const candidateDefect = computed(() => data.value?.defectId ?? '')
</script>

<template>
  <EntityCard
    :id="id"
    kind="suggestion"
    :loading="loading"
    :error="error"
    open-in="Defects"
    :route="route"
  >
    <template v-if="data">
      <p class="sug-card-msg">
        {{ message }}
      </p>
      <p
        v-if="candidateDefect"
        class="sug-card-cand"
      >
        <span class="sug-card-cand-word">candidate defect</span>
        <TorEntityId
          :id="candidateDefect"
          kind="defect"
          variant="chip"
          glyph
        />
      </p>
    </template>
  </EntityCard>
</template>

<style scoped>
.sug-card-msg {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.sug-card-cand {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin: 0;
}
.sug-card-cand-word {
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
</style>
