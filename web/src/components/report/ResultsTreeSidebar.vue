<script setup lang="ts">
/**
 * ResultsTreeSidebar (milestone 2 → add-report-redesign): the report's
 * tree column, styled like web-awesome's sidebar — a proper group-by
 * DROPDOWN button (menu of groupers, exactly the control Awesome puts
 * above its tree) over the redesigned TreeNodeRow list. In the two-panel
 * report this sidebar rides under the sticky filter cluster; the
 * hierarchy dropdown IS the "hierarchy selection" (ours, not an Allure
 * concept — it will read grouping_options from add-grouping-settings
 * when that lands; today it offers the API's groupers + any label key
 * and seeds from the project's /report/settings default).
 *
 * Driven by the LANDED server-side results-tree API (internal/query/
 * tree.go — one lazy level per ?node=, per-node counts + verdict mix;
 * grouping stays server-side, decision D7): suite / behaviors / package
 * / file (the API's fixed groupers) plus any label key
 * (label.env, label.severity…).
 *
 * add-report-redesign additions:
 *   filter            server-side RSQL over the results grammar (status/
 *                     retry/flaky quick filters compose here)
 *   flow              plain-block mode: no own height/scroll — the
 *                     report's left column is the scroll surface
 *   initialExpansion  'level-1' (every root open) | 'first-failure'
 *                     (level 1 open + auto-open down to the first
 *                     failed/broken leaf) — the proposal's expansion law
 *
 * Parity law (allure-parity SKILL): Awesome's tree builder SKIPS
 * absent/unknown parent levels — never a synthesized "Unknown" node at
 * the top. The server's tree API still emits an "Unknown suite" wrapper
 * when the deepest present level is not the first (a flagged server
 * gap); the DISPLAY collapse here bridges exactly the single-unknown-
 * root case (the common one): the wrapper auto-expands and its children
 * render at depth 0.
 *
 * Expansion is lazy (one level per request); levels cap at 200 children
 * (1000 max): truncated levels surface a "showing N of M" indicator
 * with load-more (TreeLevelCap — never silent truncation). Custom-label
 * typing debounces (~300ms). User-opened expansion SURVIVES filter
 * changes (the open paths are refetched); the initial-expansion law
 * applies on the first load of a run/grouping only.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { TreeLevelCap, TreeResult, TreeNode } from '@/api/types'
import { orderLeavesByStart } from '@/lib/treeOrder'
import TreeNodeRow from './TreeNodeRow.vue'

const props = defineProps<{
  project: string
  testrunId: string
  /** the project-level default group_by (report settings API); the
   *  sidebar's initial grouping falls back to 'suite' when unset */
  defaultGroupBy?: string
  /** CONTROLLED grouping (critic P1-2): when the parent passes this, it
   *  is the single source of truth — the sidebar follows it, never
   *  re-derives from report settings. The sidebar's own dropdown still
   *  works: it emits update:group-by and the parent echoes it back. */
  groupBy?: string
  /** hide the dropdown + label-input chrome when the PARENT renders its
   *  own grouping tabs. Positive-hide: an ABSENT boolean prop casts to
   *  false in Vue, so a 'show' spelling would default to hidden. */
  hideGroupBy?: boolean
  /** the hierarchy dropdown's option list — the grouping_options SEAM
   *  (openspec add-report-redesign task 3.3, fed by add-grouping-settings
   *  when that lands): absent = the fixed groupers below, so the future
   *  change is a one-line `:grouping-options="opts"` wiring. */
  groupingOptions?: { value: string; label: string }[]
  /** server-side RSQL filter over the results grammar (status/retry/
   *  flaky from the report's quick filters) — refetches on change. */
  filter?: string
  /** maintainer view (?show=hidden on the report route): a hidden run's
   *  tree is behind the visibility boundary — the flag must ride every
   * level fetch or the tree 404s while the rest of the report loads
   * (caught by the journey suite's zero-failed-fetches guard). */
  showHidden?: boolean
  /** plain-block mode: the sidebar renders in document flow (no own
   *  height, no inner scroll) — the report's left column scrolls. */
  flow?: boolean
  /** initial-expansion law (add-report-redesign task 4.1):
   *  'level-1' = every root group opens; 'first-failure' = level 1
   *  open + auto-opens down to the first failed/broken result. */
  initialExpansion?: 'none' | 'level-1' | 'first-failure'
}>()

const emit = defineEmits<{
  select: [node: TreeNode | null]
  'group-by': [groupBy: string]
  'update:group-by': [groupBy: string]
  /** the enclosing GROUP of a clicked result leaf — the tree API gives
   *  leaves their parent's path verbatim (no derivable parent), so ONLY
   *  the sidebar (which expanded the level) knows the real context */
  'select-parent': [node: TreeNode]
}>()

/** the fixed groupers — the API's vocabulary (tree.go), Awesome's names.
 *  The dropdown renders `options` (the grouping_options seam) — this
 *  static set is the default until add-grouping-settings lands. */
const GROUPERS = [
  { value: 'suite', label: 'Suites' },
  { value: 'behaviors', label: 'Behaviors' },
  { value: 'package', label: 'Packages' },
  { value: 'file', label: 'Files' },
] as const

const options = computed(() => props.groupingOptions ?? [...GROUPERS])

/** controlled = the parent drives grouping (its tabs are the control) */
const controlled = computed(() => props.groupBy !== undefined)

const groupBy = ref<string>(
  (props.groupBy !== undefined
    ? validGroupBy(props.groupBy)
    : validGroupBy(props.defaultGroupBy)) || options.value[0]!.value,
)

/** validate a group_by value against the ACTIVE option set (the API
 *  constrains its fixed groupers; a wired grouping_options list is the
 *  vocabulary by contract) */
function validGroupBy(v: string | undefined): string {
  return options.value.some((g) => g.value === v) ? (v as string) : ''
}
const customLabel = ref('')
const menuOpen = ref(false)
const root = ref<TreeNode[]>([])
const childrenOf = reactive(new Map<string, TreeNode[]>())
/** child path → the group node whose level contains it (the only honest
 *  source of a leaf's parent — see the select-parent emit) */
const parentOf = reactive(new Map<string, TreeNode>())
/** cap state per expanded level path ('' = the root level): what the API
 *  returned vs what exists — truncated levels render the indicator. */
const capOf = reactive(new Map<string, TreeLevelCap>())
const expanded = ref(new Set<string>())
const selectedPath = ref('')
/** the selected RESULT's id (leaf-precise selection — leaves share the
 *  level's path, see TreeNodeRow's selectedResultId) */
const selectedResultId = ref<string | undefined>(undefined)
/** LEAF-ONLY SELECTION (ux-overhaul P1-5): the selected leaf's ANCESTOR
 *  group paths — those rows get the muted .has-selected treatment,
 *  never the selection band (a test click used to outline its parent
 *  too, audit S6/S11). */
const selectedAncestors = ref(new Set<string>())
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

const currentLabel = computed(() => {
  const label = customLabel.value.trim()
  if (label) return `label.${label}`
  return options.value.find((g) => g.value === groupBy.value)?.label ?? groupBy.value
})

function pickFixed(value: string) {
  customLabel.value = ''
  groupBy.value = value
  menuOpen.value = false
  // controlled mode: the parent owns the state — announce, let it echo
  emit('update:group-by', value)
}

function pickCustom() {
  // ONE group-by control (ux-overhaul P1-9): the label editor opens
  // INLINE in the menu — no second full-width input row under it
  labelEditing.value = true
  void nextTick(() => labelInputEl.value?.focus())
}

const labelEditing = ref(false)
const labelInputEl = ref<HTMLInputElement | null>( null)

function onMenuKey(e: KeyboardEvent) {
  if (e.key === 'Escape') menuOpen.value = false
}

function onDocClick(e: MouseEvent) {
  if (menuOpen.value && !(e.target as HTMLElement).closest('.tree-head')) menuOpen.value = false
}

onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  clearTimeout(labelTimer)
})

async function fetchLevel(node: string, limit = TREE_PAGE): Promise<TreeResult> {
  const env = await api<{ data: TreeResult }>(
    `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/results/tree`,
    {
      params: {
        group_by: effectiveGroupBy.value,
        node: node || undefined,
        limit,
        filter: props.filter || undefined,
        show: props.showHidden ? 'hidden' : undefined,
      },
    },
  )
  return env.data
}

/** land one level's children + its cap state ('' = the root); every
 *  child records the group it belongs to (select-parent's source).
 *  Leaves arrive in ingest-seq order — orderLeavesByStart re-derives
 *  EXECUTION order (the sort-bug fix) before they land. */
function setLevel(node: string, res: TreeResult, limit: number, parentNode?: TreeNode) {
  const children = orderLeavesByStart(res.children)
  if (node === '') root.value = children
  else childrenOf.set(node, children)
  if (parentNode) {
    for (const child of children) parentOf.set(child.path, parentNode)
  }
  capOf.set(node, { loaded: res.children.length, total: res.totalChildren, limit })
}

/** the initial-expansion law (task 4.1): level 1 always opens; with
 *  failures present, auto-open down to the first failed/broken leaf. */
async function applyInitialExpansion(mode: 'none' | 'level-1' | 'first-failure') {
  if (mode === 'none') return
  // level 1: every root group opens (lazy levels, one request each)
  for (const node of root.value) {
    if (node.expandable) await quietExpand(node)
  }
  if (mode !== 'first-failure') return
  // descend from the first root that contains failures, first-failing
  // child at every level, until the level's children are result leaves
  let node: TreeNode | undefined = root.value.find((n) => (n.counters.failed ?? 0) + (n.counters.broken ?? 0) > 0)
  let guard = 0
  while (node && node.expandable && guard++ < 12) {
    if (!expanded.value.has(node.path)) await quietExpand(node)
    const kids = childrenOf.get(node.path) ?? []
    const next =
      kids.find((k) => k.type === 'result' && (k.result?.status === 'failed' || k.result?.status === 'broken')) ??
      kids.find((k) => k.type === 'group' && (k.counters.failed ?? 0) + (k.counters.broken ?? 0) > 0)
    if (!next || next.type === 'result' || !next.expandable) return
    node = next
  }
}

/** expand without toggling state (initial expansion + preservation) */
async function quietExpand(node: TreeNode) {
  if (expanded.value.has(node.path)) return
  if (!childrenOf.has(node.path)) {
    try {
      const res = await fetchLevel(node.path, TREE_PAGE)
      setLevel(node.path, res, TREE_PAGE, node)
    } catch (err) {
      error.value = (err as Error).message
      return
    }
  }
  expanded.value.add(node.path)
  expanded.value = new Set(expanded.value)
}

async function load() {
  // boot pending (project unresolved): the tree URL is project-scoped —
  // skip; the watcher below re-fires when boot lands.
  if (!props.project) return
  const mySeq = ++seq
  // preserve the user's opened paths across filter moves: the open set
  // is refetched after the new root lands (a filter change must not
  // collapse the branch a user is reading).
  const keepOpen = [...expanded.value]
  const firstLoad = keepOpen.length === 0 && root.value.length === 0
  loading.value = true
  error.value = ''
  try {
    const res = await fetchLevel('', TREE_PAGE)
    if (mySeq !== seq) return
    childrenOf.clear()
    parentOf.clear()
    capOf.clear() // stale per-path caps belong to the old grouper/filter
    setLevel('', res, TREE_PAGE)
    selectedPath.value = ''
    selectedResultId.value = undefined
    selectedAncestors.value = new Set()
    // display-collapse the single "Unknown" wrapper (parity law: never
    // a synthesized unknown node at the top) — auto-open it so its
    // children render at depth 0 (see rootNodes below).
    if (root.value.length === 1 && root.value[0]?.expandable && root.value[0].key === '') {
      expanded.value = new Set()
      await quietExpand(root.value[0])
    } else {
      expanded.value = new Set()
    }
    if (firstLoad) {
      const mode = props.initialExpansion ?? 'auto-single'
      if (mode === 'auto-single') {
        // legacy default (the compare harness + embeds): a one-suite run
        // should never cost a click
        if (root.value.length === 1 && root.value[0]?.expandable) await quietExpand(root.value[0])
      } else {
        await applyInitialExpansion(mode)
      }
    } else {
      for (const path of keepOpen) {
        if (expanded.value.has(path)) continue
        // the path may not exist under the new grouper — a miss is a
        // no-op (the map simply never fills; the row stays collapsed)
        try {
          const r = await fetchLevel(path, TREE_PAGE)
          if (mySeq !== seq) return
          setLevel(path, r, TREE_PAGE)
          expanded.value.add(path)
          expanded.value = new Set(expanded.value)
        } catch {
          /* a stale path under the new filter: drop it silently */
        }
      }
    }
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

// the project's default group_by may arrive after mount (async fetch) —
// ignored in controlled mode: the parent's prop IS the default (P1-2)
watch(
  () => props.defaultGroupBy,
  (v) => {
    if (controlled.value) return
    const valid = validGroupBy(v)
    if (valid && valid !== groupBy.value) groupBy.value = valid
  },
)

// the CONTROLLED prop: parent tab switches land here (P1-2). A custom
// label never applies in controlled mode (the parent vocabulary is the
// fixed groupers), so switching always clears it.
watch(
  () => props.groupBy,
  (v) => {
    if (v === undefined) return
    const valid = validGroupBy(v)
    if (valid && valid !== groupBy.value) {
      customLabel.value = ''
      groupBy.value = valid
    }
  },
)

// fetch the project's report settings (the default group_by) on mount
// and on project change — the sidebar is self-sufficient, no parent
// needs to wire the setting through. SKIPPED when controlled: the
// async answer used to override the parent's explicit choice.
async function fetchDefaultGroupBy() {
  if (props.groupBy !== undefined) return
  if (!props.project) return
  try {
    const env = await api<{ data: { defaultGroupBy?: string } }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`,
    )
    const valid = validGroupBy(env.data?.defaultGroupBy)
    if (valid && valid !== groupBy.value) {
      groupBy.value = valid
    }
  } catch {
    /* settings not configured — the 'suite' default stands */
  }
}

watch(() => props.project, () => void fetchDefaultGroupBy(), { immediate: true })

watch(
  () => [groupBy.value, props.project, props.testrunId] as const,
  () => {
    emit('group-by', effectiveGroupBy.value)
    // the loaded list belongs to the OLD grouper — the parent drops it
    // (review F6: switching group_by used to leave the stale list up).
    emit('select', null)
    root.value = [] // a grouper switch is a fresh tree: first-load law
    void load()
  },
  { immediate: true },
)

// the quick-filter composition (status/retry/flaky) refetches the tree;
// user-opened branches survive (see load's keepOpen)
watch(
  () => props.filter,
  () => void load(),
)

/** custom-label TYPING: ~300ms trailing debounce — one fetch per pause,
 *  not per keystroke (review F7). */
let labelTimer: ReturnType<typeof setTimeout> | undefined
watch(customLabel, () => {
  emit('group-by', effectiveGroupBy.value)
  emit('select', null)
  clearTimeout(labelTimer)
  labelTimer = setTimeout(() => void load(), 300)
})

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
      setLevel(node.path, res, TREE_PAGE, node)
    } catch (err) {
      error.value = (err as Error).message
      return
    }
  }
  expanded.value.add(node.path)
  expanded.value = new Set(expanded.value)
}

const rootCap = computed(() => capOf.get(''))

/** a root-level leaf's order number (1-based among the level's RESULT
 *  children — awesome's groupOrder; non-leaf → undefined). Leaves share
 *  the level path, so the match rides the unique result id. */
function leafOrderOf(node: TreeNode, siblings: TreeNode[]): number | undefined {
  if (node.type !== 'result' || !node.result) return undefined
  let n = 0
  for (const c of siblings) {
    if (c.type === 'result' && c.result) {
      n += 1
      if (c.result.id === node.result.id) return n
    }
  }
  return undefined
}

/** the display-collapsed unknown wrapper: when the root level is exactly
 *  one unknown group, its children render at depth 0 (the wrapper itself
 *  never shows — the parity law: no synthesized "Unknown" node). */
const unknownWrapper = computed(() =>
  root.value.length === 1 && root.value[0]?.expandable && root.value[0].key === '' ? root.value[0] : null,
)
const rootNodes = computed<TreeNode[]>(() => {
  const wrapper = unknownWrapper.value
  if (!wrapper) return root.value
  return childrenOf.get(wrapper.path) ?? []
})
const wrapperCap = computed(() => {
  const wrapper = unknownWrapper.value
  return wrapper ? capOf.get(wrapper.path) : undefined
})

function select(node: TreeNode) {
  // LEAF-ONLY SELECTION (P1-5): a leaf pick marks ONLY the leaf — its
  // level path (shared with the parent group) is deliberately NOT
  // written to selectedPath, or the group row would select too. The
  // ancestors carry a muted .has-selected treatment instead.
  selectedResultId.value = node.type === 'result' ? node.result?.id : undefined
  selectedPath.value = node.type === 'group' ? node.path : ''
  if (node.type === 'result') {
    const chain = new Set<string>()
    let cur: TreeNode | undefined = parentOf.get(node.path)
    let guard = 0
    while (cur && cur.path && guard++ < 24) {
      chain.add(cur.path)
      cur = parentOf.get(cur.path)
    }
    selectedAncestors.value = chain
  } else {
    selectedAncestors.value = new Set()
  }
  // a result leaf also announces its enclosing group (select-parent): the
  // API gives leaves their parent's path verbatim, so only this map knows
  // the true context; root-level leaves fall back to the synthetic root
  if (node.type === 'result') {
    const parent =
      parentOf.get(node.path) ??
      ({
        type: 'group',
        key: '',
        name: 'Results',
        path: '',
        counters: { total: 0, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
        expandable: true,
      }) satisfies TreeNode
    emit('select-parent', parent)
  }
  emit('select', node)
}
</script>

<template>
  <nav
    class="tree"
    :class="{ flow: props.flow }"
    aria-label="Results tree"
    data-testid="results-tree-sidebar"
  >
    <!-- the group-by dropdown (Awesome's sidebar control): button +
         menu of groupers + the custom-label entry. HIDDEN when the
         parent renders its own grouping tabs (hideGroupBy: the detail
         view's tab bar is the control, the tree just follows) -->
    <div
      v-if="!hideGroupBy"
      class="tree-head"
      @keydown="onMenuKey"
    >
      <div class="tree-menu">
        <button
          type="button"
          class="tree-menu-btn"
          aria-haspopup="menu"
          :aria-expanded="menuOpen"
          data-testid="tree-group-by"
          @click="menuOpen = !menuOpen"
        >
          <span class="tree-menu-label">{{ currentLabel }}</span>
          <span
            class="tree-menu-caret"
            :class="{ open: menuOpen }"
            aria-hidden="true"
          >▾</span>
        </button>
        <div
          v-if="menuOpen"
          class="tree-menu-pop"
          role="menu"
          aria-label="Group results by"
        >
          <button
            v-for="g in options"
            :key="g.value"
            type="button"
            class="tree-menu-item"
            role="menuitem"
            :class="{ active: !customLabel.trim() && groupBy === g.value }"
            :data-testid="`tree-group-${g.value}`"
            @click="pickFixed(g.value)"
          >
            <span class="tree-menu-item-label">{{ g.label }}</span>
            <span
              v-if="!customLabel.trim() && groupBy === g.value"
              class="tree-menu-check"
              aria-hidden="true"
            >✓</span>
          </button>
          <button
            type="button"
            class="tree-menu-item"
            role="menuitem"
            :class="{ active: !!customLabel.trim() }"
            data-testid="tree-group-custom"
            @click="pickCustom"
          >
            <span class="tree-menu-item-label">Custom label…</span>
            <span
              v-if="customLabel.trim()"
              class="tree-menu-check"
              aria-hidden="true"
            >✓</span>
          </button>
          <!-- ONE group-by control (ux-overhaul P1-9): the label editor
               opens INLINE in the menu: the old always-visible input
               row cost the left pane a full-width row before any test -->
          <div
            v-if="labelEditing"
            class="tree-menu-label-editor"
            @keydown.stop
          >
            <input
              ref="labelInputEl"
              v-model="customLabel"
              class="tree-label-input"
              type="text"
              placeholder="label key… e.g. severity"
              title="Group by any label key (e.g. env, severity, owner)"
              data-testid="tree-custom-label"
              @keydown.enter.prevent="menuOpen = false"
              @keydown.esc.prevent="menuOpen = false"
            >
          </div>
        </div>
      </div>
    </div>
    <p
      v-if="error"
      class="tree-error"
      role="alert"
    >
      {{ error }}
    </p>
    <p
      v-if="loading && !rootNodes.length"
      class="tree-note"
      aria-busy="true"
    >
      loading tree…
    </p>
    <ul
      v-else-if="rootNodes.length"
      class="tree-rows"
    >
      <TreeNodeRow
        v-for="n in rootNodes"
        :key="n.path"
        :node="n"
        :depth="0"
        :children-of="childrenOf"
        :cap-of="capOf"
        :expanded="expanded"
        :selected-path="selectedPath"
        :selected-result-id="selectedResultId"
        :has-selected-paths="selectedAncestors"
        :order="leafOrderOf(n, rootNodes)"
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
         silently: the indicator + load-more ride every surface). When
         the unknown wrapper is display-collapsed, its cap IS the visible
         root's cap. -->
    <div
      v-if="rootNodes.length && (wrapperCap ?? rootCap) && (wrapperCap ?? rootCap)!.loaded < (wrapperCap ?? rootCap)!.total"
      class="tree-cap"
      data-testid="tree-cap"
    >
      <span class="tor-nums">showing {{ (wrapperCap ?? rootCap)!.loaded }} of {{ (wrapperCap ?? rootCap)!.total }}</span>
      <button
        v-if="canLoadMore((wrapperCap ?? rootCap)!)"
        class="tree-cap-btn"
        type="button"
        data-testid="tree-cap-more"
        @click="loadMore(unknownWrapper ? unknownWrapper.path : '')"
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
/* flow mode (the report's left column): plain block in document flow —
 * the rows render unclipped and the COLUMN is the scroll surface */
.tree.flow {
  height: auto;
  min-height: 0;
}
.tree.flow .tree-rows {
  overflow-y: visible;
  flex: none;
}
/* the group-by dropdown (Awesome's control above its tree) */
.tree-head {
  display: flex;
  padding: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  flex: none;
  position: relative;
}
.tree-menu {
  position: relative;
  flex: 1;
  min-width: 0;
}
.tree-menu-btn {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  min-height: 30px;
  padding: 2px 8px 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.tree-menu-btn:hover {
  background: var(--color-control-bg-hover);
}
.tree-menu-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tree-menu-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tree-menu-caret {
  flex: none;
  font-size: 10px;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.tree-menu-caret.open {
  transform: rotate(180deg);
}
.tree-menu-pop {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 20;
  display: flex;
  flex-direction: column;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
  max-height: 50vh;
  overflow-y: auto;
}
.tree-menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border: 0;
  background: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  padding: 6px 10px;
  cursor: pointer;
}
.tree-menu-item:hover {
  background: var(--color-control-bg-hover);
}
.tree-menu-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tree-menu-item.active {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.tree-menu-item-label {
  min-width: 0;
}
.tree-menu-check {
  flex: none;
  color: var(--color-intent-primary-text);
  font-size: 11px;
}
/* the custom-label editor: INLINE in the group-by menu (one control,
 * never a second full-width row) */
.tree-menu-label-editor {
  padding: 4px 6px 6px;
  border-top: 1px solid var(--color-border-subtle);
  margin-top: 2px;
}
.tree-label-input {
  width: 100%;
  min-width: 0;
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
  padding: var(--tor-space-1) var(--tor-space-1);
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
/* reduced motion: the dropdown caret is instant, never animated */
@media (prefers-reduced-motion: reduce) {
  .tree-menu-caret {
    transition: none;
  }
}
</style>
