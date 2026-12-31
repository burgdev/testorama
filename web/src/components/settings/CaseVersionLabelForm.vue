<script setup lang="ts">
/**
 * CaseVersionLabelForm (openspec add-case-descriptions-versions, task 3):
 * the cases.version_label editor — WHICH label kind or run property
 * tags a case's manual revisions (the tag rides BESIDE the per-case
 * increment; it never replaces it).
 *
 * UNDER A COARSE POINTER (openspec fix-touch-floors-settings, lot 2): the
 * three kinds of key are 24 px segments and keep their boxes; each wears
 * the house's band (`tor-hit`), and the key field stands 44 by the shared
 * coarse rule (base.css). Nothing moves under a fine pointer.
 *
 *   scope=project  one InheritableSetting row (Inherit = the global
 *                  plane answers) writing the project KV plane
 *   scope=global   the root plane's plain editor writing the runtime
 *                  settings row (the stored value is the JSON-encoded
 *                  string — the Go reader json.Unmarshals it, so the
 *                  write wraps it in quotes; the read unwraps)
 *
 * The qualified key (label:<kind> | property:<key>) is validated
 * client-side with the same shape law as the server's
 * ParseCaseVersionKey, so a typo never becomes a silent 400 toast.
 *
 * AUTOSAVE (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave"): a standing setting, so every change persists at once
 * with no pending state (no Save button, no "unsaved changes" note).
 * The qualifier picks and Off write on their change; the key commits on
 * its change (blur or Enter: the native event), never per keystroke; a
 * key that fails the shape law is never written (the note at the field,
 * the field marked invalid, the last saved value standing). The Manual
 * switch is a change: it seeds the key from the global plane and writes
 * at once (never a draft). A write is silent on success; a refusal
 * shows its error under the key and the field keeps the user's text.
 *
 * A write held behind one in flight composes its body when it RUNS, so
 * it re-checks the shape law inside the callback (the sonnet code review
 * of round 1, item 2: a gate held only when the write is enqueued let a
 * key typed meanwhile be written).
 *
 * THE PROJECT SCOPE READS THE EFFECTIVE ANSWER (openspec
 * effective-version-label, W1 to W5): the project's effective-settings read
 * carries `caseVersionLabel`, the label in force with its source — `project`
 * gives the project's stored value, `global` the inherited one, `default`
 * neither — so a reader without instance rights reads the value the server
 * applies to every manual revision. The instance plane's read is asked there
 * under an override alone, for the chain's global row. A value that is not
 * stated is unknown, never "not set": a null (the instance row is flagged
 * secret), a refused or failed read, an answer without the field. It seeds
 * nothing, so the Manual switch writes nothing until a value is picked; the
 * global layer states the phrase, never the built-in default. Every read is
 * keyed to its ask (the standing rule of fix-late-answers-and-order): a
 * former project's late answer or failure moves nothing. The Global tab keeps
 * the instance read: on it, Off with an unread value saves nothing and says
 * why.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, ApiError } from '@/api/client'
import { failText } from '@/lib/errorText'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useToastStore } from '@/stores/toast'
import { useWriteQueue } from './autosave'
import InheritableSetting from './InheritableSetting.vue'
import type { InheritLayer, InheritMode } from './inheritable'

const props = defineProps<{ scope: 'global' | 'project'; project?: string }>()

const toast = useToastStore()
const loading = ref(true)
const queue = useWriteQueue()
/** the last refused write's error, under the key (the field keeps the user's text) */
const saveError = ref('')
/** Manual picked while nothing is stored yet: keeps the editor open; the
 *  switch itself writes at once, so the flag outlives only a refused write,
 *  a seeded value the shape law refuses, or an unread global value (nothing
 *  is written until a value is picked) */
const manualDraft = ref(false)

const SETTING_KEY = 'cases.version_label'

/** what each plane stores (null = no row, or a global row that was not read) */
const globalRaw = ref<string | null>(null)
const projectRaw = ref<string | null>(null)
/** why the global value is unknown ('' = the read answered) */
const globalUnread = ref('')
/** why Off, clicked on the global tab, saved nothing ('' = not refused):
 *  the reason at the click, which a later read must not empty */
const offRefused = ref('')

/** the editor's working copy: '' = off, else the QUALIFIED key */
const qualified = ref('')

const isProject = computed(() => props.scope === 'project')
const hasStored = computed(() => (isProject.value ? projectRaw.value !== null : globalRaw.value !== null))
const mode = computed<InheritMode>(() => (hasStored.value || manualDraft.value ? 'manual' : 'inherit'))
/** nothing stored here and the global value unread: no value is known or picked */
const unknown = computed(() => globalUnread.value !== '' && !hasStored.value)

// ── the qualified key's two halves ────────────────────────────────────────

type Qualifier = 'label' | 'property'
const QUALIFIERS: { value: Qualifier; label: string; hint: string }[] = [
  { value: 'label', label: 'Label kind', hint: "reads the case's latest result's LABELS (e.g. a version label riding every result)" },
  { value: 'property', label: 'Run property', hint: "reads that result's RUN's properties (where versions usually live, e.g. build.version)" },
]

const qualifier = computed<Qualifier>(() => (qualified.value.startsWith('label:') ? 'label' : qualified.value.startsWith('property:') ? 'property' : 'label'))
const keyPart = computed(() => qualified.value.slice(qualified.value.indexOf(':') + 1))
/** the label-kind shape (mirrors model.ValidLabelKind) */
const LABEL_KIND_RE = /^[-_.a-zA-Z0-9]{1,128}$/
const keyError = computed(() => {
  const k = keyPart.value.trim()
  if (!k) return '' // empty = off, a legal state
  if (qualifier.value === 'label' && !LABEL_KIND_RE.test(k)) {
    return 'A label kind is 1-128 chars of letters, digits, -, _ or .'
  }
  if (k.length > 128) return 'The property key is at most 128 chars'
  return ''
})

/** a qualifier pick is a change: written at once */
function setQualifier(q: Qualifier) {
  qualified.value = `${q}:${keyPart.value.trim()}`
  commit()
}
function setKey(k: string) {
  qualified.value = `${qualifier.value}:${k}`
}
/** Off is a change too. Where nothing was seeded it is the reader's pick of
 *  the empty value, which commit() would read as unchanged */
function setOff() {
  qualified.value = ''
  if (isProject.value && unknown.value) return write()
  offRefused.value = unknown.value ? globalUnread.value : ''
  commit()
}

/** the save body's value: '' when the editor holds no usable key */
function saveValue(): string {
  const k = keyPart.value.trim()
  if (!k) return ''
  return `${qualifier.value}:${k}`
}

const dirty = computed(() => {
  const stored = isProject.value ? projectRaw.value : globalRaw.value
  return saveValue() !== (stored ?? '')
})

function displayValue(v: string | null | undefined): string {
  if (v === null || v === undefined) return ''
  return v === '' ? 'off · revisions untagged' : v
}

/** the global editor's effective note: what every project without its own
 *  key reads. The editor's value (every change persists at once), EXCEPT
 *  while the key fails the shape law or the last write was refused: the
 *  editor's value is then NOT what the server holds, and the note names
 *  the stored value (the last saved value standing, the same truth the
 *  field's error tells; the note used to announce an invalid key as
 *  effective: fix round 2, found in the item 2 pair) */
function effectiveNote(): string {
  if (globalUnread.value) return globalUnread.value
  const v = keyError.value || saveError.value ? globalRaw.value : saveValue()
  return displayValue(v) || 'off · revisions untagged'
}

const layers = computed<InheritLayer[]>(() => {
  const chain: InheritLayer[] = [
    { plane: 'default', set: true, value: '', display: 'off · revisions untagged' },
  ]
  if (globalUnread.value) {
    // set, so the inherited preview answers with the phrase, never the built-in default
    chain.push({ plane: 'global', set: true, value: '', display: globalUnread.value })
  } else if (globalRaw.value !== null) {
    chain.push({ plane: 'global', set: true, value: '', display: displayValue(globalRaw.value) })
  } else {
    chain.push({ plane: 'global', set: false, value: '' })
  }
  if (isProject.value) {
    chain.push({
      plane: 'project',
      set: projectRaw.value !== null,
      value: '',
      display: displayValue(projectRaw.value),
      // Manual with nothing stored yet (nothing picked, a write in flight or
      // refused): the inherited answer is still the one in force
      inheritsWhenEmpty: !hasStored.value,
    })
  }
  return chain
})

// ── loads ─────────────────────────────────────────────────────────────────

/** the global row's stored value is the JSON-encoded string — unwrap it */
function unwrapGlobal(raw: string | undefined): string | null {
  if (raw === undefined) return null
  try {
    const v = JSON.parse(raw)
    return typeof v === 'string' ? v : String(v)
  } catch {
    return raw // a hand-typed unquoted row: read it as-is, the save re-encodes
  }
}

/** the project's effective-settings read, for the label (openspec
 *  effective-version-label, F1): always present, with two members. `value` is
 *  the parsed key, '' for off, or null where the instance row that applies is
 *  flagged secret (it still tags revisions; its text is stated to no reader);
 *  `source` names the plane that answered */
interface CaseVersionLabelRead {
  value: string | null
  source: 'project' | 'global' | 'default'
}
const SOURCES: ReadonlySet<string> = new Set(['project', 'global', 'default'])
/** a well-formed answer: null is the instance row's alone (F1) */
function isAnswer(field: unknown): field is CaseVersionLabelRead {
  if (typeof field !== 'object' || field === null) return false
  const { value, source } = field as { value?: unknown; source?: unknown }
  if (typeof source !== 'string' || !SOURCES.has(source)) return false
  return typeof value === 'string' || (value === null && source === 'global')
}

/** the ask's key (the standing rule of fix-late-answers-and-order, W5): every
 *  load raises the sequence, and an answer or a failure lands only while both
 *  the sequence and the project are still the form's */
let askSeq = 0
/** false once unmounted: a project switch REMOUNTS the form (SettingsView keys it by project) */
let alive = true
onBeforeUnmount(() => {
  alive = false
})
const UNSEEN = 'not visible to this role'
const UNREAD = 'could not be read'
function phrase(err: unknown): string {
  return err instanceof ApiError && err.status === 403 ? UNSEEN : UNREAD
}

/** the instance's settings read: the Global tab's own (W6), and at the
 *  project scope the chain's global row under an override (W2) */
async function readInstance(current: () => boolean): Promise<void> {
  try {
    const res = await api<{ data?: { name: string; value?: string }[] }>('/api/v1/settings')
    if (!current()) return
    const row = res.data?.find((e) => e.name === SETTING_KEY)
    globalRaw.value = row && row.value !== undefined ? unwrapGlobal(row.value) : null
    globalUnread.value = ''
  } catch (err) {
    if (!current()) return
    globalRaw.value = null // the admin plane is unreadable to project editors
    globalUnread.value = phrase(err)
  }
}

/** the project scope's read (W1): the label in force and its source from the
 *  effective answer, one answer that cannot disagree with itself. `project`
 *  gives the project's stored value and asks the instance read for the
 *  chain's global row (W2); `global` the inherited one, a null reading as
 *  unknown (S4); `default` neither. An answer without the field, a refusal
 *  or a failure is unknown, never unset (W4, W5): a seed ask states the
 *  phrase in the global layer (its values were cleared when it was asked) and
 *  a re-read keeps what stood; the two failures speak the toast a failed
 *  project read speaks */
async function readProject(project: string, current: () => boolean, seed: boolean): Promise<void> {
  let answer: CaseVersionLabelRead | null = null
  let unread = ''
  try {
    const res = await api<{ caseVersionLabel?: unknown }>(`/api/v1/projects/${encodeURIComponent(project)}/settings/effective`)
    const field = res?.caseVersionLabel
    if (isAnswer(field)) answer = field
    else unread = UNREAD
  } catch (err) {
    if (!current()) return
    toast.error(failText('The version label setting did not load', err))
    unread = phrase(err)
  }
  if (!current()) return
  if (!answer) {
    if (seed) globalUnread.value = unread
    return
  }
  globalUnread.value = ''
  if (answer.source === 'project') {
    projectRaw.value = answer.value
    await readInstance(current)
    if (!current()) return
  } else {
    projectRaw.value = null
    if (answer.source === 'global' && answer.value === null) globalUnread.value = UNSEEN
    globalRaw.value = answer.source === 'global' ? answer.value : null
  }
  if (seed) qualified.value = projectRaw.value ?? ''
}

/** the Global tab's read (W6): the instance's settings, as before */
async function readGlobal(current: () => boolean, seed: boolean): Promise<void> {
  await readInstance(current)
  if (!current()) return
  projectRaw.value = null
  if (seed) qualified.value = globalRaw.value ?? ''
}

/** `seed` (the mount, a project change): the editor takes the stored
 *  value and the Manual flag resets; after a write the planes are read
 *  again WITHOUT the skeleton and WITHOUT touching the editor (a key
 *  the user is typing into is never replaced under them) */
async function load(seed = true) {
  const project = props.project
  const seq = ++askSeq
  const current = (): boolean => alive && seq === askSeq && project === props.project
  if (seed) {
    loading.value = true
    manualDraft.value = false
    if (isProject.value) {
      // a newly chosen project starts empty: the former project's values go
      // now, and its late answer or failure moves nothing
      projectRaw.value = null
      globalRaw.value = null
      globalUnread.value = ''
      qualified.value = ''
    }
  }
  try {
    if (isProject.value) {
      if (project) await readProject(project, current, seed)
    } else {
      await readGlobal(current, seed)
    }
  } catch (err) {
    toast.error(failText('The version label setting did not load', err))
  } finally {
    // a former ask never ends a newer one's skeleton
    if (current()) loading.value = false
  }
}

onMounted(load)
watch(() => props.project, () => load())

// ── writes ────────────────────────────────────────────────────────────────

function write(): void {
  if (keyError.value || loading.value) return
  queue.run(async () => {
    // the gate again, when the write runs: a held write composes from the
    // live state, and the key typed meanwhile may fail the shape law
    if (keyError.value) return
    saveError.value = ''
    try {
      if (isProject.value && props.project) {
        await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`, {
          method: 'PUT',
          body: { values: { [SETTING_KEY]: saveValue() } },
        })
      } else {
        // the global runtime-settings row stores the JSON-encoded value
        // (the Go reader unmarshals it as a JSON string)
        await api('/api/v1/settings', {
          method: 'PUT',
          body: { name: SETTING_KEY, value: JSON.stringify(saveValue()), secret: false },
        })
      }
      // silent on success; the planes are read again behind the scenes
      await load(false)
    } catch (err) {
      saveError.value = failText('The version label was not saved', err)
    }
  })
}

/** a change of the standing setting: written when the key moved and passes the shape law */
function commit(): void {
  if (keyError.value || !dirty.value) return
  write()
}

async function resetToInherit() {
  const project = props.project
  if (!isProject.value || !project) return
  if (!hasStored.value) {
    manualDraft.value = false
    qualified.value = globalRaw.value ?? ''
    return
  }
  queue.run(async () => {
    try {
      await api(`/api/v1/projects/${encodeURIComponent(project)}/settings/${SETTING_KEY}`, { method: 'DELETE' })
      manualDraft.value = false
      toast.success('This project inherits the global version label again')
      await load()
    } catch (err) {
      toast.error(failText('The version label was not reset', err))
    }
  })
}

/** the Manual switch is a change: the key seeds from the global plane and
 *  writes at once (never a draft). With no stored row the switch writes
 *  the seeded value DIRECTLY (the global key, or '' = Off): the value is
 *  the switch's own act, so the row persists on the switch in EVERY case
 *  (the UI review of round 1, item 3: through commit() the seeded ''
 *  equalled the absent stored '', nothing was written, and a reload
 *  flipped the row back to Inherit). With a stored row the switch has
 *  nothing new to send; the editor opens on the stored key. The one
 *  exception is an unread global value (the guard below) */
function onMode(m: InheritMode) {
  if (m !== 'manual') return
  manualDraft.value = true
  if (!hasStored.value) {
    qualified.value = globalRaw.value ?? ''
    // an unread global value seeds nothing: writing '' here would turn the global label off
    if (!globalUnread.value) write()
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="cvl-h"
    data-testid="case-version-label-form"
  >
    <div class="head">
      <TorPaneHeader
        :level="2"
        inset="none"
        title="Case version label"
      />
      <p class="hint">
        Which label kind or run property tags a case's manual revisions. Each
        edit still increments the revision number; the tag rides beside it
        (revision 7 at 2.4.1). Empty leaves revisions untagged. Every change
        saves at once.
      </p>
    </div>

    <p
      v-if="loading"
      class="state"
      aria-busy="true"
    >
      Loading…
    </p>

    <InheritableSetting
      v-else-if="isProject"
      :def="{
        key: SETTING_KEY,
        label: 'Version label key',
        hint: `label:<kind> reads the case's latest result's labels; property:<key> reads that result's run's properties. Project beats global; unset inherits.`,
      }"
      scope="project"
      :mode="mode"
      :layers="layers"
      :can-edit="!loading"
      @update:mode="onMode"
      @reset="resetToInherit"
    >
      <div class="editor">
        <div
          class="qual-row"
          role="radiogroup"
          aria-label="Key qualifier"
        >
          <button
            v-for="q in QUALIFIERS"
            :key="q.value"
            type="button"
            role="radio"
            class="qual tor-hit"
            :class="{ on: qualifier === q.value && (!!qualified || !unknown), off: !qualified }"
            :aria-checked="qualifier === q.value && !!qualified"
            :title="q.hint"
            :data-qual="q.value"
            :data-testid="`cvl-qual-${q.value}`"
            @click="setQualifier(q.value)"
          >
            {{ q.label }}
          </button>
          <button
            type="button"
            role="radio"
            class="qual tor-hit"
            :class="{ on: !qualified && !unknown }"
            :aria-checked="!qualified && !unknown"
            title="No tag: revisions carry only their increment"
            data-qual="off"
            data-testid="cvl-qual-off"
            @click="setOff"
          >
            Off
          </button>
        </div>
        <div class="key-row">
          <code class="q-prefix tor-mono">{{ qualified ? `${qualifier}:` : '' }}</code>
          <input
            class="key-in tor-mono tor-ring-inset"
            type="text"
            maxlength="128"
            placeholder="version key (e.g. version, build.version)"
            :value="keyPart"
            :disabled="!qualified"
            :aria-label="qualified ? `The ${qualifier} key` : 'The key (enable a qualifier first)'"
            :aria-invalid="!!keyError"
            data-testid="cvl-key"
            @input="setKey(($event.target as HTMLInputElement).value)"
            @change="commit"
          >
        </div>
        <p
          v-if="keyError"
          class="key-err"
          role="alert"
        >
          {{ keyError }}
        </p>
        <p
          v-else
          class="key-hint"
        >
          {{ unknown && !qualified ? 'Nothing is saved until you pick a value.' : QUALIFIERS.find((q) => q.value === qualifier)?.hint }}
        </p>
        <p
          v-if="saveError"
          class="key-err"
          role="alert"
          data-testid="cvl-save-error"
        >
          {{ saveError }}
        </p>
      </div>
    </InheritableSetting>

    <!-- global scope: the plain root-plane editor -->
    <div
      v-else
      class="editor"
    >
      <div
        class="qual-row"
        role="radiogroup"
        aria-label="Key qualifier"
      >
        <button
          v-for="q in QUALIFIERS"
          :key="q.value"
          type="button"
          role="radio"
          class="qual tor-hit"
          :class="{ on: qualifier === q.value && (!!qualified || !unknown), off: !qualified }"
          :aria-checked="qualifier === q.value && !!qualified"
          :title="q.hint"
          :data-qual="q.value"
          :data-testid="`cvl-qual-${q.value}`"
          @click="setQualifier(q.value)"
        >
          {{ q.label }}
        </button>
        <button
          type="button"
          role="radio"
          class="qual tor-hit"
          :class="{ on: !qualified && !unknown }"
          :aria-checked="!qualified && !unknown"
          title="No tag: revisions carry only their increment"
          data-qual="off"
          data-testid="cvl-qual-off"
          @click="setOff"
        >
          Off
        </button>
      </div>
      <div class="key-row">
        <code class="q-prefix tor-mono">{{ qualified ? `${qualifier}:` : '' }}</code>
        <input
          class="key-in tor-mono tor-ring-inset"
          type="text"
          maxlength="128"
          placeholder="version key (e.g. version, build.version)"
          :value="keyPart"
          :disabled="!qualified"
          :aria-label="qualified ? `The ${qualifier} key` : 'The key (enable a qualifier first)'"
          :aria-invalid="!!keyError"
          data-testid="cvl-key"
          @input="setKey(($event.target as HTMLInputElement).value)"
          @change="commit"
        >
      </div>
      <p
        v-if="keyError"
        class="key-err"
        role="alert"
      >
        {{ keyError }}
      </p>
      <p
        v-else
        class="key-hint"
      >
        {{ QUALIFIERS.find((q) => q.value === qualifier)?.hint }}
      </p>
      <p
        v-if="saveError"
        class="key-err"
        role="alert"
        data-testid="cvl-save-error"
      >
        {{ saveError }}
      </p>
      <p
        v-if="offRefused && !qualified"
        class="key-err"
        role="alert"
        data-testid="cvl-off-refused"
      >
        Off was not saved: the global value {{ offRefused === 'could not be read' ? offRefused : `is ${offRefused}` }}.
      </p>
      <p class="eff-note">
        Effective in every project without its own key:
        <span class="tor-mono">{{ effectiveNote() }}</span>
      </p>
    </div>
  </section>
</template>

<style scoped>
.card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  box-shadow: var(--tor-shadow-sm);
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 68ch;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}

.editor {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}

/* the qualifier segmented control (one shape with the settings plane) */
.qual-row {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  width: fit-content;
}
.qual {
  padding: 3px 12px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.qual:hover {
  color: var(--color-text-primary);
}
.qual.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
/* off state: the hollow checked grammar (nothing active) */
.qual.off.on {
  background: none;
  color: var(--color-text-secondary);
  box-shadow: inset 0 0 0 1px var(--color-border-default);
}

.key-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  max-width: 420px;
}
.q-prefix {
  flex: none;
  min-width: 9ch;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.key-in {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.key-in:disabled {
  opacity: 0.55;
  cursor: default;
}
/* an invalid key's border is the house rule's (base.css, THE INVALID
   FIELD: aria-invalid paints the danger border); no copy here */
.key-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.key-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 64ch;
}
.eff-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.eff-note .tor-mono {
  color: var(--color-text-secondary);
}
</style>
