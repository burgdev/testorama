/**
 * textTeaser (openspec add-compare-refinements, task 1 + the Opus
 * review §3): the pure derivation behind a collapsed different-textual
 * attachment pair's PREVIEW — the first diff HUNK in miniature: one
 * line of context, then the removed/added lines in change order,
 * never the full body. A collapsed pair must stay informative (the
 * owner's ask: "if different and text show maybe a few lines") while
 * the differences stay scannable: the teaser is a diff digest, each
 * line capped so one huge log line cannot become the preview, plus
 * the count of changed lines beyond the cap so truncation reads
 * honest.
 *
 * Same library family as TextCompare (diff@9, diffLines) so the teaser
 * and the opened diff always agree on what changed.
 */
import { diffLines } from 'diff'

export interface TeaserLine {
  kind: 'ctx' | 'add' | 'del'
  text: string
}

export interface Teaser {
  lines: TeaserLine[]
  /** changed lines beyond the preview (the honest "there is more") */
  more: number
}

/** ~3-5 changed lines per the ask: 4 reads well under the context line */
export const TEASER_LINE_CAP = 4
/** one line's preview cap; longer lines cut with an ellipsis */
export const TEASER_CHAR_CAP = 160

/**
 * The first diff hunk as a teaser: the context line that precedes it
 * (when one exists), then up to `maxChanged` changed lines. `more`
 * counts every changed non-empty line the whole diff holds beyond the
 * shown ones. null when there is nothing to preview (identical text,
 * or a diff made only of blank-line changes).
 */
export function diffTeaser(base: string, current: string, maxChanged: number = TEASER_LINE_CAP): Teaser | null {
  if (base === current) return null
  const chunks = diffLines(base, current)

  // the context line: the last non-empty line before the first change
  let context: TeaserLine | null = null
  let firstChange = -1
  for (let i = 0; i < chunks.length; i++) {
    const c = chunks[i]!
    if (c.added || c.removed) {
      firstChange = i
      break
    }
    const lines = c.value.split('\n').filter(Boolean)
    if (lines.length) context = { kind: 'ctx', text: cap(lines[lines.length - 1]!) }
  }
  if (firstChange < 0) return null

  // the hunk: the maximal run of changed chunks from firstChange.
  // `total` counts every changed non-empty line in the WHOLE diff, so
  // `more` stays honest about what the collapsed teaser hides; `shown`
  // only takes lines from the first hunk (pastHunk flips once a
  // context chunk ends it)
  const lines: TeaserLine[] = []
  if (context) lines.push(context)
  let shown = 0
  let total = 0
  let pastHunk = false
  for (let i = firstChange; i < chunks.length; i++) {
    const c = chunks[i]!
    const changed = c.added || c.removed
    if (!changed) pastHunk = true
    for (const raw of c.value.split('\n')) {
      if (!raw) continue // split artifacts and blank lines carry no preview
      if (!changed) continue
      total++
      if (!pastHunk && shown < maxChanged) {
        shown++
        lines.push({ kind: c.added ? 'add' : 'del', text: cap(raw) })
      }
    }
  }
  if (!total) return null
  return { lines, more: Math.max(0, total - shown) }
}

function cap(s: string): string {
  return s.length > TEASER_CHAR_CAP ? s.slice(0, TEASER_CHAR_CAP - 1) + '…' : s
}
