<script setup lang="ts">
/**
 * DetectorEditor (openspec add-js-detector-runtime, Zone F): THE AUTHORING
 * DIALOG, the owner's literal ask ("add algorithm just with … js directly
 * in the gui"). A TorDialog (the acting rung: a form) holding the meta
 * form, the code (TorCodeEditor: stored code as UNTRUSTED TEXT, never
 * evaluated here), the code history and the preview panel.
 *
 * THE LOOP (docs/guides/js-detectors.md: create → draft → preview →
 * activate): "Save as draft" stores the editor's bytes (a create mints
 * the row and its first draft in one call; an edit stores a new draft
 * and leaves the active version running). "Preview" saves first when
 * there is something unsaved and SAYS SO in its label ("Save and
 * preview": the save is never a surprise), then runs the stored draft.
 * "Activate" hands the row to the section's confirm dialog.
 *
 * THE GATE ON ACTIVATE (the UX review's fix round): activation acts on a
 * SAVED draft with nothing unsaved, and a draft KNOWN BAD stays gated
 * with its reason in the verb's title: the lint's problems on the saved
 * bytes (the server would refuse the script), a 422, a compile failure,
 * a preview that failed on every result. A draft never previewed is not
 * gated. With no draft at all (the shown code IS the active version)
 * there is nothing to save, preview or activate until the author edits.
 *
 * THE STALE LAW (the CustomPatternEditor's): an edit made after a
 * preview disarms it. The panel says so ("The draft changed since this
 * preview") and Activate waits for a save. THE BASELINE FOLLOWS THE
 * TRAIL: when the trail changes underneath an open editor (an activation
 * landed), the saved baseline reloads with it, and a preview whose
 * version stopped being the draft is laid down (its question was
 * answered and acted on), so nothing false is left on screen.
 *
 * THE CODE HISTORY: every version that is neither the active one nor the
 * waiting draft reads EARLIER (a draft superseded before it went live
 * was never "retired"). A row's View shows that version's code in the
 * same editor, read-only; "Load into editor" copies its bytes into the
 * editing buffer (a new draft on save).
 *
 * THE OFF STATE (`readonly`): the same dialog with nothing writable: the
 * code editor and the meta fields read-only, the code history visible,
 * Preview / Save / Activate / Delete absent.
 *
 * EVERY REFUSAL IN PRODUCT WORDS (errors say what happened + what to do
 * next, errorText): a 403 (authorship) and a 409 (a taken slug) render
 * inline; a 400 whose message carries a compile position, and a
 * preview's compileError, pin a lint mark on that line; the kill
 * switch's 409 js_detectors_off tells the section (it flips to its
 * read-only state) and the toast.
 *
 * LAZY: the section loads this dialog on first open, so CodeMirror is
 * its own chunk (the TorCodeEditor chapter's law).
 */
import { computed, nextTick, onBeforeUnmount, ref, useId, useTemplateRef, watch } from 'vue'
import { javascript } from '@codemirror/lang-javascript'
import type { Diagnostic } from '@codemirror/lint'
import {
  createDetector,
  deleteDetector,
  getDetector,
  isRuntimeOff,
  previewDetector,
  saveDetectorDraft,
  updateDetectorMeta,
} from '@/api/detectors'
import type { Detector, DetectorCapabilities, DetectorCompileError, DetectorGeneration, DetectorMetaInput, DetectorTier } from '@/api/types'
import { errorLine, errorText } from '@/lib/errorText'
import { relTime } from '@/lib/format'
import { NARROW_MAX } from '@/lib/viewport'
import { useToastStore } from '@/stores/toast'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import TorCollapsible from '@/components/ui/TorCollapsible.vue'
import TorCodeEditor from '@/components/ui/TorCodeEditor.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import DetectorPreviewPanel from './DetectorPreviewPanel.vue'
import type { PreviewState } from './detectorPreviewPanel.types'
import {
  PREVIEW_NOTHING_TITLE,
  RUNTIME_OFF_SHORT,
  activateReadyCopy,
  activateWaitCopy,
  authorableTiers,
  codeProblem,
  defaultTier,
  deleteCopy,
  detectorType,
  previewVerbCopy,
  slugFromName,
  slugProblem,
  tierAuthor,
  tierLockedCopy,
  tierReach,
  trailStateLabel,
  TIER_LABEL,
  TIERS,
  viewingVersionCopy,
  type ActivationWait,
} from './detectorCopy'
import { compileDiagnostic, compileErrorDiagnostic, lineColOf, lintDetector, offsetOfLineCol, toLf } from './jsDetectorLint'
import { DETECTOR_CONTRACT, DETECTOR_KEYS_HINT, STARTER_CODE } from './detectorStarter'

const props = withDefaults(
  defineProps<{
    open: boolean
    project: string
    /** the row under edit; null (the default) = create */
    row?: Detector | null
    /** the tiers the caller may author (create's picker) */
    capabilities?: DetectorCapabilities | null
    /** the row's Preview verb: save first if needed, then run on open */
    previewOnOpen?: boolean
    /** bumped by the section when the trail changed underneath (an
     *  activation landed): the detail reloads, unsaved text is kept */
    refreshKey?: number
    /** THE OFF STATE: the same dialog, read-only (Edit becomes View) */
    readonly?: boolean
  }>(),
  { row: null, capabilities: null, previewOnOpen: false, refreshKey: 0, readonly: false },
)

const emit = defineEmits<{
  'update:open': [open: boolean]
  /** the row landed (a create, the meta, or a new draft) */
  saved: [row: Detector]
  deleted: [id: string]
  /** the Activate verb: the section owns the confirm dialog */
  activate: [row: Detector]
  /** a write answered 409 js_detectors_off */
  'runtime-off': []
}>()

const toast = useToastStore()
const uid = useId().replace(/[^a-zA-Z0-9-]/g, '')
const codeLabelId = `det-code-${uid}`
const contractId = `det-contract-${uid}`
const diagListId = `det-diags-${uid}`
const slugHelpId = `det-slug-help-${uid}`
const trailHeadingId = `det-trail-h-${uid}`
const previewHeadingId = `det-preview-h-${uid}`

const js = javascript({ jsx: false, typescript: false })

// ── the row under edit: the editor's OWN truth (a create becomes an edit
//    in place; the host's later row swap to the same id is a no-op) ──
const editing = ref<Detector | null>(null)
const creating = computed(() => editing.value === null)
const detail = ref<Detector | null>(null)
const loading = ref(false)
const loadError = ref('')
let seq = 0

const tier = ref<DetectorTier>('project')
const slug = ref('')
const name = ref('')
const description = ref('')
const configSchema = ref('')
const code = ref('')

/** the code history's read-only view: the version shown in the editor in
 *  place of the editing buffer (null = the buffer) */
const versionView = ref<DetectorGeneration | null>(null)

/** THE SAVED BASELINE: what "dirty" is measured against, and which draft
 *  version the server holds ('' = none). It follows every trail change:
 *  a save, a create, the refresh after an activation. */
const saved = ref({ code: '', name: '', description: '', configSchema: '', generationId: '' })

const previewState = ref<PreviewState>({ kind: 'idle' })
const previewedGenerationId = ref('')
/** THE ONE error line (errorLine's join: the message, then the guidance
 *  as its own sentence). Composed in script: a message and its guidance
 *  placed side by side in a template lose the space between them (Vue
 *  drops whitespace between an interpolation and a <template>). */
const serverError = ref('')
/** a server refusal that named a compile position, pinned to the exact
 *  bytes that were sent (a 400's text) or previewed (the preview's
 *  compileError): the mark leaves with the next save or a clean preview */
const serverDiagnostic = ref<{ code: string; diag: Diagnostic; source: 'save' | 'preview' } | null>(null)
const diagnostics = ref<Diagnostic[]>([])
const saving = ref(false)
const previewing = ref(false)
const deleting = ref(false)
const deleteArmed = ref(false)
const editorEl = ref<InstanceType<typeof TorCodeEditor> | null>(null)
const previewHostEl = ref<HTMLElement | null>(null)
const viewStripEl = ref<HTMLElement | null>(null)
const diagBtnEls = useTemplateRef<HTMLButtonElement[]>('diagBtnEls')
/** how many code versions show before "Show N more" */
const TRAIL_SHOWN = 4
const trailShown = ref(TRAIL_SHOWN)
const visibleTrail = computed(() => trail.value.slice(0, trailShown.value))
const hiddenTrail = computed(() => Math.max(0, trail.value.length - trailShown.value))
/** a preview is in flight: its answer is brought into view on the
 *  one-column tier (the narrow widths), where the panel sits under the code */
let previewInFlight = false
/** the author typed in the slug field (its @input): the name stops
 *  proposing. DECLARED HERE, above the open watcher: reset() runs from an
 *  IMMEDIATE watcher and writes it, so a later `let` would be in its
 *  temporal dead zone on every open. */
let slugTouched = false

// ── derived ─────────────────────────────────────────────────────────

const slugIssue = computed(() => (creating.value ? slugProblem(slug.value) : ''))
const codeIssue = computed(() => codeProblem(code.value))
const typeName = computed(() => detectorType(tier.value, creating.value ? slug.value || 'slug' : (editing.value?.slug ?? '')))
const authorable = computed(() => authorableTiers(props.capabilities))

const dirty = computed(() => {
  if (creating.value) {
    return code.value !== STARTER_CODE || slug.value !== '' || name.value !== '' || description.value !== '' || configSchema.value !== ''
  }
  return code.value !== saved.value.code || name.value !== saved.value.name || description.value !== saved.value.description || configSchema.value !== saved.value.configSchema
})

/** the form is read-only in the off state's View, and while the code
 *  history shows another version */
const formReadonly = computed(() => props.readonly || versionView.value !== null)

/** the line under the editor: the contract always; the keys only while
 *  the code can be edited (a read-only view has no keys to name). Composed
 *  in script: template whitespace between two interpolations is dropped. */
const underCodeCopy = computed(() => (formReadonly.value ? DETECTOR_CONTRACT : `${DETECTOR_CONTRACT} ${DETECTOR_KEYS_HINT}`))

/** what the code editor shows: the viewed version, or the editing buffer */
const shownCode = computed(() => versionView.value?.code ?? code.value)

/** THE LINT ON THE SAVED BYTES (the baseline's own verdict, independent of
 *  what the author typed since): the draft is known bad while its saved
 *  bytes carry a problem the server would refuse. Recomputed only when
 *  the baseline moves. */
const savedDiagnostics = computed<Diagnostic[]>(() => lintDetector(toLf(saved.value.code)))
const savedErrorCount = computed(() => savedDiagnostics.value.filter((d) => d.severity === 'error').length)

/** a preview's answer speaks for the draft it ran on: the saved one, with
 *  nothing typed since */
const verdictCurrent = computed(() => previewedGenerationId.value !== '' && previewedGenerationId.value === saved.value.generationId)

/** the preview's own verdict against activation (the 422, a compile
 *  failure, a run that failed on every result); '' when the answer
 *  describes another version or was not a refusal */
const previewWait = computed<Exclude<ActivationWait, 'saving' | 'unsaved' | 'no-draft' | 'problems'> | ''>(() => {
  if (!verdictCurrent.value) return ''
  const s = previewState.value
  if (s.kind === 'nondeterministic') return 'mismatch'
  if (s.kind !== 'ok') return ''
  const p = s.preview
  if (p.compileError) return 'compile'
  // ran, and nothing got a key because every result errored
  if (p.n > 0 && p.errorCount >= p.n) return 'failed-all'
  return ''
})

/** what holds Activate back, in order (null = ready). THE SERVER'S OWN
 *  VERDICT on the saved bytes leads (the 422, the compile refusal, a run
 *  that failed on every result: confirmed facts); the lint's prediction
 *  comes next; both say what happened and what to do next. */
const activationWait = computed<ActivationWait | null>(() => {
  if (!editing.value || dirty.value) return 'unsaved'
  if (saving.value) return 'saving'
  if (saved.value.generationId === '') return 'no-draft'
  if (previewWait.value) return previewWait.value
  if (savedErrorCount.value > 0) return 'problems'
  return null
})
const canActivate = computed(() => activationWait.value === null)

const stalePreview = computed(() => dirty.value || (previewedGenerationId.value !== '' && previewedGenerationId.value !== saved.value.generationId))

/** the panel's count of the saved draft's lint problems (the note hides
 *  while the answer is stale: it describes bytes the author moved on from) */
const panelProblems = computed(() => (verdictCurrent.value || previewState.value.kind === 'idle' ? savedDiagnostics.value.length : 0))

const canSave = computed(() => !saving.value && !loading.value && !deleting.value && codeIssue.value === '' && slugIssue.value === '' && (creating.value || dirty.value))

/** there is something to run: a create (saved first), unsaved text, or a
 *  waiting draft. The active version alone has nothing to preview. */
const canPreview = computed(
  () => !previewing.value && !saving.value && !loading.value && codeIssue.value === '' && slugIssue.value === '' && (creating.value || dirty.value || saved.value.generationId !== ''),
)

/** the code history, newest first */
const trail = computed<DetectorGeneration[]>(() => [...(detail.value?.generations ?? [])].reverse())

const dialogTitle = computed(() => (creating.value ? 'New detector' : `${props.readonly ? 'View' : 'Edit'} ${editing.value?.name ?? 'detector'}`))

const viewStripCopy = computed(() => {
  const g = versionView.value
  return g ? viewingVersionCopy({ state: g.state, codeHashPrefix: g.codeHashPrefix, fact: trailFact(g) }) : ''
})

const deleteConsequence = computed(() => (editing.value ? deleteCopy(editing.value) : ''))

// ── the code history ────────────────────────────────────────────────

function trailFact(g: DetectorGeneration): string {
  if (g.state === 'active') return g.activatedAt ? `activated ${relTime(g.activatedAt)}` : 'activated'
  if (g.state === 'draft') return g.createdAt ? `saved ${relTime(g.createdAt)}` : 'saved'
  return g.retiredAt ? `replaced ${relTime(g.retiredAt)}` : 'replaced'
}

function trailFacts(g: DetectorGeneration): Array<string | number | false | null | undefined> {
  return [trailFact(g)]
}

/** the stored bytes a history row shows: the saved draft's own (the
 *  baseline knows them exactly), else the trail row's */
function viewCodeOf(g: DetectorGeneration): string {
  return g.id === saved.value.generationId ? saved.value.code : (g.code ?? '')
}

/** a history row's View: its code in the same editor, read-only. On the
 *  one-column tier the editor sits a screen above the history, so the
 *  strip over it is brought into view. */
function viewVersion(g: DetectorGeneration): void {
  if (versionView.value?.id === g.id) {
    backToBuffer()
    return
  }
  versionView.value = { ...g, code: viewCodeOf(g) }
  void nextTick(() => {
    if (typeof window === 'undefined' || !window.matchMedia(`(max-width: ${NARROW_MAX}px)`).matches) return
    scrollIntoView(viewStripEl.value)
  })
}

/** leave the read-only view: the editing buffer returns untouched */
function backToBuffer(): void {
  versionView.value = null
}

/** a history row's bytes become the editing buffer (unsaved until the
 *  next save; unsaved edits of the author's own would be lost, so the
 *  verb waits for them) */
function loadVersion(g: DetectorGeneration): void {
  if (dirty.value) return
  versionView.value = null
  code.value = viewCodeOf(g)
}

function loadTitle(): string {
  if (creating.value) return 'Save the detector first.'
  return dirty.value ? 'You have unsaved edits. Save them first.' : 'Copy this version into the editor. Save it as a new draft to activate it.'
}

// ── load / reset ────────────────────────────────────────────────────

/** the detail: the trail and the stored code (the draft's, or the active
 *  version's as the base of a new draft). keepText: the author's unsaved
 *  fields stay; only the trail and the baseline reload. */
async function load(keepText: boolean): Promise<void> {
  const row = editing.value
  if (!row) return
  const mySeq = ++seq
  loading.value = true
  loadError.value = ''
  try {
    const d = await getDetector(props.project, row.id)
    if (mySeq !== seq) return
    detail.value = d
    editing.value = d
    const draft = d.generations?.find((g) => g.id === d.draftGenerationId)
    const active = d.generations?.find((g) => g.id === d.activeGenerationId)
    const base = draft ?? active
    // THE BASELINE FOLLOWS THE TRAIL: a version the author previewed that
    // stopped being the draft (it was activated, or superseded elsewhere)
    // takes its preview down. The question was answered and acted on; the
    // next one belongs to the next draft.
    if (previewedGenerationId.value !== '' && previewedGenerationId.value !== (draft?.id ?? '')) {
      previewState.value = { kind: 'idle' }
      previewedGenerationId.value = ''
      serverDiagnostic.value = null
      serverError.value = ''
    }
    if (!keepText) {
      code.value = base?.code ?? ''
      name.value = d.name
      description.value = d.description
      configSchema.value = d.configSchema
    }
    saved.value = { code: base?.code ?? '', name: d.name, description: d.description, configSchema: d.configSchema, generationId: draft?.id ?? '' }
    // a viewed version that left the trail (or changed state) is re-read
    if (versionView.value) versionView.value = d.generations?.find((g) => g.id === versionView.value?.id) ?? null
  } catch (err) {
    if (mySeq !== seq) return
    loadError.value = errorText(err).message
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

/** every open starts clean (the row's stored truth); a dialog that
 *  closed with unsaved text never resurrects it */
function reset(): void {
  seq++
  serverError.value = ''
  serverDiagnostic.value = null
  previewState.value = { kind: 'idle' }
  previewedGenerationId.value = ''
  deleteArmed.value = false
  deleting.value = false
  loadError.value = ''
  detail.value = null
  slugTouched = false
  trailShown.value = TRAIL_SHOWN
  previewInFlight = false
  versionView.value = null
  const row = props.row ?? null
  editing.value = row
  if (!row) {
    loading.value = false
    // THE NARROWEST TIER the caller may author: the widest reach is never
    // the default, above all from a project's settings page
    tier.value = defaultTier(props.capabilities)
    slug.value = ''
    name.value = ''
    description.value = ''
    configSchema.value = ''
    code.value = STARTER_CODE
    saved.value = { code: '', name: '', description: '', configSchema: '', generationId: '' }
    return
  }
  tier.value = row.tier
  slug.value = row.slug
  name.value = row.name
  description.value = row.description
  configSchema.value = row.configSchema
  code.value = ''
  saved.value = { code: '', name: row.name, description: row.description, configSchema: row.configSchema, generationId: row.draftGenerationId ?? '' }
  const wantPreview = props.previewOnOpen && !props.readonly
  void load(false).then(() => {
    if (wantPreview && props.open) void runPreview()
  })
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) reset()
    else seq++
  },
  { immediate: true },
)

// the host swaps to ANOTHER row while open (a different detector)
watch(
  () => props.row?.id,
  (id) => {
    if (props.open && id && id !== editing.value?.id) reset()
  },
)

watch(
  () => props.refreshKey,
  () => {
    if (props.open && editing.value) void load(dirty.value)
  },
)

// ── the meta form ───────────────────────────────────────────────────

/** the WAI-ARIA radio keyboard: arrows move among the AUTHORABLE tiers
 *  and selection follows focus (the roving tabindex lives in the template) */
function onTierKey(ev: KeyboardEvent, at: DetectorTier): void {
  const options = TIERS.filter((t) => authorable.value.includes(t))
  const i = options.indexOf(at)
  let next: DetectorTier | undefined
  if (ev.key === 'ArrowRight' || ev.key === 'ArrowDown') next = options[(i + 1) % options.length]
  else if (ev.key === 'ArrowLeft' || ev.key === 'ArrowUp') next = options[(i - 1 + options.length) % options.length]
  else if (ev.key === 'Home') next = options[0]
  else if (ev.key === 'End') next = options[options.length - 1]
  if (!next) return
  ev.preventDefault()
  tier.value = next
}

/** the tiers the caller may not author, said beside the picker */
const lockedTiers = computed(() => TIERS.filter((t) => !authorable.value.includes(t)))

/** the name proposes a slug until the author types in the slug field */
watch(name, (v) => {
  if (creating.value && !slugTouched) slug.value = slugFromName(v)
})

function metaPatch(): DetectorMetaInput {
  const row = editing.value
  const patch: DetectorMetaInput = {}
  if (!row) return patch
  if (name.value.trim() !== row.name) patch.name = name.value.trim() || row.name
  if (description.value !== row.description) patch.description = description.value
  if (configSchema.value !== row.configSchema) patch.configSchema = configSchema.value
  return patch
}

// ── refusals ────────────────────────────────────────────────────────

function fail(err: unknown, what: string): void {
  serverError.value = errorLine(err)
  toast.error(`${what}: ${errorText(err).message}`)
}

/** a 400 whose message carries a compile position pins a lint mark on
 *  the exact bytes that were sent */
function pinCompile(err: unknown): void {
  const diag = compileDiagnostic(errorText(err).message, code.value)
  if (diag) serverDiagnostic.value = { code: code.value, diag, source: 'save' }
}

/** the preview's structured compile verdict, pinned to the saved bytes */
function pinCompileError(compileError: DetectorCompileError): void {
  const diag = compileErrorDiagnostic(compileError, saved.value.code)
  if (diag) serverDiagnostic.value = { code: saved.value.code, diag, source: 'preview' }
}

function refuse(err: unknown, what: string): void {
  if (isRuntimeOff(err)) {
    toast.error(`${what}: ${RUNTIME_OFF_SHORT}`)
    emit('runtime-off')
    emit('update:open', false)
    return
  }
  pinCompile(err)
  fail(err, what)
}

// ── save ────────────────────────────────────────────────────────────

async function save(): Promise<boolean> {
  if (!canSave.value) return false
  const sent = code.value
  const wasCreating = creating.value
  const patch = metaPatch()
  saving.value = true
  serverError.value = ''
  serverDiagnostic.value = null
  try {
    if (wasCreating) {
      const row = await createDetector(props.project, {
        tier: tier.value,
        slug: slug.value,
        name: name.value.trim() || slug.value,
        description: description.value,
        configSchema: configSchema.value,
        code: sent,
      })
      editing.value = row
      slug.value = row.slug
      name.value = row.name
      saved.value = { code: sent, name: row.name, description: row.description, configSchema: row.configSchema, generationId: row.draftGenerationId ?? '' }
      toast.success('Detector created as a draft. Preview it to see how it groups recent failures.')
      emit('saved', row)
      void load(true)
      return true
    }
    const row = editing.value
    if (!row) return false
    let current = row
    if (Object.keys(patch).length > 0) {
      current = await updateDetectorMeta(props.project, row.id, patch)
      editing.value = current
      // the PATCH answers the detail: the trail rides along
      if (current.generations) detail.value = current
    }
    let generationId = saved.value.generationId
    let landedAt = Date.now()
    // A NEW DRAFT only when the CODE changed: a meta edit on a row with
    // no draft waits without minting a copy of the active version
    if (sent !== saved.value.code) {
      const gen = await saveDetectorDraft(props.project, row.id, sent)
      generationId = gen.id
      landedAt = Date.now()
      // THE TRAIL IN PLACE: the draft's answer IS the new row (hash,
      // state, time); the draft it replaces retired in the same
      // transaction on the server, so it reads retired here. No re-fetch:
      // a re-read would reset the saved baseline for a moment and hold
      // Activate back after every save.
      if (detail.value) {
        detail.value = {
          ...detail.value,
          draftGenerationId: gen.id,
          updatedAt: landedAt,
          generations: [
            ...(detail.value.generations ?? []).map(
              (g): DetectorGeneration => (g.id === saved.value.generationId ? { ...g, state: 'retired', retiredAt: landedAt, retiredBy: row.updatedBy ?? g.createdBy } : g),
            ),
            gen,
          ],
        }
      }
    }
    saved.value = { code: sent, name: current.name, description: current.description, configSchema: current.configSchema, generationId }
    emit('saved', { ...current, draftGenerationId: generationId, updatedAt: landedAt })
    toast.success('Draft saved. Preview it to see how it groups recent failures.')
    return true
  } catch (err) {
    refuse(err, wasCreating ? 'Detector not created' : 'Draft not saved')
    return false
  } finally {
    saving.value = false
  }
}

/** the server previews a STORED draft: save first when there is something
 *  unsaved */
async function ensureSaved(): Promise<boolean> {
  if (creating.value || dirty.value || loading.value) return save()
  serverError.value = ''
  return true
}

// ── preview ─────────────────────────────────────────────────────────

async function runPreview(): Promise<void> {
  if (!canPreview.value) return
  const ready = await ensureSaved()
  const row = editing.value
  if (!ready || !row) return
  previewing.value = true
  previewInFlight = true
  previewState.value = { kind: 'running' }
  try {
    const answer = await previewDetector(props.project, row.id)
    const generationId = answer.kind === 'ok' || answer.kind === 'nondeterministic' ? (answer.preview?.generationId ?? saved.value.generationId) : saved.value.generationId
    // THE TRAIL MOVED ON under the request (the draft was activated or
    // superseded meanwhile): the answer describes a version that is not
    // the draft anymore, and the reloaded trail already laid its preview
    // down. Nothing lands, and the run is over.
    if (generationId !== saved.value.generationId) {
      previewState.value = { kind: 'idle' }
      return
    }
    if (answer.kind === 'ok') {
      previewState.value = { kind: 'ok', preview: answer.preview }
      if (answer.preview.compileError) pinCompileError(answer.preview.compileError)
      else if (serverDiagnostic.value?.source === 'preview') serverDiagnostic.value = null
    } else if (answer.kind === 'nondeterministic') {
      previewState.value = { kind: 'nondeterministic', preview: answer.preview }
    } else {
      previewState.value = { kind: 'rate-limited', retryAfter: answer.retryAfter }
    }
    previewedGenerationId.value = generationId
  } catch (err) {
    if (isRuntimeOff(err)) {
      toast.error(`Preview not run: ${RUNTIME_OFF_SHORT}`)
      emit('runtime-off')
      emit('update:open', false)
      return
    }
    previewState.value = { kind: 'failed', message: errorLine(err, 'The preview did not run.') }
  } finally {
    previewing.value = false
  }
}

/** the buffer takes the author's edits. While another version is shown
 *  the editor is read-only, and nothing it reports changes the buffer (the
 *  primitive never echoes a host write; this is the second lock). */
function onCodeInput(value: string): void {
  if (versionView.value) return
  code.value = value
}

/** a position the server named: the cursor goes there (the preview ran
 *  on the saved bytes, which are the document while nothing is typed) */
function onLocate(at: Pick<DetectorCompileError, 'line' | 'column'>): void {
  const pos = offsetOfLineCol(toLf(shownCode.value), at.line, at.column)
  editorEl.value?.focusPos(pos)
}

/** the panel's "Go to the problems": the first mark's row under the editor
 *  takes focus (and scrolls into view: the list sits under the editor) */
function jumpToProblems(): void {
  const first = diagBtnEls.value?.[0]
  if (!first) return
  first.focus({ preventScroll: true })
  scrollIntoView(first)
}

function scrollIntoView(el: HTMLElement | null | undefined): void {
  if (typeof window === 'undefined' || !el) return
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  el.scrollIntoView?.({ block: 'start', behavior: reduced ? 'auto' : 'smooth' })
}

// THE ANSWER COMES INTO VIEW on the one-column tier (≤ NARROW_MAX: the
// panel sits under the code, a screen below the verb that asked for it).
// Motion follows the reduced-motion preference: instant when reduced.
watch(previewState, (state) => {
  if (!previewInFlight || state.kind === 'running') return
  previewInFlight = false
  if (typeof window === 'undefined' || !window.matchMedia(`(max-width: ${NARROW_MAX}px)`).matches) return
  void nextTick(() => scrollIntoView(previewHostEl.value))
})

// ── delete (the inline two-step) ────────────────────────────────────

async function remove(): Promise<void> {
  const row = editing.value
  if (!row || deleting.value) return
  deleting.value = true
  try {
    await deleteDetector(props.project, row.id)
    toast.success('Detector deleted: new failures stop matching it.')
    deleteArmed.value = false
    emit('deleted', row.id)
    emit('update:open', false)
  } catch (err) {
    deleteArmed.value = false
    refuse(err, 'Detector not deleted')
  } finally {
    deleting.value = false
  }
}

// ── the lint source and its list ────────────────────────────────────

/** THE LINT SOURCE, a computed: a new function whenever a server mark is
 *  pinned, so the editor re-lints on the spot (it re-lints on a document
 *  change or when this prop's identity changes). A pinned SERVER mark is
 *  the authority on its line: the client's own syntax mark there would
 *  say the same thing twice. */
const lint = computed(() => {
  const pinned = serverDiagnostic.value
  return (doc: string): Diagnostic[] => {
    const own = lintDetector(doc)
    if (!pinned || pinned.code !== doc) return own
    const line = lineColOf(doc, pinned.diag.from).line
    const said = (d: Diagnostic): boolean => d.severity === 'error' && d.message.startsWith('Syntax error') && lineColOf(doc, d.from).line === line
    return [...own.filter((d) => !said(d)), pinned.diag]
  }
})

function lineOf(offset: number): number {
  return lineColOf(toLf(shownCode.value), offset).line
}

/** the problems count beside the label: errors and warnings alike (a
 *  warning is a refusal at run time) */
const problemCount = computed(() => diagnostics.value.length)
const problemErrors = computed(() => diagnostics.value.some((d) => d.severity === 'error'))

function activateTitle(): string {
  const wait = activationWait.value
  if (wait === null) return activateReadyCopy(editing.value?.name ?? 'the detector', previewState.value.kind !== 'idle')
  if (wait === 'problems') return activateWaitCopy(wait, savedErrorCount.value)
  return activateWaitCopy(wait)
}

function previewTitle(): string {
  return canPreview.value ? '' : PREVIEW_NOTHING_TITLE
}

onBeforeUnmount(() => seq++)
</script>

<template>
  <TorDialog
    transient
    :open="open"
    :title="dialogTitle"
    :width="980"
    :dirty="readonly ? undefined : () => dirty"
    :reading="readonly"
    data-testid="detector-editor"
    @update:open="emit('update:open', $event)"
  >
    <form
      class="det-form"
      data-testid="detector-editor-form"
      @submit.prevent="save()"
    >
      <div class="det-grid">
        <div class="det-main">
          <p
            v-if="creating"
            class="det-hint"
            data-testid="detector-editor-intro"
          >
            A detector is a small JavaScript function the server runs on each failing result. Results that get the same key form one group.
          </p>

          <p
            v-if="loading"
            class="det-hint"
            aria-busy="true"
          >
            Loading the detector…
          </p>
          <p
            v-else-if="loadError && !detail"
            class="det-error"
            role="alert"
          >
            {{ loadError }}
          </p>

          <div
            v-if="creating"
            class="det-row"
          >
            <div
              class="det-field"
              role="radiogroup"
              aria-label="Where it applies"
            >
              <span class="det-label">Where it applies</span>
              <span class="det-tiers">
                <button
                  v-for="t in TIERS"
                  :key="t"
                  type="button"
                  role="radio"
                  class="det-tier tor-ring-inset tor-hit"
                  :class="{ on: tier === t }"
                  :aria-checked="tier === t"
                  :tabindex="tier === t ? 0 : -1"
                  :disabled="!authorable.includes(t)"
                  :title="authorable.includes(t) ? tierReach(t) : tierAuthor(t)"
                  :aria-describedby="authorable.includes(t) ? undefined : `${uid}-locked-${t}`"
                  :data-testid="`detector-editor-tier-${t}`"
                  @click="tier = t"
                  @keydown="onTierKey($event, t)"
                >
                  {{ TIER_LABEL[t] }}
                </button>
              </span>
              <span
                class="det-help"
                data-testid="detector-editor-tier-reach"
              >{{ tierReach(tier) }}</span>
              <!-- a tier the caller may not author says who does, where the
                   eye already is (a disabled option's reason is never a
                   tooltip alone) -->
              <span
                v-for="t in lockedTiers"
                :id="`${uid}-locked-${t}`"
                :key="t"
                class="det-help det-locked"
                :data-testid="`detector-editor-tier-locked-${t}`"
              >{{ tierLockedCopy(t) }}</span>
            </div>
            <label class="det-field">
              <span class="det-label">Slug</span>
              <input
                v-model="slug"
                class="det-input tor-mono"
                type="text"
                maxlength="64"
                autocomplete="off"
                spellcheck="false"
                placeholder="checkout-shapes"
                :aria-describedby="slugHelpId"
                data-testid="detector-editor-slug"
                @input="slugTouched = true"
              >
              <span
                :id="slugHelpId"
                class="det-help"
                data-testid="detector-editor-slug-help"
              >{{ slugIssue || `The type name is ${typeName}. A policy refers to the detector by it.` }}</span>
            </label>
          </div>

          <div
            v-else-if="editing"
            class="det-row"
          >
            <div class="det-field">
              <span class="det-label">Type name</span>
              <span class="det-type tor-mono">{{ editing.type }}</span>
            </div>
            <div class="det-field">
              <span class="det-label">Detector</span>
              <TorEntityId
                :id="editing.id"
                kind="detector"
                action="copy"
              />
            </div>
          </div>

          <label class="det-field">
            <span class="det-label">Name</span>
            <input
              v-model="name"
              class="det-input"
              type="text"
              maxlength="200"
              autocomplete="off"
              :placeholder="creating ? 'Same as the slug when empty' : ''"
              :disabled="formReadonly"
              data-testid="detector-editor-name"
            >
          </label>

          <TorCollapsible
            class="det-more"
            title="Description and config schema"
          >
            <label class="det-field">
              <span class="det-label">Description</span>
              <textarea
                v-model="description"
                class="det-input det-textarea"
                rows="2"
                :disabled="formReadonly"
                data-testid="detector-editor-description"
              />
            </label>
            <label class="det-field">
              <span class="det-label">Config schema (JSON, stored as text)</span>
              <textarea
                v-model="configSchema"
                class="det-input det-textarea tor-mono"
                rows="3"
                spellcheck="false"
                :disabled="formReadonly"
                data-testid="detector-editor-config-schema"
              />
            </label>
          </TorCollapsible>

          <!-- THE VIEWED VERSION: the strip over the editor names it and
               holds the way back (the form is read-only meanwhile) -->
          <div
            v-if="versionView"
            ref="viewStripEl"
            class="det-view"
            role="status"
            data-testid="detector-editor-version-view"
          >
            <p class="det-view-text">
              {{ viewStripCopy }}
            </p>
            <span class="det-view-verbs">
              <button
                type="button"
                class="tor-btn ghost small tor-ring-inset"
                data-testid="detector-editor-version-back"
                @click="backToBuffer()"
              >
                Back to the draft
              </button>
              <button
                v-if="versionView.id !== saved.generationId"
                type="button"
                class="tor-btn ghost small tor-ring-inset"
                :disabled="dirty || creating"
                :title="loadTitle()"
                data-testid="detector-editor-version-load"
                @click="loadVersion(versionView)"
              >
                Load into editor
              </button>
            </span>
          </div>

          <div class="det-field">
            <div class="det-label-row">
              <span
                :id="codeLabelId"
                class="det-label"
              >Detector code</span>
              <!-- the lint's count beside the label: a click leads to the
                   marks under the editor -->
              <button
                v-if="problemCount > 0"
                type="button"
                class="tor-btn ghost small tor-ring-inset det-count tor-nums"
                :class="{ bad: problemErrors }"
                data-testid="detector-editor-problem-count"
                @click="jumpToProblems()"
              >
                <TorIcon
                  name="alert"
                  :size="12"
                />
                {{ problemCount.toLocaleString() }} problem{{ problemCount === 1 ? '' : 's' }}
              </button>
            </div>
            <TorCodeEditor
              ref="editorEl"
              :model-value="shownCode"
              :language="js"
              :lint="lint"
              :readonly="formReadonly"
              :aria-labelledby="codeLabelId"
              :aria-describedby="`${contractId} ${diagListId}`"
              min-height="220px"
              max-height="520px"
              data-testid="detector-editor-code"
              @update:model-value="onCodeInput"
              @diagnostics="diagnostics = $event"
            />
            <span
              v-if="codeIssue && !versionView"
              class="det-error"
              data-testid="detector-editor-code-issue"
            >{{ codeIssue }}</span>
            <ul
              v-if="diagnostics.length"
              :id="diagListId"
              class="det-diags"
              data-testid="detector-editor-diagnostics"
            >
              <li
                v-for="(d, i) in diagnostics"
                :key="i"
              >
                <button
                  ref="diagBtnEls"
                  type="button"
                  class="det-diag tor-ring-inset tor-hit"
                  :class="d.severity"
                  :data-testid="`detector-editor-diagnostic-${i}`"
                  @click="editorEl?.focusPos(d.from)"
                >
                  <TorIcon
                    name="alert"
                    :size="12"
                  />
                  <span>{{ d.message }}</span>
                  <span
                    v-if="d.from > 0 || d.to > 0"
                    class="det-diag-line tor-nums"
                  >line {{ lineOf(d.from) }}</span>
                </button>
              </li>
            </ul>
          </div>

          <!-- the contract under the editor; the editor's keys ride it only
               while the code can be edited -->
          <p
            :id="contractId"
            class="det-hint"
            data-testid="detector-editor-contract"
          >
            {{ underCodeCopy }}
          </p>

          <p
            v-if="serverError"
            class="det-error"
            role="alert"
            data-testid="detector-editor-error"
          >
            {{ serverError }}
          </p>

          <ConsequenceStrip
            v-if="deleteArmed && editing"
            class="det-delete"
            label="Confirm deleting the detector"
            testid="detector-editor-delete-confirm"
            :copy="deleteConsequence"
            verb="Delete detector"
            verb-testid="detector-editor-delete-confirm-ok"
            :busy="deleting"
            @confirm="remove()"
            @cancel="deleteArmed = false"
          />
        </div>

        <aside class="det-side">
          <!-- THE PREVIEW LEADS: the answer to the author's question is the
               first thing in the column, never the last. Absent in the off
               state's View (nothing can run) and while another version is
               viewed (the answer would read as that version's) -->
          <section
            v-if="!readonly && !versionView"
            ref="previewHostEl"
            class="det-preview"
            :aria-labelledby="previewHeadingId"
          >
            <h3
              :id="previewHeadingId"
              class="det-sub"
            >
              Preview
            </h3>
            <DetectorPreviewPanel
              :state="previewState"
              :stale="stalePreview"
              :project="project"
              :client-problems="panelProblems"
              :nothing-to-preview="!creating && !dirty && saved.generationId === ''"
              @retry="runPreview()"
              @locate="onLocate"
              @problems="jumpToProblems()"
            />
          </section>

          <section
            v-if="trail.length"
            class="det-trail"
            :aria-labelledby="trailHeadingId"
          >
            <h3
              :id="trailHeadingId"
              class="det-sub"
            >
              Code history
            </h3>
            <ol class="det-trail-list">
              <li
                v-for="g in visibleTrail"
                :key="g.id"
                class="det-trail-row"
                :class="{ viewed: versionView?.id === g.id }"
                :data-state="g.state"
                data-testid="detector-editor-trail-row"
              >
                <span class="det-trail-state">{{ trailStateLabel(g.state) }}</span>
                <code
                  class="tor-mono det-trail-code"
                  :title="`Code hash ${g.codeHash}`"
                >{{ g.codeHashPrefix }}</code>
                <TorMetaLine
                  class="det-trail-facts"
                  :items="trailFacts(g)"
                />
                <!-- every row's code is readable; another version's bytes
                     can become the next draft (never in the off state's
                     View: nothing can be edited there) -->
                <span class="det-trail-verbs">
                  <button
                    type="button"
                    class="tor-btn ghost small tor-ring-inset"
                    :aria-pressed="versionView?.id === g.id"
                    :title="versionView?.id === g.id ? 'Back to the draft' : `Show this version's code, read-only`"
                    :data-testid="`detector-editor-trail-view-${g.id}`"
                    @click="viewVersion(g)"
                  >
                    {{ versionView?.id === g.id ? 'Back to the draft' : 'View' }}
                  </button>
                  <button
                    v-if="g.id !== saved.generationId && !readonly"
                    type="button"
                    class="tor-btn ghost small tor-ring-inset"
                    :disabled="dirty || creating"
                    :title="loadTitle()"
                    :data-testid="`detector-editor-trail-load-${g.id}`"
                    @click="loadVersion(g)"
                  >
                    Load into editor
                  </button>
                </span>
              </li>
            </ol>
            <button
              v-if="hiddenTrail > 0"
              type="button"
              class="tor-btn ghost small tor-ring-inset det-trail-more"
              data-testid="detector-editor-trail-more"
              @click="trailShown += TRAIL_SHOWN"
            >
              Show {{ hiddenTrail.toLocaleString() }} more version{{ hiddenTrail === 1 ? '' : 's' }}
            </button>
          </section>
        </aside>
      </div>
    </form>

    <template
      v-if="!readonly && !versionView"
      #footer
    >
      <button
        v-if="editing && !deleteArmed"
        type="button"
        class="tor-btn ghost small tor-ring-inset det-delete-verb"
        :disabled="saving || deleting"
        data-testid="detector-editor-delete"
        @click="deleteArmed = true"
      >
        Delete
      </button>
      <span
        v-else
        class="det-spacer"
      />
      <button
        type="button"
        class="tor-btn ghost tor-ring-inset"
        :disabled="!canPreview"
        :title="previewTitle()"
        data-testid="detector-editor-preview"
        @click="runPreview()"
      >
        {{ previewing ? 'Running…' : previewVerbCopy(creating || dirty) }}
      </button>
      <button
        type="button"
        class="tor-btn primary"
        :disabled="!canSave"
        data-testid="detector-editor-save"
        @click="save()"
      >
        {{ saving ? 'Saving…' : 'Save as draft' }}
      </button>
      <button
        type="button"
        class="tor-btn ghost tor-ring-inset"
        :disabled="!canActivate"
        :title="activateTitle()"
        data-testid="detector-editor-activate"
        @click="editing && emit('activate', editing)"
      >
        Activate
      </button>
    </template>
  </TorDialog>
</template>

<style scoped>
.det-form {
  min-width: 0;
}
.det-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(280px, 340px);
  gap: var(--tor-space-4);
  align-items: start;
}
.det-main {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.det-side {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
  /* beside the code while the form scrolls: the figures and the verdict
     stay in view with the editor */
  position: sticky;
  top: 0;
}
.det-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--tor-space-3);
}
.det-field {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1-5);
  min-width: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.det-label {
  font-size: var(--tor-text-xs);
  font-weight: 500;
  color: var(--color-text-secondary);
}
/* the label's row: the field's name on the left, the lint's count on the
   right (a small ghost verb that leads to the marks) */
.det-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  min-height: 24px;
}
.det-count {
  font-size: var(--tor-text-xs);
  color: var(--color-intent-warning-text);
}
.det-count.bad {
  color: var(--color-intent-danger-text);
}
/* the field: the settings family's control fill (the border marks text
   entry; the global :focus-visible ring paints focus) */
.det-input {
  width: 100%;
  min-width: 0;
  height: 28px;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
/* read-only text (the off state's View, a viewed version): the pane's
   own surface, no entry border */
.det-input:disabled {
  border-color: transparent;
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
  opacity: 1;
}
/* on the control fill, quiet text is SECONDARY (L21, the muted-on-fill law) */
.det-input::placeholder {
  color: var(--color-text-secondary);
}
.det-textarea {
  height: auto;
  min-height: 56px;
  padding: var(--tor-space-1-5) var(--tor-space-2);
  line-height: var(--tor-lh-body);
  resize: vertical;
}
.det-textarea:disabled {
  resize: none;
}
.det-help,
.det-hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
}
.det-hint {
  max-width: 75ch;
}
/* a tier the caller may not author: who writes it, said once */
.det-locked {
  color: var(--color-text-muted);
}
.det-error {
  margin: 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-intent-danger-text);
}
/* the tier picker: the settings scope switcher's segmented grammar */
.det-tiers {
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
}
.det-tier {
  padding: 5px 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.det-tier + .det-tier {
  margin-left: -1px;
}
.det-tier:hover:not(.on, :disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.det-tier.on {
  background: var(--color-nav-item-bg-active);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.det-tier:disabled {
  opacity: 0.45;
  cursor: default;
}
.det-type {
  overflow-wrap: anywhere;
}
.det-more {
  width: 100%;
}
/* THE VIEWED VERSION: a note on the canvas step (what is shown, the way
   back), the off note's own grammar */
.det-view {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.det-view-text {
  flex: 1 1 16rem;
  margin: 0;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-primary);
}
.det-view-verbs {
  display: inline-flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
/* the lint list: one row per mark; a click moves the cursor there */
.det-diags {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.det-diag {
  display: inline-flex;
  align-items: baseline;
  gap: var(--tor-space-1-5);
  max-width: 100%;
  padding: 2px var(--tor-space-1-5);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-intent-danger-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  text-align: left;
  cursor: pointer;
}
.det-diag:hover {
  background: var(--color-control-bg-hover);
}
.det-diag.warning {
  color: var(--color-intent-warning-text);
}
.det-diag :deep(svg) {
  flex: none;
  align-self: center;
}
.det-diag-line {
  flex: none;
  color: var(--color-text-secondary);
}
.det-sub {
  margin: 0 0 var(--tor-space-1-5);
  font-size: var(--tor-text-xs);
  font-weight: 500;
  color: var(--color-text-secondary);
}
/* THE CODE HISTORY: newest first, TWO lines per version on purpose (the
   verbs only sometimes shared a line with the facts, and the rows read
   ragged): the state, the id and the fact above; the verbs hung under
   the id, where they belong */
.det-trail-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.det-trail-row {
  display: grid;
  grid-template-columns: max-content max-content minmax(0, 1fr);
  grid-template-areas:
    'state hash facts'
    '. verbs verbs';
  column-gap: var(--tor-space-2);
  row-gap: var(--tor-space-1);
  align-items: baseline;
  padding: var(--tor-space-1-5) 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.det-trail-row.viewed {
  background: var(--color-bg-canvas);
}
.det-trail-state {
  grid-area: state;
  font-weight: 500;
}
.det-trail-row[data-state='active'] .det-trail-state {
  color: var(--color-nav-item-text-active);
}
.det-trail-row[data-state='retired'] .det-trail-state,
.det-trail-row[data-state='retired'] .det-trail-code {
  color: var(--color-text-secondary);
}
.det-trail-code {
  grid-area: hash;
  color: var(--color-text-primary);
}
.det-trail-facts {
  grid-area: facts;
  justify-self: end;
  min-width: 0;
}
.det-trail-verbs {
  grid-area: verbs;
  justify-self: start;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.det-trail-more {
  margin-top: var(--tor-space-1-5);
}
.det-spacer {
  flex: 1 1 auto;
}
.det-delete-verb {
  margin-right: auto;
}
/* the compact and the narrow tier: one column, the preview under the code */
@media (max-width: 1023px) {
  .det-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .det-side {
    position: static;
  }
}
/* THE FLOOR (openspec fix-touch-floors-settings, R3): the fold's head takes
   a band of its own (the primitive's row is 34px; its sheet is not this
   change's), and the small verbs get the room their bands need: under the
   label row (the lint's count over the code), between the marks under the
   editor, over "Show more" and between wrapped verbs */
@media (pointer: coarse) {
  .det-more :deep(.csec-head) {
    position: relative;
  }
  .det-more :deep(.csec-head)::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px) 0;
  }
  .det-label-row {
    margin-block: var(--tor-space-1) var(--tor-space-2);
  }
  .det-diags {
    gap: var(--tor-space-6);
    margin-top: var(--tor-space-2);
  }
  .det-view-verbs,
  .det-trail-verbs {
    row-gap: 22px;
  }
  .det-trail-more {
    margin-top: var(--tor-space-4);
  }
}
</style>
