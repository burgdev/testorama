/**
 * THE TAGS ROW's BASE RULE REACHES THE BUILT PAGE (openspec
 * fix-phone-tier-report-and-picker-defects, design 7 / task 7.3; the
 * design-system delta's scenario "The tags row's base rule reaches the built
 * page").
 *
 * THE FINDING (measured on the tip, phn-spec-logs/cont/item7-tags-row):
 * `ComposedResultDetail.vue` carried its base `.tags-below` rule (display
 * flex, wrap, gap 8px, padding 0 24px, min-height 22px) AFTER its last style
 * block's closing tag — dead since 9628e6c6 (2026-11-04): the SFC compiler
 * drops top-level text in silence, so the built CSS carried the phone tier's
 * padding rule alone, and the tags row computed `display: block`, gap
 * `normal`, its chips edge to edge (0px) at every tier, against
 * web-ui-reports' standing "tag chips render with 8px gaps".
 *
 * THE CELL reads what the compiler ships: the component's style BLOCKS, each
 * cut by the real SFC parser (`vue/compiler-sfc`: the descriptor's styles are
 * what the build compiles), injected into the document — NEVER a slice from
 * `<style` to the end of the file (that slice would read a dead rule after
 * the last block as shipped: the first batch's item 8 cell read the tail on
 * purpose, and is re-cut with this move). A `.tags-below` element's computed
 * style is the oracle: the base rule's five values at the wide tier. THE
 * PHONE TIER's 12px side padding is the journey's alone (report-tags-row
 * e2e): jsdom applies no width media — the unit cell reads the CASCADE
 * ORDER instead (the base rule ahead of the ≤640 rule in the block, so the
 * tier's padding wins there).
 *
 * THE SELF-CHECK LEG: the same read over the TIP's shape (the rule put back
 * after the last block, in memory — the file is never touched) computes the
 * tip's values (`block`, `normal`, no padding): the cell is red exactly while
 * the rule is outside, green once it moved.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { parse } from 'vue/compiler-sfc'

const FILE = 'src/components/report/ComposedResultDetail.vue'
const src = readFileSync(resolve(process.cwd(), FILE), 'utf8')

/** the style BLOCKS of a source, as the SFC compiler cuts them */
function styleBlocksOf(source: string): string[] {
  const { descriptor, errors } = parse(source, { filename: 'ComposedResultDetail.vue' })
  expect(errors.map((e) => e.message), 'the SFC parser reads the file whole').toEqual([])
  return descriptor.styles.map((block) => block.content)
}

let injected: HTMLStyleElement[] = []
function inject(blocks: string[]): void {
  for (const css of blocks) {
    const el = document.createElement('style')
    el.textContent = css
    document.head.append(el)
    injected.push(el)
  }
}

/** a `.tags-below` row with two chips, as the template renders them */
function mountTagsRow(): HTMLElement {
  const row = document.createElement('div')
  row.className = 'tags-below'
  for (const t of ['smoke', 'mobile']) {
    const chip = document.createElement('button')
    chip.className = 'tag-chip'
    chip.textContent = t
    row.append(chip)
  }
  document.body.append(row)
  return row
}

const computedOf = (el: HTMLElement) => {
  const cs = getComputedStyle(el)
  return { display: cs.display, flexWrap: cs.flexWrap, gap: cs.gap, padding: cs.padding, minHeight: cs.minHeight }
}

afterEach(() => {
  for (const el of injected) el.remove()
  injected = []
  document.body.innerHTML = ''
  ;(window as unknown as { innerWidth: number }).innerWidth = 1024
})

describe('the tags row\'s base rule reaches the built page (the style BLOCKS read through the real SFC parser)', () => {
  it('the rule stands INSIDE a style block: the parser\'s blocks carry the base .tags-below rule, and the file carries no style text after its last block', () => {
    const blocks = styleBlocksOf(src)
    expect(blocks.length, 'the component\'s style blocks').toBeGreaterThanOrEqual(2)
    // the external block (src=) is empty here: its file is the build\'s; the inline block carries the rule
    expect(blocks.some((css) => /\.tags-below\s*\{[^}]*display:\s*flex/.test(css)), 'the base rule is inside a block the compiler ships').toBe(true)
    expect(blocks.some((css) => /@media \(max-width: 640px\)\s*\{[\s\S]*\.tags-below\s*\{[^}]*padding:\s*0 12px/.test(css)), 'the phone tier\'s padding rule rides the same block').toBe(true)
    // nothing after the last block: the tail is whitespace alone (law L39 reads the whole tree; this is the file\'s own read)
    const lastClose = src.lastIndexOf('</style>')
    expect(src.slice(lastClose + '</style>'.length).trim(), 'no rule, no text, after the last style block').toBe('')
  })

  it('a .tags-below element computes the base rule: display flex, flex-wrap wrap, gap 8px, padding 0 24px, min-height 22px (the wide tier)', () => {
    ;(window as unknown as { innerWidth: number }).innerWidth = 1440
    inject(styleBlocksOf(src))
    const row = mountTagsRow()
    expect(computedOf(row)).toEqual({ display: 'flex', flexWrap: 'wrap', gap: '8px', padding: '0px 24px', minHeight: '22px' })
  })

  it('the cascade order: the base rule stands AHEAD of the phone tier\'s .tags-below padding rule in the same block, so the ≤640 media wins there (the 12px itself is the journey\'s read)', () => {
    const css = styleBlocksOf(src).find((c) => /\.tags-below\s*\{[^}]*display:\s*flex/.test(c))!
    const base = css.search(/\.tags-below\s*\{[^}]*display:\s*flex/)
    const media = css.search(/@media \(max-width: 640px\)\s*\{[\s\S]*?\.tags-below\s*\{[^}]*padding:\s*0 12px/)
    expect(base, 'the base rule').toBeGreaterThanOrEqual(0)
    expect(media, 'the phone tier\'s padding rule').toBeGreaterThan(base)
  })

  it('THE SELF-CHECK LEG: the tip\'s shape — the same rule put back AFTER the last block, in memory — computes the tip\'s values (block, normal, no padding at wide)', () => {
    // the rule as it stands in the block, cut out and appended after the last closing tag
    const rule = /\.tags-below\s*\{[^}]*display:\s*flex[^}]*\}/.exec(src)?.[0]
    expect(rule, 'the base rule is in the tree').toBeTruthy()
    // built from the file's own text: the file without the rule, then the rule after its last block
    const tipShaped = `${src.replace(rule!, '')}\n${rule}\n`
    const blocks = styleBlocksOf(tipShaped)
    expect(blocks.some((css) => /\.tags-below\s*\{[^}]*display:\s*flex/.test(css)), 'the dead rule is in NO block the compiler ships').toBe(false)
    ;(window as unknown as { innerWidth: number }).innerWidth = 1440
    inject(blocks)
    const row = mountTagsRow()
    // jsdom reads an unset property as the empty string; display falls back to block
    expect(computedOf(row)).toEqual({ display: 'block', flexWrap: '', gap: '', padding: '', minHeight: '' })
  })

  it('a 4px gap in the move would red the cell: the owner\'s 8px pass is the pinned value (a copy of the block with the gap changed, in memory)', () => {
    const blocks = styleBlocksOf(src.replace(/(\.tags-below\s*\{[^}]*gap:\s*)8px/, '$14px'))
    ;(window as unknown as { innerWidth: number }).innerWidth = 1440
    inject(blocks)
    const row = mountTagsRow()
    expect(computedOf(row).gap).toBe('4px') // the changed copy reads 4px: the cell above pins 8px against exactly this
  })
})
