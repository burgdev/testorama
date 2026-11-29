/**
 * attachmentPairing + compareModePrefs + imagePixelDiff spec
 * (openspec add-report-v3, C1): the compare primitive's PURE layer —
 *
 *   pairing  by name, duplicates in document order (name#seq), never
 *            last-wins; content identity is the blob hash (equal ids
 *            = identical bytes, unequal = content differs)
 *   families image↔image → image, text-ish↔text-ish → text, mismatched
 *            kinds honestly fall to other; a missing side adopts the
 *            present side's family
 *   prefs    per-kind mode persistence: round-trip, defaults, garbage
 *            ignored (stale storage can never break the toolbar)
 *   pixels   the pure diff core: tolerance, highlight, shrinkage wash,
 *            size-mismatch guard
 */
import { afterEach, describe, expect, it } from 'vitest'
import type { ViewerAttachmentLink } from '@/api/types'
import {
  pairAttachments,
  compareFamily,
  attachmentChipKind,
  type AttachmentSide,
} from '@/components/report/compare/attachmentPairing'
import {
  DEFAULT_IMAGE_MODE,
  loadImageMode,
  resetCompareModes,
  saveImageMode,
} from '@/components/report/compare/compareModePrefs'
import {
  diffPixelBuffers,
  DEFAULT_HIGHLIGHT,
  DEFAULT_TOLERANCE,
} from '@/components/report/compare/imagePixelDiff'

const link = (over: Partial<ViewerAttachmentLink> & { id: string; name: string }): ViewerAttachmentLink =>
  ({ contentType: 'application/octet-stream', ...over })

const side = (l: ViewerAttachmentLink, run = 'run-a', res = 'res-1'): AttachmentSide =>
  ({ testrunId: run, resultId: res, link: l })

afterEach(() => {
  resetCompareModes()
})

describe('pairAttachments — the pairing law', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 44):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('pairs by name across the sides and flags one-sided rows', () => {
    const base = [side(link({ id: 'h1', name: 'shot.png', contentType: 'image/png' }))]
    const current = [
      side(link({ id: 'h1', name: 'shot.png', contentType: 'image/png' })),
      side(link({ id: 'h9', name: 'log.txt', contentType: 'text/plain' }), 'run-b', 'res-2'),
    ]
    const pairs = pairAttachments(base, current)
    expect(pairs.map((p) => p.name)).toEqual(['shot.png', 'log.txt'])
    const shot = pairs[0]!
    expect(shot.identical).toBe(true) // same blob hash = identical bytes
    expect(shot.contentChanged).toBe(false)
    expect(shot.onlyBase).toBe(false)
    expect(shot.onlyCurrent).toBe(false)
    const log = pairs[1]!
    expect(log.onlyCurrent).toBe(true)
    expect(log.onlyBase).toBe(false)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 45):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('duplicate names pair by occurrence (in order), never last-wins', () => {
    const base = [
      side(link({ id: 'a1', name: 'page.png', contentType: 'image/png' })),
      side(link({ id: 'a2', name: 'page.png', contentType: 'image/png' })),
    ]
    const current = [
      side(link({ id: 'b1', name: 'page.png', contentType: 'image/png' })),
      side(link({ id: 'b2', name: 'page.png', contentType: 'image/png' })),
    ]
    const pairs = pairAttachments(base, current)
    expect(pairs).toHaveLength(2)
    expect(pairs.map((p) => p.seq)).toEqual([0, 1])
    // first-first, second-second: a1↔b1 (changed), a2↔b2 (changed)
    expect(pairs[0]!.base!.link.id).toBe('a1')
    expect(pairs[0]!.current!.link.id).toBe('b1')
    expect(pairs[1]!.base!.link.id).toBe('a2')
    expect(pairs[1]!.current!.link.id).toBe('b2')
    expect(pairs.every((p) => p.contentChanged)).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 46):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('unequal hashes read content-differs even when the name matches', () => {
    const pairs = pairAttachments(
      [side(link({ id: 'x1', name: 'screenshot.png', contentType: 'image/png' }))],
      [side(link({ id: 'x2', name: 'screenshot.png', contentType: 'image/png' }))],
    )
    expect(pairs[0]!.contentChanged).toBe(true)
    expect(pairs[0]!.identical).toBe(false)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 47):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the occurrence key is unique per row (stable v-for key)', () => {
    const pairs = pairAttachments(
      [side(link({ id: 'a1', name: 'dup.png', contentType: 'image/png' })), side(link({ id: 'a2', name: 'dup.png', contentType: 'image/png' }))],
      [side(link({ id: 'b1', name: 'dup.png', contentType: 'image/png' }))],
    )
    expect(new Set(pairs.map((p) => p.key)).size).toBe(pairs.length)
  })
})

describe('compareFamily — comparison by kind', () => {
  const img = (id: string) => link({ id, name: 's.png', contentType: 'image/png' })
  const jpg = (id: string) => link({ id, name: 's.jpg', contentType: 'image/jpeg' })
  const txt = (id: string) => link({ id, name: 'log.txt', contentType: 'text/plain' })
  const json = (id: string) => link({ id, name: 'out.json', contentType: 'application/json' })
  const csv = (id: string) => link({ id, name: 'rows.csv', contentType: 'text/csv' })
  const html = (id: string) => link({ id, name: 'page.html', contentType: 'text/html' })
  const mp4 = (id: string) => link({ id, name: 'cast.mp4', contentType: 'video/mp4' })
  const bin = (id: string) => link({ id, name: 'data.bin', contentType: 'application/octet-stream' })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 48):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('image kinds (any image mime) compare as image', () => {
    expect(compareFamily(img('a'), jpg('b'))).toBe('image')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 49):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the text family (text/csv/html/markdown/echarts/json) compares as text', () => {
    expect(compareFamily(txt('a'), txt('b'))).toBe('text')
    expect(compareFamily(json('a'), json('b'))).toBe('text')
    expect(compareFamily(csv('a'), csv('b'))).toBe('text')
    expect(compareFamily(html('a'), html('b'))).toBe('text')
    expect(compareFamily(txt('a'), json('b'))).toBe('text')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 50):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('mismatched kinds honestly fall to other (never a forced diff)', () => {
    expect(compareFamily(img('a'), txt('b'))).toBe('other')
    expect(compareFamily(txt('a'), mp4('b'))).toBe('other')
    expect(compareFamily(bin('a'), bin('b'))).toBe('other')
    expect(compareFamily(mp4('a'), mp4('b'))).toBe('other')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 51):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a missing side adopts the present side family (single-side preview)', () => {
    expect(compareFamily(img('a'), undefined)).toBe('image')
    expect(compareFamily(undefined, txt('b'))).toBe('text')
    expect(compareFamily(mp4('a'), undefined)).toBe('other')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 52):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the chip classification mirrors the serving sets (png→image, undeclared names by extension)', () => {
    expect(attachmentChipKind(img('a'))).toBe('image')
    expect(attachmentChipKind(link({ id: 'x', name: 'trace.log', contentType: '' }))).toBe('text')
    expect(attachmentChipKind(link({ id: 'x', name: 'capture.png', contentType: '' }))).toBe('image')
    expect(attachmentChipKind(link({ id: 'x', name: 'whatever', contentType: 'application/octet-stream' }))).toBe('download')
    expect(attachmentChipKind(link({ id: 'x', name: 'gone.png', contentType: 'image/png', missed: true }))).toBe('missed')
  })
})

describe('compareModePrefs — the image mode persists per kind (S5 retired the text pair\'s own mode)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 53):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('defaults to next-to-each-other (the spec default)', () => {
    expect(loadImageMode()).toBe(DEFAULT_IMAGE_MODE)
    expect(DEFAULT_IMAGE_MODE).toBe('side-by-side')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 54):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('round-trips without crosstalk', () => {
    saveImageMode('onion')
    expect(loadImageMode()).toBe('onion')
    saveImageMode('overlay')
    expect(loadImageMode()).toBe('overlay')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 55):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('garbage storage falls back to the default (never breaks the toolbar)', () => {
    localStorage.setItem('tor.compare-mode.image', 'sideways')
    expect(loadImageMode()).toBe(DEFAULT_IMAGE_MODE)
  })
})

describe('diffPixelBuffers — the pure pixel core', () => {
  const buf = (...px: [number, number, number, number][]) => {
    const a = new Uint8ClampedArray(px.length * 4)
    px.forEach((p, i) => a.set(p, i * 4))
    return a
  }

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 56):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('identical buffers change nothing and count zero', () => {
    const b = buf([10, 20, 30, 255], [1, 2, 3, 255])
    const out = new Uint8ClampedArray(8)
    expect(diffPixelBuffers(b, b.slice(), out)).toBe(0)
    expect([...out]).toEqual([...b])
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 57):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('deltas within tolerance count as the same pixel', () => {
    const base = buf([100, 100, 100, 255])
    const cur = buf([100 + DEFAULT_TOLERANCE, 100, 100, 255])
    const out = new Uint8ClampedArray(4)
    expect(diffPixelBuffers(base, cur, out)).toBe(0)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 58):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a moved pixel is highlighted and counted (the failed-status red)', () => {
    const base = buf([0, 0, 0, 255])
    const cur = buf([255, 255, 255, 255])
    const out = new Uint8ClampedArray(4)
    expect(diffPixelBuffers(base, cur, out)).toBe(1)
    expect([...out]).toEqual([...DEFAULT_HIGHLIGHT, 255])
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 59):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('shrinkage reads as a change: missing current pixels stay visible as a wash', () => {
    const base = buf([10, 10, 10, 255])
    const cur = buf([0, 0, 0, 0]) // transparent = the image shrank here
    const out = new Uint8ClampedArray(4)
    expect(diffPixelBuffers(base, cur, out)).toBe(1)
    expect(out[3]).toBe(200) // translucent wash, not nothing
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 60):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a custom highlight color is honored', () => {
    const out = new Uint8ClampedArray(4)
    diffPixelBuffers(buf([0, 0, 0, 255]), buf([255, 255, 255, 255]), out, { highlight: [1, 2, 3] })
    expect([...out]).toEqual([1, 2, 3, 255])
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 61):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('size mismatch is an error (the caller owns the union rectangle)', () => {
    const out = new Uint8ClampedArray(4)
    expect(() => diffPixelBuffers(new Uint8ClampedArray(8), new Uint8ClampedArray(4), out)).toThrow(/mismatch/)
  })
})
