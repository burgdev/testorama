<script setup lang="ts">
/**
 * Case metrics (add-metric-history slice 2): the deep-linkable metrics
 * page for one case — /projects/{p}/testcases/{caseId}/metrics. The case
 * view's Metrics tab embeds the same MetricHistoryPanel; this route is
 * the shareable URL (…?dims=…&from=30d) and the tier-2 iframe target
 * (?embed=1 renders without the breadcrumb chrome).
 */
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { CaseItem, ListEnvelope } from '@/api/types'
import { useSpaceNav } from '@/lib/spaceNav'

import TorDetailHeader from '@/components/ui/TorDetailHeader.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import MetricHistoryPanel from '@/components/MetricHistoryPanel.vue'
import { shortId } from '@/lib/entityId'
import { usePageNamesStore } from '@/stores/pageNames'

const route = useRoute()
const { projectParams } = useSpaceNav()
const project = computed(() => (route.params.project as string) ?? '')
const caseId = computed(() => (route.params.caseId as string) ?? '')
const embed = computed(() => route.query.embed === '1')

// case display name (best effort — the panel works without it)
const caseName = ref('')
const pageNames = usePageNamesStore()
watch(
  () => [project.value, caseId.value],
  async () => {
    caseName.value = ''
    try {
      const env = await api<ListEnvelope<CaseItem>>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/testcases`,
        { params: { filter: `id==${caseId.value}`, limit: 1 } },
      )
      const found = env.data[0]
      caseName.value = found?.name || found?.fullName || ''
      // the tab's title (openspec add-page-titles R4), under the id of the
      // case that loaded: a late answer never names another address
      if (found) pageNames.set(found.id, caseName.value)
    } catch {
      /* name is decoration; the panel still renders */
    }
  },
  { immediate: true },
)
</script>

<template>
  <section
    class="cmetrics"
    :class="{ embed }"
    data-testid="case-metrics"
  >
    <!-- THE DETAIL HEAD on TorDetailHeader (add-ui-page-anatomy task
         3.A2, D13): the case NAME as the page title (the shareable URL
         names what it shows), the CASE- id chip inline with the full id
         in its title (D6, rule 7), and the back link "‹ Test case"
         (the page's own name: the parent is the case page). The
         kicker "CASE METRICS" and the hand .cm-title rule are retired
         (L27); the page names itself through its one meta fact,
         "Metrics" (the fix round's P2-12: with the kicker gone nothing
         on the page said so). ?embed=1 stays chrome-free (the iframe
         surface). -->
    <TorDetailHeader
      v-if="!embed"
      :id="caseId"
      kind="case"
      :title="caseName || shortId('case', caseId)"
      :back="{ label: 'Test case', to: { name: 'case-detail', params: { ...projectParams(project), caseId } } }"
      data-testid="case-metrics-head"
    >
      <template #meta>
        <TorMetaLine :items="['Metrics']" />
      </template>
    </TorDetailHeader>
    <MetricHistoryPanel
      :project="project"
      :case-id="caseId"
      :embed="embed"
    />
  </section>
</template>

<style scoped>
.cmetrics {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.cmetrics.embed {
  gap: 0;
  padding: 6px;
}
/* the page head is TorDetailHeader's (the back link, the title, the
 * id chip); the spacing below it is the primitive's */
</style>
