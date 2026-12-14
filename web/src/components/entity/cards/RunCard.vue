<script setup lang="ts">
/**
 * The run card (§3.5): the title (the name-fallback law: title ||
 * externalRef || shortId — never a raw id), the verdict chip, the
 * counters line (TorCounterBar, the one counters surface) and the
 * started-at relative time with the absolute stamp in title.
 */
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { shortId } from '@/lib/entityId'
import { absTime, relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { useEntityFetch, type EntityDataMap } from '../useEntityFetch'
import EntityCard from '../EntityCard.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'

const props = defineProps<{
  id: string
  project: string
  /** data already in hand (the card contract's `data`) — no fetch */
  data?: EntityDataMap['run'] | null
}>()

const { data, loading, error } = useEntityFetch('run', () => props.id, () => props.project, () => props.data)

const { projectParams } = useSpaceNav()
// TestRunReportView loads a hidden run ONLY under ?show=hidden (its
// own law, line ~179) — a card peeking a hidden run must open the
// report the same way or the opened tree 404s. The query rides the
// route only for hidden runs (readers never see it); the maintainer
// gate stays the server's (should-fix 9's ruling, EntityCard.md).
const route = computed<RouteLocationRaw>(() => ({
  name: 'testrun-report',
  params: { ...projectParams(props.project), testrunId: props.id },
  ...(data.value?.hidden?.hidden ? { query: { show: 'hidden' } } : {}),
}))

/** the name-fallback law (§3.7.3): title || externalRef || shortId */
const title = computed(() => data.value?.title || data.value?.externalRef || shortId('run', props.id))
const verdict = computed(() => data.value?.verdict || '')
/** the run's own clock: startedAt when it started, else createdAt */
const startedAt = computed(() => data.value?.startedAt ?? data.value?.createdAt ?? 0)
</script>

<template>
  <EntityCard
    :id="id"
    kind="run"
    :loading="loading"
    :error="error"
    open-in="Report"
    :route="route"
  >
    <template v-if="data">
      <p class="run-card-title">
        {{ title }}
      </p>
      <div class="run-card-line">
        <TorStatusChip
          v-if="verdict"
          :status="verdict"
        />
        <TorCounterBar :counts="data.counters" />
      </div>
      <p
        class="run-card-when"
        :title="absTime(startedAt)"
      >
        started {{ relTime(startedAt) }}
      </p>
    </template>
  </EntityCard>
</template>

<style scoped>
.run-card-title {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.run-card-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-2);
}
.run-card-when {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
</style>
