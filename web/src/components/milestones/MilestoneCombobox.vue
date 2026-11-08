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
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { MilestoneItem, TestRunMilestone } from '@/api/types'
import { assignRunMilestone, createMilestone, fetchMilestones } from './api'
import TorIcon from '@/components/TorIcon.vue'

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
const rootEl = ref<HTMLElement | null>(null)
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
    const e = err as { status?: number; message?: string }
    loadError.value =
      e?.status === 404
        ? 'The milestones API is not mounted on this server yet (route gap flagged for the server lane).'
        : (e?.message ?? 'Could not load milestones')
  } finally {
    loading.value = false
  }
}

async function toggle() {
  open.value = !open.value
  if (open.value) {
    cursor.value = 0
    query.value = ''
    void ensureLoaded()
    await nextTick()
    searchEl.value?.focus()
  }
}

function close() {
  open.value = false
  query.value = ''
}

function onDocClick(e: MouseEvent) {
  if (open.value && rootEl.value && !rootEl.value.contains(e.target as Node)) close()
}

onMounted(() => document.addEventListener('mousedown', onDocClick))
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocClick))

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
    // kind) — show guidance inline, keep the dropdown open
    const e = err as { message?: string; guidance?: string }
    actionError.value = e.guidance ? `${e.message} ${e.guidance}` : (e.message ?? 'Assignment failed')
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
  } else if (e.key === 'Escape') {
    e.preventDefault()
    close()
  }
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
    ref="rootEl"
    class="mst-combo"
    :class="{ compact }"
    data-testid="milestone-combobox"
  >
    <button
      type="button"
      class="mst-trigger"
      :aria-expanded="open"
      aria-haspopup="listbox"
      :title="milestone
        ? `milestone ${milestone.name} (assignment source: ${milestone.source})`
        : milestone === null
          ? 'no milestone: unassigned'
          : 'milestone unknown: this server does not report assignments yet'"
      data-testid="milestone-trigger"
      @click="toggle"
      @keydown.enter.prevent="toggle"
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

    <div
      v-if="open"
      class="mst-pop"
      role="listbox"
      aria-label="Milestone"
      data-testid="milestone-pop"
    >
      <input
        ref="searchEl"
        v-model="query"
        class="mst-search"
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
      >
        <li
          v-for="(opt, i) in options"
          :key="opt.kind + opt.id + opt.name"
        >
          <button
            type="button"
            class="mst-opt"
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
  gap: 6px;
  padding: 1px 8px;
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
.mst-trigger:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.mst-name {
  max-width: 22ch;
  overflow: hidden;
  text-overflow: ellipsis;
}
.mst-src {
  padding: 0 5px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-muted);
}
.mst-src.manual {
  color: var(--color-nav-item-text-active);
  border-color: var(--color-accent-border);
}
.mst-caret {
  color: var(--color-text-muted);
  flex: none;
}
.mst-pop {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  z-index: 30;
  min-width: 280px;
  max-width: min(360px, 90vw);
  padding: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, 8px);
  box-shadow: var(--tor-shadow-overlay);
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
.mst-search:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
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
  font-weight: 600;
  color: var(--color-nav-item-text-active);
}
.mst-opt:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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
.mst-note {
  margin: 0;
  padding: 4px 2px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.mst-note.bad {
  color: var(--color-status-failed-text);
}
</style>
