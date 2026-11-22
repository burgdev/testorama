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
 * THE OVERLAY RUNGS (fix-attachment-back, the owner: "In mobile when i
 * open an attachment i want to use back button to close it"): the
 * fullscreen family composes OVER the selection+tab facts as further
 * `&`-joined segments — `att=<id>` (an attachment preview) and
 * `full=result` (the full-size details dialog). The rungs are the
 * design system's navigation-layer ruling: a fullscreen rung must be
 * URL-backed so hardware Back closes it while staying on the report
 * (the DetailSheet "THE OPEN STATE IS THE URL" law). Opening PUSHES
 * (Back pops the rung), dismissing (X, Esc, backdrop) REPLACES (no
 * history litter); every selection/tab write DROPS the rungs — those
 * interactions happen with the overlays closed. Unknown `full` keys
 * and foreign att ids parse to null/no-op: a stale or hand-edited
 * segment never breaks the report beneath it.
 */

/** one parsed report hash: the selection + the EXPLICIT tab param
 *  (null = no param: the no-hash default applies, never a pinned tab)
 *  + the overlay rungs (null = no rung) */
export interface ReportHashState {
  rid: string
  tab: string | null
  /** the attachment preview's rung: the att id the URL names */
  att: string | null
  /** the fullscreen dialog rung: one of REPORT_FULL_KEYS */
  full: string | null
}

/** the full-size dialog vocabulary (`full=<key>`): `result` is the
 *  report's full-size test-details dialog. The trace/desc dialogs
 *  diverge structurally (multi-instance shared components — the S-N
 *  note in fix-attachment-back) and stay view state. */
export const REPORT_FULL_KEYS = ['result'] as const
export type ReportFullKey = (typeof REPORT_FULL_KEYS)[number]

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
  const out: ReportHashState = { rid: '', tab: null, att: null, full: null }
  if (!raw) return out
  for (const seg of raw.split('&')) {
    const eq = seg.indexOf('=')
    if (eq === -1) {
      const v = safeDecode(seg)?.trim()
      if (v && !out.rid) out.rid = v
    } else if (eq > 0 && seg.slice(0, eq) === 'tab' && out.tab === null) {
      const v = safeDecode(seg.slice(eq + 1))
      if (v !== null && tabKeys.includes(v)) out.tab = v
    } else if (eq > 0 && seg.slice(0, eq) === 'att' && out.att === null) {
      const v = safeDecode(seg.slice(eq + 1))?.trim()
      if (v) out.att = v
    } else if (eq > 0 && seg.slice(0, eq) === 'full' && out.full === null) {
      const v = safeDecode(seg.slice(eq + 1))
      if (v !== null && (REPORT_FULL_KEYS as readonly string[]).includes(v)) out.full = v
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
 *  dismissal). Selection and tab writes never carry the overlay
 *  rungs: those interactions happen with the overlays closed, so the
 *  canonical forms stay rung-less. */
export function tabReportHash(tab: string, rid: string): string {
  return rid ? `#${encodeURIComponent(rid)}&tab=${tab}` : `#tab=${tab}`
}

/** an OVERLAY RUNG's hash (fix-attachment-back): composes the rung
 *  segments OVER the hash's own selection+tab facts — `att=<id>` for
 *  the attachment preview, `full=<key>` for the full-size dialog. A
 *  `null` overlay value STRIPS that rung (the dismissal write); an
 *  omitted key keeps the base's own segment (nothing to change). The
 *  canonical order is rid, tab, att, full. */
export function overlayReportHash(
  overlay: { att?: string | null; full?: string | null },
  base: ReportHashState,
): string {
  const parts: string[] = []
  if (base.rid) parts.push(encodeURIComponent(base.rid))
  if (base.tab) parts.push(`tab=${base.tab}`)
  const att = 'att' in overlay ? overlay.att : base.att
  if (att) parts.push(`att=${encodeURIComponent(att)}`)
  const full = 'full' in overlay ? overlay.full : base.full
  if (full) parts.push(`full=${full}`)
  return parts.length ? `#${parts.join('&')}` : ''
}
