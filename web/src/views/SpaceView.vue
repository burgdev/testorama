<script setup lang="ts">
/**
 * SpaceView — the space landing page (add-spaces 6.1, delivered by
 * add-review-hygiene task 8): member projects + aggregate health for one
 * space, the space-scoped counterpart of the projects overview.
 *
 * Composition, not a new API: the projects listing already carries each
 * project's spaceId/spaceName (add-spaces 4.1) and per-project health is
 * the newest run — the same bounded parallel fetch the projects overview
 * performs. The AGGREGATE is the page's point: summed counters over the
 * members' newest runs (the space's current shape) plus a per-verdict
 * project rollup, so a space owner reads health at a glance and drills
 * into any member.
 *
 * Honest states: an unknown space id and a genuinely empty space are
 * indistinguishable without the admin plane (regular users see only
 * member projects) — the empty state's copy covers both and points back
 * to the projects overview.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { api } from '@/api/client'
import type { ListEnvelope, ProjectItem, TestRunItem, Counts } from '@/api/types'
import { GENERAL_SPACE, GENERAL_SPACE_LABEL, resolveSpaceScope, spaceSegmentOf } from '@/lib/spaceNav'
import { passRatePct, relTime } from '@/lib/format'
import StatusLabel from '@/components/StatusLabel.vue'
import CounterBar from '@/components/CounterBar.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()

const loading = ref(true)
/** newest run per member project id (bounded parallel fetches; a miss is
 *  an honest '—' row, never a blocker for the page) */
const latest = ref<Record<string, TestRunItem>>({})

const spaceId = computed(() => String(route.params.spaceId ?? ''))
/** the semantic scope the URL segment names, RESOLVED (fix-space-slug,
 * the opaque-segment law): the reserved "general" segment is the NULL
 * space (ungrouped); an id segment passes through; a SLUG segment (the
 * server's canonical after 301/F5 — the listing carries spaceName, the
 * slug derivable) resolves to its space id; unknown answers itself (the
 * honest empty state) */
const spaceScope = computed(() => resolveSpaceScope(spaceId.value, projects.items))
/** member projects of THIS space, in the server's listing order */
const members = computed(() => projects.items.filter((p) => (p.spaceId ?? '') === spaceScope.value))
const spaceName = computed(
  () =>
    (spaceId.value === GENERAL_SPACE ? GENERAL_SPACE_LABEL : '') ||
    members.value.find((p) => p.spaceName)?.spaceName ||
    spaceId.value,
)

/** summed counters over the members' newest runs — the space's current
 *  shape. Projects without runs contribute nothing (their absence is the
 *  no-runs column of the rollup below). */
const aggregate = computed<Counts>(() => {
  const out: Counts = { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 }
  for (const m of members.value) {
    const run = latest.value[m.id]
    if (!run) continue
    out.passed += run.counters.passed
    out.failed += run.counters.failed
    out.broken += run.counters.broken
    out.skipped += run.counters.skipped
    out.unknown += run.counters.unknown
    out.total += run.counters.total
    out.flaky += run.counters.flaky
  }
  return out
})

/** per-verdict project rollup: how the space's projects stand right now
 *  (a project without runs counts as no-runs, never as passing) */
const rollup = computed(() => {
  const counts = { passed: 0, failed: 0, broken: 0, unknown: 0, 'no-runs': 0 }
  for (const m of members.value) {
    const v = latest.value[m.id]?.verdict ?? 'no-runs'
    if (v in counts) counts[v as keyof typeof counts]++
    else counts.unknown++
  }
  return counts
})

/** THE pass rate (shared passRatePct): passed/total — skipped never
 *  counts as passed; agrees with every other surface. */
const aggregateRate = computed(() => {
  const pct = passRatePct(aggregate.value)
  return pct === null ? '—' : `${pct}%`
})

function memberRate(p: ProjectItem): string {
  const run = latest.value[p.id]
  const pct = run ? passRatePct(run.counters) : null
  return pct === null ? '—' : `${pct}%`
}

function lastActivity(p: ProjectItem): string {
  const run = latest.value[p.id]
  return run ? relTime(run.createdAt) : p.lastTestRunAt ? relTime(p.lastTestRunAt) : '—'
}

function open(projectId: string) {
  // the space segment rides along (add-spaces-first-class): the member's
  // own space is THIS space — derived from the listing (the general
  // segment maps to ungrouped on both ends)
  void router.push({ name: 'testruns', params: { spaceId: spaceSegmentOf(projectId, projects.items), project: projectId } })
}

function back() {
  void router.push({ name: 'dashboard' })
}

onMounted(async () => {
  await projects.load(true)
  loading.value = false
  // newest run per member: limit 1, newest first (bounded parallel calls,
  // the projects overview's own pattern)
  await Promise.all(
    members.value.map(async (p) => {
      try {
        const env = await api<ListEnvelope<TestRunItem>>(
          `/api/v1/projects/${p.id}/testruns`,
          { params: { limit: 1, order: 'created:desc' } },
        )
        if (env.data.length) latest.value[p.id] = env.data[0]
      } catch {
        /* no verdict for this member — still listed */
      }
    }),
  )
})
</script>

<template>
  <section
    class="space-view"
    data-testid="space-landing"
  >
    <header class="head">
      <button
        type="button"
        class="back"
        data-testid="space-back"
        @click="back"
      >
        <TorIcon name="chevron-left" />
        <span>Projects</span>
      </button>
      <div>
        <h1
          class="title"
          data-testid="space-title"
        >
          {{ spaceName }}
        </h1>
        <p
          v-if="!loading && members.length"
          class="subtitle tor-nums"
          data-testid="space-subtitle"
        >
          {{ members.length }} project{{ members.length === 1 ? '' : 's' }}
          · {{ aggregate.total }} test case{{ aggregate.total === 1 ? '' : 's' }} in the newest runs
          · {{ aggregateRate }} pass rate
        </p>
      </div>
    </header>

    <LoadingSkeleton
      v-if="loading"
      :rows="4"
    />
    <ErrorState
      v-else-if="projects.error"
      :message="`Projects unavailable: ${projects.error}`"
      guidance="Check the server is reachable and your API key is valid (Settings)."
      @retry="projects.load(true)"
    />
    <EmptyState
      v-else-if="!members.length"
      title="No projects in this space"
      hint="Either this space has no member projects yet, or the space id is unknown — projects appear here the moment an admin assigns them (Settings → Space plane)."
    />
    <template v-else>
      <!-- aggregate health: the space's current shape at a glance -->
      <section
        class="aggregate"
        aria-label="Space health"
        data-testid="space-aggregate"
      >
        <div class="agg-counters">
          <CounterBar
            :counts="aggregate"
            bar-width="240px"
          />
        </div>
        <ul class="agg-rollup tor-nums">
          <li
            v-for="(n, verdict) in rollup"
            :key="verdict"
            class="roll"
          >
            <StatusLabel
              v-if="verdict !== 'no-runs'"
              :status="String(verdict)"
            />
            <span
              v-else
              class="no-runs"
            >no runs</span>
            <span class="roll-n">{{ n }}</span>
            <span class="tor-sr">project{{ n === 1 ? '' : 's' }}</span>
          </li>
        </ul>
      </section>

      <!-- member projects: newest-run health per member, drill-in rows -->
      <ul
        class="members"
        data-testid="space-members"
      >
        <li
          v-for="p in members"
          :key="p.id"
          class="member"
          tabindex="0"
          :title="`Open ${p.name || p.id}`"
          data-testid="space-member"
          @click="open(p.id)"
          @keydown.enter.prevent="open(p.id)"
        >
          <div class="m-name">
            <span class="tor-mono">{{ p.name || p.id }}</span>
            <span
              v-if="p.kind === 'virtual'"
              class="m-kind"
            >virtual</span>
          </div>
          <StatusLabel :status="latest[p.id]?.verdict ?? 'unknown'" />
          <span class="m-rate tor-nums">{{ memberRate(p) }}</span>
          <span
            class="m-runs tor-nums"
            :title="`${p.testruns} test runs`"
          >{{ p.testruns }} runs</span>
          <span class="m-when tor-nums">{{ lastActivity(p) }}</span>
        </li>
      </ul>
    </template>
  </section>
</template>

<style scoped>
.space-view {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}

.head {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}

.back {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
  align-self: flex-start;
  border: none;
  background: none;
  padding: 0;
  color: var(--color-text-muted);
  font: inherit;
  cursor: pointer;
}

.back:hover {
  color: var(--color-text-primary);
}

.back:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
  border-radius: var(--tor-radius-control);
}

.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}

.subtitle {
  margin: var(--tor-space-1) 0 0;
  color: var(--color-text-muted);
}

.aggregate {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
}

.agg-rollup {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-3);
  list-style: none;
  margin: 0;
  padding: 0;
}

.roll {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-1);
}

.roll-n {
  font-weight: 600;
}

.no-runs {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

.members {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  list-style: none;
  margin: 0;
  padding: 0;
}

.member {
  display: grid;
  grid-template-columns: minmax(10rem, 1fr) auto auto auto auto;
  align-items: center;
  gap: var(--tor-space-4);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  cursor: pointer;
  transition: border-color 120ms ease, background-color 120ms ease;
}

.member:hover {
  border-color: var(--color-intent-primary-bg-hover);
}

.member:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

@media (prefers-reduced-motion: reduce) {
  .member {
    transition: none;
  }
}

.m-name {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-kind {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  padding: 0 var(--tor-space-1);
}

.m-rate {
  min-width: 3.5rem;
  text-align: right;
}

.m-runs,
.m-when {
  color: var(--color-text-muted);
}

/* the tier line (Block 0 R1, lib/viewport.ts) — was 720px. The hidden
 * rate/runs cells are B0-17's finding (D6: mobile may show less) —
 * their second-line restyle rides the space-landing lane. */
@media (max-width: 640px) {
  .member {
    grid-template-columns: 1fr auto;
  }

  .m-rate,
  .m-runs {
    display: none;
  }
}
</style>
