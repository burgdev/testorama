/**
 * SHIM (add-design-system S1): the implementation lives in
 * `lib/entityId.ts` (one registry, one algorithm). These names stay so
 * callers keep compiling — deleted in slice 7 (DESIGN.md §3.7).
 */
import { shortId } from './entityId'

export const shortCaseId = (id: string | undefined | null): string => shortId('case', id)
export const shortCaseRevisionId = (id: string | undefined | null): string =>
  shortId('caseRevision', id)
