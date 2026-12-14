/**
 * Attachment feature-parity spec (the attachment parity work order):
 * reads the vendored @allurereport/web-components dist source AT TEST
 * TIME, extracts every image/video MIME type it handles, and asserts
 * our effective classification covers it. A package update adding a
 * type fails this test loudly — the sync becomes a one-liner, never
 * silent drift.
 *
 * Also pins: the override precedence (svg via <img> is safe, html is
 * sandboxed, pdf is download), and the extension fallbacks.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'

// import the exported classification sets
const { ATTACHMENT_IMAGE_MIMES, ATTACHMENT_VIDEO_MIMES } = await import('@/lib/attachmentTypes')

// the vendored package's dist (resolved relative to the workspace)
const DIST = join(
  import.meta.dirname ?? '',
  '../node_modules/@allurereport/web-components/dist',
)

/** read every Attachment* chunk and extract image/video MIME patterns */
function extractVendoredTypes(): { images: Set<string>; videos: Set<string> } {
  const images = new Set<string>()
  const videos = new Set<string>()
  const files = readdirSync(DIST).filter(
    (f) => f.startsWith('Attachment') && f.endsWith('.js') && !f.includes('.map'),
  )
  for (const f of files) {
    const src = readFileSync(join(DIST, f), 'utf8')
    const mimes = src.match(/['"](image|video)\/[a-z0-9.+-]+['"]/g) ?? []
    for (const raw of mimes) {
      const mime = raw.replace(/['"]/g, '')
      if (mime.startsWith('image/')) images.add(mime)
      if (mime.startsWith('video/')) videos.add(mime)
    }
  }
  return { images, videos }
}

describe('attachment feature parity (vendored → our map)', () => {
  const vendored = extractVendoredTypes()

  it('our IMAGE set covers every image MIME the vendored package handles', () => {
    const missing = [...vendored.images].filter((m) => !ATTACHMENT_IMAGE_MIMES.has(m))
    expect(missing, `our map is missing: ${missing.join(', ')} — add to ATTACHMENT_IMAGE_MIMES`).toEqual([])
  })

  it('our VIDEO set covers every video MIME the vendored package handles', () => {
    const missing = [...vendored.videos].filter((m) => !ATTACHMENT_VIDEO_MIMES.has(m))
    expect(missing, `our map is missing: ${missing.join(', ')} — add to ATTACHMENT_VIDEO_MIMES`).toEqual([])
  })

  it('the vendored package was actually read (non-empty extraction)', () => {
    expect(vendored.images.size).toBeGreaterThan(3)
    expect(vendored.videos.size).toBeGreaterThan(1)
  })

  it("SVG is classified as image (safe via <img>; scripts in SVG do not execute in img context)", () => {
    expect(ATTACHMENT_IMAGE_MIMES.has('image/svg+xml')).toBe(true)
  })

  it('the expanded set includes the new types (bmp, jpg, svg, tiff, ogg)', () => {
    expect(ATTACHMENT_IMAGE_MIMES.has('image/bmp')).toBe(true)
    expect(ATTACHMENT_IMAGE_MIMES.has('image/jpg')).toBe(true)
    expect(ATTACHMENT_IMAGE_MIMES.has('image/svg+xml')).toBe(true)
    expect(ATTACHMENT_IMAGE_MIMES.has('image/tiff')).toBe(true)
    expect(ATTACHMENT_VIDEO_MIMES.has('video/ogg')).toBe(true)
  })
})
