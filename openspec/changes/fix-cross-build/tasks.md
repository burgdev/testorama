# Tasks

- [x] 1. Spec this change (proposal + tasks + tui-dashboard delta)
- [x] 2. Split the termios pair out of `graphics.go` into per-GOOS
      files (unix-shared pair; linux TCGETS/TCSETS; darwin
      TIOCGETA/TIOCSETA; windows honest stub; zero new deps)
- [x] 3. Per-OS contract tests: darwin constant mapping + non-tty
      refusal; windows stub honesty + zero-caps degradation; unix
      non-tty refusal (linux-runnable)
- [x] 4. Gates: GOOS=darwin arm64+amd64, GOOS=windows amd64
      `go build ./cmd/testorama` (red→green evidence); linux
      `go build ./...`; `go vet` per GOOS; `just testf` the tui
      package (race); `just check`
      — all green; the two tier-2 failures are pre-existing /
      environmental, both proven outside this change:
      TestReportDataRealRoute = 507 disk-full (/home at 92% vs the
      test's 0.90 cap; identical FAIL at HEAD), and
      TestSavePatternOverrideValidation = SQLITE_BUSY under the full
      race battery (passes focused).
