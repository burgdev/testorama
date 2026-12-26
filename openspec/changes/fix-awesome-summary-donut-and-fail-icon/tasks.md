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
`web/tests/journey/awesome-summary.e2e.ts` (new), `NOTICE`, and
`internal/server/routes_reports.go` (a comment alone: what the ETag hashes).

## 1. The donut (R1)

- [x] 1.1 P1, P2 and P3 written; P1 and P2 red on the base.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `red-go-base.log`.
- [x] 1.2 The port in `pie_arcs.go` with its ISC notice, the `NOTICE` entry;
      `pieChart` reads it; the old arc helpers and the `pie-geometry` deviation
      removed. P1 to P3 green, their mutants red;
      P3 green once more with `GOAMD64=v3` in the environment.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `green-go-3.log`,
      `green-go-v3-pie.log`, `mutants/summary.txt` (M1 to M9), `oracle-v1.log` and
      `oracle-v3.log` (19,131 mixes against the release's function, 0 mismatches).

## 2. The failed icon (R2)

- [x] 2.1 P4 written, red on the base for one token in the dark theme.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `red-p4-base.log`.
- [x] 2.2 `--tor-status-on-fill` declared in the `html:root` block. P4 green, and
      the enumeration spec's recorded divergences unchanged.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `green-web-1.log`, `web-vitest.log`,
      `mutants/summary.txt` (M10, M11).

## 3. The caches (R3, R4)

- [x] 3.1 P5 and P6 written, red on the base.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `red-go-base.log`.
- [x] 3.2 The hashed link and the synthesizer's revision. P5 and P6 green; the
      offline export's tests green; one exported report opened from the file
      system in dark shows the brand's colours and the cross.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `green-go-3.log`, `pkg-offline.log`,
      `mutants/summary.txt` (M12 to M15), `upgrade.log` (a returning reader), `export-file.log`
      (from disk the stylesheet loads; the data files need Chromium's
      `--allow-file-access-from-files`, as the export's own message says).

## 4. The journey and the pair

- [x] 4.1 P7 in light and dark: red on the base, green at the tip, its mutants
      red.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `red-p7-base.log`, `red-p7-main.log`,
      `green-p7-tip.log`, `mutants/p7-summary.txt`.
- [x] 4.2 The evidence pair and the parity shot (design 5), with a manifest.
      Evidence: `_work/shots/fix-awesome-summary-donut-and-fail-icon/manifest.json`
      (untracked), the before built at `upstream/main`.

## 5. The gates

- [x] 5.1 The focused Go tests of `internal/reports`, `internal/offline` and the
      report routes of `internal/server`; the enumeration and status contrast
      specs; the brand-binding journey; the API fixture gate (`TestAPIVersionFixtureGate`)
      and the OpenAPI golden (`TestOpenAPIGolden`), both green with no
      regeneration; `dev build`; `dev lint` once, at the end.
      Evidence (logs in `~/.tmp-ci/awesome-impl-logs/`): `pkg-reports.log`, `pkg-offline.log`,
      `server-report.log`, `web-check.log`, `web-vitest.log`, `journeys-report.log`,
      `journeys-report-rerun.log`, `journey-viewer-cookie.log`, `dev-build.log`,
      `lint-full.log`, `land-check.log`. No assembler: hand-written deltas.
