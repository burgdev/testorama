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
 *
 * THE PLUGIN PROPOSALS AND THE OPT-IN (openspec add-plugin-supplied-rules,
 * task 6; design R-R1, R-R6, R-R10; the web-ui-defects delta): three
 * blocks, each through the anatomy's primitives.
 *
 *   1. THE RULES. The human's rows (authored), the rows a human
 *      accepted (accepted: the human is the author now) and the rows
 *      that ended (revoked: tombstones) stay in the main list. A
 *      plugin-origin row wears its provenance badge (the plugin id and
 *      the key: provenance is never erased) and its author line
 *      ("accepted by …", or what ended it); a revoked row offers no
 *      verb (a PATCH would 409, a DELETE would resurrect the content as
 *      a fresh proposal); no plugin-origin row offers Delete.
 *   2. THE PROPOSALS (a TorSection, "Plugin proposals", the count at
 *      the heading): the rows a plugin proposed and the switch merged
 *      (lifecycle proposed or auto_merged), each a TorListRow with its
 *      CPT- id under the ULID display law (the full id in the title),
 *      the pair, the badge, the author line and the lifecycle fact. The
 *      verbs are Accept (the editor prefilled; its save is the accept)
 *      and Revoke (the ConsequenceStrip carries the consequence in
 *      words). Never auto-merged here: the section proposes, a human
 *      accepts or a project admin flips the switch.
 *   3. THE SWITCH (a TorSection, "Plugin auto-merge"): one switch per
 *      plugin that holds an opt-in row or plugin-origin rules, in the
 *      settings archetype's boolean grammar (LabelKindRegistry.vue: a
 *      button role="switch" with the word inside), under the Settings
 *      autosave model (add-ui-page-anatomy design 10): the switch
 *      writes on its change, the success toast is gone, the answer's
 *      TRUE counts read in place, a refusal shows at the switch and the
 *      last saved state stands. The consequence BEFORE the flip is the
 *      count at the last read ("N proposals waiting, about to be
 *      merged": R-R6, REVIEW ROUND 1, A1). A reader without
 *      plugins:write sees the switch disabled WITH its reason.
 *
 * THE FIVE GUARDS, VISIBLE (design 3): a proposal matches nothing
 * (the lifecycle fact and the group's note); the fence of an
 * auto-merged rule (the note: after every human-authored rule, never
 * over a human-linked defect, suggestions only); the one switch (its
 * note and consequence lines); the audit row per merge (the note; the
 * six actions' labels in customPatterns.ts). The cap is named at the
 * switch (100 live or waiting rules per plugin per project). THE TEXT
 * LAW is the renderer's: every plugin string (the id, the key) renders
 * through interpolation, never markup.
 */
import { computed, nextTick, onMounted, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue'
import { useToastStore } from '@/stores/toast'
import { useAuthStore } from '@/stores/auth'
import { canTriageDefects } from '@/lib/collab'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorSection from '@/components/ui/TorSection.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { announce } from '@/components/ui/layers'
import CustomPatternEditor from '@/components/defects/CustomPatternEditor.vue'
import {
  OPT_INS_NOTE,
  PLUGIN_SWITCH_DISABLED_REASON,
  PROPOSALS_NOTE,
  authorLine,
  canFlipPluginRules,
  isPluginOrigin,
  isProposal,
  lifecycleFact,
  listCustomPatterns,
  listPluginRuleOptIns,
  NOT_A_PROPOSAL_MESSAGE,
  optInConsequence,
  optInFlipWords,
  patternBackfillStatus,
  patternShortId,
  pluginIdOf,
  provenanceWords,
  revokeCustomPattern,
  revokeSentence,
  setPluginRuleOptIn,
  startPatternBackfill,
  cancelPatternBackfill,
  updateCustomPattern,
  type CustomPattern,
  type PatternBackfillStatus,
  type PluginRuleOptIn,
} from '@/components/defects/customPatterns'

const props = defineProps<{
  project: string
}>()

const toast = useToastStore()
const auth = useAuthStore()

// ── the role gates: the triage plane through the SAME shared predicate
//    the result links use (round 3's P1-7); the switch plane mirrors
//    plugins:write at the project plane (R-R6: the project admin's) ──
const canTriage = computed(() => canTriageDefects(auth.profile, props.project))
const canFlip = computed(() => canFlipPluginRules(auth.profile, props.project))

// ── the disclosure + the feed ─────────────────────────────────────

const open = ref(false)
const rows = ref<CustomPattern[]>([])
/** the switches, one per plugin (the opt-in read; a failed read leaves them empty) */
const optins = ref<PluginRuleOptIn[]>([])
const loading = ref(false)
const error = ref('')
/** the opt-in read's own failure: the rules list stays, the switches say so */
const optinsError = ref('')
let seq = 0

/** the three groups: the human's list, the proposals, nothing else */
const proposals = computed(() => rows.value.filter(isProposal))
const humanRows = computed(() => rows.value.filter((r) => !isProposal(r)))
const hasPluginRows = computed(() => rows.value.some(isPluginOrigin))

/** the disclosure's byline: the patterns apart from the proposals (guard
 *  0 at the count itself: a proposal matches nothing, so it is no
 *  pattern; only proposals: the count names them and says so) */
const byline = computed(() => {
  const n = humanRows.value.length
  const p = proposals.value.length
  const plural = (k: number, word: string) => `${k} ${word}${k === 1 ? '' : 's'}`
  if (!n && p) return `${plural(p, 'plugin proposal')} · none matches until accepted`
  const tail = p ? ` · ${plural(p, 'plugin proposal')}` : ''
  return `${plural(n, 'pattern')} · they match before generated signatures${tail}`
})

async function load() {
  const mySeq = ++seq
  loading.value = true
  error.value = ''
  optinsError.value = ''
  try {
    // both reads at once: the switches' waiting counts and the rows come
    // from the same instant (the count at the LAST read, R-R6)
    const [list, switches] = await Promise.all([
      listCustomPatterns(props.project),
      listPluginRuleOptIns(props.project).catch((err: Error) => {
        if (mySeq === seq) optinsError.value = err.message
        return [] as PluginRuleOptIn[]
      }),
    ])
    if (mySeq !== seq) return
    rows.value = list
    optins.value = switches
    // S7: a job started before a reload is picked up on open through
    // the status endpoint (the PatternEditor's own law)
    if (open.value) void probeBackfills(list)
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
    rows.value = []
    optins.value = []
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => props.project,
  () => {
    editingId.value = ''
    creating.value = false
    acceptingId.value = ''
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
/** the proposal under its accept editor ('' = none) */
const acceptingId = ref('')
const acting = ref('')
/** the activate/deactivate two-step (the row id armed) */
const toggleArmed = ref('')
/** the row-level edit editor's row */
const editing = computed(() => rows.value.find((r) => r.id === editingId.value) ?? null)

function startCreate() {
  creating.value = true
  editingId.value = ''
  acceptingId.value = ''
}

function startEdit(row: CustomPattern) {
  editingId.value = row.id
  creating.value = false
  acceptingId.value = ''
}

/** Accept: the editor opens under the proposal, prefilled; its save is
 *  the accept (R-R10). Only a proposal (proposed or auto_merged) opens
 *  it: an accepted row is the human's and edits in place, a revoked one
 *  offers nothing. */
function startAccept(row: CustomPattern) {
  if (!isProposal(row)) return
  acceptingId.value = row.id
  editingId.value = ''
  creating.value = false
  revokingId.value = ''
}

function onSaved() {
  editingId.value = ''
  acceptingId.value = ''
  creating.value = false
  void load()
}

function onDeleted() {
  editingId.value = ''
  void load()
}

/** the editor's row moved on under it (a 409 pattern-not-a-proposal):
 *  re-read; the row reads as it is now. Still a proposal (the server's
 *  refusal named a racing tab, the row is waiting again): the editor
 *  stays with its inline error. Gone from the group (accepted or
 *  revoked elsewhere): the editor went with the re-read, so the reader
 *  learns why here. */
async function onRefresh(id: string) {
  await load()
  const row = rows.value.find((r) => r.id === id)
  if (!row || !isProposal(row)) {
    acceptingId.value = ''
    toast.error(NOT_A_PROPOSAL_MESSAGE)
  }
}

/** the armed toggle's consequence, inline (U7: never title-only) */
function toggleCopy(row: CustomPattern): string {
  return row.active
    ? 'Deactivate: new failures that match stop coming here and follow normal matching again. Results it already routed keep their links.'
    : 'Activate: the pattern applies to new failures again (a colliding active pair is refused).'
}

/** a main-list row's verbs: a revoked row is a tombstone and offers none
 *  (a PATCH would 409 pattern-not-a-proposal; a DELETE would hand the
 *  content back as a fresh proposal at the plugin's next start) */
function rowHasVerbs(row: CustomPattern): boolean {
  return row.lifecycle !== 'revoked'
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
  acceptingId.value = ''
  try {
    const list = await listCustomPatterns(props.project)
    rows.value = list
    const row = list.find((r) => r.id === id)
    if (row) startEdit(row)
  } catch {
    void load()
  }
}

// ── Revoke on a proposal (R-R10: the tombstone) ───────────────────

/** the proposal under its revoke confirm ('' = none) */
const revokingId = ref('')
const revokeBtnEls = useTemplateRef<HTMLButtonElement[]>('revokeBtnEls')

async function revoke(row: CustomPattern) {
  if (acting.value) return
  acting.value = row.id
  try {
    await revokeCustomPattern(props.project, row.id)
    announce('Rule revoked: the content stays away.')
    revokingId.value = ''
    await load()
  } catch (err) {
    toast.error(`Rule not revoked: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

/** the strip's focus law (the toggle's, round 3's P1-6): Cancel returns
 *  focus to the row's Revoke verb; a confirmed revoke lands on the
 *  re-read list with nothing to return to */
watch(revokingId, async (id, prev) => {
  await nextTick()
  if (!id && prev) revokeBtnEls.value?.find((b) => b.dataset.row === prev)?.focus({ preventScroll: true })
})

// ── the opt-in switch (R-R6; the autosave model, design 10) ───────

/** the plugin id whose PUT is in flight (its switch reads busy) */
const flipping = ref('')
/** the last flip's answer in words, per plugin (the TRUE counts) */
const flipResults = ref<Record<string, string>>({})
/** a refused flip's error, per plugin (shown AT the switch) */
const flipErrors = ref<Record<string, string>>({})

/** the switch row's facts line: how many wait, how many merged, who set
 *  the switch and when (never set: OFF is the default, the absent row) */
function optInFacts(o: PluginRuleOptIn): string {
  const set = o.setBy ? `set by ${o.setBy}${relTime(o.setAt) ? ` · ${relTime(o.setAt)}` : ''}` : 'never set (off by default)'
  return `${o.waiting} waiting · ${o.merged} merged · ${set}`
}

/** the switch's consequence line, by state (R-R6: the count at the last
 *  read before the flip; the answer's true counts after it) */
function switchTitle(o: PluginRuleOptIn): string {
  return o.autoMerge
    ? 'Turn off: every auto-merged rule of this plugin is revoked at once'
    : 'Turn on: the waiting proposals of this plugin merge at once'
}

/** one PUT on the change; the list re-reads so the rows, the waiting
 *  counts and the switch's own word come from the server (never a lying
 *  local state). No success toast (design 10): the answer's counts read
 *  in place, through a status region. */
async function flipOptIn(o: PluginRuleOptIn) {
  if (!canFlip.value || flipping.value) return
  const on = !o.autoMerge
  flipping.value = o.pluginId
  flipErrors.value = { ...flipErrors.value, [o.pluginId]: '' }
  try {
    const out = await setPluginRuleOptIn(props.project, o.pluginId, on)
    flipResults.value = { ...flipResults.value, [o.pluginId]: optInFlipWords(out, on) }
    await load()
  } catch (err) {
    // the server's word is final: the switch stays at the last saved
    // state and the refusal reads at the switch
    flipErrors.value = { ...flipErrors.value, [o.pluginId]: (err as Error).message }
  } finally {
    flipping.value = ''
  }
}

/** the switches block renders when a plugin holds a switch, or when the
 *  read failed over plugins that hold rows (the error says so, with the
 *  retry) */
const showOptIns = computed(() => optins.value.length > 0 || (!!optinsError.value && hasPluginRows.value))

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
  return `Backfill: ${st.scanned}/${st.total} failure${st.total === 1 ? '' : 's'} re-checked… ${st.attached} attached, ${st.customLinks} evidence link${st.customLinks === 1 ? '' : 's'}`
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
      <span class="cps-byline tor-nums">{{ byline }}</span>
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
        v-else-if="!rows.length && !creating && !showOptIns"
        class="cps-note"
        data-testid="custom-patterns-empty"
      >
        No custom patterns yet. A pattern matches before generated
        signatures, and a standalone one creates its own defect.
      </p>

      <template v-else>
        <!-- 1. THE RULES: the human's rows, the accepted and the revoked -->
        <ul
          v-if="humanRows.length"
          class="cps-rows"
          data-testid="custom-patterns-rows"
        >
          <li
            v-for="row in humanRows"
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
            <!-- the provenance badge (the plugin id and the key) and the
                 author line on a plugin-origin row: provenance is never
                 erased, whoever authored it since -->
            <template v-if="isPluginOrigin(row)">
              <span
                class="cps-prov"
                :title="provenanceWords(row)"
                :data-testid="`custom-patterns-provenance-${row.id}`"
              ><span class="cps-prov-id">plugin {{ pluginIdOf(row.proposedBy) }}</span><span
                v-if="row.ruleKey"
                class="cps-prov-sep"
              > · </span><span
                v-if="row.ruleKey"
                class="cps-prov-key"
              >{{ row.ruleKey }}</span></span>
              <span
                class="cps-author"
                :title="authorLine(row)"
                :data-testid="`custom-patterns-author-${row.id}`"
              >{{ authorLine(row) }}</span>
            </template>
            <!-- U2: a standalone row drops the mode fact — replace and
                 supplement are meaningless without a reference -->
            <span class="cps-facts tor-nums">
              <template v-if="!row.standalone">{{ row.mode }} · auto merge {{ row.autoMerge ? 'on' : 'off' }} · </template>priority {{ row.priority }} · Matched {{ row.matchCount }}<template v-if="row.lastMatchedAt"> · last {{ relTime(row.lastMatchedAt) }}</template>
            </span>
            <span
              v-if="rowHasVerbs(row)"
              class="cps-verbs"
            >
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

        <button
          v-if="canTriage && !creating && !editing && !acceptingId"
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

        <!-- 2. THE PROPOSALS: the plugin's rows, waiting or merged by the
             switch; a TorSection (the count at the heading), the rows on
             TorListRow (two lines: the id, the pair, the count and the
             verbs; the badge, the author and the lifecycle fact) -->
        <TorSection
          v-if="proposals.length"
          class="cps-group"
          title="Plugin proposals"
          :count="proposals.length"
          data-testid="plugin-proposals"
        >
          <p
            class="cps-note"
            data-testid="plugin-proposals-note"
          >
            {{ PROPOSALS_NOTE }}
          </p>
          <ul
            class="cps-proposals"
            data-testid="plugin-proposals-rows"
          >
            <template
              v-for="row in proposals"
              :key="row.id"
            >
              <TorListRow
                class="cps-proposal"
                :lines="[['id', 'title'], ['meta', 'actions']]"
                separated
                :data-testid="`plugin-proposal-${row.id}`"
                :title="row.lifecycle === 'auto_merged' ? provenanceWords(row) : undefined"
              >
                <template #id>
                  <span
                    class="cps-pid tor-nums tor-mono"
                    :data-testid="`plugin-proposal-id-${row.id}`"
                    :title="row.id"
                  >{{ patternShortId(row.id) }}</span>
                </template>
                <template #title>
                  <span
                    class="cps-pair tor-mono"
                    :title="`${row.messageRe}\n${row.traceRe}`"
                  >{{ pairWords(row) }}</span>
                </template>
                <template #actions>
                  <template v-if="canTriage && acceptingId !== row.id">
                    <button
                      type="button"
                      class="tor-btn ghost small tor-ring-inset"
                      :data-testid="`plugin-proposal-accept-${row.id}`"
                      :title="row.lifecycle === 'auto_merged'
                        ? 'Accept: you become its author and the rule leaves the switch\u2019s fence'
                        : 'Accept: the editor opens with the proposal\u2019s pair; saving makes you its author'"
                      @click="startAccept(row)"
                    >
                      Accept
                    </button>
                    <button
                      v-if="revokingId !== row.id"
                      ref="revokeBtnEls"
                      type="button"
                      class="tor-btn ghost small tor-ring-inset"
                      :data-row="row.id"
                      :disabled="acting === row.id"
                      :data-testid="`plugin-proposal-revoke-${row.id}`"
                      title="Revoke: the content stays away for good"
                      @click="revokingId = row.id"
                    >
                      Revoke
                    </button>
                  </template>
                </template>
                <template #meta>
                  <span class="cps-pmeta">
                    <!-- THE STATE CHIP, first and never giving way (the UI
                         review's P0): a rule that is ACTING is told from one
                         that matches nothing by the word, on the badge's chip
                         grammar; .on repeats the switch's own accent -->
                    <span
                      class="cps-state"
                      :class="{ on: row.lifecycle === 'auto_merged' }"
                      :title="lifecycleFact(row)"
                      :data-testid="`plugin-proposal-state-${row.id}`"
                    >{{ row.lifecycle === 'auto_merged' ? 'auto-merged' : 'proposed' }}</span>
                    <!-- THE BADGE DROPS OFF MERGED ROWS (fix-micro-2026-12-04
                         item 6, the UI re-check's P2): on a merged row the
                         chip's longer word, Matched N and the two verbs on
                         the same line leave the 350px pane no room for a whole
                         key, and the shrunk badge painted a clip that read as
                         a fragment ("· ru" at 1440, "p · rule-3" at 390); a
                         fragment is worse than nothing, so the row carries
                         the plugin id and the key on its title instead -->
                    <span
                      v-if="row.lifecycle !== 'auto_merged'"
                      class="cps-prov"
                      :title="provenanceWords(row)"
                      :data-testid="`plugin-proposal-badge-${row.id}`"
                    ><span class="cps-prov-id">plugin {{ pluginIdOf(row.proposedBy) }}</span><span
                      v-if="row.ruleKey"
                      class="cps-prov-sep"
                    > · </span><span
                      v-if="row.ruleKey"
                      class="cps-prov-key"
                    >{{ row.ruleKey }}</span></span>
                    <span
                      class="cps-author"
                      :title="authorLine(row)"
                      :data-testid="`plugin-proposal-author-${row.id}`"
                    >{{ authorLine(row) }}</span>
                    <span
                      v-if="row.lifecycle === 'auto_merged'"
                      class="cps-facts tor-nums"
                    >Matched {{ row.matchCount }}</span>
                    <span class="cps-fact">{{ lifecycleFact(row) }}</span>
                  </span>
                </template>
              </TorListRow>
              <!-- the accept editor opens UNDER THE PROPOSAL (the edit
                   editor's law, round 3's P2) -->
              <li
                v-if="acceptingId === row.id"
                class="cps-rowedit-host"
              >
                <CustomPatternEditor
                  :key="`accept-${row.id}`"
                  class="cps-rowedit"
                  :project="project"
                  :pattern="row"
                  data-testid="plugin-proposal-editor"
                  @saved="onSaved"
                  @refresh="onRefresh"
                  @open-existing="openExisting"
                  @cancel="acceptingId = ''"
                />
              </li>
              <!-- the revoke confirm, in place under the row -->
              <li
                v-if="revokingId === row.id"
                class="cps-rowedit-host"
              >
                <ConsequenceStrip
                  label="Confirm revoking the rule"
                  testid="plugin-proposal-revoke-confirm"
                  :copy="revokeSentence(row)"
                  verb="Revoke"
                  verb-testid="plugin-proposal-revoke-ok"
                  :busy="acting === row.id"
                  @confirm="revoke(row)"
                  @cancel="revokingId = ''"
                />
              </li>
            </template>
          </ul>
        </TorSection>

        <!-- 3. THE SWITCH: the project admin's, one per plugin (R-R6) -->
        <TorSection
          v-if="showOptIns"
          class="cps-group"
          title="Plugin auto-merge"
          :count="optins.length"
          data-testid="plugin-opt-ins"
        >
          <p
            class="cps-note"
            data-testid="plugin-opt-ins-note"
          >
            {{ OPT_INS_NOTE }}
          </p>
          <TorErrorState
            v-if="optinsError && !optins.length"
            :message="optinsError"
            guidance="The plugin switches could not be loaded."
            data-testid="plugin-opt-ins-error"
            @retry="() => void load()"
          />
          <ul
            v-else
            class="cps-optins"
            data-testid="plugin-opt-in-rows"
          >
            <li
              v-for="o in optins"
              :key="o.pluginId"
              class="cps-optin"
              :class="{ on: o.autoMerge }"
              :data-testid="`plugin-opt-in-${o.pluginId}`"
            >
              <div class="cps-optin-head">
                <!-- the settings archetype's boolean control: a button
                     role="switch" with the WORD inside (status is never
                     color alone); disabled WITH its reason for a reader
                     who cannot flip it -->
                <button
                  type="button"
                  role="switch"
                  class="cps-switch tor-ring-inset tor-hit"
                  :class="{ on: o.autoMerge }"
                  :aria-checked="o.autoMerge"
                  :aria-disabled="!canFlip || undefined"
                  :aria-label="`Auto-merge proposals of ${o.pluginId}`"
                  :disabled="!canFlip || flipping === o.pluginId"
                  :title="switchTitle(o)"
                  :data-testid="`plugin-opt-in-switch-${o.pluginId}`"
                  @click="flipOptIn(o)"
                >
                  {{ o.autoMerge ? 'on' : 'off' }}
                </button>
                <span
                  class="cps-optin-id tor-mono"
                  :title="o.pluginId"
                >{{ o.pluginId }}</span>
              </div>
              <p class="cps-optin-facts tor-nums">
                {{ optInFacts(o) }}
              </p>
              <p
                class="cps-optin-consequence"
                :data-testid="`plugin-opt-in-consequence-${o.pluginId}`"
              >
                {{ optInConsequence(o) }}
              </p>
              <p
                v-if="!canFlip"
                class="cps-optin-reason"
                :data-testid="`plugin-opt-in-reason-${o.pluginId}`"
              >
                {{ PLUGIN_SWITCH_DISABLED_REASON }}
              </p>
              <p
                v-if="flipResults[o.pluginId]"
                class="cps-optin-result tor-nums"
                role="status"
                :data-testid="`plugin-opt-in-result-${o.pluginId}`"
              >
                {{ flipResults[o.pluginId] }}
              </p>
              <p
                v-if="flipErrors[o.pluginId]"
                class="cps-err"
                role="alert"
                :data-testid="`plugin-opt-in-error-${o.pluginId}`"
              >
                Switch not flipped: {{ flipErrors[o.pluginId] }}
              </p>
            </li>
          </ul>
        </TorSection>
      </template>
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
.cps-error,
.cps-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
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

/* ── the provenance badge and the author line (a plugin-origin row,
   everywhere): the plugin state chip's grammar (STYLEGUIDE.md "The
   plugin state chips": a bordered badge, the word inside, the control
   fill, secondary text on it — L21's fill tier) ─────────────────── */
.cps-prov {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  font-weight: 500;
  line-height: 18px;
  white-space: nowrap;
}
.cps-author {
  flex: none;
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.cps-fact {
  color: var(--color-text-muted);
  white-space: nowrap;
}

/* ── the proposals group and the switch block: TorSection owns the
   heading, the count badge and the rule between sections ────────── */
.cps-group {
  margin-top: var(--tor-space-1);
}
.cps-proposals {
  list-style: none;
  margin: 0;
  margin-top: var(--tor-space-2);
  padding: 0;
  display: flex;
  flex-direction: column;
}
/* the rows sit in the section's column: TorListRow's own side padding
   came on top of the host's and inset the ids and the verbs from the
   heading, the note and the human row (the UI review's item 6); the
   rows are not activatable, so there is no hover band to pad */
.cps-proposal {
  padding-inline: 0;
}
/* the proposal row's two lines: the id and the pair ALONE on the first (the
   pair is the content the reader judges before accepting: in this pane,
   350px wide at 1440 and the viewport's width at 390, it never shares a
   line with a verb, which squeezed it to "msg ^tim…" in the evidence);
   the pair takes the title's stretch and ellipsizes (TorListRow's own
   law). The second line: the provenance (the badge, the author, the
   match count, the lifecycle fact) as the FLEXIBLE member that
   ellipsizes before the verbs at its end: the registry row's and the
   Cases row's same override (a full fact never pushes the verbs off) */
.cps-proposal :deep(.tor-list-row-meta) {
  flex: 1 1 auto;
  min-width: 0;
}
.cps-pid {
  color: var(--color-text-secondary);
}
.cps-proposal .cps-pair {
  flex: 1 1 auto;
  min-width: 0;
}
.cps-pmeta {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  color: var(--color-text-secondary);
}
/* the provenance line's laws (the UI review's item 1): the state chip
   and the match count NEVER give way (flex: none, no ellipsis: a status
   and a count are read whole or not at all); the other members give way
   in the order the reader may lose them, the heaviest shrink weight
   carrying the loss: the lifecycle fact first (10: the group's note says
   it again), then the author line (2), then the badge (1). A flex item
   ellipsizes only with a zero min-width and a block box of its own */
.cps-pmeta > * {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.cps-pmeta > .cps-state,
.cps-pmeta > .cps-facts {
  flex: none;
  overflow: visible;
  text-overflow: clip;
}
.cps-pmeta > .cps-prov {
  flex: 0 1 auto;
}
.cps-pmeta > .cps-author {
  flex: 0 2 auto;
  display: block;
  /* the line gives way, never below its first word (fix-micro-2026-12-04
   * item 6, the UI re-check's P2): seven characters keep "author:" whole
   * at every width, where the 390 fragment "au…" read as nothing */
  min-width: 7ch;
}
.cps-pmeta > .cps-fact {
  flex: 0 10 auto;
}
/* THE STATE CHIP: the badge's chip grammar (the word inside, the control
   fill, L21's secondary on it); .on repeats the switch's own accent so
   an auto-merged rule ties to the control that merged it. The word
   carries the state; the colour only repeats it */
.cps-state {
  flex: none;
  display: inline-flex;
  align-items: center;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  font-weight: 500;
  line-height: 18px;
  white-space: nowrap;
}
.cps-state.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* inside the badge the plugin id gives way BEFORE the key (the key is
   the rule's identity inside its plugin: "plugin testorama.jour… ·
   rule-3" keeps it where one ellipsis at the end lost it); the badge
   itself stays the inline-flex chip, its whole text on the title */
.cps-prov-id {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.cps-prov-key,
.cps-prov-sep {
  flex: none;
}
/* the editor and the strip under a proposal: full-width blocks */
.cps-rowedit-host {
  display: block;
  padding: 0 0 var(--tor-space-2) var(--tor-space-3);
}
.cps-rowedit-host .cps-rowedit {
  margin-top: 0;
}

/* ── the switch: the settings archetype's boolean grammar
   (LabelKindRegistry.vue's .offer: a bordered control, the word inside;
   on = the accent border and fill). L21: secondary on the fill. ──── */
.cps-optins {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.cps-optin {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  padding: var(--tor-space-2) 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.cps-optin:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}
.cps-optin-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  font-size: var(--tor-text-xs);
}
.cps-switch {
  flex: none;
  min-width: 36px;
  padding: 1px 9px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
  text-align: center;
}
.cps-switch:hover:not(:disabled) {
  color: var(--color-text-primary);
}
.cps-switch.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.cps-switch:disabled {
  cursor: default;
  color: var(--color-text-muted);
}
/* the id shares the switch's line (the UI review's item 2: a control
   cut from its plugin reads as a stray chip): it takes the line's rest
   and ellipsizes, its whole self on the title, never a mid-token break */
.cps-optin-id {
  flex: 1 1 0;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
}
/* the facts, a line of their own under the head */
.cps-optin-facts {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.cps-optin-consequence {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cps-optin-reason {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cps-optin-result {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
</style>
