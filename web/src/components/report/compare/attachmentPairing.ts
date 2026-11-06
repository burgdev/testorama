/**
 * attachmentPairing (openspec add-report-v3, C1 — specs/compare
 * "Attachment comparison by kind"): the PRIMITIVE that pairs
 * attachments across the two sides of a compare and classifies every
 * pair into a compare FAMILY:
 *
 *   image  both sides are image-kind → ImageCompare.vue (Allure's
 *          ImageDiff REUSED + our OnionSkin)
 *   text   both sides are code-viewable → TextCompare.vue (jsdiff) +
 *          the synced CodeViewer pair as the default view
 *   other  everything else (or mismatched kinds) → plain side-by-side
 *          through the natural per-kind element (video, download, ...)
 *
 * PAIRING LAW (inherited from the compare section's established
 * semantics): by NAME, duplicates in document order via a name#seq
 * occurrence key — never last-wins. Content identity is the blob hash
 * (link.id IS the content hash the synthesizer bakes in): equal ids
 * are bit-for-bit identical bytes, unequal ids read "content
 * differs".
 *
 * The KIND classification mirrors the attachment chip's serving
 * classification (lib/attachmentTypes sets — the parity-test-pinned
 * vendored coverage): the same kinds that preview as images compare as
 * images, the same text family that renders through CodeViewer diffs
 * as text. Mismatched kinds (a png renamed to .txt between runs)
 * honestly fall to "other" rather than force a meaningless diff.
 */
import type { ViewerAttachmentLink } from '@/api/types'
import {
  ATTACHMENT_IMAGE_MIMES,
  ATTACHMENT_VIDEO_MIMES,
  ATTACHMENT_TEXT_EXACT,
  ATTACHMENT_TEXT_SUFFIXES,
} from '@/lib/attachmentTypes'
import type { CompareFamily } from './compareModePrefs'

/** one side of a pair: the link plus WHERE it lives (its own run's
 *  result mount — base and current results sit in different runs) */
export interface AttachmentSide {
  testrunId: string
  resultId: string
  link: ViewerAttachmentLink
}

/** a paired row: both sides, or a one-sided gap */
export interface AttachmentPair {
  /** name#occurrence — stable across re-renders, unique per row */
  key: string
  name: string
  /** 0-based occurrence of this name within its side (duplicates) */
  seq: number
  family: CompareFamily
  base?: AttachmentSide
  current?: AttachmentSide
  onlyBase: boolean
  onlyCurrent: boolean
  /** both present, equal blob hash */
  identical: boolean
  /** both present, differing blob hash */
  contentChanged: boolean
}

type ChipKind = 'image' | 'video' | 'csv' | 'html' | 'markdown' | 'echarts' | 'text' | 'download' | 'missed'

const MIME_RE = /^([a-z0-9.+-]+)\/([a-z0-9.+-]+)$/i

/** the chip's serving classification, read from the shared sets (the
 *  parity conformance test pins these to the vendored package's
 *  coverage — extend there, never fork here) */
export function attachmentChipKind(link: ViewerAttachmentLink): ChipKind {
  if (link.missed) return 'missed'
  const name = link.name || link.originalFileName || ''
  const m = (link.contentType ?? '').trim().toLowerCase()
  if (ATTACHMENT_IMAGE_MIMES.has(m)) return 'image'
  if (ATTACHMENT_VIDEO_MIMES.has(m)) return 'video'
  if (m === 'text/csv' || m === 'text/tab-separated-values') return 'csv'
  if (m === 'text/html') return 'html'
  if (m === 'text/markdown') return 'markdown'
  if (m === 'application/vnd.echarts+json' || /\.echarts\.json$/i.test(name)) return 'echarts'
  if (m.startsWith('text/') || ATTACHMENT_TEXT_EXACT.has(m) || ATTACHMENT_TEXT_SUFFIXES.some((s) => m.endsWith(s))) {
    return 'text'
  }
  if (!m || !MIME_RE.test(m)) {
    // undeclared/invalid: the NAME decides among the kinds the server
    // itself would serve (the chip's inert-beats-clever fallback)
    if (/\.(csv|tsv)$/i.test(name)) return 'csv'
    if (/\.x?html?$/i.test(name)) return 'html'
    if (/\.ma?rkd?o?w?n$/i.test(name)) return 'markdown'
    if (/\.(txt|log|json|xml|yaml|yml|md|env|ini|cfg|conf)$/i.test(name)) return 'text'
    if (/\.(png|jpe?g|gif|webp|bmp|svg|tiff?)$/i.test(name)) return 'image'
    if (/\.(mp4|webm|ogv|ogg)$/i.test(name)) return 'video'
    return 'download'
  }
  return 'download'
}

const TEXTISH: ReadonlySet<ChipKind> = new Set(['text', 'csv', 'html', 'markdown', 'echarts'])

/** the compare family for a (possibly one-sided) pair: both sides must
 *  agree on the family for a meaningful compare; a missing side adopts
 *  the present side's family; a mismatch (image vs text) is "other" */
export function compareFamily(base?: ViewerAttachmentLink, current?: ViewerAttachmentLink): CompareFamily {
  const bk = base ? attachmentChipKind(base) : null
  const ck = current ? attachmentChipKind(current) : null
  if (bk && ck) {
    if (bk === 'image' && ck === 'image') return 'image'
    if (TEXTISH.has(bk) && TEXTISH.has(ck)) return 'text'
    return 'other'
  }
  const only = bk ?? ck
  if (!only) return 'other'
  if (only === 'image') return 'image'
  if (TEXTISH.has(only)) return 'text'
  return 'other'
}

/** index a side's attachments by name occurrence (document order) so
 *  duplicate names pair in order — the pairing law, shared shape with
 *  the compare section's attachments diff */
function indexByName(sides: AttachmentSide[]): { side: AttachmentSide; name: string; seq: number }[] {
  const seen = new Map<string, number>()
  return sides.map((side) => {
    const name = side.link.name || side.link.originalFileName || 'attachment'
    const seq = seen.get(name) ?? 0
    seen.set(name, seq + 1)
    return { side, name, seq }
  })
}

/**
 * Pair two sides' attachments by name (occurrence-ordered). Base rows
 * come first in document order, then current-only rows — the same row
 * grammar as the compare section's attachments diff, so C4's change
 * list and C2's restyle read the same ordering.
 */
export function pairAttachments(base: AttachmentSide[], current: AttachmentSide[]): AttachmentPair[] {
  const left = indexByName(base)
  const right = indexByName(current)
  const rightByKey = new Map(right.map((x) => [`${x.name}#${x.seq}`, x.side]))
  const seen = new Set<string>()
  const pairs: AttachmentPair[] = []

  const push = (name: string, seq: number, b?: AttachmentSide, c?: AttachmentSide) => {
    pairs.push({
      key: `${name}#${seq}`,
      name,
      seq,
      family: compareFamily(b?.link, c?.link),
      base: b,
      current: c,
      onlyBase: !!b && !c,
      onlyCurrent: !b && !!c,
      identical: !!b && !!c && b.link.id === c.link.id,
      contentChanged: !!b && !!c && b.link.id !== c.link.id,
    })
  }

  for (const x of left) {
    seen.add(x.name + '#' + x.seq)
    push(x.name, x.seq, x.side, rightByKey.get(x.name + '#' + x.seq))
  }
  for (const x of right) {
    if (!seen.has(x.name + '#' + x.seq)) push(x.name, x.seq, undefined, x.side)
  }
  return pairs
}

/** the byte-url path for one side (the same mount the chip fetches;
 *  apiBlob attaches auth, element srcs ride object URLs) */
export { attachmentUrl } from '../resultDoc'
