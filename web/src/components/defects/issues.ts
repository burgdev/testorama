/**
 * The defect-issues payload types (add-defect-issues task 3, DETAIL V2
 * F5). Lived locally under the defects components: api/types.ts is
 * shared wiring with one owner per wave, and the Issues surface is
 * defect-domain-only.
 */

/** one linked issue chip (manual link or tracker-filed) — the API's
 *  DefectIssueView shape verbatim */
export interface DefectIssueView {
  id: string
  url: string
  /** github | gitlab | custom (manual) or the tracker definition name (auto) */
  tracker: string
  /** owner/repo#N (parsed); tracker rows: the issue key */
  issueRef?: string
  /** chip label (manual rows) */
  title?: string | null
  /** manual | tracker */
  source: string
  /** last-known issue state (tracker rows) */
  state?: string
  /** actor who linked (manual rows) */
  addedBy?: string
  /** epoch ms */
  addedAt: number
}
