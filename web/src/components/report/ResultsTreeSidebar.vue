<script setup lang="ts">
/**
 * ResultsTreeSidebar (openspec add-ui-refactor D0.4): the report style
 * view's tree column, driven by the LANDED server-side results-tree API
 * (internal/query/tree.go — one lazy level per ?node=, per-node counts +
 * verdict mix; grouping stays server-side, decision D7).
 *
 * group_by picker: the fixed groupers (suite / behaviors / package) plus a
 * custom label key (the API's any-label grouper). Expansion is lazy (one
 * level per request); selecting a node emits it upward — the parent owns
 * the results list. Levels cap at 200 children (1000 max): a truncated
 * level surfaces a "showing N of M" indicator with load-more (TreeLevelCap
 * — never silent truncation). Custom-label typing debounces (~300ms) so
 * the picker fetches once per pause, not per keystroke.
 */
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type { TreeLevelCap, TreeResult, TreeNode } from '@/api/types'
import TreeNodeRow from './TreeNodeRow.vue'

const props = defineProps<{
  project: string
  testrunId: string
}>()

const emit = defineEmits<{ select: [node: TreeNode | null]; 'group-by': [groupBy: string] }>()

const GROUPERS = [
  { value: 'suite', label: 'Suites' },
  { value: 'behaviors', label: 'Behaviors' },
  { value: 'package', label: 'Packages' },
] as const

const groupBy = ref<string>('suite')
const customLabel = ref('')
const root = ref<TreeNode[]>([])
const childrenOf = reactive(new Map<string, TreeNode[]>())
/** cap state per expanded level path ('' = the root level): what the API
 *  returned vs what exists — truncated levels render the indicator. */
const capOf = reactive(new Map<string, TreeLevelCap>())
const expanded = ref(new Set<string>())
const selectedPath = ref('')
const loading = ref(false)
const error = ref('')
let seq = 0

/** children caps: 200 per level by default, 1000 server max (the API's
 *  MaxTreeChildren — load-more refetches the whole level at a higher
 *  limit; there is no offset paging on tree levels). */
const TREE_PAGE = 200
const TREE_MAX = 1000

/** the API grouper: a custom label key wins over the fixed grouper */
const effectiveGroupBy = computed(() => {
  const label = customLabel.value.trim()
  return label ? `label.${label}` : groupBy.value
})

const groupOptions = computed(() => {
  const opts: { label: string; value: string }[] = GROUPERS.map((g) => ({
    label: customLabel.value.trim() ? `${g.label} (${g.value})` : g.label,
    value: g.value,
  }))
  const label = customLabel.value.trim()
  if (label) opts.push({ label: `label.${label}`, value: `label.${label}` })
  return opts
})

/** the NSelect value: reflects the effective grouper (label key wins) */
const groupValue = computed({
  get: () => effectiveGroupBy.value,
  set: (v: string) => {
    if (v.startsWith('label.')) {
      customLabel.value = v.slice('label.'.length)
    } else {
      customLabel.value = ''
      groupBy.value = v
    }
  },
})

async function fetchLevel(node: string, limit = TREE_PAGE): Promise<TreeResult> {
  const env = await api<{ data: TreeResult }>(
    `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/results/tree`,
    { params: { group_by: effectiveGroupBy.value, node: node || undefined, limit } },
  )
  return env.data
}

/** land one level's children + its cap state ('' = the root). */
function setLevel(node: string, res: TreeResult, limit: number) {
  if (node === '') root.value = res.children
  else childrenOf.set(node, res.children)
  capOf.set(node, { loaded: res.children.length, total: res.totalChildren, limit })
}

async function load() {
  // boot pending (project unresolved): the tree URL is project-scoped —
  // skip; the watcher below re-fires when boot lands (project becomes
  // non-empty), including for the debounced custom-label path.
  if (!props.project) return
  const mySeq = ++seq
  loading.value = true
  error.value = ''
  try {
    const res = await fetchLevel('', TREE_PAGE)
    if (mySeq !== seq) return
    childrenOf.clear()
    capOf.clear() // stale per-path caps belong to the old grouper
    setLevel('', res, TREE_PAGE)
    expanded.value = new Set()
    selectedPath.value = ''
    // auto-open a single root group (a one-suite run should not cost a click)
    if (root.value.length === 1 && root.value[0]?.expandable) void toggle(root.value[0])
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

/** load-more: refetch the level at a higher limit (no offset paging —
 *  the server caps levels at 1000; at the cap the indicator stays honest
 *  and the affordance disappears). */
async function loadMore(node: string) {
  const cur = capOf.get(node)
  if (!cur || cur.limit >= TREE_MAX || cur.loaded >= cur.total) return
  const limit = Math.min(cur.limit + 800, TREE_MAX)
  error.value = ''
  try {
    const res = await fetchLevel(node, limit)
    setLevel(node, res, limit)
  } catch (err) {
    error.value = (err as Error).message
  }
}

function canLoadMore(cap: TreeLevelCap): boolean {
  return cap.loaded < cap.total && cap.limit < TREE_MAX
}

watch(
  () => [groupBy.value, props.project, props.testrunId] as const,
  () => {
    emit('group-by', effectiveGroupBy.value)
    // the loaded list belongs to the OLD grouper — the parent drops it
    // (review F6: switching group_by used to leave the stale list up).
    emit('select', null)
    void load()
  },
  { immediate: true },
)

/** custom-label TYPING: ~300ms trailing debounce — one fetch per pause,
 *  not per keystroke (review F7; the seq guard already drops stale
 *  answers, this stops the requests themselves). */
let labelTimer: ReturnType<typeof setTimeout> | undefined
watch(customLabel, () => {
  emit('group-by', effectiveGroupBy.value)
  emit('select', null)
  clearTimeout(labelTimer)
  labelTimer = setTimeout(() => void load(), 300)
})
onBeforeUnmount(() => clearTimeout(labelTimer))

async function toggle(node: TreeNode) {
  if (!node.expandable) return
  if (expanded.value.has(node.path)) {
    expanded.value.delete(node.path)
    expanded.value = new Set(expanded.value)
    return
  }
  if (!childrenOf.has(node.path)) {
    try {
      const res = await fetchLevel(node.path, TREE_PAGE)
      setLevel(node.path, res, TREE_PAGE)
    } catch (err) {
      error.value = (err as Error).message
      return
    }
  }
  expanded.value.add(node.path)
  expanded.value = new Set(expanded.value)
}

const rootCap = computed(() => capOf.get(''))

function select(node: TreeNode) {
  selectedPath.value = node.path
  emit('select', node)
}
</script>

<template>
  <nav
    class="tree"
    aria-label="Results tree"
    data-testid="results-tree-sidebar"
  >
    <div class="tree-head">
      <NSelect
        v-model:value="groupValue"
        :options="groupOptions"
        size="small"
        aria-label="Group results by"
        data-testid="tree-group-by"
      />
      <input
        v-model="customLabel"
        class="tree-label-input"
        type="text"
        placeholder="label key…"
        title="Group by any label key (e.g. env, severity, owner)"
        data-testid="tree-custom-label"
      >
    </div>
    <p
      v-if="error"
      class="tree-error"
      role="alert"
    >
      {{ error }}
    </p>
    <p
      v-if="loading && !root.length"
      class="tree-note"
      aria-busy="true"
    >
      loading tree…
    </p>
    <ul
      v-else-if="root.length"
      class="tree-rows"
    >
      <TreeNodeRow
        v-for="n in root"
        :key="n.path"
        :node="n"
        :depth="0"
        :children-of="childrenOf"
        :cap-of="capOf"
        :expanded="expanded"
        :selected-path="selectedPath"
        @toggle="toggle"
        @select="select"
        @load-more="loadMore"
      />
    </ul>
    <p
      v-else
      class="tree-note"
    >
      no grouped results for this testrun
    </p>
    <!-- the root level's cap state (truncated levels never truncate
         silently — the indicator + load-more ride every surface) -->
    <div
      v-if="root.length && rootCap && rootCap.loaded < rootCap.total"
      class="tree-cap"
      data-testid="tree-cap"
    >
      <span class="tor-nums">showing {{ rootCap.loaded }} of {{ rootCap.total }}</span>
      <button
        v-if="canLoadMore(rootCap)"
        class="tree-cap-btn"
        type="button"
        data-testid="tree-cap-more"
        @click="loadMore('')"
      >
        load more
      </button>
      <span
        v-else
        class="tree-cap-max"
      >server cap ({{ TREE_MAX }})</span>
    </div>
  </nav>
</template>

<style scoped>
.tree {
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  background: var(--color-bg-raised);
}
.tree-head {
  display: flex;
  gap: 6px;
  padding: var(--tor-space-2) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  flex: none;
}
.tree-head > :first-child {
  flex: 1;
  min-width: 0;
}
.tree-label-input {
  width: 96px;
  flex: none;
  height: 28px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 0 8px;
}
.tree-label-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tree-error {
  margin: 0;
  padding: var(--tor-space-2);
  font-size: var(--tor-text-xs);
  color: var(--color-status-failed-text);
}
.tree-note {
  margin: 0;
  padding: var(--tor-space-3) var(--tor-space-2);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.tree-rows {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  flex: 1;
  min-height: 0;
}
/* truncated-level indicator (TreeLevelCap): honest counts + the
 * load-more affordance; at the server cap the indicator stays, the
 * button goes. */
.tree-cap {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.tree-cap-btn {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 8px;
  cursor: pointer;
}
.tree-cap-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tree-cap-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tree-cap-max {
  font-size: 11px;
}
</style>
