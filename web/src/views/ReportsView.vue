<script setup lang="ts">
/**
 * Reports (placeholder scope per add-ui-shell): recent finished testruns
 * with their report routing decision (status endpoint) — link-out or
 * embedded viewer, exactly what the testrun page offers, as a list.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { TestRunItem, ListEnvelope, ReportStatus } from '@/api/types'
import { relTime } from '@/lib/format'
import StatusLabel from '@/components/StatusLabel.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()
const project = computed(() => (route.params.project as string) ?? '')

const testruns = ref<TestRunItem[]>([])
const reports = ref<Record<string, ReportStatus>>({})
const loading = ref(true)
const error = ref<Error | null>(null)

async function load() {
  loading.value = true
  error.value = null
  try {
    const env = await api<ListEnvelope<TestRunItem>>(`/api/v1/projects/${project.value}/testruns`, {
      params: { filter: 'lifecycle==finished', limit: 12, order: 'finished:desc' },
    })
    testruns.value = env.data
    await Promise.all(
      env.data.slice(0, 12).map(async (l) => {
        try {
          const st = await api<{ data: ReportStatus }>(`/api/v1/projects/${project.value}/testruns/${l.id}/report`)
          reports.value[l.id] = st.data
        } catch {
          /* testrun without report: shown as unavailable */
        }
      }),
    )
  } catch (err) {
    error.value = err as Error
  } finally {
    loading.value = false
  }
}
onMounted(load)

function href(l: TestRunItem): string {
  const r = reports.value[l.id]
  if (!r) return ''
  if (r.mode === 'link' && r.url) return r.url
  if (r.mode === 'embedded' && r.available && r.viewer) return r.viewer
  return ''
}
</script>

<template>
  <section class="reports">
    <header class="head">
      <div>
        <h1 class="title">
          Reports
        </h1>
        <p class="subtitle">
          Recent finished testruns and their reports
        </p>
      </div>
    </header>
    <p class="scope-note">
      Reports are embedded Allure viewers (or external links) per testrun. Trends and cross-testrun
      report pages arrive with the reports change.
    </p>
    <LoadingSkeleton v-if="loading" />
    <ErrorState
      v-else-if="error"
      :message="error.message"
      @retry="load"
    />
    <EmptyState
      v-else-if="!testruns.length"
      title="No finished testruns"
      hint="Finish a testrun and its report appears here."
    />
    <ul
      v-else
      class="rows"
    >
      <li
        v-for="l in testruns"
        :key="l.id"
        class="row"
      >
        <StatusLabel :status="l.verdict || 'unknown'" />
        <span class="row-ref tor-mono">{{ l.externalRef || l.title || l.id }}</span>
        <span class="row-when tor-nums">{{ relTime(l.finishedAt || l.createdAt) }}</span>
        <a
          v-if="href(l)"
          class="row-open"
          :href="href(l)"
          :target="reports[l.id]?.mode === 'link' ? '_blank' : undefined"
          :rel="reports[l.id]?.mode === 'link' ? 'noopener noreferrer' : undefined"
        >
          <TorIcon
            name="external"
            :size="12"
          />
          {{ reports[l.id]?.mode === 'link' ? 'external' : 'open' }}
        </a>
        <span
          v-else
          class="row-none"
        >no report</span>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.reports {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.scope-note {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 70ch;
}
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
  overflow: hidden;
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 8px var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.row:last-child {
  border-bottom: 0;
}
.row-ref {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.row-when {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.row-open {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: var(--tor-text-xs);
}
.row-none {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
