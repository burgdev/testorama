/**
 * The parity pins of openspec unify-defects-runs-anatomy, wave 1 (the
 * desktop parity): design 8's P2, P3, P5 (its static clause), P8, P9,
 * P11 and P12, each with the scenario it pins, and the mutants of
 * design 8 run red once beside them (the lane's evidence logs under
 * $HOME/.tmp-ci/udra-logs/).
 *
 * jsdom cannot lay out: the geometry clauses (a title inside its own
 * table row, a hit box, a text run under 12px) ride the Playwright
 * journey `defectsParity.e2e.ts`; here a mounted DOM pins structure
 * and behaviour, and a source scan pins the rules jsdom never computes.
 *
 * The mount is defectsPolish's (the view, a pinia, a RouterLink stub,
 * the four feeds mocked through the one api mock).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

/** the route the mocked useRoute answers: a test sets `routeQuery`
 *  before the mount (the URL-bound keys: group_by, status) */
let routeQuery: Record<string, string> = {}
const vueRouterMock = vi.hoisted(() => ({ push: vi.fn(), replace: vi.fn() }))
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, get query() { return routeQuery }, name: 'defects' }),
    useRouter: () => ({ push: vueRouterMock.push, replace: vueRouterMock.replace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import DefectView from '@/components/defects/DefectView.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { parse } from 'vue/compiler-sfc'
import ts from 'typescript'

/** the template AST's node shape this walk reads (compiler-core's own
 *  types sit behind vue's re-export, which names none of them) */
interface AstNode {
  type: number
  props: { type: number; name: string; value?: { content: string }; exp?: unknown; arg?: { content?: string } }[]
  content: string | { type?: number; children?: AstNode[] }
  branches?: AstNode[]
  children?: AstNode[]
}

/** compiler-core's node types (a const enum the runtime bundle erases) */
const N = { ELEMENT: 1, TEXT: 2, COMPOUND_EXPRESSION: 8, IF: 9, FOR: 11, TEXT_CALL: 12, ATTRIBUTE: 6, DIRECTIVE: 7 } as const
import { useLiveStore } from '@/stores/live'
import { defectsSearchGrammar } from '@/components/defects/registryRows'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'
import type { RegistryChip, UnifiedRow } from '@/components/defects/registryRows'

const WEB = join(import.meta.dirname, '..')
const SRC = join(WEB, 'src')
const src = (p: string) => readFileSync(join(SRC, p), 'utf8')
const now = Date.now()

// --- the source readers: a rule's selectors and body, comments stripped --

function noComments(css: string): string {
  return css.replace(/\/\*[\s\S]*?\*\//g, '')
}
function styleOf(vue: string): string {
  const blocks = [...vue.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!)
  return noComments(blocks.join('\n'))
}
/** the template block of an SFC (the LAST closing tag: slot templates nest) */
function templateOf(vue: string): string {
  return vue.slice(vue.indexOf('<template>'), vue.lastIndexOf('</template>'))
}
/** every top-level rule as { selector, body } (media walls flattened:
 *  the prelude rides in front of the selector, `@media (...) .x`) */
function rules(css: string): { selector: string; body: string }[] {
  const out: { selector: string; body: string }[] = []
  const walk = (text: string, prelude: string): void => {
    let i = 0
    while (i < text.length) {
      const open = text.indexOf('{', i)
      if (open === -1) break
      const selector = text.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < text.length && depth > 0) {
        if (text[j] === '{') depth++
        else if (text[j] === '}') depth--
        j++
      }
      const body = text.slice(open + 1, j - 1)
      if (selector.startsWith('@')) walk(body, `${prelude}${selector} `)
      else out.push({ selector: `${prelude}${selector}`, body })
      i = j
    }
  }
  walk(css, '')
  return out
}

// --- the fixtures: two open defects, one suggestion, one mute ----------

function defect(id: string, title: string, state: string, over: Partial<Defect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 2,
    lastOccurrenceAt: now - 20_000,
    caseCount: 1,
    ...over,
  }
}

/** the four feeds the mock answers (a test may swap them before mount) */
function suggestion(id: string, category: string): TriageSuggestion {
  return { id, projectId: 'p1', kind: 'fingerprint', caseId: `case-${id}`, resultId: `r-${id}`, category, state: 'open', sampleStatus: 'failed', sampleMessage: `expected 200, got 500 (${id})`, occurrences: 9, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as unknown as TriageSuggestion
}
let feed: { open: SignatureDefect[]; closed: SignatureDefect[]; queue: TriageSuggestion[]; mutes: Mute[] }
const defaultFeed = () => ({
  open: [defect('d1', 'expected 200, got 500', 'new'), defect('d2', 'login 500s', 'known', { category: 'product' })],
  closed: [defect('d9', 'old ssl issue', 'invalid')],
  queue: [suggestion('sug-plain', 'assert'), suggestion('sug-b', 'product'), suggestion('sug-c', 'product'), suggestion('sug-d', 'product')],
  mutes: [
    { id: 'mute-1', projectId: 'p1', caseId: 'case-3', caseName: 'Checkout flow', reason: 'flaky', createdAt: now - 60_000, createdBy: 'tester' } as unknown as Mute,
  ],
})

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

/** the requests the mock answered, in order (the walk's pins read them) */
let calls: { path: string; params: Record<string, string | number | undefined> }[] = []

function mockApi() {
  calls = []
  apiMock.mockImplementation((path: string, o?: { method?: string; params?: Record<string, string> }) => {
    const method = o?.method ?? 'GET'
    const state = o?.params?.state
    calls.push({ path, params: { ...(o?.params ?? {}) } })
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(state === 'dismissed' ? [] : feed.queue))
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(feed.closed))
      return Promise.resolve(env(feed.open))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env(feed.mutes))
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(o?.params ?? {})}`))
  })
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  feed = defaultFeed()
  mockApi()
  sessionStorage.clear()
  routeQuery = {}
  vueRouterMock.push.mockReset()
  vueRouterMock.replace.mockReset()
})

afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
})

async function mountDefects(query?: Record<string, string>) {
  // a given query replaces the route's; none keeps what the test set
  if (query) routeQuery = { ...query }
  const pinia = createPinia()
  setActivePinia(pinia)
  // jsdom has no event stream: the live store's transport is parked
  // (a reconnect ladder ending in polling would fire onResume — a second
  // true-up — on its own clock and race the test)
  const live = useLiveStore(pinia)
  live.connect = () => Promise.resolve()
  live._startPolling = () => {}
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await nextTick()
  return wrapper
}

// ── P8: the bug (M9), the table's titles back in their cells ────────────

describe('P8: the table (design 3, D19, M9)', () => {
  it("the stretched open verb is scoped to the list row: no rule places .dopen absolutely outside .reg-row (the mutant restores the unscoped rule)", () => {
    const css = styleOf(src('components/defects/RegistryRow.vue'))
    const absolute = rules(css).filter((r) => /(^|[\s,])\.dopen\b/.test(r.selector) && /position\s*:\s*absolute/.test(r.body))
    expect(absolute.length).toBeGreaterThan(0)
    for (const r of absolute) {
      // the LAST compound is .dopen itself; a .reg-row compound precedes it
      const compounds = r.selector.split(/\s+/)
      expect(compounds.slice(0, -1).some((c) => c.startsWith('.reg-row')), r.selector).toBe(true)
    }
    // the list row carries the scoping class on the primitive's root
    const tmpl = templateOf(src('components/defects/RegistryRow.vue'))
    expect(tmpl).toContain('class="reg-row"')
  })

  it('in table mode every body row is a TorListRow as="tr" (no hand tr) and each title sits in its own row; the table is offered from 1024 up only', async () => {
    // 1440 (jsdom's default tier is wide): the menu offers the table
    const w = await mountDefects()
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await flushPromises()
    const item = document.querySelector<HTMLElement>('[data-testid="view-table"]')
    expect(item).not.toBeNull()
    item!.click()
    await flushPromises()
    const table = w.find('[data-testid="registry-table"]')
    expect(table.exists()).toBe(true)
    const body = table.findAll('tbody > tr')
    expect(body.length).toBe(8)
    for (const tr of body) {
      expect(tr.classes()).toContain('tor-list-row')
      expect(tr.classes()).toContain('tor-list-row-tr')
      // each title sits in its own row: the row that names it
      const name = tr.find('.dname')
      expect(name.exists()).toBe(true)
      expect(name.element.closest('tr')).toBe(tr.element)
    }
    // no hand tr: the source holds no <tr root of the row's own
    expect(templateOf(src('components/defects/RegistryRow.vue'))).not.toMatch(/<tr\b/)
    w.unmount()
  })

  it('at 390 the menu offers no "Show as table" and the body is the two-line list whatever the host\'s view says', async () => {
    const restore = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const w = await mountDefects()
      await w.find('[data-testid="registry-menu"]').trigger('click')
      await flushPromises()
      expect(document.querySelector('[data-testid="view-table"]')).toBeNull()
      expect(w.find('[data-testid="registry-table"]').exists()).toBe(false)
      expect(w.find('[data-testid="registry-list"]').exists()).toBe(true)
      // the Overview's "Show the table" verb hides below 1024
      expect(w.find('[data-testid="ov-show-table"]').exists()).toBe(false)
      w.unmount()
      // a host that says table: the lane still reads list (D19)
      const lane = await mountLane({ view: 'table' })
      expect(lane.find('[data-testid="registry-table"]').exists()).toBe(false)
      expect(lane.find('[data-testid="registry-list"]').exists()).toBe(true)
      lane.unmount()
    } finally {
      restore()
    }
    // the narrow tier (641 to 1023) reads the same
    const restoreNarrow = stubMatchMedia({ [NARROW_QUERY]: true })
    try {
      const lane = await mountLane({ view: 'table' })
      expect(lane.find('[data-testid="registry-table"]').exists()).toBe(false)
      expect(lane.find('[data-testid="registry-list"]').exists()).toBe(true)
      lane.unmount()
    } finally {
      restoreNarrow()
    }
  })
})

/** matchMedia stub with per-query answers (the setup.ts stub answers
 *  false for everything; the tier laws need compact and narrow truths) */
function stubMatchMedia(answers: Record<string, boolean>) {
  const original = window.matchMedia
  window.matchMedia = ((query: string) => ({
    matches: answers[query] ?? false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
  return () => {
    window.matchMedia = original
  }
}
const COMPACT_QUERY = '(max-width: 640px)'
const NARROW_QUERY = '(min-width: 641px) and (max-width: 1023px)'

// ── P11: one noun, "Defects" (design 3, D24) ─────────────────────────────────

/** the zone's .vue files: components/defects/** + DefectsView.vue */
function nounZone(): string[] {
  const out: string[] = []
  const walk = (rel: string): void => {
    for (const name of readdirSync(join(SRC, rel))) {
      const p = `${rel}/${name}`
      if (statSync(join(SRC, p)).isDirectory()) walk(p)
      else if (p.endsWith('.vue')) out.push(p)
    }
  }
  walk('components/defects')
  out.push('views/DefectsView.vue')
  return out.sort()
}

/** the zone's .ts files too (a composable or a model may hold copy:
 *  KeyboardHelp renders the key map's sentences from keymap.ts) */
function nounZoneTs(): string[] {
  const out: string[] = []
  const walk = (rel: string): void => {
    for (const name of readdirSync(join(SRC, rel))) {
      const p = `${rel}/${name}`
      if (statSync(join(SRC, p)).isDirectory()) walk(p)
      else if (/\.ts$/.test(p)) out.push(p)
    }
  }
  walk('components/defects')
  return out
}

/** the string literals of a script through the TypeScript parser: the
 *  static text of every literal (a template literal's head and spans
 *  too), module specifiers and import/export lines aside; comments
 *  never reach the parser's literals */
function scriptStrings(code: string): string[] {
  const file = ts.createSourceFile('x.ts', code, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS)
  const out: string[] = []
  const visit = (node: ts.Node): void => {
    // a module specifier is not copy (an import's or an export's path)
    const isModuleSpecifier = !!node.parent && (ts.isImportDeclaration(node.parent) || ts.isExportDeclaration(node.parent))
    if ((ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) && !isModuleSpecifier) out.push(node.text)
    else if (ts.isTemplateHead(node) || ts.isTemplateMiddle(node) || ts.isTemplateTail(node)) out.push(node.text)
    ts.forEachChild(node, visit)
  }
  visit(file)
  return out
}

/** the USER-FACING strings of an SFC, read through the Vue compiler's
 *  own template AST: every static attribute's value (a test id's
 *  dropped), every bound attribute whose expression is a plain string
 *  literal (an :aria-label, a :title), and every text node's static
 *  text. Comments, code identifiers, directives' expressions and test
 *  ids are not copy by construction */
function userFacing(vue: string): string[] {
  const { descriptor } = parse(vue)
  const strings: string[] = []
  for (const sc of [descriptor.script?.content, descriptor.scriptSetup?.content]) if (sc) strings.push(...scriptStrings(sc))
  const ast = descriptor.template?.ast
  if (!ast) return strings
  const walk = (node: AstNode): void => {
    if (node.type === N.ELEMENT) {
      for (const prop of node.props) {
        // a test id, a ref, a key, a class, a data-* mark or a form
        // attribute's value is code, not copy
        const isCodeAttr = (name: string): boolean =>
          /^(?:data-|aria-keyshortcuts$|ref$|class$|key$|for$|id$|name$|type$|role$|style$|tabindex$|value$|href$|to$|target$|rel$|width$|height$|colspan$|rowspan$|autocomplete$|inputmode$|min-rows$|max-rows$)/.test(name)
        if (prop.type === N.ATTRIBUTE) {
          if (isCodeAttr(prop.name)) continue
          if (prop.value) strings.push(prop.value.content)
        } else if (prop.type === N.DIRECTIVE && prop.name === 'bind' && prop.exp) {
          const exp = prop.exp as { isStatic?: boolean; content?: string; loc?: { source: string } }
          // a plain literal is copy (an :aria-label="…", a :title="'…'");
          // anything with code in it is not read here
          const text = (exp.loc?.source ?? exp.content ?? '').trim()
          const m = /^(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`([^`$]*)`)$/.exec(text)
          if (m && !isCodeAttr(String(prop.arg && 'content' in prop.arg ? prop.arg.content : ''))) strings.push(m[1] ?? m[2] ?? m[3] ?? '')
        }
      }
    } else if (node.type === N.TEXT) {
      strings.push(String(node.content).replace(/\{\{[\s\S]*?\}\}/g, ' '))
    } else if (node.type === N.TEXT_CALL && typeof node.content === 'object' && node.content.type === N.COMPOUND_EXPRESSION) {
      for (const c of node.content.children ?? []) if (c.type === N.TEXT) strings.push(String(c.content))
    }
    if (node.type === N.ELEMENT || node.type === N.IF || node.type === N.FOR) {
      for (const child of node.branches ?? node.children ?? []) walk(child)
    }
  }
  for (const child of (ast as unknown as AstNode).children ?? []) walk(child)
  // a lowercase token with no room in it (an event name, a selector, a
  // class, a key) is code; copy has a space or a capital
  return strings.filter(
    (str) => !/^[a-z0-9-:[\].#@$/*]+$/.test(str.trim()) && !/^\[data-/.test(str.trim()),
  )
}

describe('P11: one noun, "Defects" / "defects" in every name and state (design 3, D24)', () => {
  it('no "registry" in any user-facing string, attribute or prose of the zone (comments, identifiers, test ids and storage keys aside)', () => {
    const hits: string[] = []
    for (const rel of nounZone()) {
      for (const str of userFacing(readFileSync(join(SRC, rel), 'utf8'))) {
        if (/registry/i.test(str)) hits.push(`${rel}: ${str.trim().slice(0, 90)}`)
      }
    }
    for (const rel of nounZoneTs()) {
      for (const str of scriptStrings(readFileSync(join(SRC, rel), 'utf8'))) {
        if (/registry/i.test(str)) hits.push(`${rel}: ${str.trim().slice(0, 90)}`)
      }
    }
    expect(hits.join('\n')).toBe('')
  })

  it('no "rows" in the lane\'s, the head\'s or the empty state\'s copy (the registry\'s three files)', () => {
    const hits: string[] = []
    for (const rel of ['components/defects/RegistryLane.vue', 'components/defects/RegistryRow.vue', 'views/DefectsView.vue']) {
      for (const str of userFacing(readFileSync(join(SRC, rel), 'utf8'))) {
        if (/\brows?\b/i.test(str) && !/\btestruns?\b/i.test(str)) hits.push(`${rel}: ${str.trim().slice(0, 90)}`)
      }
    }
    expect(hits.join('\n')).toBe('')
  })
})

// ── D20: the empty state's words ────────────────────────────────────────────

describe('D20: the empty state\'s words (design 3)', () => {
  const feeds = () => ({ open: [], closed: [], queue: [], mutes: [] })
  const stateOf = (w: Awaited<ReturnType<typeof mountDefects>>) => w.find('[data-testid="defect-lane-empty"]')

  it('nothing active: "No defects yet" with the registry\'s own hint and no verb', async () => {
    feed = feeds()
    const w = await mountDefects({})
    const state = stateOf(w)
    expect(state.find('.state-title').text()).toBe('No defects yet')
    expect(state.find('.state-hint').text()).toBe('Defects appear when a suggestion is confirmed, mutes when cases are muted.')
    expect(w.find('[data-testid="registry-clear-filters"]').exists()).toBe(false)
    w.unmount()
  })

  it('any filter: "No defects match this filter" with "Clear the filters", which clears the chips, the search, the structured filter, Category and Override', async () => {
    feed = feeds()
    const w = await mountDefects({ status: 'open', q: 'card', filter: 'title~=card', cat: 'product', match: 'override' })
    const state = stateOf(w)
    expect(state.find('.state-title').text()).toBe('No defects match this filter')
    expect(state.find('.state-hint').exists()).toBe(false)
    const verb = w.find('[data-testid="registry-clear-filters"]')
    expect(verb.classes()).toContain('tor-verb')
    expect(verb.text()).toBe('Clear the filters')
    await verb.trigger('click')
    await flushPromises()
    // each cleared key left through its own write (the mocked route never
    // moves, so the writes are read one by one)
    const queries = allReplacedQueries()
    expect(queries.length).toBeGreaterThanOrEqual(4)
    for (const key of ['status', 'q', 'filter', 'cat', 'match']) {
      expect(queries.some((q) => q[key] === undefined), key).toBe(true)
    }
    // the URL write was a replace, never a push
    expect(vueRouterMock.push).not.toHaveBeenCalled()
    w.unmount()
  })

  it('one hint survives under the generic title: the chips Muted and Closed alone', async () => {
    feed = feeds()
    const w = await mountDefects({ status: 'muted,closed' })
    expect(stateOf(w).find('.state-title').text()).toBe('No defects match this filter')
    expect(stateOf(w).find('.state-hint').text()).toBe('A defect-driven mute lifts the moment its defect closes, so a mute can never be closed.')
    w.unmount()
    // with a search beside them the hint gives way to the bare title
    const w2 = await mountDefects({ status: 'muted,closed', q: 'card' })
    expect(stateOf(w2).find('.state-hint').exists()).toBe(false)
    w2.unmount()
  })

  it('a host\'s unfiltered pair renders alone; a filtered miss is never the host\'s words', async () => {
    const copy = { title: 'No defects in this test run', hint: 'None of its failures is linked to a defect.' }
    const lane = await mountLane({ emptyCopy: copy, rows: [] })
    expect(lane.find('[data-testid="defect-lane-empty"] .state-title').text()).toBe(copy.title)
    expect(lane.find('[data-testid="defect-lane-empty"] .state-hint').text()).toBe(copy.hint)
    lane.unmount()
    const miss = await mountLane({ emptyCopy: copy, search: 'zzz', rows: [] })
    const state = miss.find('[data-testid="defect-lane-empty"]')
    expect(state.find('.state-title').text()).toBe('No defects match this filter')
    expect(state.text()).not.toContain('No defects in this test run')
    // the verb clears through the lane\'s emits: the host owns every key
    await miss.find('[data-testid="registry-clear-filters"]').trigger('click')
    expect(miss.emitted('update:search')).toEqual([['']])
    expect(miss.emitted('chip-clear')).toEqual([[]])
    expect(miss.emitted('update:filter')).toBeUndefined() // nothing to clear
    miss.unmount()
    const all = await mountLane({ search: 'q', filter: 'title~=x', cat: 'product', override: true, rows: [] })
    await all.find('[data-testid="registry-clear-filters"]').trigger('click')
    expect(all.emitted('update:search')).toEqual([['']])
    expect(all.emitted('update:filter')).toEqual([['']])
    expect(all.emitted('update:cat')).toEqual([['']])
    expect(all.emitted('toggle-override')).toEqual([[]])
    all.unmount()
  })
})

// ── P12: the detail's Test runs tab wears the List's row (design 4, D25) ────

/** the runs surface as defectsRunsPolish mounts it: a memory router (its
 *  children read the route), the RouterLink stub carrying `data-to` */
async function mountRunsTab(page: unknown) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', name: 'test', component: { template: '<i />' } }],
  })
  apiMock.mockImplementation(() => Promise.resolve(page))
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RunsSurface, {
    props: { project: 'p1', subjectKind: 'defect', subjectId: 'd1' },
    global: {
      plugins: [pinia, router],
      components: {
        RouterLink: {
          props: ['to'],
          template: '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>',
        },
      },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}
const RUN_B = 'run_01M6VZA2NM02VB4BP69STV7QT7'
const RUN_A = 'run_01M6VZA2NM02VB4BP69AAAAAAA'
function runsRow(resultId: string, testrunId: string, over: Record<string, unknown> = {}) {
  return {
    resultId,
    testrunId,
    caseId: 'case-login',
    caseName: 'test_login_fails',
    caseFullName: 'tests.LoginTests.test_login_fails',
    runTitle: 'Python demo suite',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: false,
    durationMs: 900,
    createdAt: Date.now() - 10_000,
    runTotal: 412,
    matchState: 'matched',
    retries: 0,
    attempts: [],
    runProperties: { env: 'prod' },
    ...over,
  }
}

describe('P12: the detail\'s Test runs tab wears the List\'s row (design 4, D25)', () => {
  it('every row and run group head root is a TorListRow treeitem (no hand div.r-row / div.r-head); the compare verb leads; the res_ id stays off the list; "Load more" renders while the cursor is set', async () => {
    const page = {
      data: [
        runsRow('res_b1', RUN_B, { retries: 1, attempts: [{ resultId: 'res_b0', status: 'failed', matched: true, durationMs: 1, at: 1, attemptNo: 1 }] }),
        runsRow('res_b2', RUN_B, { status: 'passed', matchState: 'passed', caseId: 'case-checkout', caseName: 'test_checkout_total', caseFullName: 'tests.CheckoutTests.test_checkout_total', messageFirstLine: '' }),
        // the same case as res_b1, in the older run: its compare pair
        runsRow('res_a1', RUN_A, { status: 'failed' }),
      ],
      links: { next: 'cursor-2' },
    }
    const w = await mountRunsTab(page)
    const stops = w.findAll('[data-tree-key]')
    expect(stops.length).toBe(5) // 2 bands + 3 rows
    for (const el of stops) {
      expect(el.element.tagName, el.attributes('data-tree-key')!).toBe('LI')
      expect(el.classes()).toContain('tor-list-row')
      expect(el.attributes('role')).toBe('treeitem')
    }
    // no hand row root remains, in the DOM or in the source
    expect(w.findAll('div.r-row[role="treeitem"]').length).toBe(0)
    expect(w.findAll('div.r-head[role="treeitem"]').length).toBe(0)
    for (const f of ['runs/RunsRow.vue', 'runs/RunsGroupHeader.vue']) {
      expect(templateOf(src(`components/defects/${f}`))).not.toMatch(/<div\b[^>]*role="treeitem"/)
    }
    // the compare verb leads the row: the first cell of the row holds it
    const vs = w.find('[data-testid="runs-compare-res_b1"]')
    expect(vs.element.closest('.r-row')!.firstElementChild!.contains(vs.element)).toBe(true)
    // the res_ id never renders at list level (the standing pin)
    expect(w.find('[data-testid="runs-tree"]').text()).not.toContain('res_b1')
    // the attempts list rides TorListRow rows (L30's letter: no exemption)
    await w.find('[data-testid="runs-expand-res_b1"]').trigger('click')
    await flushPromises()
    const attempts = w.find('[data-testid="runs-attempts-res_b1"]')
    expect(attempts.element.tagName).toBe('UL')
    expect(attempts.findAll(':scope > li.tor-list-row').length).toBe(1)
    expect(w.find('[data-testid="runs-rid-res_b1"]').text()).toBe('res_b1')
    // the walk's pager: "Load more" renders while the cursor is set
    expect(w.find('[data-testid="runs-load-more"]').exists()).toBe(true)
    expect(w.find('[data-testid="runs-load-more"]').text()).toBe('Load more')
    w.unmount()
  })

  it('the run toggle holds only its chevron, beside the run link (the M8 contract) on the TorListRow band', async () => {
    const w = await mountRunsTab({ data: [runsRow('res_b1', RUN_B)], links: { next: '' } })
    const toggle = w.find(`[data-testid="runs-toggle-${RUN_B}"]`)
    expect(toggle.element.tagName).toBe('BUTTON')
    expect(toggle.element.textContent!.trim()).toBe('')
    expect(toggle.find('svg').exists()).toBe(true)
    expect(toggle.element.querySelector('a, button')).toBeNull()
    const link = w.find(`[data-testid="runs-group-${RUN_B}"] a.r-run`)
    expect(toggle.element.parentElement).toBe(link.element.parentElement)
    // the band is one TorListRow: the toggle and the link sit in its title part
    expect(toggle.element.closest('.tor-list-row-title')).not.toBeNull()
    expect(w.find('[data-testid="runs-load-more"]').exists()).toBe(false) // no cursor, no pager
    w.unmount()
  })
})

// ── P1: the Overview is a verb, never a stack (design 5, M8) ─────────────────

describe('P1: the Overview is a verb, never a stack', () => {
  it('at 390 with nothing selected no Overview block renders under the list; the head carries the verb, and tapping it opens the sheet holding the Overview\'s heading', async () => {
    const restore = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const w = await mountDefects({})
      expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
      expect(w.find('[data-testid="defect-right"]').exists()).toBe(false)
      const verb = w.find('[data-testid="registry-overview-btn"]')
      expect(verb.exists()).toBe(true)
      expect(verb.classes()).toContain('tor-pane-header-verb')
      await verb.trigger('click')
      await flushPromises()
      const sheet = document.querySelector<HTMLElement>('[data-testid="defects-overview-sheet"]')
      expect(sheet).not.toBeNull()
      expect(sheet!.querySelector('h2.tor-pane-header-title')?.textContent?.trim()).toBe('Overview')
      expect(sheet!.querySelector('.tor-sheet-title')).toBeNull() // no second title (M11)
      expect(sheet!.querySelector('[data-testid="ov-show-table"]')).toBeNull()
      // the URL never moved: the sheet is a view-state layer
      expect(vueRouterMock.push).not.toHaveBeenCalled()
      w.unmount()
    } finally {
      restore()
    }
  })

  it('at 1440 with a selection the verb clears the selection and the Overview pane renders in the list anatomy, whatever the view was', async () => {
    const w = await mountDefects({})
    // a selection from the table anatomy
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="view-table"]')!.click()
    await flushPromises()
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(true)
    await w.find('[data-testid="registry-table"] [data-row-id="d1"] .dopen').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-view"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
    // the verb: the selection goes, the list anatomy reads, the Overview pane shows
    vueRouterMock.push.mockClear()
    await w.find('[data-testid="registry-overview-btn"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-view"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-detail-scroll"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-list"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(false)
    // the URL names no defect
    const last = vueRouterMock.push.mock.calls.at(-1)?.[0] as { name?: string; params?: Record<string, string> } | undefined
    expect(last?.name).toBe('defects')
    expect(JSON.stringify(last?.params ?? {})).not.toContain('d1')
    w.unmount()
  })
})

// ── Q5: a phone selects rows through a visible Select verb ───────────────────

const rowOpen = (w: Awaited<ReturnType<typeof mountDefects>>, id: string) => w.find(`[data-testid="registry-list"] [data-row-id="${id}"] .dopen`)
const checkboxOf = (w: Awaited<ReturnType<typeof mountDefects>>, id: string) => w.find<HTMLInputElement>(`[data-testid="registry-list"] [data-row-id="${id}"] input[type="checkbox"]`)

describe('Q5: a phone selects rows through a visible Select verb (never a long press)', () => {
  it('one row selected on a phone: Select at 390, then the second row: checked, the detail does not open, the bulk bar reads "1 selected" with its verbs enabled, and Done leaves the mode with the selection kept', async () => {
    const restore = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const w = await mountDefects({})
      const verb = w.find('[data-testid="registry-select"]')
      expect(verb.exists()).toBe(true)
      expect(verb.classes()).toContain('tor-pane-header-verb')
      expect(verb.classes()).toContain('tor-hit')
      expect(w.find('[data-testid="bulk-bar"]').exists()).toBe(false)
      await verb.trigger('click')
      // the mode: the bar renders from ZERO selected, its verbs disabled
      const bar = w.find('[data-testid="bulk-bar"]')
      expect(bar.exists()).toBe(true)
      expect(bar.find('[data-testid="bulk-count"]').text()).toBe('0 selected')
      for (const id of ['bulk-known', 'bulk-fixed', 'bulk-verified', 'bulk-invalid', 'bulk-category', 'bulk-mute']) {
        expect(w.find(`[data-testid="${id}"]`).attributes('disabled'), id).toBeDefined()
      }
      expect(w.find('[data-testid="bulk-done"]').exists()).toBe(true)
      // every selectable row's checkbox is revealed (the class the reveal rules read)
      expect(checkboxOf(w, 'd1').classes()).toContain('revealed')
      // a tap on the second row toggles and never opens
      vueRouterMock.push.mockClear()
      await rowOpen(w, 'd2').trigger('click')
      expect(checkboxOf(w, 'd2').element.checked).toBe(true)
      expect(checkboxOf(w, 'd1').element.checked).toBe(false)
      expect(vueRouterMock.push).not.toHaveBeenCalled()
      expect(w.find('[data-testid="defect-view"]').exists()).toBe(false)
      expect(w.find('[data-testid="bulk-count"]').text()).toBe('1 selected')
      expect(w.find('[data-testid="bulk-known"]').attributes('disabled')).toBeUndefined()
      // a mute is not selectable: its tap does nothing at all
      await rowOpen(w, 'mute-1').trigger('click')
      expect(w.find('[data-testid="bulk-count"]').text()).toBe('1 selected')
      expect(vueRouterMock.push).not.toHaveBeenCalled()
      // Done leaves the mode, the selection kept
      await w.find('[data-testid="bulk-done"]').trigger('click')
      expect(verb.attributes('aria-pressed')).toBe('false')
      expect(w.find('[data-testid="bulk-done"]').exists()).toBe(false)
      expect(checkboxOf(w, 'd2').element.checked).toBe(true)
      expect(w.find('[data-testid="bulk-count"]').text()).toBe('1 selected')
      // outside the mode a tap opens again
      await rowOpen(w, 'd1').trigger('click')
      expect(vueRouterMock.push).toHaveBeenCalled()
      w.unmount()
    } finally {
      restore()
    }
  })

  it('Esc leaves the mode after the page\'s other rungs (the ladder mirrors it: a press is never swallowed)', async () => {
    const restore = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const w = await mountDefects({})
      await w.find('[data-testid="registry-select"]').trigger('click')
      expect(verbPressed(w)).toBe('true')
      await rowOpen(w, 'd1').trigger('click')
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
      await flushPromises()
      // the mode is left, the selection kept
      expect(w.find('[data-testid="bulk-done"]').exists()).toBe(false)
      expect(checkboxOf(w, 'd1').element.checked).toBe(true)
      expect(w.find('[data-testid="bulk-count"]').text()).toBe('1 selected')
      w.unmount()
    } finally {
      restore()
    }
  })

  it('the verb renders at the compact tier and on coarse pointers only; a host that offers no selection mode (the report\'s tab) renders none', async () => {
    // wide + fine pointer (jsdom's default): no verb
    const wide = await mountDefects({})
    expect(wide.find('[data-testid="registry-select"]').exists()).toBe(false)
    wide.unmount()
    // wide + coarse (a touch tablet at 1024 and up has no hover either)
    const restoreCoarse = stubMatchMedia({ '(pointer: coarse)': true })
    try {
      const tablet = await mountDefects({})
      expect(tablet.find('[data-testid="registry-select"]').exists()).toBe(true)
      tablet.unmount()
    } finally {
      restoreCoarse()
    }
    // the report's Defects tab mounts the lane without the flag: no verb
    const lane = await mountLane({ rows: [] })
    expect(lane.find('[data-testid="registry-select"]').exists()).toBe(false)
    lane.unmount()
    // and with the flag, the lane emits select on a tap (the host owns the
    // flag; F6: the tail asserts it now)
    const restoreCompact = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const hosted = await mountLane({ selecting: false })
      const verb = hosted.find('[data-testid="registry-select"]')
      expect(verb.exists()).toBe(true)
      expect(verb.attributes('aria-pressed')).toBe('false')
      await verb.trigger('click')
      expect(hosted.emitted('select')).toHaveLength(1)
      expect(hosted.emitted('select-done')).toBeUndefined()
      hosted.unmount()
    } finally {
      restoreCompact()
    }
  })

  it('F5 (the code review): the verb is a pressed TOGGLE: pressed, a tap leaves the mode (select-done); never a dead press', async () => {
    const restore = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const hosted = await mountLane({ selecting: true })
      const verb = hosted.find('[data-testid="registry-select"]')
      expect(verb.attributes('aria-pressed')).toBe('true')
      await verb.trigger('click')
      expect(hosted.emitted('select-done')).toHaveLength(1)
      expect(hosted.emitted('select')).toBeUndefined()
      hosted.unmount()
    } finally {
      restore()
    }
  })

  it('below 1024 zen and the keyboard help ride the one menu (the head holds the title and its verbs); from 1024 they are the head\'s own buttons at the control height', async () => {
    const restore = stubMatchMedia({ [COMPACT_QUERY]: true })
    try {
      const w = await mountDefects({})
      expect(w.find('.tor-pane-header-actions [data-testid="registry-zen"]').exists()).toBe(false)
      expect(w.find('.tor-pane-header-actions [data-testid="registry-help"]').exists()).toBe(false)
      await w.find('[data-testid="registry-menu"]').trigger('click')
      await flushPromises()
      const zen = document.querySelector<HTMLElement>('[data-testid="registry-zen"]')
      const help = document.querySelector<HTMLElement>('[data-testid="registry-help"]')
      expect(zen?.closest('[data-testid="tmore-menu"]')).not.toBeNull()
      expect(zen?.querySelector('svg')).not.toBeNull() // the registered glyph
      expect(zen?.textContent).toContain('Zen mode')
      expect(help?.closest('[data-testid="tmore-menu"]')).not.toBeNull()
      expect(help?.textContent).toContain('Keyboard shortcuts')
      zen!.click()
      await flushPromises()
      // the pick reached the host: zen's flag was written to the URL
      // (useZen enters through its own history entry: a push)
      const pushed = vueRouterMock.push.mock.calls.map((c) => (c[0] as { query?: Record<string, string> }).query ?? {})
      expect([...allReplacedQueries(), ...pushed].some((q) => q.zen === '1')).toBe(true)
      w.unmount()
    } finally {
      restore()
    }
    // from 1024: the head's own buttons, the control height with the hit pseudo
    const w = await mountDefects({})
    for (const id of ['registry-zen', 'registry-help', 'registry-refresh']) {
      const b = w.find(`.tor-pane-header-actions [data-testid="${id}"]`)
      expect(b.exists(), id).toBe(true)
      expect(b.classes(), id).toContain('tor-hit')
    }
    const css = styleOf(src('components/defects/RegistryLane.vue'))
    expect(ruleFor(css, '.rl-iconbtn').find((r) => !r.selector.includes(':'))!.body).toContain('height: var(--tor-control-h)')
    // the bulk bar's buttons read the control height too (M3)
    const bulk = w.find('[data-testid="bulk-bar"]')
    expect(bulk.exists()).toBe(false)
    await checkboxOf(w, 'd1').setValue(true) // one defect: the defect family
    await flushPromises()
    const btn = w.find('[data-testid="bulk-known"]')
    expect(btn.classes()).toContain('tor-hit')
    expect(rules(css).find((r) => r.selector === '.btn')!.body).toContain('height: var(--tor-control-h)')
    w.unmount()
  })
})

function verbPressed(w: Awaited<ReturnType<typeof mountDefects>>) {
  return w.find('[data-testid="registry-select"]').attributes('aria-pressed')
}

// ── P9: the registry walks its pages and says so (design 3, D18) ─────────────

/** the walk's fixture (design 8: "25 a page, 60 on one source"): the
 *  queue holds `total` suggestions and answers every page request from
 *  its offset, 25 a page whatever the limit asked (the fixture's law);
 *  the pages past the first can be HELD until the test releases them */
function pagedQueue(total: number) {
  const all = Array.from({ length: total }, (_, i) => suggestion(`sug-${String(i).padStart(3, '0')}`, 'product'))
  type Held = { resolve: (v: unknown) => void; reject: (e: unknown) => void; params: Record<string, string | number | undefined> }
  const held: Held[] = []
  let hold = false
  let holdFirst = false
  let failAt: number | null = null
  const answer = (params: Record<string, string | number | undefined>, needle?: string) => {
    const offset = Number(params.offset ?? 0)
    const rows = needle ? all.filter((s) => s.sampleMessage!.includes(needle)) : all
    return env(rows.slice(offset, offset + 25), rows.length)
  }
  // (the mock's params carry numbers: the view asks with numeric limits)
  const mock = (path: string, o?: { method?: string; params?: Record<string, string | number | undefined> }) => {
    const method = o?.method ?? 'GET'
    const params: Record<string, string | number | undefined> = { ...(o?.params ?? {}) }
    calls.push({ path, params })
    if (path.endsWith('/triage/queue') && method === 'GET' && params.state !== 'dismissed') {
      if (params.limit === 1) return Promise.resolve(env([], all.length))
      const needle = String(params.q ?? params.filter ?? '').replace(/\D/g, '') || undefined
      // the FIRST page held too (F1's second scenario: a frame over the first pages' fetch)
      if (holdFirst && params.offset === undefined) {
        return new Promise((resolve, reject) => held.push({ resolve: () => resolve(answer(params, needle)), reject, params }))
      }
      if (hold && params.offset !== undefined) {
        return new Promise((resolve, reject) => held.push({ resolve: () => resolve(answer(params, needle)), reject, params }))
      }
      if (failAt !== null && Number(params.offset) === failAt) {
        failAt = null
        return Promise.reject(new Error('page lost'))
      }
      return Promise.resolve(answer(params, needle))
    }
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env([])) // the dismissed feed
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    if (path.endsWith('/defects') && method === 'GET') return Promise.resolve(env([]))
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([]))
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  }
  return {
    mock,
    all,
    holdPages: (on: boolean) => { hold = on },
    holdFirstPages: (on: boolean) => { holdFirst = on },
    heldCount: () => held.length,
    releaseNext: () => held.shift()!,
    failNextAt: (offset: number) => { failAt = offset },
    offsetCalls: () => calls.filter((c) => c.params.offset !== undefined),
  }
}
/** the first-page requests (the five row feeds and the three count fetches
 *  carry a limit and no offset; the timeline fetch carries neither) */
const firstPageCalls = () => calls.filter((c) => c.params.limit !== undefined && c.params.offset === undefined)
const countLine = (w: Awaited<ReturnType<typeof mountDefects>>) =>
  w.find('[data-testid="tor-pane-header-count"]').text().replace(/\s*·\s*/g, ' · ').trim()
const rowIds = (w: Awaited<ReturnType<typeof mountDefects>>) =>
  w.findAll('[data-testid="registry-list"] > [data-row-id]').map((r) => r.attributes('data-row-id'))

describe('P9: the registry walks its pages and says so (design 3, D18)', () => {
  it('a registry past its first pages: "loading N of 60" as the pages stage, no row moves before the landing, then all 60 in their sort and no first-page note', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    fx.holdPages(true) // the pages past the first are held from the start
    const w2 = await mountDefects()
    // the first pages painted at once (the input-change posture)
    expect(rowIds(w2).length).toBe(25)
    const firstPaint = rowIds(w2)
    expect(countLine(w2)).toBe('60 defects · loading 25 of 60')
    expect(w2.find('[data-testid="registry-page-note"]').exists()).toBe(false)
    // page 2 lands in the staging area: the count moves, the rows do not
    expect(fx.heldCount()).toBe(1)
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(countLine(w2)).toBe('60 defects · loading 50 of 60')
    expect(rowIds(w2)).toEqual(firstPaint)
    // page 3: still staged
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    // the walk settles: every row lands, sorted by the menu (updated desc)
    fx.holdPages(false)
    await flushPromises()
    const ids = rowIds(w2)
    expect(ids.length).toBe(60)
    expect(countLine(w2)).toBe('60 defects')
    expect(w2.find('[data-testid="registry-walk-note"]').exists()).toBe(false)
    // one request per page in flight per source: offsets 25 then 50, never two at once
    expect(fx.offsetCalls().map((c) => c.params.offset)).toEqual([25, 50])
    w2.unmount()
  })

  it('F1 (the code review): a defect.created frame that fires DURING the walk kills nothing: every page still lands, the count line stops reading loading, and the true-up runs once, after the landing, on the first pages only', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    fx.holdPages(true)
    const w = await mountDefects()
    expect(rowIds(w).length).toBe(25)
    expect(fx.heldCount()).toBe(1) // page 2 is out, held
    // THE FRAME arrives while page 2 is held: the walk keeps its token
    calls = []
    const store = useLiveStore()
    vi.useFakeTimers()
    store._dispatch({ id: 'p1', event: 'defect.created', data: [JSON.stringify({ project: 'p1' })] })
    await vi.advanceTimersByTimeAsync(400) // the true-up's debounce
    vi.useRealTimers()
    await flushPromises()
    // nothing superseded the walk: the true-up took no token and fetched nothing yet
    expect(firstPageCalls()).toEqual([])
    expect(countLine(w)).toBe('60 defects · loading 25 of 60')
    // the held page lands, then the next, then the walk settles and lands
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(countLine(w)).toBe('60 defects · loading 50 of 60')
    expect(fx.heldCount()).toBe(1)
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    fx.holdPages(false)
    await flushPromises()
    expect(rowIds(w).length).toBe(60)
    expect(countLine(w)).toBe('60 defects')
    expect(w.find('[data-testid="registry-walk-note"]').exists()).toBe(false)
    // the re-armed true-up ran ONCE, after the landing: eight first-page
    // requests (the five row feeds and the three count fetches); the only
    // offset pages are the walk's own (page 3, after page 2 landed)
    expect(firstPageCalls().length).toBe(8)
    expect(fx.offsetCalls().map((c) => c.params.offset)).toEqual([50])
    w.unmount()
  })

  it('F1, the first pages\' own fetch: a frame that fires while the FIRST pages load kills nothing (the skeleton gives way, the pages land, the walk completes, the true-up runs once after)', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    fx.holdFirstPages(true) // the first load's queue page is held
    const w = await mountDefects()
    expect(fx.heldCount()).toBe(1)
    expect(rowIds(w).length).toBe(0) // nothing painted yet
    // the frame arrives over the first pages' fetch: no token is taken
    calls = []
    const store = useLiveStore()
    vi.useFakeTimers()
    store._dispatch({ id: 'p1', event: 'defect.created', data: [JSON.stringify({ project: 'p1' })] })
    await vi.advanceTimersByTimeAsync(400)
    vi.useRealTimers()
    await flushPromises()
    expect(firstPageCalls()).toEqual([])
    // the first page lands: the first pages paint, the walk runs and lands
    fx.holdFirstPages(false)
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(rowIds(w).length).toBe(60)
    expect(countLine(w)).toBe('60 defects')
    expect(w.find('[data-testid="registry-walk-note"]').exists()).toBe(false)
    expect(firstPageCalls().length).toBe(8)
    expect(fx.offsetCalls().map((c) => c.params.offset)).toEqual([25, 50])
    w.unmount()
  })

  it('a search typed mid-walk drops the stale pages: the list shows only the search\'s rows and the count reads its totals', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    fx.holdPages(true)
    const w = await mountDefects()
    expect(rowIds(w).length).toBe(25)
    // the search narrows server-side (the words ride the feeds as title~= terms)
    vi.useFakeTimers()
    w.findComponent(RegistryLane).vm.$emit('update:filter', defectsSearchGrammar('000'))
    // the filter's watcher arms its 300ms debounce on the next flush
    await vi.advanceTimersByTimeAsync(300)
    vi.useRealTimers()
    await flushPromises()
    // the search's own load painted its pages (one row matches); the
    // older walk's held page is still out there
    // the search's own load painted its first pages at once; the queue
    // feed takes no q (the client pass narrows it), so the search still
    // walks the queue: one match so far, and the walk's fact on the line
    expect(rowIds(w)).toEqual(['sug-000'])
    expect(countLine(w)).toBe('60 defects · loading 25 of 60')
    // two pages are out: the older walk's and the search's own
    expect(fx.heldCount()).toBe(2)
    // the OLDER walk's page arrives late: dropped (the token), nothing changes
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(rowIds(w)).toEqual(['sug-000'])
    expect(countLine(w)).toBe('60 defects · loading 25 of 60')
    // the search's own pages land: the walked queue, narrowed by the
    // client pass to the one match; no stale row ever rendered
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(rowIds(w)).toEqual(['sug-000'])
    expect(countLine(w)).toBe('60 defects')
    w.unmount()
  })

  it('a refresh over the walked list keeps every rendered row (the same nodes) until the landing; a defect.created frame costs one request per source, never a walk, and its arrival joins the walked list', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    const w = await mountDefects()
    expect(rowIds(w).length).toBe(60)
    // THE REFRESH POSTURE: every request of the next load is held; the
    // rendered 60 rows stay (the same DOM nodes: nothing re-mounts, so
    // the scroller keeps its place)
    fx.holdPages(true)
    calls = []
    const before = w.findAll('[data-testid="registry-list"] > [data-row-id]').map((r) => r.element)
    await w.find('[data-testid="registry-refresh"]').trigger('click')
    await flushPromises()
    // the first pages answered (only offset pages are held), the walk's
    // first extra page is in flight: the rendered list is still the old one
    expect(fx.heldCount()).toBe(1)
    expect(w.findAll('[data-testid="registry-list"] > [data-row-id]').map((r) => r.element)).toEqual(before)
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(fx.heldCount()).toBe(1)
    expect(w.findAll('[data-testid="registry-list"] > [data-row-id]').map((r) => r.element)).toEqual(before)
    fx.releaseNext().resolve(undefined)
    await flushPromises()
    expect(rowIds(w).length).toBe(60)
    // A LIVE FRAME over the walked list: the true-up fetches the first
    // pages only (one request per source: the five row feeds and the
    // three count fetches) and never a walk page
    fx.holdPages(false)
    fx.all.unshift(suggestion('sug-new', 'product')) // the arrival rides page one
    calls = []
    const store = useLiveStore()
    vi.useFakeTimers()
    store._dispatch({ id: 'p1', event: 'defect.created', data: [JSON.stringify({ project: 'p1' })] })
    await vi.advanceTimersByTimeAsync(400) // the true-up's debounce
    vi.useRealTimers()
    await flushPromises()
    const walked = calls.filter((c) => c.params.offset !== undefined)
    expect(walked).toEqual([])
    expect(calls.length).toBe(8)
    // the arrival merged into the walked list (the top of a newest-first
    // list with the pointer clear: it lands)
    expect(rowIds(w)).toContain('sug-new')
    expect(rowIds(w).length).toBe(61)
    expect(countLine(w)).toBe('61 defects')
    w.unmount()
  })

  it('a page that fails ends its walk, lands what it fetched, and raises one note with Retry; Retry completes the walk and the note goes', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    fx.failNextAt(50)
    const w = await mountDefects()
    // the first two pages landed (50 rows), the third failed
    expect(rowIds(w).length).toBe(50)
    const note = w.find('[data-testid="registry-walk-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('Could not load every defect.')
    expect(countLine(w)).toBe('60 defects')
    expect(w.find('[data-testid="registry-page-note"]').exists()).toBe(false)
    // Retry: the load runs again and completes
    await w.find('[data-testid="registry-walk-retry"]').trigger('click')
    await flushPromises()
    expect(rowIds(w).length).toBe(60)
    expect(w.find('[data-testid="registry-walk-note"]').exists()).toBe(false)
    w.unmount()
  })
})

// ── the head beside the reference (design 2: D3 to D8, Q2) ──────────────────

const settleFade = async () => {
  await new Promise((r) => setTimeout(r, 180)) // TorPopover's 120ms exit fade
  await flushPromises()
}
const ruleFor = (css: string, needle: string) => rules(css).filter((r) => r.selector.includes(needle))

describe('the head beside the reference (design 2: D3 to D8, Q2)', () => {
  it("the count line reads \"8 defects\" flat and appends \"in N groups\" grouped, never a lane count (unify-defects-runs-look, P4 replaces the breakdown pin)", async () => {
    // TorMetaLine renders the separators as their own hidden spans: the
    // words are compared with the separators spaced out
    const lineOf = (w: Awaited<ReturnType<typeof mountDefects>>) =>
      w.find('[data-testid="tor-pane-header-count"]').text().replace(/\s*·\s*/g, ' · ').trim()
    const w = await mountDefects()
    expect(lineOf(w)).toBe('8 defects')
    w.unmount()
    const w2 = await mountDefects({ group_by: 'status' })
    expect(lineOf(w2)).toBe('8 defects · in 5 groups')
    w2.unmount()
  })

  it('Q2: a manual refresh sits in the pane head\'s actions beside the live dot, at the control height with the hit pseudo; a host with no live state renders none', async () => {
    const w = await mountDefects()
    const refresh = w.find('.tor-pane-header-actions [data-testid="registry-refresh"]')
    expect(refresh.exists()).toBe(true)
    expect(refresh.attributes('aria-label')).toBe('Refresh defects')
    expect(refresh.classes()).toContain('tor-hit')
    // beside the live dot: the dot precedes it inside the actions cluster
    const actions = w.find('.tor-pane-header-actions').element
    const dot = actions.querySelector('.tor-livedot')
    expect(dot, 'the live dot renders in the actions cluster').not.toBeNull()
    expect(dot!.compareDocumentPosition(refresh.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // the first load is done; the verb refetches (the host's live classify path)
    const before = calls.length
    await refresh.trigger('click')
    await flushPromises()
    expect(calls.length).toBeGreaterThan(before)
    // the control height, through the primitive's grammar
    const css = styleOf(src('components/defects/RegistryLane.vue'))
    const rule = ruleFor(css, '.rl-refresh').find((r) => !r.selector.includes(':'))
    expect(rule!.body).toContain('height: var(--tor-control-h)')
    w.unmount()
    // the report's Defects tab passes no live state: no refresh verb
    const lane = await mountLane()
    expect(lane.find('[data-testid="registry-refresh"]').exists()).toBe(false)
    lane.unmount()
    const laneLive = await mountLane({ liveState: 'live' })
    expect(laneLive.find('[data-testid="registry-refresh"]').exists()).toBe(true)
    await laneLive.find('[data-testid="registry-refresh"]').trigger('click')
    expect(laneLive.emitted('refresh')).toEqual([[]])
    laneLive.unmount()
  })

  it('D8: the sort trigger is one control reading "Sort: <key>" with the direction arrow and a caret, at the control height with the hit pseudo; its menu lists the keys and the direction pair', async () => {
    const w = await mountDefects()
    const btn = w.find('.tor-filter-bar-quick [data-testid="registry-sort"]')
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toBe('Sort: Updated')
    expect(btn.attributes('aria-label')).toBe('Sort: Updated, descending')
    expect(btn.classes()).toContain('tor-hit')
    expect(btn.find('.sortctl-dir').exists()).toBe(true)
    expect(btn.find('.rl-caret').exists()).toBe(true)
    // never icon-only: the text is the control's own text node
    expect(btn.find('.sortctl-text').text()).toBe('Sort: Updated')
    const css = styleOf(src('components/defects/RegistryLane.vue'))
    const ctl = rules(css).find((r) => r.selector === '.sortctl')
    expect(ctl, 'the List\'s .sortctl grammar').toBeDefined()
    expect(ctl!.body).toContain('height: var(--tor-control-h)')
    expect(css).not.toMatch(/(^|\n)\.sortbtn\s*\{/)
    // the menu: the keys, then the direction pair
    await btn.trigger('click')
    await flushPromises()
    const item = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
    expect(['lastFound', 'occurrences', 'cases', 'age', 'updated'].map((k) => item(`registry-sort-${k}`)!.getAttribute('aria-checked'))).toEqual([
      'false',
      'false',
      'false',
      'false',
      'true',
    ])
    expect(item('registry-sort-dir-desc')!.getAttribute('aria-pressed')).toBe('true')
    expect(item('registry-sort-dir-asc')!.getAttribute('aria-pressed')).toBe('false')
    expect(item('registry-sort-dir-asc')!.textContent).toContain('Ascending')
    // the direction pair sets the way over the CURRENT key: asc
    item('registry-sort-dir-asc')!.click()
    await flushPromises()
    expect(replacedQuery().sort).toBe('updated:asc')
    expect(w.find('[data-testid="registry-sort"]').attributes('aria-label')).toBe('Sort: Updated, ascending')
    await settleFade()
    // a new key opens in its natural order (occurrences: descending)
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await flushPromises()
    item('registry-sort-occurrences')!.click()
    await flushPromises()
    expect(w.find('[data-testid="registry-sort"]').attributes('aria-label')).toBe('Sort: Occurrences, descending')
    expect(replacedQuery().sort).toBe('occurrences:desc')
    await settleFade()
    // a re-click on the same key flips the direction
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await flushPromises()
    item('registry-sort-occurrences')!.click()
    await flushPromises()
    expect(w.find('[data-testid="registry-sort"]').attributes('aria-label')).toBe('Sort: Occurrences, ascending')
    w.unmount()
  })

  it('D5: the one menu reads "Defects menu" and each item wears a registered glyph', async () => {
    const w = await mountDefects()
    const trigger = w.find('[data-testid="registry-menu"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.attributes('aria-label')).toBe('Defects menu')
    await trigger.trigger('click')
    await flushPromises()
    const tableItem = document.querySelector<HTMLElement>('[data-testid="view-table"]')
    expect(tableItem).not.toBeNull()
    expect(tableItem!.querySelector('svg')).not.toBeNull() // the item's icon
    expect(tableItem!.textContent).toContain('Show as table')
    w.unmount()
  })

  it('D7: the placeholder is the Cases form, one short line; the accessible label keeps the whole promise', async () => {
    const w = await mountDefects()
    // the RSQL bar's own input lane (TorFilter's `filter-input`)
    const input = w.find('.tor-filter-bar-search [data-testid="filter-input"]')
    expect(input.exists()).toBe(true)
    // the UI review's P1: 183px in the app font, whole at 360, at 390 and in the 1440 split
    expect(input.attributes('placeholder')).toBe('Search: words, status==open')
    // the accessible label is the tag's `label` (TorFilter renders its
    // accessible name from the prop in its text mode; the promise is
    // kept where the bar is declared)
    const tmpl = templateOf(src('components/defects/RegistryLane.vue'))
    expect(tmpl).toContain(
      'label="Search defects (words match titles, messages and test cases; tokens match the defect fields)"',
    )
    w.unmount()
  })
})

// ── P2: the group rows are TorListRows, the tree's marks on their roots ──────

describe('P2: the group rows (design 2, D15 to D17)', () => {
  const groupsOf = (w: Awaited<ReturnType<typeof mountDefects>>) =>
    w.findAll('[data-testid="registry-list"] > li[data-group]')
  const head = (g: ReturnType<typeof groupsOf>[number]) => `${g.find('.ghead-label').text()}: ${g.find('.ghead-count').text()}`

  it('every group row is a TorListRow treeitem (level 1, aria-expanded, aria-controls naming its rows); its toggle is the activation target with no expanded state of its own', async () => {
    const w = await mountDefects({ group_by: 'status' })
    const groups = groupsOf(w)
    expect(groups.length).toBeGreaterThan(0)
    for (const g of groups) {
      expect(g.classes(), g.attributes('data-group')!).toContain('tor-list-row')
      expect(g.attributes('role')).toBe('treeitem')
      expect(g.attributes('aria-level')).toBe('1')
      expect(['true', 'false']).toContain(g.attributes('aria-expanded'))
    }
    const suggested = w.find('li[data-group="suggested"]')
    expect(suggested.attributes('aria-expanded')).toBe('true')
    // aria-controls names the rows it shows: the group's rendered rows
    const controlled = suggested.attributes('aria-controls')!.split(' ')
    expect(controlled.length).toBe(4)
    for (const id of controlled) {
      const row = w.find(`[data-testid="registry-list"] [id="${id}"]`)
      expect(row.exists(), id).toBe(true)
      expect(row.attributes('aria-level')).toBe('2')
      expect(row.attributes('data-group')).toBeUndefined() // a row, not a group
    }
    // the toggle: the treeitem's activation target, no expanded state
    const toggle = suggested.find('[data-testid="registry-group-row-suggested"]')
    expect(toggle.element.tagName).toBe('BUTTON')
    expect(toggle.attributes('aria-expanded')).toBeUndefined()
    expect(toggle.find('.ghead-label').text()).toBe('Suggested')
    // a collapsed group names nothing
    const closed = w.find('li[data-group="closed"]')
    expect(closed.attributes('aria-expanded')).toBe('false')
    expect(closed.attributes('aria-controls')).toBeUndefined()
    // collapsing flips the expanded state and releases the controls
    await toggle.trigger('click')
    expect(suggested.attributes('aria-expanded')).toBe('false')
    expect(suggested.attributes('aria-controls')).toBeUndefined()
    expect(w.find('[data-testid="registry-list"] [data-suggestion="sug-plain"]').exists()).toBe(false)
    w.unmount()
  })

  it("the meta reads the pluralized count (\"4 defects\", \"1 defect\"), then the lane breakdown for a group that mixes lanes; the count line reads \"in N groups\"", async () => {
    const w = await mountDefects({ group_by: 'status' })
    // one lane per status group: the count alone
    expect(groupsOf(w).map(head)).toEqual([
      'Suggested: 4 defects',
      'New: 1 defect',
      'Open: 1 defect',
      'Closed: 1 defect',
      'Muted: 1 defect',
    ])
    expect(w.find('[data-testid="tor-pane-header-count"]').text()).toContain('in 5 groups')
    w.unmount()
    const w2 = await mountDefects({ group_by: 'category' })
    // a category group mixes lanes: the breakdown follows the count, in
    // the head's own grammar and lifecycle order
    expect(groupsOf(w2).map(head)).toEqual([
      'Assert: 3 defects · 1 open · 1 closed · 1 suggested',
      'Product: 4 defects · 1 open · 3 suggested',
    ])
    expect(w2.find('[data-testid="tor-pane-header-count"]').text()).toContain('in 2 groups')
    // no group row under the flat list, and no "in N groups" then
    w2.unmount()
    const w3 = await mountDefects({})
    expect(groupsOf(w3).length).toBe(0)
    expect(w3.find('[data-testid="tor-pane-header-count"]').text()).not.toContain('group')
    w3.unmount()
  })

  it('the hand li.group and its "(n)" pill are gone from the source (the mutant reverts to them)', () => {
    const tmpl = templateOf(src('components/defects/RegistryLane.vue'))
    expect(tmpl).not.toMatch(/<li\b[^>]*class="group"/)
    expect(tmpl).not.toContain('group-pill')
    expect(tmpl).toContain('class="group-row"')
    expect(tmpl).toContain(':aria-controls="groupControls(it.g)"')
  })

  it('a child row indents through a rule the compact tier releases (D17): no inline padding; the 640 media sets it to the row inset', () => {
    const row = src('components/defects/RegistryRow.vue')
    const tmpl = templateOf(row)
    expect(tmpl).not.toContain('paddingLeft')
    expect(tmpl).toContain("'--tor-reg-depth': depth ?? 0")
    const css = styleOf(row)
    const compact = rules(css).filter((r) => r.selector.startsWith('@media (max-width: 640px)') && r.selector.includes('.reg-row.child'))
    expect(compact.length).toBeGreaterThan(0)
    for (const r of compact) expect(r.body).toContain('padding-left: var(--tor-space-2)')
    const wide = rules(css).filter((r) => !r.selector.startsWith('@media') && r.selector.includes('.reg-row.child'))
    expect(wide.length).toBeGreaterThan(0)
    for (const r of wide) expect(r.body).toContain('(var(--tor-reg-depth) - 1) * 16px')
  })
})

// ── P3: the Group by control rides the quick slot, its state the host's ───────

/** the query of the LAST router.replace (the URL the picks write) */
function replacedQuery(): Record<string, string> {
  const call = vueRouterMock.replace.mock.calls.at(-1)?.[0] as { query?: Record<string, string> } | undefined
  return call?.query ?? {}
}
/** every replace's query, oldest first */
function allReplacedQueries(): Record<string, string>[] {
  return vueRouterMock.replace.mock.calls.map((c) => (c[0] as { query?: Record<string, string> }).query ?? {})
}
/** the Group by control (openspec unify-defects-runs-look, Q2: the shared
 *  TorGroupLevels on the registry's own dimensions; P7 replaces PAR-D's P3
 *  hand-popover pins by name): its root, its accessible name, and a pick
 *  through a level chip's picker (`registry-group-<i>`) or the add picker
 *  (`registry-group-add`); the field rows are `<picker testid>-field-<key>`
 *  and "No grouping" is `-field-` */
const groupRoot = (w: { find: (s: string) => { attributes: (n: string) => string | undefined } }) => w.find('[data-testid="registry-group"]')
const groupName = (w: Parameters<typeof groupRoot>[0]) => groupRoot(w).attributes('aria-label')

/** open a picker and pick a key (or '' = No grouping); the panel's 120ms
 *  exit fade is waited out (a trigger click inside it is the engine's retake) */
async function pick(w: ReturnType<typeof mount>, picker: 'add' | number, key: string) {
  const id = picker === 'add' ? 'registry-group-add' : `registry-group-${picker}`
  await w.find(`[data-testid="${id}"]`).trigger('click')
  await flushPromises()
  const el = document.querySelector<HTMLElement>(`[data-testid="${id}-field-${key}"]`)
  if (!el) throw new Error(`group field ${id}-field-${key} not open`)
  el.click()
  await flushPromises()
  await new Promise((r) => setTimeout(r, 180))
  await flushPromises()
}

describe('P3/P7: the Group by control rides the quick slot and the URL (unify-defects-runs-look, Q2)', () => {
  it('the control sits in the filter bar\'s quick row (never the search row, never the scroller) and reads "Group by: None"', async () => {
    const w = await mountDefects()
    const ctl = w.find('.tor-filter-bar-quick [data-testid="registry-group"]')
    expect(ctl.exists()).toBe(true)
    expect(ctl.attributes('role')).toBe('group')
    expect(w.find('.tor-filter-bar-search [data-testid="registry-group"]').exists()).toBe(false)
    expect(w.find('.lane-scroll [data-testid="registry-group"]').exists()).toBe(false)
    expect(groupName(w)).toBe('Group by: None')
    expect(w.find('[data-testid="group-levels-none"]').text()).toBe('None')
    expect(w.find('[data-testid="registry-group-rail"]').exists()).toBe(false)
    expect(w.find('button.groupctl').exists()).toBe(false) // the hand popover is retired
    w.unmount()
  })

  it('?group_by=status renders grouped on arrival and survives a reload: the key is never written away', async () => {
    routeQuery = { group_by: 'status' }
    const w = await mountDefects()
    expect(groupName(w)).toBe('Group by: Status')
    expect(w.findAll('[data-testid="registry-list"] > [role="treeitem"][data-group]').length).toBeGreaterThan(0)
    expect(w.find('[data-testid="registry-chips"]').exists()).toBe(false) // one control per dimension
    // nothing the page wrote dropped the key (the URL still carries it)
    for (const q of allReplacedQueries()) expect(q.group_by ?? 'status').toBe('status')
    w.unmount()
    // the reload: the URL as the page left it
    const last = allReplacedQueries().at(-1)
    routeQuery = { ...last, group_by: 'status' }
    const w2 = await mountDefects()
    expect(groupName(w2)).toBe('Group by: Status')
    expect(w2.findAll('[data-testid="registry-list"] > [role="treeitem"][data-group]').length).toBeGreaterThan(0)
    w2.unmount()
  })

  it('?group_by=status,category survives a reload with the chips "Status › Category"; an unknown key reads None', async () => {
    routeQuery = { group_by: 'status,category' }
    const w = await mountDefects()
    expect(groupName(w)).toBe('Group by: Status › Category')
    expect(w.findAll('.tgl-pick').map((b) => b.text())).toEqual(['Status', 'Category'])
    w.unmount()
    routeQuery = { group_by: 'branch' }
    const w2 = await mountDefects()
    expect(groupName(w2)).toBe('Group by: None')
    expect(w2.findAll('[data-testid="registry-list"] > [role="treeitem"][data-group]').length).toBe(0)
    expect(sessionStorage.getItem('tor.defects.groupBy:p1')).toBeNull()
    w2.unmount()
  })

  it('a pick writes the URL and no session key; a key pre-seeded with another grouping is neither read nor kept', async () => {
    sessionStorage.setItem('tor.defects.groupBy:p1', 'status')
    const w = await mountDefects()
    // not READ: the pre-seeded status grouping does not apply
    expect(groupName(w)).toBe('Group by: None')
    expect(w.findAll('[data-testid="registry-list"] > [role="treeitem"][data-group]').length).toBe(0)
    await pick(w, 'add', 'category')
    expect(groupName(w)).toBe('Group by: Category')
    expect(replacedQuery().group_by).toBe('category')
    // not KEPT: the lane leaves the stale key exactly as it found it
    expect(sessionStorage.getItem('tor.defects.groupBy:p1')).toBe('status')
    await w.find('[data-testid="registry-group-remove-0"]').trigger('click')
    await flushPromises()
    expect(replacedQuery().group_by).toBeUndefined()
    expect(sessionStorage.getItem('tor.defects.groupBy:p1')).toBe('status')
    w.unmount()
  })

  it('the pickers list Status, Category, Test case and "No grouping" alone: no run dimension, no Favorites, Recent or Templates, no preset fetch, no Recent write; a third level is offered, a fourth is not', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="registry-group-add"]').trigger('click')
    await flushPromises()
    const names = [...document.querySelectorAll('[data-testid="registry-group-add-list"] .tgp-name')].map((n) => n.textContent)
    expect(names).toEqual(['No grouping', 'Status', 'Category', 'Test case'])
    expect(document.querySelector('[data-testid="registry-group-add-gallery"]')).toBeNull()
    expect(document.body.textContent).not.toMatch(/Favorites|Recent|Templates|verdict|build/i)
    document.querySelector<HTMLElement>('[data-testid="registry-group-add-field-status"]')!.click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180))
    await pick(w, 'add', 'category')
    expect(groupName(w)).toBe('Group by: Status › Category')
    expect(w.find('[data-testid="registry-group-add"]').exists()).toBe(true) // a third is offered
    await pick(w, 'add', 'case')
    expect(groupName(w)).toBe('Group by: Status › Category › Test case')
    expect(replacedQuery().group_by).toBe('status,category,case')
    expect(w.find('[data-testid="registry-group-add"]').exists()).toBe(false) // a fourth is not
    // a RUN grouping's memory: no preset read, no grouping_recent write
    const paths = calls.map((c) => `${c.path}`)
    expect(paths.some((x) => x.includes('/grouping-presets'))).toBe(false)
    expect(apiMock.mock.calls.some((c) => (c[1] as { method?: string } | undefined)?.method === 'PUT' && String(c[0]).includes('/me/prefs'))).toBe(false)
    w.unmount()
  })

  it('a host with no grouping (the report\'s Defects tab): a pick groups the rows, the control reads the pick, and neither the URL nor storage changes', async () => {
    const w = await mountLane()
    expect(groupName(w)).toBe('Group by: None')
    await pick(w, 'add', 'status')
    expect(groupName(w)).toBe('Group by: Status')
    // the lifecycle order: the suggestion, the new defect, the known one
    // (the Open lane), the mute
    expect(w.findAll('[data-testid="registry-list"] > [role="treeitem"][data-group]').map((g) => g.attributes('data-group'))).toEqual([
      'suggested',
      'new',
      'open',
      'muted',
    ])
    // the pick is the lane's own: nothing reaches a host that owns no state
    expect(w.emitted('set-group-by')).toBeUndefined()
    expect(vueRouterMock.replace).not.toHaveBeenCalled()
    expect(vueRouterMock.push).not.toHaveBeenCalled()
    expect(sessionStorage.getItem('tor.defects.groupBy:p1')).toBeNull()
    w.unmount()
  })
})

/** the lane alone, as the report's Defects tab mounts it: no groupBy, no
 *  live state, the list view */
async function mountLane(extra: Record<string, unknown> = {}) {
  const rows: UnifiedRow[] = [
    { kind: 'defect', id: 'd1', defect: feed.open[0] },
    { kind: 'defect', id: 'd2', defect: feed.open[1]! },
    { kind: 'queue', id: 'sug-plain', suggestion: feed.queue[0]! },
    { kind: 'mute', id: 'mute-1', mute: feed.mutes[0]! },
  ]
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RegistryLane, {
    props: {
      project: 'p1',
      rows,
      chips: new Set<RegistryChip>(),
      chipCounts: { open: 2, closed: 1, queue: 4, dismissed: 0, muted: 1 },
      totalCount: 8,
      pageTotals: { open: 2, closed: 1, queue: 4, muted: 1, shownOpen: 2, shownClosed: 1, shownQueue: 4, shownMuted: 1 },
      search: '',
      filter: '',
      filterError: '',
      cat: '',
      override: false,
      sortKey: 'updated',
      sortDir: 'desc',
      selectedIds: new Set<string>(),
      selectedRowId: '',
      cursorId: '',
      acting: '',
      allShownSelected: false,
      bulkMuteCases: null,
      bulkMuteLoading: false,
      view: 'list',
      timelines: {},
      ...extra,
    },
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await nextTick()
  return wrapper
}

// ── the fix round's source laws: what jsdom cannot measure, pinned on the
//    source (the live pins are the floors journey's) ─────────────────────

describe('the fix round: F3, P0-1, P0-2 and the floors (source laws; the live pins ride the floors journey)', () => {
  const coarse = (css: string, sel: string) => rules(css).filter((r) => r.selector.startsWith('@media (pointer: coarse)') && r.selector.endsWith(sel))

  it('F3: the group toggle reads the control height, wears the hit pseudo, and is a 44px row on a coarse pointer; P6 probes it live', async () => {
    const css = styleOf(src('components/defects/RegistryLane.vue'))
    const base = rules(css).filter((r) => r.selector === '.ghead-toggle')
    expect(base.length).toBeGreaterThan(0)
    for (const r of base) expect(r.body).toContain('min-height: var(--tor-control-h)')
    expect(coarse(css, '.ghead-toggle').map((r) => r.body).join('\n')).toContain('min-height: 44px')
    const w = await mountDefects({ group_by: 'status' })
    const toggles = w.findAll('[data-testid^="registry-group-row-"]')
    expect(toggles.length).toBeGreaterThan(0)
    for (const t of toggles) expect(t.classes()).toContain('tor-hit')
    w.unmount()
  })

  it('P0-1: the flat row\'s checkbox overlay is contained by LINE 1\'s status part (the icon slot), never by the whole row', () => {
    const css = styleOf(src('components/defects/RegistryRow.vue'))
    const host = rules(css).filter((r) => r.selector === '.reg-row.flat :deep(.tor-list-row-status)')
    expect(host.length).toBeGreaterThan(0)
    for (const r of host) expect(r.body).toContain('position: relative')
    const overlay = rules(css).filter((r) => r.selector === '.reg-row.flat .mark')
    expect(overlay.length).toBeGreaterThan(0)
    for (const r of overlay) {
      expect(r.body).toContain('left: 0')
      expect(r.body).not.toContain('left: 8px')
    }
  })

  it('P0-2: in the sheet the header\'s more menu anchors to the action row and opens from its left edge; the header knows it is in the sheet', async () => {
    const css = styleOf(src('components/defects/DefectHeader.vue'))
    expect(rules(css).filter((r) => r.selector === '.dhead.in-sheet details.dmenu').map((r) => r.body).join()).toContain('position: static')
    const list = rules(css).filter((r) => r.selector === '.dhead.in-sheet .dmenu-list')
    expect(list.length).toBeGreaterThan(0)
    for (const r of list) {
      expect(r.body).toContain('left: 0')
      expect(r.body).toContain('right: auto')
    }
    // the root wears the sheet's class when the header is in the sheet (the
    // live pin, the open list's left edge, rides the floors journey)
    expect(templateOf(src('components/defects/DefectHeader.vue'))).toContain(`:class="{ 'in-sheet': sheet }"`)
  })

  it('THE FLOORS (the master\'s ruling: the 44px touch floor is a law for every registry control): the sheet\'s back and close, its pager verbs, the strip\'s and the header\'s verbs and the one menu trigger, on a coarse pointer (source laws)', () => {
    // TorSheet (the primitive): the back and the close wear the hit pseudo; the close is 44 wide
    const sheet = src('components/ui/TorSheet.vue')
    expect(templateOf(sheet)).toContain('class="tor-sheet-back tor-hit"')
    expect(templateOf(sheet)).toContain('class="tor-sheet-x tor-hit"')
    expect(coarse(styleOf(sheet), '.tor-sheet-x').map((r) => r.body).join()).toContain('width: 44px')
    // the sheet bar's pager verbs (DefectsView's slot content): 44 squares
    const view = src('views/DefectsView.vue')
    expect(templateOf(view).split('class="rp-iconbtn sheet-verb tor-hit"').length - 1).toBe(3)
    const verb = coarse(styleOf(view), '.sheet-verb').map((r) => r.body).join()
    expect(verb).toContain('width: 44px')
    expect(verb).toContain('height: 44px')
    // the triage strip's verbs and the header's verbs and menu items
    expect(coarse(styleOf(src('components/defects/ConsequenceStrip.vue')), '.btn').map((r) => r.body).join()).toContain('min-height: 44px')
    expect(coarse(styleOf(src('components/defects/DefectHeader.vue')), '.dhead .btn').map((r) => r.body).join()).toContain('min-height: 44px')
    // the one menu trigger (the primitive): 44 WIDE on a coarse pointer (its
    // hit band is 44 high already); the box keeps its height, so the head's
    // row and the first row's budget hold (a 44 square moved the first row
    // from 298 to 310 against the budget 305)
    const more = coarse(styleOf(src('components/ui/TorToolbarMore.vue')), '.tmore-btn').map((r) => r.body).join()
    expect(more).toContain('min-width: 44px')
    expect(more).not.toContain('min-height: 44px')
  })
})

// ── openspec fix-false-facts R9: the pager counts the whole list ───────────

describe('the pager counts the whole list (fix-false-facts)', () => {
  const pos = (w: Awaited<ReturnType<typeof mountDefects>>) =>
    w.find('[data-testid="defect-pager-pos"]').text()

  async function walking(query: Record<string, string>, total = 60) {
    const fx = pagedQueue(total)
    apiMock.mockImplementation(fx.mock)
    fx.holdPages(true)
    const w = await mountDefects(query)
    expect(rowIds(w).length).toBe(25)
    return {
      fx,
      w,
      async settle() {
        fx.releaseNext().resolve(undefined)
        await flushPromises()
        fx.holdPages(false)
        fx.releaseNext().resolve(undefined)
        await flushPromises()
      },
    }
  }

  it('while the registry walks, nothing narrowing: the walk’s own total, the count line’s', async () => {
    const { w, settle } = await walking({ s: 'sug-000' })
    expect(countLine(w)).toBe('60 defects · loading 25 of 60')
    expect(pos(w)).toBe('1 / 60')
    await settle()
    expect(pos(w)).toBe('1 / 60')
    w.unmount()
  })

  it('a chip during the walk: the loaded number and "+", the exact number after it', async () => {
    const { w, settle } = await walking({ s: 'sug-000', status: 'queue' })
    expect(pos(w)).toBe('1 / 25+')
    await settle()
    expect(pos(w)).toBe('1 / 60')
    w.unmount()
  })

  it('a search during the walk: "+" (the server does not search the suggestions)', async () => {
    const { w } = await walking({ s: 'sug-000', q: 'got 500' })
    expect(pos(w)).toBe('1 / 25+')
    w.unmount()
  })

  it('a quick filter during the walk: the loaded number and "+"', async () => {
    const { w } = await walking({ s: 'sug-000', cat: 'product' })
    expect(pos(w)).toBe('1 / 25+')
    w.unmount()
  })

  it('a walk that ended short keeps the "+"', async () => {
    const fx = pagedQueue(60)
    apiMock.mockImplementation(fx.mock)
    fx.failNextAt(50)
    const w = await mountDefects({ s: 'sug-000' })
    expect(w.find('[data-testid="registry-walk-note"]').exists()).toBe(true)
    expect(rowIds(w).length).toBe(50)
    expect(pos(w)).toBe('1 / 50+')
    w.unmount()
  })

  it('the "N defects" text counts the same total', async () => {
    // the open row is not among the loaded pages: no position, the total
    const { w } = await walking({ s: 'sug-055' })
    expect(w.findComponent(DefectView).props('pagerText')).toBe('60 defects')
    w.unmount()
  })
})
