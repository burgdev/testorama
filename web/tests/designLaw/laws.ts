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
 */
export type LawId =
  | 'L1' | 'L2' | 'L3' | 'L4' | 'L5' | 'L6' | 'L7' | 'L8' | 'L9' | 'L10'
  | 'L11' | 'L12' | 'L13' | 'L14' | 'L15' | 'L16' | 'L17' | 'L18' | 'L19' | 'L20'
  | 'L21' | 'L22' | 'L23'

export const LAW_IDS: LawId[] = [
  'L1', 'L2', 'L3', 'L4', 'L5', 'L6', 'L7', 'L8', 'L9', 'L10',
  'L11', 'L12', 'L13', 'L14', 'L15', 'L16', 'L17', 'L18', 'L19', 'L20',
  'L21', 'L22', 'L23',
]
