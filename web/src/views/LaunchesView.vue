<script setup lang="ts">
/**
 * Launches: the core query view (spec 04 UX).
 * URL state (shareable deep links): ?filter= &order= &group_by= &top= &saved=
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, downloadUrl } from '@/api/client'
import type { LaunchGroup, LaunchItem, ListEnvelope, PropKeyInfo, SavedFilter } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import FilterBar from '@/components/FilterBar.vue'
import SavedFiltersMenu from '@/components/SavedFiltersMenu.vue'
import LaunchTable from '@/components/LaunchTable.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')

// --- URL-synced state -------------------------------------------------------
const filter = computed(() => (route.query.filter as string) ?? '')
const order = computed(() => (route.query.order as string) ?? 'created:desc')
const groupBy = computed(() => (route.query.group_by as string) ?? '')
const topN = computed(() => (route.query.top as string) ?? '10')
const savedId = computed(() => (route.query.saved as string) ?? '')

function patchQuery(patch: Record<string, string | undefined>) {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) {
    if (v !== undefined && v !== '') q[k] = String(v)
  }
  // replace (not push) is deliberate: filter edits are refinements of the
  // same view — the back button must not replay every keystroke; the
  // launches<->detail transition stays a push, so back still works there.
  router.replace({ query: q })
}
const setFilter = (v: string) => patchQuery({ filter: v || undefined, saved: undefined })
const setOrder = (v: string) => patchQuery({ order: v === 'created:desc' ? undefined : v })
const setGroupBy = (v: string) => patchQuery({ group_by: v || undefined })

/** Applying a saved filter is ONE navigation (filter + saved id together).
 *  The review's clobber came from two synchronous router.replace calls
 *  (update:filter then use-saved), each built from the same stale
 *  route.query — the second overwrote the first's filter. */
function onSavedApply(f: { id: string; filter: string }) {
  patchQuery({ filter: f.filter, saved: f.id })
}

// --- ?saved=<id> deep links -------------------------------------------
// A shared URL carries the saved-filter id, not (only) its RSQL — the id
// is the durable handle; the RSQL resolves here so deep links behave like
// an in-session apply (pill + matching filter), even when ?filter is absent.
const savedDefs = ref<SavedFilter[] | null>(null)
let savedSeq = 0

watch(
  savedId,
  async (id) => {
    if (!id) return
    if (savedDefs.value) {
      const f = savedDefs.value.find((x) => x.id === id)
      if (f && f.filter !== filter.value) patchQuery({ filter: f.filter })
      return
    }
    const mySeq = ++savedSeq
    try {
      const env = await api<{ data: SavedFilter[] }>(`/api/v1/projects/${project.value}/filters`)
      if (mySeq !== savedSeq) return
      savedDefs.value = env.data
      const f = env.data.find((x) => x.id === id)
      if (f && f.filter !== filter.value) patchQuery({ filter: f.filter })
    } catch {
      /* deep link with a dead/unknown saved id: leave the query untouched;
                 the pill still shows and the user can clear it. */
    }
  },
  { immediate: true },
)
watch(project, () => {
  savedDefs.value = null
})

// --- data -------------------------------------------------------------------
const items = ref<LaunchItem[]>([])
const groups = ref<LaunchGroup[] | null>(null)
const groupKeys = ref<string[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref<Error | null>(null)
const propKeys = ref<PropKeyInfo[]>([])
const loadingMore = ref(false)
const exporting = ref(false)
let loadSeq = 0

async function fetchLaunches(append = false) {
  const mySeq = ++loadSeq
  if (!append) loading.value = true
  else loadingMore.value = true
  error.value = null
  try {
    const params: Record<string, string | number | undefined> = {
      limit: 50,
      order: order.value,
    }
    if (filter.value) params.filter = filter.value
    if (groupBy.value) {
      params.group_by = groupBy.value
      params.top = topN.value
    }
    if (append && items.value.length && !groupBy.value) params.offset = items.value.length
    const env = await api<ListEnvelope<LaunchItem | LaunchGroup>>(
      `/api/v1/projects/${project.value}/launches`,
      { params },
    )
    if (mySeq !== loadSeq) return
    total.value = env.page?.total ?? env.data.length
    if (groupBy.value) {
      groups.value = env.data as LaunchGroup[]
      groupKeys.value = env.groupBy ?? groupBy.value.split(',')
      items.value = []
    } else {
      items.value = append ? [...items.value, ...(env.data as LaunchItem[])] : (env.data as LaunchItem[])
      groups.value = null
    }
  } catch (err) {
    if (mySeq !== loadSeq) return
    error.value = err as Error
  } finally {
    if (mySeq === loadSeq) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

async function fetchProps() {
  try {
    const env = await api<{ data: PropKeyInfo[] }>(`/api/v1/projects/${project.value}/properties`)
    propKeys.value = env.data
  } catch {
    /* property suggestions are enhancement; silent degrade */
  }
}

function loadMore() {
  void fetchLaunches(true)
}

async function exportCsv() {
  exporting.value = true
  try {
    const params = new URLSearchParams({ format: 'csv', order: order.value })
    if (filter.value) params.set('filter', filter.value)
    if (groupBy.value) {
      params.set('group_by', groupBy.value)
      params.set('top', topN.value)
    }
    await downloadUrl(`/api/v1/projects/${project.value}/launches?${params}`, `launches-${project.value}.csv`)
    toast.success('CSV download started')
  } catch (err) {
    toast.error(`CSV export failed: ${(err as Error).message}`)
  } finally {
    exporting.value = false
  }
}

const groupOptions = computed(() => {
  const builtin = ['branch', 'lifecycle', 'verdict', 'build_name']
  const propNames = propKeys.value.map((p) => p.key)
  const all = [...new Set([...builtin, ...propNames])]
  return [{ label: 'No grouping', value: '' }, ...all.map((k) => ({ label: k, value: k }))]
})

watch(
  () => [project.value, filter.value, order.value, groupBy.value, topN.value],
  () => {
    void fetchLaunches()
  },
  { immediate: true },
)
watch(project, fetchProps, { immediate: true })

const activeGroup = computed({
  get: () => groupBy.value,
  set: (v: string) => setGroupBy(v),
})

const hasAny = computed(() => total.value > 0)
const filteredEmpty = computed(() => !loading.value && !error.value && !groupBy.value && items.value.length === 0)

onBeforeUnmount(() => loadSeq++)
</script>

<template>
  <section class="launches">
    <header class="head">
      <div>
        <h1 class="title">
          Launches
        </h1>
        <p
          v-if="hasAny"
          class="subtitle tor-nums"
        >
          {{ total.toLocaleString() }} launch{{ total === 1 ? '' : 'es' }}<template v-if="filter">
            matching
          </template>
        </p>
      </div>
      <div class="actions">
        <SavedFiltersMenu
          :filter="filter"
          @apply="onSavedApply"
        />
        <label class="groupby">
          <span class="tor-sr">Group by</span>
          <span
            class="groupby-icon"
            aria-hidden="true"
          ><TorIcon
            name="layers"
            :size="13"
          /></span>
          <select
            id="launch-group-by"
            v-model="activeGroup"
            name="group_by"
            class="groupby-select"
            data-testid="group-by"
          >
            <option
              v-for="o in groupOptions"
              :key="o.value"
              :value="o.value"
            >{{ o.label }}</option>
          </select>
        </label>
        <button
          class="csv"
          type="button"
          :disabled="exporting || (!hasAny && !groupBy)"
          @click="exportCsv"
        >
          <TorIcon
            name="download"
            :size="13"
          />
          <span>CSV</span>
        </button>
      </div>
    </header>

    <FilterBar
      :filter="filter"
      @update:filter="setFilter"
    />

    <template v-if="savedId">
      <p
        class="savedpill"
        data-testid="saved-pill"
      >
        saved filter active
        <button
          type="button"
          class="savedpill-x"
          aria-label="Clear saved filter"
          @click="patchQuery({ saved: undefined, filter: undefined })"
        >
          <TorIcon
            name="x"
            :size="11"
          />
        </button>
      </p>
    </template>

    <LoadingSkeleton v-if="loading && !items.length && !groups" />
    <ErrorState
      v-else-if="error"
      :message="error.message"
      :guidance="error instanceof Error && 'guidance' in error ? String((error as Error & { guidance?: string }).guidance) : undefined"
      @retry="fetchLaunches()"
    />
    <EmptyState
      v-else-if="filteredEmpty"
      :title="filter ? 'No launches match this filter' : 'No launches yet'"
      :hint="filter ? 'Loosen the filter or clear it to see everything.' : 'Upload results for this project and launches appear here.'"
    />
    <LaunchTable
      v-else
      :project="project"
      :items="items"
      :groups="groups"
      :group-keys="groupKeys"
      :order="order"
      :total="total"
      :loading-more="loadingMore"
      @update:order="setOrder"
      @open="(id) => router.push({ name: 'launch-detail', params: { project: project, launchId: id } })"
      @load-more="loadMore"
    />
  </section>
</template>

<style scoped>
.launches {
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
.actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  /* QA5: at 375px the toolbar (Saved / grouping / CSV) wraps to a second
   * line instead of clipping off the viewport edge. */
  flex-wrap: wrap;
  justify-content: flex-end;
}
.groupby {
  position: relative;
  display: inline-flex;
  align-items: center;
}
.groupby-icon {
  position: absolute;
  left: 9px;
  color: var(--color-icon-muted);
  pointer-events: none;
}
.groupby-select {
  height: 32px;
  padding: 0 26px 0 28px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  appearance: none;
  cursor: pointer;
  background-image: none;
}
.groupby-select:hover {
  background: var(--color-control-bg-hover);
}
.csv {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.csv:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.csv:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.savedpill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  margin: 0;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: var(--tor-text-xs);
  color: var(--color-nav-item-text-active);
  background: var(--color-nav-item-bg-active);
}
.savedpill-x {
  display: inline-flex;
  border: 0;
  background: none;
  color: inherit;
  cursor: pointer;
  padding: 2px;
  border-radius: 50%;
}
.savedpill-x:hover {
  background: var(--color-nav-item-bg-active-hover);
}
</style>
