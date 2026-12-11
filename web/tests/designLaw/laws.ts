/**
 * The law registry ids (§4.3's table; the scan grammars live in
 * scan.ts, the ratchet + waiver counts in designSystemLaw.spec.ts).
 *
 * L21–L23 are the audit's second cluster (openspec
 * fix-audit-cluster-2, the R0 rulings):
 *   L21  R0-a — the muted-on-fill law (muted text only on the
 *        four-step surface ramp; on a fill, text steps to secondary)
 *   L22  R0-b — the text-opacity ban (quieter text picks a lower
 *        token, never opacity < 1; disabled states stay exempt)
 *   L23  the var() hex-fallback ban (no `var(--token, #hex)` outside
 *        styles/ — a fallback hex hides an unbound token, S-C3 #7)
 *
 * L24–L25 are the icon laws (openspec fix-icon-consistency, tasks 3.1–3.2
 * — the spec DRAFT numbered them L21/L22 before the audit's second
 * cluster took those ids; the laws are the same, the numbers are the next
 * free ones so no ratchet record moves):
 *   L24  ONE ICON PATH — `allureIcons.`, `lucide-vue-next`, a raw
 *        Allure icon id and `SvgIcon` appear only in ui/TorIcon.vue
 *        (the ~140 direct bypasses skipped the viewBox repair, the
 *        pixel sizing and the stroke rule; three surfaces drew cut off)
 *   L25  NAMES RESOLVE, SIZES SIT ON THE LADDER — every literal
 *        TorIcon name (static, ternary, config object, torAllureId)
 *        resolves in the registry, and every static `:size` is one of
 *        12 / 14 / 16 / 20 / 24 (the `maximize` dot shipped twice)
 *
 * L26 to L36 are the page anatomy's laws (openspec add-ui-page-anatomy,
 * design 0 and design 3). They sit BESIDE the ratchet, never inside it:
 * the ratchet loop iterates LAW_IDS alone, so no unmigrated view turns
 * the gate red and no known/<slice>.json is ever written for them. They
 * scan only the reach of the views listed in migratedViews.ts, and the
 * gate asserts zero violations and zero waivers per law:
 *   L26  one header per migrated routed view (TorPageHeader, TorPaneHeader
 *        or TorDetailHeader at level 1, or TorResourceState alone)
 *   L27  no hand page-title rule outside ui/ (an h1 or a title-named
 *        class at the text xl or md size with weight 600)
 *   L28  a TorFilter sits inside a TorFilterBar
 *   L29  at most one TorFilter per TorFilterBar
 *   L30  list rows are TorListRow (the structural arm reads the entry's
 *        rows files: a native row tag with `v-for`, or a tree row —
 *        one with `role="treeitem"` — repeated by an ancestor
 *        `<template v-for>`, the arm unify-defects-runs-anatomy adds;
 *        the CSS arm stays reach-wide)
 *   L31  a TorDetailHeader passes its entity id
 *   L32  section headings are TorSection (no text-transform uppercase
 *        outside the licensed set)
 *   L33  at most one TorToolbarMore per header, none beside one
 *   L34  the count line comes from the header's count prop (no hand
 *        subtitle or page-count rule in the view file)
 *   L35  one TorEmptyState per pane root, no prose empty paragraph
 *   L36  the status word's case (no text-transform capitalize outside
 *        the two parity files and the licensed plane chip)
 *
 * L37 is the filled primary's ring (openspec fix-micro-2026-12-05,
 * the plugin rules' UI review of record, round 6, Q1). It numbered
 * after the anatomy's laws because they had taken L26 to L36, but it
 * sits IN the ratchet loop with L1 to L25, corpus-wide, its known
 * lists empty by construction:
 *   L37  A FILLED PRIMARY NEVER WEARS THE INSET RING — no element
 *        carries `tor-btn`, `primary` and `tor-ring-inset` in one
 *        static class attribute (the inset ring is the ring colour
 *        painted inside the border box, and the primary fill is that
 *        same token: the focused verb showed nothing at all)
 *
 * L38 is the one popover engine (openspec fix-a11y-floors-and-
 * popovers, design 2; R4). It sits IN the ratchet loop beside L1 to
 * L25 and L37, corpus-wide, its known lists empty by construction (the
 * six raw sites moved onto the engine in the same change):
 *   L38  ONE POPOVER ENGINE — no `<NPopover` (or `<n-popover`) tag in
 *        a `.vue` file under `web/src` outside `components/ui/`
 *        (`ui/TorPopover` owns the popover keyboard contract K1 to K7;
 *        `NDropdown` is outside the law)
 *
 * L39 is the style blocks' own shape (openspec fix-phone-tier-report-and-
 * picker-defects, design 7; the grammar's line G8, G7 being L21's
 * cross-file arm landed in fix-contrast-gate-mechanics). It sits IN the
 * ratchet loop beside L1 to L25,
 * L37 and L38, corpus-wide over every `.vue` under `web/src`, its known
 * lists empty by construction (the remedy is the move, never a listing):
 *   L39  NO RULE OUTSIDE A STYLE BLOCK — a `.vue` file's top level
 *        carries its blocks alone (template, script, style, custom): any
 *        non-whitespace text outside every block is a violation, named by
 *        the file and the text's first line (a comment, HTML or block, is
 *        not text); a stray `</style>` with no style block open, a `<style`
 *        opened inside an open style block and a style block left open at
 *        the end of the file are violations each. The SFC compiler drops
 *        top-level text in silence: a rule after the last `</style>` never
 *        reaches the built CSS (the tags row lost its flex and 8px gap for
 *        five weeks; the filter groups editor nine rules for as long)
 */
export type LawId =
  | 'L1' | 'L2' | 'L3' | 'L4' | 'L5' | 'L6' | 'L7' | 'L8' | 'L9' | 'L10'
  | 'L11' | 'L12' | 'L13' | 'L14' | 'L15' | 'L16' | 'L17' | 'L18' | 'L19' | 'L20'
  | 'L21' | 'L22' | 'L23' | 'L24' | 'L25' | 'L37' | 'L38' | 'L39'

export const LAW_IDS: LawId[] = [
  'L1', 'L2', 'L3', 'L4', 'L5', 'L6', 'L7', 'L8', 'L9', 'L10',
  'L11', 'L12', 'L13', 'L14', 'L15', 'L16', 'L17', 'L18', 'L19', 'L20',
  'L21', 'L22', 'L23', 'L24', 'L25',
  // L26 to L36 are the anatomy's (ANATOMY_LAW_IDS below, beside this loop)
  'L37',
  'L38',
  'L39',
]

/** the style-blocks law's grammar line (design-system's ratchet requirement,
 *  the grammar's G8): the one place the line's letter is spelled outside
 *  the scan's own comment */
export const L39_GRAMMAR_LINE = 'G8'

/** the page anatomy's laws (add-ui-page-anatomy, design 0's table: the
 *  records numbered them L21 to L31, but L21 to L25 were already taken
 *  above, so they are the next free ids and no ratchet record moves).
 *  They live beside LAW_IDS, never inside it: the shrink-only ratchet
 *  loop and the SEED mode iterate LAW_IDS alone, and these laws take no
 *  known/<slice>.json entries at all (design 3). */
export type AnatomyLawId =
  | 'L26' | 'L27' | 'L28' | 'L29' | 'L30' | 'L31' | 'L32' | 'L33' | 'L34' | 'L35' | 'L36'

export const ANATOMY_LAW_IDS: AnatomyLawId[] = [
  'L26', 'L27', 'L28', 'L29', 'L30', 'L31', 'L32', 'L33', 'L34', 'L35', 'L36',
]
