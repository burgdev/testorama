/**
 * controlLook (openspec refine-control-look; design "What each cell pins",
 * U1 and U2): the shared off-control rules read from the sources. U3 (the
 * token pairs through the contrast gate's own reader) stands in
 * statusContrast.spec.ts, where that reader lives.
 *
 * U1: the shared `:disabled` rules in brand.css outrank every other
 *     `:disabled` rule of the corpus (a scoped sheet's carries Vue's
 *     attribute), so no component's own opacity or ink survives. Mutant
 *     M10: `:disabled` written three times.
 * U2: every native button with a `disabled` binding that paints neither a
 *     fill nor a border at rest is on the dimmed list, or is one of the
 *     named exceptions. Mutant M11: a class taken off the list.
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

const webDir = join(import.meta.dirname, '..')
const srcDir = join(webDir, 'src')

const blankComments = (css: string): string => css.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))

/** split on the separator OUTSIDE every bracket and quote */
function splitTop(text: string, separator: RegExp): string[] {
  const parts: string[] = []
  let part = ''
  let depth = 0
  let quote = ''
  for (const ch of text) {
    if (quote) {
      part += ch
      if (ch === quote) quote = ''
      continue
    }
    if (ch === "'" || ch === '"') quote = ch
    else if (ch === '(' || ch === '[') depth++
    else if (ch === ')' || ch === ']') depth--
    if (depth === 0 && !quote && separator.test(ch)) {
      parts.push(part)
      part = ''
      continue
    }
    part += ch
  }
  parts.push(part)
  return parts.map((p) => p.trim()).filter(Boolean)
}

interface Rule {
  selector: string
  body: string
}

/** every style rule of a sheet; at-rules are entered, keyframes' steps skipped */
function rulesOf(css: string): Rule[] {
  const text = blankComments(css)
  const out: Rule[] = []
  const stack: string[] = []
  let buf = ''
  for (const ch of text) {
    if (ch === '{') {
      stack.push(buf.trim())
      buf = ''
    } else if (ch === '}') {
      const selector = stack.pop() ?? ''
      const keyframes = stack.some((s) => s.startsWith('@keyframes'))
      if (selector && !selector.startsWith('@') && !keyframes) {
        out.push({ selector: selector.replace(/\s+/g, ' '), body: buf.trim() })
      }
      buf = ''
    } else if (ch === ';' && stack.length === 0) {
      buf = ''
    } else {
      buf += ch
    }
  }
  return out
}

type Spec = [number, number, number]
const add = (a: Spec, b: Spec): Spec => [a[0] + b[0], a[1] + b[1], a[2] + b[2]]
const compare = (a: Spec, b: Spec): number => a[0] - b[0] || a[1] - b[1] || a[2] - b[2]

/** the index of the bracket that closes the one opened at `open` */
function closing(text: string, open: number): number {
  let depth = 0
  for (let i = open; i < text.length; i++) {
    if (text[i] === '(') depth++
    else if (text[i] === ')' && --depth === 0) return i
  }
  return text.length - 1
}

/** selector specificity: :is/:not/:has count their strongest argument,
 *  :where counts nothing, :deep/:global count their argument */
function specificity(selector: string): Spec {
  let total: Spec = [0, 0, 0]
  let i = 0
  const ident = (): string => {
    const m = /^(?:\\.|[\w-])+/.exec(selector.slice(i))
    const word = m ? m[0] : ''
    i += word.length
    return word
  }
  while (i < selector.length) {
    const ch = selector[i]!
    if (ch === '#') {
      i++
      ident()
      total = add(total, [1, 0, 0])
    } else if (ch === '.') {
      i++
      ident()
      total = add(total, [0, 1, 0])
    } else if (ch === '[') {
      i = selector.indexOf(']', i) + 1
      total = add(total, [0, 1, 0])
    } else if (ch === ':') {
      const element = selector[i + 1] === ':'
      i += element ? 2 : 1
      const name = ident()
      let argument: string | null = null
      if (selector[i] === '(') {
        const end = closing(selector, i)
        argument = selector.slice(i + 1, end)
        i = end + 1
      }
      if (name === 'where') continue
      if (argument !== null && ['is', 'not', 'has', 'deep', 'global', 'slotted'].includes(name)) {
        const strongest = splitTop(argument, /,/)
          .map(specificity)
          .sort(compare)
          .at(-1)
        total = add(total, strongest ?? [0, 0, 0])
      } else {
        total = add(total, element ? [0, 0, 1] : [0, 1, 0])
      }
    } else if (/[a-zA-Z]/.test(ch)) {
      ident()
      total = add(total, [0, 0, 1])
    } else {
      i++
    }
  }
  return total
}

interface Source {
  rel: string
  template: string
  rules: (Rule & { scoped: boolean })[]
}

function corpus(): Source[] {
  return readdirSync(srcDir, { recursive: true, encoding: 'utf8' })
    .filter((rel) => rel.endsWith('.vue') || rel.endsWith('.css'))
    .sort()
    .map((rel) => {
      const text = readFileSync(join(srcDir, rel), 'utf8')
      if (rel.endsWith('.css')) {
        return { rel, template: '', rules: rulesOf(text).map((r) => ({ ...r, scoped: false })) }
      }
      const a = text.indexOf('<template')
      const b = text.lastIndexOf('</template>')
      const rules: (Rule & { scoped: boolean })[] = []
      for (const m of text.matchAll(/<style\b([^>]*)>([\s\S]*?)<\/style>/g)) {
        const scoped = /\bscoped\b/.test(m[1]!)
        rules.push(...rulesOf(m[2]!).map((r) => ({ ...r, scoped })))
      }
      return { rel, template: a === -1 ? '' : text.slice(a, b).replace(/<!--[\s\S]*?-->/g, ''), rules }
    })
}

const SOURCES = corpus()

/** the shared off rules: brand.css's rules that write `:disabled` as a run */
function sharedOffRules(): Rule[] {
  const brand = SOURCES.find((s) => s.rel === 'styles/brand.css')!
  return brand.rules.filter((r) => r.selector.includes(':disabled:disabled'))
}

/** true when the part selects a DISABLED element (`:not(:disabled)` does not) */
function selectsDisabled(part: string): boolean {
  let rest = part
  for (let at = rest.indexOf(':not('); at !== -1; at = rest.indexOf(':not(')) {
    rest = rest.slice(0, at) + rest.slice(closing(rest, at + 4) + 1)
  }
  return rest.includes(':disabled')
}

describe('the shared off rules outrank every other disabled rule (refine-control-look, U1)', () => {
  it('the solid, dimmed, chosen and parts rules stand in brand.css, and each is stronger than every other :disabled rule of the sources', () => {
    const shared = sharedOffRules()
    expect(shared.length, 'the shared off rules in brand.css: solid, dimmed, chosen, parts').toBe(4)
    const others: { where: string; spec: Spec }[] = []
    for (const source of SOURCES) {
      for (const rule of source.rules) {
        if (source.rel === 'styles/brand.css' && shared.some((s) => s.selector === rule.selector)) continue
        for (const part of splitTop(rule.selector, /,/)) {
          if (!selectsDisabled(part)) continue
          // Vue adds one attribute to a scoped selector
          const spec = source.rel.endsWith('.vue') && rule.scoped ? add(specificity(part), [0, 1, 0]) : specificity(part)
          others.push({ where: `${source.rel}: ${part}`, spec })
        }
      }
    }
    expect(others.length, 'the corpus was read').toBeGreaterThan(40)
    const strongest = [...others].sort((a, b) => compare(a.spec, b.spec)).at(-1)!
    for (const rule of shared) {
      for (const part of splitTop(rule.selector, /,/)) {
        const spec = specificity(part)
        const losers = others.filter((o) => compare(o.spec, spec) >= 0).map((o) => `${o.where} (${o.spec})`)
        expect(losers, `${part} (${spec}) is not above: the strongest other rule is ${strongest.where} (${strongest.spec})`).toEqual([])
      }
    }
  })
})

// ── U2 ───────────────────────────────────────────────────────────────────

interface Button {
  where: string
  classes: string[]
  role: string
}

/** every native <button> of a template that can be disabled */
function disabledButtons(source: Source): Button[] {
  const out: Button[] = []
  const tags = source.template.matchAll(/<button\b((?:"[^"]*"|'[^']*'|[^>"'])*)>/g)
  for (const m of tags) {
    const attrs = m[1]!
    if (!/(?:^|\s):?disabled(?=[\s=/]|$)/.test(attrs)) continue
    const classes = /(?:^|\s)class="([^"]*)"/.exec(attrs)?.[1]?.split(/\s+/).filter(Boolean) ?? []
    const role = /(?:^|\s)role="([^"]*)"/.exec(attrs)?.[1] ?? ''
    out.push({ where: `${source.rel}: <button class="${classes.join(' ')}">`, classes, role })
  }
  return out
}

/** the classes of a compound, or null when the compound carries a state (a
 *  pseudo, an attribute) and so is no resting rule */
function restingClasses(compound: string): { element: string; classes: string[] } | null {
  if (/[:[]/.test(compound)) return null
  return {
    element: /^[a-zA-Z][\w-]*/.exec(compound)?.[0] ?? '',
    classes: [...compound.matchAll(/\.([\w-]+)/g)].map((c) => c[1]!),
  }
}

const STATE_CLASSES = new Set(['on', 'active', 'sel', 'open', 'selected', 'current', 'pressed'])

/** does the button paint a box at rest: a fill or a border, by the rules of
 *  its own file and the global sheets (the last of the strongest wins) */
function boxedAtRest(source: Source, button: Button): boolean {
  const sheets = [...SOURCES.filter((s) => s.rel.endsWith('.css')), source]
  const matches: { spec: Spec; order: number; body: string }[] = []
  let order = 0
  for (const sheet of sheets) {
    for (const rule of sheet.rules) {
      order++
      for (const part of splitTop(rule.selector, /,/)) {
        const compound = splitTop(part.replace(/:deep\(([^()]*)\)/g, '$1'), /[\s>+~]/).at(-1) ?? ''
        const rest = restingClasses(compound)
        if (!rest) continue
        if (rest.element && rest.element !== 'button') continue
        // a bare element or universal compound is not the button's own look
        if (!rest.classes.length) continue
        if (rest.classes.some((c) => STATE_CLASSES.has(c) || !button.classes.includes(c))) continue
        matches.push({ spec: specificity(part), order, body: rule.body })
      }
    }
  }
  // no rule of its own: the browser's button, which has both
  if (!matches.length) return true
  matches.sort((a, b) => compare(a.spec, b.spec) || a.order - b.order)
  let fill: boolean | null = null
  let pageFill = false
  let border: boolean | null = null
  const paints = (value: string): boolean => !/^(?:none|transparent|inherit|unset|0(?:px)?(?:\s+none)?)\b/.test(value) && !/\btransparent\b/.test(value)
  for (const { body } of matches) {
    for (const declaration of splitTop(body, /;/)) {
      const at = declaration.indexOf(':')
      const property = declaration.slice(0, at).trim()
      const value = declaration.slice(at + 1).trim()
      if (property === 'background' || property === 'background-color') {
        fill = paints(value)
        pageFill = /^var\(--color-bg-(?:canvas|primary|raised|overlay)\)$/.test(value)
      }
      else if (property === 'border') border = paints(value)
      else if (property === 'border-color') border = border === null ? null : paints(value)
    }
  }
  // a page surface's own colour without a border is no box: the button sits on that surface
  if (border === false && pageFill) return false
  // a property no rule declares keeps the browser's own paint
  return (fill ?? true) || (border ?? true)
}

/** the dimmed list, read from the shared dimmed rule's own `:is(…)` */
function dimmedList(): string[] {
  const dimmed = sharedOffRules().find((r) => /opacity\s*:\s*0\.7/.test(r.body))
  if (!dimmed) return []
  const at = dimmed.selector.lastIndexOf(":is([role='tab']")
  if (at === -1) return []
  return splitTop(dimmed.selector.slice(at + 4, closing(dimmed.selector, at + 3)), /,/)
}

/** U2's two named exceptions, each a bare text button that is off only while
 *  a request runs and then shows a grey box: the "Load more" buttons, a
 *  `.ghost` other sheets draw with a box */
const ACCEPTED = [
  'components/cases/CaseChangelogPanel.vue: <button class="ghost more tor-hit">',
  'components/cases/CaseCommentsPanel.vue: <button class="ghost tor-hit">',
]

describe('every unboxed button that can be disabled is on the dimmed list (refine-control-look, U2)', () => {
  it('the list is read from the dimmed rule, and no unboxed disabled button stands outside it', () => {
    const list = dimmedList()
    expect(list, 'the dimmed rule names its list').toContain('.iconbtn')
    // an entry is a role or a compound of classes (`.action.quiet`)
    const listed = (b: Button): boolean =>
      list.some((entry) =>
        entry.startsWith('[') ? entry === `[role='${b.role}']` : entry.slice(1).split('.').every((c) => b.classes.includes(c)),
      )
    const unboxed: Button[] = []
    let read = 0
    for (const source of SOURCES) {
      if (!source.template) continue
      for (const button of disabledButtons(source)) {
        read++
        if (!boxedAtRest(source, button)) unboxed.push(button)
      }
    }
    expect(read, 'the templates were read').toBeGreaterThan(80)
    const outside = unboxed.filter((b) => !listed(b) && !ACCEPTED.includes(b.where)).map((b) => b.where)
    console.log(`U2: ${read} disabled-capable buttons, ${unboxed.length} unboxed at rest: ${unboxed.map((b) => b.classes.join('.') || b.where).join(', ')}`)
    expect(outside, 'unboxed disabled-capable buttons that are not on the dimmed list').toEqual([])
  })
})
