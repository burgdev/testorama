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
