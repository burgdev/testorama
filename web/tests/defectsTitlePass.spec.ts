/**
 * THE CLIENT TEXT PASS over the one bar's words (openspec
 * add-ui-page-anatomy, task 2.B; the opus review of record, item 1;
 * the web-ui-defects delta's scenario "Bare words keep the suggestions
 * and the mutes").
 *
 * The registry's one TorFilter maps each bare word to its own `title~=`
 * term (the rawGrammar hook). The server narrows the defect feeds by
 * it (the same predicate ?q= applies); the CLIENT pass stays over the
 * suggestion and the mute rows while EVERY term is a `title~=` term, a
 * suggestion by message, trace and case, a mute by case and reason,
 * each term's value its own word. A term on any other field removes
 * those kinds (they are not defects and cannot match the grammar).
 *
 * The host reads the committed chips' FIELDS, never the raw text, so a
 * bare word's mapping and a typed `title~=` read alike. The mutants
 * the task names are each a test's red line: the old any-filter
 * removal (1 and 5), the pass kept while ANY term is a title term (2,
 * with the pure titleOnlyChains reading for the predicate alone), the
 * terms' values joined as one phrase (5 and the pure "never the
 * phrase" reading).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
const routeQuery: Record<string, string> = {}
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: routeQuery }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import {
  defectsSearchGrammar,
  matchesTitleChains,
  titleOnlyChains,
} from '@/components/defects/registryRows'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

const now = Date.now()

function defect(id: string, title: string, state: string): SignatureDefect {
  return {
    id, projectId: 'p1', title, state, category: 'product', createdBy: 'tester',
    createdAt: now - 100_000, updatedAt: now - 10_000, occurrences: 4,
    lastOccurrenceAt: now - 20_000, caseCount: 2,
  } as SignatureDefect
}

const openDefects = [defect('d-card', 'Card form rejects a valid card', 'new'), defect('d-login', 'login 500s', 'known')]
const closedDefects: SignatureDefect[] = []
/** the suggestion matches the word by its MESSAGE, never its title
 *  (a suggestion's title derives from the message; the words here sit
 *  in the reverse order of the phrase "card form") */
const suggestions: SignatureSuggestion[] = [
  { id: 'sug-card', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r1', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'the form rejected a card', occurrences: 1, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  { id: 'sug-other', projectId: 'p1', kind: 'fingerprint', caseId: 'case-2', resultId: 'r2', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 1, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
]
/** the mute matches the word by its REASON */
const mutes: Mute[] = [
  { id: 'mu-card', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'card payments are down', createdBy: 'system', createdAt: now - 90_000, defectId: 'd-card' } as Mute,
  { id: 'mu-other', projectId: 'p1', caseId: 'case-3', caseName: 'Checkout', reason: 'Known defect: checkout flake', createdBy: 'system', createdAt: now - 90_000, defectId: 'd-login' } as Mute,
]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  apiMock.mockImplementation((path: string, opts?: { params?: Record<string, string> }) => {
    const params = (opts?.params ?? {}) as Record<string, string>
    if (path.endsWith('/triage/queue'))
      return Promise.resolve(env(params.state === 'dismissed' ? [] : suggestions))
    if (path.endsWith('/defects')) {
      // the server's read of ?filter= is mocked honestly enough for the
      // client pass: the feeds answer the open set (the wire predicate
      // is the Go sub-zone's own test, TestDefectFilterTitleContains)
      return Promise.resolve(env(params.state === 'closed' ? closedDefects : openDefects))
    }
    if (path.endsWith('/mutes')) return Promise.resolve(env(mutes))
    if (path.endsWith('/defects/timeline')) return Promise.resolve({ data: {} })
    return Promise.reject(new Error(`unmocked ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

async function mountDefects() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

/** the rendered rows by kind: the data attributes the rows carry */
function kinds(w: Awaited<ReturnType<typeof mountDefects>>) {
  return {
    defects: w.findAll('li[data-defect]').map((r) => r.attributes('data-defect')),
    suggestions: w.findAll('li[data-suggestion]').map((r) => r.attributes('data-suggestion')),
    mutes: w.findAll('li[data-mute]').map((r) => r.attributes('data-mute')),
  }
}

// ── the pure reading ───────────────────────────────────────────────────────

describe('the grammar hook: each bare word its own title~= term', () => {
  it('maps `card form` to two ANDed title~= terms, never the phrase', () => {
    expect(defectsSearchGrammar('card form')).toBe('title~=card;title~=form')
    expect(defectsSearchGrammar('  card  ')).toBe('title~=card')
    expect(defectsSearchGrammar('')).toBe('')
  })

  it('a word with a space-safe character is quoted, not split', () => {
    expect(defectsSearchGrammar('card-50%')).toBe("title~='card-50%'")
  })

  it('explicit RSQL rides through verbatim when it parses structurally', () => {
    expect(defectsSearchGrammar('title~=card;status==known')).toBe('title~=card;status==known')
    expect(defectsSearchGrammar('status==known')).toBe('status==known')
  })

  it('an operator-looking ordinary name stays a word', () => {
    // `testFoo()` is a name, not a predicate: the bracket does not parse
    // structurally, so the whole token maps to a title term
    expect(defectsSearchGrammar('testFoo()')).toBe("title~='testFoo()'")
  })

  it('a list the chip cannot hold is explicit RSQL, never a word (fix-filter-and-tree-addresses, R3)', () => {
    // `findOp` leaves the term raw (an item with a comma); the hook must not
    // map it to title words (a spaced item would even split in two)
    expect(defectsSearchGrammar('label.tag=in=("a,b",c)')).toBe('label.tag=in=("a,b",c)')
    expect(defectsSearchGrammar('label.tag=in=("a,b c",d)')).toBe('label.tag=in=("a,b c",d)')
  })
})

describe('titleOnlyChains: the committed chips\' fields, never the raw text', () => {
  it('an empty filter reads as the empty chain list', () => {
    expect(titleOnlyChains('')).toEqual([])
    expect(titleOnlyChains('   ')).toEqual([])
  })

  it('every term a title~= chip: the chains come back', () => {
    const chains = titleOnlyChains('title~=card;title~=form')
    expect(chains).not.toBeNull()
    expect(chains).toHaveLength(1)
    expect(chains![0]).toHaveLength(2)
  })

  it('a term on another field, a raw token, or either inside a group: null', () => {
    expect(titleOnlyChains('title~=card;status==known')).toBeNull()
    expect(titleOnlyChains('status==known')).toBeNull()
    expect(titleOnlyChains('title~=card;title==card')).toBeNull()
    expect(titleOnlyChains('title~=card;blah blah')).toBeNull()
    expect(titleOnlyChains('(title~=card,status==known);title~=form')).toBeNull()
    // a bracket of title terms alone is still title-only
    expect(titleOnlyChains('(title~=card,title~=form)')).not.toBeNull()
  })
})

describe('matchesTitleChains: each term its own word', () => {
  it('a suggestion matching by message and a mute by reason stay', () => {
    const chains = titleOnlyChains('title~=card')!
    expect(matchesTitleChains('the form rejected a card case-1', chains)).toBe(true)
    expect(matchesTitleChains('Login flow case-1 card payments are down', chains)).toBe(true)
    expect(matchesTitleChains('expected 200, got 500 case-2', chains)).toBe(false)
  })

  it('`card form` keeps a message holding "form" before "card" (never the phrase)', () => {
    const chains = titleOnlyChains('title~=card;title~=form')!
    expect(matchesTitleChains('the form rejected a card', chains)).toBe(true)
    expect(matchesTitleChains('a card alone', chains)).toBe(false)
  })

  it('the chain grammar: `;` ANDs, `,` ORs, a bracket recurses', () => {
    expect(matchesTitleChains('a card', titleOnlyChains('title~=card,title~=form')!)).toBe(true)
    expect(matchesTitleChains('a card', titleOnlyChains('title~=card;title~=form')!)).toBe(false)
    expect(matchesTitleChains('a card', titleOnlyChains('(title~=card,title~=form);title~=card')!)).toBe(true)
    expect(matchesTitleChains('a card', titleOnlyChains('(title~=card,title~=form);title~=form')!)).toBe(false)
  })
})

// ── the component pass ─────────────────────────────────────────────────────

describe('the client text pass over the registry', () => {
  it('1. a bare word\'s mapping and a typed title~= alike: the suggestion by message and the mute by reason stay in rows', async () => {
    for (const filter of [defectsSearchGrammar('card'), 'title~=card']) {
      expect(filter).toBe('title~=card')
      routeQuery.filter = filter
      const w = await mountDefects()
      const k = kinds(w)
      expect(k.defects).toEqual(['d-card', 'd-login'])
      expect(k.suggestions).toEqual(['sug-card'])
      expect(k.mutes).toEqual(['mu-card'])
      w.unmount()
    }
  })

  it('2. a term on another field added: the suggestion and the mute leave, the open defects stay', async () => {
    routeQuery.filter = 'title~=card;status==known'
    const w = await mountDefects()
    const k = kinds(w)
    expect(k.suggestions).toEqual([])
    expect(k.mutes).toEqual([])
    expect(k.defects.length).toBeGreaterThan(0)
    w.unmount()
  })

  it('3. without a filter every kind lists (the registry stays unified)', async () => {
    const w = await mountDefects()
    const k = kinds(w)
    expect(k.suggestions).toEqual(['sug-card', 'sug-other'])
    expect(k.mutes).toEqual(['mu-card', 'mu-other'])
    w.unmount()
  })

  it('5. `card form` keeps the suggestion whose message holds "form" before "card"', async () => {
    routeQuery.filter = defectsSearchGrammar('card form')
    expect(routeQuery.filter).toBe('title~=card;title~=form')
    const w = await mountDefects()
    const k = kinds(w)
    // the message is "the form rejected a card": both words, in the
    // other order. The phrase "card form" appears nowhere in it
    expect(k.suggestions).toEqual(['sug-card'])
    // the mute's reason holds "card" but not "form": it leaves
    expect(k.mutes).toEqual([])
    w.unmount()
  })

  it('the words ride the defect feeds on the wire as title~= terms', async () => {
    routeQuery.filter = defectsSearchGrammar('card form')
    await mountDefects().then((w) => w.unmount())
    const feeds = apiMock.mock.calls.filter(([p]) => String(p).endsWith('/defects'))
    const rowFeeds = feeds.filter(([, o]) => String((o as { params?: Record<string, string> })?.params?.limit) !== '1')
    expect(rowFeeds.length).toBeGreaterThan(0)
    for (const [, o] of rowFeeds)
      expect((o as { params: Record<string, string> }).params.filter).toBe('title~=card;title~=form')
  })
})
