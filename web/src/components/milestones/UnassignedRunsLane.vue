<script setup lang="ts">
/**
 * UnassignedRunsLane (add-analytics-foundations §4 item 1): the
 * Unassigned bucket — dev runs on main/feature branches are
 * first-class, never forced (the Opus law). RSQL `milestone=isnull=true`
 * over the runs list; per-run manual assignment through the same
 * MilestoneCombobox the run detail carries.
 */
import { onMounted, ref } from 'vue'
import type { TestRunItem } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import MilestoneCombobox from './MilestoneCombobox.vue'
import { fetchUnassignedRuns } from './api'
import { useErrorCopy } from '@/composables/useErrorCopy'

const props = defineProps<{ project: string }>()
const emit = defineEmits<{ (e: 'assigned', run: TestRunItem): void }>()

const toast = useToastStore()

const runs = ref<TestRunItem[]>([])
const total = ref(0)
const loading = ref(false)
/** the read's failure, kept as THROWN (an ApiError carries its status): the
 *  error state's copy is derived BY FAILURE KIND through `useErrorCopy`
 *  (fix-error-copy-by-kind-everywhere, R1) */
const { failure: error, copy: errorCopy } = useErrorCopy('Unassigned runs unavailable')

async function load(append = false) {
  if (!props.project) return
  loading.value = true
  error.value = null
  try {
    const env = await fetchUnassignedRuns(props.project, { limit: 50 })
    total.value = env.page?.total ?? env.data.length
    runs.value = append ? [...runs.value, ...env.data] : env.data
  } catch (err) {
    error.value = err
  } finally {
    loading.value = false
  }
}

onMounted(() => void load())

async function onAssigned(run: TestRunItem, milestoneId: string) {
  if (!milestoneId) {
    // cleared: the engine re-derives from the rules — the run stays
    // only if no rule matches; refetch tells the truth
    await load()
    return
  }
  toast.success('Assigned: manual always wins')
  emit('assigned', run)
  runs.value = runs.value.filter((r) => r.id !== run.id)
  total.value = Math.max(0, total.value - 1)
}
</script>

<template>
  <div
    class="lane"
    data-testid="unassigned-lane"
  >
    <p class="hint">
      Runs no source rule matched. Dev runs on main and feature branches
      stay here by design; assign one manually when it belongs to a
      milestone (manual assignments always win over derivation).
    </p>
    <TorSkeleton v-if="loading && !runs.length" />
    <TorErrorState
      v-else-if="errorCopy"
      :message="errorCopy.message"
      :guidance="errorCopy.guidance"
      :correlation-id="errorCopy.correlationId"
      @retry="load"
    />
    <!-- the List's state ladder: the empty rung is TorEmptyState (the
         page's own state, add-ui-page-anatomy task 2.A1b), never a
         prose paragraph -->
    <TorEmptyState
      v-else-if="!runs.length"
      title="No unassigned runs"
      hint="Every run resolves to a milestone."
      data-testid="unassigned-empty"
    />
    <table
      v-else
      class="tbl"
    >
      <thead>
        <tr>
          <th>Run</th>
          <th>Verdict</th>
          <th>Results</th>
          <th>Created</th>
          <th>Assign</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="r in runs"
          :key="r.id"
          :data-testid="`unassigned-${r.id}`"
        >
          <td class="runcell">
            <router-link
              :to="`/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(r.id)}/report`"
              class="runlink"
            >{{ r.title || r.externalRef || r.id }}</router-link>
          </td>
          <td>
            <TorStatusChip
              v-if="r.verdict"
              :status="r.verdict"
              compact
            />
            <span
              v-else
              class="dimword"
            >{{ r.lifecycle }}</span>
          </td>
          <td class="tor-nums dimword">
            {{ (r.counters?.failed ?? 0) + (r.counters?.broken ?? 0) }} / {{ r.counters?.total ?? 0 }} failing
          </td>
          <td class="dimword">
            {{ relTime(r.createdAt) }}
          </td>
          <td>
            <!-- milestone=null: the lane's own filter (milestone=isnull)
                 PROVES these runs unassigned — the explicit null, never
                 the absent-block neutral placeholder -->
            <MilestoneCombobox
              :project="project"
              :testrun-id="r.id"
              :milestone="null"
              @assigned="(id: string) => onAssigned(r, id)"
            />
          </td>
        </tr>
      </tbody>
    </table>
    <button
      v-if="runs.length < total"
      type="button"
      class="tor-btn ghost small more"
      :disabled="loading"
      @click="load(true)"
    >
      Load more ({{ total - runs.length }} left)
    </button>
  </div>
</template>

<style scoped>
.lane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-height: 0;
}
.hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 68ch;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.runcell {
  max-width: 40ch;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.runlink {
  color: var(--color-link-text);
  text-decoration: none;
  /* inline-block: the coarse-pointer floor (audit S-C5) sizes block
   * boxes; a bare inline link in the lane row stays 18px */
  display: inline-block;
}
.runlink:hover {
  text-decoration: underline;
}
.dimword {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.more {
  align-self: flex-start;
}
</style>
