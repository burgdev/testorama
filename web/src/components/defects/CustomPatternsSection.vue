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
 * and owns its feed. The one thing a host may hand in is that feed's
 * FIRST read, started with the page's own (`takeFirstRead`).
 *
 * AT ZERO IT LEAVES THE LIST (openspec simplify-defects-list, R6): the
 * section renders while there is a pattern, a proposal or a switch,
 * while the patterns' read has failed, or while it is open (`shown`);
 * otherwise it renders nothing and the lane's menu holds "Custom
 * patterns", which opens it in place (`reveal`). Closing it when there
 * is nothing to show emits `dismissed`: the host takes the focus.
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
 *      the heading), GROUPED BY PLUGIN (the master's ruling on the UI
 *      review of record, round 3, P1-1): one sub-row per plugin carries
 *      the plugin's id ONCE, whole (it ellipsizes only past the pane,
 *      the same id on its title), and its count in the switch block's
 *      words; the rows under it are TorListRows with their CPT- id under
 *      the ULID display law (the full id in the title), the pair, the
 *      state chip, the KEY alone as their badge, the match count on an
 *      auto-merged row and the verbs. No author line and no lifecycle
 *      fact on the row (the sub-row names the author; the group's note
 *      states both facts): at the 350px pane they shrank to fragments
 *      ("ı", "author:…", a clipped "Matched"). Line 2 WRAPS, it never
 *      clips: a member is whole or on its own meta line. The verbs are
 *      Accept (the editor prefilled; its save is the accept) and Revoke
 *      (the ConsequenceStrip carries the consequence in words). Never
 *      auto-merged here: the section proposes, a human accepts or a
 *      project admin flips the switch. THE FOCUS LAW (round 3, P1-4 and
 *      P2-8): opening the accept editor focuses its message field;
 *      Cancel or Escape returns focus to the row's Accept; a landed
 *      accept, a confirmed revoke or a row that moved on lands focus on
 *      the next proposal's Accept, never the body.
 *   3. THE SWITCH (a TorSection, "Plugin auto-merge"): one switch per
 *      plugin that holds an opt-in row or plugin-origin rules, in the
 *      settings archetype's boolean grammar (LabelKindRegistry.vue: a
 *      button role="switch" with the word inside), under the Settings
 *      autosave model (add-ui-page-anatomy design 10): the switch
 *      writes on its change, the success toast is gone, the answer's
 *      TRUE counts read in place, a refusal shows at the switch and the
 *      last saved state stands. A flip in flight keeps the switch
 *      FOCUSABLE (aria-disabled and aria-busy, never `disabled`: a
 *      disabled button drops keyboard focus to the body, round 3's P1-3)
 *      and refuses the re-entry itself. The consequence BEFORE the flip is
 *      the count at the last read ("N proposals waiting, about to be
 *      merged": R-R6, REVIEW ROUND 1, A1). A reader without
 *      plugins:write sees the switch disabled WITH its reason, and that
 *      reason is its title (never the action it cannot take, P2-7); the
 *      switch is described by its consequence and reason lines.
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
import { computed, nextTick, onMounted, onBeforeUnmount, ref, useId, useTemplateRef, watch } from 'vue'
import { useToastStore } from '@/stores/toast'
import { useAuthStore } from '@/stores/auth'
import { canTriageDefects } from '@/lib/collab'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import { useViewport } from '@/lib/viewport'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import { useErrorCopy } from '@/composables/useErrorCopy'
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
  groupProposals,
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
  proposalTitle,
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
  /** THE HOST'S EARLY READ (openspec simplify-defects-list, R6): the
   *  Defects page starts the section's first read with its own first
   *  reads, and the section takes it here, once. A host that passes none
   *  (the report's Defects tab) has the section ask on its mount */
  takeFirstRead?: () => {
    project: string
    list: Promise<CustomPattern[]>
    optins: Promise<PluginRuleOptIn[]>
  } | null
}>()

const emit = defineEmits<{
  /** the opened section of a project with nothing to show was closed and
   *  left the page: the host takes the focus */
  dismissed: []
}>()

const toast = useToastStore()
const auth = useAuthStore()
const rootEl = useTemplateRef<HTMLElement>('rootEl')

/** focus the first element a selector names inside the section, after the
 *  DOM settled; false when nothing matches (the caller falls back). The
 *  element is scrolled into view to its nearest edge, instantly, because
 *  this is a focus RETURN (fix-micro-2026-12-05, fix rounds 1 and 2, U1):
 *  the collapse of an editor or a strip leaves the verb it returns to
 *  above the scroller's top, the editor's own height having scrolled it
 *  down; every return in this section reveals its target. The three OPENS
 *  pass `false`: the reader just pressed the verb and the editor opens
 *  under it, so an open never scrolls. */
function focusIn(selector: string, reveal = true): boolean {
  const el = rootEl.value?.querySelector<HTMLElement>(selector)
  if (!el) return false
  el.focus({ preventScroll: true })
  if (reveal) el.scrollIntoView?.({ block: 'nearest' })
  return true
}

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
/** the list's load failure, kept as THROWN (an ApiError carries its status):
 *  the error state's copy is derived BY FAILURE KIND through `useErrorCopy`
 *  (fix-error-copy-by-kind-everywhere, R4: the operation rides the title's
 *  `what`, the kind's hint under it) */
const { failure: error, copy: errorCopy } = useErrorCopy('Custom patterns unavailable')
/** the opt-in read's own failure: the rules list stays, the switches say so
 *  (the same shape, its own instance: the two share nothing) */
const { failure: optinsError, copy: optinsCopy } = useErrorCopy('Plugin switches unavailable')
/** the first read landed (a RE-read never swaps the body for the loading
 *  paragraph: over an empty list that unmounted the switch block and
 *  re-mounted new elements, dropping the keyboard's focus to the body
 *  after a flip, round 3's P1-3's second cause, found by its own pin) */
const primed = ref(false)
let seq = 0

/** the three groups: the human's list, the proposals, nothing else.
 *  THE MAIN LIST'S ORDER (round 3's P2-9): the live rows first (the
 *  human's, the accepted), the tombstones after them (a revoked rule
 *  matches nothing and offers no verb: it never leads the list); the
 *  server's order holds inside each half */
const proposals = computed(() => rows.value.filter(isProposal))
const humanRows = computed(() => {
  const live = rows.value.filter((r) => !isProposal(r) && r.lifecycle !== 'revoked')
  const revoked = rows.value.filter((r) => !isProposal(r) && r.lifecycle === 'revoked')
  return [...live, ...revoked]
})
const hasPluginRows = computed(() => rows.value.some(isPluginOrigin))
/** the proposals, one sub-row per plugin (the master's ruling, round 3) */
const proposalGroups = computed(() => groupProposals(rows.value))

/** the disclosure's byline: the count before the explanation (round 3's
 *  P2-5: collapsed, the count is the only sign that proposals wait), the
 *  patterns apart from the proposals (guard 0 at the count itself: a
 *  proposal matches nothing, so it is no pattern; only proposals: the
 *  count names them and says so) */
/** M17 (unify-defects-runs-anatomy): at the compact tier the
 *  disclosure reads the chevron, the name and a COUNT BADGE; the byline
 *  moves inside the opened body. The badge reads the proposals' count
 *  when any wait, in words ("2 plugin proposals": P2-5's law, collapsed
 *  the count is the only sign they wait), else the patterns' count */
const { compact } = useViewport()
const badge = computed(() => {
  const p = proposals.value.length
  if (p) return `${p} plugin proposal${p === 1 ? '' : 's'}`
  return String(humanRows.value.filter((r) => r.lifecycle !== 'revoked').length)
})
const badgeLabel = computed(() => {
  if (proposals.value.length) return badge.value
  const n = Number(badge.value)
  return `${n} pattern${n === 1 ? '' : 's'}`
})

/** a failed read of the patterns says so where the count stands, never
 *  "0 patterns" (R6) */
const READ_FAILED = 'could not be loaded'
/** the patterns are counted: the read answered and did not fail */
const counted = computed(() => primed.value && !error.value)

/** SHOWN WHILE THERE IS SOMETHING TO SHOW (openspec
 *  simplify-defects-list, R6): a pattern, a proposal or a switch, a
 *  failed read of the patterns, or the opened body. A project with none
 *  has no section above its rows; the lane's menu holds its name */
const shown = computed(
  () => open.value || !!error.value || (primed.value && (rows.value.length > 0 || optins.value.length > 0)),
)

/** the menu's way in: render the section opened, the focus on its toggle */
async function reveal() {
  open.value = true
  await nextTick()
  await nextTick()
  focusIn('[data-testid="custom-patterns-toggle"]')
}

function onToggle() {
  open.value = !open.value
  if (!shown.value) emit('dismissed')
}

const byline = computed(() => {
  // LIVE rows only (the UI review of record, round 5, B): a revoked
  // rule is a tombstone that matches nothing, so it is no pattern: after
  // a switch-off the byline never counts the rules it revoked
  const n = humanRows.value.filter((r) => r.lifecycle !== 'revoked').length
  const p = proposals.value.length
  const plural = (k: number, word: string) => `${k} ${word}${k === 1 ? '' : 's'}`
  if (!n && p) return `${plural(p, 'plugin proposal')} · none matches until accepted`
  const parts = [plural(n, 'pattern')]
  if (p) parts.push(plural(p, 'plugin proposal'))
  parts.push('they match before generated signatures')
  return parts.join(' · ')
})

async function load(handed?: ReturnType<NonNullable<typeof props.takeFirstRead>>) {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  optinsError.value = null
  try {
    // both reads at once: the switches' waiting counts and the rows come
    // from the same instant (the count at the LAST read, R-R6)
    const [list, switches] = await Promise.all([
      handed?.list ?? listCustomPatterns(props.project),
      (handed?.optins ?? listPluginRuleOptIns(props.project)).catch((err: unknown) => {
        // the thrown value, whole: the status reaches the kind table
        if (mySeq === seq) optinsError.value = err
        return [] as PluginRuleOptIn[]
      }),
    ])
    if (mySeq !== seq) return
    rows.value = list
    optins.value = switches
    primed.value = true
    // S7: a job started before a reload is picked up on open through
    // the status endpoint (the PatternEditor's own law)
    if (open.value) void probeBackfills(list)
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err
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
    primed.value = false
    void load()
  },
)
onMounted(() => {
  const handed = props.takeFirstRead?.()
  void load(handed?.project === props.project ? handed : undefined)
})

/** opening the disclosure probes the rows' job status once (a running
 *  backfill from before the reload shows with its cancel verb) */
watch(open, (on) => {
  if (on && !loading.value) void probeBackfills(rows.value)
})

// an outside change (a save on the Signature tab, a merge) refreshes
// the list when the disclosure is open
defineExpose({
  refresh: () => void load(),
  shown,
  reveal,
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

/** THE CREATE VERB'S FOCUS LAW (fix-micro-2026-12-05; the plugin
 *  rules' UI review of record, round 6, Q2: the item-8 law applied to
 *  New): the v-if swap drops the clicked New button, so the editor's
 *  MESSAGE FIELD takes focus once it is mounted (it dropped to the
 *  body). */
async function startCreate() {
  creating.value = true
  editingId.value = ''
  acceptingId.value = ''
  await nextTick()
  focusIn('[data-testid="custom-patterns-create-editor"] [data-testid="custom-pattern-msg-input"]', false)
}

/** Cancel in the create editor: New takes focus back (the editor's
 *  v-if re-mounted it), revealed like every return: the editor's height
 *  had scrolled it out of view */
function cancelCreate() {
  creating.value = false
  void nextTick(() => focusIn('[data-testid="custom-patterns-new"]'))
}

/** THE HUMAN EDIT VERB'S FOCUS LAW (the UI review of record, round 3's
 *  note and round 5: the accept's law, applied to Edit): the editor
 *  opens in the row, the clicked Edit is gone with the v-if, so the
 *  editor's MESSAGE FIELD takes focus; Cancel and a landed save return
 *  it to the row's Edit (cancelEdit, onSaved), a delete to the section's
 *  toggle (onDeleted). Never the body. */
async function startEdit(row: CustomPattern) {
  editingId.value = row.id
  creating.value = false
  acceptingId.value = ''
  await nextTick()
  focusIn('[data-testid="custom-patterns-edit-editor"] [data-testid="custom-pattern-msg-input"]', false)
}

/** Cancel in the row's editor: the row's Edit takes focus back */
function cancelEdit(id: string) {
  editingId.value = ''
  void nextTick(() => focusIn(`[data-testid="custom-patterns-edit-${id}"]`))
}

/** Accept: the editor opens under the proposal, prefilled; its save is
 *  the accept (R-R10). Only a proposal (proposed or auto_merged) opens
 *  it: an accepted row is the human's and edits in place, a revoked one
 *  offers nothing. THE FOCUS LAW (round 3's P1-4): the v-if swap drops
 *  the clicked button, so the editor's MESSAGE FIELD takes focus once it
 *  is mounted (never the body). */
async function startAccept(row: CustomPattern) {
  if (!isProposal(row)) return
  acceptingId.value = row.id
  editingId.value = ''
  creating.value = false
  revokingId.value = ''
  await nextTick()
  focusIn('[data-testid="plugin-proposal-editor"] [data-testid="custom-pattern-msg-input"]', false)
}

/** Cancel, or Escape in the accept editor: the row's Accept takes focus
 *  back (the editor's v-if removed nothing of the row's: its verbs are
 *  back) */
function cancelAccept(id: string) {
  acceptingId.value = ''
  void nextTick(() => focusIn(`[data-testid="plugin-proposal-accept-${id}"]`))
}

/** WHERE FOCUS GOES WHEN A PROPOSAL LEAVES THE GROUP (round 3's P1-4
 *  and P2-8: a landed accept, a confirmed revoke, a row that moved on;
 *  its verbs went with it, so there is nothing of ITS own to return to):
 *  never the body. The Accept of the proposal that followed it in the
 *  group's order (wrapping to the group's first); else the first verb of
 *  the row in the main list (an accepted rule's Edit); else the section's
 *  own toggle. `before` is the group's order as it stood. */
function focusAfterLeave(id: string, before: readonly string[]): void {
  const at = Math.max(before.indexOf(id), 0)
  for (const next of [...before.slice(at + 1), ...before.slice(0, at)]) {
    if (next !== id && focusIn(`[data-testid="plugin-proposal-accept-${next}"]`)) return
  }
  if (focusIn(`[data-testid="custom-patterns-edit-${id}"]`)) return
  focusIn('[data-testid="custom-patterns-toggle"]')
}

/** a save landed (a create, an edit or an accept): the list re-reads; an
 *  accept's row left the group, so focus follows the law above once the
 *  re-read settled (before it, the row's Accept would take focus and drop
 *  to the body again when the re-read unmounts it). A landed CREATE
 *  follows the accept law's last step (the same micro change): the
 *  created rule's Edit in the main list, else New (the strip's verb
 *  went with the editor: never the body). */
async function onSaved(landed: CustomPattern) {
  const left = landed.id === acceptingId.value ? landed.id : ''
  const edited = landed.id === editingId.value ? landed.id : ''
  const created = creating.value ? landed.id : ''
  const before = proposals.value.map((r) => r.id)
  editingId.value = ''
  acceptingId.value = ''
  creating.value = false
  await load()
  await nextTick()
  if (left) focusAfterLeave(left, before)
  else if (edited) focusIn(`[data-testid="custom-patterns-edit-${edited}"]`)
  else if (created && !focusIn(`[data-testid="custom-patterns-edit-${created}"]`)) focusIn('[data-testid="custom-patterns-new"]')
}

async function onDeleted() {
  editingId.value = ''
  await load()
  await nextTick()
  focusIn('[data-testid="custom-patterns-toggle"]')
}

/** the editor's row moved on under it (a 409 pattern-not-a-proposal):
 *  re-read; the row reads as it is now. Still a proposal (the server's
 *  refusal named a racing tab, the row is waiting again): the editor
 *  stays with its inline error. Gone from the group (accepted or
 *  revoked elsewhere): the editor went with the re-read, so the reader
 *  learns why here, and focus lands on the next proposal (P1-4's law). */
async function onRefresh(id: string) {
  const before = proposals.value.map((r) => r.id)
  await load()
  const row = rows.value.find((r) => r.id === id)
  if (!row || !isProposal(row)) {
    acceptingId.value = ''
    toast.error(NOT_A_PROPOSAL_MESSAGE)
    await nextTick()
    focusAfterLeave(id, before)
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

async function revoke(row: CustomPattern) {
  if (acting.value) return
  acting.value = row.id
  // the group's order as it stands: the landing's focus law reads it
  const before = proposals.value.map((r) => r.id)
  try {
    await revokeCustomPattern(props.project, row.id)
    announce('Rule revoked: the content stays away.')
    revokingId.value = ''
    await load()
    // a confirmed revoke lands on the re-read list: the row is a
    // tombstone now (no verb of its own), so focus goes to the next
    // proposal's Accept under P1-4's law, never the body (round 3's P2-8)
    await nextTick()
    focusAfterLeave(row.id, before)
  } catch (err) {
    toast.error(`Rule not revoked: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

/** the strip's focus law (the toggle's, round 3's P1-6): Cancel, or
 *  Escape in the strip, returns focus to the row's Revoke verb */
function cancelRevoke(id: string) {
  revokingId.value = ''
  void nextTick(() => focusIn(`[data-testid="plugin-proposal-revoke-${id}"]`))
}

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

/** the switch's title: the REASON for a reader who cannot flip it (round
 *  3's P2-7: the action it cannot take is no title for a disabled
 *  control), else the consequence by state (R-R6: the count at the last
 *  read before the flip; the answer's true counts after it) */
function switchTitle(o: PluginRuleOptIn): string {
  if (!canFlip.value) return PLUGIN_SWITCH_DISABLED_REASON
  return o.autoMerge
    ? 'Turn off: every auto-merged rule of this plugin is revoked at once'
    : 'Turn on: the waiting proposals of this plugin merge at once'
}

/** the ids the switch is described by: its consequence line, and the
 *  reason when it cannot move (round 3's P2-7: the reason is linked,
 *  never title-only) */
const uid = useId()
const consequenceId = (o: PluginRuleOptIn) => `${uid}-consequence-${o.pluginId}`
const reasonId = (o: PluginRuleOptIn) => `${uid}-reason-${o.pluginId}`
function switchDescribedBy(o: PluginRuleOptIn): string | undefined {
  return canFlip.value ? consequenceId(o) : `${consequenceId(o)} ${reasonId(o)}`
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
    v-if="shown"
    ref="rootEl"
    class="cps"
    data-testid="custom-patterns-section"
  >
    <button
      type="button"
      class="cps-toggle tor-ring-inset tor-hit"
      :aria-expanded="open"
      data-testid="custom-patterns-toggle"
      @click="onToggle"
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
      <span
        v-if="!compact"
        class="cps-byline tor-nums"
      >{{ error ? READ_FAILED : counted ? byline : '' }}</span>
      <span
        v-else-if="error || counted"
        class="cps-badge tor-nums"
        data-testid="custom-patterns-badge"
        :aria-label="error ? READ_FAILED : badgeLabel"
      >{{ error ? READ_FAILED : badge }}</span>
    </button>

    <div
      v-if="open"
      class="cps-body"
    >
      <!-- M17: at the compact tier the byline reads inside the body -->
      <p
        v-if="compact && counted"
        class="cps-note cps-byline-in tor-nums"
        data-testid="custom-patterns-byline"
      >
        {{ byline }}
      </p>
      <p
        v-if="loading && !primed"
        class="cps-note"
        aria-busy="true"
      >
        Loading patterns…
      </p>
      <TorErrorState
        v-else-if="errorCopy"
        :message="errorCopy.message"
        :guidance="errorCopy.guidance"
        :correlation-id="errorCopy.correlationId"
        @retry="() => void load()"
      />
      <template v-else-if="!rows.length && !creating && !showOptIns">
        <p
          class="cps-note"
          data-testid="custom-patterns-empty"
        >
          No custom patterns yet. A pattern matches before generated
          signatures, and a standalone one creates its own defect.
        </p>
        <!-- DEF-6 (unify-defects-runs-look, design 8): the create verb
             lives in the EMPTY branch too, under its note, firing
             startCreate exactly as the populated branch's does — an
             empty section was a dead end -->
        <button
          v-if="canTriage"
          type="button"
          class="tor-btn ghost small new tor-ring-inset tor-hit"
          data-testid="custom-patterns-new"
          @click="startCreate"
        >
          <TorIcon
            name="plus"
            :size="12"
          />
          New standalone pattern
        </button>
      </template>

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
              @cancel="cancelEdit(row.id)"
            />
          </li>
        </ul>

        <button
          v-if="canTriage && !creating && !editing && !acceptingId"
          type="button"
          class="tor-btn ghost small new tor-ring-inset tor-hit"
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
          @cancel="cancelCreate"
        />

        <!-- 2. THE PROPOSALS, GROUPED BY PLUGIN (the master's ruling on the
             UI review of record, round 3, P1-1): one sub-row per plugin
             carries its id ONCE, whole, and its count; the rows under it
             (TorListRow, two lines: the id and the pair; the state chip,
             the KEY, the match count and the verbs) -->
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
            <li
              v-for="group in proposalGroups"
              :key="group.pluginId"
              class="cps-pgroup"
              :data-testid="`plugin-proposal-group-${group.pluginId}`"
            >
              <!-- the sub-row: the plugin's id once (it ellipsizes only past
                   the pane; the same whole id on its title: a plugin id is
                   not a ULID, so the display law's cut never recasts it),
                   the count in the switch block's own words -->
              <div class="cps-pgroup-head">
                <span
                  :id="`${uid}-plugin-${group.pluginId}`"
                  class="cps-pgroup-id tor-mono"
                  :title="group.pluginId"
                  :data-testid="`plugin-proposal-plugin-${group.pluginId}`"
                >{{ group.pluginId }}</span>
                <span
                  class="cps-pgroup-count tor-nums"
                  :data-testid="`plugin-proposal-plugin-count-${group.pluginId}`"
                >{{ group.waiting ? `${group.waiting} waiting` : '' }}<template v-if="group.waiting && group.merged"> · </template>{{ group.merged ? `${group.merged} merged` : '' }}</span>
              </div>
              <ul
                class="cps-prows"
                :aria-labelledby="`${uid}-plugin-${group.pluginId}`"
              >
                <template
                  v-for="row in group.rows"
                  :key="row.id"
                >
                  <TorListRow
                    class="cps-proposal"
                    :lines="[['id', 'title'], ['meta', 'actions']]"
                    separated
                    :data-testid="`plugin-proposal-${row.id}`"
                    :title="proposalTitle(row)"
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
                          type="button"
                          class="tor-btn ghost small tor-ring-inset"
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
                      <!-- LINE 2 WRAPS, IT NEVER CLIPS (round 3's P1-2): the
                       members are whole (flex: none); one that does not fit
                       takes its own meta line beside the verbs. THE STATE
                       CHIP, first and never giving way (the UI review's
                       P0): a rule that is ACTING is told from one that
                       matches nothing by the word, on the badge's chip
                       grammar; .on repeats the switch's own accent. Its
                       title carries the lifecycle fact -->
                      <span class="cps-pmeta">
                        <span
                          class="cps-state"
                          :class="{ on: row.lifecycle === 'auto_merged' }"
                          :title="lifecycleFact(row)"
                          :data-testid="`plugin-proposal-state-${row.id}`"
                        >{{ row.lifecycle === 'auto_merged' ? 'auto-merged' : 'proposed' }}</span>
                        <!-- THE KEY ALONE is the row's badge (the master's ruling:
                    the plugin's id is the sub-row's, once per group): two
                    plugins may share a key, the group tells them apart; no
                    author line and no lifecycle fact here (the sub-row
                    names the author, the note states the fact: at 350px
                    they shrank to "author:…" and a clipped count); the
                    whole provenance rides the row's title -->
                        <span
                          v-if="row.ruleKey"
                          class="cps-prov"
                          :title="provenanceWords(row)"
                          :data-testid="`plugin-proposal-badge-${row.id}`"
                        ><span class="cps-prov-key">{{ row.ruleKey }}</span></span>
                        <span
                          v-if="row.lifecycle === 'auto_merged'"
                          class="cps-facts tor-nums"
                          :data-testid="`plugin-proposal-matched-${row.id}`"
                        >Matched {{ row.matchCount }}</span>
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
                      @cancel="cancelAccept(row.id)"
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
                      @cancel="cancelRevoke(row.id)"
                    />
                  </li>
                </template>
              </ul>
            </li>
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
            v-if="optinsCopy && !optins.length"
            :message="optinsCopy.message"
            :guidance="optinsCopy.guidance"
            :correlation-id="optinsCopy.correlationId"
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
                  :aria-disabled="!canFlip || flipping === o.pluginId || undefined"
                  :aria-busy="flipping === o.pluginId || undefined"
                  :aria-label="`Auto-merge proposals of ${o.pluginId}`"
                  :aria-describedby="switchDescribedBy(o)"
                  :disabled="!canFlip"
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
                :id="consequenceId(o)"
                class="cps-optin-consequence"
                :data-testid="`plugin-opt-in-consequence-${o.pluginId}`"
              >
                {{ optInConsequence(o) }}
              </p>
              <p
                v-if="!canFlip"
                :id="reasonId(o)"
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
  /* DEF-8 (unify-defects-runs-look, design 8): the section's own rule
   * already stood; the margin gives the rule AIR, so the section and
   * the suggestions after it no longer read as the header's children */
  margin-bottom: var(--tor-space-2);
}
.cps-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  /* M3: the control height at every tier (+ the coarse-pointer hit) */
  min-height: var(--tor-control-h);
  padding: 0 10px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
  min-width: 0;
}
/* P6: a full-width disclosure row is a ROW target (base.css's coarse
 * floor: 44px rows are the mobile menu rhythm), so on a coarse pointer
 * its own box is the 44px band: no pseudo reaching into the chip strip
 * above or the first row below */
@media (pointer: coarse) {
  .cps-toggle {
    min-height: 44px;
  }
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
.cps-badge {
  flex: none;
  padding: 1px 8px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-control-bg);
  border: 1px solid var(--color-border-subtle);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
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
/* LINE 2 WRAPS, IT NEVER CLIPS (round 3's P1-2: at 1440 the match count
 * overflowed its line by 8px because the members shrank under ONE
 * overflow: hidden, and a badge's id shrank to one glyph): every member
 * is whole (flex: none, no ellipsis: a state, a key and a count are read
 * whole or not at all) and a member that does not fit takes its own meta
 * line; the verbs stay at the line's end, centred against it. At the
 * 350px pane an auto-merged row reads [auto-merged] [key] over Matched N */
.cps-pmeta {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px var(--tor-space-1-5);
  min-width: 0;
  white-space: nowrap;
  color: var(--color-text-secondary);
}
.cps-pmeta > * {
  flex: none;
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
/* ── ONE SUB-ROW PER PLUGIN (the master's ruling on round 3's P1-1): the
   plugin's id ONCE, whole (it ellipsizes only past the pane, the same id
   on its title), in the switch head's own mono; the count in the switch
   block's words, pushed to the line's end so the ids and the counts read
   as columns; a head WRAPS before the id ever shrinks under its count; a
   hairline between groups, the row separator's ──────────────────── */
.cps-pgroup + .cps-pgroup {
  margin-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.cps-pgroup-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0 var(--tor-space-2);
  padding: var(--tor-space-1) 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cps-pgroup-id {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
  font-weight: 500;
}
.cps-pgroup-count {
  flex: none;
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.cps-prows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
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
.cps-switch:hover:not(:disabled):not([aria-busy='true']) {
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
/* the flip in flight: still focusable (a disabled button would drop the
 * keyboard's focus to the body, round 3's P1-3), busy in the pointer */
.cps-switch[aria-busy='true'] {
  cursor: progress;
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
