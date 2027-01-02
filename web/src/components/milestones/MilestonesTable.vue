<script setup lang="ts">
/**
 * MilestonesTable (add-analytics-foundations §4 item 1): the milestones
 * list — name/status/verdict/readiness/dates rows with the census
 * expand (ListMilestoneCases + aliases), status transitions (409-aware,
 * consequence-first), inline rename (the old name keeps resolving as an
 * alias), merge-into, and delete (refuses while runs are assigned).
 *
 * ON THE LIST ANATOMY (add-ui-page-anatomy, task 2.A1b; design 2, D4,
 * D5, R-U6): the rows are TorListRow at every tier. At 1024 and up the
 * body is the table (a real <table>: the sortable heads, the <tr>
 * semantics) and each milestone a `TorListRow as="tr"` whose default
 * slot carries the nine cells; below 1024 the SAME rows render as the
 * two-line `as="li"` form (title, status and meta on the first line,
 * the counts on the second, and at 640 and below the meta before them;
 * hairlines through `separated`): the List
 * tables' tier switch, and this one is a plain table, so no window to
 * keep. The two bodies are mounted alone (`v-if` on the tier), each in
 * its literal container (a tbody, a ul): L30's structural arm reads
 * native tags, so the containers stay native and the row menu
 * (MilestoneRowMenu) is the one piece written once. The pinned identity
 * column and the edge fade are RETIRED with the sideways scroll they
 * served (R-U6: no List table scrolls sideways below 1024).
 */
import { computed, nextTick, ref } from 'vue'
import { NSelect } from 'naive-ui'
import type { MilestoneCaseItem, MilestoneItem } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { absTime, relTime, EMPTY_VALUE } from '@/lib/format'
import { useViewport } from '@/lib/viewport'
import { useSpaceNav } from '@/lib/spaceNav'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import { deleteMilestone, fetchMilestone, fetchMilestoneCases, mergeMilestones, patchMilestone } from './api'
import { readinessOf, readinessSummary, verdictBadge, verdictFrozen, dayStamp } from './milestones'
import { failText } from '@/lib/errorText'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import MilestoneRowMenu from './MilestoneRowMenu.vue'

const props = defineProps<{ project: string; milestones: MilestoneItem[] }>()
const emit = defineEmits<{ (e: 'changed'): void }>()

const toast = useToastStore()
const { projectParams } = useSpaceNav()

// ── the tier (lib/viewport: the one source): wide is the table, below it
// the two-line rows. jsdom computes no media query and defaults wide ──

const { wide, compact } = useViewport()

/** the two-line form's recipe (TorListRow's chapter: the List table's
 *  narrow form): the name leads line 1 as the title (the chevron before
 *  it: every name starts at one x), then the verdict as the status, the
 *  lifecycle word the meta, the counts on line 2; the actions slot is
 *  left out of the recipe and follows on line 1. The verdict LED before
 *  the anatomy's fix round: a pill of varying width before the name read
 *  as a breadcrumb, and the names started at different x (the opus UI
 *  review's P1-2; design 2: the host decides the slot order). At 640 and
 *  below the word (while renaming, the hint) leaves line 1 for line 2,
 *  before the counts: on a phone it took the name's width
 *  (fix-filter-card-and-chrome-rest R11) */
const NARROW_LINES = computed<readonly (readonly TorListRowSlot[])[]>(() =>
  compact.value ? [['title', 'status'], ['meta', 'counts']] : [['title', 'status', 'meta'], ['counts']])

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

function onRenameEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  cancelRename()
}

function onRenameEnter(e: KeyboardEvent, m: MilestoneItem) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void commitRename(m)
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
// Capture the row menus by ref and hand focus back after the strip
// unmounts (the row's ⋮ menu for transitions/delete, the picker's
// Merge for the merge strip)
const rowMenus = new Map<string, { focusTrigger: () => void }>()
function setMenuComp(id: string) {
  return (comp: unknown) => {
    if (comp) rowMenus.set(id, comp as { focusTrigger: () => void })
    else rowMenus.delete(id)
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
  void nextTick(() => rowMenus.get(id)?.focusTrigger())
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

// ── the row menu's one-open grammar (the menu itself is MilestoneRowMenu:
// the popover's open/outside/Esc engine, the arrows and the focus law) ──

const menuFor = ref('')

/** the popover's v-model: opening one row closes any other (the
 *  one-open grammar menuFor always had). A CLOSE is honored only from
 *  the row that is open: TorPopover emits update:open(false) at the END
 *  of its 120ms exit fade, so when B opens while A fades, A's deferred
 *  close arrives AFTER menuFor names B and, taken blindly, closed B's
 *  menu 120ms after it opened (the fix round's focus-law pin, both
 *  tiers: deterministic in the browser, seen in jsdom under load) */
function onMenuOpen(id: string, v: boolean) {
  if (v) menuFor.value = id
  else if (menuFor.value === id) menuFor.value = ''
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
  // never a native confirm): a cancel keeps the picker and the chosen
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

/** the Dates column: a date-ONLY stamp with a four-digit year in every
 *  branch (dayStamp; the opus UI review's P1-3: `absTime().slice(0,
 *  10)` read "Nov 16, 20") */
function dateLine(m: MilestoneItem): string {
  if (m.releasedAt) return `released ${relTime(m.releasedAt)}`
  if (m.startsAt && m.endsAt) return `${dayStamp(m.startsAt)} → ${dayStamp(m.endsAt)}`
  if (m.startsAt) return `from ${dayStamp(m.startsAt)}`
  if (m.endsAt) return `until ${dayStamp(m.endsAt)}`
  return `created ${relTime(m.createdAt)}`
}

/** the narrow form's runs figure: a bare number means nothing without
 *  its noun (the wide table has a Runs column head) */
function runsLabel(n: number): string {
  return `${n} ${n === 1 ? 'run' : 'runs'}`
}

/** the narrow form's open-defects figure, with its noun */
function openDefectsLabel(n: number): string {
  return `${n} open ${n === 1 ? 'defect' : 'defects'}`
}
</script>

<template>
  <div
    class="tbl-wrap"
    :class="{ narrow: !wide }"
    data-testid="milestones-table"
  >
    <!-- ══ THE WIDE TIER (1024 and up): the table. B1B-05 (fix-b1b-musts):
         NO header over an empty body — the head returns with the first
         row; the view's empty state is the state. Each milestone is a
         TorListRow as="tr": the nine cells through the default slot (a
         table whose columns exceed the six names) ══ -->
    <table
      v-if="wide"
      class="tbl milestones-wide-table"
    >
      <thead v-if="milestones.length">
        <tr>
          <th><span class="tor-sr">Expand</span></th>
          <th>Milestone</th>
          <th>Status</th>
          <!-- the verdict column's law, where the wide head can carry it
               (the narrow form's verdict keeps it in its own title) -->
          <th title="Recomputed as runs finish; frozen at release">
            Verdict
          </th>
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
          <TorListRow
            as="tr"
            dense
            :class="{ dim: m.status === 'archived', busy: actingId === m.id }"
            :data-testid="`milestone-row-${m.name}`"
          >
            <td class="exp">
              <!-- the house's band: under a coarse pointer this trigger
                   stands 44 wide (base.css's coarse rule, keyed on this
                   table's marker class) and the band reaches the 44 floor
                   without growing the row (fix-narrow-tier-overflow, item
                   4b) -->
              <button
                type="button"
                class="iconbtn tor-hit"
                :aria-expanded="expandedId === m.id"
                :aria-label="`Readiness census for ${m.name}`"
                :data-testid="`milestone-expand-${m.name}`"
                @click="toggleExpand(m)"
              >
                <TorIcon
                  :name="expandedId === m.id ? 'chevron-down' : 'chevron-right'"
                  :size="14"
                />
              </button>
            </td>
            <td class="namecell">
              <template v-if="renamingId === m.id">
                <input
                  ref="renameInput"
                  v-model="renameDraft"
                  class="name-input tor-ring-inset"
                  type="text"
                  maxlength="256"
                  aria-label="Milestone name"
                  @keydown.enter="onRenameEnter($event, m)"
                  @keydown.esc="onRenameEsc"
                  @blur="commitRename(m)"
                >
                <p class="rename-hint">
                  The old name keeps resolving as an alias (CI on the old tag
                  lands here).
                </p>
              </template>
              <template v-else>
                <!-- B0R2-11: ONE line, always — the title carries the
                     full name the ellipsis may hide -->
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
                class="verdict"
                :data-testid="`milestone-verdict-${m.name}`"
                :title="verdictFrozen(m) && m.verdictAt
                  ? `frozen at release (${absTime(m.verdictAt)})`
                  : 'recomputed as runs finish'"
              >
                <TorStatusLabel
                  :status="verdictBadge(m.verdict).tone"
                  :label="verdictBadge(m.verdict).label"
                />
                <TorIcon
                  v-if="verdictFrozen(m) && !verdictBadge(m.verdict).empty"
                  class="frozen"
                  name="lock"
                  :size="12"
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
              <!-- the Verdict already says "no case data": here the empty
                   mark, read as "none" -->
              <span
                v-else
                class="nocases"
                title="no run assigned to this milestone has finished yet"
              ><span aria-hidden="true">{{ EMPTY_VALUE }}</span><span class="tor-sr">none</span></span>
            </td>
            <td class="tor-nums">
              <a
                v-if="m.runCount"
                class="runlink tor-hit"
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
              <MilestoneRowMenu
                :ref="setMenuComp(m.id)"
                :milestone="m"
                :open="menuFor === m.id"
                @update:open="(v: boolean) => onMenuOpen(m.id, v)"
                @rename="startRename(m)"
                @merge="startMerge(m)"
                @transition="(to: string, label: string, hint: string) => armTransition(m, to, label, hint)"
                @delete="armDelete(m)"
              />
            </td>
          </TorListRow>
          <!-- ux-overhaul F4: the armed T2 confirm (transition/delete)
               sits HERE, in place under the row it acts on -->
          <tr
            v-if="confirming && confirming.m.id === m.id && (confirming.kind === 'transition' || confirming.kind === 'delete')"
            class="census-row confirm-row"
          >
            <td colspan="9">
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
            <td colspan="9">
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
                    class="chip tor-hit"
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
                  aria-busy="true"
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
                    <!-- the nested case rows (D5): TorListRow as="tr",
                         dense, the census table's own columns through the
                         default slot -->
                    <TorListRow
                      v-for="c in cases"
                      :key="c.caseId"
                      as="tr"
                      dense
                    >
                      <td>
                        <router-link
                          :to="`/projects/${encodeURIComponent(project)}/testcases/${encodeURIComponent(c.caseId)}`"
                          class="casename tor-hit"
                          :title="c.fullName || c.caseId"
                        >{{ c.fullName || c.caseId }}</router-link>
                      </td>
                      <td>
                        <TorStatusLabel :status="c.status" />
                        <span
                          v-if="c.known"
                          class="known"
                          title="a defect open at stamp time owns this failure"
                        >known</span>
                      </td>
                      <td>
                        <!-- THE RUN LINK (S5, §1.1: the hand-built
                             /projects/... URL string is gone — the
                             NAMED route through TorEntityId, the one
                             id surface: short badge, full id in the
                             title, the entity's own link shape) -->
                        <TorEntityId
                          :id="c.testrunId"
                          class="tor-hit"
                          kind="run"
                          action="link"
                          :to="{ name: 'testrun-report', params: { ...projectParams(project), testrunId: c.testrunId } }"
                        />
                      </td>
                      <td>{{ relTime(c.updatedAt) }}</td>
                    </TorListRow>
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
            <td colspan="9">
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
                     the picker (never a native confirm) -->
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

    <!-- ══ THE NARROW TIER (below 1024): the same rows as two-line
         TorListRow (title, status and meta on the first line, the
         counts on the second; at 640 and below meta stands on the
         second, before the counts; hairlines through `separated`); no head,
         no scroller, no fade, no pinned column (R-U6). The in-place
         rows are the row's list-item siblings ══ -->
    <ul
      v-else
      class="rows"
    >
      <template
        v-for="m in milestones"
        :key="m.id"
      >
        <TorListRow
          as="li"
          :lines="NARROW_LINES"
          separated
          dense
          :class="{ dim: m.status === 'archived', busy: actingId === m.id }"
          :data-testid="`milestone-row-${m.name}`"
        >
          <template #status>
            <!-- line 1: the verdict leads as the status -->
            <span
              class="verdict"
              :data-testid="`milestone-verdict-${m.name}`"
              :title="verdictFrozen(m) && m.verdictAt
                ? `frozen at release (${absTime(m.verdictAt)})`
                : 'recomputed as runs finish'"
            >
              <TorStatusLabel
                :status="verdictBadge(m.verdict).tone"
                :label="verdictBadge(m.verdict).label"
              />
              <TorIcon
                v-if="verdictFrozen(m) && !verdictBadge(m.verdict).empty"
                class="frozen"
                name="lock"
                :size="12"
              />
            </span>
          </template>
          <template #title>
            <button
              type="button"
              class="iconbtn exp tor-hit"
              :aria-expanded="expandedId === m.id"
              :aria-label="`Readiness census for ${m.name}`"
              :data-testid="`milestone-expand-${m.name}`"
              @click="toggleExpand(m)"
            >
              <TorIcon
                :name="expandedId === m.id ? 'chevron-down' : 'chevron-right'"
                :size="14"
              />
            </button>
            <input
              v-if="renamingId === m.id"
              ref="renameInput"
              v-model="renameDraft"
              class="name-input tor-ring-inset"
              type="text"
              maxlength="256"
              aria-label="Milestone name"
              @keydown.enter="onRenameEnter($event, m)"
              @keydown.esc="onRenameEsc"
              @blur="commitRename(m)"
            >
            <!-- the name never wraps (B0R2-11): one line, the full name
                 the ellipsis may hide under the title -->
            <span
              v-else
              class="name"
              :title="m.name"
            >{{ m.name }}</span>
          </template>
          <template #meta>
            <span
              v-if="renamingId === m.id"
              class="rename-hint"
            >The old name keeps resolving as an alias.</span>
            <span
              v-else
              class="statusword"
              :class="m.status"
            >{{ m.status }}</span>
          </template>
          <template #counts>
            <!-- line 2 (at 640 and below after the meta, wrapping under it
                 where both do not fit): the readiness, the figures with their nouns, and
                 the date line (the compact tier drops the date: the
                 line's budget, D6 "mobile shows less"); a milestone with
                 no case stamps reads it once, on its verdict (the
                 wide table's Readiness placeholder is not repeated here) -->
            <span class="ncounts">
              <span
                v-if="m.caseTotal"
                class="readiness"
              >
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
              </span>
              <a
                v-if="m.runCount"
                class="runlink tor-hit"
                :href="runsHref(m)"
              >{{ runsLabel(m.runCount) }}</a>
              <span
                v-else
                class="nocases"
              >{{ runsLabel(0) }}</span>
              <span
                class="opendefects tor-nums"
                :class="{ zero: !m.openDefects }"
                title="defects introduced here and still open"
              >{{ openDefectsLabel(m.openDefects) }}</span>
              <!-- the one origin chip the narrow form keeps: "manual" is
                   a fact the reader acts on (Re-derive never touches it);
                   the wide table's meta names every origin (the opus UI
                   review's P2: before this the chip silently dropped
                   below 1024) -->
              <span
                v-if="m.origin === 'manual'"
                class="origin"
                title="assigned by hand: Re-derive never touches it"
              >manual</span>
              <span class="datestamp">{{ dateLine(m) }}</span>
            </span>
          </template>
          <template #actions>
            <MilestoneRowMenu
              :ref="setMenuComp(m.id)"
              :milestone="m"
              :open="menuFor === m.id"
              @update:open="(v: boolean) => onMenuOpen(m.id, v)"
              @rename="startRename(m)"
              @merge="startMerge(m)"
              @transition="(to: string, label: string, hint: string) => armTransition(m, to, label, hint)"
              @delete="armDelete(m)"
            />
          </template>
        </TorListRow>
        <!-- ux-overhaul F4: the armed T2 confirm (transition/delete)
             sits HERE, in place under the row it acts on -->
        <li
          v-if="confirming && confirming.m.id === m.id && (confirming.kind === 'transition' || confirming.kind === 'delete')"
          class="census-row confirm-row"
        >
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
        </li>
        <!-- the census expand -->
        <li
          v-if="expandedId === m.id"
          class="census-row"
        >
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
                class="chip tor-hit"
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
              aria-busy="true"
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
                <!-- the nested case rows (D5): TorListRow as="tr", dense -->
                <TorListRow
                  v-for="c in cases"
                  :key="c.caseId"
                  as="tr"
                  dense
                >
                  <td>
                    <router-link
                      :to="`/projects/${encodeURIComponent(project)}/testcases/${encodeURIComponent(c.caseId)}`"
                      class="casename tor-hit"
                      :title="c.fullName || c.caseId"
                    >{{ c.fullName || c.caseId }}</router-link>
                  </td>
                  <td>
                    <TorStatusLabel :status="c.status" />
                    <span
                      v-if="c.known"
                      class="known"
                      title="a defect open at stamp time owns this failure"
                    >known</span>
                  </td>
                  <td>
                    <TorEntityId
                      :id="c.testrunId"
                      class="tor-hit"
                      kind="run"
                      action="link"
                      :to="{ name: 'testrun-report', params: { ...projectParams(project), testrunId: c.testrunId } }"
                    />
                  </td>
                  <td>{{ relTime(c.updatedAt) }}</td>
                </TorListRow>
              </tbody>
            </table>
            <p
              v-else
              class="census-note"
            >
              No case stamps in this view.
            </p>
          </div>
        </li>
        <!-- the merge picker -->
        <li
          v-if="mergingId === m.id"
          class="census-row"
        >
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
        </li>
      </template>
    </ul>
  </div>
</template>

<style scoped>
/* the wrap: at the wide tier the overflow guard of a List table that may
 * still overflow from 1024 up; at the narrow tier no scroller at all
 * (R-U6: the two-line rows never scroll sideways, and a widening child
 * would reach the document gate, not hide behind a scroller).
 * THE WRAP IS THE CONTAINING BLOCK OF ITS ROWS' POSITIONED PARTS
 * (fix-narrow-tier-overflow, item 4a): a scroll container clips nothing
 * whose containing block is the viewport or an ancestor of it. The Actions
 * head's screen-reader text (`span.tor-sr`, absolutely positioned) had for
 * containing block the DOCUMENT's (the wrap stood `position: static` and no
 * ancestor of the span is positioned): its static position rode the
 * overflowing table to its right edge (x 1080 with the demo's two names,
 * 1228 with a 97-character name) and extended the document's scrollable
 * area — no ancestor reported it (body.scrollWidth 1024), and on a touch
 * tablet the mobile viewport took that width for its layout width (the
 * page scaled out). `position: relative` makes the wrap the containing
 * block: its guard clips the span with the table, the document reads 1024
 * and the layout viewport stays 1024. The guard's own scroll (1024 to
 * about 1136) is the designed one and stays; `td.acts` keeps its own
 * position (the menus anchor to the cell); every part inside a row keeps
 * the row (TorListRow is `position: relative`) — the two head spans alone
 * moved. The other guarded List table (TestRunTable's `.tablewrap`) holds
 * no positioned part and takes nothing. */
.tbl-wrap {
  position: relative;
  min-width: 0;
  overflow-x: auto;
}
.tbl-wrap.narrow {
  overflow: visible;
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
/* the archived rows read muted; a row under a transition dims */
.dim .name,
.dim .statusword {
  color: var(--color-text-muted);
}
.busy {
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
 * at 340px so a long name stretches neither the column nor the table */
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
/* a milestone's verdict is a status in a row: the dot and the word
 * (TorStatusLabel), a frozen one's lock beside them */
.verdict {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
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
  /* inline-block: the coarse-pointer floor (audit S-C5) sizes block
   * boxes; a bare inline link in the dense row cell stays 18px —
   * the cell grows to the floor at touch, noop at fine pointers */
  display: inline-block;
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
/* THE WIDE TIER's TRIGGER (fix-narrow-tier-overflow, item 4b): at 1024
 * with touch the expand verb stands 44 wide with its height kept and the
 * house's band carries the 44 height, the row unchanged at 53.9. THE RULE
 * STANDS IN base.css, keyed on this table's marker class
 * (`milestones-wide-table`): the geometry law keeps every table source's
 * media on the tier lines (listsScrollTables.spec.ts) */
/* ── THE NARROW TIER (below 1024, the .narrow wrap): the two-line rows'
 * own content. TorListRow owns the row box, the two lines, the
 * hairlines and the hover; the table owns what each slot holds. The
 * counts line's budget at 390 (about 344px of line): the bar (56) + the
 * total + "1 run" + "0 open defects" fits, and at 640 and below the word
 * stands before them (the line wraps where that is too much); the date line
 * waits for 641 (D6: the compact tier shows less) ──────────────────────────────── */
.narrow .rows {
  margin: 0;
  padding: 0;
  list-style: none;
  min-width: 0;
}
/* the verdict and the lifecycle word are two facts: with no pill between
 * them the line's own 6px reads as a word space, so the gap doubles (641
 * and up; at 640 and below no word follows the verdict) */
.narrow .verdict {
  margin-right: var(--tor-space-1-5);
}
/* the title slot: the chevron stays, the name takes the rest and
 * ellipsizes (the title part's own law), never below its content's
 * floor without the ellipsis; the rename input fills the slot */
.narrow .name {
  flex: 0 1 auto;
  min-width: 0;
}
.narrow .exp {
  flex: none;
}
.narrow .name-input {
  flex: 1 1 auto;
  min-width: 0;
  max-width: none;
}
.narrow .rename-hint {
  margin: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the counts line: the figures with their nouns, one gap law between
 * the groups; the bar and its total are one group */
.ncounts {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  white-space: nowrap;
}
.readiness {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.ncounts .census-bar {
  width: 72px;
}
.ncounts .census-total {
  margin-left: 0;
}
.opendefects {
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
.opendefects.zero {
  color: var(--color-text-muted);
}
.ncounts .nocases,
.ncounts .runlink {
  font-size: var(--tor-text-min);
}
.ncounts .origin {
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
.datestamp {
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
/* the in-place rows under a two-line row: the strip, the census and the
 * picker sit in the list's own padding, with the hairline above */
.narrow .rows > .census-row {
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-3) var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  background: color-mix(in oklab, var(--color-bg-raised) 55%, var(--color-bg-primary));
}
.narrow .rows > .census-row.confirm-row {
  padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2) var(--tor-space-2);
}
/* the census table fits the phone's line (no scroller to hide behind):
 * fixed columns, every cell one line with an ellipsis (the case name's
 * full key rides the link's title: the opus UI review's P2, a
 * 25-character key broke over two lines at 390 before), the status cell
 * may wrap its "known" badge under the word, the stamping run keeps the
 * short id's width */
.narrow .census {
  max-width: none;
}
.narrow .census-table {
  width: 100%;
  table-layout: fixed;
}
.narrow .census-table th,
.narrow .census-table td {
  padding-right: var(--tor-space-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.narrow .census-table th:first-child,
.narrow .census-table td:first-child {
  width: 32%;
}
.narrow .census-table th:nth-child(2),
.narrow .census-table td:nth-child(2) {
  width: 22%;
  white-space: normal;
}
.narrow .census-table th:nth-child(3),
.narrow .census-table td:nth-child(3) {
  width: 28%;
}
.narrow .merge-select {
  min-width: 0;
  flex: 1 1 200px;
}
/* THE NARROW TIER UNDER A FINGER (fix-touch-floors, lot 3) */
@media (pointer: coarse) and (max-width: 1023px) {
  /* the chevron stands 44 wide; its band and the row menu's need the
   * title part's clip to let go (the name ellipsizes itself) */
  .narrow .exp {
    min-width: 44px;
  }
  .narrow :deep(.tor-list-row-title) {
    overflow: visible;
  }
  /* the two verbs stand on line 1, 12px under their row's top: a centred
   * band would be cut by the list's scroller on its first row, so it hangs
   * from the row's top and ends inside the row. Nothing moves */
  .narrow .exp::before,
  .narrow :deep(.menu-trigger)::before {
    top: calc(50% - 12px);
    bottom: calc(50% - 32px);
  }
  /* "1 run" stands on the counts line, the row's last (line 2; line 3 where
   * the word takes line 2 alone), its centre 9 px over the row's foot: a centred
   * band would run 13 px under the row, where the next row takes it (a
   * "1 run" that is not the last answered 32; the fix round, D-1), so it
   * hangs from the line upward and ends inside the row. Nothing stands
   * over it: the verbs of line 1 sit at the row's ends, the rename field
   * over its own slot */
  .narrow .runlink::before {
    top: calc(50% - 35px);
    bottom: calc(50% - 9px);
  }
  /* the census: wrapped chips and its rows stand one floor apart, so no
   * band covers a neighbour */
  .narrow .census-filter {
    row-gap: calc(44px - 19px);
  }
  .narrow .census-table td {
    padding-block: 13px;
  }
}
@media (max-width: 640px) {
  /* line 2 holds the word (or the rename hint) and the counts, and wraps
   * where they do not fit, the word first; the name takes the verdict's
   * extra gap (fix-filter-card-and-chrome-rest R12, R13) */
  .narrow :deep(.tor-list-row-line:nth-child(2)) {
    flex-wrap: wrap;
  }
  .narrow .verdict {
    margin-right: 0;
  }
  /* the compact line's budget: the date waits for the next tier */
  .datestamp {
    display: none;
  }
  .ncounts .census-bar {
    width: 56px;
  }
  /* the census's status column holds the longest status word whole (a
   * share of a phone's line cuts "unknown"); the case name takes the rest */
  .narrow .census-table th:first-child,
  .narrow .census-table td:first-child {
    width: auto;
  }
  .narrow .census-table th:nth-child(2),
  .narrow .census-table td:nth-child(2) {
    width: 5.25rem;
  }
  .narrow .census-table th:nth-child(4),
  .narrow .census-table td:nth-child(4) {
    width: 18%;
  }
}
</style>
