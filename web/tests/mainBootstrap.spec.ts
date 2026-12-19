/**
 * mainBootstrap.spec.ts — THE APP's OWN LINE (openspec fix-test-mechanics-batch-9,
 * item 3b; the ledger's 13:45 beat of Dec 18, the sonnet confirmation's F1: "the
 * page-view WIRING in `web/src/main.ts` (`router.afterEach(pageViewRoute)`) is
 * unpinned: rewired to `beforeEach` every test still passes (the pins install
 * their own subscription; nothing reads `main.ts`)").
 *
 * The page-view law's cells (analytics.spec.ts, spaceRouting.spec.ts) install the
 * subscription themselves on their own routers; the app's bootstrap cannot be
 * imported (it boots the app at import). So this cell reads the bootstrap's
 * SOURCE: `web/src/main.ts`, with comments dropped first — the button law's
 * precedent (buttonLaw.spec.ts: "comments cannot opt anyone in"), and the law the
 * tiers clause of test-strategy states against itself: "The same law binds a
 * regular expression over the file's text, a window by another name: it matches
 * wherever the characters stand (in a comment …)". A comment naming
 * `router.afterEach(pageViewRoute)` with the live line gone must not satisfy
 * the read. Comments are dropped with the TypeScript scanner (the tokens that
 * are not trivia), never with a regular expression of our own.
 *
 * THE PIN: in the comment-free text, exactly one router-hook call names
 * `pageViewRoute`, that hook is `afterEach`, and its sole argument is the bare
 * identifier — main.ts's line, `router.afterEach(pageViewRoute)`. The name occurs
 * exactly twice in all: the import and the call.
 *
 * THE MUTANTS M3-b (each reds naming the line): the line rewired to
 * `router.beforeEach(pageViewRoute)` or `router.beforeResolve(pageViewRoute)`,
 * raw; to either through a wrapper that hands the route alone
 * (`router.afterEach((to) => pageViewRoute(to))` drops the failure — the law's
 * own defect); the line gone; and the live line gone while a comment still
 * names it.
 */
import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import ts from 'typescript'

const MAIN = join(import.meta.dirname, '..', 'src', 'main.ts')

/** The source with comments dropped: the TypeScript scanner's non-trivia tokens, joined. */
function withoutComments(source: string): string {
  const scanner = ts.createScanner(ts.ScriptTarget.Latest, /* skipTrivia */ true, ts.LanguageVariant.Standard, source)
  const parts: string[] = []
  for (let kind = scanner.scan(); kind !== ts.SyntaxKind.EndOfFileToken; kind = scanner.scan()) {
    parts.push(scanner.getTokenText())
  }
  return parts.join(' ')
}

/** The arguments of the call opening at `open` (the index of its parenthesis), to its matching close. */
function argumentsOf(text: string, open: number): string {
  let depth = 0
  for (let i = open; i < text.length; i++) {
    if (text[i] === '(') depth++
    if (text[i] === ')') {
      depth--
      if (depth === 0) return text.slice(open + 1, i).trim()
    }
  }
  return text.slice(open + 1)
}

describe('the app bootstrap wires the page view to afterEach, by name, bare (main.ts)', () => {
  const raw = readFileSync(MAIN, 'utf8')
  const live = withoutComments(raw)

  it('drops comments before it reads: a comment naming the line is not the line', () => {
    // the mechanics of the read itself: the scanner removes both comment forms
    const sample = withoutComments('// router.afterEach(pageViewRoute)\n/* router.beforeResolve(pageViewRoute) */\nconst x = 1 // trailing\n')
    expect(sample).toBe('const x = 1')
    expect(live).not.toMatch(/\/\//)
  })

  it('hands pageViewRoute to exactly one router hook, and that hook is afterEach with the bare identifier', () => {
    // the comment-free text is token-joined (`router . afterEach (`): the read tolerates the joins
    const hooks = [...live.matchAll(/\brouter\s*\.\s*(beforeEach|beforeResolve|afterEach|beforeEnter)\s*\(/g)]
    const naming = hooks.filter((m) => argumentsOf(live, m.index! + m[0].length - 1).includes('pageViewRoute'))
    expect(naming.map((m) => `router.${m[1]}(${argumentsOf(live, m.index! + m[0].length - 1).replace(/\s+/g, '')})`),
      'the router-hook calls naming pageViewRoute in web/src/main.ts, comments dropped: exactly one').toHaveLength(1)
    const call = naming[0]
    const args = argumentsOf(live, call.index! + call[0].length - 1).replace(/\s+/g, '')
    expect(call[1], 'the hook the page view is handed to (the law: AFTER a navigation settled, with its failure — a before* hook sees no failure and counts superseded navigations)').toBe('afterEach')
    expect(args, 'the subscription is the bare pageViewRoute (a wrapper can drop the failure: the law\'s own defect)').toBe('pageViewRoute')
    // the name occurs exactly twice in all: the import and the call
    const occurrences = [...live.matchAll(/\bpageViewRoute\b/g)].length
    expect(occurrences, 'pageViewRoute in main.ts, comments dropped: the import and the one call').toBe(2)
  })
})
