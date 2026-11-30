/**
 * TorFullscreen, the body's width law (add-ui-page-anatomy task 1.5: the
 * fullscreen ECharts fold, `fix-fullscreen-echarts`).
 *
 * THE DEFECT this pins: `.tor-fs-body` carried a `fit-content`
 * max-width, a cap that sizes the box BY its content. Every host fills
 * the body with a percentage of it (`width: 100%` for the attachment
 * modal, `min(Npx, 100%)` for the reading columns), and a percentage of
 * a box measured through that same percentage is CYCLIC: the engine
 * treats it as zero while it sizes the box, so the body collapsed to
 * its padding and the content followed it down. Measured before the
 * fold at 1440x900: the body 56px, the ECharts modal body 24px, its
 * canvas 0 by 540 (the quarantined journey `attachments.e2e.ts`,
 * lifted by the same change); a traceback's 860px column, a
 * non-wrapping slab, at 430px.
 *
 * THE LAW: the body IS the viewport's width; the content owns its
 * measure. A reading surface caps its own column, an artifact takes the
 * width it declares.
 *
 * jsdom does no layout, so this gate computes what layout WOULD, the
 * way torFilterHeights.spec.ts does: it reads the component's style
 * block, resolves the --tor-* padding from tokens.css, and runs the
 * width sizing for the three content shapes the hosts use. The model
 * is pinned two-sided: on the capped rule it reproduces the measured
 * numbers above, on the real rule it gives the viewport's width. The
 * journey is the oracle in a browser; this is the fast one that names
 * the rule. A mutant (the cap restored in the SFC) turns it red.
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'

const SFC = readFileSync(`${import.meta.dirname}/../../src/components/ui/TorFullscreen.vue`, 'utf-8')
const STYLE_BLOCK = /<style scoped>\n([\s\S]*)<\/style>/.exec(SFC)?.[1] ?? ''
const TOKENS_CSS = readFileSync(`${import.meta.dirname}/../../src/styles/tokens.css`, 'utf-8')

/** --tor-* definitions from tokens.css (the var resolver's truth) */
const tokenDefs: Record<string, string> = {}
for (const m of TOKENS_CSS.matchAll(/(--tor-[a-zA-Z0-9-]+)\s*:\s*([^;]+);/g)) {
  tokenDefs[m[1]!] = m[2]!.trim()
}

/** every var(--tor-*) replaced by its tokens.css value */
function resolveTokens(v: string): string {
  return v.trim().replace(/var\((--[a-zA-Z0-9-]+)\)/g, (_s, name: string) => tokenDefs[name] ?? '')
}

/** a shorthand's top-level values (whitespace outside every paren) */
function topLevel(v: string): string[] {
  const out: string[] = []
  let depth = 0
  let cur = ''
  for (const ch of v) {
    if (ch === '(') depth++
    if (ch === ')') depth--
    if (/\s/.test(ch) && depth === 0) {
      if (cur) out.push(cur)
      cur = ''
    } else {
      cur += ch
    }
  }
  if (cur) out.push(cur)
  return out
}

/** one rule's declarations as a map, comments stripped (a commented-out
 *  declaration is prose, never a rule) */
function declarations(css: string, selector: string): Record<string, string> {
  const bare = css.replace(/\/\*[\s\S]*?\*\//g, '')
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const body = new RegExp(`(?:^|\\})\\s*${escaped}\\s*\\{([^}]*)\\}`).exec(bare)?.[1]
  if (body === undefined) throw new Error(`no rule for ${selector} in TorFullscreen's style block`)
  const out: Record<string, string> = {}
  for (const decl of body.split(';')) {
    const i = decl.indexOf(':')
    if (i > 0) out[decl.slice(0, i).trim()] = decl.slice(i + 1).trim()
  }
  return out
}

/** the body's horizontal padding in px (border-box: the declared width
 *  carries it), from the `padding` shorthand's left/right value */
function paddingHorizontal(decls: Record<string, string>): number {
  const parts = topLevel(resolveTokens(decls.padding ?? '0'))
  // CSS shorthand order: top, right, bottom, left (the 3-value form
  // repeats the right value on the left)
  const [top = '0', right = top, bottom = top, left = right] = parts
  void bottom
  const px = (s: string): number => (s === '0' ? 0 : s.endsWith('px') ? Number.parseFloat(s) : 0)
  return px(left) + px(right)
}

/** what the host puts in the body, by content shape */
type Content =
  /** a `width: 100%` box with no intrinsic content (the attachment
   *  modal around a canvas): its own padding is its only width */
  | { shape: 'percentage'; ownPadding: number }
  /** `min(cap, 100%)` around a NON-wrapping slab (a traceback): its
   *  longest line is both its min- and max-content */
  | { shape: 'slab'; cap: number; longestLine: number }
  /** `min(cap, 100%)` around wrapping prose: the longest word is its
   *  min-content, the unwrapped text (wider than any viewport) its max */
  | { shape: 'prose'; cap: number; longestWord: number; unwrapped: number }

/** the content's min- and max-content widths under a CYCLIC percentage
 *  (the engine reads the percentage as auto here: the content's own
 *  intrinsic width, capped by the cap) */
function contentWidths(c: Content): { min: number; max: number } {
  if (c.shape === 'percentage') return { min: c.ownPadding, max: c.ownPadding }
  if (c.shape === 'slab') return { min: Math.min(c.cap, c.longestLine), max: Math.min(c.cap, c.longestLine) }
  return { min: Math.min(c.cap, c.longestWord), max: Math.min(c.cap, c.unwrapped) }
}

/** the body's border-box width, as the engine would size it in a column
 *  flex container `viewport` wide (box-sizing: border-box) */
function bodyWidth(decls: Record<string, string>, content: Content, viewport: number): number {
  const pad = paddingHorizontal(decls)
  const declared = (decls.width ?? 'auto').trim()
  const base = declared === '100%' ? viewport : Number.NaN
  const cap = (decls['max-width'] ?? 'none').trim()
  if (cap === 'none' || cap === '') return base
  if (cap !== 'fit-content') return Number.NaN // min-content / max-content: not this component's story
  const available = viewport - pad
  const { min, max } = contentWidths(content)
  // fit-content = min(max-content, max(min-content, available))
  return Math.min(max, Math.max(min, available)) + pad
}

const BODY = declarations(STYLE_BLOCK, '.tor-fs-body')
const VIEWPORT = 1440 // the journey's viewport (1440x900)
/** the capped rule the fold removed: the same declarations plus the cap */
const CAPPED: Record<string, string> = { ...BODY, 'max-width': 'fit-content' }

const ARTIFACT: Content = { shape: 'percentage', ownPadding: 24 } // .att-modal-body: space-3 twice
const TRACEBACK: Content = { shape: 'slab', cap: 860, longestLine: 430 } // .tbv-full-body
const DESCRIPTION: Content = { shape: 'prose', cap: 760, longestWord: 90, unwrapped: 9000 } // .desc-full-body

describe('TorFullscreen: the body takes the viewport\'s width (the fullscreen ECharts fold)', () => {
  it('the body claims the panel\'s width and declares NO intrinsic max-width (the cap is gone)', () => {
    expect(BODY.width, '.tor-fs-body\'s declared width').toBe('100%')
    expect(BODY['max-width'] ?? 'none', '.tor-fs-body\'s max-width: a fit-content cap here sizes the body by its content and makes every width: 100% inside it cyclic').toBe('none')
  })

  it('the law in the model: whatever the content, the body is the viewport wide', () => {
    expect(bodyWidth(BODY, ARTIFACT, VIEWPORT), 'an artifact body (width: 100%)').toBe(VIEWPORT)
    expect(bodyWidth(BODY, TRACEBACK, VIEWPORT), 'a reading column around a slab').toBe(VIEWPORT)
    expect(bodyWidth(BODY, DESCRIPTION, VIEWPORT), 'a reading column around prose').toBe(VIEWPORT)
  })

  it('the model is honest, two-sided: on the capped rule it reproduces the measured defect (56 and 24 and a 0 canvas; 462)', () => {
    const body = bodyWidth(CAPPED, ARTIFACT, VIEWPORT)
    expect(body, 'the capped body around the ECharts modal').toBe(56)
    const artifact = body - paddingHorizontal(BODY) // width: 100% of the body's content box
    expect(artifact, '.att-modal-body under the cap').toBe(24)
    expect(artifact - ARTIFACT.ownPadding, 'the canvas under the cap: 100% of a box that is padding alone').toBe(0)
    expect(bodyWidth(CAPPED, TRACEBACK, VIEWPORT), 'the capped body around a traceback').toBe(462)
    // prose kept its column under the cap (the body shrink-wrapped AROUND
    // the column; the column itself still read its 760): the cap was
    // harmless here, which is why only the chart and the slabs showed it
    const proseBody = bodyWidth(CAPPED, DESCRIPTION, VIEWPORT)
    expect(proseBody - paddingHorizontal(BODY), "the description's column under the cap").toBe(760)
  })

  it('the mounted primitive: the slot renders inside the body, the one element the law is written for', () => {
    const host = mount(TorFullscreen, {
      props: { open: true, title: 'Artifact' },
      slots: { default: '<div data-testid="the-artifact" style="width: 100%">chart</div>' },
      attachTo: document.body,
    })
    const body = document.querySelector('[data-testid="tor-fullscreen"] [data-testid="tor-fullscreen-body"]')
    expect(body, 'the panel\'s body (data-testid tor-fullscreen-body) under the panel').toBeTruthy()
    expect(body?.querySelector('[data-testid="the-artifact"]'), 'the artifact is the body\'s child').toBeTruthy()
    host.unmount()
  })
})
