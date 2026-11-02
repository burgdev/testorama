<script setup lang="ts">
/**
 * ReportStyleView (openspec add-ui-refactor D0.4): OUR composed full
 * report — the default style at /testruns/{id}/report/ (served directly,
 * no redirect) and deep-route mounted at /testruns/{id}/report/testorama/.
 * One implementation, three mounts: this view also renders inside the
 * report dialog (full layout) and the detail-only single layout.
 *
 * Layout (Awesome-like): tree sidebar on the LANDED results-tree API
 * (group_by picker suite/behaviors/package/custom label, lazy nodes,
 * per-node verdict mix) + the results list of the selected node + the
 * composed detail (ComposedResultDetail — the same component the pane
 * renders) as the selection pane.
 *
 * HASH SEMANTICS (parity with Awesome's own):
 *   no hash           → full report, nothing selected
 *   #rid              → full report WITH that test selected (fetch-by-id
 *                       when the rid is beyond the loaded list — the
 *                       pane's existing pattern)
 *   ?layout=single#rid → detail-only (the detail component standalone,
 *                       full width)
 * The hash is OURS (outside vue-router's model): selection updates it via
 * replaceState (no history spam), hashchange (back/forward, external
 * links, the compare page's #rid sharing) updates selection. Inside the
 * compare page's iframe, selection ALSO posts a message to the parent —
 * a frame's replaceState/hashchange never crosses the frame boundary.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope, ReportStatus, ResultItem, TreeLevelCap, TreeNode, TreeResult } from '@/api/types'
import { humanDuration } from '@/lib/format'
import { awesomeStyleUrl } from '@/lib/reportStyles'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import ResultsTreeSidebar from '@/components/report/ResultsTreeSidebar.vue'
import StatusChip from '@/components/StatusChip.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()

const props = withDefaults(
  defineProps<{
    /** DIALOG MOUNT ONLY: overrides the URL semantics — the layout comes
     *  from the prop (not ?layout=) and selection starts from resultId
     *  (not the hash); no location writes while embedded. */
    layout?: 'full' | 'single'
    resultId?: string
    /** the testrun whose report renders — the dialog passes it explicitly
     *  (it may sit on any route); declared so it never leaks as a DOM
     *  attribute (review F4). The style routes carry :testrunId as the
     *  fallback. */
    testrunId?: string
  }>(),
  { layout: undefined, resultId: undefined, testrunId: undefined },
)

/** embedded = mounted by the dialog (props drive it), not the route */
const embedded = computed(() => props.layout !== undefined || props.resultId !== undefined)

const testrunId = computed(() => props.testrunId || String(route.params.testrunId ?? ''))
/** detail-only layout: ?layout=single on the route, the prop when embedded */
const singleLayout = computed(() =>
  embedded.value ? props.layout === 'single' : route.query.layout === 'single',
)

// --- boot: resolve the project (the deep-route mount has no :project) --------

const project = ref('')
const bootError = ref('')
const report = ref<ReportStatus | null>(null)

/** one data-file fetch under the style mount resolves the project for the
 *  project-scoped reads (the summary widget's testorama block — same
 *  convention as the per-result doc; external deep links carry no app
 *  context). */
async function boot() {
  try {
    const summary = await api<{ testorama?: { project?: string } }>(
      `/testruns/${encodeURIComponent(testrunId.value)}/report/testorama/summary.json`,
    )
    const p = summary.testorama?.project
    if (!p) throw new Error('the report data carries no project block')
    project.value = p
  } catch (err) {
    bootError.value = (err as Error).message
    return
  }
  try {
    const env = await api<{ data: ReportStatus }>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/report`,
    )
    report.value = env.data
  } catch {
    /* the report status is chrome-only here (mode: link card below) */
  }
}

watch(testrunId, () => void boot(), { immediate: true })

// --- selection + hash semantics ----------------------------------------------

const selected = ref<ResultItem | null>(null)
const selectedExtra = ref<ResultItem | null>(null) // fetch-by-id beyond the list
const selectLoading = ref(false)
const selectMissing = ref(false)
let sseq = 0

function hashRid(): string {
  const h = window.location.hash
  return h.startsWith('#') ? decodeURIComponent(h.slice(1)).trim() : ''
}

/** resolve a #rid: local hit, else the one-row fetch (id== filter), else
 *  the honest missing state. */
async function resolveRid(rid: string) {
  // local hit: the loaded list's leaves (no fetch)
  const local = nodeResults.value.find((n) => n.result?.id === rid)?.result ?? null
  if (local) {
    selected.value = local
    selectedExtra.value = null
    selectMissing.value = false
    return
  }
  if (selectedExtra.value?.id === rid) {
    selected.value = selectedExtra.value
    return
  }
  const mySeq = ++sseq
  selectLoading.value = true
  selectMissing.value = false
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results`,
      { params: { filter: `id==${rid}`, limit: 1 } },
    )
    if (mySeq !== sseq) return
    selectedExtra.value = env.data[0] ?? null
    selected.value = env.data[0] ?? null
    selectMissing.value = env.data.length === 0
  } catch {
    if (mySeq !== sseq) return
    selectMissing.value = true
  } finally {
    if (mySeq === sseq) selectLoading.value = false
  }
}

function onHashChange() {
  const rid = hashRid()
  if (!rid) {
    selected.value = null
    selectedExtra.value = null
    selectMissing.value = false
    return
  }
  if (!project.value) return // boot pending — the project watch re-runs this
  void resolveRid(rid)
}

function selectResult(r: ResultItem) {
  selected.value = r
  selectedExtra.value = null
  selectMissing.value = false
  // replaceState: deep-linkable without history spam (back keeps working).
  // Embedded mounts (the dialog) never touch the app's location.
  if (!embedded.value) {
    window.history.replaceState(null, '', `#${encodeURIComponent(r.id)}`)
    // Inside the compare page's frame: a frame's replaceState/hashchange
    // NEVER fires the parent's hashchange — post the selection so the
    // other frame can follow (dev-only tool; the vendored awesome app
    // cannot post back, and that direction stays unsynced by design).
    if (window.parent !== window) {
      window.parent.postMessage(
        { type: 'testorama-report-selection', rid: r.id },
        window.location.origin,
      )
    }
  }
}

onMounted(() => {
  if (!embedded.value) {
    window.addEventListener('hashchange', onHashChange)
    // direct load carrying a hash: resolution needs the PROJECT (boot
    // resolves it asynchronously — the one-row fetch URL is
    // project-scoped), so the initial resolve waits for boot to land.
    if (project.value) onHashChange()
  } else if (props.resultId) {
    void resolveRid(props.resultId)
  }
})
onBeforeUnmount(() => window.removeEventListener('hashchange', onHashChange))
// boot landing re-runs the pending initial resolution (route mounts:
// project arrives AFTER mount; a hash sitting in the URL must select).
watch(project, (p) => {
  if (p && !embedded.value && hashRid() && !selected.value) onHashChange()
})
watch(
  () => props.resultId,
  (rid) => {
    if (embedded.value && rid) void resolveRid(rid)
  },
)

// --- the results list of the selected tree node -------------------------------

const treeNode = ref<TreeNode | null>(null)
const nodeChildren = ref<TreeNode[]>([])
/** the selected node's cap state (TreeLevelCap): a truncated level shows
 *  the honest "showing N of M" + load-more in the list column too — the
 *  tree sidebar is not the only surface (review F3). */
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
function onGroupByChange(gb: string) {
  currentGroupBy.value = gb
}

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

async function onTreeNode(node: TreeNode | null) {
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
  } catch (err) {
    if (mySeq !== lseq) return
    listError.value = (err as Error).message
  } finally {
    if (mySeq === lseq) listLoading.value = false
  }
}

/** load-more for the list column: refetch the node's children at a
 *  higher limit (no offset paging on tree levels; at the server cap of
 *  1000 the indicator stays and the affordance disappears). */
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

// --- chrome --------------------------------------------------------------------

const awesomeHref = computed(() => awesomeStyleUrl(testrunId.value))
const linkMode = computed(() => report.value?.mode === 'link')
</script>

<template>
  <div
    class="style-view"
    data-testid="report-style-view"
  >
    <!-- boot failure: the honest error (no project context → no reads) -->
    <div
      v-if="bootError"
      class="boot-error"
      role="alert"
    >
      <TorIcon
        name="alert"
        :size="16"
      />
      <span>Cannot load this report: {{ bootError }}</span>
    </div>

    <!-- link-mode testruns never embed anything (spec 06) -->
    <div
      v-else-if="linkMode"
      class="linkcard"
    >
      <TorIcon
        name="external"
        :size="18"
      />
      <div class="linkcard-body">
        <p class="linkcard-title">
          This testrun uses an external report
        </p>
        <p class="linkcard-note">
          Testorama does not proxy or embed third-party reports (link mode,
          spec 06) — open the testrun's own report for steps and attachments.
        </p>
        <a
          v-if="report?.url"
          class="linkcard-open"
          :href="report.url"
          target="_blank"
          rel="noopener noreferrer"
        >Open external report</a>
      </div>
    </div>

    <!-- detail-only layout: the detail standalone, full width -->
    <div
      v-else-if="singleLayout"
      class="single"
    >
      <div
        v-if="selected"
        class="single-body"
      >
        <ComposedResultDetail
          :project="project"
          :testrun-id="testrunId"
          :result="selected"
        />
      </div>
      <p
        v-else
        class="single-hint"
      >
        ?layout=single needs a test selected — open <code>…#resultId</code>.
      </p>
    </div>

    <!-- full report: header + tree | list | detail -->
    <template v-else>
      <header class="style-head">
        <span class="style-brand">Testorama report</span>
        <span class="style-meta tor-nums">
          <template v-if="treeNode">{{ treeNode.name }} · {{ treeNode.counters.total }}</template>
        </span>
        <a
          class="style-awesome"
          :href="awesomeHref"
          target="_blank"
          rel="noopener"
          title="The vendored Allure Awesome report (always available)"
        >Awesome view ↗</a>
      </header>
      <div class="style-body">
        <aside class="col tree-col">
          <ResultsTreeSidebar
            :project="project"
            :testrun-id="testrunId"
            @select="onTreeNode"
            @group-by="onGroupByChange"
          />
        </aside>

        <section
          class="col list-col"
          aria-label="Results"
        >
          <p
            v-if="!treeNode"
            class="col-hint"
          >
            Pick a group in the tree to list its results.
          </p>
          <p
            v-else-if="listLoading"
            class="col-hint"
            aria-busy="true"
          >
            loading…
          </p>
          <p
            v-else-if="listError"
            class="col-hint"
            role="alert"
          >
            {{ listError }}
          </p>
          <template v-else>
            <ul
              v-if="nodeGroups.length"
              class="group-rows"
            >
              <li
                v-for="g in nodeGroups"
                :key="g.path"
              >
                <button
                  type="button"
                  class="group-row"
                  @click="onTreeNode(g)"
                >
                  <span class="group-name">{{ g.name }}</span>
                  <span class="tor-nums group-count">{{ g.counters.total }}</span>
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
                  class="res-row"
                  :class="{ selected: selected?.id === n.result!.id }"
                  :data-testid="`style-result-${n.result!.id}`"
                  @click="selectResult(n.result!)"
                >
                  <StatusChip :status="n.result!.status" />
                  <span class="res-name">{{ n.result!.name || n.result!.stableKey }}</span>
                  <span class="res-meta tor-nums">{{ humanDuration(n.result!.duration) }}</span>
                </button>
              </li>
            </ul>
            <p
              v-if="!nodeResults.length && !nodeGroups.length"
              class="col-hint"
            >
              No results at this node.
            </p>
            <!-- the selected node's cap state: a >200-children node never
                 truncates silently — honest counts + load-more (review F3) -->
            <div
              v-if="listCap && listCap.loaded < listCap.total"
              class="col-cap"
              data-testid="style-list-cap"
            >
              <span class="tor-nums">showing {{ listCap.loaded }} of {{ listCap.total }}</span>
              <button
                v-if="listCap.limit < NODE_MAX"
                class="col-cap-btn"
                type="button"
                data-testid="style-list-more"
                @click="loadMoreChildren"
              >
                load more
              </button>
              <span
                v-else
                class="col-cap-max"
              >server cap ({{ NODE_MAX }})</span>
            </div>
          </template>
        </section>

        <section
          class="col detail-col"
          aria-label="Selected result"
        >
          <div
            v-if="selected"
            class="detail-body"
          >
            <ComposedResultDetail
              :project="project"
              :testrun-id="testrunId"
              :result="selected"
            />
          </div>
          <p
            v-else-if="selectLoading"
            class="col-hint"
            aria-busy="true"
          >
            resolving result…
          </p>
          <p
            v-else-if="selectMissing"
            class="col-hint"
            data-testid="style-select-missing"
          >
            The linked result does not exist in this testrun — it may have been
            pruned, or the link is stale.
          </p>
          <p
            v-else
            class="col-hint"
          >
            Select a result to see its detail.
          </p>
        </section>
      </div>
    </template>
  </div>
</template>

<style scoped>
/* the style view is a fixed-height column (per-pane scroll law): the
 * header is flex:none, the body fills; every column scrolls inside
 * itself, never the document. */
.style-view {
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  min-width: 0;
  background: var(--color-bg-primary);
}
.boot-error {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin: var(--tor-space-4);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-status-failed);
  border-radius: var(--tor-radius-card);
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-sm);
}

.style-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-height: 42px;
  padding: var(--tor-space-1) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  flex: none;
}
.style-brand {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.style-meta {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.style-awesome {
  flex: none;
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
  text-decoration: none;
}
.style-awesome:hover {
  color: var(--color-link-text-hover);
}

.style-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(220px, 280px) minmax(260px, 360px) minmax(0, 1fr);
  min-width: 0;
}
.col {
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.tree-col {
  border-right: 1px solid var(--color-border-subtle);
}
.list-col {
  border-right: 1px solid var(--color-border-subtle);
  overflow-y: auto;
  overscroll-behavior: contain;
}
.detail-col {
  overflow: hidden;
}
.detail-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.col-hint {
  margin: 0;
  padding: var(--tor-space-3);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* truncated-level indicator (TreeLevelCap) in the list column */
.col-cap {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin-top: auto;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.col-cap-btn {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 8px;
  cursor: pointer;
}
.col-cap-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.col-cap-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.col-cap-max {
  font-size: 11px;
}

/* group rows (mid-level nodes) */
.group-rows {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0;
}
.group-row {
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
.group-row:hover {
  background: var(--tor-chip-bg);
}
.group-row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.group-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}
.group-count {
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
.res-row.selected {
  background: var(--tor-row-selected);
}
.res-row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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

/* link-mode card */
.linkcard {
  display: flex;
  gap: var(--tor-space-3);
  margin: var(--tor-space-4);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
}
.linkcard-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.linkcard-title {
  margin: 0;
  font-weight: 500;
  color: var(--color-text-primary);
}
.linkcard-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  max-width: 44ch;
}
.linkcard-open {
  margin-top: var(--tor-space-1);
  align-self: flex-start;
  color: var(--color-link-text);
}

/* single layout */
.single {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.single-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.single-hint {
  margin: var(--tor-space-4);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

@media (max-width: 900px) {
  .style-body {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
  }
  .tree-col,
  .list-col {
    display: none; /* narrow: the detail is the surface; the tree is a desktop affordance */
  }
}
</style>
