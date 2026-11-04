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
])
export const ATTACHMENT_TEXT_SUFFIXES = ['+json', '+xml', '+yaml']
