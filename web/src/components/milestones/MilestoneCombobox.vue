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
 */
import { computed, nextTick, ref, watch } from 'vue'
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
const cursor = ref(0) // highlighted option index
const searchEl = ref<HTMLInputElement | null>(null)
const listEl = ref<HTMLElement | null>(null)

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
 * listener is retired with it, L4). Opening is the combobox law:
 * reset the cursor + filter, load lazily, focus the search. */
async function onOpen(v: boolean) {
  open.value = v
  if (v) {
    cursor.value = 0
    query.value = ''
    void ensureLoaded()
    await nextTick()
    searchEl.value?.focus()
  } else {
    query.value = ''
  }
}

function close() {
  open.value = false
  query.value = ''
}

function moveCursor(delta: number) {
  const n = options.value.length
  if (!n) return
  cursor.value = (cursor.value + delta + n) % n
  const el = listEl.value?.children[cursor.value] as HTMLElement | undefined
  el?.scrollIntoView({ block: 'nearest' })
}

/** pre-select the current milestone's option when opening with an
 *  assignment (keyboard flows start at "where you are") */
watch(open, (v) => {
  if (v && props.milestone) {
    const i = options.value.findIndex((o) => o.kind === 'milestone' && o.id === props.milestone?.id)
    cursor.value = i >= 0 ? i : 0
  }
})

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

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    moveCursor(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    moveCursor(-1)
  } else if (e.key === 'Enter') {
    e.preventDefault()
    const opt = options.value[cursor.value]
    if (opt) void commit(opt)
  }
  // Escape is the layer stack's (§7.3's one owner — focus returns to
  // the trigger); the old local handler is retired with the engine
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
    <TorPopover
      :open="open"
      kind="dialog"
      label="Milestone"
      placement="bottom-start"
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
      >
        <input
          ref="searchEl"
          v-model="query"
          class="mst-search tor-ring-inset"
          type="text"
          placeholder="Filter or type a new name…"
          aria-label="Filter milestones or create one"
          data-testid="milestone-search"
          @keydown="onKeydown"
        >
        <p
          v-if="loading"
          class="mst-note"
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
          v-else-if="!options.length"
          class="mst-note"
        >
          No milestones yet: type a name below to create the first.
        </p>
        <ul
          v-else
          ref="listEl"
          class="mst-list"
          role="listbox"
          aria-label="Milestones"
        >
          <li
            v-for="(opt, i) in options"
            :key="opt.kind + opt.id + opt.name"
            role="presentation"
          >
            <button
              type="button"
              class="mst-opt tor-ring-inset"
              :class="{ cur: opt.kind === 'milestone' && milestone?.id === opt.id, hi: i === cursor }"
              role="option"
              :aria-selected="opt.kind === 'milestone' && milestone?.id === opt.id"
              :data-testid="`mst-opt-${opt.kind}`"
              :disabled="acting"
              @mouseenter="cursor = i"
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
