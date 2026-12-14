/**
 * treeState (fix-live-tree-merge): the results tree's EXPANSION set,
 * lifted OUT of the fetch lifecycle — the same shape of lift as
 * runContext (an id-keyed store), because the symptom the owner
 * reported was state dying with the data: every SSE true-up re-ran the
 * loader, which reset the open/collapsed set, so collapsed groups
 * reopened on each refresh wave.
 *
 * KEYED BY SCOPE `${project}/${testrun}/${group-by}` (never "the
 * current tree"): expansion for one run under one grouper is one
 * universe; switching run/grouper switches universe (a fresh tree,
 * never a stale carry-over), and switching BACK restores what the user
 * had open there — the same remember-last mercy the grouping pick
 * already gets (session-scoped: the store dies with the page).
 *
 * A data refresh CANNOT touch this state structurally: refreshes merge
 * node data (treeMerge) and only ever PRUNE entries whose groups the
 * server no longer returns (retain) — new nodes default to collapsed,
 * inheriting their parent's state.
 */
import { defineStore } from 'pinia'

/** the scope key: one expansion universe per project+testrun+grouper */
export function treeScopeKey(project: string, testrunId: string, groupBy: string): string {
  return `${project}/${testrunId}/${groupBy}`
}

/** the read-only stand-in for a scope nothing has expanded yet —
 * never mutated (actions ensure a real Set before writing) */
const EMPTY_SET: Set<string> = new Set()

export const useTreeStateStore = defineStore('treeState', {
  state: () => ({ expandedByScope: {} as Record<string, Set<string>> }),
  actions: {
    /** the scope's expanded paths (EMPTY until the first write — a
     * pure read, safe inside computeds) */
    setFor(scope: string): Set<string> {
      return this.expandedByScope[scope] ?? EMPTY_SET
    },
    isExpanded(scope: string, path: string): boolean {
      return this.setFor(scope).has(path)
    },
    /** open a group (initial expansion, quiet/user toggles, waves) */
    expand(scope: string, path: string) {
      this.ensure(scope).add(path)
    },
    /** close a group (user toggle; prune) */
    collapse(scope: string, path: string) {
      this.expandedByScope[scope]?.delete(path)
    },
    /** keep only the still-reachable paths — a group the server no
     * longer returns (hidden/purged) takes its subtree's open state
     * with it; a transient fetch failure must NOT, so callers pass the
     * REACHABLE set, not the fetched set */
    retain(scope: string, valid: ReadonlySet<string>) {
      const set = this.expandedByScope[scope]
      if (!set) return
      for (const p of [...set]) if (!valid.has(p)) set.delete(p)
    },
    /** forget a whole scope (test run purged / project switch hygiene) */
    dropScope(scope: string) {
      delete this.expandedByScope[scope]
    },
    ensure(scope: string): Set<string> {
      let set = this.expandedByScope[scope]
      if (!set) {
        set = new Set()
        this.expandedByScope[scope] = set
      }
      return set
    },
  },
})
