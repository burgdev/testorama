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
import MetricHistoryPanel from '@/components/MetricHistoryPanel.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()
const project = computed(() => (route.params.project as string) ?? '')
const caseId = computed(() => (route.params.caseId as string) ?? '')
const embed = computed(() => route.query.embed === '1')

// case display name (best effort — the panel works without it)
const caseName = ref('')
watch(
  () => [project.value, caseId.value],
  async () => {
    caseName.value = ''
    try {
      const env = await api<ListEnvelope<CaseItem>>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/testcases`,
        { params: { filter: `id==${caseId.value}`, limit: 1 } },
      )
      caseName.value = env.data[0]?.name || env.data[0]?.fullName || ''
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
    <nav
      v-if="!embed"
      class="crumbs"
      aria-label="Breadcrumb"
    >
      <router-link
        class="back"
        :to="{ name: 'case-detail', params: { project, caseId } }"
      >
        <TorIcon
          name="back"
          :size="13"
        /> Case
      </router-link>
      <TorIcon
        name="chevron-right"
        :size="12"
      />
      <span class="tor-mono crumb-ref">{{ caseName || caseId.slice(0, 16) }}</span>
      <TorIcon
        name="chevron-right"
        :size="12"
      />
      <span class="crumb-here">Metrics</span>
    </nav>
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
.crumbs {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-link-text);
  text-decoration: none;
}
.back:hover {
  color: var(--color-link-text-hover);
}
.crumb-ref {
  color: var(--color-text-secondary);
}
.crumb-here {
  color: var(--color-text-primary);
  font-weight: 500;
}
</style>
