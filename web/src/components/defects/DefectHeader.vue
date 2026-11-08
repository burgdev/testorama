<script setup lang="ts">
/**
 * DefectHeader (openspec add-defect-view-refactoring §2.4, slice S2 →
 * redesign A3/A4): the title (inline rename via S0's PATCH
 * /defects/{id}), the READ-ONLY StateStepper, the facts line, and the
 * ACTION BAR — after A4 the one place to act:
 *
 *   - one filled primary button for the next state (primaryIntent's
 *     canonical forward move, verbFor's verb);
 *   - a "Change state ▾" menu holding the remaining ALLOWED
 *     transitions (transitionAllowed only — the machine's 409 stays
 *     impossible from the UI; unreachable moves are absent, never
 *     greyed);
 *   - Mute cases…;
 *   - Compare occurrences → (the full-view route; compare is not a
 *     tab by the ratified design);
 *   - the ⋯ overflow (Merge…, Copy link).
 *
 * Every entry still emits the same intents into DefectDetail's T1/T2
 * tier handlers; the `action-<to>` test ids are kept (they moved here
 * from the stepper with the transitions). The Mark-fixed primary
 * carries the §1.3 #5 pre-hint on hover/focus.
 */
import { computed, nextTick, ref, watch } from 'vue'
import { api } from '@/api/client'
import { relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import type { SignatureDefect } from '@/components/defects/signature'
import StateStepper from '@/components/defects/StateStepper.vue'
import {
  isRegression,
  keyForIntent,
  primaryIntent,
  transitionAllowed,
  verbFor,
  type WireState,
} from '@/components/defects/workflow'

const props = defineProps<{
  project: string
  defect: SignatureDefect
  /** the defect-driven mutes that a closing move lifts (detail.mutes) */
  muteCount: number
  /** the verification policy summary for the fix pre-hint, or null */
  policySummary: string | null
  /** the `r` key's counter (§2.5): each bump focuses the rename input */
  renameHint: number
}>()

const emit = defineEmits<{
  intent: [to: string]
  mute: []
  merge: []
  'copy-link': []
  /** the title PATCHed: the parent refetches the detail */
  renamed: []
}>()

const toast = useToastStore()

const primaryTo = computed(() => primaryIntent(props.defect.state))
const primaryVerb = computed(() =>
  props.defect.state ? verbFor(props.defect.state, primaryTo.value) : '',
)
const primaryKey = computed(() => keyForIntent(primaryTo.value, props.defect.state))
/** the pre-hint shows only for the move that lifts mutes (§1.3 #5) */
const showFixHint = computed(() => primaryTo.value === 'fixed')
const hintShown = ref(false)
const fixHint = computed(() => {
  const policy = props.policySummary ?? 'project policy'
  return `Mutes this defect drove are lifted. Verification: ${policy}.`
})
const regressed = computed(() =>
  isRegression(props.defect.state, props.defect.fixedAt, props.defect.verifyExempt),
)

/** the Change-state menu: every allowed transition that is neither the
 *  primary verb nor the current state, in stepper order — the menu is
 *  the stepper's button set, relocated (A4) */
const menuTransitions = computed<readonly WireState[]>(() => {
  const order: readonly WireState[] = ['new', 'known', 'fixed', 'verified', 'invalid']
  return order.filter(
    (s) => s !== props.defect.state && s !== primaryTo.value && transitionAllowed(props.defect.state, s),
  )
})

const facts = computed(() => {
  const d = props.defect
  const bits = [
    d.category,
    `${d.occurrences} occurrences`,
    `${d.caseCount ?? 0} cases`,
    `first seen ${relTime(d.createdAt)}`,
  ]
  if (d.lastOccurrenceAt) bits.push(`last seen ${relTime(d.lastOccurrenceAt)}`)
  return bits.join(' · ')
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
    editing.value = true
    await nextTick()
    renameEl.value?.focus()
    renameEl.value?.select()
  },
)

function startRename() {
  draft.value = props.defect.title
  editing.value = true
  void nextTick().then(() => {
    renameEl.value?.focus()
    renameEl.value?.select()
  })
}

async function saveRename() {
  const next = draft.value.trim()
  if (!next || next === props.defect.title || saving.value) {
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
    toast.error(`Title not saved: ${(err as Error).message}`)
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
function closeMenus() {
  if (stateMenuEl.value) stateMenuEl.value.open = false
  if (moreEl.value) moreEl.value.open = false
}
</script>

<template>
  <div class="detail-head">
    <div class="detail-head-main">
      <p
        v-if="!editing"
        class="dtitle-main"
        data-testid="defect-title"
        title="Rename (r)"
        tabindex="0"
        role="button"
        aria-label="Rename this defect"
        @click="startRename"
        @keydown.enter.prevent="startRename"
      >
        {{ defect.title }}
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
      <StateStepper
        :state="defect.state"
        :regressed="regressed"
      />
      <p class="dsub">
        {{ facts }}
      </p>
    </div>
    <div class="dactions">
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
          >▾</span>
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
        Mute cases…
      </button>
      <router-link
        class="btn ghost compare-link"
        :to="{ name: 'defect-compare', params: { project: project, defectId: defect.id } }"
        data-testid="action-compare"
        title="Compare occurrences across runs (full view)"
      >Compare occurrences →</router-link>
      <details
        ref="moreEl"
        class="dmenu"
      >
        <summary
          class="btn ghost more-btn"
          aria-label="More defect actions"
        >
          ⋯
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
            data-testid="action-copy-link"
            @click="emit('copy-link')"
          >
            Copy link
          </button>
        </div>
      </details>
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
.dtitle-main {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
  border-radius: var(--tor-radius-control);
  cursor: text;
}
.dtitle-main:hover,
.dtitle-main:focus-visible {
  color: var(--color-link-text);
}
.dtitle-main:focus-visible {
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
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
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
/* the native-disclosure menus (Change state, overflow): no modal */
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
</style>
