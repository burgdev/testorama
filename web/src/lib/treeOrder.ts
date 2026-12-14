/**
 * Tree leaf ordering (ux-overhaul P1-9, the sort DATA BUG fix).
 *
 * THE run-order source: awesome orders a group's leaves by EXECUTION
 * start — the synthesized tree.json pins it (internal/reports
 * synthesize.go orderedLatest: start asc, stop asc, seq tiebreak) —
 * while the server tree ships ingest `seq` order, which the live
 * watcher's upload batches scramble (a result finishing 3rd can ingest
 * 9th: test_cart_export_csv, demo run #20). This re-derivation runs
 * client-side per level; semantics are byte-identical to the
 * synthesizer's orderedLatest, so our tree rows and the vendored
 * awesome report agree on the same run.
 */
import type { TreeNode } from '@/api/types'

export function orderLeavesByStart(children: TreeNode[]): TreeNode[] {
  const leaves = children.filter((c) => c.type === 'result')
  if (leaves.length < 2) return children
  const sorted = [...leaves].sort((a, b) => {
    const sa = a.result?.startMs ?? 0
    const sb = b.result?.startMs ?? 0
    if (sa !== sb) return sa - sb
    const ea = a.result?.stopMs ?? 0
    const eb = b.result?.stopMs ?? 0
    return ea - eb
  })
  // splice the sorted leaves back over the original leaf positions —
  // group rows keep their server slots, leaves re-order in place
  const out = [...children]
  let i = 0
  for (let k = 0; k < out.length; k++) {
    if (out[k]!.type === 'result') out[k] = sorted[i++]!
  }
  return out
}
