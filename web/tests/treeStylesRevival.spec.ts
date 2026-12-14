/**
 * The tree row's REVIVED styles (openspec fix-ui-polish, half A):
 * ~65 lines of CSS sat PAST the style block's closing tag in
 * TreeNodeRow.vue — the SFC parser drops everything after the first
 * end tag (an end tag inside a CSS comment still closes the element),
 * so the children reveal animation, the load-more row, the
 * reduced-motion chevron and the leaf markers rendered unstyled since
 * an earlier lane. The rules are back INSIDE the scoped block; this
 * spec keeps them there (source-scan law: jsdom cannot lay out — the
 * defectsFrameV3 precedent) and proves the consuming elements render.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import TreeNodeRow from '@/components/report/TreeNodeRow.vue'
import type { TreeNode, ResultItem } from '@/api/types'

const FILE = join(import.meta.dirname, '..', 'src', 'components', 'report', 'TreeNodeRow.vue')
const src = readFileSync(FILE, 'utf8')

/** the CSS block's extent: the FIRST end tag closes the element —
 *  everything after it is dropped by the parser (the original bug) */
const closeTag = '</style>'

describe('the tree row styles stay inside the style block (the revival law)', () => {
  it('exactly ONE style block: nothing but whitespace follows its close', () => {
    expect(src.indexOf(closeTag)).toBe(src.lastIndexOf(closeTag))
    expect(src.slice(src.lastIndexOf(closeTag) + closeTag.length).trim()).toBe('')
  })

  it('the revived rules live INSIDE the block: children reveal, load-more, leaf markers', () => {
    const inside = src.slice(0, src.indexOf(closeTag))
    for (const needle of [
      '.children {',
      'animation: tor-rise-in',
      // the shift re-bind moved to tokens.css (the token law): the
      // tree's children consume the .tor-tree-reveal class — the
      // reveal's negative shift is pinned in the tokens spec instead

      '.load-more-row {',
      '.load-more-btn {',
      '.leaf-marker {',
      '.leaf-marker.flaky',
      '.leaf-marker :deep(svg)',
    ]) {
      expect(inside, `${needle} must stay inside the block (it once fell past it)`).toContain(
        needle,
      )
    }
  })

  it('the reduced-motion laws render too: children instant, chevron instant', () => {
    const inside = src.slice(0, src.indexOf(closeTag))
    const segments = inside.split('@media (prefers-reduced-motion: reduce)')
    // segment 0 is the preamble BEFORE the first query — only the
    // segments AFTER a query are its bodies
    const bodies = segments.slice(1)
    expect(bodies.length).toBeGreaterThanOrEqual(2)
    const childrenBody = bodies.find((m) => m.includes('.children')) ?? ''
    expect(childrenBody).toContain('animation: none')
    const chevBody = bodies.find((m) => m.includes('.chev')) ?? ''
    expect(chevBody).toContain('transition: none')
  })
})

/** a minimal leaf/result node */
function leaf(over: Partial<ResultItem>): TreeNode {
  const result: ResultItem = {
    id: 'r-flaky',
    caseId: 'c-x',
    stableKey: 'sk-x',
    status: 'failed',
    duration: 40,
    startMs: 1,
    stopMs: 2,
    retryOf: '',
    isLatest: true,
    flaky: false,
    flakyHint: false,
    seq: 1,
    createdAt: 1,
    ...over,
  }
  return {
    type: 'result',
    key: result.id,
    name: result.name ?? 'test_x',
    path: `g/${result.id}`,
    counters: { total: 1, passed: 0, failed: 1, broken: 0, skipped: 0, unknown: 0 },
    expandable: false,
    result,
  }
}

describe('the revived features render (the consuming elements exist)', () => {
  const flakyLeaf = leaf({ id: 'r-flaky', flaky: true })
  const group: TreeNode = {
    type: 'group',
    key: 'g',
    name: 'suite',
    path: 'g',
    counters: { total: 2, passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0 },
    expandable: true,
  }

  function mountRow() {
    return mount(TreeNodeRow, {
      props: {
        node: group,
        depth: 0,
        childrenOf: new Map<string, TreeNode[]>([['g', [flakyLeaf]]]),
        capOf: new Map<string, { loaded: number; total: number; limit: number }>([
          ['g', { loaded: 1, total: 3, limit: 1 }],
        ]),
        expanded: new Set(['g']),
        selectedPath: '',
      },
    })
  }

  it('an expanded branch renders the children container and its reveal class', async () => {
    const w = mountRow()
    await flushPromises()
    expect(w.find('.children').exists()).toBe(true)
    expect(w.find('.children').attributes('role')).toBe('group')
    w.unmount()
  })

  it('a capped level renders the load-more row and its styled button', async () => {
    const w = mountRow()
    await flushPromises()
    const btn = w.find('.load-more-btn')
    expect(w.find('.load-more-row').exists()).toBe(true)
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('showing 1 of 3')
    w.unmount()
  })

  it('a flaky leaf renders the leaf marker with the flaky tone class', async () => {
    const w = mountRow()
    await flushPromises()
    const marker = w.find('.leaf-marker')
    expect(marker.exists()).toBe(true)
    expect(marker.classes()).toContain('flaky')
    expect(marker.attributes('title')).toBe('Flaky (retries disagreed)')
    w.unmount()
  })
})

/** THE AUDIT PIN (add-frontend-audit task 4 — the standing suite's
 *  unit tier): the tree-shift TOKEN, LANDED by fix-mobile-parity-2
 *  ("the tree's shift token moves home to tokens.css"): the reveal's
 *  negative translate and its re-bind class live in tokens.css — the
 *  token law (no --tor-* outside the token files) — and the tree row
 *  CONSUMES the class instead of declaring its own shift. */
const TOKENS = readFileSync(join(import.meta.dirname, '..', 'src', 'styles', 'tokens.css'), 'utf8')

describe('the tree-shift token lives home (fix-mobile-parity-2, pinned by add-frontend-audit T4)', () => {
  it('tokens.css declares --tor-shift-tree: -2px and the .tor-tree-reveal re-bind class', () => {
    // the PARITY variant: the original keyframes dropped children in
    // from ABOVE by 2px; tor-rise-in's default rises from below
    expect(TOKENS).toMatch(/--tor-shift-tree:\s*-2px;/)
    const block = TOKENS.match(/\.tor-tree-reveal\s*\{[^}]*\}/)
    expect(block, 'the re-bind class is a tokens.css rule').not.toBeNull()
    // the DEFINITION and the per-surface override both live HERE
    expect(block![0]).toContain('--tor-shift: var(--tor-shift-tree);')
    expect(block![0]).toContain('--tor-scale-pop: 0.98;')
  })

  it('the tree row CONSUMES the class and declares no --tor-* of its own (the token law)', () => {
    // the children container rides the class; the row may READ
    // --tor-tree-indent inside calc(), but a line-anchored CSS
    // DECLARATION of any --tor-* is the token-law violation
    expect(src).toContain('class="children tor-tree-reveal"')
    const cssDeclarations = src.match(/^\s*--tor-[a-z-]+\s*:/gm)
    expect(cssDeclarations, 'no --tor-* declaration may live in the component (reads via var() are fine)').toBeNull()
  })
})
