# Tasks

- [x] 1. PF-1: the testo alias provisioned where the docs promise it
      (pick the honest mechanism: shipped in the release archive, or a
      documented one-liner the quick-start carries as step zero); the
      first command verified on a clean checkout
      — MECHANISM: the documented one-liner, quick-start §2 step zero
      (tabbed bash/zsh + PowerShell), + the provisioning line in
      send-results/cli.md and ci.md, + the root-help footer's broken
      `'testo init'` naming fixed in cmd/testorama/main.go. Verified
      on a clean path: fresh clone (file://) + a binary-only "unpacked
      archive" dir, `export PATH=…` + `alias testo=testorama`, the
      first hands-on command ran green (transcript captured for PF-2)
- [x] 2. PF-4: the RSQL reference written — the operator table (from
      the grammar's validOps), the field registry, the numeric/.string/
      date literal laws (the B3 rulings), the untyped-key semantics,
      the =isnull= key-absent law; links from the 4 pages verified
      — docs/reference/query-language.md written from internal/query/
      {rsql,fields,compile}.go; every semantics claim spot-verified
      live against a fresh server; the broken non-RSQL example in
      developers/api.md fixed; nav + 4 inbound links verified
- [x] 3. PF-2: the quick-start transcript regenerated against the
      current 16-item example suite (the honest numbers)
      — real run pasted: 16 items, 3 failed/12 passed/1 skipped, finish
      counters passed=12 failed=2 broken=1 skipped=1 total=16 flaky=0,
      prose updated (incl. the honest flaky-draw note)
- [x] 4. PF-3: the TUI docs match the code (the boards screen, the
      :storage view)
      — tui.md: dashboards documented as the real read-only boards
      screen, :storage view added, :dashboards/:storage in the
      command-mode essentials
- [x] 5. PF-5..7 nices: the DEVELOPMENT.md path, the binary size, the
      upload prefix
      — PF-5: internal/commands/full/groups.go path fixed; PF-6:
      ~46→~56 MB with the embedded-viewer hedge (+ install.md's ~15 MB
      and how-it-works.md's ~15 MB image, same claim class, measured
      56.1 MiB stripped); PF-7: fixed in code, not noted — shared
      narration now names the running binary (internal/commands/
      progname.go + upload/run/watch + testo-client wiring; fat output
      byte-identical, verified)
- [x] 6. Gates: just docs build strict-clean; the vocabulary gate
      — docs build "No issues found"; check-vocabulary.sh OK (2208
      files); nav carries reference/query-language.md (zensical.toml:
      103) and the page rendered into _site
