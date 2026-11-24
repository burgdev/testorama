<script setup lang="ts">
/**
 * ReportCompareView (openspec add-ui-refactor D0.4, rebuild): the DEV-ONLY
 * fullscreen parity harness at /testruns/{id}/report/compare-awesome-testorama/
 * — BARE (route meta.bare: no app nav spine, no topbar; App.vue renders the
 * embed shell), three columns:
 *
 *   [ NAV | TESTORAMA | AWESOME ]
 *
 *   NAV        testrun selector + the results tree (ResultsTreeSidebar,
 *              one lazy level per ?node=) + the selected group's results
 *              list — one selection surface driving BOTH panes.
 *   TESTORAMA  the composed detail INLINE (ComposedResultDetail — no
 *              iframe, no chrome): this is the embeddable surface proof —
 *              the same component drops into any view without a frame.
 *   AWESOME    the vendored web-awesome app (same-origin iframe through
 *              ReportViewer: theme + brand sync) booted on the same #rid.
 *
 * SYNC (honest limits, kept from the previous two-frame design):
 *   nav click / address-bar hash → both panes (the awesome frame is
 *   re-KEYED onto the new #rid — its boot hash is the only way in);
 *   a frame's own hashchange/replaceState NEVER fires the parent's
 *   hashchange, and the vendored app cannot post back (never forked) —
 *   clicks inside AWESOME do not sync out, by design.
 * The old postMessage channel is retired with the tor iframe: the tor
 * pane is now in THIS document, so its selection is plain component state.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { navColumnOff, withFlags, offValue } from '@/lib/chromeFlags'
import type { ListEnvelope, ResultItem, TestRunItem, TreeLevelCap, TreeNode, TreeResult } from '@/api/types'
import { humanDuration } from '@/lib/format'

import { awesomeStyleUrl } from '@/lib/reportStyles'
import { PreactIsland } from '@/lib/preactIsland'
import { allureIcons, SvgIcon } from '@allurereport/web-components/core'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import ReportViewer from '@/components/report/ReportViewer.vue'
import ResultsTreeSidebar from '@/components/report/ResultsTreeSidebar.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { shortId } from '@/lib/entityId'

const route = useRoute()
const router = useRouter()

const testrunId = computed(() => String(route.params.testrunId ?? ''))

/** left NAV column visibility (S6, §7.4's fourth-meaning ruling: the
 * flag is `?navcol=0` — ONE flag, ONE meaning; the compare family's
 * legacy `?nav=0` reads as the alias through lib/chromeFlags'
 * navColumnOff, never rewritten). The header button toggles it. */
const navVisible = computed(() => !navColumnOff(route))
function toggleNav() {
  // THE S6 REVIEW ROUND's fix (broken both ways before): hiding writes
  // `navcol=0` — the reader's own spelling (`navColumnOff` reads
  // `navcol === '0'`, and `flagValue` could only build `'1'`) — and
  // showing REMOVES the flag (the shown state is the default; a
  // `navcol=1` would be an unread third state) while dropping the
  // legacy `nav=0` alias in the same patch (an alias landing keeps
  // its column hidden forever otherwise — one flag, one meaning)
  void router.replace({
    query: withFlags(route, { navcol: offValue(navVisible.value), nav: undefined }),
    hash: window.location.hash || undefined,
  })
}

// --- boot: resolve the project (the deep-route mount has no :project) --------

const project = ref('')
const bootError = ref('')

/** one data-file fetch under the style mount resolves the project for the
 *  project-scoped reads (runs list, results, tree) — the same convention
 *  as the per-result doc; external deep links carry no app context. */
async function boot() {
  bootError.value = ''
  try {
    const summary = await api<{ testorama?: { project?: string } }>(
      `/testruns/${encodeURIComponent(testrunId.value)}/report/testorama/summary.json`,
    )
    const p = summary.testorama?.project
    if (!p) throw new Error('the report data carries no project block')
    project.value = p
    void loadRuns()
  } catch (err) {
    bootError.value = (err as Error).message
  }
}

watch(testrunId, () => void boot(), { immediate: true })

// --- the run selector ---------------------------------------------------------

const runs = ref<TestRunItem[]>([])
const runsLoading = ref(false)

async function loadRuns() {
  if (!project.value) return
  runsLoading.value = true
  try {
    const env = await api<ListEnvelope<TestRunItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns`,
      { params: { limit: 50, order: 'created:desc' } },
    )
    runs.value = env.data
  } catch {
    runs.value = [] // the selector degrades to the current run below
  } finally {
    runsLoading.value = false
  }
}

/** options always include the CURRENT run (a hand-built deep link to a run
 *  beyond the newest 50, or a failed fetch, must not break the selector). */
const runOptions = computed(() => {
  const out = runs.value.map((r) => ({
    label: `${r.title || r.externalRef || shortId('run', r.id)} · ${r.counters.total}`,
    value: r.id,
  }))
  if (!out.some((o) => o.value === testrunId.value)) {
    out.unshift({ label: shortId('run', testrunId.value), value: testrunId.value })
  }
  return out
})

/** switching runs is ONE route navigation (same route, new params): the
 *  testrunId watcher re-boots everything and clears the selection — the
 *  old #rid belongs to the old run. vue-router writes the new URL without
 *  the hash, which is exactly the reset we want. */
function switchRun(id: string | null) {
  if (!id || id === testrunId.value) return
  void router.push({ name: 'report-compare', params: { testrunId: id } })
}

// --- selection: one state driving BOTH panes -----------------------------------

const selected = ref<ResultItem | null>(null)
const selectedExtra = ref<ResultItem | null>(null) // fetch-by-id beyond the list
const selectLoading = ref(false)
const selectMissing = ref(false)
/** the shared #rid: what the address bar carried at boot, or the last
 *  nav/detail selection — drives the AWESOME frame's src (re-keyed). */
const rid = ref('')
/** force the awesome frame onto the new hash: each src change needs a
 *  fresh document (the vendored app boots on its own hash router). */
const awesomeKey = ref(0)
let sseq = 0

function hashRid(): string {
  const h = window.location.hash
  return h.startsWith('#') ? decodeURIComponent(h.slice(1)).trim() : ''
}

function setRid(r: string) {
  if (rid.value === r) return
  rid.value = r
  awesomeKey.value++ // reboot the awesome frame onto the new #rid
}

/** nav click (tree leaf or list row): the pane renders inline + the
 *  awesome frame re-boots; replaceState mirrors the deep link (no history
 *  spam — back/forward keeps working through the hashchange listener). */
function selectResult(r: ResultItem) {
  selected.value = r
  selectedExtra.value = null
  selectMissing.value = false
  setRid(r.id)
  window.history.replaceState(null, '', `#${encodeURIComponent(r.id)}`)
}

/** resolve a #rid: local hit in the loaded list, the cached fetch-by-id,
 *  else the one-row fetch (id== filter), else the honest missing state. */
async function resolveRid(r: string) {
  const local = nodeResults.value.find((n) => n.result?.id === r)?.result ?? null
  if (local) {
    selected.value = local
    selectedExtra.value = null
    selectMissing.value = false
    setRid(r)
    return
  }
  if (selectedExtra.value?.id === r) {
    selected.value = selectedExtra.value
    setRid(r)
    return
  }
  const mySeq = ++sseq
  selectLoading.value = true
  selectMissing.value = false
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results`,
      { params: { filter: `id==${r}`, limit: 1 } },
    )
    if (mySeq !== sseq) return
    selectedExtra.value = env.data[0] ?? null
    selected.value = env.data[0] ?? null
    selectMissing.value = env.data.length === 0
    if (env.data.length) setRid(r)
  } catch {
    if (mySeq !== sseq) return
    selectMissing.value = true
  } finally {
    if (mySeq === sseq) selectLoading.value = false
  }
}

/** the ADDRESS BAR channel (back/forward, external links, manual edits):
 *  re-resolve + re-sync both panes; our own selections write replaceState
 *  which never fires this. */
function onHashChange() {
  const r = hashRid()
  if (!r) {
    selected.value = null
    selectedExtra.value = null
    selectMissing.value = false
    setRid('')
    return
  }
  if (!project.value) return // boot pending — the project watch re-runs this
  if (r === rid.value && selected.value) return
  void resolveRid(r)
}

onMounted(() => window.addEventListener('hashchange', onHashChange))
onBeforeUnmount(() => window.removeEventListener('hashchange', onHashChange))
// boot landing re-runs a pending initial resolution (project arrives
// AFTER mount; a hash sitting in the URL must select)
watch(project, (p) => {
  if (p && hashRid() && !selected.value) onHashChange()
})

// --- the tree + the selected group's results list (the NAV column) -------------

const treeNode = ref<TreeNode | null>(null)
const nodeChildren = ref<TreeNode[]>([])
const listCap = ref<TreeLevelCap | null>(null)
const listLoading = ref(false)
const listError = ref('')
let lseq = 0

/** children caps: 200 per level by default, 1000 server max (the API's
 *  MaxTreeChildren — load-more refetches the level at a higher limit). */
const NODE_PAGE = 200
const NODE_MAX = 1000

/** the tree API needs the SAME group_by as the sidebar for path
 *  expansion — the sidebar reports it on every grouper move. */
const currentGroupBy = ref('suite')

async function fetchNodeChildren(node: TreeNode, limit: number): Promise<TreeResult> {
  const env = await api<{ data: TreeResult }>(
    `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results/tree`,
    {
      params: {
        group_by: currentGroupBy.value || 'suite',
        node: node.path || undefined,
        limit,
      },
    },
  )
  return env.data
}

/** a tree click: a RESULT leaf selects it (drives both panes — the
 *  sidebar announces its enclosing group via select-parent, which loads
 *  the leaf's siblings into the list); a GROUP loads its children into
 *  the list below the tree. */
async function onTreeNode(node: TreeNode | null) {
  if (node?.type === 'result' && node.result) {
    selectResult(node.result)
    return
  }
  treeNode.value = node
  const mySeq = ++lseq
  listError.value = ''
  listCap.value = null
  if (!node) {
    nodeChildren.value = []
    return
  }
  listLoading.value = true
  try {
    const res = await fetchNodeChildren(node, NODE_PAGE)
    if (mySeq !== lseq) return
    nodeChildren.value = res.children
    listCap.value = { loaded: res.children.length, total: res.totalChildren, limit: NODE_PAGE }
    // synthetic parents (leaf-driven, opus #4) carry zero counters — land
    // the honest total; real tree nodes already have it
    if (treeNode.value?.path === node.path) {
      treeNode.value = { ...node, counters: { ...node.counters, total: res.totalChildren } }
    }
  } catch (err) {
    if (mySeq !== lseq) return
    listError.value = (err as Error).message
  } finally {
    if (mySeq === lseq) listLoading.value = false
  }
}

function onGroupByChange(gb: string) {
  currentGroupBy.value = gb
  // the loaded list belongs to the OLD grouper — drop it (review F6)
  treeNode.value = null
  nodeChildren.value = []
  listCap.value = null
}

/** load-more for the list: refetch the node's children at a higher limit
 *  (no offset paging on tree levels; at the server cap of 1000 the
 *  indicator stays and the affordance disappears). */
async function loadMoreChildren() {
  const node = treeNode.value
  const cur = listCap.value
  if (!node || !cur || cur.limit >= NODE_MAX || cur.loaded >= cur.total) return
  const limit = Math.min(cur.limit + 800, NODE_MAX)
  const mySeq = ++lseq
  listError.value = ''
  listLoading.value = true
  try {
    const res = await fetchNodeChildren(node, limit)
    if (mySeq !== lseq) return
    nodeChildren.value = res.children
    listCap.value = { loaded: res.children.length, total: res.totalChildren, limit }
  } catch (err) {
    if (mySeq !== lseq) return
    listError.value = (err as Error).message
  } finally {
    if (mySeq === lseq) listLoading.value = false
  }
}

const nodeResults = computed(() => nodeChildren.value.filter((n) => n.type === 'result' && n.result))
const nodeGroups = computed(() => nodeChildren.value.filter((n) => n.type === 'group'))

/** the pager context (S1): position of the selection inside the loaded
 *  list — hosts without a list simply omit it */
const neighbors = computed(() => {
  const rows = nodeResults.value.map((n) => n.result!)
  const idx = rows.findIndex((r) => r.id === selected.value?.id)
  if (idx < 0) return undefined
  return {
    prev: idx > 0 ? rows[idx - 1] : undefined,
    next: idx < rows.length - 1 ? rows[idx + 1] : undefined,
    index: idx + 1,
    total: rows.length,
  }
})

function navigateTo(rid: string) {
  const row = nodeResults.value.find((n) => n.result?.id === rid)?.result
  if (row) selectResult(row)
  else {
    window.history.replaceState(null, '', `#${encodeURIComponent(rid)}`)
    onHashChange()
  }
}

// --- run switch: full reset -----------------------------------------------------

watch(testrunId, () => {
  selected.value = null
  selectedExtra.value = null
  selectMissing.value = false
  rid.value = ''
  awesomeKey.value++
  treeNode.value = null
  nodeChildren.value = []
  listCap.value = null
})

// --- the awesome pane ------------------------------------------------------------

const awesomeHref = computed(
  () => awesomeStyleUrl(testrunId.value) + (rid.value ? `#${encodeURIComponent(rid.value)}` : ''),
)
</script>

<template>
  <div
    class="cmp"
    data-testid="report-compare-view"
  >
    <header class="cmp-head">
      <span class="cmp-title">Report style parity: Testorama vs Awesome</span>
      <span class="cmp-note">one selection, two renderers: functional parity, not pixel parity · clicks inside Awesome cannot sync back (never forked)</span>
      <span class="cmp-spacer" />
      <button
        type="button"
        class="cmp-nav-toggle"
        :title="navVisible ? 'Hide the navigation column (?navcol=0: pure two-pane comparison)' : 'Show the navigation column'"
        :aria-pressed="!navVisible"
        data-testid="compare-nav-toggle"
        @click="toggleNav"
      >
        <PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: navVisible ? allureIcons.lineLayoutsLayoutTop : allureIcons.lineLayoutsColumns2, size: 's' }"
        />
      </button>
      <ThemeToggle />
    </header>

    <div
      v-if="bootError"
      class="cmp-boot-error"
      role="alert"
    >
      Cannot load this report: {{ bootError }}
    </div>

    <div
      v-else
      class="cmp-body"
      :class="{ 'hide-nav': !navVisible }"
    >
      <!-- NAV: run selector + tree + the selected group's results -->
      <nav
        v-if="navVisible"
        class="cmp-nav"
        aria-label="Compare navigation"
        data-testid="compare-nav"
      >
        <div class="nav-runs">
          <PreactIsland
            class="nav-runs-icon"
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineHelpersPlayCircle, size: 's' }"
          />
          <span class="nav-runs-label">Run</span>
          <!-- S-C3 #1 (audit cluster 2): the shell's run-picker INPUT is
               named — Naive's wrapper aria-label never reaches the
               internal filter input (axe's `label` rule), so the name
               rides input-props onto the input itself -->
          <NSelect
            :value="testrunId"
            :options="runOptions"
            :loading="runsLoading"
            size="small"
            filterable
            aria-label="Testrun"
            :input-props="{ 'aria-label': 'Testrun' }"
            data-testid="compare-run-select"
            @update:value="switchRun"
          />
        </div>
        <div class="nav-tree">
          <ResultsTreeSidebar
            :project="project"
            :testrun-id="testrunId"
            @select="onTreeNode"
            @select-parent="onTreeNode"
            @group-by="onGroupByChange"
          />
        </div>
        <div
          class="nav-list"
          aria-label="Results of the selected group"
          data-testid="compare-nav-list"
        >
          <div class="nav-list-head">
            <span class="nav-list-title">{{ treeNode?.name ?? 'Results' }}</span>
            <span
              v-if="treeNode"
              class="tor-nums nav-list-count"
            >{{ treeNode.counters.total }}</span>
          </div>
          <div class="nav-list-body">
            <p
              v-if="!treeNode"
              class="nav-hint"
            >
              Pick a group in the tree: or a test leaf: to drive both panes.
            </p>
            <p
              v-else-if="listLoading"
              class="nav-hint"
              aria-busy="true"
            >
              loading…
            </p>
            <p
              v-else-if="listError"
              class="nav-hint"
              role="alert"
            >
              {{ listError }}
            </p>
            <template v-else>
              <ul
                v-if="nodeGroups.length"
                class="grp-rows"
              >
                <li
                  v-for="g in nodeGroups"
                  :key="g.path"
                >
                  <button
                    type="button"
                    class="grp-row tor-ring-inset"
                    @click="onTreeNode(g)"
                  >
                    <span class="grp-name">{{ g.name }}</span>
                    <span class="tor-nums grp-count">{{ g.counters.total }}</span>
                  </button>
                </li>
              </ul>
              <ul
                v-if="nodeResults.length"
                class="res-rows"
              >
                <li
                  v-for="n in nodeResults"
                  :key="n.result!.id"
                >
                  <button
                    type="button"
                    class="res-row tor-ring-inset"
                    :class="{ selected: selected?.id === n.result!.id, 'tor-row-on': selected?.id === n.result!.id }"
                    :data-testid="`cmp-result-${n.result!.id}`"
                    @click="selectResult(n.result!)"
                  >
                    <TorStatusChip :status="n.result!.status" />
                    <span class="res-name">{{ n.result!.name || n.result!.stableKey }}</span>
                    <span class="res-meta tor-nums">{{ humanDuration(n.result!.duration) }}</span>
                  </button>
                </li>
              </ul>
              <p
                v-if="!nodeResults.length && !nodeGroups.length"
                class="nav-hint"
              >
                No results at this node.
              </p>
            </template>
          </div>
          <!-- truncated-level indicator (TreeLevelCap): honest counts +
               load-more: never silent truncation -->
          <div
            v-if="listCap && listCap.loaded < listCap.total"
            class="nav-list-cap"
            data-testid="cmp-list-cap"
          >
            <span class="tor-nums">showing {{ listCap.loaded }} of {{ listCap.total }}</span>
            <button
              v-if="listCap.limit < NODE_MAX"
              class="cap-btn"
              type="button"
              data-testid="cmp-list-more"
              @click="loadMoreChildren"
            >
              load more
            </button>
            <span
              v-else
              class="cap-max"
            >server cap ({{ NODE_MAX }})</span>
          </div>
        </div>
      </nav>

      <!-- TESTORAMA: the composed detail INLINE (the embeddable surface) -->
      <section
        class="cmp-pane"
        aria-label="Testorama composed detail"
        data-testid="compare-pane-testorama"
      >
        <span class="pane-label">Testorama (composed)</span>
        <div class="pane-body">
          <ComposedResultDetail
            v-if="selected"
            :project="project"
            :testrun-id="testrunId"
            :result="selected"
            :neighbors="neighbors"
            @navigate="navigateTo"
          />
          <p
            v-else-if="selectLoading"
            class="pane-hint"
            aria-busy="true"
          >
            resolving result…
          </p>
          <p
            v-else-if="selectMissing"
            class="pane-hint"
            data-testid="cmp-select-missing"
          >
            The linked result does not exist in this testrun: it may have been
            pruned, or the link is stale.
          </p>
          <p
            v-else
            class="pane-hint"
          >
            Select a test in the nav column: it renders here and in Awesome.
          </p>
        </div>
      </section>

      <!-- AWESOME: the vendored app, booted on the same #rid -->
      <section
        class="cmp-pane"
        aria-label="Awesome vendored report"
        data-testid="compare-pane-awesome"
      >
        <span class="pane-label">Awesome (vendored)</span>
        <div class="pane-frame">
          <ReportViewer
            :key="awesomeKey"
            :src="awesomeHref"
            title="Awesome report (vendored)"
          />
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
/* fullscreen harness: fixed-height column, every pane scrolls inside
 * itself (per-pane scroll law) — the document never scrolls */
.cmp {
  display: flex;
  flex-direction: column;
  height: 100dvh;
  min-height: 0;
  background: var(--color-bg-canvas);
}
.cmp-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-1) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  flex: none;
}
.cmp-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
  /* audit S-C2 (fix-audit-cluster-1): flex min-width:auto held the
   * nowrap pair at full text width — the head measured 396 on a 390
   * viewport (the theme toggle 6px past the edge, the document
   * scrolling sideways). Both texts shrink now; each keeps its
   * ellipsis. */
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.cmp-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
.cmp-spacer {
  flex: 1;
}
.cmp-nav-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.cmp-nav-toggle:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cmp-nav-toggle :deep(.preact-island),
.cmp-nav-toggle :deep(svg) {
  display: inline-flex;
}
/* two-pane mode: the nav column drops out, the panes split evenly */
.cmp-body.hide-nav {
  grid-template-columns: minmax(420px, 1fr) minmax(420px, 1fr);
}
.cmp-boot-error {
  padding: var(--tor-space-4);
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
}

/* three columns: [ NAV | TESTORAMA | AWESOME ] — the panes keep a usable
 * floor (a comparison needs readable columns); a narrower viewport
 * scrolls THIS box horizontally, never the document */
.cmp-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(280px, 330px) minmax(420px, 1fr) minmax(420px, 1fr);
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
}

/* --- NAV column ---------------------------------------------------------------- */
.cmp-nav {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  border-right: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
/* the run selector rides QUIETLY above the group-by control (opus #8:
 * two equally-heavy selects stacked read as double chrome — the run is
 * context, the grouper is the control) */
.nav-runs {
  flex: none;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
}
.nav-runs-label {
  flex: none;
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.nav-runs-icon {
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
}
.nav-runs-icon :deep(.preact-island),
.nav-runs-icon :deep(svg) {
  display: inline-flex;
}
.nav-runs :deep(.n-base-selection) {
  --n-height: 26px !important;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  background: var(--color-bg-raised);
}
.nav-runs :deep(.n-base-selection .n-base-selection-label) {
  padding: 0 8px;
}
.nav-tree {
  flex: 1.1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  border-bottom: 1px solid var(--color-border-subtle);
  overflow: hidden;
}
.nav-list {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.nav-list-head {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-1) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
.nav-list-title {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.nav-list-count {
  flex: none;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.nav-list-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.nav-hint {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

/* group rows (mid-level nodes) */
.grp-rows {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0;
}
.grp-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  border: 0;
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  text-align: left;
  padding: 5px var(--tor-space-3);
  cursor: pointer;
}
.grp-row:hover {
  background: var(--tor-chip-bg);
}
.grp-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}
.grp-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

/* result rows */
.res-rows {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0;
}
.res-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  padding: 4px var(--tor-space-3);
  cursor: pointer;
}
.res-row:hover {
  background: var(--tor-chip-bg);
}
.res-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--tor-font-mono);
}
.res-meta {
  flex: none;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

/* truncated-level indicator in the list */
.nav-list-cap {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.cap-btn {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 8px;
  cursor: pointer;
}
.cap-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cap-max {
  font-size: var(--tor-text-2xs);
}

/* --- the two panes ---------------------------------------------------------------- */
.cmp-pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  border-right: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.cmp-pane:last-child {
  border-right: 0;
}
.pane-label {
  flex: none;
  padding: 4px var(--tor-space-3);
  font-size: var(--tor-text-xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
/* the composed detail scrolls in ITS OWN body (the embeddable surface:
 * never an iframe, never the document) */
.pane-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.pane-frame {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.pane-hint {
  margin: 0;
  padding: var(--tor-space-3);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
