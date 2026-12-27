<script setup lang="ts">
/**
 * UnassignedRunsLane (add-analytics-foundations §4 item 1): the
 * Unassigned bucket — dev runs on main/feature branches are
 * first-class, never forced (the Opus law). RSQL `milestone=isnull=true`
 * over the runs list; per-run manual assignment through the same
 * MilestoneCombobox the run detail carries.
 *
 * Below 1024 each run is the Test runs list's own row (RunListRow) with
 * the combobox as the row's control (simplify-phone-lists R5): a table
 * of five columns scrolled sideways on a phone and put the control off
 * the screen. A press or a key on the control is the control's; anywhere
 * else on the row opens the run. From 1024 up the table stays.
 */
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { TestRunItem } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import MilestoneCombobox from './MilestoneCombobox.vue'
import RunListRow from '@/components/runs/RunListRow.vue'
import { windowMedianMs } from '@/lib/runStability'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { fetchUnassignedRuns } from './api'
import { useErrorCopy } from '@/composables/useErrorCopy'

const props = defineProps<{ project: string }>()
const emit = defineEmits<{ (e: 'assigned', run: TestRunItem): void }>()

const toast = useToastStore()
const router = useRouter()
const { projectParams } = useSpaceNav()
/** the tier (L8): the table from 1024 up, run rows below */
const { wide } = useViewport()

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

/** the duration window the rows' slow chip reads */
const median = computed(() => windowMedianMs(runs.value))

function open(id: string) {
  void router.push({ name: 'testrun-report', params: { ...projectParams(props.project), testrunId: id } })
}

/** A TAP BESIDE AN OPEN PICKER ONLY CLOSES IT. The popover closes on the
 *  press and the click goes on to what lies under the finger, so the press
 *  is read here first: this capture handler runs before the popover's
 *  document listener, while the picker still stands. It arms one capture
 *  listener for this press's click, which stops it before the row or its
 *  reference's link. Armed natively and per press: a click handler standing
 *  in the template would stamp every click first, and under a frozen clock
 *  Vue then drops the control's own handler */
function onRowsPointerdown(e: PointerEvent) {
  const rows = e.currentTarget as HTMLElement
  rows.removeEventListener('click', stopClickBesidePicker, true)
  if (rows.querySelector('.tor-list-row-actions [aria-expanded="true"]')) {
    rows.addEventListener('click', stopClickBesidePicker, { capture: true, once: true })
  }
}
/** a row's own control keeps its click (another row's opens that row's
 *  picker), and so does a key's click (detail 0), which no press went before */
function stopClickBesidePicker(e: MouseEvent) {
  if (!e.detail || (e.target as Element).closest('.tor-list-row-actions')) return
  e.preventDefault()
  e.stopPropagation()
}

/** Enter or Space on the focused ROW opens the run; a key on anything
 *  inside it (the ref's link, the control, its picker) is not the row's */
function onRowKeydown(e: KeyboardEvent, id: string) {
  if (e.target !== e.currentTarget || (e.key !== 'Enter' && e.key !== ' ')) return
  e.preventDefault()
  open(id)
}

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
    <!-- BELOW 1024: the Test runs rows, the control last on the second
         line. milestone=null as in the table below -->
    <ul
      v-else-if="!wide"
      class="rows"
      data-testid="unassigned-rows"
      @pointerdown.capture="onRowsPointerdown"
    >
      <RunListRow
        v-for="r in runs"
        :key="r.id"
        :run="r"
        :project="project"
        :window="median ?? undefined"
        :data-testid="`unassigned-${r.id}`"
        @open="open"
        @keydown="onRowKeydown($event, r.id)"
      >
        <template #actions>
          <span class="assign">
            <MilestoneCombobox
              :project="project"
              :testrun-id="r.id"
              :milestone="null"
              @assigned="(id: string) => onAssigned(r, id)"
            />
          </span>
        </template>
      </RunListRow>
    </ul>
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
/* the rows' card: the Test runs list's own, and its container (the row
 * sizes its totals by the list's width) */
.rows {
  container-type: inline-size;
  list-style: none;
  margin: 0;
  padding: 0;
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
}
.assign {
  display: inline-flex;
  align-items: center;
}
/* THE CONTROL'S OWN ROOM on a touch screen: its 44px band (.tor-hit)
 * lies inside its row, so a tap near its edge never reaches a neighbour */
@media (pointer: coarse) {
  .assign {
    min-width: 44px;
    min-height: 44px;
    justify-content: flex-end;
  }
}
</style>
