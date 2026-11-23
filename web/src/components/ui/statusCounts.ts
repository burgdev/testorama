/**
 * The counts vocabulary the ui/ status primitives speak (S7's
 * relocation ruling): STRUCTURAL — the api's `Counts` satisfies it
 * (its optional knownFails/newFails extras are irrelevant to the
 * chips), and `ui/` never imports `@/api` (the tier law, L5).
 * `flaky` rides the same shape so the amber mark stays a sibling of
 * the status fills without being one of them.
 */
export interface StatusCounts {
  passed: number
  failed: number
  broken: number
  skipped: number
  unknown: number
  total: number
  flaky: number
}
