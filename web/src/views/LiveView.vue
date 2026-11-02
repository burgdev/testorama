<script setup lang="ts">
/**
 * Live grid (spec 05 UI contract): testrun cards for live testruns,
 * arrivals feed, connection state honestly displayed, pause/resume.
 * The SSE store owns transport (reconnect, polling fallback); this view
 * owns the fetch-true-up the store calls back into.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { TestRunItem, ListEnvelope } from '@/api/types'
import { storeToRefs } from 'pinia'
import { useLiveStore, type ConnState } from '@/stores/live'
import { storedKey } from '@/api/client'
import TestRunCard from '@/components/TestRunCard.vue'
import ArrivalsFeed from '@/components/ArrivalsFeed.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const live = useLiveStore()
const { conn, paused } = storeToRefs(live)

const project = computed(() => (route.params.project as string) ?? '')
const testruns = ref<TestRunItem[]>([])
const loading = ref(true)
const error = ref<Error | null>(null)
const tick = ref(Date.now())
let seq = 0
let tickTimer: ReturnType<typeof setInterval> | null = null

async function fetchLive() {
  const mySeq = ++seq
  try {
    const env = await api<ListEnvelope<TestRunItem>>(`/api/v1/projects/${project.value}/testruns`, {
      params: { filter: 'lifecycle==live', limit: 100, order: 'start:desc' },
    })
    if (mySeq !== seq) return
    testruns.value = env.data
    error.value = null
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

onMounted(() => {
  void fetchLive()
  // SSE-driven true-ups (testrun.progress coalesced ≤1/s per testrun on the
  // server) land debounced so a busy grid stays at a bounded fetch rate.
  let refreshTimer: ReturnType<typeof setTimeout> | null = null
  const refreshDebounced = () => {
    if (refreshTimer) return
    refreshTimer = setTimeout(() => {
      refreshTimer = null
      void fetchLive()
    }, 500)
  }
  live.start([`project.${project.value}`], refreshDebounced, { apiKey: () => storedKey() })
  // keep relative times fresh
  tickTimer = setInterval(() => (tick.value = Date.now()), 15000)
})
onBeforeUnmount(() => {
  live.stop()
  if (tickTimer) clearInterval(tickTimer)
  seq++
})

const CONN_TEXT: Record<ConnState, string> = {
  idle: 'offline',
  connecting: 'connecting…',
  live: 'streaming',
  reconnecting: 'reconnecting…',
  polling: 'polling (SSE unavailable)',
}
const CONN_TONE: Record<ConnState, 'ok' | 'warn' | 'off'> = {
  idle: 'off',
  connecting: 'warn',
  live: 'ok',
  reconnecting: 'warn',
  polling: 'warn',
}
</script>

<template>
  <section class="live">
    <header class="head">
      <div>
        <h1 class="title">
          Live
        </h1>
        <p class="subtitle">
          <span
            class="conn"
            :data-conn="conn"
            :class="CONN_TONE[conn]"
          >
            <span
              class="conn-dot"
              aria-hidden="true"
            />
            {{ CONN_TEXT[conn] }}
          </span>
          <span
            v-if="paused"
            class="paused-note"
          >paused — counters frozen until resume</span>
        </p>
      </div>
      <p class="hint">
        Test runs in progress stream here. Reports render when a testrun finishes.
      </p>
    </header>

    <div class="layout">
      <div class="main">
        <LoadingSkeleton v-if="loading" />
        <ErrorState
          v-else-if="error"
          :message="error.message"
          @retry="fetchLive()"
        />
        <EmptyState
          v-else-if="!testruns.length"
          title="Nothing running"
          hint="Test runs stay on this grid while they ingest results. Start a run (testo watch, CI upload with ?live=1) and watch it land here."
        />
        <div
          v-else
          class="cards"
          data-testid="live-cards"
        >
          <TestRunCard
            v-for="l in testruns"
            :key="l.id"
            :testrun="l"
            :now="tick"
            @open="(id) => router.push({ name: 'testrun-detail', params: { project: project, testrunId: id } })"
          />
        </div>
        <details
          v-if="!loading && !error && testruns.length"
          class="finished-note"
        >
          <summary>
            <TorIcon
              name="help"
              :size="12"
            /> Where did finished testruns go?
          </summary>
          They move to Test runs (verdict recorded); the embedded report opens from the testrun page.
        </details>
      </div>
      <ArrivalsFeed class="feed" />
    </div>
  </section>
</template>

<style scoped>
.live {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-height: 0;
}
.head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--tor-space-4);
  flex-wrap: wrap;
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  font-size: var(--tor-text-sm);
}
.hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  max-width: 40ch;
  text-align: right;
}
.conn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-xs);
}
.conn-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.conn.ok .conn-dot {
  background: var(--tor-live-pulse);
}
.conn.warn .conn-dot {
  background: var(--color-status-unknown-text);
}
.conn.off .conn-dot {
  background: var(--color-border-strong);
}
.conn.ok {
  color: var(--tor-live-pulse);
}
.conn.warn {
  color: var(--color-text-secondary);
}
.conn.off {
  color: var(--color-text-muted);
}
.paused-note {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.layout {
  display: grid;
  grid-template-columns: 1fr 360px;
  gap: var(--tor-space-4);
  align-items: start;
  min-height: 0;
}
@media (max-width: 1100px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: var(--tor-space-4);
}
.feed {
  position: sticky;
  top: var(--tor-space-4);
  max-height: calc(100vh - 120px);
}
.finished-note {
  margin-top: var(--tor-space-2);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.finished-note summary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}
</style>
