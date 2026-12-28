<script setup lang="ts">
/**
 * RunSwitcher (report-v3 item 6): the run dropdown of the report's own
 * breadcrumb — quick switching between runs of the same project/ref,
 * the history-adjacent navigation. Rows carry status + labels + dates
 * with a quick filter over the loaded page; the same-ref scope rides
 * the runs list's server-side RSQL filter (external_ref==<ref>), so the
 * switcher opens on the run's own lineage, not the whole project fire
 * hose. "All runs" is one toggle away.
 *
 * STANDALONE BY CONTRACT (design.md): the compare page's two selectors
 * ARE this component — role=current|base, exclude=<the other side's
 * id> — and C3's compare envelope base metadata (base.resolved /
 * base.policy) rides the `hint` prop to mark the resolved compare base
 * in the list. The component never routes: it emits select(run) and
 * the parent owns the navigation.
 *
 * A RUN IS NEVER NAMED BY ITS FULL ID (openspec fix-loading-states, R5):
 * until its name is known, and when its read fails, the trigger reads the
 * short id (RUN- and 7 characters) and its title holds the full one; a
 * run not read has no status dot, for any dot would be a verdict. The
 * trigger says `unnamed` for its host: the shell's trail, where nothing
 * follows it, holds the longest name's room (App.vue); beside another
 * control that room would be a hole.
 *
 * DATA NOTE (the HistoryItem.labels precedent): the runs LIST wire does
 * not carry per-run properties/labels yet — rows render label chips the
 * moment the wire includes a `properties` map; until then the CURRENT
 * run shows the labels its already-loaded detail carries (merged in
 * here, so the list is never emptier than the truth we have).
 *
 * KEYBOARD (the house standard): the WAI-ARIA editable-combobox shape
 * TorFilter uses — the filter input is the combobox (aria-expanded,
 * aria-controls, aria-activedescendant), ↓/↑ walk the options (clamped,
 * the 3-dot menu's law), Home/End jump, Enter picks, Escape closes and
 * returns focus to the trigger. Options are li[role=option] with real
 * ids so the active descendant is always addressable. Escape closes
 * through the layer stack's one listener (never a local handler). THE CURSOR BELONGS
 * TO A TESTRUN, NEVER TO A POSITION (fix-switcher-cursor-after-filter):
 * the open hands it the current testrun, and every change of the listed
 * rows keeps it there while that testrun is listed, else rests it on the
 * first match.
 *
 * THE PANEL'S KIND (fix-run-switcher-row-semantics): TorPopover mounts
 * `kind="dialog"` because the panel holds the quick filter, the list and
 * the footer, and a `listbox` panel may hold options alone (axe's
 * aria-required-children); the `listbox` role sits on the inner list under
 * its own name, and an option is named by its row (its content: no
 * aria-label, WCAG 2.5.3). By the engine's keyboard contract a Tab from
 * the trigger of the open panel enters it, landing on the quick filter.
 */
import { computed, nextTick, ref, useId, watch } from 'vue'
import { api } from '@/api/client'
import type { ListEnvelope, TestRunDetail, TestRunItem } from '@/api/types'
import { absTime, relTime } from '@/lib/format'
import { quoteValue } from '@/lib/rsql'
import { shortId } from '@/lib/entityId'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorLoadMore from '@/components/ui/TorLoadMore.vue'

import type { BaseHint, SwitchRun } from './runSwitcher.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the types live in
 *  ./runSwitcher.types, where every language tool resolves them */
export type { BaseHint, SwitchRun } from './runSwitcher.types'

const props = withDefaults(
  defineProps<{
    project: string
    /** the active run id (marked "this run"; the trigger's label) */
    current: string
    /** 'current' = the report's own switcher; 'base' = the compare base
     * selector (labels only — behavior is identical) */
    role?: 'current' | 'base'
    /** a run id to leave out entirely (the compare page's other side) */
    exclude?: string
    /** externalRef to scope the list to initially (the same-ref lineage) */
    refScope?: string
    /** maintainer view: ride ?show=hidden on the list fetch */
    showHidden?: boolean
    /** C3 base metadata: marks the default-resolved compare base row
     * (resolved='default' only — explicit choices carry no mark) */
    hint?: BaseHint | null
    /** the current run's loaded detail (trigger label + its labels) */
    currentDetail?: TestRunDetail | null
  }>(),
  { role: 'current', exclude: '', refScope: '', showHidden: false, hint: null, currentDetail: null },
)

const emit = defineEmits<{ select: [run: SwitchRun] }>()

// --- state ---------------------------------------------------------------------------

const open = ref(false)
const loading = ref(false)
const error = ref('')
const rows = ref<SwitchRun[]>([])
/** the list's full count (the envelope's page block; the pager's
 * "N of M" line) */
const runsTotal = ref(0)
/** the next page's keyset cursor, parsed off links.next (the client
 * builds relative URLs; the envelope's next link is absolute) */
let afterCursor = ''
let seq = 0
/** same-ref scoping: ON when a refScope exists — which can arrive LATE
 * (the run detail lands after the switcher mounts) and CHANGE under a
 * live popover (a run switch onto another ref). Either way the cached
 * rows belong to the OLD scope — drop them and re-query while open,
 * or the toggle would claim "Only ref X" over the whole project's
 * stale list (the review round's cold-open race). The user's toggle is
 * the only way OFF; the lineage is the DEFAULT view (the history-
 * adjacent navigation), "All runs" the deliberate widening. */
const onlyRef = ref(false)
watch(
  () => props.refScope,
  (v) => {
    onlyRef.value = !!v
    rows.value = []
    afterCursor = ''
    runsTotal.value = 0
    if (open.value) void loadPage()
  },
  { immediate: true },
)
const filterText = ref('')
const filterEl = ref<HTMLInputElement | null>(null)
const popEl = ref<HTMLElement | null>(null)
const uid = `rs-${useId().replace(/[^a-zA-Z0-9-]/g, '')}`

// --- the run list (lazy: first open owns the fetch) -----------------------------------

/** one page of the lineage (or the whole project once unscoped) */
async function loadPage(after = '') {
  const mySeq = ++seq
  loading.value = true
  error.value = ''
  try {
    const params: Record<string, string | number | undefined> = {
      limit: 50,
      order: 'created:desc',
    }
    if (after) params.after = after
    if (props.showHidden) params.show = 'hidden'
    if (onlyRef.value && props.refScope) params.filter = `external_ref==${quoteValue(props.refScope)}`
    const env = await api<ListEnvelope<TestRunItem>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testruns`,
      { params },
    )
    if (mySeq !== seq) return // a newer page or a rescope owns the list
    rows.value = after ? rows.value.concat(env.data ?? []) : (env.data ?? [])
    runsTotal.value = env.page?.total ?? rows.value.length
    const next = env.links?.next ?? ''
    afterCursor = next ? new URL(next, window.location.origin).searchParams.get('after') ?? '' : ''
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message || 'the run list could not be loaded'
    if (!after) rows.value = []
    afterCursor = ''
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

/** the current row, wherever it came from: the list, or the loaded
 * detail when the list page missed it (a run beyond the newest 50, a
 * hidden current run, a failed fetch — the selector must never lose
 * the run you are looking at) */
const currentRow = computed<SwitchRun | null>(() => {
  const listed = rows.value.find((r) => r.id === props.current)
  if (listed) return listed
  if (!props.currentDetail || props.currentDetail.id !== props.current) return null
  return { ...props.currentDetail }
})

/** rows as rendered: exclude filtered out, the current row guaranteed
 * present (its detail's properties merged in for labels), quick-filtered */
const visible = computed<SwitchRun[]>(() => {
  let out = rows.value.map((r) =>
    r.id === props.current && props.currentDetail?.id === props.current
      ? { ...r, properties: r.properties ?? props.currentDetail.properties }
      : r,
  )
  if (props.exclude) out = out.filter((r) => r.id !== props.exclude)
  if (!out.some((r) => r.id === props.current) && currentRow.value && props.current !== props.exclude) {
    out = [currentRow.value, ...out]
  }
  const q = filterText.value.trim().toLowerCase()
  if (q) {
    out = out.filter((r) =>
      [
        r.title ?? '',
        r.externalRef ?? '',
        r.id,
        shortId('run', r.id),
        r.verdict ?? '',
        r.lifecycle,
        ...Object.entries(r.properties ?? []).flat(),
      ]
        .join(' ')
        .toLowerCase()
        .includes(q),
    )
  }
  return out
})

/** fix-switcher-cursor-after-filter: THE CURSOR BELONGS TO A TESTRUN, NEVER
 *  TO A POSITION. The state is the testrun under the cursor, by id; `active`
 *  (the row's index the options, the descendant and the scroll read) is
 *  derived from it, so it can never name another testrun than the one held.
 *  The open hands it the current testrun; every change of the listed rows
 *  runs `settleCursor`: the cursor stays on its testrun wherever that one
 *  is still listed, and a testrun that left the list hands it to the first
 *  listed one. Measured on the tip, an index as the state: after a filter
 *  the cursor rested on another testrun in 17 of 105 cells and Enter opened
 *  it; the scope toggle parked it on the newest testrun in 95; one filter
 *  text rested it on two testruns by two roads; and a walk off the current
 *  testrun was undone by the next filter. The shapes healed: the filter,
 *  the toggle, the roads (a walk among them) */
const activeRunId = ref('')
const active = computed(() => visible.value.findIndex((r) => r.id === activeRunId.value))

const activeId = computed(() => (active.value >= 0 && active.value < visible.value.length ? `${uid}-opt-${active.value}` : ''))

/** label chips per row: the history-relevant properties first (branch,
 * env*, build*), capped at 3 with a +n overflow. Keys the wire will
 * carry the moment the list ships `properties`. */
const LABEL_KEY_RANK = ['branch', 'env', 'environment', 'build.name', 'build.order']
function rowLabels(r: SwitchRun): { key: string; value: string }[] {
  const entries = Object.entries(r.properties ?? {})
  const rank = (key: string) => {
    const i = LABEL_KEY_RANK.findIndex((p) => key === p || key.startsWith(`${p}.`))
    return i < 0 ? LABEL_KEY_RANK.length : i
  }
  return entries
    .filter(([, v]) => v !== '')
    .sort((a, b) => rank(a[0]) - rank(b[0]) || a[0].localeCompare(b[0]))
    .slice(0, 3)
    .map(([key, value]) => ({ key, value }))
}

function runTitle(r: SwitchRun): string {
  return r.title || r.externalRef || shortId('run', r.id)
}
/** a row's hover text: the name, else the whole id */
function runHover(r: SwitchRun): string {
  return r.title || r.externalRef || r.id
}

// --- open / close / select ---------------------------------------------------------------
// S6: TorPopover owns the trigger's open/close/outside/Esc and the
// focus return; THIS component keeps the combobox's own roving (§3.6)

/** the panel's opening settles the list state once (the fetch, the
 *  active option) — driven by the open flag itself (the trigger's
 *  tp.onClick and ArrowDown's pin both land here through the v-model) */
watch(open, (on) => {
  if (!on) return
  filterText.value = ''
  if (!rows.value.length && !loading.value) void loadPage()
  // the open hands the cursor the current testrun; against a list that
  // does not carry it yet (the rows still loading, no detail) the law
  // below rests it nowhere and keeps the testrun: a page that lands with
  // the current testrun finds the cursor on it
  activeRunId.value = props.current
  settleCursor()
  // THE OPEN's OWN SCROLL (openspec design-system "The cursor's row is seen wherever the cursor
  // settles": at the open, the home row; the code review's F2): the panel's DOM is re-created at
  // each open with the list at scroll top 0, and `visible` never reads `open`, so the cached open
  // (the scope widened in an earlier open, the current testrun deep in the full list) scrolled
  // nothing: its row 607 px under the fold, measured. The CACHED rows alone: the lazy first open
  // has no element until its rows land, and their landing scrolls through the `visible` watcher
  // (one call in all).
  if (rows.value.length) void nextTick(scrollActive)
  void nextTick(() => filterEl.value?.focus())
})

function close() {
  open.value = false
}

// FOCUS LEAVING the popover closes it — the ENGINE's since
// fix-a11y-floors-and-popovers (TorPopover's K6: a focus move from the
// panel or the trigger to an element outside it closes the popover;
// the move's target is read, a null target never closes). The S6 fix
// round's component-scoped `@focusout` relay (the opus review's item 4)
// is retired with it: one owner, L4's one outside engine.

function pick(r: SwitchRun) {
  close()
  if (r.id !== props.current) emit('select', r)
}

/** the combobox keys on the filter input (the filter bar's shape):
 * ↓/↑ walk (clamped, like the 3-dot menu), Home/End jump, Enter picks
 * the active option. ESCAPE IS THE ENGINE's ALONE (openspec fix-house-picker-models-2, design 3; the popover contract: "never a local
 * Escape handler"): the local branch that stood here closed this picker, dead under a REAL key (the stack's capture-phase
 * listener closes the layer first) and LIVE under an IME's (a real composition's Escape carries `isComposing`, which the
 * stack's own guard leaves to the IME: measured, the picker closed on it), so it is struck; a real Escape closes the
 * picker on its trigger through the stack, one key.
 * With no row listed the keys are quiet.
 */
function onFilterKey(e: KeyboardEvent) {
  const n = visible.value.length
  if (!n) return
  const move = (to: number) => {
    e.preventDefault()
    const r = visible.value[Math.max(0, Math.min(n - 1, to))]
    if (r) activeRunId.value = r.id
    void nextTick(scrollActive)
  }
  if (e.key === 'ArrowDown') move(active.value < 0 ? 0 : active.value + 1)
  else if (e.key === 'ArrowUp') move(active.value < 0 ? n - 1 : active.value - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(n - 1)
  else if (e.key === 'Enter') {
    e.preventDefault()
    const r = visible.value[active.value >= 0 ? active.value : 0]
    if (r) pick(r)
  }
}

function scrollActive() {
  if (!popEl.value || active.value < 0) return
  const el = popEl.value.querySelector(`#${uid}-opt-${active.value}`)
  if (el && typeof (el as HTMLElement).scrollIntoView === 'function') {
    ;(el as HTMLElement).scrollIntoView({ block: 'nearest' })
  }
}

/** THE CURSOR's LAW on a change of the listed rows: the cursor stays on
 *  its testrun wherever that testrun is listed (its index moves with it); a
 *  testrun that left the list hands the cursor to the FIRST listed testrun
 *  (the first match of a filter, never the one that took its old index);
 *  with no rows the cursor rests nowhere and the testrun is remembered, so
 *  the rows that come back find it again. The descendant never points past
 *  the list: an index is read only off a listed testrun */
function settleCursor() {
  const list = visible.value
  if (!list.length) return
  if (list.some((r) => r.id === activeRunId.value)) return
  activeRunId.value = list[0]!.id
}

// THE CURSOR's ROW IS SEEN WHEREVER THE CURSOR SETTLES (openspec design-system, the requirement ADDED by
// fix-house-picker-models-2): the scroll hangs on the settle's watcher (the listed rows' change) and the arrows' move,
// NEVER on a watcher over the cursor's state (the hover writes it and must not scroll); it runs AFTER the rows
// render (a tick past the flush: jsdom and the lazy answer alike), `block: 'nearest'` so nothing jumps, both page
// axes left alone.
// The scroll runs in this watcher AFTER `settleCursor`,
// whatever it returned: the scope toggle and the cached open keep the cursor's testrun listed, so
// `settleCursor` returns early there and a scroll inside its late branch alone never fires on
// them (measured on the tip, design 4: the current testrun 900 px and 644 px under the fold
// after the toggle, the remembered testrun 262 px and 138 px under after a cleared search).
watch(visible, () => {
  settleCursor()
  void nextTick(scrollActive)
})

// a rescope re-queries server-side (the run-list source supports the
// RSQL filter); the old scope's rows are not the new scope's truth —
// drop them so the fetch window shows the honest Loading state, never
// a stale lineage under a flipped label
function toggleScope() {
  onlyRef.value = !onlyRef.value
  filterText.value = ''
  rows.value = []
  afterCursor = ''
  runsTotal.value = 0
  void loadPage()
}

function retry() {
  void loadPage()
}

// (S6) outside-pointerdown close, Esc, the focus RETURN and the
// focus-leave close (Tab out of the panel lands after the trigger) are
// TorPopover's (L4/L15's one engine; the Tab contract,
// fix-a11y-floors-and-popovers)

// the project can change under a mounted switcher (C4's page scope):
// the cached rows belong to the old project — drop and reload on open
watch(
  () => props.project,
  () => {
    rows.value = []
    afterCursor = ''
    onlyRef.value = !!props.refScope
    if (open.value) void loadPage()
  },
)

// the maintainer view can flip under a mounted switcher too (following
// a hidden run's deep link): the cached list answered the OTHER
// visibility boundary — same ownership rule, drop + re-query
watch(
  () => props.showHidden,
  () => {
    rows.value = []
    afterCursor = ''
    if (open.value) void loadPage()
  },
)

const triggerLabel = computed(() =>
  props.role === 'base' ? 'Choose the compare base run' : 'Switch to another test run',
)
const scopeLabel = computed(() => (props.refScope ? `Only ref ${props.refScope}` : ''))
/** what the trigger reads: the current run's name, else its short id */
const currentName = computed(() =>
  currentRow.value ? runTitle(currentRow.value) : shortId('run', props.current),
)
/** the chosen run has no name to read: unread, or read without one. No
 *  run chosen (a compare with no base yet) is neither */
const unnamed = computed(
  () => !!props.current && !(currentRow.value?.title || currentRow.value?.externalRef),
)
/** the trigger's title; an unnamed run's holds the full id its text cuts */
const triggerHover = computed(() =>
  unnamed.value ? `${triggerLabel.value} (${props.current})` : triggerLabel.value,
)
</script>

<template>
  <span class="rs">
    <TorPopover
      v-model:open="open"
      kind="dialog"
      :label="role === 'base' ? 'Compare base candidates' : 'Test runs of this project'"
      placement="bottom-start"
      :width="400"
      shift-into-view
    >
      <template #trigger="{ props: tp, pin }">
        <button
          v-bind="tp"
          type="button"
          class="rs-trigger tor-hit"
          :class="{ unnamed }"
          data-testid="run-switcher"
          :aria-label="`${triggerLabel}: ${currentName}`"
          :title="triggerHover"
          @keydown.down.prevent="pin()"
          @keydown.up.prevent="pin()"
        >
          <span
            v-if="currentRow || !current"
            class="tor-status-dot rs-dot"
            :class="(currentRow?.verdict || 'unknown') + (currentRow?.lifecycle === 'live' ? ' live-run' : '')"
            :data-status="currentRow?.verdict || 'unknown'"
            aria-hidden="true"
          />
          <span class="rs-trigger-name">{{ currentName }}</span>
          <TorIcon
            class="rs-caret"
            name="chevron-down"
            :size="12"
          />
        </button>
      </template>

      <div
        v-if="open"
        ref="popEl"
        class="rs-pop"
        data-testid="run-switcher-pop"
      >
        <div class="rs-search">
          <TorIcon
            name="search"
            :size="12"
          />
          <input
            ref="filterEl"
            v-model="filterText"
            class="rs-filter"
            type="text"
            role="combobox"
            :aria-expanded="visible.length > 0"
            :aria-controls="`${uid}-list`"
            :aria-activedescendant="activeId"
            aria-autocomplete="list"
            :aria-label="role === 'base' ? 'Quick filter the compare base candidates' : 'Quick filter runs'"
            placeholder="Quick filter: title, ref, verdict, labels"
            spellcheck="false"
            data-testid="run-switcher-filter"
            @keydown="onFilterKey"
          >
          <button
            v-if="filterText"
            type="button"
            class="rs-filter-x tor-hit tor-hit-square"
            aria-label="Clear the quick filter"
            data-testid="run-switcher-filter-clear"
            @click="filterText = ''"
          >
            <TorIcon
              name="x"
              :size="12"
            />
          </button>
        </div>

        <p
          v-if="loading && !rows.length"
          class="rs-state"
          aria-busy="true"
        >
          Loading runs…
        </p>
        <p
          v-else-if="error"
          class="rs-state bad"
          role="alert"
        >
          Could not load runs: {{ error }}
          <button
            type="button"
            class="rs-mini tor-hit"
            data-testid="run-switcher-retry"
            @click="retry"
          >
            Retry
          </button>
        </p>
        <p
          v-else-if="!visible.length"
          class="rs-state"
        >
          No runs match
          <template v-if="filterText">
            “{{ filterText.trim() }}”
            <button
              type="button"
              class="rs-mini tor-hit"
              data-testid="run-switcher-clear"
              @click="filterText = ''"
            >
              Clear filter
            </button>
          </template>
        </p>

        <ul
          v-if="visible.length"
          :id="`${uid}-list`"
          class="rs-list"
          role="listbox"
          :aria-label="role === 'base' ? 'Compare base candidates' : 'Test runs of this project'"
        >
          <li
            v-for="(r, i) in visible"
            :id="`${uid}-opt-${i}`"
            :key="r.id"
            role="option"
            :aria-selected="i === active"
            class="rs-opt"
            :class="{ active: i === active, current: r.id === current }"
            :data-testid="`run-switcher-opt-${r.id}`"
            @click="pick(r)"
            @mousemove="activeRunId = r.id"
          >
            <span class="rs-row1">
              <TorStatusLabel
                class="rs-status"
                :status="r.verdict || 'unknown'"
              />
              <span
                v-if="r.lifecycle === 'live'"
                class="rs-live"
              ><span
                class="tor-live-dot"
                aria-hidden="true"
              /> live</span>
              <span
                class="rs-title"
                :title="runHover(r)"
              >{{ runTitle(r) }}</span>
              <span
                class="rs-when tor-nums"
                :title="absTime(r.startedAt || r.createdAt)"
              >{{ relTime(r.startedAt || r.createdAt) }}</span>
            </span>
            <span class="rs-row2">
              <TorCounterBar
                class="rs-counters"
                :counts="r.counters"
              />
              <span
                v-for="l in rowLabels(r)"
                :key="l.key"
                class="rs-chip tor-mono"
                :data-testid="`run-switcher-label-${l.key}`"
                :title="`${l.key}: ${l.value}`"
              >{{ l.key }}:{{ l.value }}</span>
              <span
                v-if="hint && hint.id === r.id && hint.resolved === 'default'"
                class="rs-mark rs-mark-base"
                :title="hint.policy ? `the default compare base (history policy: ${hint.policy})` : 'the default compare base under the history policy'"
              >compare base{{ hint.policy ? ` · ${hint.policy}` : '' }}</span>
              <span
                v-if="r.id === current"
                class="rs-mark rs-mark-current"
              >this run</span>
              <span
                v-if="r.hidden"
                class="rs-mark rs-mark-hidden"
                :title="`hidden by ${r.hiddenBy || 'unknown'}${r.hiddenReason ? `: ${r.hiddenReason}` : ''}`"
              >hidden</span>
            </span>
          </li>
        </ul>

        <div class="rs-foot">
          <button
            v-if="refScope"
            type="button"
            class="rs-mini rs-scope tor-hit"
            :aria-pressed="onlyRef"
            :title="onlyRef ? `Only runs of ref ${refScope}; toggle to list every run of the project` : `Every run of the project; toggle back to only ref ${refScope}`"
            data-testid="run-switcher-scope"
            @click="toggleScope"
          >
            {{ onlyRef ? scopeLabel : 'All runs' }}
          </button>
          <span
            v-else
            class="rs-count"
          >{{ visible.length }} run{{ visible.length === 1 ? '' : 's' }}</span>
          <TorLoadMore
            v-if="afterCursor"
            class="rs-more"
            :shown="rows.length"
            :total="Math.max(runsTotal, rows.length + 1)"
            :loading="loading"
            :error="error"
            label="Load older runs"
            @load-more="loadPage(afterCursor)"
            @retry="retry"
          />
        </div>
      </div>
    </TorPopover>
  </span>
</template>

<style scoped>
/* the crumb-side trigger: quiet breadcrumb vocabulary (the project
 * switcher's in-crumb posture), never a loud control — the report's
 * own header sits right below */
.rs {
  position: relative;
  display: inline-flex;
  min-width: 0;
}
.rs-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  max-width: 260px;
  padding: 2px 6px;
  margin-left: -6px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  cursor: pointer;
}
.rs-trigger:hover {
  background: var(--color-control-bg-hover);
}
.rs-dot {
  flex: none;
}
.rs-dot.live-run {
  background: var(--tor-live-pulse, var(--tor-spring-500));
}
.rs-trigger-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rs-caret {
  flex: none;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.rs-trigger[aria-expanded='true'] .rs-caret {
  transform: rotate(180deg);
}

/* the panel CONTENT (S6: TorPopover owns the surface, the reveal
 * motion and the positioning — L10/L12 retired with the private
 * keyframe): the search + list + footer stack, sized for two-line rows */
.rs-pop {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: calc(var(--tor-space-2) * -1); /* eat the panel's padding:
   * the list bleeds to the panel edge like the old 6px gutter */
}

.rs-search {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
/* (the S6 fix round) no private focus rules: base.css's global
 * :focus-visible ring is the input's indicator — the old wrapper's
 * :focus-within border + the inner `outline: none` were two rings and
 * an L14 violation (the ratchet's empty-list demand) */
.rs-filter {
  flex: 1;
  min-width: 0;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  line-height: 26px;
}
.rs-filter::placeholder {
  color: var(--color-text-muted);
}
.rs-filter-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.rs-filter-x:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}

.rs-list {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: min(320px, 46vh);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rs-opt {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 6px 8px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
  min-width: 0;
}
.rs-opt.active {
  background: var(--color-control-bg-hover);
}
.rs-opt.current {
  box-shadow: inset 0 0 0 1px var(--color-accent-border, var(--color-border-default));
}
.rs-row1 {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.rs-status {
  flex: none;
  font-size: var(--tor-text-xs);
}
/* fix-live-label-contrast: the live word reads the accent text pair,
 * 8.32:1 light and 6.76:1 dark on the popover's overlay surface; the
 * pulse colour paints the trigger's dot, never the word */
.rs-live {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
}
/* fix-run-switcher-popover-390: the open parks the cursor on the current
 * testrun's row, so on a live report's scoped list the word's FIRST-SEEN
 * pair is the active row's hover fill. The accent text token reads 3.91:1
 * there in the dark theme; the nav item's active text token, the one the
 * grouping picker's picked row reads on the same pair, reads 4.62:1 dark
 * and 6.52:1 light (4.61 and 6.53 on the contrast gate's composite) */
.rs-opt.active .rs-live {
  color: var(--color-nav-item-text-active);
}
.rs-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.rs-when {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rs-row2 {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  min-width: 0;
  padding-left: 2px;
}
.rs-counters {
  font-size: var(--tor-text-xs);
}
.rs-chip {
  max-width: 150px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 18px;
}
.rs-mark {
  flex: none;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  white-space: nowrap;
}
.rs-mark-current {
  border: 1px solid var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-secondary);
}
.rs-mark-base {
  border: 1px solid var(--color-border-subtle);
  color: var(--color-text-muted);
}
.rs-mark-hidden {
  color: var(--color-text-muted);
  border: 1px dashed var(--color-border-default);
}
/* fix-run-switcher-row-semantics: the active row's quiet words (the time
 * text and the two muted marks) read the SECONDARY text tier: the
 * muted-on-fill law applied at a site L21's scanner cannot see (the row's
 * fill arrives through a :class binding, beyond its template arm). On the
 * hover fill over the panel's overlay the muted tier reads 3.67:1 in the
 * dark theme and 4.74:1 in the light; the secondary tier reads 4.56:1 dark
 * and 6.37:1 light (the contrast gate's measures). The higher specificity
 * wins whatever the order */
.rs-opt.active .rs-when,
.rs-opt.active .rs-mark-base,
.rs-opt.active .rs-mark-hidden {
  color: var(--color-text-secondary);
}

.rs-state {
  margin: 4px 8px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.rs-state.bad {
  color: var(--color-intent-danger-text, var(--color-text-primary));
}
.rs-mini {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  padding: 0 8px;
  margin-left: 6px;
  cursor: pointer;
  white-space: nowrap;
}
.rs-mini:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rs-mini:disabled {
  opacity: 0.5;
  cursor: default;
}

.rs-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 2px 4px 0;
  border-top: 1px solid var(--color-border-subtle);
  padding-top: 6px;
}
.rs-scope {
  margin-left: 0;
}
.rs-scope[aria-pressed='true'] {
  color: var(--color-text-primary);
  border-color: var(--color-accent-border, var(--color-border-default));
  background: var(--color-accent-bg-subtle, var(--color-control-bg));
}
.rs-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

@media (prefers-reduced-motion: reduce) {
  .rs-caret {
    transition: none;
  }
}
/* fix-touch-floors, lot 2 (G with B and S): the state line's verb and the
 * filter's cross wear the floor. A 20px verb's band reaches 12px past it:
 * at the panel's 6px seam Retry's band took the first option's top 2 px
 * and Clear filter's met the search field's edge. The seams part under a
 * coarse pointer (the J2 seam cell reads the option's top rows) */
@media (pointer: coarse) {
  .rs-pop {
    gap: var(--tor-space-4);
  }
}
</style>
