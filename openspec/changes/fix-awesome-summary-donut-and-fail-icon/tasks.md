# fix-awesome-summary-donut-and-fail-icon tasks

One lane; never commit. The spec is reviewed before task 1; the code review and
the UI review follow on one commit. Red on the base first, then the cure.

## The files (outside `openspec/`)

`internal/reports/synthesize.go`, `internal/reports/pie_arcs.go` (new),
`internal/reports/pie_arcs_test.go` (new), `internal/reports/conformance_test.go`,
`internal/reports/shell.go`, `internal/reports/shell_mirror_test.go`,
`internal/reports/etag_revision_internal_test.go` (new, in the package: `etagFor`
is not exported), `internal/reports/assets/brand.css`,
`web/tests/brandMirrorEnumeration.spec.ts`,
`web/tests/journey/awesome-summary.e2e.ts` (new), `NOTICE`.

## 1. The donut (R1)

- [ ] 1.1 P1, P2 and P3 written; P1 and P2 red on the base.
- [ ] 1.2 The port in `pie_arcs.go` with its ISC notice, the `NOTICE` entry;
      `pieChart` reads it; the old arc helpers and the `pie-geometry` deviation
      removed. P1 to P3 green, their mutants red;
      P3 green once more with `GOAMD64=v3` in the environment.

## 2. The failed icon (R2)

- [ ] 2.1 P4 written, red on the base for one token in the dark theme.
- [ ] 2.2 `--tor-status-on-fill` declared in the `html:root` block. P4 green, and
      the enumeration spec's recorded divergences unchanged.

## 3. The caches (R3, R4)

- [ ] 3.1 P5 and P6 written, red on the base.
- [ ] 3.2 The hashed link and the synthesizer's revision. P5 and P6 green; the
      offline export's tests green; one exported report opened from the file
      system in dark shows the brand's colours and the cross.

## 4. The journey and the pair

- [ ] 4.1 P7 in light and dark: red on the base, green at the tip, its mutants
      red.
- [ ] 4.2 The evidence pair and the parity shot (design 5), with a manifest.

## 5. The gates

- [ ] 5.1 The focused Go tests of `internal/reports`, `internal/offline` and the
      report routes of `internal/server`; the enumeration and status contrast
      specs; the brand-binding journey; the API fixture gate (`TestAPIVersionFixtureGate`)
      and the OpenAPI golden (`TestOpenAPIGolden`), both green with no
      regeneration; `dev build`; `dev lint` once, at the end.
