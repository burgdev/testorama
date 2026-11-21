<script setup lang="ts">
/**
 * Cases (openspec fix-case-view task 3): the run-like master-detail —
 * LEFT the case names (flat, or by full-name HIERARCHY with the same
 * grouping vocabulary the runs speak), the case filters (failing /
 * flaky / muted quick pills over the RSQL grammar), server paging for
 * the millions bar; RIGHT the detail panel (Test Runs · Metrics ·
 * Comments · Activity · Links · Requirements) with ?case= as the
 * shareable selection. Narrow screens stack: the list navigates to the
 * standalone case-detail route instead of the split.
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { CaseItem, ListEnvelope } from '@/api/types'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { errorText } from '@/lib/errorText'
import { flakyShare, healthRank } from '@/lib/caseHealth'
import { useViewport } from '@/lib/viewport'
import { useScrollFades } from '@/composables/useScrollFades'
import StatusChip from '@/components/StatusChip.vue'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'
import SplitDivider from '@/components/report/SplitDivider.vue'
import CaseDetailView from '@/views/CaseDetailView.vue'
import ToolbarMore, { type ToolbarMoreItem } from '@/components/ToolbarMore.vue'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()

const { compact, wide } = useViewport()

// ── URL state ────────────────────────────────────────────────────────────

const project = computed(() => (route.params.project as string) ?? '')
const filter = computed(() => (route.query.filter as string) ?? '')
const order = computed(() => (route.query.order as string) ?? 'last_seen:desc')
const selectedCase = computed(() => (route.query.case as string) ?? '')
const showHidden = computed(() => (route.query.show as string) === 'hidden')
const tree = computed(() => (route.query.view as string) === 'tree')

function patchQuery(patch: Record<string, string | undefined>) {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) {
    if (v !== undefined && v !== '') q[k] = String(v)
  }
  router.replace({ query: q })
}

function setShowHidden(v: boolean) {
  patchQuery({ show: v ? 'hidden' : undefined })
}
function setTree(v: boolean) {
  patchQuery({ view: v ? 'tree' : undefined })
}

/** select a case in the split (wide) or navigate (narrow: the standalone
 *  case route owns the whole viewport — the mobile pattern) */
function openCase(id: string) {
  if (wide.value) patchQuery({ case: id })
  else router.push({ name: 'case-detail', params: { ...projectParams(project.value), caseId: id } })
}

// ── the list data: server-paged (the millions bar) ──────────────────────

const cases = ref<CaseItem[]>([])
const total = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref<ReturnType<typeof errorText> | null>(null)
const staleDays = ref(30)
let seq = 0
let loadedProject = ''

async function fetchCases(append = false) {
  const mySeq = ++seq
  if (append) loadingMore.value = true
  else loading.value = true
  if (!append) error.value = null
  try {
    const params: Record<string, string | number | undefined> = { limit: PAGE, order: order.value }
    if (effectiveFilter.value) params.filter = effectiveFilter.value
    if (showHidden.value) params.show = 'hidden'
    if (append && cases.value.length) params.offset = offsetCount.value
    const env = await api<ListEnvelope<CaseItem>>(
      `/api/v1/projects/${project.value}/testcases`,
      { params },
    )
    if (mySeq !== seq) return
    loadedProject = project.value
    if (append) cases.value = [...cases.value, ...(env.data ?? [])]
    else cases.value = env.data ?? []
    total.value = env.page?.total ?? cases.value.length
    staleDays.value = (env.page as { stale_after_days?: number } | undefined)?.stale_after_days ?? 30
  } catch (err) {
    if (mySeq !== seq) return
    if (loadedProject !== project.value) {
      cases.value = []
      total.value = 0
    }
    error.value = errorText(err)
  } finally {
    if (mySeq === seq) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

const PAGE = 50

/** the offset is the RAW row count the server already paged (the health
 *  reorder is client-side over loaded rows only — the pager never skips) */
const offsetCount = computed(() => rawRows.value.length)
/** the raw loaded rows before the client health reorder */
const rawRows = computed(() => (route.query.order ? cases.value : cases.value))

const healthSorted = computed(() => {
  if (route.query.order) return cases.value
  return [...cases.value].sort(
    (a, b) => healthRank(a) - healthRank(b) || (b.lastSeen ?? 0) - (a.lastSeen ?? 0),
  )
})

const hasMore = computed(() => rawRows.value.length < total.value)

interface QuickFilter {
  key: string
  label: string
  icon: string
  pred: string
  title: string
}

const QUICK_FILTERS: QuickFilter[] = [
  {
    key: 'failing',
    label: 'failing',
    icon: 'x',
    pred: 'current_status=in=(failed,broken)',
    title: 'cases whose latest run failed or broke (the last-fails ask)',
  },
  { key: 'flaky', label: 'flaky', icon: 'split', pred: 'flaky==true', title: 'cases that ever disagreed in the trailing window' },
  { key: 'muted', label: 'muted', icon: 'bell-off', pred: 'muted==true', title: 'cases with an active mute' },
]

// THE PILL LAW (the review's fix #6): the pills are SEPARATE STRUCTURED
// terms — ?failing=1&flaky=1&muted=1 — ANDed onto the base filter at
// fetch time. Never string surgery on ?filter=: substring deletes
// produced invalid RSQL under toggling, and a typed predicate could
// collide with a pill's own text. The base filter stays the builder's.
function pillOn(key: string): boolean {
  return route.query[key] === '1'
}
function togglePill(key: string) {
  patchQuery({ [key]: pillOn(key) ? undefined : '1' })
}
/** the fetch filter: (base);pill terms ANDed — parens keep the base's
 *  top-level OR chains intact under the composition. */
const effectiveFilter = computed(() => {
  const terms = QUICK_FILTERS.filter((f) => pillOn(f.key)).map((f) => f.pred)
  if (!terms.length) return filter.value
  if (!filter.value) return terms.join(';')
  return `(${filter.value});${terms.join(';')}`
})

watch(
  () => [project.value, filter.value, order.value, showHidden.value, effectiveFilter.value],
  () => void fetchCases(),
  { immediate: true },
)
onBeforeUnmount(() => seq++)

// ── the case filters: quick pills over the RSQL grammar ─────────────────

/** quick favorite chips + the pills patch in ONE coalesced navigation
 *  (the established pattern) */
const savedId = computed(() => (route.query.saved as string) ?? '')
const quickPatch: { filter?: string; saved?: string } = {}
let quickTimer: ReturnType<typeof setTimeout> | null = null
function onQuickPatch(patch: { filter?: string; saved?: string }) {
  if ('filter' in patch) quickPatch.filter = patch.filter
  if ('saved' in patch) quickPatch.saved = patch.saved
  if (quickTimer) return
  quickTimer = setTimeout(() => {
    quickTimer = null
    const hasFilter = 'filter' in quickPatch
    const hasSaved = 'saved' in quickPatch
    const { filter: f, saved: s } = quickPatch
    delete quickPatch.filter
    delete quickPatch.saved
    const next: Record<string, string | undefined> = {}
    if (hasFilter) next.filter = f || undefined
    if (hasSaved) next.saved = s || undefined
    patchQuery(next)
  })
}

const mutedCount = computed(() => cases.value.filter((c) => c.muted).length)
const staleCount = computed(() => cases.value.filter((c) => c.stale).length)

function clearFilter() {
  patchQuery({ filter: undefined, saved: undefined })
}

// ── the hierarchy view (full-name path tree over the loaded window) ─────

interface HierarchyNode {
  name: string
  path: string
  children: Map<string, HierarchyNode>
  /** every case whose fullName ends at this node (a LIST: parameterized
   *  cases share fullName — one slot would drop them) */
  leaves: CaseItem[]
}

const foldedGroups = ref<Set<string>>(new Set())
function toggleFold(path: string) {
  const next = new Set(foldedGroups.value)
  if (next.has(path)) next.delete(path)
  else next.add(path)
  foldedGroups.value = next
}

const hierarchy = computed<HierarchyNode[]>(() => {
  const root: HierarchyNode = { name: '', path: '', children: new Map(), leaves: [] }
  for (const c of healthSorted.value) {
    const full = c.fullName || c.name || c.stableKey
    const segs = full.includes('.')
      ? full.split('.')
      : [full]
    let node = root
    for (let i = 0; i < segs.length; i++) {
      const seg = segs[i]
      const path = segs.slice(0, i + 1).join('.')
      let child = node.children.get(seg)
      if (!child) {
        child = { name: seg, path, children: new Map(), leaves: [] }
        node.children.set(seg, child)
      }
      if (i === segs.length - 1) child.leaves.push(c)
      node = child
    }
  }
  return [...root.children.values()]
})

/** flattened render rows for the tree view */
interface TreeRow {
  kind: 'group' | 'case'
  depth: number
  name: string
  path: string
  leaf?: CaseItem
}

const treeRows = computed<TreeRow[]>(() => {
  const out: TreeRow[] = []
  /** every leaf of a node renders its own case row (a shared fullName
   *  never collapses to one); lone leaves take the chain's label */
  const leafRows = (node: HierarchyNode, depth: number, label?: string) => {
    for (const leaf of node.leaves) {
      out.push({
        kind: 'case',
        depth,
        name: node.leaves.length === 1 ? (label ?? node.name) : `${label ?? node.name} [${leaf.stableKey.slice(-4)}]`,
        path: node.path,
        leaf,
      })
    }
  }
  const walk = (nodes: HierarchyNode[], depth: number) => {
    for (const n of nodes) {
      const kids = [...n.children.values()]
      if (n.leaves.length === 0 && kids.length === 0) continue

      // single-child chains collapse: com → other → Edge renders ONE row
      // labeled com.other (a group) or com.other.Edge (a lone case)
      if (n.leaves.length === 0 && kids.length === 1) {
        let end = kids[0]!
        const parts = [n.name, end.name]
        while (end.leaves.length === 0 && end.children.size === 1) {
          end = [...end.children.values()][0]!
          parts.push(end.name)
        }
        const label = parts.join('.')
        if (end.leaves.length > 0 && end.children.size === 0) {
          leafRows(end, depth, label)
          continue
        }
        out.push({ kind: 'group', depth, name: label, path: end.path })
        leafRows(end, depth + 1)
        if (!foldedGroups.value.has(end.path)) walk([...end.children.values()], depth + 1)
        continue
      }

      if (n.leaves.length > 0 && kids.length === 0) {
        leafRows(n, depth)
        continue
      }
      // a node with its own leaves AND children: the case rows, then the group
      leafRows(n, depth)
      out.push({ kind: 'group', depth, name: n.name, path: n.path })
      if (!foldedGroups.value.has(n.path)) walk(kids, depth + 1)
    }
  }
  walk(hierarchy.value, 0)
  return out
})

// ── the split: width model like the report's (px, bounds 240..560) ──────

const listWidth = ref(360)
const listScrollEl = ref<HTMLElement | null>(null)
const listFade = useScrollFades(listScrollEl)

function onSplitResize(clientX: number) {
  const rect = (splitEl.value?.getBoundingClientRect())
  if (!rect) return
  const w = clientX - rect.left
  listWidth.value = Math.max(240, Math.min(560, Math.round(w)))
}
function onSplitKey(delta: 1 | -1) {
  listWidth.value = Math.max(240, Math.min(560, listWidth.value + delta * 24))
}
const splitEl = ref<HTMLElement | null>(null)

const toolbarMore = computed<ToolbarMoreItem[]>(() => [
  {
    key: 'view',
    label: tree.value ? 'Flat list' : 'By hierarchy',
    icon: tree.value ? 'rows' : 'tree',
    title: 'Group the names by their full-name path (the suite tree), or keep the flat list',
    testid: 'more-tree-toggle',
    action: () => setTree(!tree.value),
  },
  {
    key: 'show-hidden',
    label: showHidden.value ? 'Showing hidden' : 'Show hidden',
    icon: 'eye',
    on: showHidden.value,
    title: 'Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)',
    testid: 'more-show-hidden',
    action: () => setShowHidden(!showHidden.value),
  },
])

function share(c: CaseItem): number {
  return flakyShare(c)
}

function caseLabel(c: CaseItem): string {
  return c.name || c.fullName || c.stableKey
}
</script>

<template>
  <section
    ref="splitEl"
    class="cases"
    :data-split="wide && selectedCase ? 'on' : undefined"
  >
    <!-- ── the LEFT pane: names, filters, the millions bar ─────────────── -->
    <div
      class="pane list"
      :style="wide && selectedCase ? { width: `${listWidth}px`, flex: 'none' } : undefined"
    >
      <header class="head">
        <div>
          <h1 class="title">
            Test cases
          </h1>
          <p
            v-if="total"
            class="subtitle tor-nums"
            data-testid="cases-subtitle"
          >
            {{ total.toLocaleString() }} case{{ total === 1 ? '' : 's' }}<template v-if="mutedCount">
              · {{ mutedCount.toLocaleString() }} muted
            </template><template v-if="staleCount">
              · {{ staleCount.toLocaleString() }} not seen in {{ staleDays }}d
            </template>
          </p>
        </div>
        <ToolbarMore
          v-if="compact"
          label="Test cases toolbar, more actions"
          testid="cases-toolbar-more"
          :items="toolbarMore"
        />
        <div
          v-else
          class="head-actions"
        >
          <div
            class="viewtoggle"
            role="group"
            aria-label="Case list view"
            data-testid="cases-view-toggle"
          >
            <button
              type="button"
              class="vt-btn"
              :class="{ on: !tree }"
              :aria-pressed="!tree"
              title="Flat list"
              data-testid="cases-view-flat"
              @click="setTree(false)"
            >
              <TorIcon
                name="rows"
                :size="14"
              />
              <span class="tor-sr">Flat list</span>
            </button>
            <button
              type="button"
              class="vt-btn"
              :class="{ on: tree }"
              :aria-pressed="tree"
              title="By hierarchy (the full-name path tree)"
              data-testid="cases-view-tree"
              @click="setTree(true)"
            >
              <TorIcon
                name="sitemap"
                :size="14"
              />
              <span class="tor-sr">By hierarchy</span>
            </button>
          </div>
          <button
            class="quiet-toggle"
            :class="{ on: showHidden }"
            type="button"
            :aria-pressed="showHidden"
            title="Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)"
            data-testid="cases-show-hidden"
            @click="setShowHidden(!showHidden)"
          >
            <TorIcon
              name="eye"
              :size="13"
            />
            {{ showHidden ? 'showing hidden' : 'show hidden' }}
          </button>
        </div>
      </header>

      <TorFilterQuickChips
        context="cases"
        :filter="filter"
        :saved="savedId"
        @update:filter="(v) => onQuickPatch({ filter: v })"
        @update:saved="(v) => onQuickPatch({ saved: v })"
      />

      <!-- the case filters: quick pills over the RSQL grammar (the
           last-fails / flaky / muted ask) -->
      <div
        class="pills"
        role="group"
        aria-label="Case filters"
        data-testid="case-filter-pills"
      >
        <button
          v-for="f in QUICK_FILTERS"
          :key="f.key"
          class="pill"
          type="button"
          :class="{ on: pillOn(f.key) }"
          :aria-pressed="pillOn(f.key)"
          :title="f.title"
          :data-testid="`pill-${f.key}`"
          @click="togglePill(f.key)"
        >
          <TorIcon
            :name="f.icon"
            :size="12"
          />
          {{ f.label }}
        </button>
      </div>

      <RefreshStaleNote
        v-if="error && cases.length"
        subject="the case list"
        :reason="error.message"
        @retry="fetchCases()"
      />
      <LoadingSkeleton v-if="loading && !cases.length" />
      <ErrorState
        v-else-if="error && !cases.length"
        :message="error.message"
        :guidance="error.guidance"
        @retry="fetchCases()"
      />
      <EmptyState
        v-else-if="!healthSorted.length"
        :title="filter ? 'No cases match this filter' : 'No cases yet'"
        :hint="filter ? 'Loosen the filter or clear it to see everything.' : 'Upload results and the stable cases appear here.'"
      >
        <button
          v-if="filter"
          class="tor-verb"
          type="button"
          @click="clearFilter"
        >
          Clear the filter
        </button>
      </EmptyState>

      <div
        v-else
        class="listwrap"
      >
        <div
          ref="listScrollEl"
          class="lscroll"
          :data-scroll="listFade"
          data-testid="cases-list"
        >
          <!-- the flat list -->
          <ul
            v-if="!tree"
            class="rows"
          >
            <li
              v-for="c in healthSorted"
              :key="c.id"
            >
              <button
                class="row"
                type="button"
                :class="{ 'tor-row-on': c.id === selectedCase }"
                :style="{ '--tor-row-accent': `var(--color-status-${c.currentStatus || 'unknown'}-text)` }"
                :data-case-row="c.id"
                :title="`${caseLabel(c)} · ${c.fullName || c.stableKey}`"
                @click="openCase(c.id)"
              >
                <StatusChip :status="c.currentStatus || 'unknown'" />
                <span class="row-main">
                  <span class="row-name">{{ caseLabel(c) }}</span>
                  <span class="row-meta tor-nums">
                    {{ c.runs }} run{{ c.runs === 1 ? '' : 's' }} · {{ Math.round(share(c) * 100) }}% flaky · {{ relTime(c.lastSeen) }}
                  </span>
                </span>
                <span
                  v-if="c.muted"
                  class="row-badge"
                  title="An active mute suppresses this case's failures"
                >muted</span>
                <span
                  v-if="c.stale"
                  class="row-badge stale"
                  :title="`Not seen in a run within the project's stale window (${staleDays} days)`"
                >{{ staleDays }}d</span>
              </button>
            </li>
          </ul>

          <!-- the hierarchy tree -->
          <ul
            v-else
            class="rows tree"
            data-testid="cases-tree"
          >
            <li
              v-for="(r, i) in treeRows"
              :key="`${r.path}-${i}`"
            >
              <button
                v-if="r.kind === 'group'"
                class="row group"
                type="button"
                :style="{ paddingLeft: `${8 + r.depth * 14}px` }"
                :aria-expanded="!foldedGroups.has(r.path)"
                @click="toggleFold(r.path)"
              >
                <TorIcon
                  name="chevron-down"
                  :size="13"
                  :class="{ folded: foldedGroups.has(r.path) }"
                />
                <span class="row-name">{{ r.name }}</span>
              </button>
              <button
                v-else
                class="row"
                type="button"
                :class="{ 'tor-row-on': r.leaf!.id === selectedCase }"
                :style="{ '--tor-row-accent': `var(--color-status-${r.leaf!.currentStatus || 'unknown'}-text)`, paddingLeft: `${20 + r.depth * 14}px` }"
                :data-case-row="r.leaf!.id"
                :title="r.leaf!.fullName || r.leaf!.stableKey"
                @click="openCase(r.leaf!.id)"
              >
                <StatusChip :status="r.leaf!.currentStatus || 'unknown'" />
                <span class="row-main">
                  <span class="row-name">{{ r.name }}</span>
                  <span class="row-meta tor-nums">
                    {{ r.leaf!.runs }} run{{ r.leaf!.runs === 1 ? '' : 's' }} · {{ relTime(r.leaf!.lastSeen) }}
                  </span>
                </span>
              </button>
            </li>
          </ul>

          <!-- the millions bar: server paging, load more -->
          <div
            v-if="hasMore"
            class="more"
          >
            <button
              class="more-btn"
              type="button"
              :disabled="loadingMore"
              data-testid="cases-load-more"
              @click="fetchCases(true)"
            >
              {{ loadingMore ? 'Loading…' : `Load more (${rawRows.length.toLocaleString()} of ${total.toLocaleString()})` }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- ── the split + the RIGHT pane: the detail panel ────────────────── -->
    <template v-if="wide && selectedCase">
      <SplitDivider
        label="Case list width"
        :min="240"
        :max="560"
        :now="listWidth"
        testid="cases-split"
        @resize="onSplitResize"
        @key="onSplitKey"
        @bound:min="listWidth = 240"
        @bound:max="listWidth = 560"
        @reset="listWidth = 360"
      />
      <div class="pane detail">
        <CaseDetailView
          :key="selectedCase"
          :embedded="true"
        />
      </div>
    </template>
  </section>
</template>

<style scoped>
.cases {
  display: flex;
  align-items: stretch;
  gap: 0;
  min-height: 0;
}
.pane.list {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-height: 0;
}
.cases[data-split='on'] .pane.list {
  overflow: hidden;
}
.pane.detail {
  flex: 1;
  min-width: 0;
  padding-left: var(--tor-space-4);
  overflow-y: auto;
  min-height: 0;
}
.head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.head-actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.viewtoggle {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-bg-primary);
}
.vt-btn {
  display: inline-flex;
  align-items: center;
  padding: 5px 9px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.vt-btn + .vt-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.vt-btn:hover {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.vt-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}
.vt-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.quiet-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: var(--tor-control-h);
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.quiet-toggle.on {
  color: var(--color-nav-item-text-active);
  background: var(--color-nav-item-bg-active);
}
/* the pills: one coherent filter family beside the saved chips */
.pills {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  flex-wrap: wrap;
}
.pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.pill:hover:not(:disabled),
.pill:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pill:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.pill.on {
  color: var(--color-nav-item-text-active);
  background: var(--color-nav-item-bg-active);
  border-color: var(--color-accent-border);
}
/* the list */
.listwrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: relative;
}
.lscroll {
  overflow-y: auto;
  overflow-x: hidden;
  scrollbar-width: thin;
  min-height: 0;
}
.rows {
  list-style: none;
  margin: 0;
  padding: 4px 0;
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  padding: 6px 12px;
  border: 0;
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.row:hover {
  background: var(--color-row-bg-hover);
}
.row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.row-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.row-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.row-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.row-badge {
  flex: none;
  padding: 0 7px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  background: var(--color-control-bg-hover);
}
.row-badge.stale {
  color: var(--color-status-failed-text);
  border: 1px dashed var(--color-status-failed-border);
}
.row.group {
  color: var(--color-text-secondary);
  font-weight: 500;
  gap: 4px;
}
:deep(.folded) {
  transform: rotate(-90deg);
}
.rows.tree .row {
  padding-left: 8px;
}
.more {
  display: flex;
  justify-content: center;
  padding: var(--tor-space-2) 0 var(--tor-space-3);
}
.more-btn {
  padding: 5px 16px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.more-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.more-btn:disabled {
  opacity: 0.6;
  cursor: default;
}
/* narrow: the list owns the viewport (selection navigates instead of
 * splitting) */
@media (max-width: 1023px) {
  .cases {
    flex-direction: column;
  }
  .pane.list {
    width: 100% !important;
    flex: none;
  }
}
</style>
