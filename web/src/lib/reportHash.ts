/**
 * The report hash grammar (fix-report-tab-hash, the owner's report:
 * "Usually I want to start in Tests, except I was in another tab,
 * moved somewhere else with a link and use the back button (or
 * browser back) .. Maybe use #hash for tabs? (so I can send it also
 * to someone)").
 *
 * The hash carries BOTH facts of the report's left plane — the
 * selected result (the #<resultId> law, add-report-redesign) and the
 * active run-summary tab — as `&`-joined segments. Result ids are
 * always written encodeURIComponent-escaped, so `&` and `=` never
 * appear inside a rid and the two grammars compose unambiguously:
 *
 *   #<rid>              that result selected, Tests active (the
 *                       legacy deep link — unchanged, so every
 *                       existing share link keeps its meaning)
 *   #tab=<key>          that tab active, nothing selected
 *   #<rid>&tab=<key>    both facts (a test opened from a non-Tests
 *                       tab keeps the tab beside the selection)
 *
 * Tests is the grammar's default: the tab segment is OMITTED from
 * selection writes when the hash carries no explicit tab (the
 * fresh-run Meta auto-pick never leaks into the URL), and an unknown
 * tab value reads as no param (the default applies).
 */

/** one parsed report hash: the selection + the EXPLICIT tab param
 *  (null = no param: the no-hash default applies, never a pinned tab) */
export interface ReportHashState {
  rid: string
  tab: string | null
}

/** parse a route hash (`#…`, or already stripped) against the tab
 *  vocabulary; a bare segment without `=` is the rid (the legacy
 *  form), `tab=<key>` segments carry the explicit tab (first valid
 *  one wins), anything else is ignored */
export function parseReportHash(hash: string, tabKeys: readonly string[]): ReportHashState {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const out: ReportHashState = { rid: '', tab: null }
  if (!raw) return out
  for (const seg of raw.split('&')) {
    const eq = seg.indexOf('=')
    if (eq === -1) {
      const v = decodeURIComponent(seg).trim()
      if (v && !out.rid) out.rid = v
    } else if (eq > 0 && seg.slice(0, eq) === 'tab' && out.tab === null) {
      const v = decodeURIComponent(seg.slice(eq + 1))
      if (tabKeys.includes(v)) out.tab = v
    }
  }
  return out
}

/** the rid alone (the legacy redirect's need: it maps ?layout=single
 *  onto the external view, and only a REAL rid qualifies — a tab-only
 *  hash has no result to show standalone) */
export function reportHashRid(hash: string): string {
  return parseReportHash(hash, []).rid
}

/** the CANONICAL hash for a selection write: the rid, plus the hash's
 *  own tab segment when one is pinned (a dismissal or a step never
 *  invents a tab — the fresh-run law's default stays URL-less).
 *  `#<rid>` stays the canonical Tests-tab share link. */
export function selectionReportHash(rid: string, tab: string | null): string {
  const parts: string[] = []
  if (rid) parts.push(encodeURIComponent(rid))
  if (tab) parts.push(`tab=${tab}`)
  return parts.length ? `#${parts.join('&')}` : ''
}

/** a TAB INTERACTION's hash: the tab segment always rides EXPLICIT —
 *  even Tests, whose bare form would dedupe to a no-entry push and
 *  whose pick must outrank the fresh-run Meta default — and an open
 *  selection keeps its rid beside it (the tab switch is not a
 *  dismissal). */
export function tabReportHash(tab: string, rid: string): string {
  return rid ? `#${encodeURIComponent(rid)}&tab=${tab}` : `#tab=${tab}`
}
