/**
 * ONE LOADING LINE (openspec fix-loading-states, U5; ruling R8; and
 * openspec fix-aria-busy-loading-lines: the attribute reaches every line).
 *
 * Every Vue template under src is parsed by Vue's own compiler and read for
 * its loading lines: the text an element draws, and every string its
 * interpolations choose from. A line that ends with the ellipsis starts with
 * a capital, and no element that draws one draws a live dot: the dot says
 * live, and a part that waits is not live. What the scan lets through is
 * named below, each with its reason.
 *
 * THE ATTRIBUTE (the requirement "A loading line reads as one sentence"): a
 * loading line is on an element with `aria-busy` or under one that waits for
 * the same part, and busy only while it waits. Three pins hold it:
 *   - the scan: every element that draws a line ending in "…", its own or a
 *     literal it chooses, is busy or under a busy element; what is not a
 *     loading line is skipped by rule or allowed by name, each with its
 *     reason;
 *   - the lines a template draws from a script's words (the scan cannot read
 *     them), and the one with no ellipsis: pinned by file and expression;
 *   - the five BOUND lines, whose element outlives the wait to show an answer
 *     or a failure: mounted with their read pending, then failed.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join, relative } from 'node:path'
import { parse } from 'vue/compiler-sfc'

const SRC = join(import.meta.dirname, '..', 'src')

/** the node types of @vue/compiler-core's parsed template */
const ELEMENT = 1
const TEXT = 2
const INTERPOLATION = 5
/** the prop types: ATTRIBUTE (`name="value"`) and DIRECTIVE (`v-` and its shorthands) */
const ATTRIBUTE = 6
const DIRECTIVE = 7

interface Prop {
  type: number
  /** an attribute's name; a directive's name without `v-` ("bind", "if") */
  name: string
  value?: { content: string }
  /** a directive's argument (`aria-busy` in `:aria-busy`) and its expression */
  arg?: { content: string }
  exp?: { content: string }
}

interface Node {
  type: number
  tag?: string
  content?: string | { content: string }
  children?: Node[]
  props?: Prop[]
  loc: { start: { line: number } }
}

const files = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? files(join(dir, e.name)) : e.name.endsWith('.vue') ? [join(dir, e.name)] : [],
  )

function templateOf(path: string): Node[] {
  const { descriptor } = parse(readFileSync(path, 'utf8'), { filename: path })
  return ((descriptor.template?.ast as unknown as Node | undefined)?.children ?? []) as Node[]
}

/** every element of a template, with the elements above it */
function* elements(nodes: Node[], above: Node[] = []): Generator<{ el: Node; above: Node[] }> {
  for (const n of nodes) {
    if (n.type !== ELEMENT) continue
    yield { el: n, above }
    yield* elements(n.children ?? [], [...above, n])
  }
}

const literals = (code: string): string[] =>
  [...code.matchAll(/'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`((?:[^`\\]|\\.)*)`/g)].map((m) => m[1] ?? m[2] ?? m[3] ?? '')

/** the line an element draws itself: its text, an interpolation as {} */
const lineOf = (el: Node): string =>
  (el.children ?? [])
    .map((c) => (c.type === TEXT ? (c.content as string) : c.type === INTERPOLATION ? '{}' : ''))
    .join('')
    .replace(/\s+/g, ' ')
    .trim()

/** the strings an element's own interpolations choose from */
const chosenBy = (el: Node): string[] =>
  (el.children ?? []).flatMap((c) => (c.type === INTERPOLATION ? literals((c.content as { content: string }).content) : []))

const ellipsis = /(…|\.\.\.)$/

/** what may start in lower case: each a named reason */
const LOWER_ALLOWED: RegExp[] = [
  /** the progress of a list's walk, in its count line or under its rows */
  /^loading \{\} of \{\} (runs|cases)…$/,
  /** a button's word while its own action runs: nothing is being read */
  /^(creating|saving)…$/,
  /** the filter's menu item that adds the typed value: a verb, not a wait */
  /^add “\{\}”…$/,
]

const lowerCased = (line: string): boolean =>
  /^[a-z]/.test(line) && (ellipsis.test(line) || /^(loading|resolving|gathering|pairing|deriving|suggesting|rendering)\b/.test(line)) && !LOWER_ALLOWED.some((a) => a.test(line))

const isDot = (n: Node): boolean =>
  n.type === ELEMENT &&
  (n.tag === 'TorLiveDot' || !!n.props?.some((p) => p.name === 'class' && /(^|\s)tor-live-dot(\s|$)/.test(p.value?.content ?? '')))

/** does the element or anything inside it draw a line that ends in "…" */
const waitsInside = (el: Node): boolean =>
  ellipsis.test(lineOf(el)) || chosenBy(el).some((s) => ellipsis.test(s)) || (el.children ?? []).some((c) => c.type === ELEMENT && waitsInside(c))

// ── the attribute ────────────────────────────────────────────────────────

/** busy: a static `aria-busy="true"` or a bound one; `aria-busy="false"` is not */
const isBusy = (el: Node): boolean =>
  !!el.props?.some((p) =>
    p.type === ATTRIBUTE
      ? p.name === 'aria-busy' && p.value?.content === 'true'
      : p.type === DIRECTIVE && p.name === 'bind' && p.arg?.content === 'aria-busy',
  )

/** hidden from assistive technology by a static `aria-hidden="true"` */
const isHidden = (el: Node): boolean =>
  !!el.props?.some((p) => p.type === ATTRIBUTE && p.name === 'aria-hidden' && p.value?.content === 'true')

const isButton = (el: Node): boolean => el.tag === 'button'

/** the lines an element draws that end in "…": its own, and the ones it chooses */
const waitingLines = (el: Node): string[] => [lineOf(el), ...chosenBy(el)].filter((l) => ellipsis.test(l))

/** allowed by name (the requirement's "These are not loading lines"), each with its reason */
const ALLOWED: Array<{ file: string; line?: RegExp; reason: string }> = [
  { file: 'components/preferences/MyTokens.vue', line: /^\{\}…$/, reason: 'the mark of a shortened text: a token prefix' },
  { file: 'views/ProjectHomeRedirect.vue', reason: 'a redirect that reads nothing' },
  { file: 'views/CompareEntryView.vue', reason: 'a redirect that reads nothing' },
]

const scan = () => {
  const lower: string[] = []
  const dotted: string[] = []
  /** a loading line on no busy element, as `file:line the line` */
  const bare: string[] = []
  /** the allowances a template still draws under */
  const allowed: string[] = []
  for (const path of files(SRC)) {
    const at = relative(SRC, path)
    for (const { el, above } of elements(templateOf(path))) {
      const where = `${at}:${el.loc.start.line}`
      for (const line of [lineOf(el), ...chosenBy(el)]) {
        if (lowerCased(line)) lower.push(`${where} ${line}`)
      }
      if ((el.children ?? []).some(isDot) && waitsInside(el)) dotted.push(where)
      const lines = waitingLines(el)
      if (lines.length === 0) continue
      const chain = [el, ...above]
      const allowance = ALLOWED.find((a) => {
        const shape = a.line
        return a.file === at && (!shape || lines.some((l) => shape.test(l)))
      })
      if (allowance) allowed.push(allowance.file)
      // not a loading line: hidden from assistive technology, or a button's
      // word for its own action (one that loads more of a list is a line)
      const skipped = allowance || chain.some(isHidden) || (chain.some(isButton) && !lines.some((l) => /^Loading/.test(l)))
      if (!skipped && !chain.some(isBusy)) bare.push(`${where} ${lines.join(' | ')}`)
    }
  }
  return { lower, dotted, bare, allowed }
}

/** the lines a template draws from a script's words, and the one with no
 *  ellipsis: the scan cannot read them; each is pinned by its file and the
 *  expression (or sentence) it draws */
const DRAWN: Array<[string, string]> = [
  ['components/settings/DetectionPolicyActiveTypes.vue', 'COPY.candidatesLoading'],
  ['components/settings/DetectionPolicyActiveTypes.vue', 'row.words'],
  ['components/settings/DetectionPolicyChain.vue', 'primaryPluginChecking'],
  ['components/settings/DetectionPolicyInheritedPlugins.vue', 'r.note'],
  ['components/settings/DetectionPolicyForm.vue', 'customsFacts'],
  ['components/settings/VirtualProjectsSection.vue', 'Loading projects: the space picker and member list unlock when they land.'],
]

/** does the element draw `by`: its text, an interpolation, or a bound prop's expression */
const draws = (el: Node, by: string): boolean =>
  lineOf(el) === by ||
  (el.children ?? []).some((c) => c.type === INTERPOLATION && (c.content as { content: string }).content.trim() === by) ||
  !!el.props?.some((p) => p.type === DIRECTIVE && p.name === 'bind' && p.exp?.content.trim() === by)

/** the lines fix-loading-states swept, each as its file draws it */
const SWEPT: Array<[string, string]> = [
  ['components/defects/DefectCasesSection.vue', 'Loading cases…'],
  ['components/defects/IssueComposer.vue', 'Loading the sections…'],
  ['components/defects/IssueComposer.vue', 'Rendering the preview…'],
  ['components/defects/RegistryLane.vue', 'Loading linked cases…'],
  ['components/defects/compare/DefectComparePicker.vue', "Loading the defect's runs…"],
  ['components/defects/runs/RunsRow.vue', 'Loading the failure text…'],
  ['components/defects/runs/RunsSurface.vue', 'Loading test runs…'],
  ['components/defects/tabs/ActivityTab.vue', 'Loading the triage log…'],
  ['components/defects/tabs/OverviewTab.vue', 'Loading the latest failure…'],
  ['components/defects/tabs/OverviewTab.vue', 'Loading the run timeline…'],
  ['components/defects/tabs/OverviewTab.vue', 'Loading the occurrences…'],
  ['components/filter/TorFilterValueStep.vue', 'Suggesting values…'],
  ['components/dashboards/WidgetRenderer.vue', 'Loading the widget…'],
  ['components/report/ReportViewer.vue', 'Loading report…'],
  ['components/report/RunGlobalsFold.vue', 'Loading the full body…'],
  ['components/report/compare/AttachmentPairView.vue', 'Loading screenshots…'],
  ['components/report/compare/AttachmentPairView.vue', 'Loading text…'],
  ['components/report/compare/ChangeList.vue', 'Loading more…'],
  ['components/report/compare/PairDiffPane.vue', 'Loading both sides…'],
  ['components/runs/TestRunGroupedList.vue', 'Loading runs…'],
  ['views/CompareModeView.vue', "Loading the test's attempts…"],
  ['views/CompareModeView.vue', 'Loading parameter variants…'],
  ['views/CompareModeView.vue', 'Gathering the case runs…'],
  ['views/CompareResultsView.vue', 'Loading both result docs…'],
  ['views/ReportCompareView.vue', 'Loading the results…'],
  ['views/ReportCompareView.vue', 'Resolving the result…'],
  ['views/ReportExternalView.vue', 'Loading result…'],
  ['views/TestRunCompareView.vue', 'Loading more pages…'],
]

describe('one loading line (U5)', () => {
  it('no loading line in a template starts in lower case', () => {
    expect(scan().lower).toEqual([])
  })

  it('no element that draws a loading line draws a live dot', () => {
    expect(scan().dotted).toEqual([])
  })

  it.each(SWEPT)('%s draws "%s" on a busy element', (file, sentence) => {
    const drawing = [...elements(templateOf(join(SRC, file)))].filter(
      ({ el }) => lineOf(el) === sentence || chosenBy(el).includes(sentence),
    )
    expect(drawing.length, 'the sentence is drawn').toBeGreaterThan(0)
    for (const { el, above } of drawing) {
      expect([el, ...above].some(isBusy), `line ${el.loc.start.line} stands on a busy element`).toBe(true)
    }
  })
})

describe('the attribute on every loading line (fix-aria-busy-loading-lines)', () => {
  it('every template element that draws a line ending in "…" is busy or under a busy element', () => {
    expect(scan().bare).toEqual([])
  })

  it('every allowance still names a line the templates draw', () => {
    expect([...new Set(scan().allowed)].sort()).toEqual(ALLOWED.map((a) => a.file).sort())
  })

  it.each(DRAWN)('%s draws %s on a busy element', (file, by) => {
    const drawing = [...elements(templateOf(join(SRC, file)))].filter(({ el }) => draws(el, by))
    expect(drawing.length, 'the expression is drawn once').toBe(1)
    for (const { el, above } of drawing) {
      expect([el, ...above].some(isBusy), `line ${el.loc.start.line} stands on a busy element`).toBe(true)
    }
  })
})

// ── the five bound lines: mounted, their read pending, then failed ───────
//
// A bound line's element outlives the wait to show an answer or a failure,
// so a static attribute would stay busy for good. Each is busy while its read
// is pending and not busy once the read has failed. In
// DetectionPolicyActiveTypes the span draws every row's words, the settled
// ones too: a built-in window's row is not busy while the read is pending.

const reads = vi.hoisted(() => ({ get: vi.fn(), candidates: vi.fn(), api: vi.fn() }))
vi.mock('@/api/detectionPolicy', () => ({ getDetectionPolicy: reads.get, listPolicyCandidates: reads.candidates }))
vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), api: (...a: unknown[]) => reads.api(...a) }))

const { flushPromises, mount } = await import('@vue/test-utils')
type VueWrapper = import('@vue/test-utils').VueWrapper
const { createMemoryHistory, createRouter } = await import('vue-router')
const { createPinia, setActivePinia } = await import('pinia')
const { BUILTIN_WINDOWS } = await import('@/components/settings/detectionPolicy')
const { useAuthStore } = await import('@/stores/auth')
const { default: DetectionPolicyActiveTypes } = await import('@/components/settings/DetectionPolicyActiveTypes.vue')
const { default: DetectionPolicyChain } = await import('@/components/settings/DetectionPolicyChain.vue')
const { default: DetectionPolicyInheritedPlugins } = await import('@/components/settings/DetectionPolicyInheritedPlugins.vue')
const { default: DetectionPolicyForm } = await import('@/components/settings/DetectionPolicyForm.vue')
const { default: VirtualProjectsSection } = await import('@/components/settings/VirtualProjectsSection.vue')

type CandidatesState = 'loading' | 'error' | 'ready'
type Read = import('@/api/types').DetectionPolicyRead
type Profile = import('@/api/types').MeProfile

const MAINTAINER: Profile = { kind: 'anonymous', id: 'anonymous', name: 'anonymous', scopes: ['*'], projects: [] }
const prov = <T>(effective: T) => ({ effective, source: 'default' as const, inherited: effective, inheritedSource: 'default' as const })
/** an effective read with nothing stored: every field on Inherit */
const READ: Read = {
  plane: 'project',
  fields: {
    case_scoped: prov(false),
    signature_anchor: prov('top'),
    primary: prov(''),
    fallback: prov(''),
    suggest: prov(['message']),
    enabled: { ...prov(['top', 'bottom']), windows: prov(['top', 'bottom']), async: prov([] as string[]) },
    detectors: prov({} as Record<string, unknown>),
  },
  layers: [],
  ignored: [],
  vocabulary: {
    types: [
      { name: 'top', role: 'primary', confidence: 'high', strictness: 'window' },
      { name: 'message', role: 'suggest', confidence: 'medium', strictness: 'message' },
    ],
    fallbacks: ['top', 'bottom', 'case_top', 'case_bottom'],
    jsFamily: { role: 'primary', confidence: 'high' },
  },
  limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 },
  rewrite: null,
}

let w: VueWrapper | null = null
let pinia: ReturnType<typeof createPinia> | null = null

async function testRouter(): Promise<ReturnType<typeof createRouter>> {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/settings', name: 'settings', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/defects', name: 'defects', component: { template: '<div />' } },
    ],
  })
  await router.push('/settings?section=detection-policy&scope=project&project=checkout')
  await router.isReady()
  return router
}

const exists = (sel: string): boolean => document.body.querySelector(sel) !== null
const line = (sel: string): Element => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return el
}
const text = (sel: string): string => line(sel).textContent?.trim() ?? ''
/** the element's `aria-busy`: 'true' while it waits, null once it does not */
const busy = (sel: string): string | null => line(sel).getAttribute('aria-busy')
/** a read that stays pending until the test fails it */
const pending = (): { promise: Promise<unknown>; fail: (e: unknown) => void } => {
  let fail!: (e: unknown) => void
  const promise = new Promise((_, reject) => {
    fail = reject
  })
  return { promise, fail }
}

beforeEach(() => {
  document.body.dataset.theme = 'light'
  reads.get.mockReset()
  reads.candidates.mockReset()
  reads.api.mockReset()
})
afterEach(() => {
  w?.unmount()
  w = null
  pinia = null
  document.body.innerHTML = ''
})

describe('the five bound lines: busy while their read is pending, not busy once it has failed', () => {
  describe('DetectionPolicyActiveTypes: the row that says it is being checked (the candidates read)', () => {
    const words = (type: string): string => `[data-testid="detection-policy-type-${type}"] .dp-words`
    async function mountTypes(candidatesState: CandidatesState): Promise<void> {
      w = mount(DetectionPolicyActiveTypes, {
        props: { modelValue: ['top', 'js:p.gone'], candidates: [], candidatesState, runtime: true, limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 } },
        attachTo: document.body,
        global: { plugins: [await testRouter()] },
      })
      await flushPromises()
    }

    it('busy while the read is pending', async () => {
      await mountTypes('loading')
      expect(text(words('js:p.gone'))).toBe('Stored on this project. Checking whether a live detector still answers this name…')
      expect(busy(words('js:p.gone'))).toBe('true')
    })

    it("a built-in window's row is not busy while the read is pending", async () => {
      await mountTypes('loading')
      const window = BUILTIN_WINDOWS[0]
      expect(line(words(window)).textContent?.trim()).not.toBe('')
      expect(busy(words(window))).toBeNull()
    })

    it('not busy once the read has failed', async () => {
      await mountTypes('error')
      expect(text(words('js:p.gone'))).toBe('Stored on this project, but it could not be checked: JS detectors and plugin types could not be loaded.')
      expect(busy(words('js:p.gone'))).toBeNull()
    })
  })

  describe('DetectionPolicyChain: the matching type being checked', () => {
    const sel = '[data-testid="detection-policy-primary-plugin"]'
    async function mountChain(candidatesState: CandidatesState): Promise<void> {
      w = mount(DetectionPolicyChain, {
        props: {
          draft: { enabled: undefined, primary: 'plugin:there', fallback: undefined, suggest: undefined },
          layers: { primary: [], fallback: [], suggest: [] },
          view: { enabled: ['top', 'bottom'], primary: 'top', fallback: '', suggest: ['message'] },
          candidates: [],
          pluginEntries: [],
          plugins: [],
          vocabulary: [],
          jsFamilyConfidence: '',
          canEdit: true,
          notes: [],
          candidatesState,
        },
        attachTo: document.body,
        global: { stubs: { transition: false, 'transition-group': false } },
      })
      await flushPromises()
    }

    it('busy while the read is pending', async () => {
      await mountChain('loading')
      expect(text(sel)).toBe('Checking whether a plugin registers this type…')
      expect(busy(sel)).toBe('true')
    })

    it('not busy once the read has failed', async () => {
      await mountChain('error')
      expect(text(sel)).toBe('Could not be checked: plugin types could not be loaded.')
      expect(busy(sel)).toBeNull()
    })
  })

  describe('DetectionPolicyInheritedPlugins: the inherited plugin type being checked', () => {
    const sel = '[data-testid="detection-policy-inherited-note-plugin:gone"]'
    async function mountInherited(candidatesState: CandidatesState): Promise<void> {
      w = mount(DetectionPolicyInheritedPlugins, {
        props: { part: 'notes', types: ['plugin:gone'], context: 'active', plugins: [], candidatesState },
        attachTo: document.body,
      })
      await flushPromises()
    }

    it('busy while the read is pending', async () => {
      await mountInherited('loading')
      expect(text(sel)).toBe('Checking whether a plugin registers this type…')
      expect(busy(sel)).toBe('true')
    })

    it('not busy once the read has failed', async () => {
      await mountInherited('error')
      expect(text(sel)).toBe('Could not be checked: plugin types could not be loaded.')
      expect(busy(sel)).toBeNull()
    })
  })

  describe('DetectionPolicyForm: the tier-0 facts', () => {
    const sel = '[data-testid="detection-policy-tier0-facts"]'
    let read: ReturnType<typeof pending>
    async function mountForm(): Promise<void> {
      pinia = createPinia()
      setActivePinia(pinia)
      useAuthStore(pinia).profile = MAINTAINER
      reads.api.mockResolvedValue({})
      reads.get.mockResolvedValue(READ)
      read = pending()
      reads.candidates.mockReturnValue(read.promise)
      w = mount(DetectionPolicyForm, { props: { project: 'checkout' }, attachTo: document.body, global: { plugins: [await testRouter(), pinia] } })
      // the form is mounted and its own read has settled (the skeleton is gone); the candidates read stays pending
      await vi.waitFor(() => expect(exists('[data-testid="detection-policy-form"]') && !exists('[data-testid="detection-policy-form"] .skel')).toBe(true), { timeout: 5000, interval: 20 })
      await flushPromises()
    }

    it('busy while the candidates read is pending', async () => {
      await mountForm()
      expect(text(sel)).toBe('Loading…')
      expect(busy(sel)).toBe('true')
    })

    it('not busy once the candidates read has failed', async () => {
      await mountForm()
      read.fail(new Error('Testorama is unreachable.'))
      await flushPromises()
      expect(text(sel)).toBe('The count could not be loaded.')
      expect(busy(sel)).toBeNull()
    })
  })

  describe('VirtualProjectsSection: the projects list under Virtual projects', () => {
    const sel = '[data-testid="vp-projects-loading"]'
    const SENTENCE = 'Loading projects: the space picker and member list unlock when they land.'
    let read: ReturnType<typeof pending>
    async function mountSection(): Promise<void> {
      pinia = createPinia()
      setActivePinia(pinia)
      read = pending()
      reads.api.mockImplementation((path: string) => (path === '/api/v1/projects' ? read.promise : Promise.resolve({ data: [] })))
      w = mount(VirtualProjectsSection, { attachTo: document.body, global: { plugins: [pinia, await testRouter()] } })
      await flushPromises()
    }

    it('busy while the projects read is pending', async () => {
      await mountSection()
      expect(text(sel)).toBe(SENTENCE)
      expect(busy(sel)).toBe('true')
    })

    it('not busy once the projects read has failed, the line still standing', async () => {
      await mountSection()
      read.fail(new Error('Testorama is unreachable.'))
      await flushPromises()
      expect(exists(sel)).toBe(true)
      expect(text(sel)).toBe(SENTENCE)
      expect(busy(sel)).toBeNull()
    })
  })
})
