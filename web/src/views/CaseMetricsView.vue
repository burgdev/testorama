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
import { shortCaseId } from '@/lib/caseIdentity'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import MetricHistoryPanel from '@/components/MetricHistoryPanel.vue'

const route = useRoute()
const { projectParams } = useSpaceNav()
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
    <!-- ux-overhaul #7: the "Case › name › Metrics" trail is gone — it
         duplicated the shell crumb (Projects / project / Test cases).
         The page keeps its subject: the case NAME as the page title
         (the shareable URL names what it shows), the id beneath it;
         ?embed=1 stays chrome-free (the iframe surface). -->
    <header
      v-if="!embed"
      class="cm-head"
    >
      <p class="cm-kicker">
        Case metrics
      </p>
      <h1
        class="cm-title"
        :title="caseName || caseId"
      >
        {{ caseName || shortCaseId(caseId) }}
      </h1>
      <!-- the id under the title is TorEntityId (S5, §3.7: the raw
           24-char c-hash is never reader-facing — the short badge +
           the full id in the title, the entity's own link shape) -->
      <TorEntityId
        v-if="caseName"
        :id="caseId"
        class="cm-sub"
        kind="case"
        action="link"
        :to="{ name: 'case-detail', params: { ...projectParams(project), caseId } }"
      />
    </header>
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
/* the page head (ux-overhaul #7): the case NAME as the page title —
 * the same title/sub pattern as SettingsView (kicker names the page
 * type on a shareable deep link; the mono sub carries the full id) */
.cm-head {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.cm-kicker {
  margin: 0;
  font-size: var(--tor-text-2xs);
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.cm-title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
  overflow-wrap: anywhere;
}
.cm-sub {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
</style>
