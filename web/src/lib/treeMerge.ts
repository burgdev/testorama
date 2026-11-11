/**
 * Tree level merge (fix-live-tree-merge): the live true-up MERGES a
 * fetched level into the loaded tree instead of replacing it — the
 * owner's ask, verbatim: "The test view still always 'rebuilds' fully,
 * which closes every collapsed test, this 'merge' should work much
 * smoother during live uploads?"
 *
 * THE LAWS (openspec/changes/fix-live-tree-merge/proposal.md):
 *   identity — a node's row key is STABLE (the leaf's result id, the
 *              group's expansion path — never the array index); an
 *              existing node keeps its OBJECT identity across merges so
 *              the keyed row component patches in place (counts tick,
 *              rows never rebuild).
 *   merge    — new children APPEND (existing siblings keep their slots;
 *              the level's active sort re-slots only the newcomers — a
 *              stable sort never churns existing siblings' order);
 *              removals PRUNE, but only on COMPLETE levels: a truncated
 *              fetch's absent tail is pagination, not evidence that a
 *              child is gone (hidden/purged).
 */
import type { TreeNode } from '@/api/types'

/** the stable row key — ONE definition shared by the sidebar's v-for
 * :key, TreeNodeRow's data-tree-key, and the roving-tabindex identity.
 * Leaves key on their unique result id (their `path` is the level's
 * SHARED path, so path-keying leaves would collide across siblings);
 * groups on their expansion path. NEVER the array index. */
export function treeRowKey(n: TreeNode): string {
  return n.type === 'result' && n.result ? `r:${n.result.id}` : n.path
}

export interface LevelMerge {
  /** the merged level: the SAME array (nodes updated in place) when
   * nothing structural changed, else a fresh array to re-assign */
  children: TreeNode[]
  /** appends and/or prunes happened: the caller re-assigns + re-sorts */
  changed: boolean
  /** pruned GROUP paths (their cached subtrees must go with them) */
  prunedGroups: string[]
  /** pruned LEAF result ids (parent-link entries must go) */
  prunedLeaves: string[]
}

/** merge one fetched level into its loaded predecessor.
 * `complete` = the fetch carried every child the server has
 * (children.length >= totalChildren): only then may absent keys be
 * read as removals — a truncated (capped) level keeps its tail. */
export function mergeLevel(prev: TreeNode[] | undefined, incoming: TreeNode[], complete: boolean): LevelMerge {
  const prevList = prev ?? []
  const byKey = new Map<string, TreeNode>()
  for (const n of incoming) byKey.set(treeRowKey(n), n)

  const prunedGroups: string[] = []
  const prunedLeaves: string[] = []
  const kept: TreeNode[] = []
  let appended = false

  // pass 1 — EXISTING slots first: an existing node keeps its slot AND
  // its object identity (the keyed row patches in place); a node the
  // fetch no longer lists is removed — unless the level is incomplete
  for (const cur of prevList) {
    const key = treeRowKey(cur)
    const next = byKey.get(key)
    if (!next) {
      if (complete) {
        if (cur.type === 'group') prunedGroups.push(cur.path)
        else if (cur.result) prunedLeaves.push(cur.result.id)
      } else {
        kept.push(cur) // capped level: the absent tail stays loaded
      }
      continue
    }
    byKey.delete(key)
    assignNode(cur, next)
    kept.push(cur)
  }

  // pass 2 — NEW children append in the fetch's own order (the level's
  // sort re-slots them; existing siblings never move for their sake)
  if (byKey.size > 0) {
    appended = true
    for (const n of incoming) {
      if (byKey.has(treeRowKey(n))) kept.push(n)
    }
  }

  if (!appended && prunedGroups.length === 0 && prunedLeaves.length === 0) {
    // pure in-place update: same array, same objects — rows patch
    return { children: prevList, changed: false, prunedGroups, prunedLeaves }
  }
  return { children: kept, changed: true, prunedGroups, prunedLeaves }
}

/** copy a fetched node's data onto the EXISTING node object — identity
 * preserved so Vue's keyed diff patches the row instead of rebuilding
 * it (the wholesale-rebuild symptom the owner reported). */
function assignNode(dst: TreeNode, src: TreeNode): void {
  dst.name = src.name
  dst.key = src.key
  dst.path = src.path
  dst.counters = src.counters
  dst.expandable = src.expandable
  if (src.type === 'result') {
    dst.type = 'result'
    dst.result = src.result
  } else {
    dst.type = 'group'
    delete dst.result
  }
}
