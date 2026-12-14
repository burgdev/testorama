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
// the ONE attachments disclosure both compare surfaces mount
// (add-compare-structure 7: the direct view's divergent header retired)
export { default as AttachmentsSection } from './AttachmentsSection.vue'

// C4 (the compare page): the pure pairing-page layer + the panes
// the page composes. ChangeList renders the grouped transitions (the
// ONE list, both modes); PairHeader is the shared compact pair header
// (S2); PairDiffPane renders one pair's content diff (CompareSection
// bodies + the AttachmentCompare above); comparePage holds the wire
// types and the pure derivations they share.
export * from './comparePage'
export { default as ChangeList } from './ChangeList.vue'
export { default as PairHeader } from './PairHeader.vue'
export { default as PairDiffPane } from './PairDiffPane.vue'

// C6 (the dual presentation, S3): the side-by-side DETAIL columns over
// the shared selection (the ChangeList above is the one list). The
// former ReportPane/reportPane list machinery was removed with the
// embedded lists (add-compare-refinements task 3).
export { default as DualReport } from './DualReport.vue'

// fix-compare-unified (opus M1–M4+M8+S1–S5): the unified compare shell
// — one layout, three modes. CompareShell is the layout under the
// page head (the split: rail | pair; the head is CompareModeView's, on
// TorPaneHeader since add-ui-page-anatomy task 4.D); ModeSwitch the
// History · Matrix · Defect control (the mode as tabs); BaseTrigger the
// pinned-base picker trigger (S3); FacetMenu the per-mode facet
// dropdown (S1); ParamVariantTable the matrix rail's parameter table
// (also the report's Matrix tab — S5); the per-mode pure layers live in
// compareModes/historyMode/matrixMode/defectMode.
export { default as CompareShell } from './CompareShell.vue'
export { default as ModeSwitch } from './ModeSwitch.vue'
export { default as BaseTrigger } from './BaseTrigger.vue'
export { default as FacetMenu } from './FacetMenu.vue'
export { default as ParamVariantTable } from './ParamVariantTable.vue'
export * from './compareModes'
export * from './historyMode'
export * from './matrixMode'
export * from './defectMode'
