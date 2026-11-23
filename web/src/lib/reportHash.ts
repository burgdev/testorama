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
 *
 * THE RUN-SUMMARY SHEET (add-design-system S6, §7.8): the compact
 * report's run-summary sheet is URL state too — `#summary` — because
 * the reader shares "the run overview" and expects Back to close it
 * (the sheet is the Overview button's destination below the wide
 * tier). It composes like the tab segment; a selection takes the
 * sheet over (selection writes DROP it — the canonical forms stay
 * sheet-less).
 *
 * THE OVERLAY RUNGS MOVED TO THE QUERY (S6, §7.4's URL law): the
 * fullscreen family no longer rides hash segments — `att=`/
 * `full=` were the fix-attachment-back grammar; the artifacts are
 * `?fs=att:<id>` / `?fs=result:<rid>` / `?fs=trace:<rid>` /
 * `?fs=desc:<rid>` now (composables/useOverlayRoute + ui/TorFullscreen,
 * the CHROME_FLAGS grammar that works on every route). A stale
 * `att=`/`full=` segment parses to nothing (the tolerance law: a
 * hand-edited segment never breaks the report beneath it) — the
 * DROP is a recorded ruling (DESIGN §8.7: the rungs are the report's
 * internal spelling, not a chrome alias; the `#<rid>` selection at
 * the front of every old link keeps working, the reader re-opens
 * the artifact with one click).
 */

/** one parsed report hash: the selection + the EXPLICIT tab param
 *  (null = no param: the no-hash default applies, never a pinned tab)
 *  + the run-summary sheet flag */
export interface ReportHashState {
  rid: string
  tab: string | null
  /** the run-summary sheet rung: #summary (the Overview button below
   *  the wide tier) */
  summary: boolean
}

/** decode that TOLERATES malformed segments (the fix-round review's
 *  must-fix 4): `decodeURIComponent('%')` RAISES URIError, and one
 *  hand-edited `#att=%` must never take the whole computed view down
 *  with it — the module's tolerance law ("a stale or hand-edited
 *  segment never breaks the report beneath it") covers every decode
 *  site. null = undecodable; the callers read it as segment-absent. */
function safeDecode(seg: string): string | null {
  try {
    return decodeURIComponent(seg)
  } catch {
    return null
  }
}

/** parse a route hash (`#…`, or already stripped) against the tab
 *  vocabulary; a bare segment without `=` is the rid (the legacy
 *  form), `tab=<key>` segments carry the explicit tab (first valid
 *  one wins), anything else is ignored */
export function parseReportHash(hash: string, tabKeys: readonly string[]): ReportHashState {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const out: ReportHashState = { rid: '', tab: null, summary: false }
  if (!raw) return out
  for (const seg of raw.split('&')) {
    const eq = seg.indexOf('=')
    if (eq === -1) {
      const v = safeDecode(seg)?.trim()
      // the bare-keyword check runs on EVERY segment (a rid may precede
      // it: `#<rid>&summary`); result ids are res_<ulid>, never the word
      if (v === 'summary') out.summary = true
      else if (v && !out.rid) out.rid = v
    } else if (eq > 0 && seg.slice(0, eq) === 'tab' && out.tab === null) {
      const v = safeDecode(seg.slice(eq + 1))
      if (v !== null && tabKeys.includes(v)) out.tab = v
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
 *  dismissal). Selection and tab writes never carry the summary
 *  sheet's segment: the sheet is the overview's own destination, and
 *  a selection takes it over. */
export function tabReportHash(tab: string, rid: string): string {
  return rid ? `#${encodeURIComponent(rid)}&tab=${tab}` : `#tab=${tab}`
}

/** THE RUN-SUMMARY SHEET rung (S6, §7.8): `#summary` composes over
 *  the selection+tab facts exactly like the old overlay rungs did —
 *  the Overview button (below the wide tier) PUSHES it, every close
 *  path REPLACES it away (no history litter), and the selection's
 *  canonical writes drop it. Canonical order: rid, tab, summary. */
export function summaryReportHash(summary: boolean, base: ReportHashState): string {
  const parts: string[] = []
  if (base.rid) parts.push(encodeURIComponent(base.rid))
  if (base.tab) parts.push(`tab=${base.tab}`)
  if (summary) parts.push('summary')
  return parts.length ? `#${parts.join('&')}` : ''
}
