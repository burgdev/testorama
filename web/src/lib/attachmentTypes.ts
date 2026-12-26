/**
 * The effective attachment classification sets — the vendored package's
 * type coverage (extracted from @allurereport/web-components dist) as
 * the BASE, with OUR security overrides merged on top (attachment
 * parity work order).
 *
 * OVERRIDES (ours, never the package's):
 * - svg: classified as image via <img> (scripts inside SVG don't execute
 *   in the img context; the server's CSP adds defense in depth)
 * - html: sandboxed iframe with the object-URL pattern
 * - the 512KB inline cap (tooBigForInline)
 * - application/pdf: DOWNLOAD (the vendored package doesn't inline it)
 *
 * EXPORTED for the feature-parity test (tests read the vendored dist
 * source and assert our map covers it — a package update adding a type
 * fails the test loudly, the sync becomes a one-liner, never silent
 * drift).
 */
import type { InjectionKey, Ref } from 'vue'

export const ATTACHMENT_IMAGE_MIMES = new Set([
  'image/png', 'image/jpeg', 'image/jpg', 'image/gif', 'image/webp',
  'image/bmp', 'image/svg+xml', 'image/tiff',
])

export const ATTACHMENT_VIDEO_MIMES = new Set([
  'video/mp4', 'video/webm', 'video/ogg',
])

/** the text/code MIME family the vendored viewer renders as code */
export const ATTACHMENT_TEXT_PREFIXES = ['text/']
export const ATTACHMENT_TEXT_EXACT = new Set([
  'application/json', 'application/javascript', 'application/ecmascript',
  'application/typescript', 'application/x-yaml', 'application/yaml',
  'application/xml',
])
export const ATTACHMENT_TEXT_SUFFIXES = ['+json', '+xml', '+yaml']

/** the languages a syntax switch is offered for: the package's highlighter
 *  has them and colours them. It has no YAML, and it draws both CSV tokens in
 *  the text's own colour: a switch there would change nothing (openspec
 *  fix-attachment-viewer-ux, R4) */
export const COLOURED_LANGUAGES = new Set([
  'json', 'markup', 'markdown', 'javascript', 'typescript', 'python', 'css', 'java',
])

/** what an attachment's one view draws, in its row and in its dialog */
export type AttachmentViewKind =
  | 'failed' | 'removed' | 'empty' | 'none' | 'too-big' | 'unreadable' | 'loading'
  | 'image' | 'video' | 'imagediff' | 'table' | 'html' | 'markdown' | 'code'
  | 'chart' | 'chart-empty' | 'chart-refused'

/** set by a detail that lies beneath the full-size view: its attachment rows
 *  take no part in the URL's `fs` (openspec fix-attachment-viewer-ux, R1) */
export const FS_BENEATH: InjectionKey<Readonly<Ref<boolean>>> = Symbol('fs-beneath')

/** the attachment the page has shown under `fs` ('' none). The page holds it,
 *  so a detail mounted anew (a window crossing 1024 swaps the pane for the
 *  sheet) does not take the file for a cold link's */
export const FS_SHOWN: InjectionKey<Ref<string>> = Symbol('fs-shown')

/** the explicit echarts content-type (the convention: adapters emit this
 *  OR just save the option JSON with a .echarts.json extension) */
export const ATTACHMENT_ECHARTS_MIMES = new Set([
  'application/vnd.echarts+json',
])

/** shape-probe: a bare application/json that LOOKS like an echarts option
 *  (series array + any axis/dataset/legend) classifies as echarts —
 *  adapters can just save a JSON definition with zero ceremony */
export function looksLikeEchartsOption(json: unknown): boolean {
  if (!json || typeof json !== 'object' || Array.isArray(json)) return false
  const obj = json as Record<string, unknown>
  if (!Array.isArray(obj.series)) return false
  const hasChartMarker = 'xAxis' in obj || 'yAxis' in obj || 'dataset' in obj || 'legend' in obj
  return hasChartMarker
}
