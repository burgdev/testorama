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
import { describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { TreeNode, ResultItem } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  api: (...a: unknown[]) => apiMock(...a),
}))
const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default

const FILE = join(import.meta.dirname, '..', 'src', 'components', 'report', 'TreeNodeRow.vue')
const src = readFileSync(FILE, 'utf8')
const tree = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'report', 'ResultsTreeSidebar.vue'), 'utf8')

/** the CSS block's extent: the FIRST end tag closes the element —
 *  everything after it is dropped by the parser (the original bug) */
const closeTag = '</style>'

describe('the tree row styles stay inside the style block (the revival law)', () => {
  it('exactly ONE style block: nothing but whitespace follows its close', () => {
    expect(src.indexOf(closeTag)).toBe(src.lastIndexOf(closeTag))
    expect(src.slice(src.lastIndexOf(closeTag) + closeTag.length).trim()).toBe('')
  })

  // each rule lives in the block of the component that renders its
  // element: the row's in the row, the load-more row's in the tree
  // (openspec improve-web-performance, ruling R1: the tree is one list)
  it('the revived rules live INSIDE the block: the reveal and the leaf markers', () => {
    const inside = src.slice(0, src.indexOf(closeTag))
    for (const needle of [
      '.trow.tor-tree-reveal {',
      // the shift re-bind moved to tokens.css (the token law): the
      // tree's rows consume the .tor-tree-reveal class — the reveal's
      // negative shift is pinned in the tokens spec instead
      'animation: tor-rise-in',
      '.leaf-marker {',
      '.leaf-marker.flaky',
      '.leaf-marker :deep(svg)',
    ]) {
      expect(inside, `${needle} must stay inside the block (it once fell past it)`).toContain(
        needle,
      )
    }
  })

  it('the load-more rules live INSIDE the tree\'s block, which ends the file', () => {
    expect(tree.indexOf(closeTag)).toBe(tree.lastIndexOf(closeTag))
    expect(tree.slice(tree.lastIndexOf(closeTag) + closeTag.length).trim()).toBe('')
    const inside = tree.slice(tree.indexOf('<style'), tree.indexOf(closeTag))
    for (const needle of ['.load-more-row {', '.load-more-btn {', '.load-more-row.tor-tree-reveal {']) {
      expect(inside).toContain(needle)
    }
  })

  it('the reduced-motion laws render too: reveals instant, chevron instant', () => {
    const bodies = (file: string) =>
      // segment 0 is the preamble BEFORE the first query — only the
      // segments AFTER a query are its bodies
      file.slice(0, file.indexOf(closeTag)).split('@media (prefers-reduced-motion: reduce)').slice(1)
    for (const [file, rule] of [[src, '.trow.tor-tree-reveal'], [tree, '.load-more-row.tor-tree-reveal']] as const) {
      expect(bodies(file).find((m) => m.trimStart().startsWith(`{\n  ${rule}`)) ?? '').toContain('animation: none')
    }
    const chevBody = bodies(src).find((m) => m.includes('.chev')) ?? ''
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

  /** the tree over one capped suite with a flaky leaf, opened by the
   *  reader's own click */
  async function mountOpened() {
    setActivePinia(createPinia())
    sessionStorage.clear()
    apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | undefined> }) => {
      if (!String(url).includes('/results/tree')) return Promise.resolve({ data: {} })
      const node = String(opts?.params?.node ?? '')
      return Promise.resolve({
        data: {
          groupBy: 'suite', levels: ['suite'], node, nodeName: node,
          children: node ? [flakyLeaf] : [group],
          truncated: !!node, totalChildren: node ? 3 : 1, results: 3,
        },
      })
    })
    const w = mount(ResultsTreeSidebar, {
      props: { project: 'demo', testrunId: 'r1', initialExpansion: 'none' },
      attachTo: document.body,
    })
    await flushPromises()
    await w.find('[data-testid="tree-node-suite"]').trigger('click')
    await flushPromises()
    return w
  }

  it('an expanded branch renders its rows with the reveal class', async () => {
    const w = await mountOpened()
    expect(w.find('[data-tree-key="r:r-flaky"]').classes()).toContain('tor-tree-reveal')
    w.unmount()
  })

  it('a capped level renders the load-more row and its styled button', async () => {
    const w = await mountOpened()
    const btn = w.find('.load-more-btn')
    expect(w.find('.load-more-row').exists()).toBe(true)
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('showing 1 of 3')
    w.unmount()
  })

  it('a flaky leaf renders the leaf marker with the flaky tone class', async () => {
    const w = await mountOpened()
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
    // a revealing row rides the class; the row may READ
    // --tor-tree-indent inside calc(), but a line-anchored CSS
    // DECLARATION of any --tor-* is the token-law violation
    expect(src).toContain("'tor-tree-reveal': revealed")
    const cssDeclarations = src.match(/^\s*--tor-[a-z-]+\s*:/gm)
    expect(cssDeclarations, 'no --tor-* declaration may live in the component (reads via var() are fine)').toBeNull()
  })
})
