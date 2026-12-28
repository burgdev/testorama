<script setup lang="ts">
/**
 * ReportExternalView (openspec add-report-redesign, task 5.2): the
 * OPEN-EXTERNAL target — a standalone page rendering ONLY one test's
 * details. No navigation chrome at all (bare route: no app sidenav, no
 * topbar, not even the report's own left panel): this URL exists to be
 * sent to someone — "here is the failure" — and nothing else.
 *
 * /projects/{p}/testruns/{id}/report/external/{resultId}
 *
 * The detail body is ComposedResultDetail (the same component every
 * report surface renders — one implementation, every mount) inside a
 * centered column at a readable measure. Selection never lives here
 * (the result id is the route param); the theme follows the browser's
 * document (the persisted data-theme — same origin as the app).
 */
import { computed, ref, watch, watchEffect } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope, ResultItem } from '@/api/types'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { usePageNamesStore } from '@/stores/pageNames'

const route = useRoute()

const project = computed(() => (route.params.project as string) ?? '')
const testrunId = computed(() => (route.params.testrunId as string) ?? '')
const resultId = computed(() => (route.params.resultId as string) ?? '')

const result = ref<ResultItem | null>(null)
const loading = ref(false)
const missing = ref(false)
const error = ref('')
let seq = 0

// the tab's title names the test (openspec add-page-titles R4)
const pageNames = usePageNamesStore()
watchEffect(() => {
  const r = result.value
  if (r) pageNames.set(r.id, r.name || r.fullName)
})

async function load() {
  const mySeq = ++seq
  loading.value = true
  missing.value = false
  error.value = ''
  result.value = null
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results`,
      { params: { filter: `id==${encodeURIComponent(resultId.value)}`, limit: 1 } },
    )
    if (mySeq !== seq) return
    result.value = env.data[0] ?? null
    missing.value = env.data.length === 0
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(() => [project.value, testrunId.value, resultId.value], () => void load(), { immediate: true })

const title = computed(() => result.value?.name || result.value?.fullName || result.value?.stableKey || 'Test details')
</script>

<template>
  <main
    class="ext tor-type-v1"
    data-testid="report-external"
  >
    <header class="ext-head">
      <span class="ext-title">{{ title }}</span>
      <a
        class="ext-open tor-hit"
        :href="`/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(testrunId)}/report/#${encodeURIComponent(resultId)}`"
        title="Open the full two-panel report with this test selected"
      ><TorIcon
        name="external"
        :size="14"
      /> full report</a>
    </header>
    <p
      v-if="loading"
      class="ext-state"
      aria-busy="true"
    >
      loading result…
    </p>
    <p
      v-else-if="error"
      class="ext-state"
      role="alert"
    >
      {{ error }}
    </p>
    <p
      v-else-if="missing"
      class="ext-state"
    >
      This result does not exist in the testrun: it may have been pruned,
      or the link is stale.
    </p>
    <div
      v-else-if="result"
      class="ext-body"
    >
      <ComposedResultDetail
        :project="project"
        :testrun-id="testrunId"
        :result="result"
        heading-tag="h1"
      />
    </div>
  </main>
</template>

<style scoped>
/* chrome-free: the page IS the details — a centered readable column,
 * the document scrolls itself (nothing else exists on the surface). */
.ext {
  min-height: 100dvh;
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-4) var(--tor-space-8);
}
.ext-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  max-width: 980px;
  margin: 0 auto var(--tor-space-3);
}
.ext-title {
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ext-open {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
  text-decoration: none;
}
.ext-open:hover {
  text-decoration: underline;
}
.ext-body {
  max-width: 980px;
  margin: 0 auto;
}
.ext-state {
  max-width: 980px;
  margin: var(--tor-space-4) auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
