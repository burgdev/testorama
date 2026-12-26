package reports

// The summary ring's arcs, as the vendored release writes them (openspec
// fix-awesome-summary-donut-and-fail-icon, design R1): getPieChartValues of
// @allurereport/web-commons 3.34.1 draws each slice with d3-shape's arc
// (radii 40 and 50, corner radius 2, pad angle 0.03) over d3's pie sorted by
// count ascending. The viewer draws the strings it is served, so these must be
// the release's strings: the conformance corpus and the pins of
// pie_arcs_test.go hold them equal.
//
// This file is a port to Go of the parts of d3-shape 3.2 (pie and arc) and
// d3-path 3.1.1 (path) that call takes: clockwise sectors of an annulus, no pad
// radius of its own. Those are the versions the CLI install that wrote the
// conformance reference resolves (the vendored viewer's bundle carries older
// patches and draws no arc of ours). It is derived from them and carries their
// notices:
//
//	d3-shape: Copyright 2010-2026 Mike Bostock
//	d3-path:  Copyright 2015-2026 Mike Bostock
//
//	Permission to use, copy, modify, and/or distribute this software for any
//	purpose with or without fee is hereby granted, provided that the above
//	copyright notice and this permission notice appear in all copies.
//
//	THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
//	WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
//	MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
//	ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
//	WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
//	ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF OR
//	IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

const (
	ringInner  = 40.0
	ringOuter  = 50.0
	ringCorner = 2.0
	ringPad    = 0.03

	// d3-shape's and d3-path's own tolerances.
	shapeEpsilon = 1e-12
	pathEpsilon  = 1e-6
)

// pieArcs returns one path per count, in the given order; every count is above
// zero. The slices lie clockwise from 12 o'clock, the smallest first and equal
// counts in the given order.
//
// Each product added to an angle here is converted to float64: a conversion
// forbids the compiler to fuse it with the sum (arm64 fuses), and an equal pair
// sits exactly on the sector's half-circle test, where the last bit chooses
// other corners than d3's.
func pieArcs(counts []int64) []string {
	order := make([]int, len(counts))
	total := 0.0
	for i, c := range counts {
		order[i] = i
		total += float64(c)
	}
	sort.SliceStable(order, func(i, j int) bool { return counts[order[i]] < counts[order[j]] })

	n := float64(len(counts))
	pad := math.Min(2*math.Pi/n, ringPad)
	perCount := (2*math.Pi - float64(n*pad)) / total
	paths := make([]string, len(counts))
	start := 0.0
	for _, i := range order {
		end := start + float64(float64(counts[i])*perCount) + pad
		paths[i] = ringSector(start, end, pad, ringCorner)
		start = end
	}
	return paths
}

// emptyRing is the release's ring for a total of zero: the whole circle.
func emptyRing() string { return ringSector(0, 2*math.Pi, 0, 0) }

// ringSector is d3-shape's arc() for a clockwise annular sector; the angles are
// measured clockwise from 12 o'clock.
func ringSector(startAngle, endAngle, padAngle, cornerRadius float64) string {
	const r0, r1 = ringInner, ringOuter
	a0, a1 := startAngle-math.Pi/2, endAngle-math.Pi/2
	da := math.Abs(a1 - a0)
	p := &ringPath{}

	// The whole annulus.
	if da > 2*math.Pi-shapeEpsilon {
		p.moveTo(r1*math.Cos(a0), r1*math.Sin(a0))
		p.arc(0, 0, r1, a0, a1, false)
		p.moveTo(r0*math.Cos(a1), r0*math.Sin(a1))
		p.arc(0, 0, r0, a1, a0, true)
		return p.close()
	}

	// The outer (1) and inner (0) edge: each gives up its own share of the pad.
	a01, a11, a00, a10, da0, da1 := a0, a1, a0, a1, da, da
	if half := padAngle / 2; half > shapeEpsilon {
		padRadius := math.Sqrt(r0*r0 + r1*r1)
		p0 := clampedAsin(padRadius / r0 * math.Sin(half))
		p1 := clampedAsin(padRadius / r1 * math.Sin(half))
		if da0 -= p0 * 2; da0 > shapeEpsilon {
			a00, a10 = a00+p0, a10-p0
		} else {
			da0, a00 = 0, (a0+a1)/2
			a10 = a00
		}
		if da1 -= p1 * 2; da1 > shapeEpsilon {
			a01, a11 = a01+p1, a11-p1
		} else {
			da1, a01 = 0, (a0+a1)/2
			a11 = a01
		}
	}

	rc := math.Min((r1-r0)/2, cornerRadius)
	rc0, rc1 := rc, rc
	x01, y01 := r1*math.Cos(a01), r1*math.Sin(a01)
	x10, y10 := r0*math.Cos(a10), r0*math.Sin(a10)
	x11, y11 := r1*math.Cos(a11), r1*math.Sin(a11)
	x00, y00 := r0*math.Cos(a00), r0*math.Sin(a00)

	// A sector under half a circle cannot take a corner larger than its sides
	// allow.
	if rc > shapeEpsilon && da < math.Pi {
		if ox, oy, ok := intersect(x01, y01, x00, y00, x11, y11, x10, y10); ok {
			ax, ay, bx, by := x01-ox, y01-oy, x11-ox, y11-oy
			cos := (ax*bx + ay*by) / (math.Sqrt(ax*ax+ay*ay) * math.Sqrt(bx*bx+by*by))
			kc := 1 / math.Sin(clampedAcos(cos)/2)
			lc := math.Sqrt(ox*ox + oy*oy)
			rc0 = math.Min(rc, (r0-lc)/(kc-1))
			rc1 = math.Min(rc, (r1-lc)/(kc+1))
		} else {
			rc0, rc1 = 0, 0
		}
	}

	// The outer edge.
	switch {
	case !(da1 > shapeEpsilon): // collapsed to a line
		p.moveTo(x01, y01)
	case rc1 > shapeEpsilon:
		t0 := cornerTangents(x00, y00, x01, y01, r1, rc1)
		t1 := cornerTangents(x11, y11, x10, y10, r1, rc1)
		p.moveTo(t0.cx+t0.x01, t0.cy+t0.y01)
		if rc1 < rc { // the two corners have merged
			p.arc(t0.cx, t0.cy, rc1, math.Atan2(t0.y01, t0.x01), math.Atan2(t1.y01, t1.x01), false)
		} else {
			p.arc(t0.cx, t0.cy, rc1, math.Atan2(t0.y01, t0.x01), math.Atan2(t0.y11, t0.x11), false)
			p.arc(0, 0, r1, math.Atan2(t0.cy+t0.y11, t0.cx+t0.x11), math.Atan2(t1.cy+t1.y11, t1.cx+t1.x11), false)
			p.arc(t1.cx, t1.cy, rc1, math.Atan2(t1.y11, t1.x11), math.Atan2(t1.y01, t1.x01), false)
		}
	default:
		p.moveTo(x01, y01)
		p.arc(0, 0, r1, a01, a11, false)
	}

	// The inner edge, walked back.
	switch {
	case !(da0 > shapeEpsilon):
		p.lineTo(x10, y10)
	case rc0 > shapeEpsilon:
		t0 := cornerTangents(x10, y10, x11, y11, r0, -rc0)
		t1 := cornerTangents(x01, y01, x00, y00, r0, -rc0)
		p.lineTo(t0.cx+t0.x01, t0.cy+t0.y01)
		if rc0 < rc {
			p.arc(t0.cx, t0.cy, rc0, math.Atan2(t0.y01, t0.x01), math.Atan2(t1.y01, t1.x01), false)
		} else {
			p.arc(t0.cx, t0.cy, rc0, math.Atan2(t0.y01, t0.x01), math.Atan2(t0.y11, t0.x11), false)
			p.arc(0, 0, r0, math.Atan2(t0.cy+t0.y11, t0.cx+t0.x11), math.Atan2(t1.cy+t1.y11, t1.cx+t1.x11), true)
			p.arc(t1.cx, t1.cy, rc0, math.Atan2(t1.y11, t1.x11), math.Atan2(t1.y01, t1.x01), false)
		}
	default:
		p.arc(0, 0, r0, a10, a00, true)
	}
	return p.close()
}

// intersect is where the lines (0→1) and (2→3) cross; false when parallel.
func intersect(x0, y0, x1, y1, x2, y2, x3, y3 float64) (x, y float64, ok bool) {
	x10, y10, x32, y32 := x1-x0, y1-y0, x3-x2, y3-y2
	t := y32*x10 - x32*y10
	if t*t < shapeEpsilon {
		return 0, 0, false
	}
	t = (x32*(y0-y2) - y32*(x0-x2)) / t
	return x0 + t*x10, y0 + t*y10, true
}

// corner is one rounded corner: its centre and its two tangent points, as
// offsets from the centre.
type corner struct{ cx, cy, x01, y01, x11, y11 float64 }

// cornerTangents is d3-shape's for a clockwise sector: the circle of radius rc
// tangent to the edge (0→1) and to the circle of radius r1. A negative rc puts
// it on the inner circle's side.
func cornerTangents(x0, y0, x1, y1, r1, rc float64) corner {
	x01, y01 := x0-x1, y0-y1
	lo := rc / math.Sqrt(x01*x01+y01*y01)
	ox, oy := lo*y01, -lo*x01
	x11, y11, x10, y10 := x0+ox, y0+oy, x1+ox, y1+oy
	x00, y00 := (x11+x10)/2, (y11+y10)/2
	dx, dy := x10-x11, y10-y11
	d2 := dx*dx + dy*dy
	r := r1 - rc
	cross := x11*y10 - x10*y11
	sign := 1.0
	if dy < 0 {
		sign = -1
	}
	d := sign * math.Sqrt(math.Max(0, r*r*d2-cross*cross))
	cx0, cy0 := (cross*dy-dx*d)/d2, (-cross*dx-dy*d)/d2
	cx1, cy1 := (cross*dy+dx*d)/d2, (-cross*dx+dy*d)/d2
	dx0, dy0, dx1, dy1 := cx0-x00, cy0-y00, cx1-x00, cy1-y00
	// the closer of the two intersections
	if dx0*dx0+dy0*dy0 > dx1*dx1+dy1*dy1 {
		cx0, cy0 = cx1, cy1
	}
	return corner{cx: cx0, cy: cy0, x01: -ox, y01: -oy, x11: cx0 * (r1/r - 1), y11: cy0 * (r1/r - 1)}
}

func clampedAsin(x float64) float64 { return math.Asin(math.Max(-1, math.Min(1, x))) }

func clampedAcos(x float64) float64 { return math.Acos(math.Max(-1, math.Min(1, x))) }

// ringPath is d3-path's Path at the three decimals d3-shape asks for.
type ringPath struct {
	b     strings.Builder
	x, y  float64 // the current point
	drawn bool
}

// put writes a command and its numbers, comma-separated.
func (p *ringPath) put(command byte, numbers ...float64) {
	p.b.WriteByte(command)
	for i, v := range numbers {
		if i > 0 {
			p.b.WriteByte(',')
		}
		p.b.WriteString(pathNumber(v))
	}
}

// pathNumber rounds as JavaScript's Math.round does at three decimals: a half
// goes towards positive infinity, and there is no negative zero.
func pathNumber(v float64) string {
	scaled := v * 1000
	rounded := math.Floor(scaled)
	if scaled-rounded >= 0.5 {
		rounded++
	}
	if rounded == 0 {
		return "0"
	}
	return strconv.FormatFloat(rounded/1000, 'f', -1, 64)
}

func (p *ringPath) moveTo(x, y float64) {
	p.put('M', x, y)
	p.x, p.y, p.drawn = x, y, true
}

func (p *ringPath) lineTo(x, y float64) {
	p.put('L', x, y)
	p.x, p.y = x, y
}

// arc appends the circular arc about (cx, cy) from angle a0 to a1,
// anticlockwise when ccw: a move or a line to its start where the path is not
// there already.
func (p *ringPath) arc(cx, cy, r, a0, a1 float64, ccw bool) {
	dx, dy := r*math.Cos(a0), r*math.Sin(a0)
	x0, y0 := cx+dx, cy+dy
	sweep, da := 1.0, a1-a0
	if ccw {
		sweep, da = 0, a0-a1
	}
	switch {
	case !p.drawn:
		p.moveTo(x0, y0)
	case math.Abs(p.x-x0) > pathEpsilon || math.Abs(p.y-y0) > pathEpsilon:
		p.lineTo(x0, y0)
	}
	if da < 0 {
		da = math.Mod(da, 2*math.Pi) + 2*math.Pi
	}
	switch {
	case da > 2*math.Pi-pathEpsilon: // a whole circle is two arcs
		p.put('A', r, r, 0, 1, sweep, cx-dx, cy-dy)
		p.put('A', r, r, 0, 1, sweep, x0, y0)
		p.x, p.y = x0, y0
	case da > pathEpsilon:
		large := 0.0
		if da >= math.Pi {
			large = 1
		}
		p.x, p.y = cx+r*math.Cos(a1), cy+r*math.Sin(a1)
		// Over half a circle between two points that read alike once
		// rounded, SVG would drop the arc: d3-path 3.1.1 draws it as two
		// halves (a corner of next to no radius, in a slice far under 1%).
		if large == 1 && pathNumber(x0) == pathNumber(p.x) && pathNumber(y0) == pathNumber(p.y) {
			large = 0
			if da/2 >= math.Pi {
				large = 1
			}
			p.put('A', r, r, 0, large, sweep, cx+r*math.Cos(a0+da/2), cy+r*math.Sin(a0+da/2))
		}
		p.put('A', r, r, 0, large, sweep, p.x, p.y)
	}
}

func (p *ringPath) close() string {
	p.b.WriteByte('Z')
	return p.b.String()
}
