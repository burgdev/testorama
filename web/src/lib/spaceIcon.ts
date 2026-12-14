/**
 * The space icon client pipeline (fix-nav-selectors, task 3): the
 * owner's ruling verbatim — "svg or png, with crop option and reduce
 * it before storing". Everything happens IN THE BROWSER before any
 * upload: raster inputs (png/jpg/webp) crop to a SQUARE and downscale
 * to 128px (2× the largest box the mark ever renders in, retina-safe),
 * re-encoded as png; svg passes through untouched (vector — the server
 * sanitizes and caps it; rasterizing would throw away the scalability
 * the format is chosen for). The server re-verifies every cap anyway;
 * this module is the UX, not the boundary.
 *
 * The crop model: one source-space square (sx, sy, side) inside the
 * decoded image — the picker UI pans/zooms to produce it, this module
 * executes it. API:
 *
 *   acceptedSpaceIcon(file)      → shape gate (mime + raw size cap)
 *   decodeSpaceIcon(file)        → ImageBitmap + natural size
 *   cropSpaceIconToPng(bitmap, crop) → Blob (png, 128×128, ~few KiB)
 *   svgSpaceIconBytes(file)      → the raw svg bytes (pass-through)
 */
export const SPACE_ICON_TARGET = 128
export const SPACE_ICON_MAX_SOURCE = 8 * 1024 * 1024 // 8 MiB raw input

export type SpaceIconCrop = { sx: number; sy: number; side: number }

export type SpaceIconKind = 'svg' | 'png'

export function acceptedSpaceIconKind(file: File): SpaceIconKind | null {
  if (file.size > SPACE_ICON_MAX_SOURCE) return null
  if (file.type === 'image/svg+xml' || /\.svg$/i.test(file.name)) return 'svg'
  if (
    file.type === 'image/png' ||
    file.type === 'image/jpeg' ||
    file.type === 'image/webp' ||
    /\.(png|jpe?g|webp)$/i.test(file.name)
  ) {
    return 'png' // the crop pipeline always re-encodes raster to png
  }
  return null
}

/** decode to a bitmap (the crop stage's source); JPEG/WebP/PNG all ride
 *  createImageBitmap, SVG decodes too (rasterized at natural size —
 *  svg files never take the crop lane, but decode must not throw). */
export async function decodeSpaceIcon(file: File): Promise<ImageBitmap> {
  return await createImageBitmap(file)
}

/** execute the crop: draw the source square into a target×target canvas
 *  (high quality downscale) and re-encode as png. The output is a few
 *  KiB by construction — "reduce it before storing" is the pipeline's
 *  whole point. */
export async function cropSpaceIconToPng(
  bitmap: ImageBitmap,
  crop: SpaceIconCrop,
  target = SPACE_ICON_TARGET,
): Promise<Blob> {
  const canvas = document.createElement('canvas')
  canvas.width = target
  canvas.height = target
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('canvas unavailable')
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(bitmap, crop.sx, crop.sy, crop.side, crop.side, 0, 0, target, target)
  return await new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('encode failed'))), 'image/png')
  })
}

/** the svg lane: bytes as-is (the server sanitizes); the name check is
 *  a convenience, the sniff on the server is the truth. */
export async function svgSpaceIconBytes(file: File): Promise<Blob> {
  return file
}
