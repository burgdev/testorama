# fix-rounding-csv-tui tasks

One lane, spec and code (A20, the small class). Never commit. The evidence logs
are under `~/.tmp-ci/rounding-impl-logs/`.

## The files (nine outside `openspec/`)

`internal/units/rate.go`, `internal/units/rate_test.go`,
`internal/units/units.go`, `internal/query/requirements.go`,
`internal/query/requirements_test.go`, `internal/tui/render.go`,
`internal/tui/model_test.go`, `docs-site/docs/guides/requirements.md`,
`docs-site/docs/guides/tui.md`.

## 1. The rule

- [x] 1.1 Cells for the matrix CSV and the terminal tile, red on the base.
      Evidence: `M1-csv-nearest-cont.log`, `M2-tui-nearest-cont.log` (the base's
      expression put back by one line, each red; the first lane's
      `red-base-csv.log`, `red-base-tui.log` agree).
- [x] 1.2 `units.RateTenth`; the CSV and the tile print through it.
      Evidence: `green-units-cont.log`, `green-csv-cont.log`, `green-tui-cont.log`.
- [x] 1.3 The mutants, each red.
      Evidence: `mutants-cont.out` (M1 to M4, each `exit_code` 1; every file
      restored, `tip-sha256.txt` equal after).
- [x] 1.4 One sentence each in the requirements guide and the terminal UI guide
      (the docs build is not run: the owner's word).
