<script setup lang="ts">
/**
 * Project landing (DESIGN.md v2 §3): `/` is a projects LIST — name,
 * last-run verdict + counter-bar, pass rate, updated time, teal hover row
 * — never an identical card grid and never a hero-metric block. The most
 * recently active project gets one distinct raised row. A server with a
 * single project skips the stopover and redirects straight in; an empty
 * server gets the onboarding state.
 */
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { api } from '@/api/client'
import type { ListEnvelope, TestRunItem } from '@/api/types'
import { pct, relTime } from '@/lib/format'
import StatusLabel from '@/components/StatusLabel.vue'
import CounterBar from '@/components/CounterBar.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'

const router = useRouter()
const projects = useProjectsStore()

const loading = ref(true)
/** latest testrun per project id (parallel bounded fetches; a miss is an
 *  honest '—', never a blocker for the landing itself) */
const latest = ref<Record<string, TestRunItem>>({})

onMounted(async () => {
  await projects.load(true)
  loading.value = false
  if (projects.items.length === 1) {
    router.replace({ name: 'cases', params: { project: projects.items[0].id } })
    return
  }
  // last run per project: limit 1, newest first (a few projects = a few
  // cheap parallel calls; landing shows the first page of projects only)
  await Promise.all(
    projects.items.slice(0, 20).map(async (p) => {
      try {
        const env = await api<ListEnvelope<TestRunItem>>(
          `/api/v1/projects/${p.id}/testruns`,
          { params: { limit: 1, order: 'created:desc' } },
        )
        if (env.data.length) latest.value[p.id] = env.data[0]
      } catch {
        /* no verdict column for this project — still listed */
      }
    }),
  )
})

const recentId = computed(() => {
  let best = ''
  let bestAt = 0
  for (const p of projects.items) {
    if ((p.lastTestRunAt ?? 0) > bestAt) {
      bestAt = p.lastTestRunAt ?? 0
      best = p.id
    }
  }
  return best
})

function passRate(p: { id: string }): string {
  const l = latest.value[p.id]
  if (!l || !l.counters.total) return '—'
  return pct((l.counters.passed + l.counters.skipped) / l.counters.total)
}

function open(id: string) {
  void router.push({ name: 'cases', params: { project: id } })
}

function retry() {
  void projects.load(true).then(() => {
    if (projects.items.length === 1) {
      void router.replace({ name: 'cases', params: { project: projects.items[0].id } })
    }
  })
}
</script>

<template>
  <section class="landing">
    <header class="head">
      <div>
        <h1 class="title">
          Projects
        </h1>
        <p
          v-if="projects.items.length"
          class="subtitle tor-nums"
        >
          {{ projects.items.length }} project{{ projects.items.length === 1 ? '' : 's' }}
        </p>
      </div>
    </header>

    <LoadingSkeleton v-if="loading" />
    <ErrorState
      v-else-if="projects.error"
      :message="`Projects unavailable: ${projects.error}`"
      guidance="Check the server is reachable and your API key is valid (Settings)."
      @retry="retry"
    />
    <EmptyState
      v-else-if="!projects.items.length"
      title="No projects yet"
      hint="Upload results for a project and it appears here: curl -F files=@results.zip <server>/api/v1/projects/<name>/uploads"
    />
    <div
      v-else
      class="tablewrap"
    >
      <table class="ptable">
        <thead>
          <tr>
            <th scope="col">
              Project
            </th>
            <th scope="col">
              Last run
            </th>
            <th scope="col">
              Results
            </th>
            <th
              scope="col"
              class="num"
            >
              Pass rate
            </th>
            <th
              scope="col"
              class="num"
            >
              Test runs
            </th>
            <th scope="col">
              Updated
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="p in projects.items.slice(0, 20)"
            :key="p.id"
            :class="{ recent: p.id === recentId }"
            tabindex="0"
            @click="open(p.id)"
            @keydown.enter.prevent="open(p.id)"
          >
            <td class="pname">
              <span class="pname-main">{{ p.name || p.id }}</span>
              <span
                v-if="p.description"
                class="pname-sub"
              >{{ p.description }}</span>
            </td>
            <td>
              <StatusLabel
                v-if="latest[p.id]"
                :status="latest[p.id]!.verdict || 'unknown'"
              />
              <span
                v-else
                class="none"
              >—</span>
            </td>
            <td>
              <CounterBar
                v-if="latest[p.id]"
                :counts="latest[p.id]!.counters"
                :numeric="false"
                bar-width="96px"
              />
              <span
                v-else
                class="none"
              >—</span>
            </td>
            <td class="tor-nums num">
              {{ passRate(p) }}
            </td>
            <td class="tor-nums num">
              {{ p.testruns }}
            </td>
            <td class="muted tor-nums">
              {{ p.lastTestRunAt ? relTime(p.lastTestRunAt) : '—' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<style scoped>
.landing {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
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
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.tablewrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  overflow-x: auto;
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
}
.ptable {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.ptable th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
/* numeric columns: headers align with their right-aligned values */
.ptable th.num {
  text-align: right;
}
.ptable td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  white-space: nowrap;
}
.ptable tbody tr:last-child td {
  border-bottom: 0;
}
.ptable tbody tr {
  cursor: pointer;
}
/* teal hover row */
.ptable tbody tr:hover {
  background: var(--color-accent-bg-subtle);
}
.ptable tbody tr:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the most recently active project: one distinct RAISED row */
.ptable tbody tr.recent {
  background: var(--color-bg-raised);
  box-shadow: inset 0 0 0 1px var(--color-accent-border);
}
.ptable tbody tr.recent:hover {
  background: color-mix(in oklab, var(--color-bg-raised) 88%, var(--color-accent-bg-subtle));
}
.pname {
  max-width: 360px;
}
.pname-main {
  display: block;
  color: var(--color-text-primary);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
}
.pname-sub {
  display: block;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
}
.none {
  color: var(--color-text-muted);
}
.muted {
  color: var(--color-text-muted);
  font-variant-numeric: tabular-nums;
}
.num {
  text-align: right;
}
</style>
