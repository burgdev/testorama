/**
 * The detection policy editor's pure model (openspec add-policy-picker,
 * design.md §4): the draft, the guard, the saved layer, the Inherit
 * preview's layers, the sentence and EVERY UI string, in one module with
 * no Vue and no API. The components render what this module decides.
 *
 * THE LAWS IT MIRRORS (the server's, cited in design.md §2 D2/D3):
 *  - the saved layer is COMPOSED here field by field: a field on Inherit
 *    is omitted, an unset field is omitted, and NO key is ever sent with a
 *    null value (the project plane counts a null key toward its dialect
 *    and then refuses its value);
 *  - the stored `detectors` map rides the save through unchanged (a
 *    non-nil map replaces the plane above's whole map, so a form that
 *    dropped it would wipe the inherited per-detector config);
 *  - the bounds are enforced BEFORE the save, each naming its entry: the
 *    primary's own windows inside this layer's active set, at most 16
 *    entries, no duplicates, the async cap, the value size cap;
 *  - the client never resolves the planes: the Inherit preview is the
 *    server's `fields.<f>.inherited`.
 *
 * THE COPY LAW lives here once: sentence case, no em dash, product words
 * (a JS detector is a matching type, a version is what activates; the
 * reader never meets internal jargon).
 */
import type {
  DetectionCandidatesRead,
  DetectionEnabledProvenance,
  DetectionPolicyDrop,
  DetectionPolicyFields,
  DetectionPolicyPin,
  DetectionPolicyPlane,
  DetectionPolicyRead,
  DetectionTypeVocab,
  PolicyCandidate,
} from '@/api/types'
import type { InheritLayer } from './inheritable'

/** the candidates read's state. Until it is `ready`, a stored JS entry
 *  is UNRESOLVED: never called deleted, never removable, and the save is
 *  blocked (design.md §10 item 2) */
export type CandidatesState = 'loading' | 'error' | 'ready'

// ── the vocabulary ─────────────────────────────────────────────────────

/** the five built-in windows of the active set (the owner's ruling: top
 *  and bottom are active by default; the others are opt-in) */
export const BUILTIN_WINDOWS = ['top', 'bottom', 'case_top', 'case_bottom', 'assertion_strict'] as const
/** the fallback's vocabulary: the four windows whose facts always exist */
export const FALLBACK_WINDOWS = ['top', 'bottom', 'case_top', 'case_bottom'] as const
/** the default active set when nothing is ticked (never "all") */
export const DEFAULT_WINDOWS: readonly string[] = ['top', 'bottom']
export const AUTO = 'auto'
export const MESSAGE = 'message'
export const PLUGIN_PREFIX = 'plugin:'
export const JS_PREFIX = 'js:'
/** the fallback entry of a Manual row whose effective value is empty */
export const EMPTY_CHOICE = ''

/** the plugin id's grammar (the server's pluginTypeShapeRe) */
const PLUGIN_ID_RE = /^[a-z0-9][a-z0-9-]{0,63}$/
/** a JS detector's type name: js:<g|s|p>.<slug> (the server's slugRe) */
const JS_TYPE_RE = /^js:[gsp]\.[a-z0-9][a-z0-9-]{0,63}$/

export function isBuiltinWindow(t: string): boolean {
  return (BUILTIN_WINDOWS as readonly string[]).includes(t)
}
export function isPluginType(t: string): boolean {
  return t.startsWith(PLUGIN_PREFIX) && PLUGIN_ID_RE.test(t.slice(PLUGIN_PREFIX.length))
}
export function isJsType(t: string): boolean {
  return JS_TYPE_RE.test(t)
}
export function isAsyncType(t: string): boolean {
  return t.startsWith(PLUGIN_PREFIX) || t.startsWith(JS_PREFIX)
}
/** a well-formed focus / type name: a window, auto, the message identity,
 *  a plugin type or a JS detector's type */
export function isWellFormedType(t: string): boolean {
  return isBuiltinWindow(t) || t === AUTO || t === MESSAGE || isPluginType(t) || isJsType(t)
}

/** the plugin id's problem in product words ('' when lawful) */
export function pluginIdProblem(id: string): string {
  if (id === '') return 'Give the plugin type an id.'
  if (id.length > 64) return 'The id is at most 64 characters.'
  if (!/^[a-z0-9]/.test(id)) return 'The id starts with a lowercase letter or a digit.'
  if (!PLUGIN_ID_RE.test(id)) return 'Use lowercase letters, digits and hyphens only.'
  return ''
}

/** a typed plugin entry's problem in product words ('' when lawful) */
export function pluginTypeProblem(type: string): string {
  if (!type.startsWith(PLUGIN_PREFIX)) return 'A plugin type is spelled plugin:<id>.'
  return pluginIdProblem(type.slice(PLUGIN_PREFIX.length))
}

/** the windows a matching type needs active (the server's selectorWindows:
 *  auto reads both anchors, a window needs itself, an async name gates
 *  itself through the active set, the empty derivation claims nothing) */
export function selectorWindows(primary: string): string[] {
  if (primary === AUTO) return [BUILTIN_WINDOWS[0], BUILTIN_WINDOWS[1]]
  if (isBuiltinWindow(primary)) return [primary]
  return []
}

// ── the draft ──────────────────────────────────────────────────────────

/** the working copy of the project's layer: per field, `undefined` means
 *  Inherit (the key is absent on this plane) and a value means Manual */
export interface PolicyDraft {
  enabled: string[] | undefined
  primary: string | undefined
  fallback: string | undefined
  suggest: string[] | undefined
}
export type PolicyField = keyof PolicyDraft
export const POLICY_FIELDS: readonly PolicyField[] = ['enabled', 'primary', 'fallback', 'suggest']
/** the three fields the chain edits (after the active types row) */
export type ChainField = 'primary' | 'fallback' | 'suggest'

/** the four rows, in order (design.md §4.2) */
export const ROWS: ReadonlyArray<{ field: PolicyField; key: string; label: string; hint: string }> = [
  {
    field: 'enabled',
    key: 'fingerprint_policy.enabled',
    label: 'Active types',
    hint: 'A list set here replaces the inherited one; it never adds to it.',
  },
  {
    field: 'primary',
    key: 'fingerprint_policy.primary',
    label: 'Matching type',
    hint: 'The type matching runs under. A JS detector is a matching type; the message identity never is.',
  },
  {
    field: 'fallback',
    key: 'fingerprint_policy.fallback',
    label: 'Fallback',
    hint: 'The built-in window matching falls back to while the matching type is unavailable.',
  },
  {
    field: 'suggest',
    key: 'fingerprint_policy.suggest',
    label: 'Suggestions',
    hint: 'What proposes a merge when nothing attaches, tried in list order. An empty list opts out.',
  },
]

export function emptyDraft(): PolicyDraft {
  return { enabled: undefined, primary: undefined, fallback: undefined, suggest: undefined }
}

/** does the draft spell any field here? */
export function draftSetsAny(draft: PolicyDraft): boolean {
  return POLICY_FIELDS.some((f) => draft[f] !== undefined)
}

function arr(v: unknown): string[] | undefined {
  if (!Array.isArray(v)) return undefined
  return v.filter((x): x is string => typeof x === 'string')
}
function str(v: unknown): string | undefined {
  return typeof v === 'string' ? v : undefined
}
function rec(v: unknown): Record<string, unknown> | undefined {
  return v !== null && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : undefined
}

/** the detection-dialect spelling of a stored layer (every field
 *  undefined when the key is absent) */
export interface StoredLayer {
  enabled: string[] | undefined
  primary: string | undefined
  fallback: string | undefined
  suggest: string[] | undefined
  detectors: Record<string, unknown> | undefined
}
export function readDetectionLayer(layer: Record<string, unknown> | undefined): StoredLayer {
  if (!layer) return { enabled: undefined, primary: undefined, fallback: undefined, suggest: undefined, detectors: undefined }
  return {
    enabled: arr(layer.enabled),
    primary: str(layer.primary),
    fallback: str(layer.fallback),
    suggest: arr(layer.suggest),
    detectors: rec(layer.detectors),
  }
}

/** the legacy spelling of a stored layer (read-only until rewritten) */
export interface LegacyLayer {
  matchType: string | undefined
  pluginTypes: string[] | undefined
  caseScoped: boolean | undefined
  signatureAnchor: string | undefined
}
export function readLegacyLayer(layer: Record<string, unknown> | undefined): LegacyLayer {
  if (!layer) return { matchType: undefined, pluginTypes: undefined, caseScoped: undefined, signatureAnchor: undefined }
  return {
    matchType: str(layer.match_type),
    pluginTypes: arr(layer.plugin_types),
    caseScoped: typeof layer.case_scoped === 'boolean' ? layer.case_scoped : undefined,
    signatureAnchor: str(layer.signature_anchor),
  }
}

/** the stored detectors map, when the layer carries one (the key present
 *  with an object value: an EMPTY map is a meaningful override too) */
export function carriedDetectors(layer: Record<string, unknown> | undefined): Record<string, unknown> | undefined {
  if (!layer || !Object.prototype.hasOwnProperty.call(layer, 'detectors')) return undefined
  return rec(layer.detectors)
}

// ── the save ───────────────────────────────────────────────────────────

const encoder = new TextEncoder()
/** a string's UTF-8 size (the value cap counts bytes) */
export function utf8Bytes(text: string): number {
  return encoder.encode(text).length
}

/** the layer the form PUTs: the draft's spelled fields, the carried
 *  detectors map unchanged, unset fields omitted, never a null. A draft
 *  that spells no field but rides a stored detectors map PUTs the map
 *  ALONE (design.md §10 item 3: a field edit never drops the map; the
 *  whole key goes only through Stop overriding, behind its ask). Null
 *  when there is nothing to save at all (the action is then Stop
 *  overriding, the DELETE of the key) */
export function composeLayer(draft: PolicyDraft, stored: Record<string, unknown> | undefined): Record<string, unknown> | null {
  const carried = carriedDetectors(stored)
  if (!draftSetsAny(draft)) return carried === undefined ? null : { detectors: structuredClone(carried) }
  const out: Record<string, unknown> = {}
  for (const f of POLICY_FIELDS) {
    const v = draft[f]
    if (v === undefined) continue
    out[f] = Array.isArray(v) ? [...v] : v
  }
  if (carried !== undefined) out.detectors = structuredClone(carried)
  return out
}

/** the PUT body the form sends */
export function composeBody(draft: PolicyDraft, stored: Record<string, unknown> | undefined): { values: { fingerprint_policy: Record<string, unknown> } } | null {
  const layer = composeLayer(draft, stored)
  return layer ? { values: { fingerprint_policy: layer } } : null
}

function sameList(a: string[] | undefined, b: string[] | undefined, ordered: boolean): boolean {
  if (a === undefined || b === undefined) return a === b
  if (a.length !== b.length) return false
  if (ordered) return a.every((x, i) => x === b[i])
  const sb = [...b].sort()
  return [...a].sort().every((x, i) => x === sb[i])
}

/** the draft differs from what this project stores (the unsaved note) */
export function draftIsDirty(draft: PolicyDraft, stored: Record<string, unknown> | undefined): boolean {
  const s = readDetectionLayer(stored)
  return (
    !sameList(draft.enabled, s.enabled, false) ||
    draft.primary !== s.primary ||
    draft.fallback !== s.fallback ||
    !sameList(draft.suggest, s.suggest, true)
  )
}

/** what the draft spells, taking the server's inherited answer for every
 *  field on Inherit (the sentence, the notes) */
export interface PolicyView {
  enabled: string[]
  primary: string
  fallback: string
  suggest: string[]
}
export function viewOf(draft: PolicyDraft, fields: DetectionPolicyFields): PolicyView {
  return {
    enabled: draft.enabled !== undefined ? [...draft.enabled] : [...fields.enabled.inherited],
    primary: draft.primary !== undefined ? draft.primary : fields.primary.inherited,
    fallback: draft.fallback !== undefined ? draft.fallback : fields.fallback.inherited,
    suggest: draft.suggest !== undefined ? [...draft.suggest] : [...fields.suggest.inherited],
  }
}

// ── the guard (design.md §4.4): every violation names its entry ─────────

export interface Limits {
  enabledMax: number
  asyncMax: number
  valueBytesMax: number
}
export interface GuardContext {
  limits: Limits
  /** the live rows this project may name (the candidates read) */
  candidates: PolicyCandidate[]
  /** the candidates read's state. Absent reads as `ready` (a caller
   *  that has no list to wait for); the form always passes it */
  candidatesState?: CandidatesState
}

export type GuardKind = 'forbidden' | 'duplicate' | 'too-many' | 'async-cap' | 'malformed' | 'role' | 'coherence' | 'empty' | 'bytes' | 'unresolved'
export interface GuardIssue {
  kind: GuardKind
  field: PolicyField | 'body'
  entry: string
  message: string
  /** the issue carries its own Retry (the failed candidates read) */
  retry?: boolean
}

/** an entry nothing answers: a JS type no live detector of this project
 *  declares, or a name that is no active type at all */
export function isForbiddenEntry(entry: string, candidates: readonly PolicyCandidate[]): boolean {
  if (isJsType(entry)) return !candidates.some((c) => c.type === entry)
  return !isBuiltinWindow(entry) && !isPluginType(entry)
}

function duplicates(list: string[]): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const e of list) {
    if (seen.has(e) && !out.includes(e)) out.push(e)
    seen.add(e)
  }
  return out
}

/** every bound the server would refuse, checked before the save */
export function guardIssues(draft: PolicyDraft, ctx: GuardContext, stored: Record<string, unknown> | undefined): GuardIssue[] {
  const out: GuardIssue[] = []
  const { limits, candidates } = ctx
  // a stored JS entry waits for the candidates read: until the list is in
  // it is unresolved (ONE blocking issue below), never called deleted
  const candidatesKnown = (ctx.candidatesState ?? 'ready') === 'ready'
  const unresolved = new Set<string>()
  if (draft.enabled !== undefined) {
    for (const e of draft.enabled) {
      if (e.startsWith(PLUGIN_PREFIX) && !isPluginType(e)) {
        // the more specific diagnosis first: a malformed typed entry
        out.push({ kind: 'malformed', field: 'enabled', entry: e, message: `${e} is not a well-formed plugin type. ${pluginTypeProblem(e)}` })
      } else if (isJsType(e) && !candidatesKnown) {
        unresolved.add(e)
      } else if (isForbiddenEntry(e, candidates)) {
        out.push({
          kind: 'forbidden',
          field: 'enabled',
          entry: e,
          message: `${e} is stored on this project, but no live detector answers this name. Remove it to save.`,
        })
      } else if (!isBuiltinWindow(e) && !isAsyncType(e)) {
        out.push({ kind: 'role', field: 'enabled', entry: e, message: `${e} is not an active type.` })
      }
    }
    for (const d of duplicates(draft.enabled)) {
      out.push({ kind: 'duplicate', field: 'enabled', entry: d, message: `${d} is listed twice under Active types.` })
    }
    if (draft.enabled.length > limits.enabledMax) {
      out.push({ kind: 'too-many', field: 'enabled', entry: 'Active types', message: `Active types lists ${draft.enabled.length.toLocaleString()} entries, at most ${limits.enabledMax.toLocaleString()}.` })
    }
    const asyncN = draft.enabled.filter(isAsyncType).length
    if (asyncN > limits.asyncMax) {
      out.push({ kind: 'async-cap', field: 'enabled', entry: 'Active types', message: `Active types lists ${asyncN.toLocaleString()} JS or plugin types, at most ${limits.asyncMax.toLocaleString()}.` })
    }
  }
  if (draft.primary !== undefined && draft.primary !== EMPTY_CHOICE) {
    const p = draft.primary
    if (p === MESSAGE) out.push({ kind: 'role', field: 'primary', entry: p, message: 'message cannot be the matching type. It only ever suggests.' })
    else if (!isBuiltinWindow(p) && p !== AUTO && !isAsyncType(p)) out.push({ kind: 'role', field: 'primary', entry: p, message: `${p} is not a matching type.` })
    else if (p.startsWith(PLUGIN_PREFIX) && !isPluginType(p)) out.push({ kind: 'malformed', field: 'primary', entry: p, message: `${p} is not a well-formed plugin type. ${pluginTypeProblem(p)}` })
    else if (isJsType(p) && !candidatesKnown) unresolved.add(p)
    else if (isJsType(p) && !candidates.some((c) => c.type === p)) {
      // a stored JS matching type no live detector answers (design.md §10
      // item 6): the form knows, so the hook is never asked to re-refuse
      out.push({ kind: 'forbidden', field: 'primary', entry: p, message: COPY.orphanPrimary.replace('{type}', p) })
    }
  }
  if (unresolved.size) {
    // ONE issue while any JS entry is unresolved, naming each (design.md §10 item 2)
    const types = [...unresolved].join(', ')
    const failed = ctx.candidatesState === 'error'
    out.push({
      kind: 'unresolved',
      field: 'body',
      entry: types,
      message: (failed ? COPY.issueFailed : COPY.issueLoading).replace('{types}', types),
      retry: failed || undefined,
    })
  }
  if (draft.fallback !== undefined && draft.fallback !== EMPTY_CHOICE && !(FALLBACK_WINDOWS as readonly string[]).includes(draft.fallback)) {
    out.push({ kind: 'role', field: 'fallback', entry: draft.fallback, message: `${draft.fallback} is not a built-in window. A fallback is top, bottom, case_top or case_bottom.` })
  }
  if (draft.suggest !== undefined) {
    for (const e of draft.suggest) {
      if (e !== MESSAGE && !isAsyncType(e)) {
        out.push({ kind: 'role', field: 'suggest', entry: e, message: `${e} cannot be a suggestion. Only the message identity and plugin types suggest.` })
      } else if (e.startsWith(PLUGIN_PREFIX) && !isPluginType(e)) {
        out.push({ kind: 'malformed', field: 'suggest', entry: e, message: `${e} is not a well-formed plugin type. ${pluginTypeProblem(e)}` })
      } else if (isJsType(e)) {
        out.push({ kind: 'role', field: 'suggest', entry: e, message: `${e} cannot be a suggestion. A JS detector is a matching type and never suggests.` })
      }
    }
    for (const d of duplicates(draft.suggest)) {
      out.push({ kind: 'duplicate', field: 'suggest', entry: d, message: `${d} is listed twice under Suggestions.` })
    }
  }
  // the same-layer coherence law: a matching type spelled beside a
  // non-empty active set needs its own windows inside it
  if (draft.primary && draft.enabled !== undefined && draft.enabled.length > 0) {
    for (const w of selectorWindows(draft.primary)) {
      if (!draft.enabled.includes(w)) {
        out.push({
          kind: 'coherence',
          field: 'primary',
          entry: draft.primary,
          message:
            w === draft.primary
              ? `The matching type ${w} must be ticked under Active types, or set Active types to Inherit.`
              : `${draft.primary} needs ${w} active. Tick it under Active types, or set Active types to Inherit.`,
        })
      }
    }
  }
  if (draft.primary === EMPTY_CHOICE) {
    out.push({ kind: 'empty', field: 'primary', entry: 'Matching type', message: 'Choose a matching type, or set the row to Inherit.' })
  }
  if (draft.fallback === EMPTY_CHOICE) {
    out.push({ kind: 'empty', field: 'fallback', entry: 'Fallback', message: 'Choose a fallback, or set the row to Inherit.' })
  }
  const body = composeBody(draft, stored)
  if (body) {
    const bytes = utf8Bytes(JSON.stringify(body))
    if (bytes > limits.valueBytesMax) {
      out.push({ kind: 'bytes', field: 'body', entry: 'fingerprint_policy', message: `The policy is ${bytes.toLocaleString()} bytes; the cap is ${limits.valueBytesMax.toLocaleString()}. Remove some entries.` })
    }
  }
  return out
}

export type GuardNoteKind = 'async-primary' | 'coherence-primary' | 'coherence-fallback'
export interface GuardNote {
  kind: GuardNoteKind
  entry: string
  message: string
}

/** the three notes that never block (design.md §4.4), each naming its
 *  type: an async matching type that is not ticked, the matching type's
 *  window the coherence law keeps active, the fallback's window */
export function guardNotes(draft: PolicyDraft, fields: DetectionPolicyFields): GuardNote[] {
  const out: GuardNote[] = []
  const view = viewOf(draft, fields)
  const active = new Set(view.enabled)
  if (isAsyncType(view.primary) && !active.has(view.primary)) {
    out.push({
      kind: 'async-primary',
      entry: view.primary,
      message: `${view.primary} is not active on this project. Nothing matches under it until it is ticked under Active types.`,
    })
  }
  // the coherence notes speak of THIS layer's ticks: only a list set here
  if (draft.enabled !== undefined) {
    const inherited = draft.primary === undefined
    let merged = ''
    for (const w of selectorWindows(view.primary)) {
      if (!active.has(w)) {
        // one window that is both the matching type and the fallback: ONE note, never two back to back
        const both = w === view.fallback && isBuiltinWindow(view.fallback)
        if (both) merged = w
        out.push({
          kind: 'coherence-primary',
          entry: w,
          message: `${w} is the ${inherited ? 'inherited ' : ''}matching type${both ? ' and the fallback' : ''}. It stays active even though it is not ticked here.`,
        })
      }
    }
    if (isBuiltinWindow(view.fallback) && !active.has(view.fallback) && view.fallback !== merged) {
      out.push({ kind: 'coherence-fallback', entry: view.fallback, message: `${view.fallback} stays active because it is the fallback.` })
    }
  }
  return out
}

/** the entries a refusal's message names (the row it marks) */
export function refusedEntries(message: string, known: readonly string[]): string[] {
  return known.filter((t) => t.length > 0 && message.includes(t))
}

// ── product words ──────────────────────────────────────────────────────

export const COPY = {
  cardTitle: 'Detection policy',
  cardIntro:
    'Which detectors run on this project, what matching tries first, and what proposes a merge when nothing attaches. Fields on Inherit take the value from the plane above.',
  helpLink: 'How policies pick detectors',
  carried: (n: number): string => `Per-detector settings: ${n.toLocaleString()} ${n === 1 ? 'entry' : 'entries'}, carried unchanged`,
  unsaved: 'unsaved changes',
  save: 'Save',
  saving: 'Saving…',
  stopOverriding: 'Stop overriding',
  discard: 'Discard changes',
  saved: 'Detection policy saved for this project',
  stopped: 'This project inherits the detection policy again',
  notSaved: 'Not saved.',
  notStopped: 'Not cleared.',
  nothingTicked: 'Nothing ticked. This means the default: top and bottom stay active, with no JS or plugin types.',
  killSwitchOff:
    'JS detectors are off on this server (triage.js_detectors). Ticked types are saved, but nothing runs until an operator turns them on.',
  draftOnly: 'Not activated yet. Saved, but it keys nothing until a version is activated.',
  forbidden:
    'Stored on this project, but no live detector answers this name for this project any more. It may have been deleted, or the project moved to another space. Remove it to save.',
  // the handoff on Inherit (design.md §10 item 1): the sentence parts
  // carry their leading space so a viewer's line can end one sentence earlier
  focusInherit: '{type} is not ticked. This project inherits its active types.',
  focusInheritSet: ' Set this row to Manual to tick it.',
  focusInherited: '{type} is not ticked here. It is active through inheritance: this project inherits its active types from {plane}.',
  focusInheritedSet: ' Set this row to Manual to tick it here.',
  focusMiss:
    'The link points at {type}. No detector with that type can be named on this project. It may have been deleted, or it belongs to another project or space.',
  noCandidates: 'No JS detector can be named on this project yet.',
  authorOne: 'Author one under Detectors',
  candidatesLoading: 'Loading JS detectors…',
  candidatesFailed: 'JS detectors could not be loaded. The built-in windows still work.',
  // a stored JS entry while the candidates are unknown (design.md §10 item 2)
  checkingRow: 'Stored on this project. Checking whether a live detector still answers this name…',
  uncheckedRow: 'Stored on this project, but it could not be checked: JS detectors could not be loaded.',
  issueLoading: 'JS detectors are still loading, so {types} cannot be checked yet. Save once the list is in.',
  issueFailed: 'JS detectors could not be loaded, so {types} cannot be checked. Retry, then save.',
  // a stored JS matching type that is not a candidate (design.md §10 item 6)
  orphanPrimary: '{type} is the matching type stored on this project, but no live detector answers this name. Choose another matching type, or set the row to Inherit.',
  retry: 'Retry',
  pluginRowWords: 'No plugin registers this type on this server yet. Matching falls back to the built-in rule until one does.',
  addPluginTitle: 'Add a plugin type',
  addSuggestionPluginTitle: 'Add a plugin suggestion',
  pluginIdLabel: 'Plugin id',
  pluginIdPlaceholder: 'my-plugin',
  addPlugin: 'Add',
  pluginDuplicate: 'This plugin type is already on the list.',
  remove: 'Remove',
  moveUp: 'Move up',
  moveDown: 'Move down',
  addSuggestion: 'Add a suggestion',
  confidence: (c: string): string => `confidence: ${c}`,
  confidenceUndeclared: 'confidence: not declared',
  chooseMatching: 'Choose a matching type',
  chooseFallback: 'Choose a fallback',
  legacyTitle: 'Older spelling',
  legacyIntro:
    'This project stores its policy in the older spelling. It is read-only here until it is rewritten to the current spelling.',
  rewrite: 'Rewrite to the current spelling',
  rewriteNothingMaps: 'Nothing in this layer maps to the current spelling. Stop overriding remains available.',
  rewriteBlocked: 'The server cannot rewrite this layer: {reason}',
  // a viewer with a recipe (design.md §10 item 4)
  rewriteMaintainer: 'A maintainer can rewrite this.',
  rewriteDialogTitle: 'Rewrite to the current spelling',
  rewriteLead: 'The current spelling keeps how this project matches today. New results may match under a different type.',
  rewriteCarries: 'Carries over: {list}',
  rewriteDropsTitle: 'What this project stops setting',
  rewritePins: 'This project stops inheriting its active types.',
  rewritePinBefore: 'Today it inherits {before} from {plane}.',
  rewritePinAfter: 'After the rewrite this project sets {after} itself.',
  rewriteConfirm: 'Rewrite',
  cancel: 'Cancel',
  rewritten: 'Policy rewritten to the current spelling',
  // Stop overriding behind a confirmation when a carried map would go with the key (design.md §10 item 3)
  stopDialogTitle: 'Stop overriding',
  stopDialogLead: 'This project stops setting a detection policy of its own and inherits the one from the planes above.',
  stopDropsMap: (n: number, names: string): string =>
    n === 0
      ? 'This project sets an empty per-detector settings map today, which replaces the planes above. Stopping overriding lets theirs apply again.'
      : `This also drops this project's per-detector settings: ${n.toLocaleString()} ${n === 1 ? 'entry' : 'entries'}${names ? ` (${names})` : ''}. To keep them and inherit everything else, cancel and Save instead.`,
  invalidTitle: 'The stored policy cannot be read',
  invalidIntro: 'This project stores a policy the server cannot read, so the editor is read-only.',
  invalidWays: 'Fix the stored value through the API, or stop overriding below.',
  ignored: 'The policy stored at {plane} is ignored: {reason}',
  readonlyNote: 'You can read this policy but not change it on this project.',
} as const

/** a parenthetical a row or an option carries beside a type name (facts:
 *  lowercase by design, like `confidence: …`) */
export const WORDS = {
  /** a stored JS entry while the candidates are pending */
  checking: 'checking…',
  /** a stored JS entry after the candidates read failed */
  unchecked: 'could not be checked',
  /** a stored JS matching type that is not a candidate (design.md §10 item 6) */
  orphanOption: 'no live detector answers this name',
  /** a plane's value the resolver skipped (design.md §10 item 7) */
  skippedWord: '(skipped)',
} as const

/** the window a type name stands for, in product words */
export function windowWords(w: string): string {
  switch (w) {
    case 'top':
      return 'the failing line'
    case 'bottom':
      return 'the raise chain'
    case 'case_top':
      return 'the failing line, scoped to the testcase'
    case 'case_bottom':
      return 'the raise chain, scoped to the testcase'
    case 'assertion_strict':
      return 'the failing line and the literal values'
    default:
      return w
  }
}

/** a row's or an option's product words */
export function typeWords(type: string, candidates: readonly PolicyCandidate[]): string {
  if (isBuiltinWindow(type)) return windowWords(type)
  if (type === AUTO) return 'the built-in rule over the stored types'
  if (type === MESSAGE) return 'the message identity'
  const cand = candidates.find((c) => c.type === type)
  if (cand) return cand.description || cand.name
  if (isJsType(type)) return type
  if (isPluginType(type)) return COPY.pluginRowWords
  return type
}

/** an option's label: the type name with its words beside it */
export function optionLabel(type: string, candidates: readonly PolicyCandidate[]): string {
  if (isPluginType(type)) return type
  if (isJsType(type)) {
    const cand = candidates.find((c) => c.type === type)
    return cand ? `${type} (${cand.name})` : type
  }
  if (type === MESSAGE) return `${MESSAGE} (the message identity)`
  if (type === AUTO) return `${AUTO} (the built-in rule over the stored types)`
  return `${type} (${windowWords(type)})`
}

/** the plane that answered, in product words */
export function planeWord(plane: DetectionPolicyPlane | undefined): string {
  switch (plane) {
    case undefined:
      return ''
    case 'project':
      return 'this project'
    case 'space':
      return 'the space'
    case 'org':
      return 'the org'
    case 'instance':
      return 'global'
    case 'boot':
      return 'the deployment defaults'
    default:
      return 'the built-in default'
  }
}
/** " from <plane>", or nothing when the server named no plane (an older
 *  read that lacks inheritedSource: never "from the built-in default" for
 *  a plane nobody said) */
export function fromPlane(plane: DetectionPolicyPlane | undefined): string {
  return plane === undefined ? '' : ` from ${planeWord(plane)}`
}
/** the deployment defaults' layer name (the triage.yaml plane) */
export const DEPLOYMENT_DEFAULTS = 'Deployment defaults (triage.yaml)'

function listWords(types: readonly string[]): string {
  return types.join(', ')
}

/** a value in product words (the Inherit previews and the chain rows) */
export function valueWords(field: PolicyField, value: string | string[] | undefined, candidates: readonly PolicyCandidate[] = []): string {
  if (value === undefined) return 'not set'
  if (Array.isArray(value)) {
    if (value.length === 0) return field === 'enabled' ? 'the default (top and bottom, no JS or plugin types)' : 'nothing (no suggestion)'
    return listWords(value)
  }
  // "" is the derivation answering (the signature anchor setting of the
  // planes above), never "a rule from a default" doubled
  if (value === EMPTY_CHOICE) return 'the signature anchor setting'
  if (field === 'fallback') return `${value} (${windowWords(value)})`
  if (isBuiltinWindow(value) || value === AUTO) return optionLabel(value, candidates)
  const cand = candidates.find((c) => c.type === value)
  return cand ? `${value} (${cand.name})` : value
}

/** the Inherit preview of the active set: both halves' sources when they differ */
export function enabledInheritedWords(enabled: DetectionEnabledProvenance): string {
  const all = [...enabled.inherited]
  const text = all.length === 0 ? 'the default (top and bottom, no JS or plugin types)' : listWords(all)
  if (enabled.windows.inheritedSource === enabled.async.inheritedSource) return text
  return `${text} (windows${fromPlane(enabled.windows.inheritedSource)}, JS and plugin types${fromPlane(enabled.async.inheritedSource)})`
}

/** the anchor of the formula knobs, in product words */
export function anchorWords(anchor: string): string {
  if (anchor === AUTO) return 'auto (broken failures by the raise chain, failed ones by the failing line)'
  return anchor ? `${anchor} (${windowWords(anchor)})` : 'top (the failing line)'
}

/** the legacy layer's knobs, one line each in product words */
export function legacyLines(legacy: LegacyLayer): Array<{ key: string; text: string }> {
  const out: Array<{ key: string; text: string }> = []
  if (legacy.matchType !== undefined) out.push({ key: 'match_type', text: `Matching type: ${valueWords('primary', legacy.matchType)}` })
  if (legacy.pluginTypes !== undefined) {
    out.push({ key: 'plugin_types', text: `JS and plugin types: ${legacy.pluginTypes.length ? listWords(legacy.pluginTypes) : 'none'}` })
  }
  if (legacy.caseScoped !== undefined) out.push({ key: 'case_scoped', text: `Case scoping: ${legacy.caseScoped ? 'on' : 'off'}` })
  if (legacy.signatureAnchor !== undefined) out.push({ key: 'signature_anchor', text: `Signature anchor: ${anchorWords(legacy.signatureAnchor)}` })
  return out
}

function dropLabel(field: string): string {
  return field === 'case_scoped' ? 'Case scoping' : field === 'signature_anchor' ? 'Signature anchor' : field
}
function dropValue(field: string, v: unknown): string {
  if (field === 'case_scoped') return v === true ? 'on' : 'off'
  if (field === 'signature_anchor') return typeof v === 'string' && v !== '' ? anchorWords(v) : 'the built-in rule'
  return typeof v === 'string' ? v : JSON.stringify(v)
}

/** what one dropped knob means for this project (the rewrite confirmation):
 *  the value today, then what answers after, with its plane */
export function dropLine(drop: DetectionPolicyDrop): string {
  return `${dropLabel(drop.field)} today: ${dropValue(drop.field, drop.before)}, set on this project. After the rewrite: ${dropValue(drop.field, drop.after)}${drop.afterSource === undefined ? '' : `, from ${planeWord(drop.afterSource)}`}.`
}

/** what the rewrite carries over (the recipe's layer in product words).
 *  The recipe is the MINIMAL rewrite: a legacy matching type alone
 *  carries no active types, and the project keeps inheriting them */
export function rewriteCarriesWords(layer: Record<string, unknown>): string {
  const s = readDetectionLayer(layer)
  const parts: string[] = []
  if (s.primary !== undefined) parts.push(`the matching type ${valueWords('primary', s.primary)}`)
  if (s.enabled !== undefined) parts.push(`the active types ${s.enabled.length ? listWords(s.enabled) : 'the default (top and bottom, no JS or plugin types)'}`)
  return parts.length ? parts.join('; ') : 'nothing'
}

/** a pin's list in product words (the active set says what an empty list means) */
function pinWords(field: string, list: readonly string[]): string {
  return field === 'enabled' ? valueWords('enabled', [...list]) : listWords(list)
}

/** the pin's lines (design.md §3.1, §10 item 5): the consequence, what
 *  is inherited today and from where, and what will be set here. A
 *  spelled active set replaces both halves, so the project stops
 *  inheriting them */
export function rewritePinLines(pins: ReadonlyArray<DetectionPolicyPin> | undefined): string[] {
  const out: string[] = []
  for (const pin of pins ?? []) {
    out.push(pin.field === 'enabled' ? COPY.rewritePins : `This project stops inheriting its ${pin.field}.`)
    out.push(COPY.rewritePinBefore.replace('{before}', pinWords(pin.field, pin.before)).replace('{plane}', planeWord(pin.beforeSource)))
    out.push(COPY.rewritePinAfter.replace('{after}', pinWords(pin.field, pin.after)))
  }
  return out
}

// ── the handoff on Inherit (design.md §10 item 1) ──────────────────────

/** the honest line when the handoff's focus lands on an Active types row
 *  that is on Inherit (the default). The link never flips the row (R6:
 *  the user ticks and saves): the line states the type is not ticked
 *  because this project inherits, names the plane when the type is
 *  active through inheritance, and points at the row's control. A
 *  viewer is told the state only */
export function focusOnInheritWords(type: string, fields: DetectionPolicyFields, canEdit: boolean): string {
  const en = fields.enabled
  const half = isBuiltinWindow(type) ? en.windows : en.async
  const activeAbove = half.inherited.includes(type)
  const line = activeAbove
    ? COPY.focusInherited.replace('{type}', type).replace(/ from \{plane\}/, fromPlane(half.inheritedSource))
    : COPY.focusInherit.replace('{type}', type)
  if (!canEdit) return line
  return line + (activeAbove ? COPY.focusInheritedSet : COPY.focusInheritSet)
}

/** would the Active types checklist have a row for this type? The five
 *  windows always; a typed plugin type can always be typed; a JS type
 *  once a live detector of this project declares it (the candidates) */
export function hasActiveTypeRow(type: string, candidates: readonly PolicyCandidate[]): boolean {
  return isBuiltinWindow(type) || isPluginType(type) || candidates.some((c) => c.type === type)
}

// ── the sentence (design.md §4.3), composed from the draft ─────────────

function suggestName(t: string): string {
  return t === MESSAGE ? 'the message identity' : `the plugin type ${t}`
}
function asyncName(type: string, candidates: readonly PolicyCandidate[]): string {
  const cand = candidates.find((c) => c.type === type)
  return cand ? `${cand.name} (${type})` : isPluginType(type) ? `the plugin type ${type}` : type
}

/** the live "what happens" sentence */
export function policySentence(view: PolicyView, candidates: readonly PolicyCandidate[]): string {
  const parts: string[] = []
  const p = view.primary
  if (isBuiltinWindow(p)) {
    parts.push(`Failures match by ${windowWords(p)} (${p}).`)
  } else if (p === AUTO) {
    parts.push('Broken failures match by the raise chain, failed ones by the failing line.')
  } else if (isAsyncType(p)) {
    const fb = isBuiltinWindow(view.fallback) ? `${windowWords(view.fallback)} (${view.fallback})` : 'the built-in rule'
    parts.push(`Failures try ${asyncName(p, candidates)} first. While it is unavailable, matching falls back to ${fb}.`)
  } else {
    parts.push('Matching follows the signature anchor and case scoping set on the planes above.')
  }
  if (view.suggest.length === 0) {
    parts.push('When nothing attaches, nothing proposes a merge.')
  } else {
    const names = view.suggest.map(suggestName)
    parts.push(names.length === 1 ? `When nothing attaches, ${names[0]} proposes a merge.` : `When nothing attaches, ${names[0]} proposes a merge, then ${names.slice(1).join(', then ')}.`)
  }
  return parts.join(' ')
}

/** a type's declared confidence (the vocabulary; the JS family's) */
export function declaredConfidence(type: string, vocabulary: DetectionTypeVocab[] | undefined, jsFamily: { confidence: string } | undefined): string {
  const entry = vocabulary?.find((t) => t.name === type)
  if (entry) return entry.confidence
  if (isJsType(type) && jsFamily) return jsFamily.confidence
  return ''
}

/** the registry's pinned warning for a type ('' when it carries none) */
export function typeWarning(type: string, vocabulary: DetectionTypeVocab[] | undefined): string {
  return vocabulary?.find((t) => t.name === type)?.warning ?? ''
}

/** the typed plugin entries a draft spells (the chain offers them) */
export function pluginEntriesOf(draft: PolicyDraft): string[] {
  const out: string[] = []
  const add = (t: string | undefined): void => {
    if (t && isPluginType(t) && !out.includes(t)) out.push(t)
  }
  for (const e of draft.enabled ?? []) add(e)
  add(draft.primary)
  for (const e of draft.suggest ?? []) add(e)
  return out
}

// ── the Inherit preview's layers (design.md §4.2): the server's walk ────

function spelledKeys(field: PolicyField): string[] {
  return field === 'enabled' ? ['enabled', 'plugin_types'] : field === 'primary' ? ['primary', 'match_type'] : [field]
}
function spellsField(layer: Record<string, unknown>, field: PolicyField): boolean {
  return spelledKeys(field).some((k) => layer[k] !== undefined && layer[k] !== null)
}
function rawField(layer: Record<string, unknown>, field: PolicyField): string | string[] | undefined {
  if (field === 'enabled') return arr(layer.enabled) ?? arr(layer.plugin_types)
  if (field === 'primary') return str(layer.primary) ?? str(layer.match_type)
  if (field === 'suggest') return arr(layer.suggest)
  return str(layer[field])
}
/** the built-in answer of each field below every stored plane (the
 *  registry's defaults; the read's `default` source names the same) */
const BUILTIN_DEFAULT: Record<PolicyField, string | string[]> = {
  enabled: [...DEFAULT_WINDOWS],
  primary: EMPTY_CHOICE,
  fallback: EMPTY_CHOICE,
  suggest: [MESSAGE],
}
function toInheritPlane(plane: DetectionPolicyPlane): InheritLayer['plane'] {
  if (plane === 'project' || plane === 'space' || plane === 'org') return plane
  return 'global'
}

/** the resolution chain of one field for InheritableSetting: the base
 *  layer, one layer per plane above that spells the field (its raw
 *  contribution), this project's layer last.
 *
 *  THE WINNER IS THE SERVER'S (design.md §10 item 7): the plane
 *  `fields.<f>.inheritedSource` names (for the active set: the plane that
 *  answered either half) carries the server's inherited answer in its
 *  display. Every plane INNER than it that spelled the field set a value
 *  the resolver skipped (a role-law skip, a sanitized list): its row
 *  keeps the plane's contribution, marked skipped, and never wins. The
 *  client walks nothing: there is NO fallback walk when the read names
 *  no plane (every row then stays that plane's own contribution) */
export function fieldLayers(
  field: PolicyField,
  read: DetectionPolicyRead,
  draft: PolicyDraft,
  candidates: readonly PolicyCandidate[] = [],
): InheritLayer[] {
  const f = read.fields[field]
  const inherited = field === 'enabled' ? read.fields.enabled : f
  const boot = read.layers.find((l) => l.plane === 'boot' && spellsField(l.layer, field))
  const base: InheritLayer = {
    plane: 'default',
    set: true,
    value: boot ? rawField(boot.layer, field) : BUILTIN_DEFAULT[field],
    display: valueWords(field, (boot ? rawField(boot.layer, field) : BUILTIN_DEFAULT[field]) as string | string[], candidates),
    name: boot || f.inheritedSource === 'boot' ? DEPLOYMENT_DEFAULTS : undefined,
  }
  const above: InheritLayer[] = read.layers
    .filter((l) => l.plane !== 'project' && l.plane !== 'boot' && spellsField(l.layer, field))
    .map((l) => {
      const raw = rawField(l.layer, field)
      const older = field === 'enabled' && l.layer.enabled === undefined && l.layer.plugin_types !== undefined
      return {
        plane: toInheritPlane(l.plane),
        set: true,
        value: raw,
        display: `${valueWords(field, raw as string | string[], candidates)}${older ? ' (the older spelling: JS and plugin types only)' : ''}`,
      }
    })
  // the plane the server names; a read that names none (or one whose
  // layer is not in the chain) is left as it came
  const source: DetectionPolicyPlane | undefined = inherited.inheritedSource
  const winner =
    source === 'default' || source === 'boot'
      ? base
      : source === 'instance' || source === 'space' || source === 'org'
        ? above.find((l) => l.plane === toInheritPlane(source))
        : undefined
  if (winner) {
    winner.display = field === 'enabled' ? enabledInheritedWords(read.fields.enabled) : valueWords(field, inherited.inherited as string | string[], candidates)
    // inner than the winner: spelled, and skipped
    for (const l of above.slice(above.indexOf(winner) + 1)) {
      l.skipped = true
      l.display = `${l.display} ${WORDS.skippedWord}`
    }
  }
  const stored = read.stored?.dialect === 'detection' ? readDetectionLayer(read.stored.layer)[field] : undefined
  const own = draft[field] ?? stored
  const project: InheritLayer = {
    plane: 'project',
    set: own !== undefined,
    value: own,
    display: own === undefined ? undefined : valueWords(field, own, candidates),
    // Manual with nothing chosen answers what the planes above answer
    // (the row says so), never "from this project" for nothing
    inheritsWhenEmpty: own === EMPTY_CHOICE && (field === 'primary' || field === 'fallback'),
  }
  return [base, ...above, project]
}

/** the read's limits, defaulted (an older server that sends none) */
export function limitsOf(read: DetectionPolicyRead): Limits {
  return { enabledMax: read.limits?.enabledMax ?? 16, asyncMax: read.limits?.asyncMax ?? 8, valueBytesMax: read.limits?.valueBytesMax ?? 4096 }
}

/** the candidates read's rows and the kill switch (tolerant of an empty
 *  answer) */
export function candidatesOf(read: DetectionCandidatesRead | null | undefined): PolicyCandidate[] {
  return read?.data ?? []
}
