/**
 * RunsGroupHeader's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

/** one group's display shape (built by RunsSurface) */
export interface RunsGroupData {
  kind: 'run' | 'case'
  /** the expansion key: testrunId under runs, caseId under tests */
  key: string
  /** the count sentence's parts: matched n, total m (null = unknown) */
  countMatched: number
  countTotal: number | null
  /** the FULL sentence (title + aria — opus 1.6) */
  countSentence: string
  /** the visible tail after the Counter island ('of N' | 'of N runs matched') */
  countTailText: string
  lastAt: number
  /** kind 'run' facts */
  runTitle: string
  branch: string
  /** the props line (chosen-first, capped) + the hidden rest + all */
  lineProps: [string, string][]
  hiddenProps: [string, string][]
  allProps: [string, string][]
  /** kind 'case': the case's full-name label */
  label: string
}
