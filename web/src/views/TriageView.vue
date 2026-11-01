<script setup lang="ts">
/**
 * Triage (placeholder scope per add-ui-shell): a read-only window into
 * the triage queue + defect counts from the live API — the full triage
 * surface (confirm/dismiss/defects) belongs to its own change.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope } from '@/api/types'
import { relTime } from '@/lib/format'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'

interface QueueItem {
  id: string
  caseId?: string
  caseName?: string
  reason?: string
  createdAt?: number
}

interface Defect {
  id: string
  kind?: string
  state?: string
  createdAt?: number
}

const route = useRoute()
const project = computed(() => (route.params.project as string) ?? '')

const queue = ref<QueueItem[]>([])
const defects = ref<Defect[]>([])
const loading = ref(true)
const error = ref<Error | null>(null)

async function load() {
  loading.value = true
  error.value = null
  try {
    const [q, d] = await Promise.all([
      api<ListEnvelope<QueueItem>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 8 },
      }).catch(() => ({ data: [] as QueueItem[] })),
      api<ListEnvelope<Defect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 8 },
      }).catch(() => ({ data: [] as Defect[] })),
    ])
    queue.value = q.data
    defects.value = d.data
  } catch (err) {
    error.value = err as Error
  } finally {
    loading.value = false
  }
}
onMounted(load)
</script>

<template>
  <section class="triage">
    <header class="head">
      <div>
        <h1 class="title">
          Triage
        </h1>
        <p class="subtitle">
          Fingerprint queue and defects, read-only preview
        </p>
      </div>
    </header>
    <p class="scope-note">
      This is a first window into the triage API. Confirm, dismiss, defect lifecycle and mutes
      arrive with the triage UI change.
    </p>
    <LoadingSkeleton v-if="loading" />
    <ErrorState
      v-else-if="error"
      :message="error.message"
      @retry="load"
    />
    <div
      v-else
      class="cols"
    >
      <div class="panel">
        <h2>Queue</h2>
        <EmptyState
          v-if="!queue.length"
          title="Queue is empty"
          hint="Nothing is waiting for a triage decision."
        />
        <ul
          v-else
          class="rows"
        >
          <li
            v-for="q in queue"
            :key="q.id"
            class="row"
          >
            <span class="row-main">{{ q.caseName || q.caseId || q.id }}</span>
            <span
              v-if="q.reason"
              class="row-sub"
            >{{ q.reason }}</span>
            <span
              v-if="q.createdAt"
              class="row-time tor-nums"
            >{{ relTime(q.createdAt) }}</span>
          </li>
        </ul>
      </div>
      <div class="panel">
        <h2>Defects</h2>
        <EmptyState
          v-if="!defects.length"
          title="No defects"
          hint="Linked defect records appear here once triage creates them."
        />
        <ul
          v-else
          class="rows"
        >
          <li
            v-for="d in defects"
            :key="d.id"
            class="row"
          >
            <span class="row-main tor-mono">{{ d.id }}</span>
            <span
              v-if="d.kind"
              class="row-sub"
            >{{ d.kind }}</span>
            <span
              v-if="d.state"
              class="row-time"
            >{{ d.state }}</span>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>

<style scoped>
.triage {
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
.cols {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(340px, 1fr));
  gap: var(--tor-space-4);
}
.panel {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4);
  min-width: 0;
}
.panel h2 {
  margin: 0 0 var(--tor-space-3);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.row {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
  padding: 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.row:last-child {
  border-bottom: 0;
}
.row-main {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.row-sub {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.row-time {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
