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
 */
export type LawId =
  | 'L1' | 'L2' | 'L3' | 'L4' | 'L5' | 'L6' | 'L7' | 'L8' | 'L9' | 'L10'
  | 'L11' | 'L12' | 'L13' | 'L14' | 'L15' | 'L16' | 'L17' | 'L18' | 'L19' | 'L20'
  | 'L21' | 'L22' | 'L23' | 'L24' | 'L25'

export const LAW_IDS: LawId[] = [
  'L1', 'L2', 'L3', 'L4', 'L5', 'L6', 'L7', 'L8', 'L9', 'L10',
  'L11', 'L12', 'L13', 'L14', 'L15', 'L16', 'L17', 'L18', 'L19', 'L20',
  'L21', 'L22', 'L23', 'L24', 'L25',
]
