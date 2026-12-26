/**
 * brandMirrorEnumeration (openspec update-vendored-allure-report, tasks
 * 3.3/3.4, design §7; the pin P9, the mutant M13): the viewer mirror's
 * rules by specificity class, and its values against the app's brand
 * layer — the house designSystemLaw pattern: vitest scans source, no
 * plugin code.
 *
 * THE LAW. Since the 3.34.1 re-vendor the viewer injects its own styles
 * at run time, appended to <head> AFTER `internal/reports/assets/brand.css`,
 * with the same selectors the mirror used to meet at equal specificity —
 * so the mirror WINS BY SPECIFICITY: every rule that meets a package rule
 * at equal specificity selects one step above it. THE ENUMERATION IS
 * PINNED, not entrusted: this cell reads the mirror rule by rule, reads
 * the package's own rules out of the vendored bundle, and reds on
 *   • a mirror selector outside the raised forms and the not-raised list
 *     (M13: a rule left at the package's own specificity);
 *   • a raised form whose specificity is not strictly above the package's
 *     own selector it answers (measured against the real bundle, not a
 *     recollection);
 *   • a value of the mirror's synced blocks that differs from the app's
 *     outside the recorded divergences (M10: a value changed in the mirror
 *     alone), and a recorded divergence that no longer diverges (the list
 *     is emptied, never carried stale).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'

const src = (p: string) => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

type Rule = { at: string; selector: string; body: string }

/** Walk comment-stripped CSS text by balanced braces into rules; an
 *  at-rule's block (@media, @font-face) is a rule of its own under `at`. */
function parseCss(css: string): Rule[] {
  const text = css.replace(/\/\*[\s\S]*?\*\//g, '')
  const out: Rule[] = []
  const walk = (t: string, at: string): void => {
    let i = 0
    while (i < t.length) {
      const open = t.indexOf('{', i)
      if (open === -1) break
      const selector = t.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < t.length && depth > 0) {
        if (t[j] === '{') depth++
        else if (t[j] === '}') depth--
        j++
      }
      const body = t.slice(open + 1, j - 1)
      if (selector.startsWith('@font-face')) out.push({ at: '@font-face', selector: '', body })
      else if (selector.startsWith('@')) walk(body, `${at}${selector} `)
      else out.push({ at, selector, body })
      i = j
    }
  }
  walk(text, '')
  return out
}

/** a selector list's comma members, each trimmed and its white space folded */
const members = (selector: string): string[] =>
  selector.split(',').map((m) => m.replace(/\s+/g, ' ').trim())

/** the declarations of a rule body, property → value (white space folded) */
const declarations = (body: string): Record<string, string> => {
  const out: Record<string, string> = {}
  for (const d of body.split(';')) {
    const i = d.indexOf(':')
    if (i > 0) out[d.slice(0, i).trim()] = d.slice(i + 1).replace(/\s+/g, ' ').trim()
  }
  return out
}

/** CSS specificity [ids, classes+attributes+pseudo-classes, elements+pseudo-elements];
 *  :not() counts its argument, as the cascade does. */
function specificity(selector: string): [number, number, number] {
  const s = selector.replace(/:not\(([^)]*)\)/g, '$1').replace(/::?[a-z-]+(\([^)]*\))?/g, (m) => {
    return m.startsWith('::') ? ' § ' : m === ':root' ? ' ¤ ' : ' ¤ '
  })
  const ids = (s.match(/#[\w-]+/g) ?? []).length
  const classes = (s.match(/(?:\.[\w-]+|\[[^\]]+\]|¤)/g) ?? []).length
  const elements = (s.match(/(^|[\s>+~(])([a-z][a-z0-9-]*)/gi) ?? []).length + (s.match(/§/g) ?? []).length
  return [ids, classes, elements]
}
const specOf = (sel: string): number[] => {
  const [a, b, c] = specificity(sel)
  return [a, b, c]
}

const mirrorText = src('../internal/reports/assets/brand.css')
const appText = src('src/styles/brand.css')
const mirror = parseCss(mirrorText)
const app = parseCss(appText)

// THE RAISED FORMS (design §7): the mirror's selectors, and the package's
// own selector each answers (read out of the vendored bundle below).
const RAISED: { name: string; re: RegExp; packageSelector: RegExp; packageForm: string }[] = [
  { name: 'the plain :root blocks', re: /^html:root$/, packageSelector: /^:root$/, packageForm: ':root' },
  {
    name: 'the light theme block',
    re: /^html:root:not\(\[data-theme=['"]?dark['"]?\]\)$/,
    packageSelector: /^:root:not\(\[data-theme=['"]?dark['"]?\]\)$/,
    packageForm: ':root:not([data-theme=dark])',
  },
  {
    name: 'the dark theme block',
    re: /^html:root\[data-theme=['"]?dark['"]?\]$/,
    packageSelector: /^:root\[data-theme=['"]?dark['"]?\]$/,
    packageForm: ':root[data-theme=dark]',
  },
  {
    name: 'the two-attribute chip seam rules',
    // the DESCENDANT form — a space after :root: `:root[class*=…]`
    // would ask for the root element to carry the classes (it never does)
    re: /^:root \[class\*='[^']+'\]\[class\*='[^']+'\]$/,
    packageSelector: /^\.styles_[\w-]+__[\w-]+\.styles_[\w-]+__[\w-]+$/,
    packageForm: '.styles_counter__<hash>.styles_status-<status>__<hash>',
  },
  {
    name: 'the tree status bar rule',
    re: /^:root \[class\*='[^']+'\]$/,
    packageSelector: /^\.styles_tree-status-bar__[\w-]+$/,
    packageForm: '.styles_tree-status-bar__<hash>',
  },
]

// THE NOT-RAISED LIST: every mirror selector left where it is, each with
// its reason — a rule here meets no package rule at equal specificity on
// the elements it selects (design §7: "no package rule declares a property
// it declares on the same elements", or it already selects above every
// one of them).
const NOT_RAISED: Record<string, string> = {
  ":root[data-theme='dark'] pre[class*='language-']":
    'the prism dark slab: (0,3,1) over the package\'s own `:root pre[class*=language-]` (0,2,1) and `pre[class*=language-]` (0,1,1) — already above them, whatever the order',
  ":root[data-theme='dark'] pre[class*='language-'] code":
    'the prism dark slab\'s code element: (0,3,2) over the package\'s `pre[class*=language-] code…` token rules at (0,1,2) and lower — already above them',
  ":root[data-theme='dark'] :not(pre) > code[class*='language-']":
    'the prism dark inline-code slab: (0,3,2) over the package\'s `:not(pre)>code[class*=language-]` (0,1,2) — already above it',
  '.code-toolbar > .toolbar':
    'the prism toolbar label: the package\'s own 3.34.1 stylesheet hides it with the same selector and the same value (`.code-toolbar .toolbar{display:none}` in the app bundle) — equal specificity, equal value, the order cannot matter',
}

// THE MOUNT-SPECIFIC declarations (the mirror's, never the app's):
// the type stack and the self-hosted faces under this mount.
const MOUNT_ONLY = new Set(['--font-family', '--font-family-mono', 'font-variant-numeric'])

// THE RECORDED DIVERGENCES: values of the synced theme blocks the mirror
// writes otherwise than the app's brand layer today — pre-existing at the
// 3.34.1 re-vendor (the app's status fills moved in later commits; the
// mirror kept the older hexes) and NOT this change's to move (the brand
// VALUES do not move in update-vendored-allure-report). A ratchet: any
// other divergence reds, and an entry that no longer diverges reds too —
// the list is emptied by a ruling, never carried stale.
const RECORDED_DIVERGENCES = new Set([
  `light --color-status-broken-bg`,
  `light --color-status-broken-on-bg`,
  `light --color-status-failed-bg`,
  `dark --color-status-broken-on-bg`,
  `dark --color-status-failed-bg`,
])

/** the vendored bundle's own CSS rules: the style-loader carries each
 *  stylesheet as a JS string literal inside app-*.js; read the literals
 *  that are CSS and brace-walk them. */
function packageRules(): { selector: string; spec: number[] }[] {
  const dir = join(import.meta.dirname, '..', '..', 'internal', 'reports', 'vendor', 'awesome')
  const out: { selector: string; spec: number[] }[] = []
  const seen = new Set<string>()
  for (const f of readdirSync(dir)) {
    if (!f.endsWith('.js')) continue
    const js = readFileSync(join(dir, f), 'utf8')
    // the loader's CSS strings are JS string literals — single-quoted
    // (inner double quotes bare) or double-quoted (inner single quotes
    // bare) — read both
    const literals = [
      ...[...js.matchAll(/'((?:[^'\\]|\\.)*)'/g)].map((m) => m[1]!.replace(/\\'/g, "'").replace(/\\\\/g, '\\')),
      ...[...js.matchAll(/"((?:[^"\\]|\\.)*)"/g)].map((m) => m[1]!.replace(/\\"/g, '"').replace(/\\\\/g, '\\')),
    ]
    for (const css of literals) {
      if ((css.match(/\{/g) ?? []).length < 3) continue
      for (const rule of parseCss(css)) {
        if (rule.at !== '' || !rule.selector || !rule.body.includes(':')) continue
        for (const one of members(rule.selector)) {
          if (one && !seen.has(one)) {
            seen.add(one)
            out.push({ selector: one, spec: specOf(one) })
          }
        }
      }
    }
  }
  return out
}

describe('the viewer mirror wins by specificity (update-vendored-allure-report design §7)', () => {
  const pkg = packageRules()

  it('the package\'s own selectors are read out of the vendored bundle (the measurement is against the real build)', () => {
    for (const form of RAISED) {
      expect(pkg.some((r) => form.packageSelector.test(r.selector)), `the bundle carries a selector of the form ${form.packageForm}`)
        .toBe(true)
    }
    // the hashed class names of the 3.34.1 build, the ones the seam answers
    expect(pkg.some((r) => /^\.styles_tree-status-bar__[\w-]+$/.test(r.selector))).toBe(true)
    expect(pkg.some((r) => /^\.styles_counter__[\w-]+\.styles_status-failed__[\w-]+$/.test(r.selector))).toBe(true)
    expect(pkg.some((r) => r.selector === ':root:not([data-theme=dark])')).toBe(true)
    expect(pkg.some((r) => r.selector === ':root[data-theme=dark]')).toBe(true)
    expect(pkg.some((r) => r.selector === ':root')).toBe(true)
  })

  it('every mirror selector is a raised form or a listed not-raised rule (M13)', () => {
    const base = mirror.filter((r) => r.at === '')
    expect(base.length, 'the mirror carries base rules').toBeGreaterThan(10)
    for (const rule of base) {
      for (const one of members(rule.selector)) {
        const raised = RAISED.find((f) => f.re.test(one))
        if (raised) continue
        expect(NOT_RAISED[one], `the mirror's ${one} is neither a raised form nor in the not-raised list`).toBeTruthy()
      }
    }
    // and the not-raised list names rules that exist
    const mirrorMembers = new Set(base.flatMap((r) => members(r.selector)))
    for (const one of Object.keys(NOT_RAISED)) {
      expect(mirrorMembers.has(one), `the not-raised list's ${one} is a rule of the mirror`).toBe(true)
    }
  })

  it('every raised form selects strictly above the package\'s own selector it answers', () => {
    for (const form of RAISED) {
      const ours = mirror.filter((r) => r.at === '').flatMap((r) => members(r.selector)).filter((m) => form.re.test(m))
      expect(ours.length, `${form.name}: the mirror carries such rules`).toBeGreaterThan(0)
      const theirs = pkg.filter((r) => form.packageSelector.test(r.selector))
      expect(theirs.length, `${form.name}: the package carries ${form.packageForm}`).toBeGreaterThan(0)
      for (const o of ours) {
        const a = specOf(o)
        for (const t of theirs) {
          const cmp = a[0]! - t.spec[0]! || a[1]! - t.spec[1]! || a[2]! - t.spec[2]!
          expect(cmp, `${form.name}: ${o} [${a}] must out-rank the package's ${t.selector} [${t.spec}]`).toBeGreaterThan(0)
        }
      }
    }
  })

  it('the not-raised rules already select above every package rule on their elements', () => {
    // the prism slabs: the package's own rules for the same elements
    const theirs = pkg.filter((r) => /language-/.test(r.selector) && !/token/.test(r.selector) && !/prism-/.test(r.selector))
    expect(theirs.length).toBeGreaterThan(0)
    for (const one of Object.keys(NOT_RAISED).filter((s) => s.includes('language-'))) {
      const a = specOf(one)
      for (const t of theirs) {
        const cmp = a[0]! - t.spec[0]! || a[1]! - t.spec[1]! || a[2]! - t.spec[2]!
        expect(cmp, `${one} [${a}] must out-rank the package's ${t.selector} [${t.spec}]`).toBeGreaterThan(0)
      }
    }
    // the toolbar rule: the package hides the toolbar itself, the same way
    const same = pkg.find((r) => r.selector === '.code-toolbar .toolbar')
    expect(same, 'the package\'s own stylesheet hides the toolbar (3.34.1)').toBeDefined()
    expect(same!.spec).toEqual(specOf('.code-toolbar > .toolbar'))
  })
})

describe('the viewer mirror\'s values are the app\'s (the SYNC LAW, a ratchet)', () => {
  const norm = (m: string): string => m.replace(/^html:root\b/, ':root').replace(/\[data-theme=["']?dark["']?\]/g, "[data-theme='dark']")
  const declsOf = (rules: Rule[], memberRe: RegExp): Record<string, string> => {
    const out: Record<string, string> = {}
    for (const r of rules) {
      if (r.at !== '') continue
      if (!members(r.selector).some((m) => memberRe.test(norm(m)))) continue
      Object.assign(out, declarations(r.body))
    }
    return out
  }
  const themeOf = (m: string): 'light' | 'dark' | 'root' =>
    m.startsWith(':root') && m.includes('not(') ? 'light' : m.startsWith(':root') && m.includes('dark') ? 'dark' : 'root'

  it('the synced blocks declare the app\'s values, outside the recorded divergences (M10)', () => {
    const seen = new Set<string>()
    for (const r of mirror) {
      if (r.at !== '' || members(r.selector).some((m) => MOUNT_ONLY.has(m))) continue
      for (const one of members(r.selector)) {
        const mine = norm(one)
        // the synced values live in the :root blocks alone; the seam rules
        // carry the mount's own grammar (no synced values)
        if (!mine.startsWith(':root') || mine.includes('[class*=')) continue
        const theirs = declsOf(app, new RegExp(`^${mine.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`))
        const theme = themeOf(mine)
        const ours = declarations(r.body)
        for (const [prop, value] of Object.entries(ours)) {
          if (MOUNT_ONLY.has(prop) || prop.startsWith('--status-label') || prop === 'font-size') continue // the seam rules' own grammar
          const appValue = theirs[prop] ?? (theme === 'root' ? undefined : declsOf(app, /^:root$/)[prop])
          if (appValue === undefined) {
            // the mirror's own role on this mount (a token the app binds elsewhere)
            expect(MOUNT_ONLY.has(prop), `the mirror's ${one} declares ${prop}, which the app's brand layer does not`).toBe(true)
            continue
          }
          const key = `${theme} ${prop}`
          if (value !== appValue) {
            expect(RECORDED_DIVERGENCES.has(key), `the mirror's ${key} = ${value}, the app's ${appValue} — a divergence outside the recorded list (M10)`).toBe(true)
            seen.add(key)
          } else {
            expect(RECORDED_DIVERGENCES.has(key), `${key} no longer diverges — empty the recorded list`).toBe(false)
          }
        }
      }
    }
    expect([...seen].sort()).toEqual([...RECORDED_DIVERGENCES].sort())
  })
})

// A STATUS ICON SHOWS ITS GLYPH IN BOTH THEMES (openspec
// fix-awesome-summary-donut-and-fail-icon P4): a `--tor-*` token read without a
// fallback and declared for one theme only computes to nothing in the other —
// the failed icon's cross was `stroke: none` on dark.
describe('every token of ours the viewer mirror reads in a theme is declared for it', () => {
  /** the theme a rule is scoped to; undefined = it applies in both */
  const themeOf = (selector: string): 'light' | 'dark' | undefined => {
    if (/:not\(\[data-theme=['"]?dark['"]?\]\)/.test(selector)) return 'light'
    return /\[data-theme=['"]?dark['"]?\]/.test(selector) ? 'dark' : undefined
  }
  const rules = mirror.filter((r) => r.at !== '@font-face')

  it('light and dark: none is read undeclared', () => {
    const undeclared: string[] = []
    for (const theme of ['light', 'dark'] as const) {
      const applying = rules.filter((r) => (themeOf(r.selector) ?? theme) === theme)
      // declared: the shared root blocks and the theme's own block
      const declared = new Set(
        applying
          .filter((r) => r.at === '' && (r.selector === 'html:root' || themeOf(r.selector) === theme))
          .flatMap((r) => Object.keys(declarations(r.body))),
      )
      const read = new Set(
        applying.flatMap((r) => [...r.body.matchAll(/var\(\s*(--tor-[\w-]+)\s*\)/g)].map((m) => m[1]!)),
      )
      // the scan is not vacuous: the failed pill's ink is read in both themes
      expect([...read], `${theme}: the scan`).toContain('--tor-status-on-fill')
      undeclared.push(...[...read].filter((t) => !declared.has(t)).map((t) => `${theme} ${t}`))
    }
    expect(undeclared).toEqual([])
  })
})
