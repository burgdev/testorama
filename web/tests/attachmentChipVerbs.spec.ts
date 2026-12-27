/**
 * attachmentChipVerbs (openspec fix-narrow-tier-overflow, item 3; design 1.3,
 * the unit pins P3.1 and P3.2): the Attachments chip's island verbs are
 * NAMED, and the chip's floor stands on the POINTER's media, never a width
 * line.
 *
 * THE FINDING (design 0, item 3): every island verb was a PreactIsland whose
 * `island-props` passed no `title` and no `aria-label` (the wrapper span
 * carried the text), so axe's `button-name` fired critical on every mount —
 * 2 for a text file, 3 for CSV or HTML — at 390 touch, 820 touch, 1024 touch
 * and 1440; and the chip's floor rules stood under `@media (max-width:
 * 640px)`, a width line: at 820 touch (the sheet) and 1024 touch (the plane)
 * they never fired, and the verbs hit 24 by 24.
 *
 * THE RULING: (a) every island VERB mount in the file passes `title` and
 * `'aria-label'` with the text its wrapper carried (the house's pattern:
 * ResultErrorBlock, TracebackView, RunGlobalsFold), and the wrapper's own
 * `:title` goes (one tooltip); the row's four by source (the rendered or
 * source switch, the syntax toggle, fullscreen, download: a cell renders
 * three at once, two for a plain text file) and the fullscreen header's
 * three take the names; the VIEWER mounts (MarkdownPreview, CodeViewer,
 * the image comparison: they stand in the one view, AttachmentPreview.vue,
 * since openspec fix-attachment-viewer-ux; the Markdown one is drawn by the
 * late part late/MarkdownText.vue since openspec improve-web-performance, R6)
 * are no verbs and carry neither. (b) The four floor
 * declarations move under `@media (pointer: coarse)`; `.att-mime`'s
 * `max-width: 12ch` stays on the width line.
 *
 * A SOURCE READ (jsdom lays nothing out and no single render shows all seven
 * mounts): the template's AST through the real SFC parser (`vue/compiler-sfc`,
 * the compareAnatomy precedent), each PreactIsland's `comp` and the KEYS of
 * its `island-props` object literal (split at the commas outside every
 * bracket and quote: a template literal's own colon is no key separator).
 * The page is report-attachments-sheet.e2e.ts (P3.3).
 *
 * THE MUTANTS (design 5): m3-a one verb's two keys dropped (named per verb);
 * m3-b the floor moved back to the width line; m3-c the floor ungated;
 * m3-d the wrapper's title kept.
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { parse } from 'vue/compiler-sfc'

const FILE = 'src/components/report/AttachmentChip.vue'
const source = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8')
const { descriptor } = parse(source, { filename: FILE })

type Loc = { start: { line: number } }
type Prop = { type: number; name: string; arg?: { content?: string }; exp?: { content?: string }; value?: { content?: string }; loc?: Loc }
type Node = { type: number; tag?: string; props?: Prop[]; children?: Node[]; loc?: Loc; parent?: Node }

/** the one view of a file, where the viewers mount */
const VIEW = 'src/components/report/AttachmentPreview.vue'
const viewDescriptor = parse(readFileSync(join(import.meta.dirname, '..', VIEW), 'utf8'), { filename: VIEW }).descriptor
/** the late part the view's Markdown document is drawn by */
const LATE = 'src/components/late/MarkdownText.vue'
const lateDescriptor = parse(readFileSync(join(import.meta.dirname, '..', LATE), 'utf8'), { filename: LATE }).descriptor

/** every element with its ancestors (the root first) */
const elementsOf = (from: unknown) => {
  const out: { node: Node; ancestors: Node[] }[] = []
  ;(function walk(n: Node, ancestors: Node[]) {
    if (n.type === 1) out.push({ node: n, ancestors })
    for (const c of n.children ?? []) walk(c, n.type === 1 ? [...ancestors, n] : ancestors)
  })(from as Node, [])
  return out
}
const elements = elementsOf(descriptor.template!.ast)

/** an element's `:name="…"` binding expression (null when the element carries no such binding) */
const bind = (n: Node, name: string): string | null => (n.props ?? []).find((p) => p.type === 7 && p.name === 'bind' && p.arg?.content === name)?.exp?.content ?? null
/** an element's `title` (bound or static) */
const titleAttr = (n: Node): Prop | undefined => (n.props ?? []).find((p) => (p.type === 6 && p.name === 'title') || (p.type === 7 && p.name === 'bind' && p.arg?.content === 'title'))

/** the KEYS of an object literal's top-level properties: the text between its
 *  braces split at the commas outside every bracket, quote and template
 *  literal; each part's key is the text before its first colon outside the
 *  quotes (`'aria-label'` unquoted) */
function objectKeys(literal: string): string[] {
  // an expression that is no object literal (a script-side constant) has no keys of its own here
  if (!/^\{[\s\S]*\}$/.test(literal.trim())) return []
  const inner = literal.trim().replace(/^\{/, '').replace(/\}$/, '')
  const parts: string[] = []
  let depth = 0
  let quote: string | null = null
  let part = ''
  for (let i = 0; i < inner.length; i++) {
    const ch = inner[i]!
    if (quote) {
      part += ch
      if (ch === '\\') part += inner[++i] ?? ''
      else if (ch === quote) quote = null
      continue
    }
    if (ch === "'" || ch === '"' || ch === '`') quote = ch
    else if (ch === '(' || ch === '{' || ch === '[') depth++
    else if (ch === ')' || ch === '}' || ch === ']') depth--
    if (ch === ',' && depth === 0) {
      parts.push(part)
      part = ''
      continue
    }
    part += ch
  }
  if (part.trim()) parts.push(part)
  const keys: string[] = []
  for (const p of parts) {
    let q: string | null = null
    let key = ''
    for (const ch of p) {
      if (q) {
        if (ch === q) q = null
        key += ch
        continue
      }
      if (ch === "'" || ch === '"') q = ch
      if (ch === ':') break
      key += ch
    }
    keys.push(key.trim().replace(/^['"]|['"]$/g, '').trim())
  }
  return keys
}

interface Island {
  comp: string
  keys: string[]
  line: number
  /** the row's actions cluster or the fullscreen header's */
  where: 'row' | 'header' | 'viewer' | 'elsewhere'
  /** the wrapper span around the island carrying a title of its own (bound or static) */
  wrapperTitle: string | null
}
const islands: Island[] = []
for (const { node, ancestors } of [...elements, ...elementsOf(viewDescriptor.template!.ast), ...elementsOf(lateDescriptor.template!.ast)]) {
  if (node.tag !== 'PreactIsland') continue
  const comp = bind(node, 'comp') ?? ''
  const props = bind(node, 'island-props')
  const inActions = ancestors.some((a) => a.tag === 'span' && (a.props ?? []).some((p) => p.name === 'class' && p.value?.content === 'att-actions'))
  // `<template #actions>` is a slot directive whose argument is the slot's name
  const inHeader = ancestors.some((a) => a.tag === 'template' && (a.props ?? []).some((p) => p.name === 'slot' && (p.arg?.content ?? p.value?.content) === 'actions'))
  const wrapper = ancestors.find((a) => a.tag === 'span' && titleAttr(a))
  islands.push({
    comp,
    keys: props ? objectKeys(props) : [],
    line: node.loc!.start.line,
    where: comp === 'IconButton' ? (inActions ? 'row' : inHeader ? 'header' : 'elsewhere') : 'viewer',
    wrapperTitle: wrapper ? titleAttr(wrapper)!.exp?.content ?? titleAttr(wrapper)!.value?.content ?? null : null,
  })
}
const verbs = islands.filter((i) => i.comp === 'IconButton')
const viewers = islands.filter((i) => i.comp !== 'IconButton')
/** the view switch is a button of our own: the package's button cannot repair a
 *  glyph without a viewBox (openspec fix-attachment-viewer-ux) */
const switches = elements.filter(({ node }) => node.tag === 'button' && (node.props ?? []).some((p) => p.name === 'class' && /\batt-switch\b/.test(p.value?.content ?? '')))

/** the verb's name for the report: its mount's line and the icon it passes */
const verbName = (i: Island): string => `${i.where} mount at line ${i.line}`

// ── the style ─────────────────────────────────────────────────────────────
const style = descriptor.styles.map((s) => s.content).join('\n')
const blanked = style.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))
/** every `@media (<query>) { … }` body in the sheet (the query verbatim) */
function mediaBodies(): { query: string; body: string }[] {
  const out: { query: string; body: string }[] = []
  const re = /@media([^{]+)\{/g
  for (const m of blanked.matchAll(re)) {
    const open = m.index! + m[0].length - 1
    let depth = 0
    for (let i = open; i < blanked.length; i++) {
      if (blanked[i] === '{') depth++
      else if (blanked[i] === '}' && --depth === 0) {
        out.push({ query: m[1]!.trim(), body: blanked.slice(open + 1, i) })
        break
      }
    }
  }
  return out
}
const COARSE = '(pointer: coarse)'
/** the rules `selector { declarations }` of one block, their declarations as a set */
function rulesOf(text: string): Record<string, Set<string>> {
  const out: Record<string, Set<string>> = {}
  for (const m of text.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const sel = m[1]!.trim().replace(/\s+/g, ' ')
    out[sel] = new Set([...(out[sel] ?? []), ...m[2]!.split(';').map((d) => d.trim().replace(/\s+/g, ' ')).filter(Boolean)])
  }
  return out
}
/** the style OUTSIDE every media block (what the cascade paints on a fine pointer at every width) */
const outsideMedia = blanked.replace(/@media[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/g, (m) => m.replace(/[^\n]/g, ' '))

describe('the Attachments chip\'s island verbs are named (fix-narrow-tier-overflow, item 3; P3.1): a source read of every mount', () => {
  it('P1 the read is not vacuous: five IconButton mounts (the row\'s three and the fullscreen header\'s two), two switch buttons and four viewer mounts', () => {
    expect(verbs.map((v) => v.where).sort(), 'the row\'s three and the header\'s two').toEqual(['header', 'header', 'row', 'row', 'row'])
    expect(switches, 'the view switch, in the row and in the header').toHaveLength(2)
    expect(viewers.map((v) => v.comp).sort(), 'the viewers of the one view: MarkdownPreview, the image comparison, and CodeViewer in the row and in the dialog').toEqual(['CodeViewer', 'CodeViewer', 'ImageDiff', 'MarkdownPreview'])
    expect(islands.some((i) => i.where === 'elsewhere'), 'no verb stands outside the two clusters the design names (a mount elsewhere is a fold for the master)').toBe(false)
  })

  it('P3.1: every IconButton mount passes title AND aria-label in its island-props (the row\'s three and the fullscreen header\'s two); the viewer mounts carry neither; no wrapper span carries a title beside a verb', () => {
    for (const v of verbs) {
      expect(v.keys, `${verbName(v)} passes title (m3-a: one verb's two keys dropped)`).toContain('title')
      expect(v.keys, `${verbName(v)} passes aria-label`).toContain('aria-label')
    }
    for (const v of viewers) {
      expect(v.keys, `the viewer ${v.comp} at line ${v.line} passes no title (it is no verb)`).not.toContain('title')
      expect(v.keys, `the viewer ${v.comp} at line ${v.line} passes no aria-label`).not.toContain('aria-label')
    }
    const wrappers = verbs.filter((v) => v.wrapperTitle !== null)
    expect(wrappers.map(verbName), 'no wrapper span carries a title of its own beside a verb (m3-d keeps it: one tooltip, the verb\'s)').toEqual([])
  })

  it('P3.1: the two switch buttons are named by the one computed label', () => {
    for (const { node } of switches) {
      expect(bind(node, 'title')).toBe('switchLabel')
      expect(bind(node, 'aria-label')).toBe('switchLabel')
    }
  })

  it('P3.1 (the names): each verb\'s two keys carry ONE text expression (the accessible name is the tooltip\'s), and the texts are the ones the wrappers carried at the tip', () => {
    const literalOf = (v: Island): string => bind(elements.find(({ node }) => node.tag === 'PreactIsland' && node.loc!.start.line === v.line)!.node, 'island-props')!
    /** `key: <expression>`: the expression from the key's colon to the next comma outside every bracket and quote (a template literal's `${…}` braces and a ternary's colon are inside it) */
    const valueOf = (literal: string, key: string): string => {
      const flat = literal.replace(/\s+/g, ' ')
      const at = flat.search(new RegExp(`(?:\\{|,)\\s*'?${key.replace(/[-]/g, '\\-')}'?\\s*:`))
      if (at === -1) return ''
      let i = flat.indexOf(':', at)
      let depth = 0
      let quote: string | null = null
      let out = ''
      for (i++; i < flat.length; i++) {
        const ch = flat[i]!
        if (quote) {
          out += ch
          if (ch === quote) quote = null
          continue
        }
        if (ch === "'" || ch === '"' || ch === '`') quote = ch
        else if (ch === '(' || ch === '{' || ch === '[') depth++
        else if (ch === ')' || ch === '}' || ch === ']') {
          if (depth === 0) break
          depth--
        } else if (ch === ',' && depth === 0) break
        out += ch
      }
      return out.trim()
    }
    const all: string[] = []
    for (const v of verbs) {
      const literal = literalOf(v)
      const title = valueOf(literal, 'title')
      const label = valueOf(literal, 'aria-label')
      expect(title, `${verbName(v)}: its title is a text expression`).not.toBe('')
      expect(label, `${verbName(v)}: its aria-label is a text expression`).not.toBe('')
      expect(label, `${verbName(v)}: the accessible name is the tooltip's text`).toBe(title)
      all.push(title)
    }
    // the texts by source, the wrappers' own at the tip: the syntax toggle (twice), fullscreen, the two downloads.
    // The two state-dependent texts are the component's computed labels (one expression feeding both keys of both mounts)
    expect(all.filter((t) => t === 'syntaxLabel'), 'the syntax toggle names the highlight state (the row and the header): the computed label').toHaveLength(2)
    expect(all.filter((t) => t === '`Open ${name} fullscreen`'), 'fullscreen names the file (the row)').toHaveLength(1)
    expect(all.filter((t) => t === '`Download ${name} (${sizeText})`'), "the row's download names the file and its size").toHaveLength(1)
    expect(all.filter((t) => t === '`Download ${name}`'), "the header's download names the file").toHaveLength(1)
  })
})

describe('the Attachments chip\'s floor stands on the pointer\'s media (fix-narrow-tier-overflow, item 3; P3.2): a source read of the style', () => {
  const FLOOR = ['.att-row', '.att-main', '.att-actions', '.att-actions :deep(button)']

  it('P3.2: the four floor declarations stand under (pointer: coarse) and under no width line; .att-mime\'s max-width under (max-width: 640px) alone', () => {
    const media = mediaBodies()
    const coarse = media.filter((m) => m.query === COARSE)
    expect(coarse, 'one coarse block (m3-c ungates the floor)').toHaveLength(1)
    const coarseRules = rulesOf(coarse[0]!.body)
    expect(coarseRules['.att-row'], 'the row stands 44 tall under a coarse pointer').toEqual(new Set(['min-height: 44px']))
    expect(coarseRules['.att-main'], 'the main verb stands 44 tall').toEqual(new Set(['min-height: 44px']))
    expect(coarseRules['.att-actions'], 'the verbs stretch the row, no gap').toEqual(new Set(['gap: 0', 'align-self: stretch']))
    expect(coarseRules['.att-actions :deep(button)'], 'each verb stands 44 by 44').toEqual(new Set(['min-width: 44px', 'min-height: 44px']))
    // the width lines carry NONE of the floor (m3-b moves it back to the width line)
    const widthLines = media.filter((m) => /max-width|min-width/.test(m.query))
    expect(widthLines.map((m) => m.query), 'the width line is the compact tier\'s alone').toEqual(['(max-width: 640px)'])
    for (const m of widthLines) {
      const rules = rulesOf(m.body)
      for (const sel of FLOOR) expect(rules[sel], `${sel} stands under no width line (${m.query})`).toBeUndefined()
    }
    expect(rulesOf(widthLines[0]!.body)['.att-mime'], "the info column's trim stays on the width line").toEqual(new Set(['max-width: 12ch']))
    // and nothing of the floor outside every media block
    const bare = rulesOf(outsideMedia)
    for (const sel of FLOOR) expect([...(bare[sel] ?? [])].filter((d) => /min-(width|height): 44px|align-self: stretch|^gap: 0$/.test(d)), `${sel} carries no floor outside a media block`).toEqual([])
    // the fine pointer keeps the row as written (32 tall, the 24px verbs)
    expect(bare['.att-row']?.has('min-height: 32px'), 'the row\'s own 32px stands').toBe(true)
    expect(bare['.att-mime']?.has('max-width: 18ch'), 'the mime column keeps its own cap').toBe(true)
  })
})
