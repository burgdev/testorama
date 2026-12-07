/**
 * The nested grouping's model (improve-dashboards design 1, the
 * web-ui-shell delta "The Test runs list nests its groups by level"):
 * the server answers one group per LEAF combination with every level's
 * value; the list renders one collapsible header per LEVEL, deeper
 * headers indented one --tor-space-4 step, the reconciled counts and
 * rate of the runs beneath each. Pure functions, exported for the view
 * (which owns the fetch and the expand state) and the specs.
 *
 * Moved out of TestRunGroupedList.vue by fix-micro-2026-12-06 (item 14):
 * a plain TypeScript server cannot see an SFC's NAMED exports (the
 * `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone), so
 * the model lives here; the SFC imports and re-exports it. Types,
 * consts and pure helpers: nothing here holds state.
 */
import type { Counts, TestRunGroup } from '@/api/types'

export interface GroupNode {
  /** the level path joined (level 1 first): the expand, cache and DOM key */
  key: string
  /** the level values, level 1 first */
  path: string[]
  /** 0 for a level-1 header */
  depth: number
  /** this node's own level value ('' = no value) */
  value: string
  children: GroupNode[]
  /** a node at the deepest level holds its leaf group */
  leaf: TestRunGroup | null
  /** the WHOLE sums over the leaves beneath (a leaf: its own counters) */
  counters: Counts
  testruns: number
}

/** the path separator: a control character no dimension value carries */
export const GROUP_KEY_SEP = '\u001f'

/** THE EXPAND BOUND (design 2): the rows an expanded leaf renders at
 *  first, and the step "Show n more" reveals */
export const EXPAND_PAGE = 10

const zeroCounts = (): Counts => ({ passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 })

/** the flat leaf groups → the level tree, in the server's order (first
 *  appearance: the size order the aggregate answers in) */
export function buildGroupTree(groups: TestRunGroup[], keys: string[]): GroupNode[] {
  const roots: GroupNode[] = []
  for (const g of groups) {
    let siblings = roots
    let node: GroupNode | null = null
    const path: string[] = []
    for (let d = 0; d < keys.length; d++) {
      const value = g.group[keys[d]!] ?? ''
      path.push(value)
      const key = path.join(GROUP_KEY_SEP)
      let found = siblings.find((n) => n.key === key)
      if (!found) {
        found = { key, path: [...path], depth: d, value, children: [], leaf: null, counters: zeroCounts(), testruns: 0 }
        siblings.push(found)
      }
      found.testruns += g.testruns
      found.counters.passed += g.counters.passed
      found.counters.failed += g.counters.failed
      found.counters.broken += g.counters.broken
      found.counters.skipped += g.counters.skipped
      found.counters.unknown += g.counters.unknown
      found.counters.total += g.counters.total
      found.counters.flaky += g.counters.flaky
      node = found
      siblings = found.children
    }
    if (node) node.leaf = g
  }
  return roots
}

/** the tree in reading order: a header, then its children, depth first */
export function flattenTree(roots: GroupNode[]): GroupNode[] {
  const out: GroupNode[] = []
  const walk = (nodes: GroupNode[]) => {
    for (const n of nodes) {
      out.push(n)
      walk(n.children)
    }
  }
  walk(roots)
  return out
}

/** THE LABEL'S WHOLE-WORD CUT: a label longer than the budget is cut
 *  after its last whole word that fits (an ellipsis marks the cut; the
 *  full text rides the title attribute); a first word longer than the
 *  budget alone is cut hard — never mid-word when a word boundary is
 *  in reach (at least half the budget kept). */
export function wholeWordCut(text: string, max: number): string {
  if (text.length <= max) return text
  const head = text.slice(0, max)
  const at = head.lastIndexOf(' ')
  const cut = at >= Math.floor(max / 2) ? at : max
  return `${head.slice(0, cut).trimEnd()}…`
}
