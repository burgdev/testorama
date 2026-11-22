/**
 * SHIM (add-design-system S1): the implementation lives in
 * `lib/entityId.ts` (one registry, one algorithm); `runNameTail` moved
 * to `lib/format.ts`. These names stay so callers keep compiling —
 * deleted in slice 7 (DESIGN.md §3.7).
 */
import { shortId } from './entityId'

export const shortRunId = (id: string | undefined | null): string => shortId('run', id)
export { runNameTail } from './format'
