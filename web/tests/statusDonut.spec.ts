/**
 * StatusDonut mount pins (fix-overview-donut-ring, design 3): the ring
 * paints every verdict ABOUT THE CENTRE and tiles the full circle for
 * every mix. The component is mounted for real (vitest, jsdom,
 * @vue/test-utils) and read through the DOM:
 *
 *   P1  the translate chain of every slice path up to the svg is
 *       (50, 50), the sweep circle's and the empty ring's centre; the
 *       group that references the reveal mask carries no transform (a
 *       userSpaceOnUse mask is read in its referencing element's user
 *       space, so a translate there would move the mask with the ring
 *       and reveal one quadrant only: the trap of design 2);
 *   P2  the paths carry d3-shape's own strings for the mix, computed
 *       HERE over this file's literal raw order, which is the oracle's
 *       `statusesList` (failed, broken, passed, skipped, unknown —
 *       fix-donut-tie-order: parity is the default; the stable sort's
 *       tie-break rides the raw order, and the vendored ring builds its
 *       data over that same list, which donutParity.spec.ts P6 reads
 *       from the bundle), each filled with its status token, and the
 *       tiling is read back from the `d`: clockwise from 12 o'clock,
 *       every separation equal, the spans plus the separations closing
 *       the full circle;
 *   P5  the crossing tie (passed 3, failed 3, broken 1; fix-donut-tie-order
 *       design 3): broken's, failed's and passed's strings are the
 *       oracle's, literal, and clockwise from 12 o'clock the order is
 *       broken, failed, passed — the row sits in P2's table too, so the
 *       strings line and the order line cover it;
 *   P3  the numeric line of the mask at rest: the sweep's dash array is
 *       at least its circle's circumference (the rest rule and the
 *       reduced-motion instant are the two source pins in
 *       donutParity.spec.ts);
 *   P4  the mask's REGION (fix-micro-2026-12-06, item 9): the <mask> is in
 *       user units and spans the whole svg box — x and y at the box's
 *       origin, its width and height the box's side — on a ring with
 *       slices and on the empty ring alike (the <defs> render in both).
 *       An attribute read, as P1's is: jsdom lays nothing out, so a region
 *       cut in any direction (a half, or the objectBoundingBox default
 *       reading x/y/width/height as fractions of the box) is caught here
 *       by its attributes, not by a pixel.
 *
 * The defect this pins shut (f9738d79 to this change): the paths were
 * rendered about the ORIGIN with no translate, so the svg clipped three
 * quarters of the ring and nothing measured the painted ring (the source
 * pins of donutParity.spec.ts stayed green throughout).
 */
import { describe, expect, it } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { arc, pie } from 'd3-shape'
import StatusDonut from '@/components/report/StatusDonut.vue'

type Mix = {
  passed: number
  failed: number
  broken: number
  skipped: number
  unknown?: number
  /** the mix's name in the test titles (design 3's table) */
  note: string
}

/** P2's table (design 3): every verdict mix, the zero segment included */
const MIXES: Mix[] = [
  { passed: 6, failed: 2, broken: 1, skipped: 1, note: 'the demo run' },
  { passed: 1, failed: 1, broken: 1, skipped: 1, note: 'all four equal' },
  { passed: 5, failed: 0, broken: 0, skipped: 0, note: 'one full ring, no seam' },
  { passed: 0, failed: 0, broken: 0, skipped: 3, note: 'skipped alone' },
  { passed: 3, failed: 1, broken: 0, skipped: 0, note: 'a zero segment beside a zero' },
  { passed: 1, failed: 1, broken: 0, skipped: 1, note: 'a zero between two non-zero' },
  { passed: 1, failed: 1, broken: 0, skipped: 1, unknown: 2, note: 'unknown riding' },
  { passed: 0, failed: 0, broken: 0, skipped: 0, note: 'no results' },
  // P5 (fix-donut-tie-order): the crossing tie — passed and failed equal,
  // broken alone the smallest; the shape of the testrun the evidence pair
  // shot. Under the retired passed-first raw order ours read broken,
  // passed, failed; the oracle reads broken, failed, passed (the three
  // tied rows above disagree likewise). Appended last: the indices below
  // (MIXES[2], MIXES[7]) hold.
  { passed: 3, failed: 3, broken: 1, skipped: 0, note: 'the crossing tie: passed and failed equal, broken first' },
]
const WITH_RESULTS = MIXES.filter((m) => m.passed + m.failed + m.broken + m.skipped + (m.unknown ?? 0) > 0)

/** the demo run's four `d` prefixes as measured on the vendored Awesome
 *  report's own ring (design 2): the oracle's strings, literal */
const ORACLE_PREFIXES: Record<string, string> = {
  failed: 'M46.331,-12.232A2,2,0,0,1,48.833,-10.738',
  broken: 'M0.96,-47.909',
  passed: 'M25.708,40.438',
  skipped: 'M29.62,-37.667',
}

/** P5's crossing tie (fix-donut-tie-order, design 3): the three slices'
 *  strings as the oracle's own ring draws this mix (measured with the
 *  oracle's four numbers over `statusesList`; broken 0° → 52.41°, failed
 *  52.41° → 206.21°, passed 206.21° → 360°), literal to the first arc */
const CROSSING_TIE = MIXES[8]
const CROSSING_TIE_ORACLE: [status: string, prefix: string][] = [
  ['broken', 'M0.96,-47.909A2,2,0,0,1,3.084,-49.905'],
  ['failed', 'M38.549,-28.463A2,2,0,0,1,41.426,-27.998'],
  ['passed', 'M-22.018,42.56A2,2,0,0,1,-24.804,43.414'],
]

/** a `d` prefix as an anchored matcher (the commas and the minus signs
 *  are literal; the decimal points must not turn wild) */
function startsWith(prefix: string): RegExp {
  return new RegExp(`^${prefix.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`)
}

function mountRing(mix: Mix): VueWrapper {
  return mount(StatusDonut, {
    props: {
      passed: mix.passed,
      failed: mix.failed,
      broken: mix.broken,
      skipped: mix.skipped,
      unknown: mix.unknown ?? 0,
      label: 'passed',
      summary: 'the ring under test',
    },
  })
}

/** an element that must exist, or the test stops naming it */
function must<T>(value: T | null | undefined, what: string): T {
  if (value == null) throw new Error(`${what} is missing from the mounted ring`)
  return value
}

/** the ring's svg, through the generic DOM API (jsdom has no SVG geometry) */
function svgOf(wrapper: VueWrapper): Element {
  return must(wrapper.find('svg.donut').element as Element | null, 'the ring svg')
}

type SlicePath = { status: string | null; d: string; fill: string; el: Element }

/** the slice paths in DOM order, their status read off the fill token
 *  (the only status the DOM carries: the v-for key is a vnode key) */
function slicePaths(svg: Element): SlicePath[] {
  const g = svg.querySelector('g[mask]')
  if (!g) return []
  return [...g.querySelectorAll('path')].map((el) => {
    const fill = el.getAttribute('fill') ?? ''
    return {
      status: /^var\(--color-status-([a-z]+)-chart-fill\)$/.exec(fill)?.[1] ?? null,
      d: el.getAttribute('d') ?? '',
      fill,
      el,
    }
  })
}

/** the translate an element carries from itself up to (excluding) the
 *  svg: every `translate(x y)` on the chain, summed. jsdom has no CTM, and
 *  the sum reads the ruling's inner group and a per-path transform alike
 *  (the two shapes design 2 names); a translate on the masked group is
 *  counted here too and refused by its own line below. */
function translateUpToSvg(el: Element, svg: Element): [number, number] {
  let x = 0
  let y = 0
  for (let n: Element | null = el; n && n !== svg; n = n.parentElement) {
    const t = n.getAttribute('transform')
    if (!t) continue
    for (const m of t.matchAll(/translate\(\s*(-?[\d.]+)(?:[\s,]+(-?[\d.]+))?\s*\)/g)) {
      x += Number(m[1])
      y += Number(m[2] ?? 0)
    }
  }
  return [x, y]
}

/** the expected slices of a mix: d3-shape with the geometry's four numbers
 *  over this file's own literal raw order — the oracle's `statusesList`
 *  (failed, broken, passed, skipped, unknown: fix-donut-tie-order; the
 *  component's `parts` order, restated; unknown rides only on a count).
 *  The stable sort keeps this order among equal counts, so the tied rows
 *  pin the ORACLE's strings: a component in any other raw order reds the
 *  strings line and the order line here, and donutParity.spec.ts P6 reads
 *  the order from the bundle, so the pair cannot both drift */
function expectedSlices(mix: Mix): { status: string; path: string; startAngle: number }[] {
  const parts = [
    { status: 'failed', count: mix.failed },
    { status: 'broken', count: mix.broken },
    { status: 'passed', count: mix.passed },
    { status: 'skipped', count: mix.skipped },
    { status: 'unknown', count: mix.unknown ?? 0 },
  ].filter((d) => d.count > 0)
  const ringPie = pie<{ status: string; count: number }>()
    .value((d) => d.count)
    .padAngle(0.03)
    .sortValues((a, b) => a - b)
  const ringArc = arc<{ startAngle: number; endAngle: number; padAngle: number }>()
    .innerRadius(40)
    .outerRadius(50)
    .cornerRadius(2)
    .padAngle(0.03)
  // d3's pie hands the arcs back in the INPUT order, each with the angles
  // the sort assigned it: the clockwise order is by startAngle
  return ringPie(parts).map((d) => ({ status: d.data.status, path: ringArc(d) ?? '', startAngle: d.startAngle }))
}

type OuterArc = { sweep: number; from: number; to: number }

/** degrees clockwise from 12 o'clock of a point in d3's frame (angle 0 is
 *  -y, the arc generator's own convention) */
function clockAngle(x: number, y: number): number {
  const a = (Math.atan2(x, -y) * 180) / Math.PI
  return a < 0 ? a + 360 : a
}

/** the OUTER arcs of one slice path, read from its `d`: d3 emits a slice
 *  as M <corner start> A2,2,.. A50,50,0,<large>,<sweep>,<x>,<y> A2,2,.. L
 *  <corner> A2,2,.. A40,40,.. A2,2,.. Z, and a full ring as two 180°
 *  outer arcs; every arc is returned with its start and end angles. */
function outerArcs(d: string): OuterArc[] {
  const tokens = d.match(/[A-Za-z]|-?\d*\.?\d+(?:e-?\d+)?/g) ?? []
  const out: OuterArc[] = []
  let i = 0
  let cx = 0
  let cy = 0
  let sx = 0
  let sy = 0
  const num = () => Number(tokens[i++])
  while (i < tokens.length) {
    const cmd = tokens[i++]
    if (cmd === 'M') {
      cx = num()
      cy = num()
      sx = cx
      sy = cy
    } else if (cmd === 'L') {
      cx = num()
      cy = num()
    } else if (cmd === 'A') {
      const rx = num()
      const ry = num()
      num() // the x-axis rotation (0 for a circle)
      num() // the large-arc flag (the angles carry the span)
      const sweep = num()
      const x = num()
      const y = num()
      if (rx === 50 && ry === 50) out.push({ sweep, from: clockAngle(cx, cy), to: clockAngle(x, y) })
      cx = x
      cy = y
    } else if (cmd === 'Z') {
      cx = sx
      cy = sy
    } else {
      throw new Error(`unexpected path command ${cmd} in ${d}`)
    }
  }
  return out
}

type Tiling = { clockwise: string[]; spans: number[]; gaps: number[]; firstStart: number; lastEnd: number }

/** the tiling of the mounted ring, read from the `d` strings and ordered
 *  CLOCKWISE (the DOM order is `parts`' raw order: d3's pie keeps its
 *  input order and assigns the sorted angles): each slice's angular span,
 *  and the separation from each slice to its clockwise neighbour (the
 *  last one's neighbour is the first: the seam across 12 o'clock; a lone
 *  slice is its own neighbour, so its seam reads 0) */
function tiling(paths: SlicePath[]): Tiling {
  const edges = paths
    .map((p) => {
      const arcs = outerArcs(p.d)
      if (!arcs.length) throw new Error(`a slice path with no outer arc: "${p.d}"`)
      const spanOf = (a: OuterArc) => ((((a.sweep ? a.to - a.from : a.from - a.to) % 360) + 360) % 360)
      return {
        status: p.status,
        span: arcs.reduce((s, a) => s + spanOf(a), 0),
        start: arcs[0].from,
        end: arcs[arcs.length - 1].to,
        clockwise: arcs.every((a) => a.sweep === 1),
      }
    })
    .sort((a, b) => a.start - b.start)
  const n = edges.length
  const gaps = edges.map((e, i) => {
    const next = edges[(i + 1) % n]
    return (((next.start - e.end) % 360) + 360) % 360
  })
  return {
    clockwise: edges.map((e) => e.status ?? ''),
    spans: edges.map((e) => e.span),
    gaps,
    firstStart: edges[0].start,
    lastEnd: edges[n - 1].end,
  }
}

/** degrees: d3 prints its coordinates to 3 decimals */
const TOL = 0.05

describe('P1: the slices are drawn about the svg\'s centre', () => {
  it.each(MIXES)('$note: every slice carries translate(50, 50) up to the svg, the sweep circle\'s and the empty ring\'s centre', (mix) => {
    const svg = svgOf(mountRing(mix))
    const centre: [number, number] = [50, 50]
    const sweep = must(svg.querySelector('circle.sweep'), 'the sweep circle')
    expect([Number(sweep.getAttribute('cx')), Number(sweep.getAttribute('cy'))], 'the sweep circle\'s centre').toEqual(centre)
    const empty = svg.querySelector('circle.empty-ring')
    if (empty) {
      expect([Number(empty.getAttribute('cx')), Number(empty.getAttribute('cy'))], 'the empty ring\'s centre').toEqual(centre)
    }
    const paths = slicePaths(svg)
    // one reading per slice, so a red names the slice that drifted
    expect(
      paths.map((p, i) => ({ slice: `${i} ${p.status}`, translate: translateUpToSvg(p.el, svg) })),
      'each slice\'s accumulated translate from itself up to the svg',
    ).toEqual(paths.map((p, i) => ({ slice: `${i} ${p.status}`, translate: centre })))
  })

  it.each(WITH_RESULTS)('$note: the group that references the mask carries no transform', (mix) => {
    const svg = svgOf(mountRing(mix))
    const g = must(svg.querySelector('g[mask]'), 'the mask-referencing group')
    expect(g.getAttribute('mask'), 'the mask it references').toBe('url(#tor-donut-reveal)')
    // THE TRAP (design 2): the mask region is read in this element's user
    // space; a translate here moves the mask with the ring and reveals
    // one quadrant only. The translate belongs to an inner group.
    expect(g.getAttribute('transform'), 'the mask-referencing group\'s transform').toBeNull()
  })
})

describe('P2: the ring tiles the full circle for every verdict mix', () => {
  it.each(MIXES)('$note: the paths carry d3-shape\'s strings, each filled with its status token', (mix) => {
    const svg = svgOf(mountRing(mix))
    const expected = expectedSlices(mix)
    const paths = slicePaths(svg)
    // the paths ARE the non-zero statuses, one each (the DOM order is the
    // raw order, d3's pie keeping its input order; the keys are compared
    // as a set, the clockwise order is the tiling's line): a zero count
    // leaves neither a sliver nor an extra path, and unknown rides only on
    // a count
    expect([...paths.map((p) => p.status)].sort(), 'the mounted paths, by status').toEqual(expected.map((e) => e.status).sort())
    for (const e of expected) {
      const got = paths.find((p) => p.status === e.status)
      expect(got?.d, `the ${e.status} slice's d`).toBe(e.path)
      expect(got?.fill, `the ${e.status} slice's fill`).toBe(`var(--color-status-${e.status}-chart-fill)`)
    }
  })

  it('the demo run\'s four strings are the oracle\'s, to the measured prefixes', () => {
    const paths = slicePaths(svgOf(mountRing(MIXES[0])))
    for (const [status, prefix] of Object.entries(ORACLE_PREFIXES)) {
      expect(paths.find((p) => p.status === status)?.d, `the ${status} slice`).toMatch(startsWith(prefix))
    }
  })

  it('P5, the crossing tie: broken\'s, failed\'s and passed\'s strings are the oracle\'s, literal; clockwise from 12 o\'clock: broken, failed, passed', () => {
    const paths = slicePaths(svgOf(mountRing(CROSSING_TIE)))
    // one reading per status, so a red names the slice that took another's
    // position (the retired passed-first raw order hands failed the LAST
    // span and passed the middle one: the two strings swap)
    expect(paths.map((p) => p.status).sort(), 'the crossing tie paints exactly three slices').toEqual(['broken', 'failed', 'passed'])
    for (const [status, prefix] of CROSSING_TIE_ORACLE) {
      expect(paths.find((p) => p.status === status)?.d, `the ${status} slice's d, the oracle's`).toMatch(startsWith(prefix))
    }
    expect(tiling(paths).clockwise, 'the slices clockwise from 12 o\'clock').toEqual(['broken', 'failed', 'passed'])
  })

  it.each(WITH_RESULTS)('$note: clockwise from 12 o\'clock, every separation equal, the circle closed', (mix) => {
    const paths = slicePaths(svgOf(mountRing(mix)))
    const t = tiling(paths)
    // THE ORDER LINE: read from the angles, the slices run clockwise from
    // 12 o'clock smallest first (d3's ascending sort; largest first would
    // land the big slice at 12)
    const byStart = [...expectedSlices(mix)].sort((a, b) => a.startAngle - b.startAngle)
    expect(t.clockwise, 'the slices clockwise from 12 o\'clock, smallest first').toEqual(byStart.map((e) => e.status))
    expect(paths.every((p) => outerArcs(p.d).every((a) => a.sweep === 1)), 'every outer arc sweeps clockwise').toBe(true)
    expect(Math.max(...t.gaps) - Math.min(...t.gaps), 'the separations between neighbours are all equal').toBeLessThan(TOL)
    const closed = t.spans.reduce((s, v) => s + v, 0) + t.gaps.reduce((s, v) => s + v, 0)
    expect(Math.abs(closed - 360), 'the spans plus the separations close the full circle').toBeLessThan(TOL)
    // the seam straddles 12 o'clock evenly (half a pad either side, plus
    // the corner pulls): the first slice starts where the last one ends
    const before = (360 - t.lastEnd) % 360
    expect(Math.abs(t.firstStart - before), 'the seam is centred on 12 o\'clock').toBeLessThan(TOL)
  })

  it('one non-zero status is one seam-less full ring', () => {
    const paths = slicePaths(svgOf(mountRing(MIXES[2])))
    expect(paths).toHaveLength(1)
    const t = tiling(paths)
    expect(t.spans[0]).toBeCloseTo(360, 5)
    expect(t.gaps[0]).toBeCloseTo(0, 5)
  })

  it('no results: no path, the empty ring about the centre, the centre reading the empty value', () => {
    const wrapper = mountRing(MIXES[7])
    const svg = svgOf(wrapper)
    expect(slicePaths(svg)).toEqual([])
    expect(svg.querySelector('g[mask]'), 'no masked group without slices').toBeNull()
    const empty = must(svg.querySelector('circle.empty-ring'), 'the empty ring')
    expect([empty.getAttribute('cx'), empty.getAttribute('cy')]).toEqual(['50', '50'])
    expect(wrapper.find('.donut-pct').text()).toBe('—')
  })
})

describe('P3: the mask is complete at rest (the numeric line)', () => {
  it('the sweep\'s dash array is at least its circle\'s circumference', () => {
    const sweep = must(svgOf(mountRing(MIXES[0])).querySelector('circle.sweep'), 'the sweep circle')
    const dash = Number(sweep.getAttribute('stroke-dasharray'))
    const r = Number(sweep.getAttribute('r'))
    expect(Number.isFinite(dash) && Number.isFinite(r), `the sweep's dash (${dash}) and radius (${r}) are numbers`).toBe(true)
    expect(dash, 'the dash array against 2πr').toBeGreaterThanOrEqual(2 * Math.PI * r - 1e-9)
  })
})

describe('P4: the mask\'s region is the whole svg box (the attribute read)', () => {
  /** the mounted ring's svg box, read off its viewBox (x, y, width, height) */
  function viewBoxOf(svg: Element): [number, number, number, number] {
    const parts = (svg.getAttribute('viewBox') ?? '').split(/[\s,]+/).map(Number)
    expect(parts, 'the svg\'s viewBox, four numbers').toHaveLength(4)
    return parts as [number, number, number, number]
  }

  /** the reveal mask's five attributes, one reading each so a red names
   *  the attribute that moved */
  function expectMaskRegion(svg: Element) {
    const mask = must(svg.querySelector('mask'), 'the reveal mask')
    const [vx, vy, vw, vh] = viewBoxOf(svg)
    // user units: with the default (objectBoundingBox) the same four
    // numbers would read as a hundred times the box
    expect(mask.getAttribute('maskUnits'), 'the mask\'s units').toBe('userSpaceOnUse')
    expect(mask.getAttribute('x'), 'the mask\'s x, the box\'s origin').toBe(String(vx))
    expect(mask.getAttribute('y'), 'the mask\'s y, the box\'s origin').toBe(String(vy))
    expect(mask.getAttribute('width'), 'the mask\'s width, the box\'s side').toBe(String(vw))
    expect(mask.getAttribute('height'), 'the mask\'s height, the box\'s side').toBe(String(vh))
  }

  it.each(MIXES)('$note: the mask is in user units and its region is the whole svg box', (mix) => {
    const svg = svgOf(mountRing(mix))
    // the box itself is the landed change\'s 100 by 100 at the origin
    expect(viewBoxOf(svg), 'the svg box').toEqual([0, 0, 100, 100])
    expectMaskRegion(svg)
  })
})
