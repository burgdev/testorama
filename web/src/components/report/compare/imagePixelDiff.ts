/**
 * imagePixelDiff (openspec add-report-v3, C1): the canvas pixel-diff
 * that feeds Allure ImageDiff's `diff` prop — the design's "canvas
 * pixel-diff util feeds the diff mode": any two screenshots gain a
 * highlight-diff view, not just pairs whose adapter shipped one.
 *
 * Split in two so the pixel law is testable without a canvas:
 *   diffPixelBuffers    PURE — two RGBA buffers + an output buffer,
 *                      highlights the current-side pixels that moved;
 *                      returns the changed-pixel count
 *   imagePixelDiffUrl  the plumbing — loads both sources, draws,
 *                      reads back a PNG data URL (null when canvases
 *                      or images are unavailable, e.g. jsdom)
 *
 * Semantics (the classic visual-regression diff): compare over the
 * UNION of both extents; a pixel moved when any channel moves more
 * than the tolerance; the output shows the CURRENT side with moved
 * pixels overdrawn in the highlight color (missing current pixels —
 * the image shrank — stay visible as a translucent wash).
 */

export interface PixelDiffOptions {
  /** max per-channel delta (0-255) that still counts as the same
   *  pixel; screenshotted UIs re-render with antialiasing noise, so 0
   *  would paint everything red on effectively-identical pairs */
  tolerance?: number
  /** the highlight RGB painted over moved pixels */
  highlight?: [number, number, number]
}

export const DEFAULT_TOLERANCE = 25
/** the failed-status red the UI already uses for "moved" (E05252) */
export const DEFAULT_HIGHLIGHT: [number, number, number] = [224, 82, 82]

/**
 * PURE pixel core: compare base vs current RGBA over the same
 * rectangle (the caller pads smaller buffers by passing the union
 * size — out-of-bounds reads as transparent). `out` receives the
 * current side with moved pixels highlighted. Returns how many pixels
 * moved.
 */
export function diffPixelBuffers(
  base: Uint8ClampedArray,
  current: Uint8ClampedArray,
  out: Uint8ClampedArray,
  opts: PixelDiffOptions = {},
): number {
  const tolerance = opts.tolerance ?? DEFAULT_TOLERANCE
  const [hr, hg, hb] = opts.highlight ?? DEFAULT_HIGHLIGHT
  const n = out.length
  if (base.length !== n || current.length !== n) {
    throw new Error(`diffPixelBuffers: buffer size mismatch (base ${base.length}, current ${current.length}, out ${n})`)
  }
  let changed = 0
  for (let i = 0; i < n; i += 4) {
    const ba = base[i + 3]!
    const ca = current[i + 3]!
    const moved =
      Math.abs(base[i]! - current[i]!) > tolerance ||
      Math.abs(base[i + 1]! - current[i + 1]!) > tolerance ||
      Math.abs(base[i + 2]! - current[i + 2]!) > tolerance ||
      Math.abs(ba - ca) > tolerance
    if (moved) {
      changed++
      // keep the current pixel's alpha when it has content; a fully
      // missing current pixel stays visible as a translucent wash so
      // shrinkage reads as a change, not as nothing
      out[i] = hr
      out[i + 1] = hg
      out[i + 2] = hb
      out[i + 3] = ca >= 16 ? ca : 200
    } else {
      out[i] = current[i]!
      out[i + 1] = current[i + 1]!
      out[i + 2] = current[i + 2]!
      out[i + 3] = ca
    }
  }
  return changed
}

/** read one pixel safely from a possibly-smaller buffer (out of
 *  bounds reads as transparent — the union-rectangle rule) */
function px(buf: Uint8ClampedArray, w: number, x: number, y: number): [number, number, number, number] {
  if (x < 0 || y < 0 || x >= w || (x + y * w) * 4 + 3 >= buf.length) return [0, 0, 0, 0]
  const i = (x + y * w) * 4
  return [buf[i]!, buf[i + 1]!, buf[i + 2]!, buf[i + 3]!]
}

function ctx2d(canvas: HTMLCanvasElement): CanvasRenderingContext2D | null {
  return canvas.getContext('2d', { willReadFrequently: true } as CanvasRenderingContext2DSettings)
}

function loadImage(src: string): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => resolve(null)
    img.src = src
  })
}

export interface PixelDiffResult {
  /** PNG data URL for the highlighted diff image (ImageDiff's diff prop) */
  url: string
  /** how many pixels moved (0 = visually identical under tolerance) */
  changed: number
}

/**
 * Compute the highlighted pixel diff of two image sources. Returns
 * null when the environment cannot (no 2d canvas, a side failed to
 * load) — callers degrade to the modes that do not need a diff image.
 */
export async function imagePixelDiffUrl(
  baseSrc: string,
  currentSrc: string,
  opts: PixelDiffOptions = {},
): Promise<PixelDiffResult | null> {
  const [base, current] = await Promise.all([loadImage(baseSrc), loadImage(currentSrc)])
  if (!base || !current) return null

  const w = Math.max(base.naturalWidth, current.naturalWidth)
  const h = Math.max(base.naturalHeight, current.naturalHeight)
  if (!w || !h) return null

  const mk = (img: HTMLImageElement | null) => {
    const c = document.createElement('canvas')
    c.width = w
    c.height = h
    const g = ctx2d(c)
    if (!g) return null
    if (img) g.drawImage(img, 0, 0)
    return g.getImageData(0, 0, w, h).data
  }
  const baseData = mk(base)
  const currentData = mk(current)
  if (!baseData || !currentData) return null

  const outCanvas = document.createElement('canvas')
  outCanvas.width = w
  outCanvas.height = h
  const outCtx = ctx2d(outCanvas)
  if (!outCtx) return null
  const outImage = outCtx.createImageData(w, h)

  // normalize to union-size buffers via the bounds-safe reader, then
  // run the pure core over the full rectangle
  const n = w * h * 4
  const baseBuf = new Uint8ClampedArray(n)
  const curBuf = new Uint8ClampedArray(n)
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const i = (y * w + x) * 4
      const b = px(baseData, w, x, y)
      const c2 = px(currentData, w, x, y)
      baseBuf[i] = b[0]
      baseBuf[i + 1] = b[1]
      baseBuf[i + 2] = b[2]
      baseBuf[i + 3] = b[3]
      curBuf[i] = c2[0]
      curBuf[i + 1] = c2[1]
      curBuf[i + 2] = c2[2]
      curBuf[i + 3] = c2[3]
    }
  }
  const changed = diffPixelBuffers(baseBuf, curBuf, outImage.data, opts)
  outCtx.putImageData(outImage, 0, 0)
  try {
    return { url: outCanvas.toDataURL('image/png'), changed }
  } catch {
    return null /* tainted canvas — degrade, never throw */
  }
}
