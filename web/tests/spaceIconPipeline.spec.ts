/**
 * The space icon client pipeline (fix-nav-selectors, task 3): the
 * owner's ruling verbatim — "svg or png, with crop option and reduce
 * it before storing. Store as blob in DB". Pins the CLIENT half:
 *
 *   1. the shape gate: svg/png/jpg/webp under 8 MiB pass; everything
 *      else refuses (one honest kind answer)
 *   2. the crop execution: the committed source square maps to
 *      drawImage(src sx,sy,side,side → 0,0,128,128) — a SQUARE,
 *      downscaled to 128px, re-encoded png ("reduce it before storing"
 *      happens in the browser; jsdom's canvas is mocked)
 *   3. the svg lane passes the bytes through untouched (the server
 *      sanitizes — rasterizing would discard the vector)
 *   4. the upload wire: the raw body rides the api client's rawBody
 *      lane with the image content type (never JSON-serialized)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

/** the crop executor seam: the REAL pipeline by default (the unit test
 *  below exercises it against a mocked canvas); the editor-flow test
 *  swaps in a recorder because jsdom has no 2d context for the real
 *  one. A mutable holder, not a bare let — the vi.mock factory closes
 *  over the object, never the binding. */
const cropStub: { fn: null | ((b: ImageBitmap, c: { sx: number; sy: number; side: number }) => Promise<Blob>) } = { fn: null }
vi.mock('@/lib/spaceIcon', async (importOriginal) => {
  const real = await importOriginal<typeof import('@/lib/spaceIcon')>()
  return {
    ...real,
    cropSpaceIconToPng: (b: ImageBitmap, c: { sx: number; sy: number; side: number }) =>
      cropStub.fn ? cropStub.fn(b, c) : real.cropSpaceIconToPng(b, c),
  }
})

const { acceptedSpaceIconKind, svgSpaceIconBytes, SPACE_ICON_TARGET } = await import('@/lib/spaceIcon')
const SpaceIconEditor = (await import('@/components/settings/SpaceIconEditor.vue')).default

/** a fake ImageBitmap: size only (the pipeline reads width/height + the
 *  canvas draw call verifies the source rect) */
function fakeBitmap(w: number, h: number): ImageBitmap {
  return { width: w, height: h, close: () => {} } as unknown as ImageBitmap
}

/** the REAL crop executor (bypasses the module mock — the unit
 *  contract, run against a mocked canvas) */
const realCrop = (await vi.importActual<typeof import('@/lib/spaceIcon')>('@/lib/spaceIcon')).cropSpaceIconToPng

/** jsdom has no canvas 2d context: createElement('canvas') with a
 *  recording stub — installed ONLY inside the crop unit test (a global
 *  mock breaks Vue's own element mounting) */
let drawCalls: { sx: number; sy: number; side: number; target: number }[] = []
function installCanvasMock() {
  const origCreate = document.createElement.bind(document)
  return vi.spyOn(document, 'createElement').mockImplementation((tag: string) => {
    if (tag !== 'canvas') return origCreate(tag)
    return {
      width: 0,
      height: 0,
      getContext: () => ({
        imageSmoothingEnabled: true,
        imageSmoothingQuality: 'high',
        drawImage: (
          _b: unknown,
          sx: number,
          sy: number,
          side: number,
          _sw: number,
          _dx: number,
          _dy: number,
          dW: number,
        ) => {
          drawCalls.push({ sx, sy, side, target: dW })
        },
      }),
      toBlob: (cb: (b: Blob) => void, type: string) => {
        expect(type).toBe('image/png')
        cb(new Blob(['png-bytes'], { type: 'image/png' }))
      },
    } as unknown as HTMLCanvasElement
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  drawCalls = []
  cropStub.fn = null
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('the shape gate (acceptedSpaceIconKind)', () => {
  const file = (type: string, name = 'x', size = 100) => {
    const f = new File(['x'], name, { type })
    // size is a getter on File; a big body would cost real memory —
    // redefine it (the gate reads .size only)
    Object.defineProperty(f, 'size', { value: size })
    return f
  }
  it('accepts svg (by mime or extension) and the raster trio', () => {
    expect(acceptedSpaceIconKind(file('image/svg+xml', 'mark.svg'))).toBe('svg')
    expect(acceptedSpaceIconKind(file('', 'mark.SVG'))).toBe('svg')
    expect(acceptedSpaceIconKind(file('image/png'))).toBe('png')
    expect(acceptedSpaceIconKind(file('image/jpeg', 'photo.jpg'))).toBe('png')
    expect(acceptedSpaceIconKind(file('image/webp'))).toBe('png')
  })
  it('refuses junk types and oversized sources', () => {
    expect(acceptedSpaceIconKind(file('application/pdf'))).toBeNull()
    expect(acceptedSpaceIconKind(file('image/gif'))).toBeNull()
    expect(acceptedSpaceIconKind(file('image/png', 'big.png', 9 * 1024 * 1024))).toBeNull()
  })
})

describe('the crop execution (cropSpaceIconToPng)', () => {
  it('draws the committed SQUARE into a 128px png canvas — the source rect maps 1:1', async () => {
    installCanvasMock()
    const bm = fakeBitmap(1000, 600)
    const blob = await realCrop(bm, { sx: 200, sy: 100, side: 500 })
    expect(blob.type).toBe('image/png')
    expect(drawCalls.length).toBe(1)
    expect(drawCalls[0]).toEqual({ sx: 200, sy: 100, side: 500, target: SPACE_ICON_TARGET })
    expect(SPACE_ICON_TARGET).toBe(128)
  })
})

describe('the svg lane', () => {
  it('passes the bytes through untouched (the server sanitizes)', async () => {
    const f = new File(['<svg xmlns="…"/>'], 'mark.svg', { type: 'image/svg+xml' })
    const out = await svgSpaceIconBytes(f)
    expect(out).toBe(f)
  })
})

describe('the upload wire (SpaceIconEditor → the rawBody lane)', () => {
  it('PUTs the cropped png as rawBody with the image content type (the REAL state machine: pick → decode → crop → apply)', async () => {
    apiMock.mockResolvedValue({ data: { iconUrl: '/api/v1/spaces/spc_x/icon?v=deadbeef' } })
    // jsdom has no createImageBitmap: stub the decode with a 400×400
    // source; the crop executes through the stubbed seam (jsdom has no
    // 2d context for the real canvas lane)
    vi.stubGlobal('createImageBitmap', vi.fn(async () => fakeBitmap(400, 400)))
    const crops: { sx: number; sy: number; side: number }[] = []
    cropStub.fn = async (b, c) => {
      crops.push({ sx: c.sx, sy: c.sy, side: c.side })
      expect(b.width).toBe(400)
      return new Blob(['png'], { type: 'image/png' })
    }
    const space = {
      id: 'spc_x',
      name: 'Alpha',
      description: '',
      position: 0,
      createdAt: 0,
      project_count: 1,
      members: [],
    }
    const w = mount(SpaceIconEditor, { props: { space } })
    await w.find('[data-testid="space-icon-toggle-spc_x"]').trigger('click')
    const input = w.find('[data-testid="space-icon-file-spc_x"]')
    const pick = new File(['pngdata'], 'shot.png', { type: 'image/png' })
    Object.defineProperty(input.element, 'files', { value: [pick] })
    await input.trigger('change')
    await flushPromises()
    // the raster lane mounted the crop stage
    expect(w.find('[data-testid="space-icon-crop"]').exists()).toBe(true)
    await w.find('[data-testid="space-icon-apply"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(1)
    const [path, opts] = apiMock.mock.calls[0] as [string, { method: string; rawBody: Blob; contentType: string }]
    expect(path).toBe('/api/v1/admin/spaces/spc_x/icon')
    expect(opts.method).toBe('PUT')
    expect(opts.contentType).toBe('image/png')
    expect(opts.rawBody).toBeInstanceOf(Blob)
    // the crop executed against the 400×400 source at zoom 1: the full
    // inscribed square, downscaled to 128 before storing
    expect(crops).toEqual([{ sx: 0, sy: 0, side: 400 }])
    // the emitted change reloads the section (the listing's ?v= rotates)
    expect(w.emitted('changed')).toHaveLength(1)
    w.unmount()
  })

  it('DELETEs the icon on Remove', async () => {
    apiMock.mockResolvedValue(undefined)
    const space = {
      id: 'spc_x',
      name: 'Alpha',
      description: '',
      position: 0,
      createdAt: 0,
      project_count: 1,
      members: [],
      iconUrl: '/api/v1/spaces/spc_x/icon?v=1',
    }
    const w = mount(SpaceIconEditor, { props: { space } })
    await w.find('[data-testid="space-icon-remove-spc_x"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/admin/spaces/spc_x/icon', { method: 'DELETE' })
    expect(w.emitted('changed')).toHaveLength(1)
    w.unmount()
  })
})
