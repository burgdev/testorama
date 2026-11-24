<script setup lang="ts">
/**
 * CustomPatternsSection (openspec add-custom-patterns, the UI task 2):
 * the project-level custom patterns list — the defects registry lane's
 * own section (the proposal §8: "the project-level list joins the
 * defects registry lane"). A collapsed disclosure by default (the
 * Signature tab's pattern-disclosure grammar); opened it lists the
 * tier-0 rows (the pair, the reference or the standalone mark, the
 * 2×2 chips, priority, the match observability, the active state)
 * with the CRUD verbs: create (a standalone pattern: its defect is
 * born in the same save), edit (CustomPatternEditor), activate /
 * deactivate (the dedup index only guards ACTIVE rows), delete (the
 * claim-release confirm), and the zero-match backfill CTA (the
 * no-backfill default's answer for patterns born after their
 * matches). The dedup 409 surfaces inline in the editor.
 *
 * Self-contained by design: the lane is a render-only pane (the shell
 * owns the unified rows' data); the customs list is its own resource
 * and owns its feed — one component, no shell threading.
 *
 * THE PLACEMENT RULING (the P0 fix, the reviewer's options weighed):
 * the section lives INSIDE the lane's rows scroller (.lane-scroll),
 * as the first block of scrollable content above the rows — never a
 * fixed strip beside the toolbar. The lane pane is overflow:hidden
 * with one scroll region; a fixed section taller than the pane clips
 * (the editor's confirm strips were unreachable, scrollHeight 1054 vs
 * client 752), and capping the section's own body would nest scrolls
 * inside the 400px lane. In the scroller the whole section scrolls
 * with the rows, and a strip's focus() lands inside the pane's own
 * scroll — no shell shift, no grey band.
 *
 * THE BACKFILL LAWS (S7/U14): the replay CTA hides on INACTIVE rows
 * (the job resolves through the current matcher, which skips inactive
 * patterns — the button would promise a no-op); a RUNNING job is
 * picked up on open/reload through the status endpoint; state changes
 * announce once through #tor-live (start/finish/fail/cancel), never
 * the 1s poll ticks; and a canceled or failed run offers the rerun
 * button again (a partial run is rerunnable).
 */
import { computed, nextTick, onMounted, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue'
import { useToastStore } from '@/stores/toast'
import { useAuthStore } from '@/stores/auth'
import { canTriageDefects } from '@/lib/collab'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import { announce } from '@/components/ui/layers'
import CustomPatternEditor from '@/components/defects/CustomPatternEditor.vue'
import {
  listCustomPatterns,
  patternBackfillStatus,
  startPatternBackfill,
  cancelPatternBackfill,
  updateCustomPattern,
  type CustomPattern,
  type PatternBackfillStatus,
} from '@/components/defects/customPatterns'

const props = defineProps<{
  project: string
}>()

const toast = useToastStore()
const auth = useAuthStore()

// ── the role gate (round 3's P1-7): the triage plane, through the
//    SAME shared predicate the result links use — a viewer reads the
//    rows and the job status, never a verb the server would refuse ──
const canTriage = computed(() => canTriageDefects(auth.profile, props.project))

// ── the disclosure + the feed ─────────────────────────────────────

const open = ref(false)
const rows = ref<CustomPattern[]>([])
const loading = ref(false)
const error = ref('')
let seq = 0

async function load() {
  const mySeq = ++seq
  loading.value = true
  error.value = ''
  try {
    const list = await listCustomPatterns(props.project)
    if (mySeq !== seq) return
    rows.value = list
    // S7: a job started before a reload is picked up on open through
    // the status endpoint (the PatternEditor's own law)
    if (open.value) void probeBackfills(list)
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
    rows.value = []
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => props.project,
  () => {
    editingId.value = ''
    creating.value = false
    void load()
  },
)
onMounted(() => void load())

/** opening the disclosure probes the rows' job status once (a running
 *  backfill from before the reload shows with its cancel verb) */
watch(open, (on) => {
  if (on && !loading.value) void probeBackfills(rows.value)
})

// an outside change (a save on the Signature tab, a merge) refreshes
// the list when the disclosure is open
defineExpose({
  refresh: () => void load(),
})

// ── the verbs ─────────────────────────────────────────────────────

const creating = ref(false)
/** the row under edit ('' = none) */
const editingId = ref('')
const acting = ref('')
/** the activate/deactivate two-step (the row id armed) */
const toggleArmed = ref('')
/** the delete two-step lives in the editor; this is the row-level arm */
const editing = computed(() => rows.value.find((r) => r.id === editingId.value) ?? null)

function startCreate() {
  creating.value = true
  editingId.value = ''
}

function startEdit(row: CustomPattern) {
  editingId.value = row.id
  creating.value = false
}

function onSaved() {
  editingId.value = ''
  creating.value = false
  void load()
}

function onDeleted() {
  editingId.value = ''
  void load()
}

/** the armed toggle's consequence, inline (U7: never title-only) */
function toggleCopy(row: CustomPattern): string {
  return row.active
    ? 'Deactivate: new failures that match stop coming here and follow normal matching again. Results it already routed keep their links.'
    : 'Activate: the pattern applies to new failures again (a colliding active pair is refused).'
}

/** activate/deactivate (the dedup 409 names the colliding row) */
async function toggleActive(row: CustomPattern) {
  if (acting.value) return
  acting.value = row.id
  try {
    const updated = await updateCustomPattern(props.project, row.id, { active: !row.active })
    rows.value = rows.value.map((r) => (r.id === updated.id ? updated : r))
    toast.success(updated.active ? 'Pattern activated.' : 'Pattern deactivated: it no longer applies to new failures.')
    toggleArmed.value = ''
  } catch (err) {
    toast.error(`Pattern not ${row.active ? 'deactivated' : 'activated'}: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// ── the armed toggle's focus law (round 3's P1-6): the v-if swap
//    drops the clicked button — arming moves focus onto the NOW verb
//    ('Deactivate now' / 'Activate now'), and Keep returns it to the
//    row's toggle button (the verb the Enter key would re-fire is
//    always the one under focus) ─────────────────────────────────
const toggleOkEls = useTemplateRef<HTMLButtonElement[]>('toggleOkEls')
const toggleBtnEls = useTemplateRef<HTMLButtonElement[]>('toggleBtnEls')
watch(toggleArmed, async (id, prev) => {
  await nextTick()
  if (id) {
    toggleOkEls.value?.[0]?.focus({ preventScroll: true })
  } else if (prev) {
    toggleBtnEls.value?.find((b) => b.dataset.row === prev)?.focus({ preventScroll: true })
  }
})

/** the dedup 409's verb (U8): reload, then edit the row it named */
async function openExisting(id: string) {
  editingId.value = ''
  creating.value = false
  try {
    const list = await listCustomPatterns(props.project)
    rows.value = list
    const row = list.find((r) => r.id === id)
    if (row) startEdit(row)
  } catch {
    void load()
  }
}

// ── the per-row backfill surface (the zero-match CTA) ─────────────

const backfills = ref<Record<string, PatternBackfillStatus>>({})
const backfillStarting = ref('')
const timers: ReturnType<typeof setTimeout>[] = []

function stopPolls() {
  for (const t of timers) clearTimeout(t)
  timers.length = 0
}
onBeforeUnmount(() => stopPolls())

/** U14: announce only the state CHANGES (start/finish/fail/cancel)
 *  through the polite #tor-live region — the 1s poll ticks never
 *  re-announce */
function backfillWords(st: PatternBackfillStatus): string {
  if (st.state === 'done')
    return `Backfill finished: ${st.attached} attached, ${st.customLinks} evidence link${st.customLinks === 1 ? '' : 's'} written.`
  if (st.state === 'failed') return `Backfill failed: ${st.error || 'the pass stopped'}.`
  if (st.state === 'canceled') return 'Backfill canceled after the current chunk.'
  return `Backfill: ${st.scanned}/${st.total} failure${st.total === 1 ? '' : 's'} re-checked\u2026 ${st.attached} attached, ${st.customLinks} evidence link${st.customLinks === 1 ? '' : 's'}`
}

/** the job's known states (a malformed read stays unset — never a
 *  "undefined/undefined re-checked" line) */
const BACKFILL_STATES: readonly PatternBackfillStatus['state'][] = [
  'idle',
  'running',
  'done',
  'failed',
  'canceled',
]

/** record a status, announcing the one-hop transitions (running →
 *  done/failed/canceled; idle → running) exactly once */
function setBackfill(id: string, st: PatternBackfillStatus) {
  if (!st || !BACKFILL_STATES.includes(st.state)) return
  const prev = backfills.value[id]
  backfills.value[id] = st
  const prevLive = prev?.state ?? 'idle'
  if (prevLive === st.state) return
  if (st.state === 'running' && prevLive === 'idle') announce('Backfill started: re-checking past failures in the background.')
  else if (st.state !== 'running' && prevLive === 'running') announce(backfillWords(st))
}

async function probeBackfills(list: CustomPattern[]) {
  for (const row of list) {
    try {
      setBackfill(row.id, await patternBackfillStatus(props.project, row.id))
    } catch {
      /* decoration over the job — a failed read stays quiet */
    }
  }
}

async function pollBackfill(row: CustomPattern) {
  try {
    const st = await patternBackfillStatus(props.project, row.id)
    setBackfill(row.id, st)
    if (st.state === 'running') {
      timers.push(setTimeout(() => void pollBackfill(row), 1000))
    }
  } catch {
    /* decoration over the job — a failed read stops the poll */
  }
}

async function runBackfill(row: CustomPattern) {
  if (backfillStarting.value) return
  backfillStarting.value = row.id
  try {
    const st = await startPatternBackfill(props.project, row.id)
    setBackfill(row.id, st)
    announce('Backfill started: re-checking past failures in the background.')
    if (st.state === 'running') timers.push(setTimeout(() => void pollBackfill(row), 1000))
  } catch (err) {
    toast.error(`Backfill not started: ${(err as Error).message}`)
  } finally {
    backfillStarting.value = ''
  }
}

async function cancelBackfill(row: CustomPattern) {
  try {
    setBackfill(row.id, await cancelPatternBackfill(props.project, row.id))
    announce('Backfill canceled after the current chunk.')
  } catch (err) {
    toast.error(`Backfill not canceled: ${(err as Error).message}`)
  }
}

/** S7: the CTA needs an ACTIVE row (the job resolves through the
 *  current matcher, which skips inactive patterns); U14: a canceled or
 *  failed run is rerunnable — the button returns after a partial run */
function backfillOffered(row: CustomPattern): boolean {
  if (!row.active) return false
  const st = backfills.value[row.id]
  if (st?.state === 'running') return false
  if (row.matchCount === 0) return true
  return st?.state === 'canceled' || st?.state === 'failed'
}

/** the pair's one-line summary (mono, the side that exists) */
function pairWords(row: CustomPattern): string {
  const m = row.messageRe.split('\n')[0] ?? ''
  const t = row.traceRe.split('\n')[0] ?? ''
  if (m && t) return `msg ${m} · trace ${t}`
  return m || t
}
</script>

<template>
  <div
    class="cps"
    data-testid="custom-patterns-section"
  >
    <button
      type="button"
      class="cps-toggle tor-ring-inset"
      :aria-expanded="open"
      data-testid="custom-patterns-toggle"
      @click="open = !open"
    >
      <span
        class="cps-caret"
        :class="{ open }"
        aria-hidden="true"
      ><TorIcon
        name="chevron-down"
        :size="12"
      /></span>
      <span class="cps-title">Custom patterns</span>
      <span class="cps-byline tor-nums">{{ rows.length }} pattern{{ rows.length === 1 ? '' : 's' }} · they match before generated signatures</span>
    </button>

    <div
      v-if="open"
      class="cps-body"
    >
      <p
        v-if="loading && !rows.length"
        class="cps-note"
        aria-busy="true"
      >
        Loading patterns…
      </p>
      <TorErrorState
        v-else-if="error"
        :message="error"
        guidance="The pattern list could not be loaded."
        @retry="() => void load()"
      />
      <p
        v-else-if="!rows.length && !creating"
        class="cps-note"
        data-testid="custom-patterns-empty"
      >
        No custom patterns yet. A pattern matches before generated
        signatures, and a standalone one creates its own defect.
      </p>

      <template v-else>
        <ul
          class="cps-rows"
          data-testid="custom-patterns-rows"
        >
          <li
            v-for="row in rows"
            :key="row.id"
            class="cps-row"
            :class="{ off: !row.active }"
            :data-testid="`custom-patterns-row-${row.id}`"
            :title="`${row.messageRe}\n${row.traceRe}\n${row.id}`"
          >
            <span class="cps-pair tor-mono">{{ pairWords(row) }}</span>
            <span class="cps-target">
              <template v-if="row.standalone">
                <span
                  class="cps-standalone"
                  title="A standalone pattern: saving created its own defect with it; failures that match go straight there"
                >standalone</span>
              </template>
              <template v-else>
                <TorEntityId
                  :id="row.targetDefectId ?? ''"
                  kind="defect"
                  :state="row.targetState"
                  class="cps-targetid"
                />
              </template>
            </span>
            <!-- U2: a standalone row drops the mode fact — replace and
                 supplement are meaningless without a reference -->
            <span class="cps-facts tor-nums">
              <template v-if="!row.standalone">{{ row.mode }} · auto merge {{ row.autoMerge ? 'on' : 'off' }} · </template>priority {{ row.priority }} · Matched {{ row.matchCount }}<template v-if="row.lastMatchedAt"> · last {{ relTime(row.lastMatchedAt) }}</template>
            </span>
            <span class="cps-verbs">
              <button
                v-if="canTriage && editingId !== row.id"
                type="button"
                class="tor-btn ghost small tor-ring-inset"
                :data-testid="`custom-patterns-edit-${row.id}`"
                @click="startEdit(row)"
              >
                Edit
              </button>
              <template v-if="toggleArmed !== row.id">
                <button
                  v-if="canTriage"
                  ref="toggleBtnEls"
                  type="button"
                  class="tor-btn ghost small tor-ring-inset"
                  :data-row="row.id"
                  :disabled="acting === row.id"
                  :data-testid="`custom-patterns-toggle-active-${row.id}`"
                  :title="row.active
                    ? 'Deactivate: new failures that match stop coming here'
                    : 'Activate: the pattern applies to new failures again'"
                  @click="toggleArmed = row.id"
                >
                  {{ row.active ? 'Deactivate' : 'Activate' }}
                </button>
              </template>
              <template v-else>
                <button
                  ref="toggleOkEls"
                  type="button"
                  class="tor-btn ghost small tor-ring-inset"
                  :disabled="acting === row.id"
                  :data-testid="`custom-patterns-toggle-active-ok-${row.id}`"
                  @click="toggleActive(row)"
                >
                  {{ acting === row.id ? '…' : row.active ? 'Deactivate now' : 'Activate now' }}
                </button>
                <button
                  type="button"
                  class="tor-btn ghost small tor-ring-inset"
                  data-testid="custom-patterns-toggle-active-cancel"
                  @click="toggleArmed = ''"
                >
                  Keep
                </button>
              </template>
              <!-- the replay CTA: active rows only (S7), rerunnable after
                   a canceled or failed run (U14) — gated with the other
                   verbs (round 3's P1-7) -->
              <button
                v-if="canTriage && backfillOffered(row)"
                type="button"
                class="tor-btn ghost small tor-ring-inset"
                :disabled="backfillStarting === row.id"
                :data-testid="`custom-patterns-backfill-${row.id}`"
                title="Re-check the project's past failures through this pattern in the background"
                @click="runBackfill(row)"
              >
                {{ backfillStarting === row.id ? 'Starting…' : 'Run backfill' }}
              </button>
              <button
                v-else-if="canTriage && backfills[row.id]?.state === 'running'"
                type="button"
                class="tor-btn ghost small tor-ring-inset"
                :data-testid="`custom-patterns-backfill-cancel-${row.id}`"
                @click="cancelBackfill(row)"
              >
                Cancel backfill
              </button>
            </span>
            <!-- the armed toggle's consequence, INLINE (U7: never
                 title-only) -->
            <p
              v-if="toggleArmed === row.id"
              class="cps-toggle-copy"
              :data-testid="`custom-patterns-toggle-copy-${row.id}`"
            >
              {{ toggleCopy(row) }}
            </p>
            <p
              v-if="backfills[row.id] && backfills[row.id]!.state !== 'idle'"
              class="cps-backfill tor-nums"
              :data-testid="`custom-patterns-backfill-status-${row.id}`"
            >
              {{ backfillWords(backfills[row.id]!) }}
            </p>
            <!-- round 3's P2: the editor opens UNDER THE EDITED ROW —
                 the reader edits the rule they clicked, not a form
                 appended below every other row -->
            <CustomPatternEditor
              v-if="editingId === row.id"
              :key="`edit-${row.id}`"
              class="cps-rowedit"
              :project="project"
              :pattern="editing"
              data-testid="custom-patterns-edit-editor"
              @saved="onSaved"
              @deleted="onDeleted"
              @open-existing="openExisting"
              @cancel="editingId = ''"
            />
          </li>
        </ul>
      </template>

      <button
        v-if="canTriage && !creating && !editing"
        type="button"
        class="tor-btn ghost small new tor-ring-inset"
        data-testid="custom-patterns-new"
        @click="startCreate"
      >
        <TorIcon
          name="plus"
          :size="12"
        />
        New standalone pattern
      </button>

      <CustomPatternEditor
        v-if="creating"
        :project="project"
        data-testid="custom-patterns-create-editor"
        @saved="onSaved"
        @cancel="creating = false"
      />
    </div>
  </div>
</template>

<style scoped>
.cps {
  display: flex;
  flex-direction: column;
  border-bottom: 1px solid var(--color-border-subtle);
}
.cps-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 6px 10px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
  min-width: 0;
}
.cps-toggle:hover {
  color: var(--color-text-primary);
}
.cps-caret {
  flex: none;
  display: inline-flex;
  transition: transform var(--tor-motion-base) var(--tor-ease-out);
}
.cps-caret.open {
  transform: rotate(180deg);
}
.cps-title {
  font-weight: 600;
  flex: none;
  white-space: nowrap;
}
.cps-byline {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cps-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) 10px var(--tor-space-3);
}
.cps-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cps-error {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.cps-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.cps-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 5px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  flex-wrap: wrap;
}
.cps-row.off .cps-pair,
.cps-row.off .cps-facts {
  opacity: 0.55;
}
.cps-pair {
  flex: 1 1 240px;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.cps-target {
  flex: none;
  color: var(--color-text-secondary);
  font-family: var(--tor-font-mono, monospace);
}
.cps-standalone {
  padding: 0 5px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
}
.cps-facts {
  flex: none;
  color: var(--color-text-muted);
  white-space: nowrap;
}
.cps-verbs {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
/* the buttons ride the base families (.tor-btn ghost small) — no local
 * button chrome (the design-system law) */
.tor-btn.new {
  align-self: flex-start;
}
/* the row's inline editor: a full-width block inside the wrapping li */
.cps-rowedit {
  flex-basis: 100%;
  min-width: 0;
  margin-top: var(--tor-space-2);
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
}
.cps-toggle-copy {
  flex-basis: 100%;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cps-backfill {
  flex-basis: 100%;
  margin: 0;
  color: var(--color-text-muted);
}
</style>
