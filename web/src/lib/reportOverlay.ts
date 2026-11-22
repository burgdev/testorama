/**
 * The report's URL-backed fullscreen rungs (fix-attachment-back, the
 * owner: "In mobile when i open an attachment i want to use back
 * button to close it" — the design system's navigation-layer ruling
 * delivered for the fullscreen family).
 *
 * THE OPEN STATE IS THE URL (the DetailSheet pattern's law): a
 * fullscreen rung opened on the report pushes a hash segment
 * (`att=<id>` / `full=result`), hardware Back pops it and the overlay
 * closes while the report stays (same scroll, same selection); the
 * dismissal paths (X, Esc, backdrop) REPLACE so they leave no history
 * litter; the shared URL reopens the rung on load.
 *
 * This module is the WIRING contract, not the grammar (the grammar
 * lives in lib/reportHash — parse + overlayReportHash). The report
 * view (TestRunReportView) is the ONE provider: it owns the router
 * writes. The deep surfaces that host rungs — AttachmentChip's
 * fullscreen preview, the detail's tab reveal — INJECT this context and stay CONTROLLED:
 * `open` is derived from `att`, every close path calls `closeAtt` and
 * the host clears the URL. Hosts that never provide it (the external
 * standalone view, the compare surfaces) get honest view-state flags
 * instead — the grammar is the report route's own, and a chip must
 * not navigate a route it does not own.
 */
import type { InjectionKey, Ref } from 'vue'
import type { ReportFullKey } from '@/lib/reportHash'

/** the overlay rung context the report view provides */
export interface ReportOverlayHash {
  /** the attachment id the URL names ('' = no preview rung) */
  att: Ref<string>
  /** the fullscreen dialog key the URL names ('' = no dialog rung) */
  full: Ref<string>
  /** true while the view's mount-time DEEP-LINK SEED composes the
   *  base + rung history entries — concurrent hash writers (the att
   *  reveal's detail-tab write) hold off until it flips false, so the
   *  seed's replace+push dance is never cancelled mid-compose */
  seeding: Ref<boolean>
  /** open the attachment preview rung: PUSH (Back closes it) */
  openAtt: (id: string) => void
  /** dismiss the attachment preview rung: REPLACE (no history litter) */
  closeAtt: () => void
  /** open a fullscreen dialog rung: PUSH (Back closes it) */
  openFull: (key: ReportFullKey) => void
  /** dismiss a fullscreen dialog rung: REPLACE (no history litter) */
  closeFull: () => void
}

export const reportOverlayKey: InjectionKey<ReportOverlayHash> = Symbol('report-overlay-hash')
