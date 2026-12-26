# Design: the Allure report's summary donut and its failed icon

Evidence: `~/.tmp-ci/awesome-summary-spec-logs/INVESTIGATION.md`.

## 1. Rulings

**R1. The arcs are the release's, string for string.** `pieChart` ports
`getPieChartValues` of `@allurereport/web-commons` 3.34.1: d3-shape's arc with
radii 40 and 50, corner radius 2 and pad angle 0.03, over d3's pie sorted by
count ascending. WHY a port and not plain arcs drawn correctly: parity is the
default (hard rule 6) and no reason to differ was ever recorded; the plain arcs
hid this defect behind a deviation; and equal strings are the strongest pin
there is, because the CLI's own output is already committed as the reference.
WHY not a patch to the viewer: it draws exactly what it is given. A port is
about 130 lines and was proven equal to d3-shape 3.2.0 on 12,358 slices.

- The angular order is by count, ties in status order (failed, broken, passed,
  skipped, unknown). The array order in the file stays the status order.
- Every product that is added to an angle in the pie walk is converted
  (`float64(count*k)`), so that no compiler fuses it with the sum: arm64, which
  the images ship, fuses, and an equal pair (5 failed beside 5 passed) then takes
  the other side of the half-circle test and draws other corners than d3.
- Numbers are rounded as d3-path rounds them: three decimals, a half rounds
  towards positive infinity, no negative zero, no trailing zeros.
- The port follows the versions the CLI install that wrote the reference
  resolves, d3-shape 3.2.1 over d3-path 3.1.1: its one rule over 3.1.0 (an arc
  of half a circle or more whose ends read alike once rounded is written as two
  halves) shows only at a corner of no radius, and P3 pins it (failed 3, broken
  2058, passed 131, skipped 2), its mutant the rule removed.
- One status alone is a full ring without pad or corners.
- A total of zero is the release's one `__empty__` slice (count 1, percentage 0),
  which the viewer paints in its neutral colour.
- The percentage does not move.
- The new file's head names d3-shape and d3-path with their ISC copyright and
  permission notice, and `NOTICE` gains the attribution: the port is derived.

**R2. The on-status ink is declared once, for both themes.**
`--tor-status-on-fill` moves from the light block to the `html:root` block of
`internal/reports/assets/brand.css`, beside `--tor-status-on-fill-dark`, where
the app's brand layer has it. The value does not change. The cross reads 4.64:1
on the light disc and 5.30:1 on the dark one.

**R3. The stylesheet's link carries its content's hash.** The shell links
`brand.css?v=<hash of the file's bytes>`. WHY: the plain URL is already held as
immutable for a year, so no header on it can reach that browser; only a new URL
can. The shell itself is `no-cache`, so the new link arrives at once. The route
ignores the query, the headers stay, and the offline export writes the same link
over the same file name. This stays inside the shell's recorded deviation D2.

**R4. The synthesizer has a revision, and the ETag hashes it.** A constant beside
`etagFor`, raised by any change that alters a synthesized file's bytes for
unchanged inputs; this change makes the first raise, and P6 holds the next one. WHY not the build's version:
every deployment would drop every cached report, and development builds share one
version. The viewer also appends the ETag to its data requests, so their URLs
move with it.

## 2. Acceptance: what each cell pins, and the mutant that reds it

| pin | what it holds | mutant |
|---|---|---|
| P1 conformance | both `pie_chart.json` files equal the CLI's reference: status, count and path string; `pie-geometry` is gone from the deviations | the inner arc started with a move; the closing `Z` left out; the inner arc swept clockwise |
| P2 the owner's mix | failed 2, broken 1, passed 5, skipped 1 give the four strings of section 3 | the large-arc flag fixed at 0; the sort by count removed |
| P3 the edges | one status: the full ring; none: the `__empty__` ring; one failed beside 999 passed: the failed slice, thinner than its pad, collapses to d3's hairline `M0.906,-49.992L0.724,-39.993Z`; 5 failed beside 5 passed: `M0.96,-49.991A50,50,0,0,1,0.96,49.991L0.96,39.988A40,40,0,0,0,0.96,-39.988Z` and `M-0.96,49.991A50,50,0,0,1,-0.96,-49.991L-0.96,-39.988A40,40,0,0,0,-0.96,39.988Z`; 1 failed beside 99 passed (the failed slice, its corners merged into one arc per edge) and 1 beside 1 (the other side of the half-circle test, the corners kept), each the release's string; run once more with `GOAMD64=v3`, where the compiler fuses the walk's sums as arm64 does (arm64 fuses differences too) | the zero branch removed; the collapse removed; either merged-corner branch removed; the half-turn limit on the corner radius removed; the conversion removed (red under `GOAMD64=v3` alone) |
| P4 the tokens | every `--tor-*` a theme block of the viewer's `brand.css` reads without a fallback is declared for that theme | the token back in the light block |
| P5 the link | the shell links `brand.css` with the hash of the embedded bytes, once; the mirror test strips exactly that link | the plain link |
| P6 the ETag | for a fixed set of inputs the ETag is not the one written before this change (a literal); and the digest of one fixed snapshot's synthesized files equals the one recorded beside the current revision, so bytes that move without a raise fail with "raise the revision and record the new digest" | the revision left out of the hash; a synthesized file's bytes changed with the revision left alone |
| P7 the journey | section 4, in light and in dark | each of P2's, P4's |

P1 alone is not enough: the reference corpus has one result per status, where
no slice passes 180 degrees and no order by count exists.

## 3. The owner's mix, as the release writes it

```
failed  M47.567,-5.791A2,2,0,0,1,49.842,-3.97A50,50,0,0,1,18.272,46.542A2,2,0,0,1,15.638,45.295L13.79,39.573A2,2,0,0,1,14.946,37.103A40,40,0,0,0,39.9,-2.824A2,2,0,0,1,41.614,-4.945Z
broken  M0.96,-47.909A2,2,0,0,1,3.084,-49.905A50,50,0,0,1,30.382,-39.711A2,2,0,0,1,30.677,-36.811L26.736,-32.27A2,2,0,0,1,24.024,-31.982A40,40,0,0,0,2.819,-39.901A2,2,0,0,1,0.96,-41.896Z
passed  M13.81,45.885A2,2,0,0,1,12.403,48.437A50,50,0,1,1,-3.084,-49.905A2,2,0,0,1,-0.96,-47.909L-0.96,-41.896A2,2,0,0,1,-2.819,-39.901A40,40,0,1,0,9.58,38.836A2,2,0,0,1,11.962,40.163Z
skipped M32.128,-35.552A2,2,0,0,1,35.04,-35.668A50,50,0,0,1,48.974,-10.076A2,2,0,0,1,47.297,-7.693L41.343,-6.847A2,2,0,0,1,39.107,-8.407A40,40,0,0,0,28.283,-28.286A2,2,0,0,1,28.186,-31.011Z
```

## 4. The journey cell

A new cell beside the brand-binding one, with its own project and a run of the
owner's counts, at 1440 in light and in dark, on the standalone mount.

- **The ring, as painted.** The cell asks the browser which slice covers each
  half degree at radius 45 (`isPointInFill`), so it reads the picture and not the
  string. Failed 77.5, broken 38.5, passed 195.5 and skipped 38.5 degrees, each
  within 1; clockwise from 12 o'clock broken, skipped, failed, passed; 10 degrees
  of gaps; no slice over another; nothing painted at radius 30. On the base: 63.5, 0, 35, 0, and 360 degrees of the hole painted.
- **The failed icon.** A failed leaf's two cross strokes
  (`[class*='tree-item-icon-stroke']`) compute to the on-status ink, rgb(248,
  251, 250), and its disc to the failed fill. On the base the dark stroke is
  `none`. The same read holds for a failed step in the test's body.

## 5. The evidence pair (A18)

The change moves pixels, so the UI review is owed. The cell shoots the summary
and a failed row before it asserts: the before at the base, the after at the tip,
both themes, each log naming its commit and every shot's sha256. The parity shot
is the same page with `brand.css` blocked (by a pattern that matches the link with
its query, the block asserted to have fired), which is the release's own styling
over the same strings. The colours differ from it by the recorded brand binding;
the ring's geometry and the cross do not.
