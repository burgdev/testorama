/**
 * What the windowed lists of the report share (openspec
 * improve-web-performance, rulings R1 and R2): the height a row stands
 * until it is measured, and the keyboard's walk over a list's rows.
 */

/** the pointer's query, asked once: `matches` follows the device by itself,
 *  and a list asks every unmeasured row's height at each rebuild (thousands
 *  of rows, where a fresh query each time was the scroll's largest cost) */
let coarsePointer: MediaQueryList | undefined

/** a tree row's height by its kind and tier: 36 px, 30 at 640 px and
 *  under, 44 on a coarse pointer; the load-more row 36 at every tier */
export function rowHeight(loadMore: boolean, compact: boolean): number {
  if (loadMore) return 36
  if (typeof window !== 'undefined') coarsePointer ??= window.matchMedia?.('(pointer: coarse)')
  if (coarsePointer?.matches) return 44
  return compact ? 30 : 36
}

/** the row one step from `from` in `keys`, wrapping at both ends; from
 *  no row, ↓ takes the first and ↑ the last */
export function stepKey(keys: readonly string[], from: string, dir: 1 | -1): string | undefined {
  const at = keys.indexOf(from)
  return keys[at + dir] ?? keys[dir === 1 ? 0 : keys.length - 1]
}
