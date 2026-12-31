<script setup lang="ts">
/**
 * DefectHeader (DESIGN-DETAIL-V3 §3.3, R10): the ONE header grammar for
 * every subject kind (defect | suggestion | mute), rebuilt to the
 * report's height and grammar (about 120px to the tabs):
 *
 *   crumb row (Defects / <group>)          the report's info-toprow grammar
 *   h2 (md/600, 2-line clamp; the pencil button or r = rename)
 *   ONE .info-data line: the state pill first, then the last-10
 *     hit/miss dots (the timeline in miniature, every dot links its
 *     run), then the counts (every number links its tab)
 *   the next-step sentence (stateLabel + nextStepSentence: the current
 *     state in plain words plus what happens next)
 *   the 4-control action row: the primary verb, Change state (the path
 *     popover: the 4-node track, You are here, a consequence per move),
 *     Compare, and the more menu
 *
 * The stepper retired: the path is shown where you change state, never
 * as a permanent ladder (§3.1). Advisor round 3: a merge-voided invalid
 * shows "Merged into <title>" plus the link instead of a reopen that
 * can never match, and its Change-state popover is gone. Every entry
 * still emits the same intents into the view's T1/T2 handlers; the
 * action-<to> test ids are kept.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useSpaceNav } from '@/lib/spaceNav'
import { relTime } from '@/lib/format'

import { useToastStore } from '@/stores/toast'
import type { DefectTimelineTick, EffectiveResolution, Mute } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
import type { EntityKind } from '@/lib/entityId'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import DefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'
import DefectLifecycleTrack from '@/components/defects/DefectLifecycleTrack.vue'
import {
  actionTier,
  isRegression,
  keyForIntent,
  moveConsequence,
  nextStepSentence,
  primaryIntent,
  stateGroup,
  greenRunProgress,
  transitionAllowed,
  verbFor,
  type VerificationPolicy,
  type WireState,
} from '@/components/defects/workflow'
import { queueVerb, suggestionTitle } from '@/components/defects/registryRows'
import { timelineHead } from '@/components/defects/overview/defectOverview'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  /** the subject kind: only one of the three bodies is set */
  kind: 'defect' | 'suggestion' | 'mute'
  defect?: SignatureDefect | null
  suggestion?: SignatureSuggestion | null
  mute?: Mute | null
  /** the merge candidate's title (suggestion next-step; '' degrades) */
  candidateTitle?: string
  /** the driving defect's title (mute next-step; '' degrades to the id) */
  driverTitle?: string
  /** the defect-driven mutes that a closing move lifts (detail.mutes) */
  muteCount: number
  /** the verification policy summary for the fix pre-hint, or null */
  policySummary: string | null
  /** the effective verification policy (the Fixed sentence's numbers) */
  resolutionPolicy?: EffectiveResolution | null
  /** the last-30 timeline feed: the hit/miss dots + the green count */
  timeline?: readonly DefectTimelineTick[]
  /** the surviving defect when a merge retired this invalid (advisor 3) */
  mergedInto?: { id: string; title: string } | null
  /** the `r` key's counter: each bump focuses the rename input */
  renameHint: number
  /** IN THE SHEET (below 1024; openspec unify-defects-runs-anatomy,
   *  M11): the bar's "‹ Defects" is the ONE parent name, so the crumb
   *  ("Defects / <state>") does not render, and Change state and Compare
   *  ride the header's one more menu, so the action row is one line at
   *  390 and at 360. At wide the crumb and the two wide forms stand */
  sheet?: boolean
  /** the more menu's tracker picker feed (Create issue); [] = none */
  trackerNames: string[]
  /** the compare target picker's open state (the split caret's
   *  aria-expanded mirror; the picker itself lives on the view) */
  compareOpen?: boolean
  /** THE LIVE LAYER's update counter (S4, §8.5 row 1): bumped on every
   *  in-place true-up — the status capsule's crossfade keys on it, so
   *  a background refresh reads as a change, never a flicker */
  seq?: number
}>()

const emit = defineEmits<{
  intent: [to: string]
  mute: []
  merge: []
  'copy-link': []
  /** the crumb's "Defects" verb: back to the registry list */
  close: []
  /** the more menu's Open standalone */
  'open-standalone': []
  /** the title PATCHed: the parent refetches the detail */
  renamed: []
  /** the suggestion verbs (the tier logic lives in the view) */
  confirm: []
  dismiss: []
  /** the mute's primary verb */
  demute: []
  /** Create issue picked a tracker */
  'create-issue': [tracker: string]
  /** Copy issue text (the composer dialog opens on the view) */
  'compose-issues': []
  /** an info-line number opened a tab (every number links its tab) */
  'open-tab': [tab: string]
  /** the confidence chip's candidate defect (suggestion next-step) */
  'open-defect': [id: string]
  /** the Compare split button's caret: open the compare target picker */
  'compare-pick': []
}>()

const toast = useToastStore()
const { projectParams } = useSpaceNav()

// --- the kind grammar: glyph, crumb, title ---------------------------------------

const glyphStatus = computed(() => {
  if (props.kind === 'defect') return props.defect?.state ?? 'new'
  return props.kind === 'suggestion' ? 'queue' : 'muted'
})

/** the crumb's tail: the registry group the subject belongs to */
const crumbGroup = computed(() => stateGroup(glyphStatus.value))

/** the title per kind: the defect title (renameable), the
 *  suggestion's message head (suggestionTitle — NEVER a bare id
 *  hash, the merge-stray law), the test case name */
/** the subject's entity id for the title row's chip (D6): a defect is
 *  DFC-, a suggestion SUG- (fix-suggestion-lifecycle S2 minted ids), a
 *  mute's subject is its CASE-; nothing before the body lands */
const entity = computed<{ id: string; kind: EntityKind } | null>(() => {
  if (props.kind === 'defect') return props.defect?.id ? { id: props.defect.id, kind: 'defect' } : null
  if (props.kind === 'suggestion') return props.suggestion?.id ? { id: props.suggestion.id, kind: 'suggestion' } : null
  const caseId = props.mute?.caseId
  return caseId ? { id: caseId, kind: 'case' } : null
})

const title = computed(() => {
  if (props.kind === 'defect') return props.defect?.title ?? ''
  if (props.kind === 'suggestion')
    return props.suggestion ? suggestionTitle(props.suggestion) : ''
  return props.mute?.caseName || shortId('case', props.mute?.caseId)
})

const renamable = computed(() => props.kind === 'defect' && !!props.defect)

const regressed = computed(() =>
  isRegression(props.defect?.state ?? '', props.defect?.fixedAt, props.defect?.verifyExempt),
)

// --- the next-step sentence (§3.2) ------------------------------------------------

const policy = computed<VerificationPolicy | null>(
  () => (props.resolutionPolicy?.policy as VerificationPolicy | undefined) ?? null,
)

const greenRuns = computed(() =>
  greenRunProgress(props.timeline ?? [], props.defect?.fixedAt),
)

/** defects: nextStepSentence keyed off the policy, the regressed marker
 *  and the merge-target presentation; suggestions: the confidence
 *  sentence; mutes: the lift sentence */
const nextStep = computed(() => {
  const d = props.defect
  if (props.kind === 'defect' && d) {
    if (props.mergedInto && d.state === 'invalid')
      return nextStepSentence(d, { mergedInto: props.mergedInto })
    return nextStepSentence(d, { policy: policy.value, greenRuns: greenRuns.value })
  }
  const s = props.suggestion
  if (props.kind === 'suggestion' && s) {
    if (s.kind === 'verify')
      return 'Verify suggestion: the defect stayed fixed without enough green runs.'
    if (s.kind === 'fingerprint' && s.confidence === 'medium' && s.defectId)
      return `Message match: may belong to "${props.candidateTitle || shortId('defect', s.defectId)}" (medium).`
    if (s.kind === 'scope' && s.defectId)
      return `Scoped to defect ${shortId('defect', s.defectId)}: confirming links the case.`
    return 'Fingerprint match: confirming creates a new defect.'
  }
  const m = props.mute
  if (props.kind === 'mute' && m) {
    if (m.defectId)
      return `Lifts when "${props.driverTitle || shortId('defect', m.defectId)}" closes.`
    return m.until ? `Manual mute, expires ${relTime(m.until)}.` : 'Manual mute. Demute is immediate.'
  }
  return ''
})

/** the suggestion's confidence chip links its candidate when one exists */
const confidenceLink = computed(() => {
  const s = props.suggestion
  if (!s || props.kind !== 'suggestion') return ''
  if (s.kind === 'fingerprint' && s.confidence === 'medium' && s.defectId) return s.defectId
  if (s.kind === 'scope' && s.defectId) return s.defectId
  return ''
})

const muteLaw = computed(
  () =>
    'While muted, this case stays recorded on test runs and defects but stops failing test run verdicts. Demuting is immediate.',
)

// --- the info-data line: pill, dots, counts (§3.3) --------------------------------

/** the timeline tick with the owner-round additions (2026-11-10): the
 *  fields are additive and optional — an older feed degrades to the
 *  FX-2 derivations (occurrences/evidence), never breaks. */
interface RichTick {
  testrunId: string
  runTitle: string
  at: number
  occurrences: number
  evidence: boolean
  latestOccurrences?: number
  ranNoMatch?: number
  retries?: number
}

/** the last 10 timeline ticks as hit/miss dots, oldest to newest.
 *
 * FX-2 (the sweep's M2, the truthful-facts law): every dot states
 * only what the timeline wire carries, and the grammar is SHAPE plus
 * tone, never color alone:
 *
 *   hit     this defect matched a LATEST attempt here: filled, failed tone
 *   miss    no match and a linked case PASSED: filled, passed tone
 *   nopass  a linked case ran but none passed: a HOLLOW neutral ring,
 *           never a status hue (unknown is a result status, not a
 *           defect fact) and never a fabricated "failed" claim
 *
 * The owner round (2026-11-10, item 5) refines the hit law for
 * retries: a retried case's run is ONE dot reading the NEWEST
 * attempt's outcome — latestOccurrences, not occurrences (a match on
 * a superseded attempt no longer colors the dot; the aria name says
 * the retries happened). The nopass dot's name uses ranNoMatch when
 * the wire carries it: the honest "a case failed here without
 * matching this defect" fact the FX-2 ledger wanted, replacing the
 * hedge sentence. No connecting line: the line read as a progress
 * stepper, the exact thing the owner rejected. */
const DOTS = 10

function dotKind(t: RichTick): 'hit' | 'miss' | 'nopass' {
  // the retry law: the newest attempt's outcome governs (fall back to
  // the raw occurrence count on an older feed)
  const hits = t.latestOccurrences ?? t.occurrences
  if (hits > 0) return 'hit'
  if (t.evidence) return 'miss'
  return 'nopass'
}

function dotLabel(t: RichTick, kind: 'hit' | 'miss' | 'nopass'): string {
  const run = t.runTitle || shortId('run', t.testrunId)
  const retries = t.retries ?? 0
  const retryTail = retries > 0 ? ` (${retries} retr${retries === 1 ? 'y' : 'ies'} in this run)` : ''
  const hitN = t.latestOccurrences ?? t.occurrences
  if (kind === 'hit')
    return `${run}: ${hitN} failure${hitN === 1 ? '' : 's'} of this defect on the latest attempt${retryTail} (${relTime(t.at)})`
  if (kind === 'miss')
    return `${run}: no failure, a linked case passed${retryTail} (${relTime(t.at)})`
  const ran = t.ranNoMatch ?? 0
  const why = ran > 0
    ? `${ran} linked case${ran === 1 ? '' : 's'} failed without matching this defect`
    : 'no linked case passed'
  return `${run}: no failure of this defect; ${why}${retryTail} (${relTime(t.at)})`
}

const dots = computed(() => {
  if (props.kind !== 'defect') return []
  return ((props.timeline ?? []) as readonly RichTick[])
    .slice(0, DOTS)
    .reverse()
    .map((t, i, all) => {
      const kind = dotKind(t)
      return {
        key: `${t.testrunId}-${i}`,
        to: {
          name: 'testrun-report',
          params: { ...projectParams(props.project), testrunId: t.testrunId },
        },
        label: dotLabel(t, kind),
        tone: kind === 'hit' ? 'hist-status-failed' : kind === 'miss' ? 'hist-status-passed' : 'hist-nopass',
        hollow: kind === 'nopass',
        current: i === all.length - 1,
      }
    })
})

/** DEF-7 (openspec unify-defects-runs-look, design 6): the strip's
 * meaning in words, off the same timeline, BEFORE the dots, in the
 * house's grammar: "Last N runs, H with this defect". THE ONE LAW
 * (openspec fix-grouping-control-and-defect-head, F4; the master's
 * ruling: one law for both): the words and the count come from
 * `timelineHead` over the WHOLE feed, the Overview head's own function —
 * N the feed's runs (past ten runs the feed's count, never the ten
 * dots: "Last 30 runs, 30 with this defect" beside ten dots, FX-2's dot
 * law unchanged), H the runs whose `occurrences` carry this defect (the
 * same number the Test runs badge prints: a retried-then-passed run
 * reads "1 with this defect" here and in the Overview head, never
 * "none" against the badge's 1), at H of 0 the honest "0" (no "none"
 * branch). The DOT'S HUE keeps the retry law (the newest attempt's
 * outcome governs the colour); the nopass tick counts in N and never in
 * H (FX-2). DOTS stays for the dots alone. */
const leadIn = computed<string | false>(() => {
  if (props.kind !== 'defect') return false
  const timeline = props.timeline ?? []
  if (!timeline.length) return false
  return timelineHead(timeline)
})

/** the facts line IS TorMetaLine now (RPT-2, unify-defects-runs-look
 * design 6/7): the pill, the timeline strip and the linked counts ride
 * the item slot as rich items; the plain facts (last seen, category)
 * are string items. The id chip leads at the compact tier (DEF-9); the
 * lead-in fact rides before the dots (DEF-7). */
const factItems = computed<(MetaLineItem | { key: string })[]>(() => [
  ...(entity.value ? [{ key: 'id' }] : []),
  { key: 'pill' },
  leadIn.value,
  ...(dots.value.length ? [{ key: 'dots' }] : []),
  ...counts.value.map((b) => (b.tab ? { key: `count-${b.tab}` } : b.text)),
])

/** the linked count's word, for the slot's button */
function countText(key: string): string {
  return counts.value.find((b) => b.tab === key.slice(6))?.text ?? ''
}

/** the counts: every number links the tab it counts (the V2 law kept) */
const counts = computed<{ text: string; tab?: string }[]>(() => {
  if (props.kind === 'defect') {
    const d = props.defect
    if (!d) return []
    const cases = d.caseCount ?? 0
    return [
      { text: `${d.occurrences}×`, tab: 'testruns' },
      { text: `${cases} test case${cases === 1 ? '' : 's'}`, tab: 'testcases' },
      ...(d.lastOccurrenceAt ? [{ text: `last ${relTime(d.lastOccurrenceAt)}` }] : []),
      { text: d.category },
    ]
  }
  if (props.kind === 'suggestion') {
    const s = props.suggestion
    if (!s) return []
    return [
      { text: `${s.occurrences}×` },
      { text: `first ${relTime(s.firstSeenAt)}` },
      { text: `last ${relTime(s.lastSeenAt)}` },
      { text: s.category },
    ]
  }
  const m = props.mute
  if (!m) return []
  return [
    { text: `by ${m.createdBy}` },
    { text: relTime(m.createdAt) },
    ...(m.until ? [{ text: `expires ${relTime(m.until)}` }] : []),
  ]
})

// --- the defect action row: 4 controls at most (§3.3) -----------------------------

const primaryTo = computed(() => primaryIntent(props.defect?.state ?? ''))
const primaryVerb = computed(() =>
  props.defect?.state ? verbFor(props.defect.state, primaryTo.value) : '',
)
const primaryKey = computed(() => keyForIntent(primaryTo.value, props.defect?.state ?? ''))
/** the pre-hint shows only for the move that lifts mutes (§1.3 #5) */
const showFixHint = computed(() => primaryTo.value === 'fixed')
const hintShown = ref(false)
const fixHint = computed(() => {
  const summary = props.policySummary ?? 'project policy'
  return `Mutes this defect drove are lifted. Verification: ${summary}.`
})

/** a merge-voided invalid has no honest forward verb: the Merged-into
 *  line takes the primary slot (advisor round 3) */
const mergedInvalid = computed(() =>
  props.kind === 'defect' && props.defect?.state === 'invalid' && !!props.mergedInto,
)

/** the Change-state destinations: every allowed transition that is
 *  neither the primary verb nor the current state, in path order */
const menuTransitions = computed<readonly WireState[]>(() => {
  if (mergedInvalid.value) return []
  const order: readonly WireState[] = ['new', 'known', 'fixed', 'verified', 'invalid']
  const state = props.defect?.state ?? ''
  return order.filter(
    (s) => s !== state && s !== primaryTo.value && transitionAllowed(state, s),
  )
})

const menuConsequence = (to: string) =>
  moveConsequence(props.defect?.state ?? '', to, policy.value)
const menuTier = (to: string) => actionTier(props.defect?.state ?? '', to)
const whyId = (to: string) => `move-why-${to}`

/** the suggestion's primary verb label (the queueVerb law) */
const suggestionVerb = computed(() => (props.suggestion ? queueVerb(props.suggestion) : 'Confirm'))

const confirmTitle = computed(() => {
  const s = props.suggestion
  if (!s) return ''
  if (s.kind === 'verify')
    return 'Verify the defect: the withinDays bound passed without N consecutive green runs'
  if (s.kind === 'fingerprint' && s.confidence === 'medium' && s.defectId)
    return 'One-click merge: attach this occurrence, link the case, policy-mute it. The fingerprint is not rewritten.'
  return `Confirm: create the known defect, link the case, attach, policy-mute (${s.category})`
})

// --- inline rename (S0's PATCH /defects/{id} {title}) ----------------------------

const editing = ref(false)
const draft = ref('')
const renameEl = ref<HTMLInputElement | null>(null)
const saving = ref(false)
/** settled = cancelled (Esc) or committed (Enter/blur): set BEFORE the
 *  input unmounts or disables so the browser's unmount blur cannot
 *  PATCH a cancelled draft or double-PATCH a committed one (reset in
 *  catch so failed saves stay retryable). */
const renameSettled = ref(false)

/** the `r` key: open + focus the rename input (through startRename,
 *  so the draft is always seeded from the current title) */
watch(
  () => props.renameHint,
  () => {
    if (!renamable.value) return
    startRename()
  },
)

function startRename() {
  if (!renamable.value) return
  draft.value = props.defect?.title ?? ''
  renameSettled.value = false
  editing.value = true
  void nextTick().then(() => {
    renameEl.value?.focus()
    renameEl.value?.select()
  })
}

async function saveRename() {
  if (renameSettled.value || !editing.value || saving.value) return
  const next = draft.value.trim()
  if (!next || next === props.defect?.title || !props.defect) {
    renameSettled.value = true
    editing.value = false
    return
  }
  renameSettled.value = true
  saving.value = true
  try {
    await api(`/api/v1/projects/${props.project}/defects/${props.defect.id}`, {
      method: 'PATCH',
      body: { title: next, note: 'renamed from the defect detail' },
    })
    toast.success('Title updated.')
    editing.value = false
    emit('renamed')
  } catch (err) {
    renameSettled.value = false
    toast.error(failText('Title not saved', err))
  } finally {
    saving.value = false
  }
}

function cancelRename() {
  renameSettled.value = true
  editing.value = false
}

onBeforeUnmount(() => {
  renameSettled.value = true
})

function onRenameEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  cancelRename()
}

function onRenameEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void saveRename()
}

// --- the menus: the path popover + the more menu ----------------------------------

const stateMenuEl = ref<HTMLDetailsElement | null>(null)
const moreEl = ref<HTMLDetailsElement | null>(null)
/** the Create-issue inline submenu inside the more menu */
const issueSub = ref(false)
/** M11: the sheet's Change state sub-toggle (the more menu's moves list) */
const stateSub = ref(false)
/** the path popover's roving focus: the menuitem list */
const stateItemsEl = ref<HTMLElement | null>(null)

function closeMenus() {
  if (stateMenuEl.value) stateMenuEl.value.open = false
  if (moreEl.value) moreEl.value.open = false
  issueSub.value = false
}

/** the popover's arrow-key roving (role=menu): Up/Down/Home/End move
 *  focus through the menuitems; Enter arms the focused one natively */
function onStateMenuKeydown(e: KeyboardEvent) {
  const items = Array.from(
    stateItemsEl.value?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]') ?? [],
  ).filter((b) => !b.disabled)
  if (!items.length) return
  const idx = items.indexOf(document.activeElement as HTMLButtonElement)
  let next: HTMLButtonElement | undefined
  if (e.key === 'ArrowDown') next = items[(idx + 1 + items.length) % items.length]
  else if (e.key === 'ArrowUp') next = items[(idx - 1 + items.length) % items.length]
  else if (e.key === 'Home') next = items[0]
  else if (e.key === 'End') next = items[items.length - 1]
  else return
  e.preventDefault()
  next?.focus()
}

/** an open menu closes when its focus leaves (the popover equivalent of
 *  a click-away; Esc and item clicks close it through the view ladder) */
function onMenuFocusout(el: HTMLDetailsElement | null) {
  if (!el?.open) return
  window.requestAnimationFrame(() => {
    if (!el.contains(document.activeElement)) {
      el.open = false
      if (el === moreEl.value) issueSub.value = false
    }
  })
}
</script>

<template>
  <header
    class="dhead"
    :class="{ 'in-sheet': sheet }"
  >
    <!-- M11: in the sheet the crumb row does not render (the bar's
         "‹ Defects" is the one parent name, the pill's the state) -->
    <div
      v-if="!sheet"
      class="dhead-toprow"
    >
      <!-- the shell's trail (App.vue's nav.crumbs) is "Breadcrumb"; two
           navs of one role carry distinct names (landmark-unique), so
           this row names its purpose: the detail's place in its list -->
      <nav
        class="dhead-crumb"
        aria-label="Defect location"
      >
        <button
          type="button"
          class="crumb-back tor-hit"
          data-testid="crumb-defects"
          title="Back to Defects (Esc)"
          @click="emit('close')"
        >
          Defects
        </button>
        <span
          class="crumb-sep"
          aria-hidden="true"
        >/</span>
        <span
          class="crumb-here"
          aria-current="page"
        >{{ crumbGroup }}</span>
      </nav>
    </div>

    <div class="dtitle-row">
      <!-- D6 (the opus UX audit; add-ui-page-anatomy task 2.B): the
           subject's entity id rides the title row as the TorEntityId chip
           (prefix + last 7, the FULL id in its title: the display law,
           AGENTS.md rule 7): a defect DFC-, a suggestion SUG-, a mute's
           case CASE-; the detail header never showed one before -->
      <TorEntityId
        v-if="!editing && entity"
        :id="entity.id"
        :kind="entity.kind"
        variant="chip"
        class="dtitle-id"
      />
      <template v-if="!editing">
        <!-- R10's heading law (the sweep's M9): the subject title is an
             h2 wearing the report's .rp-title 2-line clamp — a stray
             click on the title NEVER starts editing; the pencil button
             and the r key are the rename's only entries -->
        <h2
          class="dtitle-main"
          data-testid="defect-title"
          :title="title"
        >
          {{ title }}
        </h2>
        <button
          v-if="renamable"
          type="button"
          class="dtitle-rename tor-hit"
          aria-label="Rename this defect"
          title="Rename (r)"
          data-testid="defect-rename"
          @click="startRename"
        >
          <TorIcon
            name="pencil"
            :size="14"
          />
        </button>
      </template>
      <input
        v-else
        ref="renameEl"
        v-model="draft"
        class="dtitle-input tor-mono"
        type="text"
        maxlength="300"
        aria-label="Defect title"
        data-testid="defect-title-input"
        data-tor-esc-self
        :disabled="saving"
        @keydown.enter="onRenameEnter"
        @keydown.esc="onRenameEsc"
        @blur="saveRename"
      >
    </div>

    <!-- THE FACTS LINE (unify-defects-runs-look, design 6/7, RPT-2's
         header half): TorMetaLine — the pill, the id chip (DEF-9: it
         leads the line at the compact tier), the lead-in fact (DEF-7),
         the hit/miss dots and the linked counts ride the item slot as
         rich items; the hand .info-data separators (which led a wrapped
         line with "|") retire with the flex line. Whole facts wrap,
         never words (the primitive's nowrap facts). -->
    <TorMetaLine
      class="dhead-info"
      :items="factItems"
    >
      <template #item="{ item }">
        <TorEntityId
          v-if="item.key === 'id' && entity"
          :id="entity.id"
          :kind="entity.kind"
          variant="chip"
          class="facts-id"
        />
        <!-- §8.5 row 1: a live state change CROSSFADES the capsule (keyed
             on seq, the shared fade preset) — an in-place update is a
             change the eye catches, never a remount -->
        <Transition
          v-else-if="item.key === 'pill'"
          name="tor-fade"
        >
          <DefectStatusGlyph
            :key="`${glyphStatus}-${seq ?? 0}`"
            variant="pill"
            :status="glyphStatus"
          />
        </Transition>
        <span
          v-else-if="item.key === 'dots'"
          class="info-history"
          title="Recent test runs (oldest to newest)"
          data-testid="defect-hit-dots"
        >
          <router-link
            v-for="d in dots"
            :key="d.key"
            class="info-history-item tor-hit"
            :class="{ current: d.current }"
            :to="d.to"
            :title="d.label"
            :aria-label="d.label"
          >
            <span
              class="info-history-dot"
              :class="[d.tone, { hollow: d.hollow }]"
              aria-hidden="true"
            />
          </router-link>
        </span>
        <button
          v-else-if="item.key.startsWith('count-')"
          class="info-link tor-nums tor-hit"
          type="button"
          :data-testid="`facts-open-${item.key.slice(6)}`"
          @click="emit('open-tab', item.key.slice(6))"
        >
          {{ countText(item.key) }}
        </button>
      </template>
    </TorMetaLine>

    <!-- the next-step sentence (the regressed marker when reopened) -->
    <p
      class="dhead-next"
      data-testid="defect-next-step"
    >
      <span
        v-if="regressed"
        class="regressed-mark"
        title="Reopened by a new failure"
      ><TorIcon
        name="regressed"
        :size="12"
      /> Reopened by a new failure.</span>
      <template v-if="kind === 'suggestion' && confidenceLink">
        <button
          class="next-link tor-hit"
          type="button"
          data-testid="suggestion-confidence"
          title="Open the candidate defect"
          @click="emit('open-defect', confidenceLink)"
        >
          {{ nextStep }}
        </button>
      </template>
      <template v-else-if="kind === 'defect' && mergedInvalid && mergedInto">
        {{ nextStep }}
      </template>
      <template v-else>
        {{ nextStep }}
      </template>
    </p>
    <p
      v-if="kind === 'mute'"
      class="dhead-next law"
    >
      {{ muteLaw }}
    </p>

    <!-- the action row: at most 4 controls -->
    <div class="dactions">
      <!-- ══ DEFECT: the primary verb (or the Merged-into line) + the
           path popover + Compare + the more menu ══ -->
      <template v-if="kind === 'defect' && defect">
        <router-link
          v-if="mergedInvalid && mergedInto"
          class="btn ghost merged-btn"
          :to="{ name: 'defect-detail', params: { ...projectParams(project), defectId: mergedInto.id } }"
          data-testid="merged-into"
          :title="`Open the surviving defect (${mergedInto.id})`"
        >Merged into &quot;{{ mergedInto.title }}&quot;</router-link>
        <span
          v-else-if="primaryTo"
          class="fixwrap"
        >
          <button
            class="btn primary"
            type="button"
            :data-testid="`action-${primaryTo}`"
            :aria-keyshortcuts="primaryKey || undefined"
            :aria-describedby="showFixHint ? 'fix-hint' : undefined"
            @click="emit('intent', primaryTo)"
            @mouseenter="hintShown = true"
            @mouseleave="hintShown = false"
            @focus="hintShown = true"
            @blur="hintShown = false"
          >
            {{ primaryVerb }}
          </button>
          <!-- the §1.3 #5 pre-hint, under the button on hover or focus -->
          <p
            v-if="showFixHint"
            v-show="hintShown"
            class="fix-hint"
            data-testid="fix-hint"
          >
            {{ fixHint }}
          </p>
        </span>

        <!-- the path popover: the lifecycle track + the allowed moves,
             each with its consequence (§3.4). M11: not in the sheet (the
             moves ride the more menu there) -->
        <details
          v-if="menuTransitions.length && !sheet"
          ref="stateMenuEl"
          class="dmenu state-menu"
          data-testid="change-state-menu"
          @focusout="onMenuFocusout(stateMenuEl)"
        >
          <summary
            class="btn ghost menu-btn"
            aria-haspopup="menu"
            aria-label="Change state"
          >
            Change state <span
              class="caret"
              aria-hidden="true"
            ><TorIcon
              name="chevron-down"
              :size="12"
            /></span>
          </summary>
          <div
            class="state-pop"
            role="menu"
            :aria-label="`Change the state of ${title}`"
            @click="closeMenus"
            @keydown="onStateMenuKeydown"
          >
            <DefectLifecycleTrack :state="defect.state" />
            <div
              ref="stateItemsEl"
              class="state-items"
            >
              <button
                v-for="s in menuTransitions"
                :key="s"
                class="state-item tor-ring-inset"
                type="button"
                role="menuitem"
                :data-testid="`action-${s}`"
                :data-t2="menuTier(s) === 't2'"
                :aria-keyshortcuts="keyForIntent(s, defect.state) || undefined"
                :aria-describedby="whyId(s)"
                @click.stop="emit('intent', s)"
              >
                <span class="state-item-head">
                  <span class="state-item-verb">{{ verbFor(defect.state, s) }}</span>
                  <span
                    v-if="menuTier(s) === 't2'"
                    class="state-item-tag"
                    title="Asks for a confirming strip before it fires"
                  >confirm</span>
                </span>
                <span
                  :id="whyId(s)"
                  class="state-item-why"
                >{{ menuConsequence(s) }}</span>
              </button>
            </div>
          </div>
        </details>

        <!-- the Compare SPLIT button (FX-2, the sweep's M4): the word
             links the defect's own compare surface, the caret opens the
             compare TARGET picker (Shift+C's surface, now visibly
             entered from the action row too) -->
        <!-- M11: in the sheet Compare rides the more menu -->
        <span
          v-if="!sheet"
          class="compare-split"
        >
          <router-link
            class="btn ghost compare-link"
            :to="{ name: 'defect-compare', params: { ...projectParams(project), defectId: defect.id } }"
            data-testid="action-compare"
            title="Compare occurrences across runs"
          >Compare</router-link>
          <button
            type="button"
            class="btn ghost compare-caret"
            data-testid="action-compare-picker"
            aria-label="Pick what to compare"
            :aria-expanded="!!compareOpen"
            title="Pick what to compare (Shift+C)"
            @click="emit('compare-pick')"
          >
            <span
              class="caret"
              aria-hidden="true"
            ><TorIcon
              name="chevron-down"
              :size="12"
            /></span>
          </button>
        </span>

        <details
          ref="moreEl"
          class="dmenu"
          data-testid="defect-more-menu"
          @focusout="onMenuFocusout(moreEl)"
          @toggle="!($event.target as HTMLDetailsElement).open && ((issueSub = false), (stateSub = false))"
        >
          <summary
            class="btn ghost more-btn"
            aria-label="More defect actions"
          >
            <TorIcon
              name="more"
              :size="14"
            />
          </summary>
          <div
            class="dmenu-list"
            @click="closeMenus"
          >
            <!-- M11 (in the sheet): Change state as a sub-toggle listing
                 the allowed moves, each firing `intent` as the wide
                 popover's move does; Compare as the compare link -->
            <template v-if="sheet && kind === 'defect'">
              <button
                v-if="menuTransitions.length"
                class="btn ghost menu-item sub-toggle"
                type="button"
                data-testid="change-state-menu"
                :aria-expanded="stateSub"
                @click.stop="stateSub = !stateSub"
              >
                Change state <span
                  class="caret"
                  aria-hidden="true"
                ><TorIcon
                  name="chevron-right"
                  :size="12"
                /></span>
              </button>
              <template v-if="stateSub">
                <button
                  v-for="s in menuTransitions"
                  :key="s"
                  class="btn ghost menu-item sub-item"
                  type="button"
                  role="menuitem"
                  :data-testid="`action-${s}`"
                  :data-t2="menuTier(s) === 't2'"
                  @click="emit('intent', s)"
                >
                  {{ verbFor(defect.state, s) }}
                </button>
              </template>
              <router-link
                class="btn ghost menu-item"
                :to="{ name: 'defect-compare', params: { ...projectParams(project), defectId: defect.id } }"
                data-testid="action-compare"
                title="Compare occurrences across runs"
              >Compare</router-link>
            </template>
            <button
              class="btn ghost menu-item"
              type="button"
              data-testid="action-mute-cases"
              @click="emit('mute')"
            >
              Mute test cases…
            </button>
            <button
              class="btn ghost menu-item sub-toggle"
              type="button"
              data-testid="create-issue-menu"
              :aria-expanded="issueSub"
              @click.stop="issueSub = !issueSub"
            >
              Create issue <span
                class="caret"
                aria-hidden="true"
              ><TorIcon
                name="chevron-right"
                :size="12"
              /></span>
            </button>
            <template v-if="issueSub">
              <button
                v-for="t in trackerNames"
                :key="t"
                class="btn ghost menu-item sub-item"
                type="button"
                :data-testid="`create-issue-${t}`"
                @click="emit('create-issue', t)"
              >
                Create in {{ t }}
              </button>
              <p
                v-if="!trackerNames.length"
                class="dmenu-note"
              >
                No tracker configured for this project.
              </p>
            </template>
            <button
              class="btn ghost menu-item"
              type="button"
              data-testid="action-copy-issue-text"
              @click="emit('compose-issues')"
            >
              Copy issue text…
            </button>
            <button
              class="btn ghost menu-item"
              type="button"
              aria-keyshortcuts="m"
              @click="emit('merge')"
            >
              Merge…
            </button>
            <button
              class="btn ghost menu-item"
              type="button"
              data-testid="action-copy-link"
              @click="emit('copy-link')"
            >
              Copy link
            </button>
            <button
              class="btn ghost menu-item"
              type="button"
              data-testid="action-open-standalone"
              @click="emit('open-standalone')"
            >
              Open standalone
            </button>
          </div>
        </details>
      </template>

      <!-- ══ SUGGESTION: the queue verb + Dismiss (the tier logic and
           strips live on the view's strip slot) ══ -->
      <template v-else-if="kind === 'suggestion' && suggestion">
        <button
          class="btn primary"
          type="button"
          :title="confirmTitle"
          data-testid="triage-confirm"
          @click="emit('confirm')"
        >
          {{ suggestionVerb }}
        </button>
        <button
          class="btn"
          type="button"
          data-testid="triage-dismiss"
          @click="emit('dismiss')"
        >
          Dismiss
        </button>
      </template>

      <!-- ══ MUTE: Demute (the ruling's word) ══ -->
      <button
        v-else-if="kind === 'mute' && mute"
        class="btn primary"
        type="button"
        data-testid="mute-demute"
        @click="emit('demute')"
      >
        Demute
      </button>
    </div>
  </header>
</template>

<style scoped src="../../styles/detail-chrome.css"></style>

<style scoped>
/* the report's header rhythm (§3.3): crumb row, h1, ONE info line, the
 * next-step sentence, the action row; about 120px to the tabs */
.dhead {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  flex: none;
}
.dhead-toprow {
  display: flex;
  align-items: center;
  min-height: 20px;
}
.dhead-crumb {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.crumb-back {
  border: 0;
  padding: 1px 2px;
  margin: -1px -2px;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
}
.crumb-back:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
.crumb-sep {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.crumb-here {
  color: var(--color-text-muted);
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the title: the report's detail-title grammar (md/600, the .rp-title
 * 2-LINE clamp, the full text in the title attribute); rename lives on
 * the pencil button + the r key, never on the heading itself */
.dtitle-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  min-width: 0;
}
/* the id chip leads the title row (D6): the 18px chip, its own hit
 * area; never squeezes the title (flex: none) */
.dtitle-id {
  flex: none;
}
.dtitle-main {
  margin: 0;
  flex: 1 1 auto;
  min-width: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
/* the rename pencil (the title's one rename entry besides `r`): a
 * quiet 26px icon button beside the heading */
.dtitle-rename {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  margin: 0 -3px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.dtitle-rename:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* P10 (unify-defects-runs-look, 4.2): the rename verb is an ICON-ONLY
 * SQUARE trigger — its coarse band is a 44px square, the registry's own
 * refresh rule (the shared pseudo is as wide as its control, which an
 * icon verb is not) */
@media (pointer: coarse) {
  .dtitle-rename.tor-hit::before {
    inset: calc(50% - 22px);
  }
  /* the band's 6px above the verb need daylight: the sheet bar (a later
   * sibling) would otherwise claim the seam — the hit law's own clamp
   * clause — so the coarse sheet gives the title row the room (a
   * surface opts into room under its OWN coarse rule) */
  .dtitle-row {
    margin-top: 10px;
  }
  /* openspec fix-touch-floors-rest, lot 6: 4px more between the title row
   * and the facts line. With the rail collapsed at 1024 the facts stand on
   * one line and the "2×" link's band (12px over its 19px paint) reached the
   * pencil's lowest row of points. The design's 2px was measured on its own
   * tool: the walk finds the band answering from 1px above its computed top,
   * so 2px left the point taken and 4px clears it by 2 */
  .dtitle-row {
    margin-bottom: 4px;
  }
}
.dtitle-input {
  width: min(46ch, 100%);
  height: 30px;
  padding: 0 8px;
  border: 1px solid var(--color-focus-ring);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
  font-size: var(--tor-text-md);
  font-weight: 600;
}
/* THE FACTS LINE (unify-defects-runs-look, design 6/7, RPT-2's header
 * half): the line IS TorMetaLine — the hand .info-data grammar (whose
 * left-border separators led a wrapped line with "|") retires with the
 * flex line. FX-1's 4px wrapped-line air lives in the LINE PITCH (a
 * flex row-gap is dead around an inline span): the pitch is the font
 * size + 5px, so the wrapped lines' em boxes keep 5px of air */
.dhead-info {
  font-size: var(--tor-text-sm);
  line-height: calc(var(--tor-text-sm) + 5px);
}
/* DEF-9 (design 6): at the compact tier the id chip LEADS the facts
 * line and the title takes its whole row; from 641 the chip rides the
 * title row as today. One chip per tier, never two announced.
 * THE HIDE IS THE PRIMITIVE'S CONTRACT (design 7; the pre-review's F1b):
 * a host that hides an item hides its FACT SPAN (:deep reaches the
 * primitive's span, whose scope attr is the child's, never the host's)
 * so the separator travels with it — the CONTENT alone hidden leaves
 * the line starting on a separator. The fact span renders inline by
 * default, which the compact container restores */
.dhead-info :deep(.tor-meta-fact:has(.facts-id)) {
  display: none;
}
@container (max-width: 640px) {
  .dtitle-id {
    display: none;
  }
  .dhead-info :deep(.tor-meta-fact:has(.facts-id)) {
    display: inline;
  }
}
.info-link {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  cursor: pointer;
  white-space: nowrap;
}
.info-link:hover {
  text-decoration: underline;
}
.info-link:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.info-fact {
  color: var(--color-text-secondary);
  white-space: nowrap;
}
/* the dots keep their fact while the line fits; under a 520px detail
 * container they cede the line to the facts (C3, the registry's
 * @container law: queries on the pane, never the viewport). The host
 * hides the dots' FACT SPAN through :deep (design 7's law; the scoped
 * selector without :deep compiles against the HOST's scope attr, which
 * the primitive's span does not carry — the pre-review's F1c): the
 * item's separator travels with it, never two dots side by side */
@container (max-width: 520px) {
  .dhead-info :deep(.tor-meta-fact:has(.info-history)) {
    display: none;
  }
}
/* the hit/miss dots (FX-2, the sweep's M2): the timeline in
 * miniature, every dot links its run. NO connecting line (the line
 * read as a progress stepper, the exact thing the owner rejected):
 * standalone dots with a 6px gap. Shape carries the outcome class:
 * FILLED = an outcome this defect can claim (its failure, or a linked
 * case passing), HOLLOW = a linked case ran but none passed (the wire
 * cannot say why, so the ring claims nothing) — never color alone. */
/* the strip rides INSIDE the meta line's inline fact (the pre-review's
 * F1a): a block-level flex box here took its own full-width line and
 * left the next line starting on a separator — the break law broken on
 * the very surface that claims it. inline-flex keeps the strip on the
 * line, sized by its dots */
.info-history {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.info-history-item {
  display: flex;
  align-items: center;
  justify-content: center;
  /* M12 (fix-status-contrast): a 24x24 HIT AREA around the 14px dot
 * (WCAG 2.5.8, the audit's lifecycle dot strip finding) — the box
 * grows, the dot never does; the negative margin keeps the strip's
 * visual rhythm unchanged */
  min-width: 24px;
  min-height: 24px;
  margin: -5px 0;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
}
.info-history-dot {
  box-sizing: border-box;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 2px solid currentColor;
  display: flex;
  align-items: center;
  justify-content: center;
}
.info-history-dot::after {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}
/* the hollow no-knowledge ring: the inner fill is gone, the tone is
 * NEUTRAL (never the violet unknown status hue: unknown is a result
 * status, not a defect fact) */
.info-history-dot.hollow::after {
  content: none;
}
.info-history-item.current .info-history-dot {
  border-width: 3px;
}
.hist-status-failed {
  color: var(--color-status-failed-chart, var(--color-status-failed-chart-fill));
}
.hist-status-passed {
  color: var(--color-status-passed-chart, var(--color-status-passed-chart-fill));
}
.hist-nopass {
  color: var(--color-text-muted);
}
/* the next-step sentence */
.dhead-next {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  max-width: 90ch;
}
.dhead-next.law {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 72ch;
  line-height: var(--tor-lh-body);
}
.next-link {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  cursor: pointer;
  text-align: left;
}
.next-link:hover {
  text-decoration: underline;
}
/* openspec fix-touch-floors-rest: the link wears the band, 11px over and
 * under */
@media (pointer: coarse) {
  .next-link {
    margin-block: 11px;
  }
}
.next-link:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.regressed-mark {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  margin-right: 6px;
  color: var(--tor-diff-text);
  font-weight: 500;
}
/* the merged-source presentation: the primary slot becomes the
 * survivor link (advisor round 3: never a reopen that can never match) */
.merged-btn {
  max-width: 300px;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--color-link-text);
}
/* the action row - the popover's POSITIONING CONTEXT: anchoring here
 * (offset 0 from the row's left edge) makes the cqw width clamp exact at
 * every pane width, including the 280px minimum detail pane where the
 * summary's own ~90px inset would push a summary-anchored popover past
 * the pane edge (the FX review must) */
.dactions {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
  text-decoration: none;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.btn.ghost {
  background: none;
}
/* the Compare SPLIT button (FX-2/M4): the word keeps its own click
 * (the defect compare surface), the caret opens the target picker;
 * joined halves share the control radius on the seam */
.compare-split {
  display: inline-flex;
  align-items: stretch;
}
.compare-split .compare-link {
  border-top-right-radius: 0;
  border-bottom-right-radius: 0;
}
.compare-split .compare-caret {
  border-top-left-radius: 0;
  border-bottom-left-radius: 0;
  border-left: 0;
  padding: 0 6px;
}
.compare-split .compare-caret[aria-expanded='true'] {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the fix move's wrapper: the pre-hint sits under the button, revealed
 * on hover/focus (opacity only, never layout) */
.fixwrap {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  position: relative;
}
/* the native-disclosure menus (Change state, more): no modal */
.dmenu {
  position: relative;
}
/* C1: STATIC, never the popover's anchor - the anchor is the action row
 * (.dactions, position:relative) so the cqw clamp is measured from the
 * row's offset-0 left edge; a summary-anchored popover re-clips at the
 * 280px minimum pane (the FX review must) */
.dmenu.state-menu {
  position: static;
}
/* P0-2 (the UI review): in the SHEET the header's one more menu is the
 * home of Change state and Compare (M11), and its list must not hang off
 * the viewport's left edge: anchored to its own 28px summary it spanned
 * x-40 to 140 at 390, 360 and 820. There the menu is static too, so the
 * action row is the anchor and the list opens from the row's left edge */
.dhead.in-sheet details.dmenu {
  position: static;
}
.dhead.in-sheet .dmenu-list {
  right: auto;
  left: 0;
}
/* THE FLOOR (the master's ruling of the fix round: the 44px touch floor
 * is a law for every registry control): on a coarse pointer the header's
 * verbs and its menu's items are 44 high, their own box the target */
@media (pointer: coarse) {
  .dhead .btn {
    min-height: 44px;
  }
  .dhead .more-btn {
    min-width: 44px;
  }
  /* openspec fix-touch-floors-rest, lot 6: the Compare split's caret is an
   * icon alone and stands 44 wide by its box, its height kept; and the
   * action row keeps 4px more under it: the quiet "updated" line's link
   * wears the band, which reached the last row of Change state's 44 */
  .compare-split .compare-caret {
    min-width: 44px;
  }
  .dactions {
    margin-bottom: 4px;
  }
}
.menu-btn {
  list-style: none;
  display: inline-flex;
  align-items: center;
}
.menu-btn::-webkit-details-marker,
.more-btn::-webkit-details-marker,
.sub-toggle::-webkit-details-marker {
  display: none;
}
.caret {
  color: var(--color-text-muted);
}
.more-btn {
  list-style: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  padding: 0;
}
.dmenu-list {
  position: absolute;
  right: 0;
  top: calc(100% + 4px);
  z-index: 20;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 180px;
  padding: 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dmenu-list .btn {
  justify-content: flex-start;
  border: 0;
  width: 100%;
}
.sub-item {
  padding-left: 20px;
}
.dmenu-note {
  margin: 0;
  padding: 4px 8px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 22ch;
}
/* the fix pre-hint: quiet, adjacent, honest; absolutely positioned so
 * its reveal never shifts the header layout */
.fix-hint {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 15;
  margin: 0;
  padding: 4px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-sm);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 46ch;
  white-space: normal;
}
/* ── the Change-state path popover (§3.4) ──────────────────────────────
 * the track on top, the allowed moves under a soft rule, each with its
 * consequence line (the aria-describedby target). C1: the popover
 * anchors at the summary's LEFT edge and opens RIGHTWARD (anchoring
 * right made it open past the pane's left edge, where the pane's
 * overflow cut the path-teaching surface); the width clamps to the
 * .dview container (cqw), so the bbox stays inside the pane at every
 * verified width */
.state-pop {
  position: absolute;
  left: 0;
  top: calc(100% + 4px);
  z-index: 20;
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: min(400px, calc(100cqw - 32px));
  padding: 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.state-items {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-top: 6px;
  border-top: 1px solid var(--color-border-subtle);
}
.state-item {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 6px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.state-item:hover {
  background: var(--color-control-bg-hover);
}
.state-item-head {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.state-item-verb {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.state-item-tag {
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  line-height: 16px;
}
.state-item-why {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  .info-history-item {
    min-width: 44px;
  }
}
</style>
