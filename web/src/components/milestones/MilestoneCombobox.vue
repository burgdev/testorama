<script setup lang="ts">
/**
 * MilestoneCombobox (add-analytics-foundations §4 item 3): the run
 * detail's milestone picker — pick / create / clear in one control,
 * with the assignment SOURCE badge (manual | source).
 *
 * Laws carried:
 *   - MANUAL ALWAYS WINS: any pick here writes source='manual'; the
 *     derivation engine never rewrites it (engine law).
 *   - CLEAR RE-DERIVES: clearing resets the pair so the current source
 *     rules may derive a fresh assignment (Opus law) — the UI shows
 *     "Unassigned" immediately and the parent refetches truth.
 *   - NEUTRAL-UNKNOWN: an ABSENT milestone block (undefined: the server
 *     detail does not carry the field) is NOT "Unassigned" — the run
 *     may well have a milestone we cannot see, so the trigger reads a
 *     neutral "Milestone" placeholder. Only an explicit null reads as
 *     Unassigned; assigning over a visible-unknown would rewrite truth.
 *   - LAZY: the milestone list loads on FIRST OPEN (never on mount — a
 *     report page without the combobox touched fires zero extra
 *     fetches; the journey zero-failed-fetches law holds).
 *   - DEGRADED: before the server mounts the milestone routes, the
 *     opened dropdown states that plainly (what happened + what to do),
 *     never a dead spinner.
 *   - THE PANEL IS A DIALOG OVER ITS LIST (fix-listbox-hosts-kind): it
 *     holds a field and notes, so the popover kind is `dialog` and the
 *     options' list is the one listbox; an option is its row's own
 *     button and a list item takes no role of its own (presentation).
 *   - THE KEYBOARD MODEL (fix-milestone-picker-keyboard-model; the run
 *     switcher's cursor law, the filter picker's and the grouping
 *     picker's combobox laws, the WAI-ARIA combobox pattern): THE FIELD
 *     HOLDS FOCUS, THE ARROWS WALK THE OPTIONS AND THE FIELD NAMES ITS
 *     CURSOR. Measured before it, on the tip, in Chromium at 1440 and
 *     at 390: every open called focus on the field and then on the
 *     engine's panel, so focus rested where no key of the picker acted;
 *     by Tab alone the reader stood on EVERY option in turn (eleven
 *     Tabs to leave a ten-row list); and an assigned run's first open
 *     put the cursor on the clear row, so an Enter on the field CLEARED
 *     the assignment. Each law's comment stands at its code.
 */
import { computed, nextTick, ref, useId, watch } from 'vue'
import type { MilestoneItem, TestRunMilestone } from '@/api/types'
import { assignRunMilestone, createMilestone, fetchMilestones } from './api'
import { errorLine } from '@/lib/errorText'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

const props = defineProps<{
  project: string
  testrunId: string
  /** the run's CURRENT assignment: an object = assigned; explicit
   *  null = known unassigned; ABSENT (undefined) = this server's
   *  detail does not carry the field — neutral unknown, no badge */
  milestone?: TestRunMilestone | null
  /** compact trigger for the report header row */
  compact?: boolean
}>()

const emit = defineEmits<{
  /** assignment changed server-side; payload '' = cleared (re-derived) */
  (e: 'assigned', milestoneId: string): void
}>()

const open = ref(false)
const query = ref('')
const loading = ref(false)
const loadError = ref('')
const rows = ref<MilestoneItem[]>([])
const acting = ref(false)
/** THE CURSOR BELONGS TO AN OPTION, NEVER TO A POSITION (the run
 *  switcher's law, fix-switcher-cursor-after-filter): the state is the
 *  option under the cursor, by key, or nowhere (null); the row's index,
 *  the fill, the selection and the descendant are all DERIVED from it,
 *  so none can name another option than the one held. Measured on the
 *  tip, an index as the state: after a search the cursor fell off the
 *  list in three of four cells (no fill, Enter quiet) and in the fourth
 *  rested on whichever row had taken its index. */
const cursorKey = ref<string | null>(null)
const searchEl = ref<HTMLInputElement | null>(null)
const listEl = ref<HTMLElement | null>(null)

/** per-instance ids (the engine's `panelId` shape): the unassigned runs
 *  lane mounts one picker per row, and a closing panel stays mounted
 *  through its 120ms exit fade beside the next picker's open one (two
 *  alike red axe's duplicate-id) */
const uid = useId()
const listboxId = `mst-${uid.replace(/[^a-zA-Z0-9-]/g, '')}-list`

/** assignable targets: kind=milestone, not archived (iterations are
 *  date-window entities; archived entities take no new runs) */
const assignable = computed(() => rows.value.filter((m) => m.kind === 'milestone' && m.status !== 'archived'))

const q = computed(() => query.value.trim().toLowerCase())

/** the option list: matched milestones (+ the unassigned clear + the
 *  create option). Options carry an action verb; the cursor moves over
 *  this array. */
interface Option {
  kind: 'milestone' | 'clear' | 'create'
  id: string
  name: string
  meta?: string
}

const options = computed<Option[]>(() => {
  const out: Option[] = assignable.value
    .filter((m) => !q.value || m.name.toLowerCase().includes(q.value))
    .map((m) => ({ kind: 'milestone', id: m.id, name: m.name, meta: m.status }))
  if (props.milestone && !q.value) out.unshift({ kind: 'clear', id: '', name: 'Unassigned', meta: 'clear (re-derives from source rules)' })
  const exact = assignable.value.some((m) => m.name.toLowerCase() === q.value)
  if (q.value && !exact) out.push({ kind: 'create', id: '', name: query.value.trim(), meta: 'create milestone + assign' })
  return out
})

/** an option's identity (the row's key too): its kind, its id and its
 *  name; the create option is a NEW option at every letter (its name is
 *  the typed one), so the cursor never rests on a name it no longer sees */
function optionKey(o: Option): string {
  return `${o.kind}:${o.id}:${o.name}`
}

/** a row's id: its option's key under the listbox's id (never an index:
 *  a screen reader's announcement stays on the option when the rows
 *  re-order under a search) */
function optionId(o: Option): string {
  return `${listboxId}-${optionKey(o).replace(/[^a-zA-Z0-9_-]/g, '-')}`
}

/** THE LISTBOX'S EXISTENCE is this ONE computed, the template's own
 *  condition (the notes stand while it is false, the list while it is
 *  true): the settle, the arrows, the descendant and aria-expanded all
 *  read it, so no two of them can disagree. A listbox stands under the
 *  panel exactly while the list is not loading, shows no error and holds
 *  an option. */
const listboxShown = computed(() => !loading.value && !loadError.value && options.value.length > 0)

/** LISTED means RENDERED under the listbox of the OPEN panel (the run
 *  switcher's `settleCursor`: with no rows the cursor rests nowhere).
 *  The template renders the listbox in its last branch alone: while the
 *  list loads, and on its error, `options` still holds an assigned run's
 *  clear option or a typed name's create option with NO row under the
 *  panel, and there the cursor rests nowhere, the arrows and Enter are
 *  quiet, and the settle runs when the listbox appears. (Measured on the
 *  tip, a cursor bound to the options alone: ArrowDown in an assigned
 *  run's first load rested it on the unrendered clear option, and Enter
 *  CLEARED the assignment.) The panel closed lists nothing: the open
 *  hands the cursor its home afresh (the rows cached, at once). */
const listed = computed<Option[]>(() => (open.value && listboxShown.value ? options.value : []))

/** the cursor's row, derived: nowhere unless its option is listed */
const cursorIndex = computed(() => (cursorKey.value === null ? -1 : listed.value.findIndex((o) => optionKey(o) === cursorKey.value)))
const cursorOption = computed<Option | null>(() => (cursorIndex.value >= 0 ? (listed.value[cursorIndex.value] ?? null) : null))
/** the descendant: the cursor's option's id exactly while the cursor
 *  rests on an option, ABSENT while it rests nowhere (a reference to
 *  nothing reds axe's aria-valid-attr-value, critical) */
const activeDescendant = computed(() => (cursorOption.value ? optionId(cursorOption.value) : undefined))

async function ensureLoaded() {
  if (rows.value.length || loading.value) return
  loading.value = true
  loadError.value = ''
  try {
    rows.value = await fetchMilestones(props.project, { includeArchived: true })
  } catch (err) {
    const e = err as { status?: number }
    loadError.value =
      e?.status === 404
        ? 'The milestones API is not mounted on this server yet (route gap flagged for the server lane).'
        : errorLine(err, 'Could not load milestones')
  } finally {
    loading.value = false
  }
}

/** the popover's v-model (S5, §3.6: TorPopover owns anchoring,
 * outside-close, Esc and the focus return — the document mousedown
 * listener is retired with it, L4): the open resets the search and
 * loads lazily. The cursor is the settle's (below): the closed panel
 * lists nothing, so the open's first flush hands it its home. THE
 * LANDING IS THE WATCHER'S, not this handler's. */
function onOpen(v: boolean) {
  open.value = v
  if (v) void ensureLoaded()
  query.value = ''
}

/** THE OPEN LANDS ON THE FILTER FIELD (the house shape: the grouping
 *  picker, the filter picker and the run switcher land from a watcher on
 *  the open). THE ORDER, read against TorPopover's `openNow`: the engine
 *  emits `update:open` and THEN queues its own K2 call (`nextTick(() =>
 *  panel.focus())`; since fix-popover-engine-retake `nextTick(focusPanelInPlace)`,
 *  the panel focused with `preventScroll`) on the flush promise; this
 *  watcher's callback runs INSIDE the flush and chains its own call on that
 *  same promise,
 *  second: the panel first, the field after it. A focus call awaited
 *  INSIDE the `update:open` handler is chained FIRST and undone by the
 *  engine's (the tip, measured: every open rested focus on the panel,
 *  where no key of the picker acted). The engine does not move: K2 moves
 *  focus INTO the panel, and where in the panel is the host's. */
watch(open, async (v) => {
  if (!v) return
  await nextTick()
  if (open.value) searchEl.value?.focus()
})

function close() {
  open.value = false
  query.value = ''
}

/** HOME: the run's own row, the option of its current assignment where
 *  listed; a run that shows no assignment, or one whose milestone is not
 *  listed (archived), has none (the tip's home was the first row:
 *  measured, an Enter at an assigned run's first open cleared it, and at
 *  an unassigned run's open assigned the newest milestone) */
function home(list: Option[]): Option | undefined {
  const cur = props.milestone
  if (!cur) return undefined
  return list.find((o) => o.kind === 'milestone' && o.id === cur.id)
}

/** THE CURSOR's LAW on a change of the listed options (the run
 *  switcher's `settleCursor`): the cursor stays on its option wherever
 *  that one is still listed, at its new place; else, under a search, on
 *  the first milestone matched and, with none, on the create option;
 *  else, at rest, on the run's own row and, where the run has none,
 *  nowhere. A search never rests the cursor on the clear option by its
 *  own hand. The watcher fires on every change of the LISTED options,
 *  the lazy answer landing and the listbox appearing among them, and on
 *  the open itself (the closed panel lists nothing): so a cached open
 *  hands the cursor its home at once. */
function settleCursor() {
  const list = listed.value
  if (cursorKey.value !== null && list.some((o) => optionKey(o) === cursorKey.value)) return
  let next: Option | undefined
  if (q.value) {
    next = list.find((o) => o.kind === 'milestone') ?? list.find((o) => o.kind === 'create')
  } else {
    next = home(list)
  }
  cursorKey.value = next ? optionKey(next) : null
}

// THE CURSOR's ROW IS SEEN WHEREVER THE CURSOR SETTLES (openspec design-system, the requirement ADDED by
// fix-house-picker-models-2): the scroll hangs on the settle's watcher (the listed rows' change) and the arrows' move,
// NEVER on a watcher over the cursor's state (the hover writes it and must not scroll); it runs AFTER the rows
// render (a tick past the flush: jsdom and the lazy answer alike), `block: 'nearest'` so nothing jumps, both page
// axes left alone.
// The scroll runs when the answer LANDS (`listed`:
// the rows exist once the flush has rendered them), never in the open's watcher (hazard 4 of
// the change's design). Measured on the tip: the run's own row 163 px (1440) and 332 px (390)
// under the fold at each open, lazy and cached.
watch(listed, () => {
  settleCursor()
  void nextTick(scrollCursorIntoView)
})

/** the cursor's row scrolled into view on the settle (the arrows keep their own call) */
function scrollCursorIntoView(): void {
  if (cursorIndex.value >= 0) scrollRowIntoView(cursorIndex.value)
}

const actionError = ref('')

async function commit(opt: Option) {
  if (acting.value) return
  actionError.value = ''
  acting.value = true
  try {
    if (opt.kind === 'clear') {
      await assignRunMilestone(props.project, props.testrunId, '')
      close()
      emit('assigned', '')
    } else if (opt.kind === 'create') {
      const created = await createMilestone(props.project, { name: opt.name })
      // the create DID land server-side: cache it now, so an assign
      // failure leaves the milestone pickable — a retry hits the
      // milestone option instead of re-creating (duplicate 409)
      rows.value = [...rows.value.filter((m) => m.id !== created.id), created]
      await assignRunMilestone(props.project, props.testrunId, created.id)
      close()
      emit('assigned', created.id)
    } else {
      await assignRunMilestone(props.project, props.testrunId, opt.id)
      close()
      emit('assigned', opt.id)
    }
  } catch (err) {
    // 409s carry the way out (archived target, cross-project, iteration
    // kind) — the shared join shows message + guidance inline, keeps the
    // dropdown open
    actionError.value = errorLine(err)
  } finally {
    acting.value = false
  }
}

/** THE ARROWS walk every LISTED option and wrap; from nowhere ArrowDown
 *  takes the first and ArrowUp the last (the run switcher's and the
 *  WAI-ARIA combobox's shape, the house's one shape; the grouping and
 *  filter pickers take both arrows from nowhere to their first row, which
 *  is no split any reachable state shows: every nowhere their settle
 *  reaches lists one row or none, first and last the same (openspec
 *  fix-house-picker-models-2, design 2)). With no listbox under the
 *  panel (a load, its error) both are
 *  quiet. The clear and the create options are reached by this walk
 *  alone. */
function moveCursor(delta: 1 | -1) {
  const list = listed.value
  const n = list.length
  if (!n) return
  const at = cursorIndex.value
  const to = at < 0 ? (delta > 0 ? 0 : n - 1) : (at + delta + n) % n
  const opt = list[to]
  if (!opt) return
  cursorKey.value = optionKey(opt)
  scrollRowIntoView(to)
}

/** the cursor's row scrolled into view (the list's own item at the
 *  cursor's index: the rows are the listed options, in order) */
function scrollRowIntoView(index: number) {
  const el = listEl.value?.children[index] as HTMLElement | undefined
  if (el && typeof el.scrollIntoView === 'function') el.scrollIntoView({ block: 'nearest' })
}

/** the combobox keys ride the field, which holds focus (the landing's
 *  law). Tab and Escape stay the engine's: unswallowed here, they bubble
 *  to the panel's own handler (K3 closes at the field, the panel's one
 *  tabbable control). */
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    moveCursor(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    moveCursor(-1)
  } else if (e.key === 'Enter') {
    e.preventDefault()
    // A REPEATED keydown commits nothing: Enter held from the trigger's
    // own activation repeats onto the field the landing just focused
    // (measured on the tip: the keydown with `repeat` set committed the
    // row under the cursor). The guard reads Enter ALONE and never the
    // top of this handler: set there it would kill the arrows' own
    // repeat, the held-arrow walk.
    if (e.repeat) return
    const opt = cursorOption.value
    // Enter commits the cursor's option and is quiet nowhere: after a
    // failed load alike, where the tip committed an option by index
    // with no row under the panel
    if (opt) void commit(opt)
  }
}

/** THE PRESS (the keyboard model's sixth law): a pointer press on the
 *  picker's content but the field keeps the field's focus. The default
 *  of a mousedown is the focus move: onto the list's scroller (the gap
 *  between two rows is its box) or onto the engine's panel (the nearest
 *  focusable ancestor of a note or of the content's own padding), where
 *  no key of the picker acts (measured on the tip). The content root's
 *  own press cancels it; the field's own press keeps it (the caret, the
 *  selection); a row's click still fires and commits. The engine panel's
 *  own 12px padding round this content is the engine's, untouched: a
 *  press there rests focus on the panel, and one Tab returns to the
 *  field. */
function onContentMousedown(e: MouseEvent) {
  if (e.target === searchEl.value) return
  e.preventDefault()
}

/** the trigger label: the milestone name when assigned; explicit
 *  null = known unassigned; an ABSENT block (undefined) = neutral
 *  "Milestone" — never claim "Unassigned" for a run whose assignment
 *  we cannot see */
const label = computed(() =>
  props.milestone ? props.milestone.name : props.milestone === null ? 'Unassigned' : 'Milestone',
)
</script>

<template>
  <span
    class="mst-combo"
    :class="{ compact }"
    data-testid="milestone-combobox"
  >
    <!-- THE HOST passes the engine's shift AND gives its panel a STABLE
         width (fix-phone-tier-report-and-picker-defects, item 5; the
         design-system mobile panel widths law: "the prop is the host's to
         pass"): at 390 the panel hung 32px past the right edge ([72, 422])
         and widened the page to 422 on three report surfaces. The engine
         measures ONCE, at the card's first placed frame, and never again:
         content-sized, this card was 306 wide at that frame (its rows land
         a fetch later) and grew to 350 by the next — the shift read an
         inside box and the growth overhung (measured frame by frame: 306 at
         70ms, 350 at 88ms, the wrapper's translate empty throughout). The
         width it settles at today at every tier with the seed, 350, given
         here, makes the one measure read the box the card keeps; the shift
         then brings it to [32, 382], the page 390. (An engine that measures
         again on a card's growth is the engine's own question: returned.) -->
    <TorPopover
      :open="open"
      kind="dialog"
      label="Milestone"
      placement="bottom-start"
      :width="350"
      shift-into-view
      @update:open="onOpen"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          type="button"
          class="mst-trigger tor-hit"
          :title="milestone
            ? `milestone ${milestone.name} (assignment source: ${milestone.source})`
            : milestone === null
              ? 'no milestone: unassigned'
              : 'milestone unknown: this server does not report assignments yet'"
          data-testid="milestone-trigger"
        >
          <TorIcon
            name="tag"
            :size="12"
          />
          <span class="mst-name">{{ label }}</span>
          <!-- the source badge: manual = operator truth (always wins),
               source = rule-derived (Re-derive may rewrite it) -->
          <span
            v-if="milestone"
            class="mst-src"
            :class="milestone.source"
            :title="milestone.source === 'manual'
              ? 'assigned manually: derivation never rewrites it'
              : 'derived from a source rule: Re-derive may rewrite it'"
          >{{ milestone.source }}</span>
          <TorIcon
            class="mst-caret"
            name="chevron-down"
            :size="12"
          />
        </button>
      </template>
      <div
        class="mst-pop"
        data-testid="milestone-pop"
        @mousedown="onContentMousedown"
      >
        <!-- THE FIELD IS THE COMBOBOX THAT NAMES ITS CURSOR: the role, the
             autocomplete, the listbox it controls (kept while the listbox
             is away: under aria-expanded false the reference passes axe),
             aria-expanded by the LISTBOX's EXISTENCE and the descendant by
             the cursor (absent nowhere: a reference to nothing reds axe
             critical). The accessible name stays. -->
        <input
          ref="searchEl"
          v-model="query"
          class="mst-search tor-ring-inset"
          type="text"
          role="combobox"
          aria-autocomplete="list"
          placeholder="Filter or type a new name…"
          aria-label="Filter milestones or create one"
          data-testid="milestone-search"
          :aria-controls="listboxId"
          :aria-expanded="listboxShown"
          :aria-activedescendant="activeDescendant"
          @keydown="onKeydown"
        >
        <!-- THE LISTBOX'S EXISTENCE is `listboxShown`, this chain's own
             condition: the notes stand while no listbox does, the list
             while one does (no two readers can disagree) -->
        <template v-if="!listboxShown">
          <p
            v-if="loading"
            class="mst-note"
            aria-busy="true"
          >
            Loading milestones…
          </p>
          <p
            v-else-if="loadError"
            class="mst-note bad"
            role="alert"
            data-testid="milestone-load-error"
          >
            {{ loadError }}
          </p>
          <p
            v-else
            class="mst-note"
          >
            No milestones yet: type a name below to create the first.
          </p>
        </template>
        <ul
          v-else
          :id="listboxId"
          ref="listEl"
          class="mst-list"
          role="listbox"
          aria-label="Milestones"
        >
          <li
            v-for="(opt, i) in options"
            :key="optionKey(opt)"
            role="presentation"
          >
            <!-- THE OPTIONS ARE NO TAB STOPS: each row keeps its button
                 and takes tabindex -1 and an id; the field is the panel's
                 one tabbable control, so Tab from it is the engine's K3.
                 The cursor's option is the listbox's ONE aria-selected
                 option (the pick is told by the trigger's name and the
                 current row's own style); the hover moves the cursor. -->
            <!-- THE ROW CARRIES ITS WHOLE NAME IN TITLE (fix-narrow-tier-
                 overflow, item 2): `.mst-opt-name` is ellipsized and the row
                 took no title (a 97-character name showed 236 of 614px at
                 1440 and at 390): the house's pattern for an ellipsis (the
                 trigger's own title, the table's name cell, the id's full
                 id). The milestone rows alone: the create and clear rows
                 carry none (their text is the reader's typed name or
                 "Unassigned": never cut). The accessible name is already the
                 row's text; the title serves the sighted pointer -->
            <button
              :id="optionId(opt)"
              type="button"
              class="mst-opt tor-ring-inset"
              :class="{ cur: opt.kind === 'milestone' && milestone?.id === opt.id, hi: i === cursorIndex }"
              role="option"
              :aria-selected="i === cursorIndex"
              :tabindex="-1"
              :title="opt.kind === 'milestone' ? opt.name : undefined"
              :data-testid="`mst-opt-${opt.kind}`"
              :disabled="acting"
              @mouseenter="cursorKey = optionKey(opt)"
              @click="commit(opt)"
            >
              <TorIcon
                :name="opt.kind === 'clear' ? 'x' : opt.kind === 'create' ? 'plus' : 'tag'"
                :size="12"
              />
              <span class="mst-opt-name">{{ opt.name }}</span>
              <span class="mst-opt-meta">{{ opt.meta }}</span>
            </button>
          </li>
        </ul>
        <p
          v-if="actionError"
          class="mst-note bad"
          role="alert"
          data-testid="milestone-action-error"
        >
          {{ actionError }}
        </p>
      </div>
    </TorPopover>
  </span>
</template>

<style scoped>
.mst-combo {
  position: relative;
  display: inline-flex;
}
.mst-trigger {
  display: inline-flex;
  align-items: center;
  /* the trigger's gap and inline padding read the same tokens the
   * compact frame is composed of (tokens.css
   * --tor-milestone-compact-frame): the frame and its boxes cannot
   * drift apart (fix-web-followups, design 2) */
  gap: var(--tor-space-1-5);
  padding: 1px var(--tor-space-2);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  color: var(--color-text-secondary);
  background: var(--color-bg-primary);
  border: 1px solid var(--tor-chip-border);
  cursor: pointer;
  white-space: nowrap;
}
.mst-trigger:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.mst-name {
  max-width: 22ch;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* THE SOURCE BADGE IS THE TOKEN'S WIDTH (fix-web-followups, design 2;
 * the ui/ owner's ruling: a token in the design system): border-box,
 * its word centred — the compact frame's calc() counts exactly this
 * box (--tor-milestone-badge-w, sized for the wider word on both type
 * scales the control renders at), so a wider word can never wrap the
 * run id. */
.mst-src {
  box-sizing: border-box;
  width: var(--tor-milestone-badge-w);
  padding: 0;
  text-align: center;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.mst-src.manual {
  color: var(--color-nav-item-text-active);
  border-color: var(--color-accent-border);
}
.mst-caret {
  color: var(--color-text-muted);
  flex: none;
}
/* THE COMPACT FORM'S NAME YIELDS (fix-report-anatomy, design 5 RULING E1;
 * the master's zone grant: these are the compact class's FIRST rules, and
 * only the report's sub row passes `compact`). The run id joins that row
 * on ONE line and the head's height stays equal, so the name gives up
 * width before the row wraps, ellipsized, its full name in the trigger's
 * title. MECHANISM: in a wrapping flex row a line breaks on each item's
 * max-content, so an ellipsis alone never yields before the break; the
 * root is COMPUTED for the break at its frame plus the floor (the basis)
 * and grows back to its natural width (max-width: max-content), its
 * trigger and name free to shrink. THE FRAME IS A TOKEN
 * (fix-web-followups, design 2): --tor-milestone-compact-frame
 * (tokens.css) is the control's own boxes around the name, composed
 * from the ladders — two 1 px borders, two 8 px paddings, the tag glyph
 * 12 and its gap 6, the source badge (--tor-milestone-badge-w) and its
 * gap 6, the caret 12 and its gap 6 — never a value measured here. The
 * floor is ONE name width at every width: the smaller of the measured
 * pair, taken after the WIDEST verdict chip (the chip's width follows
 * its word: failed 52, passed and broken 60, skipped 64, unknown 72,
 * no-results 78). The real id is 80 px at every width, so at 1440 the
 * row leaves 342 - 78 - 16 - 80 - frame px, of which the floor is the
 * measured name width (the frame's reportHeadSubRow pin holds the sum
 * at or under 342; a badge token that grows takes the excess off the
 * floor). Measured with the "failed" chip alone the floor was 85 and
 * the id added a line on every other verdict; a smaller basis costs
 * nothing on the narrower chips, the control still GROWS to the line's
 * leftover (flex-grow, max-width: max-content). */
.mst-combo.compact {
  --mst-compact-floor: 56px;
  flex: 1 1 calc(var(--tor-milestone-compact-frame) + var(--mst-compact-floor));
  min-width: 0;
  max-width: max-content;
}
.mst-combo.compact .mst-trigger {
  min-width: 0;
  max-width: 100%;
}
.mst-combo.compact .mst-name {
  min-width: 0;
}
/* the panel CONTENT (S5: TorPopover owns the surface — anchoring,
 * overlay bg/border/radius/shadow, the enter/exit motion); the list
 * box keeps its width floor + the column stack */
.mst-pop {
  min-width: 280px;
  max-width: min(360px, 90vw);
  padding: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.mst-search {
  width: 100%;
  padding: 4px 8px;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
}
.mst-list {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 264px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.mst-opt {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 5px 8px;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  color: var(--color-text-primary);
  background: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.mst-opt.hi {
  background: var(--color-control-bg-hover);
}
.mst-opt.cur .mst-opt-name {
  font-weight: 500;
  color: var(--color-nav-item-text-active);
}
.mst-opt-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mst-opt-meta {
  flex: none;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
/* fix-l21-muted-words-on-class-fills: the cursor's option meta reads the
 * SECONDARY text tier: the muted-on-fill law (L21) applied at a site its
 * landed scanner cannot see (the cursor's row is bound in :class, beyond the
 * template arm). On the hover fill over the panel's overlay the muted tier
 * reads 3.67:1 in the dark theme and 4.74:1 in the light; the secondary tier
 * reads 4.56:1 dark and 6.37:1 light (the contrast gate's measures). The
 * higher specificity wins whatever the order */
.mst-opt.hi .mst-opt-meta {
  color: var(--color-text-secondary);
}
.mst-note {
  margin: 0;
  padding: 4px 2px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.mst-note.bad {
  color: var(--color-intent-danger-text);
}
</style>
