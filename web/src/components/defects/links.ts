/**
 * The typed external-links payload types + the grouping model (openspec
 * add-defect-typed-links task 4b). Lived locally under the defects
 * components like issues.ts before it: api/types.ts is shared wiring
 * with one owner per wave, and the Links surface is defect-domain-only
 * for now (the case plane's tab belongs to a later lane; it reads the
 * same API shapes).
 */

/** one typed external link row — the API's ExtLinkView shape verbatim */
export interface DefectLinkView {
  id: string
  typeKey: string
  url: string
  /** github | gitlab (issue-URL parse) | '' — the tracker glyph beside the type icon */
  tracker: string
  /** owner/repo#N (parsed) */
  ref?: string
  /** row label */
  title?: string | null
  /** '' | open | closed (gated by the type's hasState); tracker rows: the raw tracker state */
  state?: string
  stateAt?: number
  stateBy?: string
  /** manual | tracker */
  source: string
  /** tracker rows: the state is the plane's, never ours to flip in v1 */
  readOnly?: boolean
  addedBy?: string
  /** epoch ms */
  addedAt: number
}

/** one registry row — the API's LinkTypeView shape verbatim */
export interface LinkTypeView {
  key: string
  label: string
  icon: string
  hasState: boolean
  builtin: boolean
  position: number
}

/** the fallback group's identity (a type_key with no registry row — a
 *  dropped type's rows render here rather than vanishing) */
export const OTHER_TYPE_KEY = 'other'
export const OTHER_TYPE: LinkTypeView = {
  key: OTHER_TYPE_KEY,
  label: 'Other',
  icon: 'link',
  hasState: false,
  builtin: false,
  position: Number.MAX_SAFE_INTEGER,
}

/** one render group: the registry type + its rows (registry order;
 *  unknown keys collect into the trailing fallback group) */
export interface LinkGroup {
  type: LinkTypeView
  links: DefectLinkView[]
}

/**
 * Groups links by their type in REGISTRY order (issue first — the seed
 * order the owner ruled); rows whose typeKey has no registry row (a
 * type deleted out-of-band, or an absent `other`) land in the trailing
 * Other fallback so a row never vanishes because its group did.
 */
export function groupLinks(links: DefectLinkView[], types: LinkTypeView[]): LinkGroup[] {
  const byKey = new Map<string, LinkTypeView>()
  for (const t of types) byKey.set(t.key, t)
  const groups: LinkGroup[] = types.map((type) => ({ type, links: [] }))
  const fallback: LinkGroup = { type: OTHER_TYPE, links: [] }
  for (const l of links) {
    const idx = types.findIndex((t) => t.key === l.typeKey)
    if (idx >= 0) groups[idx].links.push(l)
    else fallback.links.push(l)
  }
  const out = groups.filter((g) => g.links.length > 0)
  if (fallback.links.length > 0) out.push(fallback)
  return out
}

/**
 * The count law (the owner's ask): badges and counts count OPEN
 * issue-type links only — an issue-type row whose state is not
 * 'closed'. Tracker rows count with their last-known state (a tracker
 * 'In Progress' is still open).
 */
export function openIssueCount(links: DefectLinkView[]): number {
  return links.filter((l) => l.typeKey === 'issue' && l.state !== 'closed').length
}

/** the display label for one row: ref, else title, else the bare URL */
export function linkLabel(l: DefectLinkView): string {
  return l.ref || l.title || l.url
}
