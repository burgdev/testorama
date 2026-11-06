/**
 * The compare primitive's public surface (openspec add-report-v3,
 * C1). C4's page and C2's compare-section restyle import from HERE —
 * the internals (loaders, pixel diff, prefs) stay private so the
 * primitive can evolve without a wide refactor.
 *
 *   pairAttachments  build the paired rows from two sides
 *   AttachmentCompare  render them (list; fetches nothing itself)
 *   AttachmentPairView render ONE pair
 *
 * Components own their bytes: views fetch through the API client
 * (auth) and render object URLs; text compares honor the 512KB cap.
 */
export { pairAttachments, compareFamily, attachmentChipKind } from './attachmentPairing'
export type { AttachmentPair, AttachmentSide } from './attachmentPairing'
export { default as AttachmentCompare } from './AttachmentCompare.vue'
export { default as AttachmentPairView } from './AttachmentPairView.vue'

// C4 (the compare page): the pure pairing-page layer + the two panes
// the page composes. ChangeList renders the grouped transitions;
// PairDiffPane renders one pair's content diff (CompareSection bodies
// + the AttachmentCompare above); comparePage holds the wire types and
// the pure derivations both (and the view) share.
export * from './comparePage'
export { default as ChangeList } from './ChangeList.vue'
export { default as PairDiffPane } from './PairDiffPane.vue'

// C5+C6 (the dual mode): the reusable one-run report pane (the
// standard list+detail anatomy over the report's own primitives) and
// the side-by-side composition that links the two panes' selection,
// grouping, filters and scroll. reportPane holds the pane's pure layer.
export * from './reportPane'
export { default as ReportPane } from './ReportPane.vue'
export { default as DualReport } from './DualReport.vue'
