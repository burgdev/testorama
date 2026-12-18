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
 * member projects): the empty state's copy covers both and points back
 * to the projects overview.
 *
 * THE ANATOMY (add-ui-page-anatomy task 4.F, design 1: a List): the
 * space's name on TorPageHeader with its count ("4 projects" from the
 * prop, the rest of the line as meta: D9), the back link in `nav`; the
 * member list is TorListRow (the row is the link, two lines at every
 * tier: the name and its verdict, then the figures); the per-verdict
 * roll-up is a `<dl>` of counters (never a `<ul>` of rows: this is a
 * rows file and L30 reads it).
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { useViewport } from '@/lib/viewport'
import { api } from '@/api/client'
import type { ListEnvelope, ProjectItem, TestRunItem, Counts } from '@/api/types'
import { GENERAL_SPACE, GENERAL_SPACE_LABEL, resolveSpaceScope, spaceSegmentOf } from '@/lib/spaceNav'
import { passRatePct, relTime, EMPTY_VALUE } from '@/lib/format'
import { pluralize } from '@/lib/plural'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'

const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()

const loading = ref(true)
/** the member row's recipe (TorListRow's chapter; the List's tier
 *  switch): at 1024 and up ONE line, the name, its verdict, the facts and
 *  the run count; below, the chapter's narrow form (the verdict leads
 *  line 1 with the name and the facts, the count on line 2) */
const MEMBER_WIDE: readonly (readonly TorListRowSlot[])[] = [['title', 'status', 'meta', 'counts']]
const MEMBER_NARROW: readonly (readonly TorListRowSlot[])[] = [['status', 'title', 'meta'], ['counts']]
const { wide } = useViewport()
const memberLines = computed(() => (wide.value ? MEMBER_WIDE : MEMBER_NARROW))
/** newest run per member project id (bounded parallel fetches; a miss is
 *  an honest EMPTY_VALUE row, never a blocker for the page) */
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
  return pct === null ? EMPTY_VALUE : `${pct}%`
})

function memberRate(p: ProjectItem): string {
  const run = latest.value[p.id]
  const pct = run ? passRatePct(run.counters) : null
  return pct === null ? EMPTY_VALUE : `${pct}%`
}

function lastActivity(p: ProjectItem): string {
  const run = latest.value[p.id]
  return run ? relTime(run.createdAt) : p.lastTestRunAt ? relTime(p.lastTestRunAt) : EMPTY_VALUE
}

/** the member's own route (the row is the link): the space segment rides
 *  along (add-spaces-first-class): the member's own space is THIS space,
 *  derived from the listing (the general segment maps to ungrouped on
 *  both ends) */
function memberTo(projectId: string): RouteLocationRaw {
  return { name: 'testruns', params: { spaceId: spaceSegmentOf(projectId, projects.items), project: projectId } }
}

function back() {
  void router.push({ name: 'dashboard' })
}

/** the header's count line: "n projects" (the prop), then the aggregate facts;
 *  an empty figure has no item (the UI review of round 1, item 4: "— pass
 *  rate" reads as a negative number; the count alone names the empty space) */
const headerMeta = computed(() => [
  `${pluralize(aggregate.value.total, 'test case')} in the newest runs`,
  ...(aggregateRate.value === EMPTY_VALUE ? [] : [`${aggregateRate.value} pass rate`]),
])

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
    <TorPageHeader
      :title="spaceName"
      :count="!loading && members.length ? { n: members.length, noun: 'project' } : undefined"
      :meta="!loading && members.length ? headerMeta : undefined"
    >
      <template #nav>
        <button
          type="button"
          class="back tor-hit"
          data-testid="space-back"
          @click="back"
        >
          <TorIcon name="chevron-left" />
          <span>Projects</span>
        </button>
      </template>
    </TorPageHeader>

    <TorSkeleton
      v-if="loading"
      :rows="4"
    />
    <TorErrorState
      v-else-if="projects.errorCopy"
      :message="projects.errorCopy.message"
      :guidance="projects.errorCopy.guidance"
      :correlation-id="projects.errorCopy.correlationId"
      @retry="projects.load(true)"
    />
    <TorEmptyState
      v-else-if="!members.length"
      title="No projects in this space"
      hint="Either this space has no member projects yet, or the space id is unknown: projects appear here the moment an admin assigns them (Settings → Space plane)."
    />
    <template v-else>
      <!-- aggregate health: the space's current shape at a glance -->
      <section
        class="aggregate"
        aria-label="Space health"
        data-testid="space-aggregate"
      >
        <div class="agg-counters">
          <TorCounterBar :counts="aggregate" />
        </div>
        <!-- the per-verdict roll-up: counters in a definition list (never a
             list of rows: TorListRow's chapter, "a counter roll-up is a <dl>") -->
        <dl
          class="agg-rollup tor-nums"
          aria-label="Projects by verdict"
        >
          <div
            v-for="(n, verdict) in rollup"
            :key="verdict"
            class="roll"
          >
            <dt>
              <TorStatusLabel
                v-if="verdict !== 'no-runs'"
                :status="String(verdict)"
              />
              <span
                v-else
                class="no-runs"
              >no runs</span>
            </dt>
            <dd>
              <span class="roll-n">{{ n }}</span>
              <span class="tor-sr">project{{ n === 1 ? '' : 's' }}</span>
            </dd>
          </div>
        </dl>
      </section>

      <!-- member projects: newest-run health per member; each row is the
           link (TorListRow with href): one line at 1024 and up (the name
           with the "virtual" mark, its verdict, the facts, the run count),
           the two-line narrow form below -->
      <ul
        class="members"
        data-testid="space-members"
      >
        <TorListRow
          v-for="p in members"
          :key="p.id"
          :href="memberTo(p.id)"
          :lines="memberLines"
          separated
          :title="`Open ${p.name || p.id}`"
          data-testid="space-member"
        >
          <template #title>
            <span class="tor-mono">{{ p.name || p.id }}</span>
            <span
              v-if="p.kind === 'virtual'"
              class="m-kind"
            >virtual</span>
          </template>
          <template #status>
            <TorStatusLabel :status="latest[p.id]?.verdict ?? 'unknown'" />
          </template>
          <template #counts>
            <span :title="`${p.testruns} test runs`">{{ pluralize(p.testruns, 'test run') }}</span>
          </template>
          <template #meta>
            <!-- an empty rate is said in words (item 4), never "— pass" -->
            <span>{{ memberRate(p) === EMPTY_VALUE ? 'no pass rate' : `${memberRate(p)} pass` }}</span>
            <span>{{ lastActivity(p) }}</span>
          </template>
        </TorListRow>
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

/* the back link above the title (the header's nav slot): a quiet verb */
.back {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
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

/* the roll-up: a definition list of counters (the term is the verdict,
   the definition the count) */
.agg-rollup {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-3);
  margin: 0;
  padding: 0;
}

.roll {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-1);
}

.roll dt,
.roll dd {
  display: inline-flex;
  align-items: baseline;
  gap: var(--tor-space-1);
  margin: 0;
}

.roll-n {
  font-weight: 600;
}

.no-runs {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* the member list: TorListRow rows (the row is the link; hover is the
   primitive's background, the height the primitive's two-line floor,
   the hairlines the `separated` prop) */
.members {
  display: flex;
  flex-direction: column;
  list-style: none;
  margin: 0;
  padding: 0;
}

.m-kind {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  padding: 0 var(--tor-space-1);
}

.members :deep(.tor-list-row-meta) {
  gap: var(--tor-space-2);
}
</style>
