# fix-icon-ledgers: the classification ledgers describe the shipped glyphs

## Why

The icon change (`4f06ec0a`, its follow-ups `34158afc`) replaced the typed
dropdown carets with the registry's chevron at the 12px rung. Three
source-scan laws still describe the typed carets, and are red at HEAD
since that landing:

- `auditFixCluster3.spec.ts` (finding 11, L13): CasesView's
  `.groupsel-caret` must carry `font-size: var(--tor-text-min)`. The
  caret is now a wrapper holding a 12px icon.
- `defectsFloorsFx.spec.ts` (M7, the classification ledger matches every
  zone file exactly): the ledger still lists the registry lane's
  `.rl-caret` typed glyph.
- `reportTypeFloor.spec.ts` (RECORDED USER RULING 2, the report's
  classification ledger): it still lists the report view's `.rp-caret`
  typed glyph.

The full-suite battery on `34ba46fc` found them; the landing's targeted
gates had not included them. The product behaves as the laws intend; their
letter is behind.

## The rulings

The laws' intent stands: a caret reads at least the 12px floor, and every
small-font use is classified. Each law is brought to the shipped truth:

- a caret that is a registry icon at the 12px rung satisfies the floor by
  construction, so the assertion names the icon (or a wrapper with no
  font-size below the floor);
- a ledger drops its typed-glyph entry, or re-classifies it as an icon
  rung if the ledger's vocabulary has that class.

No law is weakened: each must still go red on a planted typed caret below
the floor, shown before it lands.

## Scope

Three spec files and any ledger data they read. No product code.
