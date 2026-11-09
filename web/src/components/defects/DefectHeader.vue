<script setup lang="ts">
/**
 * DefectHeader (openspec add-defect-view-refactoring §2.4, S2 →
 * redesign A3/A4 → DETAIL V2 §2/§4): the ONE header grammar for every
 * subject kind (defect | suggestion | mute):
 *
 *   glyph (crossfaded on kind change) · title (inline rename for
 *   defects) · facts line (numbers link to the tabs they count) ·
 *   the stepper (defects: five chips; suggestions: a leading Queue
 *   step; mutes: the law sentence instead) · the ACTION BAR (the one
 *   place to act, its verbs per kind) — and the right bar slot (pager
 *   · Full size · Open standalone · Close) lives on the view, not
 *   here.
 *
 * Kinds differ ONLY in primary verb, stepper state and copy (the v2
 * law): defects keep the A4 action bar (one primary + Change state ▾ +
 * Mute test cases… + Compare + Create issue ▾ + ⋯), suggestions carry
 * Confirm / Merge / Verify (queueVerb) plus Dismiss, mutes carry
 * Demute. Every entry still emits the same intents into the view's
 * T1/T2 tier handlers; the `action-<to>` test ids are kept.
 */
import { computed, nextTick, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import type { Mute } from '@/api/types'
import TorIcon from '@/components/TorIcon.vue'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import StateStepper from '@/components/defects/StateStepper.vue'
import {
  isRegression,
  keyForIntent,
  primaryIntent,
  transitionAllowed,
  verbFor,
  type WireState,
} from '@/components/defects/workflow'
import { queueVerb } from '@/components/defects/registryRows'

const props = defineProps<{
  project: string
  /** the subject kind: only one of the three bodies is set */
  kind: 'defect' | 'suggestion' | 'mute'
  defect?: SignatureDefect | null
  suggestion?: SignatureSuggestion | null
  mute?: Mute | null
  /** the merge candidate's title (suggestion facts chip; '' hides it) */
  candidateTitle?: string
  /** the driving defect's title (mute facts; '' degrades to the id) */
  driverTitle?: string
  /** the defect-driven mutes that a closing move lifts (detail.mutes) */
  muteCount: number
  /** the verification policy summary for the fix pre-hint, or null */
  policySummary: string | null
  /** the `r` key's counter (§2.5): each bump focuses the rename input */
  renameHint: number
  /** the right bar's tracker picker feed (Create issue ▾); [] = none */
  trackerNames: string[]
  /** the runs count the facts line links to (from the timeline feed) */
  runsCount?: number
  /** the issues count for the Create-issue aria context */
  issuesCount?: number
}>()

const emit = defineEmits<{
  intent: [to: string]
  mute: []
  merge: []
  'copy-link': []
  /** the title PATCHed: the parent refetches the detail */
  renamed: []
  /** the suggestion verbs (QueueDetail's tier logic lives in the view) */
  confirm: []
  dismiss: []
  /** the mute's primary verb */
  demute: []
  /** Create issue ▾ picked a tracker */
  'create-issue': [tracker: string]
  /** Copy issue text… (the composer dialog opens on the view) */
  'compose-issues': []
  /** a facts-line number opened a tab (the v2 law: every number links) */
  'open-tab': [tab: string]
  /** the confidence chip's candidate defect (suggestion facts) */
  'open-defect': [id: string]
}>()

const toast = useToastStore()

// --- the kind grammar (v2 §4): glyph, title, facts, stepper ---------------------

const glyphStatus = computed(() => {
  if (props.kind === 'defect') return props.defect?.state ?? 'new'
  return props.kind === 'suggestion' ? 'queue' : 'muted'
})

/** the title per kind: the defect title (renameable), the sample
 *  message's first line (never clipped), the test case name */
const title = computed(() => {
  if (props.kind === 'defect') return props.defect?.title ?? ''
  if (props.kind === 'suggestion')
    return (
      props.suggestion?.sampleMessage?.split('\n')[0]?.slice(0, 200) ||
      props.suggestion?.id.slice(0, 24) ||
      ''
    )
  return props.mute?.caseName || props.mute?.caseId.slice(0, 14) || ''
})

const renamable = computed(() => props.kind === 'defect' && !!props.defect)

/** the confidence chip (suggestion facts): the wire's honest tier */
const confidenceChip = computed(() => {
  const s = props.suggestion
  if (!s) return null
  if (s.kind === 'verify') return { text: 'Verify suggestion: the defect stayed fixed without N green runs', to: s.defectId ?? '' }
  if (s.kind === 'fingerprint' && s.confidence === 'medium' && s.defectId)
    return {
      text: `Message match: merge candidate for "${props.candidateTitle || s.defectId.slice(0, 10)}" (medium)`,
      to: s.defectId,
    }
  if (s.kind === 'scope' && s.defectId)
    return { text: `Scoped to defect ${s.defectId.slice(0, 10)}`, to: s.defectId }
  return { text: 'Fingerprint match: new defect', to: '' }
})

const facts = computed(() => {
  if (props.kind === 'defect') {
    const d = props.defect
    if (!d) return []
    const bits: { text: string; tab?: string }[] = []
    const runs = props.runsCount
    bits.push({ text: `${d.occurrences}×` })
    if (runs !== undefined && runs > 0)
      bits.push({ text: `${runs} test run${runs === 1 ? '' : 's'}`, tab: 'testruns' })
    bits.push({ text: `${d.caseCount ?? 0} test case${(d.caseCount ?? 0) === 1 ? '' : 's'}`, tab: 'testcases' })
    bits.push({ text: `first ${relTime(d.createdAt)}` })
    if (d.lastOccurrenceAt) bits.push({ text: `last ${relTime(d.lastOccurrenceAt)}` })
    bits.push({ text: d.category })
    return bits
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
  const driven = m.defectId
    ? `Driven by "${props.driverTitle || m.defectId.slice(0, 10)}" (lifts when it closes)`
    : 'Manual mute'
  return [
    { text: driven },
    { text: `by ${m.createdBy}` },
    { text: relTime(m.createdAt) },
    ...(m.until ? [{ text: `expires ${relTime(m.until)}` }] : []),
  ]
})

const muteLaw = computed(
  () =>
    'While muted, this case stays recorded on test runs and defects but stops failing test run verdicts. Demuting is immediate.',
)

// --- the defect action bar (A4, unchanged intents) -------------------------------

const primaryTo = computed(() => primaryIntent(props.defect?.state ?? ''))
const primaryVerb = computed(() =>
  props.defect?.state ? verbFor(props.defect.state, primaryTo.value) : '',
)
const primaryKey = computed(() => keyForIntent(primaryTo.value, props.defect?.state ?? ''))
/** the pre-hint shows only for the move that lifts mutes (§1.3 #5) */
const showFixHint = computed(() => primaryTo.value === 'fixed')
const hintShown = ref(false)
const fixHint = computed(() => {
  const policy = props.policySummary ?? 'project policy'
  return `Mutes this defect drove are lifted. Verification: ${policy}.`
})
const regressed = computed(() =>
  isRegression(props.defect?.state ?? '', props.defect?.fixedAt, props.defect?.verifyExempt),
)

/** the Change-state menu: every allowed transition that is neither the
 *  primary verb nor the current state, in stepper order — the menu is
 *  the stepper's button set, relocated (A4) */
const menuTransitions = computed<readonly WireState[]>(() => {
  const order: readonly WireState[] = ['new', 'known', 'fixed', 'verified', 'invalid']
  const state = props.defect?.state ?? ''
  return order.filter(
    (s) => s !== state && s !== primaryTo.value && transitionAllowed(state, s),
  )
})

/** the suggestion's primary verb label (QueueDetail's queueVerb law) */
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

// --- inline rename (A3; S0's PATCH /defects/{id} {title}) --------------------

const editing = ref(false)
const draft = ref('')
const renameEl = ref<HTMLInputElement | null>(null)
const saving = ref(false)

/** the `r` key: open + focus the rename input */
watch(
  () => props.renameHint,
  async () => {
    if (!renamable.value) return
    editing.value = true
    await nextTick()
    renameEl.value?.focus()
    renameEl.value?.select()
  },
)

function startRename() {
  if (!renamable.value) return
  draft.value = props.defect?.title ?? ''
  editing.value = true
  void nextTick().then(() => {
    renameEl.value?.focus()
    renameEl.value?.select()
  })
}

async function saveRename() {
  const next = draft.value.trim()
  if (!next || next === props.defect?.title || saving.value || !props.defect) {
    editing.value = false
    return
  }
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
    toast.error(failText('Title not saved', err))
  } finally {
    saving.value = false
  }
}

function cancelRename() {
  editing.value = false
}

// --- the disclosures: any pick inside closes them -----------------------------

const stateMenuEl = ref<HTMLDetailsElement | null>(null)
const moreEl = ref<HTMLDetailsElement | null>(null)
const issueMenuEl = ref<HTMLDetailsElement | null>(null)
function closeMenus() {
  if (stateMenuEl.value) stateMenuEl.value.open = false
  if (moreEl.value) moreEl.value.open = false
  if (issueMenuEl.value) issueMenuEl.value.open = false
}
</script>

<template>
  <div class="detail-head">
    <div class="detail-head-main">
      <div class="dtitle-row">
        <!-- the glyph crossfades on kind change (v2 motion: the one
             moment that explains "the queue item became this defect") -->
        <Transition name="kindfade">
          <DefectStatusGlyph
            :key="glyphStatus"
            :status="glyphStatus"
          />
        </Transition>
        <p
          v-if="!editing"
          class="dtitle-main"
          data-testid="defect-title"
          :title="renamable ? 'Rename (r)' : title"
          :tabindex="renamable ? 0 : undefined"
          :role="renamable ? 'button' : undefined"
          :aria-label="renamable ? 'Rename this defect' : undefined"
          @click="startRename"
          @keydown.enter.prevent="startRename"
        >
          {{ title }}
        </p>
        <input
          v-else
          ref="renameEl"
          v-model="draft"
          class="dtitle-input tor-mono"
          type="text"
          maxlength="300"
          aria-label="Defect title"
          data-testid="defect-title-input"
          :disabled="saving"
          @keydown.enter.prevent="saveRename"
          @keydown.esc.prevent="cancelRename"
          @blur="saveRename"
        >
      </div>
      <StateStepper
        v-if="kind === 'defect' && defect"
        :state="defect.state"
        :regressed="regressed"
      />
      <StateStepper
        v-else-if="kind === 'suggestion'"
        state=""
        queue
      />
      <p
        v-else
        class="dsub law"
      >
        {{ muteLaw }}
      </p>
      <!-- the facts line: every number links to the tab it counts -->
      <p class="dsub">
        <template
          v-for="(b, i) in facts"
          :key="i"
        >
          <template v-if="i">
            ·
          </template><button
            v-if="b.tab"
            class="dsub-link tor-nums"
            type="button"
            :data-testid="`facts-open-${b.tab}`"
            @click="emit('open-tab', b.tab)"
          >
            {{ b.text }}
          </button><template v-else>
            <span class="tor-nums">{{ b.text }}</span>
          </template>
        </template>
        <template v-if="kind === 'suggestion' && confidenceChip">
          <span class="chip-sep"> · </span>
          <button
            v-if="confidenceChip.to"
            class="conf-link"
            type="button"
            data-testid="suggestion-confidence"
            title="Open the candidate defect"
            @click="emit('open-defect', confidenceChip.to)"
          >
            {{ confidenceChip.text }}
          </button>
          <span
            v-else
            class="conf-link"
            data-testid="suggestion-confidence"
          >{{ confidenceChip.text }}</span>
        </template>
      </p>
    </div>
    <div class="dactions">
      <!-- ══ DEFECT: the A4 bar + the v2 additions ══ -->
      <template v-if="kind === 'defect' && defect">
        <span
          v-if="primaryTo"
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

        <!-- A4: the remaining allowed transitions — the stepper's old
             buttons live here now, keyed action-<to> as before -->
        <details
          v-if="menuTransitions.length"
          ref="stateMenuEl"
          class="dmenu"
          data-testid="change-state-menu"
        >
          <summary
            class="btn ghost menu-btn"
            aria-label="Change state"
          >
            Change state <span
              class="caret"
              aria-hidden="true"
            ><TorIcon
              name="chevron-down"
              :size="11"
            /></span>
          </summary>
          <div
            class="dmenu-list"
            @click="closeMenus"
          >
            <button
              v-for="s in menuTransitions"
              :key="s"
              class="btn ghost menu-item"
              type="button"
              :data-testid="`action-${s}`"
              :aria-keyshortcuts="keyForIntent(s, defect.state) || undefined"
              @click="emit('intent', s)"
            >
              {{ verbFor(defect.state, s) }}
            </button>
          </div>
        </details>

        <button
          class="btn ghost"
          type="button"
          data-testid="action-mute-cases"
          @click="emit('mute')"
        >
          Mute test cases…
        </button>
        <router-link
          class="btn ghost compare-link"
          :to="{ name: 'defect-compare', params: { project: project, defectId: defect.id } }"
          data-testid="action-compare"
          title="Compare occurrences across runs (full view)"
        >Compare occurrences →</router-link>
        <!-- v2 F5: Create issue ▾ (the tracker picker) -->
        <details
          ref="issueMenuEl"
          class="dmenu"
          data-testid="create-issue-menu"
        >
          <summary
            class="btn ghost menu-btn"
            aria-label="Create issue in a tracker"
          >
            Create issue <span
              class="caret"
              aria-hidden="true"
            ><TorIcon
              name="chevron-down"
              :size="11"
            /></span>
          </summary>
          <div
            class="dmenu-list"
            @click="closeMenus"
          >
            <button
              v-for="t in trackerNames"
              :key="t"
              class="btn ghost menu-item"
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
          </div>
        </details>
        <details
          ref="moreEl"
          class="dmenu"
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
              data-testid="action-copy-issue-text"
              @click="emit('compose-issues')"
            >
              Copy issue text…
            </button>
            <button
              class="btn ghost menu-item"
              type="button"
              data-testid="action-copy-link"
              @click="emit('copy-link')"
            >
              Copy link
            </button>
          </div>
        </details>
      </template>

      <!-- ══ SUGGESTION: Confirm / Merge / Verify + Dismiss (the tier
           logic and strips live on the view's strip slot) ══ -->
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
  </div>
</template>

<style scoped>
.detail-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  justify-content: space-between;
  flex-wrap: wrap;
}
.detail-head-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.dtitle-row {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  min-width: 0;
}
.dtitle-main {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
  border-radius: var(--tor-radius-control);
  cursor: default;
  /* long titles wrap to 3 lines at most; the full text stays available
   * via rename (v2 §2) */
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.dtitle-main[role='button'] {
  cursor: text;
}
.dtitle-main[role='button']:hover,
.dtitle-main[role='button']:focus-visible {
  color: var(--color-link-text);
}
.dtitle-main[role='button']:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.dsub {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.dsub.law {
  color: var(--color-text-muted);
  max-width: 72ch;
  line-height: var(--tor-lh-body);
}
/* the facts line's tab links (v2: every number links to its tab) */
.dsub-link,
.conf-link {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  cursor: pointer;
}
.dsub-link:hover,
.conf-link:hover {
  text-decoration: underline;
}
.dsub-link:focus-visible,
.conf-link:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: var(--tor-radius-control);
}
.dactions {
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
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
/* the fix move's wrapper: the pre-hint sits under the button, revealed
 * on hover/focus (opacity only, never layout) */
.fixwrap {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  position: relative;
}
/* the native-disclosure menus (Change state, Create issue, overflow):
   no modal */
.dmenu {
  position: relative;
}
.menu-btn {
  list-style: none;
  display: inline-flex;
  align-items: center;
}
.menu-btn::-webkit-details-marker,
.more-btn::-webkit-details-marker {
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
  min-width: 160px;
  padding: 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, var(--tor-radius-control));
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dmenu-list .btn {
  justify-content: flex-start;
  border: 0;
  width: 100%;
}
.dmenu-note {
  margin: 0;
  padding: 4px 8px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 22ch;
}
/* the fix pre-hint: quiet, adjacent, honest — absolutely positioned so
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
/* the kind-change crossfade (v2 motion): opacity only, 200ms, instant
 * under reduced motion */
.kindfade-enter-active,
.kindfade-leave-active {
  transition: opacity 200ms cubic-bezier(0.25, 1, 0.5, 1);
}
.kindfade-enter-from,
.kindfade-leave-to {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .kindfade-enter-active,
  .kindfade-leave-active {
    transition: none;
  }
}
</style>
