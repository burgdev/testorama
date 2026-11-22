/**
 * SHIM (add-design-system S1): the implementation lives in
 * `lib/entityId.ts` (one registry, one algorithm). These names stay so
 * callers keep compiling — deleted in slice 7 (DESIGN.md §3.7).
 */
import { shortId } from './entityId'

export const shortDefectId = (id: string | undefined | null): string => shortId('defect', id)
export const shortSuggestionId = (id: string | undefined | null): string =>
  shortId('suggestion', id)
