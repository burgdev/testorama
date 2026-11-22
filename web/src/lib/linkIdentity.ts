/**
 * SHIM (add-design-system S1): the implementation lives in
 * `lib/entityId.ts` (one registry, one algorithm). This name stays so
 * callers keep compiling — deleted in slice 7 (DESIGN.md §3.7).
 */
import { shortId } from './entityId'

export const shortLinkId = (id: string | undefined | null): string => shortId('link', id)
