<script setup lang="ts">
/**
 * ResultsTreeSidebar (milestone 2, Awesome parity rework): the report
 * tree column, styled like web-awesome's sidebar — a proper group-by
 * DROPDOWN button (menu of groupers, exactly the control Awesome puts
 * above its tree) over the redesigned TreeNodeRow list. Driven by the
 * LANDED server-side results-tree API (internal/query/tree.go — one lazy
 * level per ?node=, per-node counts + verdict mix; grouping stays
 * server-side, decision D7): suite / behaviors / package / file (the
 * API's fixed groupers) plus any label key (label.env, label.severity…).
 *
 * Expansion is lazy (one level per request); selecting a GROUP emits it
 * upward — the parent owns the results list; selecting a RESULT leaf
 * emits it too (the compare harness navigates from tree leaves alone).
 * Levels cap at 200 children (1000 max): truncated levels surface a
 * "showing N of M" indicator with load-more (TreeLevelCap — never silent
 * truncation). Custom-label typing debounces (~300ms) so the picker
 * fetches once per pause, not per keystroke.
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { TreeLevelCap, TreeResult, TreeNode } from '@/api/types'
import TreeNodeRow from './TreeNodeRow.vue'

const props = defineProps<{
  project: string
  testrunId: string
  /** the project-level default group_by (report settings API); the
   *  sidebar's initial grouping falls back to 'suite' when unset */
  defaultGroupBy?: string
  /** CONTROLLED grouping (critic P1-2): when the parent passes this, it
   *  is the single source of truth — the sidebar follows it, never
   * re-derives from report settings (the async settings fetch used to
   * override the parent's tab mid-session: tab said Suites, tree stayed
   * Behaviors). The sidebar's own dropdown still works: it emits
   * update:group-by and the parent echoes it back. */
  groupBy?: string
  /** hide the dropdown + label-input chrome when the PARENT renders its
   *  own grouping tabs (the detail view's tab bar owns the control).
   *  Positive-hide: an ABSENT boolean prop casts to false in Vue, so a
   *  'show' spelling would default to hidden everywhere. */
  hideGroupBy?: boolean
}>()

const emit = defineEmits<{
  select: [node: TreeNode | null]
  'group-by': [groupBy: string]
  'update:group-by': [groupBy: string]
  /** the enclosing GROUP of a clicked result leaf — the tree API gives
   *  leaves their parent's path verbatim (no derivable parent), so ONLY
   *  the sidebar (which expanded the level) knows the real context; the
   *  compare harness drives its results list to the leaf's siblings */
  'select-parent': [node: TreeNode]
}>()

/** the fixed groupers — the API's vocabulary (tree.go), Awesome's names */
const GROUPERS = [
  { value: 'suite', label: 'Suites' },
  { value: 'behaviors', label: 'Behaviors' },
  { value: 'package', label: 'Packages' },
  { value: 'file', label: 'Files' },
] as const

/** controlled = the parent drives grouping (its tabs are the control) */
const controlled = computed(() => props.groupBy !== undefined)

const groupBy = ref<string>(
  (props.groupBy !== undefined
    ? validGroupBy(props.groupBy)
    : validGroupBy(props.defaultGroupBy)) || 'suite',
)

/** validate a group_by value against the known groupers (the API
 *  constrains to suite|behaviors|package|file) */
function validGroupBy(v: string | undefined): string {
  return GROUPERS.some((g) => g.value === v) ? (v as string) : ''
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
  return GROUPERS.find((g) => g.value === groupBy.value)?.label ?? groupBy.value
})

function pickFixed(value: string) {
  customLabel.value = ''
  groupBy.value = value
  menuOpen.value = false
  // controlled mode: the parent owns the state — announce, let it echo
  emit('update:group-by', value)
}

function pickCustom() {
  customLabel.value = customLabel.value || 'severity' // a sane starter key
  menuOpen.value = false
}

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
    { params: { group_by: effectiveGroupBy.value, node: node || undefined, limit } },
  )
  return env.data
}

/** land one level's children + its cap state ('' = the root); every
 *  child records the group it belongs to (select-parent's source). */
function setLevel(node: string, res: TreeResult, limit: number, parentNode?: TreeNode) {
  if (node === '') root.value = res.children
  else childrenOf.set(node, res.children)
  if (parentNode) {
    for (const child of res.children) parentOf.set(child.path, parentNode)
  }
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
    parentOf.clear()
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

function select(node: TreeNode) {
  selectedPath.value = node.path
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
    aria-label="Results tree"
    data-testid="results-tree-sidebar"
  >
    <!-- the group-by dropdown (Awesome's sidebar control): button +
         menu of groupers + the custom-label entry. HIDDEN when the
         parent renders its own grouping tabs (showGroupBy=false — the
         detail view's tab bar is the control, the tree just follows) -->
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
            v-for="g in GROUPERS"
            :key="g.value"
            type="button"
            class="tree-menu-item"
            role="menuitem"
            :class="{ active: !customLabel.trim() && groupBy === g.value }"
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
        </div>
      </div>
    </div>
    <!-- the custom label editor (always present — the quick path to any
         label key; the menu's Custom entry focuses the same input) -->
    <div
      v-if="!hideGroupBy"
      class="tree-label-row"
    >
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
/* the custom-label editor row */
.tree-label-row {
  flex: none;
  display: flex;
  padding: 0 var(--tor-space-2) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tree-label-input {
  flex: 1;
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
</style>
