<script setup lang="ts">
/**
 * MilestonesTable (add-analytics-foundations §4 item 1): the milestones
 * list — name/status/verdict/readiness/dates rows with the census
 * expand (ListMilestoneCases + aliases), status transitions (409-aware,
 * consequence-first), inline rename (the old name keeps resolving as an
 * alias), merge-into, and delete (refuses while runs are assigned).
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import type { MilestoneCaseItem, MilestoneItem } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { absTime, relTime } from '@/lib/format'
import { shortRunId } from '@/lib/runIdentity'
import { useScrollFades } from '@/composables/useScrollFades'
import TorIcon from '@/components/TorIcon.vue'
import StatusChip from '@/components/StatusChip.vue'
import { deleteMilestone, fetchMilestone, fetchMilestoneCases, mergeMilestones, patchMilestone } from './api'
import { readinessOf, readinessSummary, transitionsOf, verdictBadge, verdictFrozen } from './milestones'
import { failText } from '@/lib/errorText'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'

const props = defineProps<{ project: string; milestones: MilestoneItem[] }>()
const emit = defineEmits<{ (e: 'changed'): void }>()

const toast = useToastStore()

// ── the scroll-fade scroller (fable Block 0 R5, §2.3): narrow/compact
// scrolls the table inside [data-scroll] with edge fades (only while
// an edge holds more) and pins the MILESTONE name — the identity
// column (§2.6) — so a row stays nameable mid-scroll. The scroller
// carries contain: paint (the wide-table leak law, see the CSS); that
// is why the row menu below TELEPORTS: paint containment would clip a
// last-row menu at the table's bottom edge.
const scrollEl = ref<HTMLElement | null>(null)
const tableFade = useScrollFades(scrollEl)

// ── census expand (one open row at a time) ────────────────────────────────

const expandedId = ref('')
const cases = ref<MilestoneCaseItem[]>([])
const casesStatus = ref('')
const casesLoading = ref(false)
const aliases = ref<string[]>([])

async function toggleExpand(m: MilestoneItem) {
  if (expandedId.value === m.id) {
    expandedId.value = ''
    return
  }
  expandedId.value = m.id
  cases.value = []
  casesStatus.value = ''
  aliases.value = []
  casesLoading.value = true
  try {
    const [env, detail] = await Promise.all([
      fetchMilestoneCases(props.project, m.id, { limit: 50 }),
      fetchMilestone(props.project, m.id).catch(() => null),
    ])
    if (expandedId.value !== m.id) return
    cases.value = env.data ?? []
    aliases.value = detail?.aliases ?? []
  } catch (err) {
    if (expandedId.value === m.id) toast.error(failText('Census did not load', err))
  } finally {
    casesLoading.value = false
  }
}

async function filterCases(m: MilestoneItem, status: string) {
  casesStatus.value = status
  casesLoading.value = true
  try {
    const env = await fetchMilestoneCases(props.project, m.id, { status: status || undefined, limit: 50 })
    cases.value = env.data ?? []
  } catch (err) {
    toast.error(failText('Census did not load', err))
  } finally {
    casesLoading.value = false
  }
}

// ── rename (inline; the old name becomes an alias) ────────────────────────

const renamingId = ref('')
const renameDraft = ref('')
/** the rename input's el (a v-for template ref: an ARRAY when the
 * conditional input renders inside the looped row — normalized on
 * read so the focus call works in both shapes) */
const renameInput = ref<HTMLInputElement | HTMLInputElement[] | null>(null)
const renameEl = (): HTMLInputElement | null => {
  const v = renameInput.value
  return Array.isArray(v) ? (v[0] ?? null) : v
}

function startRename(m: MilestoneItem) {
  renamingId.value = m.id
  renameDraft.value = m.name
  renameSettled.value = false
  menuFor.value = ''
  void nextTick(() => renameEl()?.focus())
}

/** settled = committed (Enter) or cancelled (Esc): set BEFORE the
 *  input unmounts so the blur Chrome then fires cannot re-commit —
 *  without the guard Esc could still rename (blur commits the draft)
 *  and Enter could double-PATCH */
const renameSettled = ref(false)

function cancelRename() {
  renameSettled.value = true
  renamingId.value = ''
}

async function commitRename(m: MilestoneItem) {
  if (renameSettled.value) return
  renameSettled.value = true
  const name = renameDraft.value.trim()
  renamingId.value = ''
  if (!name || name === m.name) return
  try {
    await patchMilestone(props.project, m.id, { name })
    toast.success(`Renamed to "${name}": the old name keeps resolving as its alias`)
    emit('changed')
  } catch (err) {
    toast.error(failText('Not renamed', err))
  }
}

// ── status transitions (consequence-first; 409-aware) ────────────────────

const actingId = ref('')

// ux-overhaul F4: the house T2 inline confirm — the menu item arms the
// strip under the row (consequence-first), the strip's verb fires it
const confirming = ref<
  | { kind: 'transition'; m: MilestoneItem; to: string; label: string; hint: string }
  | { kind: 'delete'; m: MilestoneItem }
  | { kind: 'merge'; m: MilestoneItem }
  | null
>(null)

function armTransition(m: MilestoneItem, to: string, label: string, hint: string) {
  confirming.value = { kind: 'transition', m, to, label, hint }
  menuFor.value = ''
}

function armDelete(m: MilestoneItem) {
  confirming.value = { kind: 'delete', m }
  menuFor.value = ''
}

// fix-round MUST 3 (the ConsequenceStrip cancel class): the armed
// strips unmount their triggers — the row menu closes when a strip
// arms (transition/delete), and the picker's Merge/Cancel buttons
// v-if away for the merge strip — so a cancel dropped focus on <body>.
// Capture the triggers by ref and hand focus back after the strip
// unmounts (the row's ⋮ menu for transitions/delete, the picker's
// Merge for the merge strip)
const rowMenuBtns = new Map<string, HTMLButtonElement>()
function setMenuBtn(id: string) {
  return (el: unknown) => {
    if (el) rowMenuBtns.set(id, el as HTMLButtonElement)
    else rowMenuBtns.delete(id)
  }
}
const mergeBtns = new Map<string, HTMLButtonElement>()
function setMergeBtn(id: string) {
  return (el: unknown) => {
    if (el) mergeBtns.set(id, el as HTMLButtonElement)
    else mergeBtns.delete(id)
  }
}
function cancelRowConfirm(id: string) {
  confirming.value = null
  void nextTick(() => rowMenuBtns.get(id)?.focus())
}
function cancelMerge(id: string) {
  confirming.value = null
  void nextTick(() => mergeBtns.get(id)?.focus())
}

async function transition(m: MilestoneItem, to: string) {
  actingId.value = m.id
  confirming.value = null
  menuFor.value = ''
  try {
    await patchMilestone(props.project, m.id, { status: to as MilestoneItem['status'] })
    toast.success(
      to === 'released' || to === 'archived'
        ? `${m.name} ${to === 'released' ? 'released: census and verdict frozen' : 'archived'}`
        : `${m.name} is ${to} again: the live case fill and verdict resumed`,
    )
    emit('changed')
  } catch (err) {
    toast.error(failText(`${m.name} not ${to === 'open' ? 'reopened' : to}`, err))
  } finally {
    actingId.value = ''
  }
}

// ── the row menu ──────────────────────────────────────────────────────────

const menuFor = ref('')
/** the teleported menu's viewport coords (fixed; set from the trigger
 *  at open — scroll closes the menu instead of letting it detach) */
const menuStyle = ref<Record<string, string>>({})
/** the teleported menu element (refs bind through Teleport; a
 *  FUNCTION ref — a string ref inside the v-for collects an array,
 *  the renameInput lesson two screens up) */
const menuEl = ref<HTMLElement | null>(null)
function setMenuEl(el: unknown) {
  menuEl.value = el instanceof HTMLElement ? el : null
}

function toggleMenu(id: string) {
  if (menuFor.value === id) {
    menuFor.value = ''
    return
  }
  menuFor.value = id
  void nextTick(() => {
    positionMenu()
    // the popover law: opening a menu moves focus INTO it (the menu
    // lives at body level — far from the trigger in tab order), so
    // Escape/arrows work where the user actually is. preventScroll:
    // the browser's focus-scroll would trip the scroll-closer below
    // and slam the menu shut the instant it opens
    menuEl.value?.querySelector<HTMLElement>('button.menu-item:not(:disabled)')?.focus({ preventScroll: true })
  })
}

/** close + hand focus back to the ⋮ (§2.6) */
function closeRowMenu() {
  const id = menuFor.value
  menuFor.value = ''
  if (id) rowMenuBtns.get(id)?.focus()
}

function positionMenu() {
  const btn = rowMenuBtns.get(menuFor.value)
  if (!btn) return
  const r = btn.getBoundingClientRect()
  // right-aligned under the ⋮ (fixed positioning: the menu floats at
  // the viewport, body-level — safe above every contained scroller)
  menuStyle.value = {
    top: `${Math.round(r.bottom) + 4}px`,
    right: `${Math.round(window.innerWidth - r.right)}px`,
  }
}

/** ANY scroll (the pane, the table scroller, the page) either
 *  REPOSITIONS the menu under its ⋮ (the row is still on screen — the
 *  menu tracks it like a sticky popover) or closes it (the anchor
 *  left the viewport). A plain close-on-scroll would also eat the
 *  browser's queued scroll event that lands right after the opening
 *  click (measured: .tscroll fires its scroll event 1ms AFTER the
 *  click that opened the menu). */
function onAnyScroll() {
  const open = menuFor.value
  const btn = open ? rowMenuBtns.get(open) : undefined
  if (!open || !btn) return
  const r = btn.getBoundingClientRect()
  if (r.bottom < 0 || r.top > window.innerHeight || r.right < 0 || r.left > window.innerWidth) {
    menuFor.value = ''
  } else {
    positionMenu()
  }
}

/** a pointerdown outside the trigger and the menu closes (the popover
 *  law — the same one ToolbarMore ships) */
function onDocPointerdown(e: PointerEvent) {
  const open = menuFor.value
  if (!open) return
  const btn = rowMenuBtns.get(open)
  const t = e.target as Node
  if (btn?.contains(t) || menuEl.value?.contains(t)) return
  menuFor.value = ''
}

watch(menuFor, (v) => {
  if (v) {
    window.addEventListener('scroll', onAnyScroll, true)
    document.addEventListener('pointerdown', onDocPointerdown)
  } else {
    window.removeEventListener('scroll', onAnyScroll, true)
    document.removeEventListener('pointerdown', onDocPointerdown)
  }
})
onBeforeUnmount(() => {
  window.removeEventListener('scroll', onAnyScroll, true)
  document.removeEventListener('pointerdown', onDocPointerdown)
})

function onMenuKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') closeRowMenu()
}

// ── merge (into a target; old name keeps resolving) ───────────────────────

const mergingId = ref('')
const mergeTarget = ref('')

const mergeTargets = computed(() =>
  props.milestones
    .filter((m) => m.id !== mergingId.value && m.status !== 'archived')
    .map((m) => ({ label: `${m.name} (${m.status})`, value: m.id })),
)

function startMerge(m: MilestoneItem) {
  mergingId.value = m.id
  mergeTarget.value = ''
  menuFor.value = ''
}

/** the merge strip's consequence sentence (names the chosen target) */
function mergeCopy(m: MilestoneItem): string {
  const target = props.milestones.find((x) => x.id === mergeTarget.value)
  return `Every run, alias and defect stamp moves into ${target?.name ?? mergeTarget.value}; ${m.name} keeps resolving as its alias.`
}

async function commitMerge(m: MilestoneItem) {
  const into = mergeTarget.value
  if (!into || actingId.value) return
  // confirm BEFORE closing the picker (ux-overhaul F4: the inline strip,
  // never window.confirm): a cancel keeps the picker and the chosen
  // target on screen (nothing is lost to a closed dialog)
  confirming.value = { kind: 'merge', m }
}

/** the strip's verb: fires the merge (the armed strip above proved intent) */
async function fireMerge(m: MilestoneItem) {
  const into = mergeTarget.value
  if (!into || actingId.value) return
  const target = props.milestones.find((x) => x.id === into)
  confirming.value = null
  mergingId.value = ''
  actingId.value = m.id
  try {
    await mergeMilestones(props.project, m.id, into)
    toast.success(`Merged ${m.name} into ${target?.name ?? into}`)
    emit('changed')
  } catch (err) {
    toast.error(failText('Not merged', err))
  } finally {
    actingId.value = ''
    mergeTarget.value = ''
  }
}

// ── delete (refuses while runs are assigned — 409) ────────────────────────

async function remove(m: MilestoneItem) {
  actingId.value = m.id
  confirming.value = null
  menuFor.value = ''
  try {
    await deleteMilestone(props.project, m.id)
    toast.success(`${m.name} deleted`)
    emit('changed')
  } catch (err) {
    toast.error(failText('Not deleted', err))
  } finally {
    actingId.value = ''
  }
}

// ── display helpers ───────────────────────────────────────────────────────

function runsHref(m: MilestoneItem): string {
  return `/projects/${encodeURIComponent(props.project)}/testruns?filter=${encodeURIComponent(`milestone=="${m.name}"`)}`
}

function dateLine(m: MilestoneItem): string {
  if (m.releasedAt) return `released ${relTime(m.releasedAt)}`
  if (m.startsAt && m.endsAt) return `${absTime(m.startsAt).slice(0, 10)} → ${absTime(m.endsAt).slice(0, 10)}`
  if (m.startsAt) return `from ${absTime(m.startsAt).slice(0, 10)}`
  if (m.endsAt) return `until ${absTime(m.endsAt).slice(0, 10)}`
  return `created ${relTime(m.createdAt)}`
}

const expandedRow = computed(() => props.milestones.find((m) => m.id === expandedId.value) ?? null)
</script>

<template>
  <div
    class="tbl-wrap"
    data-testid="milestones-table"
    :data-fade="tableFade === 'start' || tableFade === 'middle' ? 'right' : undefined"
  >
    <div
      ref="scrollEl"
      class="tscroll"
      :data-scroll="tableFade"
    >
      <table class="tbl">
        <!-- B1B-05 (fix-b1b-musts): NO header over an empty body — the
             6-column thead overhung the edge at 390 with nothing to
             scroll under it; the empty paragraph in MilestonesView is
             the state. The thead returns with the first row. -->
        <thead v-if="milestones.length">
          <tr>
            <th><span class="tor-sr">Expand</span></th>
            <th class="pin pin-1 pin-last">
              Milestone
            </th>
            <th>Status</th>
            <th>Verdict</th>
            <th>Readiness</th>
            <th class="tor-nums">
              Runs
            </th>
            <th class="tor-nums">
              Open defects
            </th>
            <th>Dates</th>
            <th><span class="tor-sr">Actions</span></th>
          </tr>
        </thead>
        <tbody>
          <template
            v-for="m in milestones"
            :key="m.id"
          >
            <tr
              :class="{ dim: m.status === 'archived', busy: actingId === m.id }"
              :data-testid="`milestone-row-${m.name}`"
            >
              <td class="exp">
                <button
                  type="button"
                  class="iconbtn"
                  :aria-expanded="expandedId === m.id"
                  :aria-label="`Readiness census for ${m.name}`"
                  :data-testid="`milestone-expand-${m.name}`"
                  @click="toggleExpand(m)"
                >
                  <TorIcon
                    :name="expandedId === m.id ? 'chevron-down' : 'chevron-right'"
                    :size="13"
                  />
                </button>
              </td>
              <td class="namecell pin pin-1 pin-last">
                <template v-if="renamingId === m.id">
                  <input
                    ref="renameInput"
                    v-model="renameDraft"
                    class="name-input"
                    type="text"
                    maxlength="256"
                    aria-label="Milestone name"
                    @keydown.enter.prevent="commitRename(m)"
                    @keydown.esc.prevent="cancelRename()"
                    @blur="commitRename(m)"
                  >
                  <p class="rename-hint">
                    The old name keeps resolving as an alias (CI on the old tag
                    lands here).
                  </p>
                </template>
                <template v-else>
                  <!-- B0R2-11: ONE line, always — the title carries the
                       full name the ellipsis may hide under the pin -->
                  <span
                    class="name"
                    :title="m.name"
                  >{{ m.name }}</span>
                  <span class="meta">
                    <span
                      v-if="m.kind === 'iteration'"
                      class="kindtag"
                      title="iteration: membership is computed from run dates, never assigned"
                    >iteration</span>
                    <span
                      v-if="m.aliasCount"
                      class="aliascount"
                      :title="`${m.aliasCount} aliases: renamed-from and merged names keep resolving`"
                    >{{ m.aliasCount }} alias{{ m.aliasCount === 1 ? '' : 'es' }}</span>
                    <span
                      class="origin"
                      :title="`origin ${m.origin}`"
                    >{{ m.origin }}</span>
                  </span>
                </template>
              </td>
              <td>
                <span
                  class="statusword"
                  :class="m.status"
                >{{ m.status }}</span>
              </td>
              <td>
                <span
                  class="mst-verdict"
                  :class="verdictBadge(m.verdict).tone"
                  :data-testid="`milestone-verdict-${m.name}`"
                  :title="verdictFrozen(m) && m.verdictAt
                    ? `frozen at release (${absTime(m.verdictAt)})`
                    : 'recomputed as runs finish'"
                >
                  <span
                    class="dot"
                    aria-hidden="true"
                  />
                  {{ verdictBadge(m.verdict).label }}
                  <TorIcon
                    v-if="verdictFrozen(m) && !verdictBadge(m.verdict).empty"
                    class="frozen"
                    name="lock"
                    :size="11"
                  />
                </span>
              </td>
              <td>
                <template v-if="m.caseTotal">
                  <span class="census-bar">
                    <span
                      v-for="b in readinessOf(m)"
                      :key="b.cls"
                      class="seg"
                      :class="b.cls"
                      :style="{ width: `${(b.n / m.caseTotal) * 100}%` }"
                      :title="`${b.n} ${b.label}`"
                    />
                  </span>
                  <span class="census-total tor-nums">{{ m.caseTotal }}</span>
                </template>
                <span
                  v-else
                  class="nocases"
                  title="no run assigned to this milestone has finished yet"
                >no case data</span>
              </td>
              <td class="tor-nums">
                <a
                  v-if="m.runCount"
                  class="runlink"
                  :href="runsHref(m)"
                >{{ m.runCount }}</a>
                <span
                  v-else
                  class="nocases"
                >0</span>
              </td>
              <td
                class="tor-nums"
                :class="{ zero: !m.openDefects }"
                title="defects introduced here and still open"
              >
                {{ m.openDefects }}
              </td>
              <td class="dates">
                {{ dateLine(m) }}
              </td>
              <td class="acts">
                <span class="rowmenu">
                  <button
                    :ref="setMenuBtn(m.id)"
                    type="button"
                    class="iconbtn"
                    :aria-expanded="menuFor === m.id"
                    aria-label="Milestone actions"
                    :data-testid="`milestone-menu-${m.name}`"
                    @click="toggleMenu(m.id)"
                    @keydown.escape.prevent="menuFor = ''"
                  >
                    <TorIcon
                      name="more"
                      :size="14"
                    />
                  </button>
                  <!-- TELEPORTED (R5): the table scroller carries contain:
                     paint (the document-overflow law), which clips an
                     in-table popover at the table's edge — the menu
                     floats at the viewport instead (fixed, right-aligned
                     under its ⋮; any scroll closes it) -->
                  <Teleport to="body">
                    <div
                      v-if="menuFor === m.id"
                      :ref="setMenuEl"
                      class="pop menu teleported"
                      :style="menuStyle"
                      role="menu"
                      aria-label="Milestone actions"
                      @keydown="onMenuKeydown"
                    >
                      <button
                        type="button"
                        class="menu-item"
                        role="menuitem"
                        @click="startRename(m)"
                      >
                        Rename…
                      </button>
                      <button
                        type="button"
                        class="menu-item"
                        role="menuitem"
                        :disabled="m.status === 'archived'"
                        @click="startMerge(m)"
                      >
                        Merge into…
                      </button>
                      <button
                        v-for="t in transitionsOf(m.status)"
                        :key="t.to"
                        type="button"
                        class="menu-item"
                        role="menuitem"
                        :title="t.hint"
                        @click="armTransition(m, t.to, t.label, t.hint)"
                      >
                        {{ t.label }}…
                      </button>
                      <button
                        type="button"
                        class="menu-item danger"
                        role="menuitem"
                        :disabled="m.runCount > 0"
                        :title="m.runCount > 0 ? `${m.runCount} runs are assigned: merge it instead` : 'delete the milestone'"
                        @click="armDelete(m)"
                      >
                        Delete…
                      </button>
                    </div>
                  </Teleport>
                </span>
              </td>
            </tr>
            <!-- ux-overhaul F4: the armed T2 confirm (transition/delete)
               sits HERE, in place under the row it acts on -->
            <tr
              v-if="confirming && confirming.m.id === m.id && (confirming.kind === 'transition' || confirming.kind === 'delete')"
              class="census-row confirm-row"
            >
              <td :colspan="9">
                <ConsequenceStrip
                  v-if="confirming.kind === 'transition'"
                  :label="`Set ${m.name} to ${confirming.to}`"
                  :copy="confirming.hint"
                  :verb="confirming.label"
                  :busy="actingId === m.id"
                  :testid="`milestone-confirm-${m.id}`"
                  :verb-testid="`milestone-confirm-verb-${m.id}`"
                  @confirm="transition(confirming.m, confirming.to)"
                  @cancel="cancelRowConfirm(m.id)"
                />
                <ConsequenceStrip
                  v-else
                  :label="`Delete ${m.name}`"
                  :copy="`${m.name} is removed. This only works while no runs are assigned; merge it instead to keep history.`"
                  verb="Delete"
                  :busy="actingId === m.id"
                  :testid="`milestone-confirm-${m.id}`"
                  :verb-testid="`milestone-confirm-verb-${m.id}`"
                  @confirm="remove(confirming.m)"
                  @cancel="cancelRowConfirm(m.id)"
                />
              </td>
            </tr>
            <!-- the census expand -->
            <tr
              v-if="expandedId === m.id"
              class="census-row"
            >
              <td :colspan="9">
                <div
                  class="census"
                  data-testid="milestone-census"
                >
                  <p
                    v-if="readinessSummary(m)"
                    class="census-line"
                  >
                    {{ readinessSummary(m) }}
                  </p>
                  <p class="census-filter">
                    <button
                      v-for="f in ['', 'failed', 'broken', 'passed', 'unknown', 'skipped']"
                      :key="f || 'all'"
                      type="button"
                      class="chip"
                      :class="{ on: casesStatus === f }"
                      @click="filterCases(m, f)"
                    >
                      {{ f || 'all' }}
                    </button>
                  </p>
                  <p
                    v-if="aliases.length"
                    class="census-aliases"
                  >
                    aliases: <span
                      v-for="a in aliases"
                      :key="a"
                      class="chip"
                    >{{ a }}</span>
                  </p>
                  <p
                    v-if="casesLoading"
                    class="census-note"
                  >
                    Loading the case census…
                  </p>
                  <table
                    v-else-if="cases.length"
                    class="census-table"
                  >
                    <thead>
                      <tr>
                        <th>Case</th>
                        <th>Status</th>
                        <th>Stamping run</th>
                        <th>Updated</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="c in cases"
                        :key="c.caseId"
                      >
                        <td>
                          <router-link
                            :to="`/projects/${encodeURIComponent(project)}/testcases/${encodeURIComponent(c.caseId)}`"
                            class="casename"
                          >{{ c.fullName || c.caseId }}</router-link>
                        </td>
                        <td>
                          <StatusChip
                            :status="c.status"
                            compact
                          />
                          <span
                            v-if="c.known"
                            class="known"
                            title="a defect open at stamp time owns this failure"
                          >known</span>
                        </td>
                        <td>
                          <router-link
                            :to="`/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(c.testrunId)}/report`"
                            class="tor-mono"
                            :title="c.testrunId"
                          >{{ shortRunId(c.testrunId) }}</router-link>
                        </td>
                        <td>{{ relTime(c.updatedAt) }}</td>
                      </tr>
                    </tbody>
                  </table>
                  <p
                    v-else
                    class="census-note"
                  >
                    No case stamps in this view.
                  </p>
                </div>
              </td>
            </tr>
            <!-- the merge picker -->
            <tr
              v-if="mergingId === m.id"
              class="census-row"
            >
              <td :colspan="9">
                <div
                  class="merge"
                  data-testid="milestone-merge"
                >
                  <label for="">Merge {{ m.name }} into</label>
                  <NSelect
                    v-model:value="mergeTarget"
                    class="merge-select"
                    :options="mergeTargets"
                    placeholder="choose a target…"
                    data-testid="milestone-merge-target"
                  />
                  <button
                    v-if="!(confirming && confirming.kind === 'merge' && confirming.m.id === m.id)"
                    :ref="setMergeBtn(m.id)"
                    type="button"
                    class="tor-btn primary small"
                    :disabled="!mergeTarget || actingId === m.id"
                    data-testid="milestone-merge-commit"
                    @click="commitMerge(m)"
                  >
                    Merge
                  </button>
                  <button
                    v-if="!(confirming && confirming.kind === 'merge' && confirming.m.id === m.id)"
                    type="button"
                    class="tor-btn ghost small"
                    @click="mergingId = ''; confirming = null"
                  >
                    Cancel
                  </button>
                  <!-- ux-overhaul F4: the T2 confirm lives HERE, in place under
                     the picker (never window.confirm) -->
                  <ConsequenceStrip
                    v-if="confirming && confirming.kind === 'merge' && confirming.m.id === m.id"
                    class="merge-confirm"
                    :label="`Merge ${m.name}`"
                    :copy="mergeCopy(m)"
                    verb="Merge"
                    :busy="actingId === m.id"
                    testid="milestone-merge-confirm"
                    verb-testid="milestone-merge-confirm-verb"
                    @confirm="fireMerge(m)"
                    @cancel="cancelMerge(m.id)"
                  />
                  <p class="merge-hint">
                    Every run, alias and defect stamp moves; {{ m.name }} keeps
                    resolving as the target's alias.
                  </p>
                </div>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
    <!-- keep the expanded row honest for template tooling -->
    <span
      v-if="expandedRow"
      class="tor-sr"
    >census for {{ expandedRow.name }}</span>
  </div>
</template>

<style scoped>
.tbl-wrap {
  min-width: 0;
  overflow-x: auto;
}
.confirm-row > td {
  padding: var(--tor-space-1) 0 var(--tor-space-2);
}
.merge-confirm {
  flex-basis: 100%;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  white-space: nowrap;
}
td {
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: top;
}
tr.dim .name,
tr.dim .statusword {
  color: var(--color-text-muted);
}
tr.busy {
  opacity: 0.6;
}
.exp {
  padding-right: 0;
}
.namecell {
  min-width: 200px;
}
/* B0R2-11: the name NEVER wraps to a second line — a block flow with
 * nowrap + ellipsis (the full name rides the title attribute), capped
 * at 340px so a long name stretches neither the pinned column nor the
 * table */
.name {
  display: block;
  max-width: 340px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}
.meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 2px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.kindtag,
.origin,
.aliascount {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 5px;
  line-height: 16px;
}
.name-input {
  width: 100%;
  max-width: 340px;
  padding: 3px 8px;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
}
.name-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.rename-hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.statusword {
  font-size: var(--tor-text-xs);
}
.statusword.open {
  color: var(--color-text-secondary);
}
.statusword.released {
  color: var(--color-intent-success-text);
}
.statusword.archived {
  color: var(--color-text-muted);
}
.mst-verdict {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  border: 1px solid var(--tor-chip-border);
  white-space: nowrap;
}
.mst-verdict .dot {
  width: 7px;
  height: 7px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-text-muted);
}
.mst-verdict.failed {
  color: var(--color-status-failed-text);
  background: var(--color-status-failed-bg-subtle);
  border-color: var(--color-status-failed-border);
}
.mst-verdict.failed .dot {
  background: var(--color-status-failed-text);
}
.mst-verdict.broken {
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-color: var(--color-status-broken-border);
}
.mst-verdict.broken .dot {
  background: var(--color-status-broken-text);
}
.mst-verdict.skipped {
  color: var(--color-status-skipped-text);
  background: var(--color-status-skipped-bg-subtle);
  border-color: var(--color-status-skipped-border);
}
.mst-verdict.skipped .dot {
  background: var(--color-status-skipped-text);
}
.mst-verdict.unknown {
  color: var(--color-status-unknown-text);
  background: var(--color-status-unknown-bg-subtle);
  border-color: var(--color-status-unknown-border);
}
.mst-verdict.unknown .dot {
  background: var(--color-status-unknown-text);
}
.mst-verdict.passed {
  color: var(--color-status-passed-text);
  background: var(--color-status-passed-bg-subtle);
  border-color: var(--color-status-passed-border);
}
.mst-verdict.passed .dot {
  background: var(--color-status-passed-text);
}
.frozen {
  color: var(--color-text-muted);
}
.census-bar {
  display: inline-flex;
  width: 120px;
  height: 8px;
  gap: 1px;
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
.seg.failed {
  background: var(--color-status-failed-chart, var(--color-status-failed-text));
}
.seg.broken {
  background: var(--color-status-broken-chart, var(--color-status-broken-text));
}
.seg.skipped {
  background: var(--color-status-skipped-chart, var(--color-status-skipped-text));
}
.seg.unknown {
  background: var(--color-status-unknown-chart, var(--color-status-unknown-text));
}
.seg.passed {
  background: var(--color-status-passed-chart, var(--color-status-passed-text));
}
.census-total {
  margin-left: 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.nocases,
.zero {
  color: var(--color-text-muted);
}
.runlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.runlink:hover {
  text-decoration: underline;
}
.dates {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.acts {
  text-align: right;
  position: relative;
}
.rowmenu {
  position: relative;
}
.pop.menu {
  position: absolute;
  right: 0;
  top: calc(100% + 4px);
  z-index: 25;
  min-width: 180px;
  padding: var(--tor-space-1);
  display: flex;
  flex-direction: column;
  gap: 1px;
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-overlay);
}
.menu-item {
  padding: 5px 10px;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  color: var(--color-text-primary);
  background: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.menu-item:hover {
  background: var(--color-control-bg-hover);
}
.menu-item.danger {
  color: var(--color-intent-danger-text);
}
.menu-item:disabled {
  color: var(--color-text-muted);
  cursor: not-allowed;
}
.census-row td {
  border-bottom: 1px solid var(--color-border-subtle);
  background: color-mix(in oklab, var(--color-bg-raised) 55%, var(--color-bg-primary));
}
.census {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) 0 var(--tor-space-3);
  max-width: 72ch;
}
.census-line {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.census-filter,
.census-aliases {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.chip {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 7px;
  font: inherit;
  font-size: var(--tor-text-2xs);
  line-height: 17px;
  color: var(--color-text-secondary);
  background: var(--color-bg-primary);
  cursor: pointer;
}
button.chip.on {
  color: var(--color-nav-item-text-active);
  border-color: var(--color-accent-border);
}
.census-note {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.census-table {
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
.census-table th {
  padding: 2px 16px 4px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.census-table td {
  padding: 5px 16px 5px 0;
  border-bottom: 0;
}
.casename {
  color: var(--color-link-text);
  text-decoration: none;
}
.casename:hover {
  text-decoration: underline;
}
.known {
  margin-left: 6px;
  font-size: var(--tor-text-2xs);
  color: var(--color-status-skipped-text);
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 5px;
}
.merge {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
  align-items: center;
  padding: var(--tor-space-2) 0 var(--tor-space-3);
  font-size: var(--tor-text-sm);
}
.merge label {
  color: var(--color-text-secondary);
}
.merge-select {
  min-width: 240px;
}
.merge-hint {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.iconbtn:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

/* the teleported row menu (R5): fixed at the viewport, right-aligned
 * under its ⋮ — body-level, above every contained scroller */
.pop.menu.teleported {
  position: fixed;
  margin: 0;
  z-index: 1000;
}

/* ── narrow + compact: the scroll-fade table (Block 0 R5, §2.3) ────────
 * The .tscroll scroller carries the useScrollFades masks (data-scroll;
 * an edge fades ONLY while more waits past it) and pins the MILESTONE
 * name — the identity column. border-collapse flips to separate at
 * the tiers (sticky cells are unreliable under collapse; spacing 0 +
 * the existing bottom borders render identically). contain: paint
 * closes Chromium's wide-table leak into the document's scrollable
 * overflow (docSW 421 measured at 390 with the wrap alone). Wide
 * (≥1024) never enters this block — the 1440 table is untouched. */
@media (max-width: 1023px) {
  .tbl-wrap {
    overflow: hidden;
    /* B0R2-02: anchors the right-edge fade overlay (::after) */
    position: relative;
  }
  /* the RIGHT edge fade (B0R2-02): the overlay paints the pane color
   * OVER the scrolled content — the retired mask revealed the
   * same-colored pane bg and measured flat at scroll-0 */
  .tbl-wrap[data-fade='right']::after {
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
  .tscroll {
    overflow-x: auto;
    scrollbar-width: none;
    contain: paint;
  }
  .tscroll::-webkit-scrollbar {
    display: none;
  }
  .tbl {
    border-collapse: separate;
    border-spacing: 0;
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
  tbody tr:hover .pin {
    background: var(--color-row-bg-hover);
  }
}
@media (max-width: 640px) {
  /* compact: the pinned name keeps its one-line posture down to the
   * identity floor (~110px, B0R2-11 — names never wrap under the pin;
   * the census carries the rest) and caps so the scroll window keeps
   * room (D6 — mobile shows less) */
  .namecell {
    min-width: 110px;
    max-width: 52vw;
  }
}
</style>
