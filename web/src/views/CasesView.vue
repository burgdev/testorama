<script setup lang="ts">
/**
 * Cases (add-ui-complete P4): the stable case registry — list with
 * current status, runs, flaky% + muted badges, RSQL filter; click opens
 * the case detail (history timeline + status-over-time chart).
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { CaseItem, ListEnvelope } from '@/api/types'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { errorText, failText } from '@/lib/errorText'
import { flakyShare, healthRank } from '@/lib/caseHealth'
import { canCollabWrite, myUserId } from '@/lib/collab'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useViewport } from '@/lib/viewport'
import { useScrollFades } from '@/composables/useScrollFades'
import StatusLabel from '@/components/StatusLabel.vue'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'
import ToolbarMore, { type ToolbarMoreItem } from '@/components/ToolbarMore.vue'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()

// the tier (Block 0 §2.1): compact collapses the two header toggles
// behind the ⋯ More (R5 §2.4 — “muted only / show hidden into ⋯”);
// the list itself scrolls with fades at narrow/compact (below)
const { compact } = useViewport()

// ── the scroll-fade scroller (R5 §2.3): the case table scrolls inside
// [data-scroll] with edge fades (only while an edge holds more), the
// CASE name — the identity column — pinned so a row stays nameable
const tableScrollEl = ref<HTMLElement | null>(null)
const tableFade = useScrollFades(tableScrollEl)

// the compact ⋯ items: both are view toggles — the check glyph carries
// the state, the title the maintainer wording
const toolbarMore = computed<ToolbarMoreItem[]>(() => [
  {
    key: 'muted-only',
    label: 'muted only',
    icon: 'bell-off',
    on: showMutedOnly.value,
    testid: 'more-muted-only',
    action: () => {
      showMutedOnly.value = !showMutedOnly.value
    },
  },
  {
    key: 'show-hidden',
    label: showHidden.value ? 'showing hidden' : 'show hidden',
    icon: 'eye',
    on: showHidden.value,
    title: 'Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)',
    testid: 'more-show-hidden',
    action: () => setShowHidden(!showHidden.value),
  },
])

const project = computed(() => (route.params.project as string) ?? '')
const filter = computed(() => (route.query.filter as string) ?? '')
const order = computed(() => (route.query.order as string) ?? 'last_seen:desc')

const cases = ref<CaseItem[]>([])
const total = ref(0)
const loading = ref(false)
/** ux-overhaul F1: message + guidance through the shared helper */
const error = ref<ReturnType<typeof errorText> | null>(null)
const showMutedOnly = ref(false)
/** ?show=hidden — the maintainer's hidden-cases view (server role-gated). */
const showHidden = computed(() => (route.query.show as string) === 'hidden')
const setShowHidden = (v: boolean) => {
  const q: Record<string, string> = {}
  for (const [k, v2] of Object.entries(route.query)) {
    if (v2 !== undefined && v2 !== '') q[k] = String(v2)
  }
  if (v) q.show = 'hidden'
  else delete q.show
  router.replace({ query: q })
}

/** quick favorite chips (fix-filter-unification §4.1): same pattern as
 *  Test runs — outside the topbar input, one click from the table. The
 *  filter + saved annotation patch in ONE coalesced navigation. */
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
    const q: Record<string, string> = {}
    for (const [k, v2] of Object.entries(route.query)) {
      if (v2 !== undefined && v2 !== '') q[k] = String(v2)
    }
    if (hasFilter) {
      if (f) q.filter = f
      else delete q.filter
    }
    if (hasSaved) {
      if (s) q.saved = s
      else delete q.saved
    }
    router.replace({ query: q })
  })
}
/** The removed-tests window from the list envelope ("not seen in N days"). */
const staleDays = ref(30)
const staleCount = computed(() => cases.value.filter((c) => c.stale).length)
let seq = 0
/** the project the loaded table belongs to (blocker #2 ownership) */
let loadedProject = ''

async function fetchCases() {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const params: Record<string, string | number | undefined> = { limit: 50, order: order.value }
    if (filter.value) params.filter = filter.value
    if (showHidden.value) params.show = 'hidden'
    const env = await api<ListEnvelope<CaseItem>>(`/api/v1/projects/${project.value}/testcases`, {
      params,
    })
    if (mySeq !== seq) return
    loadedProject = project.value
    cases.value = env.data
    total.value = env.page?.total ?? env.data.length
    // The removed-tests window rides the envelope (0 = facet off).
    staleDays.value = (env.page as { stale_after_days?: number } | undefined)?.stale_after_days ?? 30
  } catch (err) {
    if (mySeq !== seq) return
    // blocker #2: a failed refresh keeps THIS project's table; a table
    // another project owns (a project switch whose fetch failed) is
    // dropped — never project A's cases under project B's URL
    if (loadedProject !== project.value) {
      cases.value = []
      total.value = 0
    }
    error.value = errorText(err)
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [project.value, filter.value, order.value, showHidden.value],
  () => void fetchCases(),
  { immediate: true },
)
onBeforeUnmount(() => seq++)

/** Flakiness micro-bar share for a case — ALWAYS a value (0 when the case
 * never disagreed): every cell renders a bar, no '—' placeholders (D6). */
function share(c: CaseItem): number {
  return flakyShare(c)
}

/** Default sort = health (review D6): failing/broken first, then flaky,
 * then indeterminate, then clean; newest activity breaks ties. Client-side
 * over the fetched page (the registry API has no health order yet); an
 * explicit ?order= always wins over the default (checked on the RAW query
 * param — `order`'s computed bakes in the last_seen:desc default, so it
 * can never distinguish "user asked" from "default"). */
const healthSorted = computed(() => {
  if (route.query.order) return cases.value // explicit order: keep server order
  return [...cases.value].sort(
    (a, b) => healthRank(a) - healthRank(b) || (b.lastSeen ?? 0) - (a.lastSeen ?? 0),
  )
})

const shown = computed(() =>
  showMutedOnly.value ? healthSorted.value.filter((c) => c.muted) : healthSorted.value,
)
const mutedCount = computed(() => cases.value.filter((c) => c.muted).length)

/** the empty state's teal verb: clear ?filter= (the builder owns edits) */
function clearFilter() {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && k !== 'filter') q[k] = String(v)
  }
  router.replace({ query: q })
}

// --- owner column + assign-me (add-case-collaboration slice 2.2) --------
// The owner surfaces per row (ownerId/ownerName, enriched server-side);
// a case with no owner offers the one-click self-assign (the 409 guidance
// arrives verbatim when the race loses).
const auth = useAuthStore()
const toast = useToastStore()
const collabWrite = computed(() => canCollabWrite(auth.profile, project.value))
const meUser = computed(() => myUserId(auth.profile))
const meName = computed(
  () => auth.profile?.user?.display_name || auth.profile?.user?.login || auth.profile?.name || meUser.value,
)
const assigning = ref('')

async function assignMe(c: CaseItem) {
  if (!meUser.value || assigning.value) return
  assigning.value = c.id
  try {
    await api(`/api/v1/projects/${project.value}/testcases/${c.id}/members/${meUser.value}`, {
      method: 'PUT',
      body: { role: 'owner' },
    })
    c.ownerId = meUser.value
    c.ownerName = meName.value
    toast.success(`You now own ${c.name || c.stableKey}`)
  } catch (err) {
    toast.error(failText('Ownership not taken', err))
  } finally {
    assigning.value = ''
  }
}
</script>

<template>
  <section class="cases">
    <header class="head">
      <div>
        <h1 class="title">
          Test cases
        </h1>
        <p
          v-if="total"
          class="subtitle tor-nums"
        >
          {{ total.toLocaleString() }} case{{ total === 1 ? '' : 's' }}<template v-if="mutedCount">
            · {{ mutedCount.toLocaleString() }} muted
          </template><template v-if="staleCount">
            · {{ staleCount.toLocaleString() }} not seen in {{ staleDays }}d
          </template>
        </p>
      </div>
      <!-- ordering (ux-overhaul P2): the FILTER first (muted only), the
           maintainer VIEW toggle (show hidden) after a soft separator —
           two kinds of control, never interleaved. At compact (R5 §2.4)
           both collapse behind the ⋯ More; the title carries the page -->
      <template v-if="!compact">
        <button
          class="muted-toggle"
          :class="{ on: showMutedOnly }"
          type="button"
          :aria-pressed="showMutedOnly"
          @click="showMutedOnly = !showMutedOnly"
        >
          <TorIcon
            name="bell-off"
            :size="13"
          />
          muted only
        </button>
        <span
          class="head-sep"
          aria-hidden="true"
        />
        <button
          class="muted-toggle quiet"
          :class="{ on: showHidden }"
          type="button"
          :aria-pressed="showHidden"
          title="Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)"
          @click="setShowHidden(!showHidden)"
        >
          <TorIcon
            name="eye"
            :size="13"
          />
          {{ showHidden ? 'showing hidden' : 'show hidden' }}
        </button>
      </template>
      <ToolbarMore
        v-else
        label="Test cases toolbar, more actions"
        testid="cases-toolbar-more"
        :items="toolbarMore"
      />
    </header>

    <!-- quick favorite chips outside the input (fix-filter-unification
         §4.1): one click from the table, the same muscle memory as Test
         runs. The filter itself stays the topbar TorFilter surface. -->
    <TorFilterQuickChips
      context="cases"
      :filter="filter"
      :saved="savedId"
      @update:filter="(v) => onQuickPatch({ filter: v })"
      @update:saved="(v) => onQuickPatch({ saved: v })"
    />

    <!-- the filter lives in the topbar (direction doc §3): the chip builder
     + ?filter= URL state are one global surface for every filterable list -->

    <!-- ux-overhaul blocker #2: a failed refresh KEEPS the loaded
         table; the stale note rides above it (ErrorState only when
         NOTHING is loaded) -->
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
      v-else-if="!shown.length"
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
      class="tablewrap"
      :data-fade="tableFade === 'start' || tableFade === 'middle' ? 'right' : undefined"
    >
      <div
        ref="tableScrollEl"
        class="tscroll"
        :data-scroll="tableFade"
      >
        <table
          class="ctable"
          data-testid="cases-table"
        >
          <thead>
            <tr>
              <th scope="col">
                <span class="tor-sr">Status</span>
              </th>
              <th
                scope="col"
                class="pin pin-1 pin-last"
              >
                Case
              </th>
              <th scope="col">
                Owner
              </th>
              <th
                scope="col"
                class="num"
              >
                Runs
              </th>
              <th scope="col">
                Flakiness
              </th>
              <th scope="col">
                Last seen
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="c in shown"
              :key="c.id"
              :data-case="c.id"
              tabindex="0"
              @click="router.push({ name: 'case-detail', params: { ...projectParams(project), caseId: c.id } })"
              @keydown.enter.prevent="router.push({ name: 'case-detail', params: { ...projectParams(project), caseId: c.id } })"
            >
              <td>
                <StatusLabel :status="c.currentStatus || 'unknown'" />
              </td>
              <td class="cname pin pin-1 pin-last">
                <div class="cname-main">
                  {{ c.name || c.fullName || c.stableKey }}
                </div>
                <!-- the tc: hash rides the row title only (ux-overhaul P2:
                   the always-on mono subline was noise under every name);
                   it still shows when nothing human exists -->
                <div
                  v-if="!(c.name || c.fullName)"
                  class="cname-full tor-mono"
                >
                  {{ c.stableKey }}
                </div>
              </td>
              <td class="cowner">
                <span
                  v-if="c.ownerName"
                  class="owner-name"
                  :title="`owner: ${c.ownerName}${c.ownerId ? ` (${c.ownerId})` : ''}`"
                >{{ c.ownerName }}</span>
                <button
                  v-else-if="collabWrite && meUser"
                  class="assign-quick"
                  type="button"
                  data-testid="assign-quick"
                  :disabled="assigning === c.id"
                  title="take ownership of this case"
                  @click.stop="assignMe(c)"
                >
                  <TorIcon
                    name="user"
                    :size="12"
                  />
                  assign me
                </button>
                <span
                  v-else
                  class="owner-none"
                  aria-label="no owner"
                >–</span>
              </td>
              <td class="tor-nums cruns">
                {{ c.runs }}
              </td>
              <td class="cflake">
                <!-- flakiness (ux-overhaul P2, the triple fix): ONE
                   quantitative readout — the micro-bar + its % number; the
                   old third representation (the flaky badge) said the
                   same thing twice. Mute/stale badges carry the words. -->
                <span
                  class="flakebar-wrap"
                  :title="`flaky in ${Math.round(share(c) * 100)}% of the trailing window's testruns`"
                >
                  <span
                    class="flakebar"
                    aria-hidden="true"
                  >
                    <span
                      class="flakebar-fill"
                      :class="{ zero: share(c) === 0 }"
                      :style="{ width: `${Math.max(3, Math.round(share(c) * 100))}%` }"
                    />
                  </span>
                  <span class="tor-nums flakebar-num">{{ Math.round(share(c) * 100) }}%</span>
                </span>
                <span
                  v-if="c.muted"
                  class="badge muted"
                  title="An active mute suppresses this case's failures"
                >muted</span>
                <span
                  v-if="c.stale"
                  class="badge stale"
                  :title="`Not seen in a run within the project's stale window (${staleDays} days): possibly removed from the suite`"
                >not seen in {{ staleDays }}d</span>
                <span
                  v-if="c.hidden"
                  class="badge muted"
                  :title="`hidden by ${c.hiddenBy || 'unknown'}${c.hiddenReason ? `: ${c.hiddenReason}` : ''}`"
                >{{ c.purge ? 'deleted†' : 'hidden' }}</span>
              </td>
              <td class="tor-nums clast">
                {{ relTime(c.lastSeen) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<style scoped>
.cases {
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
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* the soft separator between the filter and the maintainer view toggle
 * (ux-overhaul P2: two kinds of control, visibly grouped) */
.head-sep {
  width: 1px;
  height: 18px;
  background: var(--color-border-subtle);
}
/* the maintainer view toggle sits a step quieter than the filter */
.muted-toggle.quiet {
  color: var(--color-text-muted);
}
.muted-toggle.quiet.on {
  color: var(--color-text-primary);
}
.muted-toggle {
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
.muted-toggle.on {
  color: var(--color-nav-item-text-active);
  background: var(--color-nav-item-bg-active);
}
.tablewrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  overflow-x: auto;
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
}
.ctable {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.ctable th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
.ctable td {
  padding: 6px 12px;
  height: var(--tor-row-height);
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  white-space: nowrap;
}
.ctable tbody tr {
  cursor: pointer;
}
.ctable tbody tr:hover {
  background: var(--color-row-bg-hover);
}
.ctable tbody tr:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.ctable tbody tr:last-child td {
  border-bottom: 0;
}
.cname {
  max-width: 440px;
}
.cname-main {
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--color-text-primary);
}
.cname-full {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
}
.cruns,
.clast {
  color: var(--color-text-secondary);
}
/* owner column: the responsibility surface rides beside the case name;
 * the quick self-assign stays quiet until hovered (the row itself is the
 * primary click target — stopPropagation keeps it that way) */
.cowner {
  max-width: 160px;
}
.owner-name {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--color-text-secondary);
}
/* minor 2 (fix-status-contrast): the empty-cell dash measured 1.97
 * light / 2.33 dark on border-strong — the muted text token reads AA
 * in both themes (the aria-label already names it) */
.owner-none {
  color: var(--color-text-muted);
}
.assign-quick {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.assign-quick:hover:not(:disabled),
.assign-quick:focus-visible {
  border-style: solid;
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  background: var(--color-accent-bg-subtle);
}
.assign-quick:disabled {
  opacity: 0.5;
  cursor: default;
}
/* mono numerals right-align per the design law (tabular figures compare
 * down a column); the header follows its column */
.cruns {
  text-align: right;
}
.ctable th.num {
  text-align: right;
}
.cflake {
  white-space: nowrap;
}
/* micro-bar: steady quantitative rendering of the flaky share (always a
 * value, tabular figures; the 0% case keeps a visible empty track) */
.flakebar-wrap {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.flakebar {
  display: inline-block;
  width: 64px;
  height: 3px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-border-subtle);
  overflow: hidden;
  vertical-align: middle;
}
.flakebar-fill {
  display: block;
  height: 100%;
  border-radius: var(--tor-radius-pill);
  /* flaky = the amber unstable family, never a broken-red (P1-4) */
  background: var(--tor-status-unstable-text);
}
.flakebar-fill.zero {
  background: var(--color-status-passed-text);
}
.flakebar-num {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.badge {
  display: inline-block;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  margin-left: 4px;
}
.badge.flaky {
  /* amber unstable tokens — flaky is a warning, not a defect red (P1-4) */
  color: var(--tor-status-unstable-text);
  background: var(--tor-status-unstable-bg-subtle);
  border: 1px solid var(--tor-status-unstable-border);
}
.badge.muted {
  color: var(--color-text-muted);
  background: var(--color-control-bg-hover);
}
.badge.stale {
  color: var(--color-status-failed-text);
  background: var(--color-control-bg-hover);
  border: 1px dashed var(--color-status-failed-border);
}

/* ── narrow + compact: the scroll-fade table (Block 0 R5, §2.3) ────────
 * Same law as TestRunTable: the pane keeps its chrome, the inner
 * .tscroll is the scrollport (bar hidden, the useScrollFades masks on
 * data-scroll mark the edge with more — never at rest), contain:
 * paint closes Chromium's wide-table leak into the document's
 * scrollable overflow (docSW 711 measured at 390 without it), and
 * the CASE name — the identity column — pins (§2.6). Wide (≥1024)
 * never enters this block. */
@media (max-width: 1023px) {
  .tablewrap {
    overflow: hidden;
    /* B0R2-02: anchors the right-edge fade overlay (::after) */
    position: relative;
  }
  .tscroll {
    overflow-x: auto;
    scrollbar-width: none;
    contain: paint;
  }
  .tscroll::-webkit-scrollbar {
    display: none;
  }
  /* the RIGHT edge fade (B0R2-02): the overlay paints the pane color
   * OVER the scrolled content — the retired mask revealed the
   * same-colored pane bg and measured flat at scroll-0 */
  .tablewrap[data-fade='right']::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    right: 0;
    z-index: 3;
    width: 24px;
    pointer-events: none;
    background: linear-gradient(to right, transparent, var(--color-bg-canvas));
  }
  .tscroll .pin {
    position: sticky;
    z-index: 2;
    background: var(--color-bg-primary);
  }
  .tscroll th.pin {
    background: var(--color-bg-canvas);
  }
  .tscroll .pin-1 {
    left: 0;
  }
  .tscroll .pin-last {
    border-right: 1px solid var(--color-border-subtle);
  }
  .ctable tbody tr:hover .pin {
    background: var(--color-row-bg-hover);
  }
}
@media (max-width: 640px) {
  /* compact: the pinned name caps so the scroll window keeps room
   * (D6 — mobile shows less; the detail page carries the full name) */
  .cname {
    max-width: 54vw;
  }
}
</style>
