/**
 * The detection policy editor's pure model (openspec add-policy-picker,
 * task 8; design.md §2 D2, §4): the draft, the composed PUT body (unset
 * fields omitted, never a null-valued key, the detectors map carried
 * unchanged), the guard (each violation names its entry), the sentence
 * (top, auto, an async primary with and without a fallback, both suggest
 * clauses), the Inherit preview's layers (the server's walk, both halves'
 * sources), the legacy lines and the rewrite's words, and THE
 * PRODUCT-WORDS LAW over every string the module can show.
 */
import { describe, expect, it } from 'vitest'
import type { DetectionPolicyFields, DetectionPolicyRead, PolicyCandidate } from '@/api/types'
import {
  AUTO,
  BUILTIN_WINDOWS,
  COPY,
  DEPLOYMENT_DEFAULTS,
  FALLBACK_WINDOWS,
  WORDS,
  planeWord,
  fromPlane,
  carriedDetectors,
  composeBody,
  composeLayer,
  declaredConfidence,
  draftIsDirty,
  draftSetsAny,
  dropLine,
  emptyDraft,
  enabledInheritedWords,
  fieldLayers,
  focusOnInheritWords,
  guardIssues,
  hasActiveTypeRow,
  guardNotes,
  isForbiddenEntry,
  isWellFormedType,
  legacyLines,
  limitsOf,
  pluginEntriesOf,
  pluginIdProblem,
  pluginTypeProblem,
  policySentence,
  readDetectionLayer,
  readLegacyLayer,
  refusedEntries,
  rewriteCarriesWords,
  rewritePinLines,
  selectorWindows,
  typeWarning,
  utf8Bytes,
  valueWords,
  viewOf,
  type Limits,
  type PolicyDraft,
} from '@/components/settings/detectionPolicy'

// ── fixtures ───────────────────────────────────────────────────────────

const LIMITS: Limits = { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 }

const CAND: PolicyCandidate[] = [
  {
    id: 'det_01M6VZA2NM02VB4BP69JS7K3Y2',
    displayId: 'DET-JS7K3Y2',
    type: 'js:p.checkout-shapes',
    slug: 'checkout-shapes',
    name: 'Checkout shapes',
    description: 'Keys checkout failures by their shape',
    tier: 'project',
    ownerId: 'checkout',
    activeGenerationId: 'dgn_1',
    draftGenerationId: '',
    nameable: true,
    reason: '',
  },
]

const prov = <T>(effective: T, source: DetectionPolicyRead['fields']['primary']['source'] = 'default', inherited: T = effective, inheritedSource = source) => ({
  effective,
  source,
  inherited,
  inheritedSource,
})

function fields(over: Partial<Pick<DetectionPolicyFields, 'primary' | 'fallback' | 'suggest' | 'enabled'>> = {}): DetectionPolicyFields {
  return {
    case_scoped: prov(false),
    signature_anchor: prov('top'),
    primary: over.primary ?? prov(''),
    fallback: over.fallback ?? prov(''),
    suggest: over.suggest ?? prov(['message']),
    enabled: over.enabled ?? {
      ...prov(['top', 'bottom']),
      windows: prov(['top', 'bottom']),
      async: prov([] as string[]),
    },
    detectors: prov({} as Record<string, unknown>),
  }
}

function read(over: Partial<DetectionPolicyRead> = {}): DetectionPolicyRead {
  return {
    plane: 'project',
    fields: fields(),
    layers: [],
    ignored: [],
    vocabulary: {
      types: [
        { name: 'top', role: 'primary', confidence: 'high', strictness: 'window' },
        { name: 'assertion_strict', role: 'primary', confidence: 'high', strictness: 'assertion', refines: ['top'], warning: 'Line numbers and literal values split groups.' },
        { name: 'message', role: 'suggest', confidence: 'medium', strictness: 'message' },
      ],
      fallbacks: [...FALLBACK_WINDOWS],
      jsFamily: { role: 'primary', confidence: 'high' },
    },
    limits: LIMITS,
    rewrite: null,
    ...over,
  }
}

const draft = (over: Partial<PolicyDraft> = {}): PolicyDraft => ({ ...emptyDraft(), ...over })

// ── the save ───────────────────────────────────────────────────────────

describe('the composed layer (D2: composed, never echoed)', () => {
  it('a draft with one field set has exactly that key', () => {
    const body = composeBody(draft({ primary: 'top' }), undefined)
    expect(body).toEqual({ values: { fingerprint_policy: { primary: 'top' } } })
    expect(Object.keys(body!.values.fingerprint_policy)).toEqual(['primary'])
  })

  it('a field on Inherit is omitted; the order is the rows\' order', () => {
    const body = composeBody(draft({ enabled: ['top', 'js:p.checkout-shapes'], fallback: 'bottom', suggest: [] }), undefined)
    expect(body).toEqual({ values: { fingerprint_policy: { enabled: ['top', 'js:p.checkout-shapes'], fallback: 'bottom', suggest: [] } } })
    expect(Object.keys(body!.values.fingerprint_policy)).toEqual(['enabled', 'fallback', 'suggest'])
  })

  it('a stored detectors map is deep-equal after an unrelated edit (and the draft never aliases it)', () => {
    const stored = { detectors: { fingerprint: { lines: 3 }, message: null }, primary: 'top' }
    const body = composeBody(draft({ primary: 'top', enabled: ['top', 'bottom'] }), stored)
    expect(body!.values.fingerprint_policy.detectors).toEqual({ fingerprint: { lines: 3 }, message: null })
    expect(body!.values.fingerprint_policy.detectors).not.toBe(stored.detectors)
    // an empty map is a meaningful override too: it replaces the plane above's
    expect(composeBody(draft({ primary: 'top' }), { detectors: {} })!.values.fingerprint_policy.detectors).toEqual({})
  })

  it('nothing set and nothing carried spells nothing: the action is Stop overriding, not a PUT', () => {
    expect(composeLayer(emptyDraft(), { enabled: ['top'] })).toBeNull()
    expect(composeLayer(emptyDraft(), { detectors: null })).toBeNull()
    expect(composeBody(emptyDraft(), undefined)).toBeNull()
    expect(draftSetsAny(emptyDraft())).toBe(false)
  })

  it('nothing set but a carried detectors map: the layer is the map alone, deep-copied (design.md §10 item 3: a field edit never drops it)', () => {
    const stored = { enabled: ['top'], detectors: { fingerprint: { lines: 3 } } }
    const body = composeBody(emptyDraft(), stored)
    expect(body).toEqual({ values: { fingerprint_policy: { detectors: { fingerprint: { lines: 3 } } } } })
    expect(Object.keys(body!.values.fingerprint_policy)).toEqual(['detectors'])
    expect(body!.values.fingerprint_policy.detectors).not.toBe(stored.detectors)
    expect((body!.values.fingerprint_policy.detectors as Record<string, unknown>).fingerprint).not.toBe(stored.detectors.fingerprint)
  })

  it('no composed body contains a null-valued key, whatever the stored layer looked like', () => {
    const canonical = { primary: 'top', fallback: '', suggest: null, enabled: null, detectors: null }
    for (const d of [draft({ primary: 'top' }), draft({ enabled: [], suggest: [] }), draft({ primary: 'auto', fallback: 'bottom', enabled: ['top', 'bottom'], suggest: ['message'] })]) {
      const body = composeBody(d, canonical)!
      for (const [k, v] of Object.entries(body.values.fingerprint_policy)) expect(v, k).not.toBeNull()
    }
  })

  it('the arrays are copies (mutating the draft after composing never leaks into the body)', () => {
    const d = draft({ enabled: ['top'] })
    const body = composeBody(d, undefined)!
    d.enabled!.push('bottom')
    expect(body.values.fingerprint_policy.enabled).toEqual(['top'])
  })
})

describe('dirty', () => {
  const stored = { enabled: ['top', 'bottom', 'js:p.checkout-shapes'], primary: 'top', fallback: 'bottom', suggest: ['message'] }
  it('the stored layer seeds an identical draft: not dirty; the set compares order-insensitively, the ordered list by order', () => {
    expect(draftIsDirty(draft({ enabled: ['bottom', 'top', 'js:p.checkout-shapes'], primary: 'top', fallback: 'bottom', suggest: ['message'] }), stored)).toBe(false)
    expect(draftIsDirty(draft({ enabled: ['top', 'bottom', 'js:p.checkout-shapes'], primary: 'top', fallback: 'bottom', suggest: ['plugin:x', 'message'] }), stored)).toBe(true)
  })
  it('a field moved to Inherit is a change', () => {
    expect(draftIsDirty(draft({ enabled: ['top', 'bottom', 'js:p.checkout-shapes'], fallback: 'bottom', suggest: ['message'] }), stored)).toBe(true)
  })
  it('nothing stored, nothing set: not dirty; the detectors map never counts', () => {
    expect(draftIsDirty(emptyDraft(), undefined)).toBe(false)
    expect(draftIsDirty(emptyDraft(), { detectors: { fingerprint: {} } })).toBe(false)
  })
  it('reading a layer of the current spelling', () => {
    expect(readDetectionLayer({ enabled: ['top'], primary: 'auto', suggest: [], detectors: { a: 1 } })).toEqual({ enabled: ['top'], primary: 'auto', fallback: undefined, suggest: [], detectors: { a: 1 } })
    expect(readDetectionLayer({ enabled: 'nope' }).enabled).toBeUndefined()
    expect(carriedDetectors({ detectors: null })).toBeUndefined()
    expect(carriedDetectors({})).toBeUndefined()
  })
})

// ── the guard ──────────────────────────────────────────────────────────

describe('the guard (§4.4): every violation names its entry', () => {
  const ctx = { limits: LIMITS, candidates: CAND }

  it('a clean draft has no issue', () => {
    expect(guardIssues(draft({ primary: 'top', enabled: ['top', 'bottom', 'js:p.checkout-shapes'], suggest: ['message'] }), ctx, undefined)).toEqual([])
  })

  it('a matching type whose window is not in this layer\'s active set is blocked, naming both', () => {
    const issues = guardIssues(draft({ primary: 'case_top', enabled: ['top'] }), ctx, undefined)
    expect(issues).toHaveLength(1)
    expect(issues[0]!.kind).toBe('coherence')
    expect(issues[0]!.entry).toBe('case_top')
    expect(issues[0]!.message).toContain('The matching type case_top must be ticked under Active types')
    // auto needs both anchors
    expect(guardIssues(draft({ primary: AUTO, enabled: ['top'] }), ctx, undefined)[0]!.message).toContain('auto needs bottom active')
    // an empty active set is the default and claims nothing: the server allows it (the coherence law extends storage)
    expect(guardIssues(draft({ primary: 'case_top', enabled: [] }), ctx, undefined)).toEqual([])
    // Active types on Inherit: no same-layer check at all
    expect(guardIssues(draft({ primary: 'case_top' }), ctx, undefined)).toEqual([])
  })

  it('more than 16 entries', () => {
    const many = Array.from({ length: 17 }, (_, i) => `plugin:p${i}`)
    const issues = guardIssues(draft({ enabled: many }), ctx, undefined)
    expect(issues.map((i) => i.kind)).toContain('too-many')
    expect(issues.find((i) => i.kind === 'too-many')!.message).toBe('Active types lists 17 entries, at most 16.')
  })

  it('a duplicate', () => {
    const issues = guardIssues(draft({ enabled: ['top', 'top'], suggest: ['message', 'message'] }), ctx, undefined)
    expect(issues.filter((i) => i.kind === 'duplicate').map((i) => i.message)).toEqual(['top is listed twice under Active types.', 'message is listed twice under Suggestions.'])
  })

  it('more async entries than limits.asyncMax', () => {
    const nine = Array.from({ length: 9 }, (_, i) => `plugin:p${i}`)
    const issues = guardIssues(draft({ enabled: nine }), { limits: { ...LIMITS, asyncMax: 8 }, candidates: CAND }, undefined)
    expect(issues.map((i) => i.kind)).toEqual(['async-cap'])
    expect(issues[0]!.message).toBe('Active types lists 9 JS or plugin types, at most 8.')
  })

  it('a stored entry no live detector answers stays blocked until removed', () => {
    const issues = guardIssues(draft({ enabled: ['top', 'js:p.gone'] }), ctx, undefined)
    expect(issues).toHaveLength(1)
    expect(issues[0]!.kind).toBe('forbidden')
    expect(issues[0]!.entry).toBe('js:p.gone')
    expect(issues[0]!.message).toContain('js:p.gone is stored on this project, but no live detector answers this name. Remove it to save the other changes.')
    // a name that is no active type at all reads the same way
    expect(isForbiddenEntry('custom:thing', CAND)).toBe(true)
    expect(isForbiddenEntry('js:p.checkout-shapes', CAND)).toBe(false)
    expect(isForbiddenEntry('plugin:x', CAND)).toBe(false)
  })

  it('a stored JS entry is never called deleted while the candidates are unknown (design.md §10 item 2): ONE blocking issue until the list is in, the forbidden verdict only then', () => {
    const d = draft({ enabled: ['top', 'js:p.checkout-shapes', 'js:p.gone'], primary: 'js:p.gone' })
    const loading = guardIssues(d, { limits: LIMITS, candidates: [], candidatesState: 'loading' }, undefined)
    expect(loading).toHaveLength(1)
    expect(loading[0]!.kind).toBe('unresolved')
    expect(loading[0]!.entry).toBe('js:p.checkout-shapes, js:p.gone')
    expect(loading[0]!.message).toBe('JS detectors are still loading, so js:p.checkout-shapes, js:p.gone cannot be checked yet. Changes are saved once the list is in.')
    expect(loading[0]!.retry).toBeUndefined()
    const failed = guardIssues(d, { limits: LIMITS, candidates: [], candidatesState: 'error' }, undefined)
    expect(failed).toHaveLength(1)
    expect(failed[0]!.kind).toBe('unresolved')
    expect(failed[0]!.message).toBe('JS detectors and plugin types could not be loaded, so js:p.checkout-shapes, js:p.gone cannot be checked. Retry, then the change is saved.')
    expect(failed[0]!.retry).toBe(true)
    // the same layer once the list is in: the gone entry and the gone matching type are forbidden, each naming its entry; the live one is clean
    const ready = guardIssues(d, ctx, undefined)
    expect(ready.map((i) => [i.kind, i.field, i.entry])).toEqual([
      ['forbidden', 'enabled', 'js:p.gone'],
      ['forbidden', 'primary', 'js:p.gone'],
    ])
    // a typed plugin entry and the windows never wait for the list
    expect(guardIssues(draft({ enabled: ['top', 'plugin:x'], primary: 'plugin:x' }), { limits: LIMITS, candidates: [], candidatesState: 'error' }, undefined)).toEqual([])
  })

  it('a stored JS matching type that is not a candidate is a guard issue, named, once the candidates are ready (design.md §10 item 6)', () => {
    const issues = guardIssues(draft({ primary: 'js:p.gone' }), ctx, undefined)
    expect(issues.map((i) => i.kind)).toEqual(['forbidden'])
    expect(issues[0]!.field).toBe('primary')
    expect(issues[0]!.entry).toBe('js:p.gone')
    expect(issues[0]!.message).toBe('js:p.gone is the matching type stored on this project, but no live detector answers this name. Choose another matching type, or set the row to Inherit.')
    // unknown candidates: unresolved, never deleted
    expect(guardIssues(draft({ primary: 'js:p.gone' }), { limits: LIMITS, candidates: [], candidatesState: 'loading' }, undefined)[0]!.message).toBe('JS detectors are still loading, so js:p.gone cannot be checked yet. Changes are saved once the list is in.')
    // a candidate, a plugin type, a window: clean
    expect(guardIssues(draft({ primary: 'js:p.checkout-shapes' }), ctx, undefined)).toEqual([])
    expect(guardIssues(draft({ primary: 'plugin:x' }), ctx, undefined)).toEqual([])
  })

  it('an empty scalar choice', () => {
    expect(guardIssues(draft({ primary: '' }), ctx, undefined).map((i) => i.message)).toEqual(['Choose a matching type, or set the row to Inherit.'])
    expect(guardIssues(draft({ fallback: '' }), ctx, undefined).map((i) => i.message)).toEqual(['Choose a fallback, or set the row to Inherit.'])
  })

  it('a malformed typed entry', () => {
    const issues = guardIssues(draft({ enabled: ['plugin:Bad'] }), ctx, undefined)
    expect(issues.map((i) => i.kind)).toEqual(['malformed'])
    expect(issues[0]!.entry).toBe('plugin:Bad')
    expect(pluginTypeProblem('plugin:Bad')).toContain('lowercase')
    expect(pluginTypeProblem('plug:x')).toContain('plugin:<id>')
    expect(pluginIdProblem('')).toContain('Give the plugin type an id')
    expect(pluginIdProblem('a'.repeat(65))).toContain('64')
    expect(pluginIdProblem('-x')).toContain('starts with')
    expect(pluginIdProblem('my-plugin')).toBe('')
  })

  it('the role law: message is never a matching type, a window or a js type never suggests, a fallback is one of the four', () => {
    expect(guardIssues(draft({ primary: 'message' }), ctx, undefined)[0]!.message).toContain('message cannot be the matching type')
    expect(guardIssues(draft({ suggest: ['top'] }), ctx, undefined)[0]!.message).toContain('top cannot be a suggestion')
    expect(guardIssues(draft({ suggest: ['js:p.checkout-shapes'] }), ctx, undefined)[0]!.message).toContain('A JS detector is a matching type and never suggests')
    expect(guardIssues(draft({ fallback: 'auto' }), ctx, undefined)[0]!.message).toContain('auto is not a built-in window')
    expect(guardIssues(draft({ fallback: 'assertion_strict' }), ctx, undefined)[0]!.kind).toBe('role')
  })

  it('a body over the value cap', () => {
    const long = `plugin:${'p'.repeat(60)}`
    const many = Array.from({ length: 8 }, (_, i) => `${long}${i}`)
    const issues = guardIssues(draft({ enabled: many, suggest: many }), { limits: { ...LIMITS, valueBytesMax: 64 }, candidates: CAND }, undefined)
    expect(issues.map((i) => i.kind)).toContain('bytes')
    expect(issues.find((i) => i.kind === 'bytes')!.message).toContain('the cap is 64')
    expect(utf8Bytes('é')).toBe(2)
  })
})

describe('the notes that never block (§4.4)', () => {
  it('the async matching type that is not ticked', () => {
    const f = fields()
    const notes = guardNotes(draft({ primary: 'js:p.checkout-shapes', enabled: ['top'] }), f)
    expect(notes.map((n) => n.kind)).toEqual(['async-primary'])
    expect(notes[0]!.entry).toBe('js:p.checkout-shapes')
    expect(notes[0]!.message).toBe('js:p.checkout-shapes is not active on this project. Nothing matches under it until it is ticked under Active types.')
    expect(guardNotes(draft({ primary: 'js:p.checkout-shapes', enabled: ['top', 'js:p.checkout-shapes'] }), f)).toEqual([])
  })

  it('the inherited matching type\'s window stays active; the fallback\'s window too', () => {
    const f = fields({ primary: prov('case_top', 'space'), fallback: prov('bottom', 'space') })
    const notes = guardNotes(draft({ enabled: ['top'] }), f)
    expect(notes.map((n) => n.message)).toEqual([
      'case_top is the inherited matching type. It stays active even though it is not ticked here.',
      'bottom stays active because it is the fallback.',
    ])
    // set here (only possible with the empty list): the other wording
    const own = guardNotes(draft({ primary: 'case_top', enabled: [] }), f)
    expect(own[0]!.message).toBe('case_top is the matching type. It stays active even though it is not ticked here.')
    // Active types on Inherit: no coherence note (nothing is ticked here)
    expect(guardNotes(draft({}), f)).toEqual([])
  })

  it('the entries a refusal names', () => {
    expect(refusedEntries('enabled entry "js:p.gone" resolves to no live detector', ['js:p.gone', 'top'])).toEqual(['js:p.gone'])
    expect(refusedEntries('nothing here', ['top'])).toEqual([])
  })
})

// ── the sentence ───────────────────────────────────────────────────────

describe('the sentence (§4.3), composed from the draft', () => {
  const f = fields({ suggest: prov(['plugin:x']) })
  const view = (d: PolicyDraft, ff = f): ReturnType<typeof viewOf> => viewOf(d, ff)

  it('a builtin primary', () => {
    expect(policySentence(view(draft({ primary: 'top', suggest: ['message'] })), CAND)).toBe('Failures match by the failing line (top). When nothing attaches, the message identity proposes a merge.')
    expect(policySentence(view(draft({ primary: 'case_bottom', suggest: ['message'] })), CAND)).toContain('Failures match by the raise chain, scoped to the testcase (case_bottom).')
  })
  it('auto', () => {
    expect(policySentence(view(draft({ primary: AUTO, suggest: ['message'] })), CAND)).toBe('Broken failures match by the raise chain, failed ones by the failing line. When nothing attaches, the message identity proposes a merge.')
  })
  it('an async primary with a fallback, and without one', () => {
    const d = draft({ primary: 'js:p.checkout-shapes', fallback: 'bottom', enabled: ['top', 'bottom', 'js:p.checkout-shapes'], suggest: ['message'] })
    expect(policySentence(view(d), CAND)).toBe('Failures try Checkout shapes (js:p.checkout-shapes) first. While it is unavailable, matching falls back to the raise chain (bottom). When nothing attaches, the message identity proposes a merge.')
    const noFallback = draft({ primary: 'js:p.checkout-shapes', enabled: ['top', 'bottom', 'js:p.checkout-shapes'], suggest: ['message'] })
    expect(policySentence(view(noFallback), CAND)).toContain('matching uses the built-in fallback.')
    // never the tautology (the fix round's R-3): "falls back to" is for a window only
    expect(policySentence(view(noFallback), CAND)).not.toMatch(/falls back to the built-in fallback/)
  })
  it('both suggest clauses', () => {
    expect(policySentence(view(draft({ primary: 'top', suggest: [] })), CAND)).toContain('When nothing attaches, nothing proposes a merge.')
    expect(policySentence(view(draft({ primary: 'top', suggest: ['message', 'plugin:x'] })), CAND)).toContain('When nothing attaches, the message identity proposes a merge, then the plugin type plugin:x.')
    expect(policySentence(view(draft({ primary: 'top', suggest: ['plugin:x'] })), CAND)).toContain('When nothing attaches, the plugin type plugin:x proposes a merge.')
  })
  it('fields on Inherit take the inherited answer', () => {
    const ff = fields({ primary: prov('bottom', 'space'), suggest: prov([], 'space') })
    expect(policySentence(view(draft({}), ff), CAND)).toBe('Failures match by the raise chain (bottom). When nothing attaches, nothing proposes a merge.')
  })
})

// ── the Inherit preview's layers ───────────────────────────────────────

describe('fieldLayers: the Inherit preview is the server\'s walk', () => {
  it('nothing above: the base answers with the inherited value, the project layer last and unset', () => {
    const layers = fieldLayers('enabled', read(), draft({}), CAND)
    expect(layers.map((l) => l.plane)).toEqual(['default', 'project'])
    expect(layers[0]).toMatchObject({ set: true, display: 'top, bottom' })
    expect(layers[0]!.name).toBeUndefined()
    expect(layers[1]).toMatchObject({ plane: 'project', set: false })
  })

  it('a space layer wins under Inherit and its display is the inherited answer; every other plane keeps its raw contribution', () => {
    const r = read({
      layers: [
        { plane: 'instance', dialect: 'detection', layer: { enabled: ['top', 'bottom', 'case_top'] } },
        { plane: 'space', dialect: 'detection', layer: { enabled: ['top', 'bottom', 'js:s.shared'] } },
      ],
      fields: fields({ enabled: {
        ...prov(['top', 'bottom', 'js:s.shared'], 'space', ['top', 'bottom', 'js:s.shared'], 'space'),
        windows: prov(['top', 'bottom'], 'space'),
        async: prov(['js:s.shared'], 'space'),
      } }),
    })
    const layers = fieldLayers('enabled', r, draft({}), CAND)
    expect(layers.map((l) => l.plane)).toEqual(['default', 'global', 'space', 'project'])
    expect(layers[0]!.display).toBe('top, bottom')
    expect(layers[1]!.display).toBe('top, bottom, case_top')
    expect(layers[2]!.display).toBe('top, bottom, js:s.shared')
    expect(layers[3]!.set).toBe(false)
  })

  it('the two halves answering from different planes: the winner names both sources (never a client walk)', () => {
    const r = read({
      layers: [
        { plane: 'instance', dialect: 'detection', layer: { enabled: ['top', 'bottom', 'case_top'] } },
        { plane: 'org', dialect: 'legacy', layer: { plugin_types: ['plugin:x'] } },
      ],
      fields: fields({ enabled: {
        ...prov(['top', 'bottom', 'case_top', 'plugin:x'], 'org', ['top', 'bottom', 'case_top', 'plugin:x'], 'org'),
        windows: prov(['top', 'bottom', 'case_top'], 'instance'),
        async: prov(['plugin:x'], 'org'),
      } }),
    })
    const layers = fieldLayers('enabled', r, draft({}), CAND)
    expect(layers.map((l) => l.plane)).toEqual(['default', 'global', 'org', 'project'])
    // the instance row: its raw contribution; the org row (the nearest set): the server's inherited answer
    expect(layers[1]!.display).toBe('top, bottom, case_top')
    expect(layers[2]!.display).toBe('top, bottom, case_top, plugin:x (windows from global, JS and plugin types from the org)')
    // a client's nearest-layer walk would have read plugin:x alone
    expect(layers[2]!.display).not.toBe('plugin:x')
    expect(enabledInheritedWords(r.fields.enabled)).toBe('top, bottom, case_top, plugin:x (windows from global, JS and plugin types from the org)')
  })

  it('the deployment defaults: the base is named when the boot plane spells the field or the inherited source is boot', () => {
    const boot = read({ layers: [{ plane: 'boot', dialect: 'detection', layer: { primary: 'auto' } }], fields: fields({ primary: prov('auto', 'boot') }) })
    const layers = fieldLayers('primary', boot, draft({}), CAND)
    expect(layers[0]).toMatchObject({ plane: 'default', name: DEPLOYMENT_DEFAULTS, display: 'auto (the built-in rule over the stored types)' })
    const bySource = read({ fields: fields({ fallback: prov('bottom', 'boot') }) })
    expect(fieldLayers('fallback', bySource, draft({}), CAND)[0]!.name).toBe(DEPLOYMENT_DEFAULTS)
    expect(fieldLayers('fallback', read(), draft({}), CAND)[0]!.name).toBeUndefined()
  })

  it('a plane whose value the resolver skipped never wins: the winner is the plane the server names in inheritedSource, the skipped row keeps its contribution (design.md §10 item 7)', () => {
    const r = read({
      layers: [
        { plane: 'instance', dialect: 'detection', layer: { primary: 'top' } },
        { plane: 'org', dialect: 'detection', layer: { primary: 'message' } },
      ],
      fields: fields({ primary: prov('top', 'instance', 'top', 'instance') }),
      ignored: [{ plane: 'org', field: 'primary', reason: 'primary names a suggest-role type, field ignored' }],
    })
    const layers = fieldLayers('primary', r, draft({}), CAND)
    expect(layers.map((l) => l.plane)).toEqual(['default', 'global', 'org', 'project'])
    // the server's plane carries the inherited answer
    expect(layers[1]).toMatchObject({ plane: 'global', set: true, display: 'top (the failing line)' })
    expect(layers[1]!.skipped).toBeUndefined()
    // the org spelled a value the resolver skipped: still on screen as its contribution, marked, never a winner
    expect(layers[2]).toMatchObject({ plane: 'org', set: true, value: 'message', display: 'message (skipped)' })
    expect(layers[2]!.skipped).toBe(true)

    // the server's answer is the built-in default: the base wins and every plane that spelled the field was skipped
    const toDefault = read({
      layers: [{ plane: 'org', dialect: 'detection', layer: { primary: 'message' } }],
      fields: fields({ primary: prov('', 'default', '', 'default') }),
    })
    const l2 = fieldLayers('primary', toDefault, draft({}), CAND)
    expect(l2.map((l) => l.plane)).toEqual(['default', 'org', 'project'])
    expect(l2[0]).toMatchObject({ display: 'the signature anchor setting' })
    expect(l2[1]).toMatchObject({ set: true, skipped: true, display: 'message (skipped)' })

    // the active set: the plane that answered either half wins, never the nearest that spelled a list
    const skippedList = read({
      layers: [
        { plane: 'instance', dialect: 'detection', layer: { enabled: ['top', 'bottom'] } },
        { plane: 'org', dialect: 'detection', layer: { enabled: ['bottom'] } },
      ],
      fields: fields({ enabled: {
        ...prov(['top', 'bottom'], 'instance', ['top', 'bottom'], 'instance'),
        windows: prov(['top', 'bottom'], 'instance'),
        async: prov([], 'instance'),
      } }),
    })
    const l3 = fieldLayers('enabled', skippedList, draft({}), CAND)
    expect(l3.map((l) => [l.plane, l.skipped === true])).toEqual([['default', false], ['global', false], ['org', true], ['project', false]])
    expect(l3[1]!.display).toBe('top, bottom')
    expect(l3[2]!.display).toBe('bottom (skipped)')

    // NO fallback walk: a read that names no plane leaves every row as that plane's own contribution
    const bare = { ...read({ layers: [{ plane: 'instance', dialect: 'detection', layer: { primary: 'top' } }, { plane: 'org', dialect: 'detection', layer: { primary: 'message' } }] }) }
    bare.fields.primary = { effective: 'top', source: 'instance', inherited: 'top' } as unknown as DetectionPolicyFields['primary']
    const l4 = fieldLayers('primary', bare, draft({}), CAND)
    expect(l4.map((l) => l.display)).toEqual(['the signature anchor setting', 'top (the failing line)', 'message', undefined])
    expect(l4.map((l) => l.skipped)).toEqual([undefined, undefined, undefined, undefined])
  })

  it('the older spelling of a plane\'s contribution says so; the project layer shows the draft when set', () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'top' } } })
    const layers = fieldLayers('primary', r, draft({ primary: 'bottom' }), CAND)
    expect(layers.at(-1)).toMatchObject({ plane: 'project', set: true, display: 'bottom (the raise chain)' })
    const inheritedOnly = fieldLayers('primary', r, draft({}), CAND)
    expect(inheritedOnly.at(-1)).toMatchObject({ set: true, display: 'top (the failing line)' })
    // set to Inherit in the draft while a row is stored: the project layer reads unset
    expect(fieldLayers('primary', read({ stored: { dialect: 'detection', layer: { primary: 'top' } } }), draft({}), CAND).at(-1)!.set).toBe(true)
  })

  it('the empty list says what it means; limits default when a server sends none', () => {
    expect(valueWords('enabled', [])).toBe('the default (top and bottom, no JS or plugin types)')
    expect(valueWords('suggest', [])).toBe('nothing (no suggestion)')
    // "" is the derivation answering, in product words (never "a built-in rule from a built-in default")
    expect(valueWords('primary', '')).toBe('the signature anchor setting')
    expect(valueWords('fallback', '')).toBe('the signature anchor setting')
    expect(valueWords('fallback', 'bottom')).toBe('bottom (the raise chain)')
    expect(valueWords('primary', 'js:p.checkout-shapes', CAND)).toBe('js:p.checkout-shapes (Checkout shapes)')
    expect(limitsOf({ limits: undefined } as unknown as DetectionPolicyRead)).toEqual(LIMITS)
  })
})

// ── the older spelling and the rewrite ─────────────────────────────────

describe('the legacy layer, read-only until rewritten', () => {
  it('each knob in product words', () => {
    const lines = legacyLines(readLegacyLayer({ match_type: 'auto', plugin_types: ['plugin:x'], case_scoped: true, signature_anchor: 'bottom' }))
    expect(lines).toEqual([
      { key: 'match_type', text: 'Matching type: auto (the built-in rule over the stored types)' },
      { key: 'plugin_types', text: 'JS and plugin types: plugin:x' },
      { key: 'case_scoped', text: 'Case scoping: on' },
      { key: 'signature_anchor', text: 'Signature anchor: bottom (the raise chain)' },
    ])
    expect(legacyLines(readLegacyLayer({ plugin_types: [] }))[0]!.text).toBe('JS and plugin types: none')
  })

  it('what a rewrite drops, and what it carries', () => {
    expect(dropLine({ field: 'case_scoped', before: true, after: false, afterSource: 'boot' })).toBe('Case scoping today: on, set on this project. After the rewrite: off, from the deployment defaults.')
    expect(dropLine({ field: 'signature_anchor', before: 'bottom', after: 'top', afterSource: 'default' })).toBe('Signature anchor today: bottom (the raise chain), set on this project. After the rewrite: top (the failing line), from the built-in default.')
    expect(rewriteCarriesWords({ primary: 'auto', enabled: ['top', 'bottom', 'plugin:x'] })).toBe('the matching type auto (the built-in rule over the stored types); the active types top, bottom, plugin:x')
    expect(rewriteCarriesWords({})).toBe('nothing')
    // the minimal rewrite (design.md §3.1 at HEAD): a legacy matching type alone keeps the active types inherited, and nothing is pinned
    expect(rewriteCarriesWords({ primary: 'case_top' })).toBe('the matching type case_top (the failing line, scoped to the testcase)')
    expect(rewritePinLines([])).toEqual([])
    expect(rewritePinLines(undefined)).toEqual([])
  })

  it('the pin is named fully (design.md §10 item 5): what is inherited today and from where, and what will be set here', () => {
    expect(rewritePinLines([{ field: 'enabled', before: ['top', 'bottom'], after: ['top', 'bottom', 'plugin:x'], beforeSource: 'instance' }])).toEqual([
      'This project stops inheriting its active types.',
      'Today it inherits top, bottom from global.',
      'After the rewrite this project sets top, bottom, plugin:x itself.',
    ])
    expect(rewritePinLines([{ field: 'enabled', before: [], after: [], beforeSource: 'boot' }])).toEqual([
      'This project stops inheriting its active types.',
      'Today it inherits the default (top and bottom, no JS or plugin types) from the deployment defaults.',
      'After the rewrite this project sets the default (top and bottom, no JS or plugin types) itself.',
    ])
  })
})

// ── the small laws ─────────────────────────────────────────────────────

describe('the handoff on Inherit (design.md §10 item 1)', () => {
  const inherited = fields({ enabled: {
    ...prov(['top', 'bottom', 'js:p.checkout-shapes'], 'space', ['top', 'bottom', 'js:p.checkout-shapes'], 'space'),
    windows: prov(['top', 'bottom'], 'space'),
    async: prov(['js:p.checkout-shapes'], 'space'),
  } })
  it('the focused type is not ticked because this project inherits its active types; the row is the user\'s to set', () => {
    expect(focusOnInheritWords('js:p.checkout-shapes', fields(), true)).toBe('js:p.checkout-shapes is not ticked. This project inherits its active types. Set this row to Manual to tick it.')
    expect(focusOnInheritWords('case_top', fields(), true)).toBe('case_top is not ticked. This project inherits its active types. Set this row to Manual to tick it.')
  })
  it('a type that is active through inheritance says so, with the plane; a viewer is told the state, never to set the row', () => {
    expect(focusOnInheritWords('js:p.checkout-shapes', inherited, true)).toBe('js:p.checkout-shapes is not ticked here. It is active through inheritance: this project inherits its active types from the space. Set this row to Manual to tick it here.')
    expect(focusOnInheritWords('top', inherited, true)).toBe('top is not ticked here. It is active through inheritance: this project inherits its active types from the space. Set this row to Manual to tick it here.')
    expect(focusOnInheritWords('js:p.checkout-shapes', fields(), false)).toBe('js:p.checkout-shapes is not ticked. This project inherits its active types.')
    expect(focusOnInheritWords('js:p.checkout-shapes', inherited, false)).toBe('js:p.checkout-shapes is not ticked here. It is active through inheritance: this project inherits its active types from the space.')
  })
  it('which focused types get a row: the windows and a typed plugin type always, a JS type once a live detector declares it', () => {
    expect(hasActiveTypeRow('case_top', [])).toBe(true)
    expect(hasActiveTypeRow('plugin:x', [])).toBe(true)
    expect(hasActiveTypeRow('js:p.checkout-shapes', CAND)).toBe(true)
    expect(hasActiveTypeRow('js:p.gone', CAND)).toBe(false)
    expect(hasActiveTypeRow(AUTO, CAND)).toBe(false)
  })
})

describe('Stop overriding with a carried map (design.md §10 item 3)', () => {
  it('the confirmation names the per-detector settings it drops, and the way to keep them', () => {
    expect(COPY.stopDialogLead).toBe('This project stops setting a detection policy of its own and inherits the one from the planes above.')
    expect(COPY.stopDropsMap(2, 'fingerprint, message')).toBe("This also drops this project's per-detector settings: 2 entries (fingerprint, message). To keep them and inherit everything else, cancel and set the rows to Inherit instead.")
    expect(COPY.stopDropsMap(1, 'fingerprint')).toBe("This also drops this project's per-detector settings: 1 entry (fingerprint). To keep them and inherit everything else, cancel and set the rows to Inherit instead.")
    expect(COPY.stopDropsMap(0, '')).toBe('This project sets an empty per-detector settings map today, which replaces the planes above. Stopping overriding lets theirs apply again.')
    expect(COPY.rewriteMaintainer).toBe('A maintainer can rewrite this.')
  })
})

describe('the vocabulary', () => {
  it('the five windows, the four fallbacks, the selector windows', () => {
    expect(BUILTIN_WINDOWS).toEqual(['top', 'bottom', 'case_top', 'case_bottom', 'assertion_strict'])
    expect(FALLBACK_WINDOWS).toEqual(['top', 'bottom', 'case_top', 'case_bottom'])
    expect(selectorWindows(AUTO)).toEqual(['top', 'bottom'])
    expect(selectorWindows('assertion_strict')).toEqual(['assertion_strict'])
    expect(selectorWindows('js:p.x')).toEqual([])
    expect(selectorWindows('')).toEqual([])
  })
  it('a well-formed type (the focus grammar)', () => {
    for (const t of ['top', 'assertion_strict', AUTO, 'message', 'plugin:my-plugin', 'js:g.a', 'js:s.a', 'js:p.checkout-shapes']) expect(isWellFormedType(t), t).toBe(true)
    for (const t of ['', 'DET-2S4RW67', 'det_01', 'js:x.a', 'js:p.A', 'plugin:', 'plugin:-a', 'auto:', 'top&x']) expect(isWellFormedType(t), t).toBe(false)
  })
  it('confidence and warning come from the vocabulary, the js family from its adapter', () => {
    const vocab = read().vocabulary.types
    expect(declaredConfidence('message', vocab, { confidence: 'high' })).toBe('medium')
    expect(declaredConfidence('js:p.checkout-shapes', vocab, { confidence: 'high' })).toBe('high')
    expect(declaredConfidence('plugin:x', vocab, { confidence: 'high' })).toBe('')
    expect(typeWarning('assertion_strict', vocab)).toBe('Line numbers and literal values split groups.')
    expect(typeWarning('top', vocab)).toBe('')
  })
  it('the typed plugin entries the draft spells', () => {
    expect(pluginEntriesOf(draft({ enabled: ['plugin:b'], primary: 'plugin:a', suggest: ['plugin:b', 'message'] }))).toEqual(['plugin:b', 'plugin:a'])
  })
  it('every string the module can show passes the product-words law (no em dash, no generation, no tier jargon, sentence case)', () => {
    // labels and sentences: sentence case, no em dash, no jargon
    const strings: string[] = []
    // fact values (a type name in the mono face leads): the jargon law only
    const facts: string[] = []
    // the plugin id placeholder (an example id) is a fact. The quiet
    // "unsaved changes" note left with the Save button (add-ui-page-anatomy
    // task 4.F, design 10: the owner's "Autosave"): the form has no pending
    // state, so COPY carries no such key and nothing replaces it
    for (const v of Object.values(COPY)) if (typeof v !== 'function' && v !== COPY.pluginIdPlaceholder && v !== COPY.confidenceUndeclared) strings.push(v)
    strings.push(COPY.carried(2), COPY.carried(1), COPY.stopDropsMap(2, 'fingerprint, message'), COPY.stopDropsMap(0, ''))
    // the parentheticals (an option's or a row's words, a sentence part) are facts: the jargon law only
    const parts: string[] = [WORDS.checking, WORDS.unchecked, WORDS.orphanOption, COPY.focusInheritSet, COPY.focusInheritedSet, WORDS.skippedWord]
    facts.push(COPY.confidence('high'), COPY.confidenceUndeclared, COPY.pluginIdPlaceholder, ...parts)
    // the pending-state grammar is gone from the module's copy, by name
    expect(COPY).not.toHaveProperty('unsaved')
    expect(COPY).not.toHaveProperty('discard')
    expect(COPY).not.toHaveProperty('saved')
    expect(COPY).not.toHaveProperty('save')
    expect(COPY).not.toHaveProperty('saving')
    for (const w of BUILTIN_WINDOWS) facts.push(valueWords('primary', w), valueWords('fallback', w))
    const views: PolicyDraft[] = [
      draft({ primary: 'top', suggest: ['message'] }),
      draft({ primary: AUTO, suggest: [] }),
      draft({ primary: 'js:p.checkout-shapes', fallback: 'bottom', suggest: ['message', 'plugin:x'] }),
      draft({ primary: 'js:p.checkout-shapes', suggest: ['plugin:x'] }),
      draft({ suggest: ['message', 'plugin:x', 'plugin:y'] }),
      draft({}),
    ]
    for (const d of views) strings.push(policySentence(viewOf(d, fields()), CAND))
    for (const i of guardIssues(draft({ enabled: ['top', 'top', 'js:p.gone', 'plugin:Bad'], primary: 'message', fallback: 'auto', suggest: ['top'] }), { limits: { ...LIMITS, asyncMax: 1 }, candidates: CAND }, undefined)) strings.push(i.message)
    for (const n of guardNotes(draft({ primary: 'case_top', enabled: [] }), fields({ fallback: prov('bottom') }))) strings.push(n.message)
    for (const l of legacyLines(readLegacyLayer({ match_type: 'auto', plugin_types: [], case_scoped: true, signature_anchor: AUTO }))) strings.push(l.text)
    for (const bad of ['', 'a'.repeat(65), '-x', 'Bad']) strings.push(pluginIdProblem(bad))
    for (const d of [{ field: 'case_scoped', before: true, after: false, afterSource: 'boot' }, { field: 'signature_anchor', before: '', after: 'auto', afterSource: 'default' }] as const) strings.push(dropLine(d))
    for (const l of rewritePinLines([{ field: 'enabled', before: [], after: ['plugin:x'], beforeSource: 'instance' }])) strings.push(l)
    const guardCtx = { limits: LIMITS, candidates: CAND }
    const unresolved = [...guardIssues(draft({ enabled: ['js:p.gone'], primary: 'js:p.gone' }), { ...guardCtx, candidates: [], candidatesState: 'error' }, undefined), ...guardIssues(draft({ primary: 'js:p.gone' }), guardCtx, undefined)]
    for (const i of unresolved) strings.push(i.message)
    strings.push(focusOnInheritWords('case_top', fields(), true), focusOnInheritWords('top', fields({ enabled: { ...prov(['top'], 'space'), windows: prov(['top'], 'space'), async: prov([], 'space') } }), false))
    for (const s of strings) {
      expect(s, s).not.toContain('—')
      expect(s, s).not.toMatch(/tier-0/i)
      expect(s, s).not.toMatch(/\bgenerations?\b/i)
      expect(s.length, s).toBeGreaterThan(0)
      // a sentence may open with a type token (the mono face: "js:p.x is
      // not active on this project", the design's own §4.3 wording)
      const typeLed = /^(?:js:|plugin:|(?:top|bottom|case_top|case_bottom|assertion_strict|auto|message)\b)/.test(s)
      if (!typeLed) expect(s[0], s).toBe(s[0]!.toUpperCase())
    }
    for (const s of facts) {
      expect(s, s).not.toContain('—')
      expect(s, s).not.toMatch(/tier-0/i)
      expect(s, s).not.toMatch(/\bgenerations?\b/i)
    }
  })
})

describe('a read that names no plane (an older server)', () => {
  it('planeWord(undefined) says nothing, and no "from ..." clause is built from it', () => {
    expect(planeWord(undefined)).toBe('')
    expect(fromPlane(undefined)).toBe('')
    expect(fromPlane('org')).toBe(' from the org')
    const half = { inherited: ['top'], inheritedSource: undefined } as never
    expect(enabledInheritedWords({ inherited: ['top'], windows: half, async: { inherited: [], inheritedSource: 'org' } } as never)).toContain('windows, JS and plugin types from the org')
  })
})
