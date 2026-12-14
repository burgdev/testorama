# Fix the lint debt's gosec class: every conversion bounded, every path named, every unchecked return handled, and the debt list deleted

## Why

THE OWNER'S DELEGATION, verbatim: "Keep finishing all open tasks, use
opus advisor if u have questions." The advice it bought
(`openspec/advice/2026-11-29-open-questions.md`, the LINT section) rules
this change as its L5, verbatim: "L5 `fix-lint-gosec` | gosec (G115
conversions, G304 and the rest) | opus code review on product files:
each G115 is either a bounds check or a nolint that states the bound.
Sonnet for tests." And its (c), the ruling it defers to this change:
"Decide gosec test excludes (G101 fixture credentials, G304 test file
paths) only after the uncapped count by rule is read, and only if they
dominate." And its (a), the end of the whole matter: "The last debt
change cannot archive until the file is empty, and then the script and
the file are deleted."

THE MEASURED DEBT, this class. The born reading
(`$HOME/.tmp-ci/flg-R4.json`: 2487 findings in 193 keys, identical to
the committed `scripts/lint-baseline.txt`, born 2026-11-29 at
`91c6928c`) holds 1258 findings of this class in 47 keys, 50.6 percent
of the debt: every one of gosec's. Product code carries 514, test code
744. By rule, the uncapped count the advice asked for (design 2 has the
product, test and zone split):

| Rule | Findings | Product | Test | What it reports |
| --- | --- | --- | --- | --- |
| G104 | 563 | 294 | 269 | an error return discarded (436 a bare `Close` statement) |
| G304 | 164 | 58 | 106 | a file path through a variable |
| G306 | 148 | 21 | 127 | `WriteFile` or `OpenFile` with a mode above 0600 |
| G301 | 93 | 24 | 69 | a directory made with a mode above 0750 |
| G204 | 65 | 19 | 46 | a subprocess started with a variable |
| G703 | 63 | 14 | 49 | a path operation with a tainted path |
| G115 | 45 | 32 | 13 | an integer conversion that may overflow |
| G701 | 29 | 19 | 10 | an SQL statement with a tainted part |
| G101 | 21 | 4 | 17 | a hardcoded credential, or a password in a URL |
| G124 | 16 | 2 | 14 | a cookie missing `Secure`, `HttpOnly` or `SameSite` |
| G122 | 12 | 3 | 9 | a filesystem call on a walked path in a `filepath.Walk` callback |
| G302 | 8 | 3 | 5 | a file opened with a mode above 0600 |
| G705 | 6 | 5 | 1 | a response write with a tainted input (XSS by taint) |
| G404 | 5 | 3 | 2 | a weak random generator |
| G702 | 4 | 4 | 0 | a tainted argv (command injection by taint) |
| G710, G602, G201 | 3, 3, 2 | 1, 2, 1 | 2, 1, 1 | an open redirect by taint; a slice index; an SQL string format |
| G118, G107, G117, G706, G102, G112, G202 | 1 or 2 each | 2, 0, 1, 1, 1, 0, 0 | 0, 1, 0, 0, 0, 1, 1 | the long tail (design 3.9) |

By zone (design 2 has the table):

| Zone | Directories | Findings | Files | Product | Test | Keys |
| --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 26 | 11 | 26 | 0 | 1 (shared with Z2) |
| Z2 | `internal/server` test files | 203 | 49 | 0 | 203 | 1 (shared with Z1) |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 144 | 43 | 59 | 85 | 3 |
| Z4 | `internal/query`, `internal/snapshot` | 47 | 13 | 26 | 21 | 2 |
| Z5 | `internal/triage`, `internal/importfmt` | 253 | 49 | 133 | 120 | 2 |
| Z6 | `examples/**`, `plugins/**` | 38 | 17 | 23 | 15 | 9 |
| Z7 | the rest | 547 | 125 | 247 | 300 | 30 |

WHAT THE CLASS MEANS. gosec is the CWE-classified security linter
(add-security-gates SG-1), kept on test files by the lint gate's R-L5
("a leak in a test hides a real leak signal"). Its findings divide four
ways: (1) a DISCARDED ERROR RETURN (G104, 45 percent of the class: the
436 bare `Close` statements the resource class's close form converts
(`fix-lint-resources`, R-LR-1), the 11 `t.Cleanup(func() { x.Close() })`
closures, and 116 other discarded returns (116 = 90 on L3's errcheck
lines + 26); design 3.3 has the partition against L3's lines); (2) a
LITERAL to change (G306, G301, G302:
the mode of a file or directory the service owns, 249 findings, 196 in
tests where a temp file is the test's own); (3) a PATH, a SUBPROCESS or
a STATEMENT whose input the lane NAMES: the user's own argument, the
operator's configuration, a validated key under a confinement the
directive names, or a network input that is not confined (then a product
fault: BLOCKED, the proposal's Open questions) (G304, G204, G703, G701,
G202, G201, G710, G702: 331); (4) a CONVERSION (G115, 45: the advice's
own line, "each G115 is either a bounds check or a nolint that states
the bound") and the long tail of taint and hygiene rules (G101, G124,
G122, G404, G602, G705, G107, G112, G117, G118, G706, G102).

WHY LAST, AND WHY IT ENDS THE FILE. The classes walk L2, L3, L4, L5, so
this class starts from a tree where the dead code is gone (7 of its
findings sit on the nolintlint directives L2 deletes, five of them on
the e2e files' void `noctx` directives: the directives may leave, the
gosec findings stay), the bare `Close` of every sqlclosecheck and
errcheck line is in the close form (196 of its G104 findings left with
L3's lines), and the two G118 sites are L4's to rule (L4's design 3.2
keeps the rooted run under its `contextcheck` suppression, so G118
stays this class's where the rooted run stays): the lanes read their
numbers on their own tree, never the birth's. This is the LAST debt change: when its last key reads
zero, `scripts/lint-baseline.txt` is empty and, with its script,
deleted; `just lint` returns to the plain `golangci-lint run ./...`,
which fails on any finding; the directive-form guard survives in a
script of its own; the lint gate's requirement takes its final letter;
the docs page is corrected (design 9).

## What changes

1. THE CLASS'S FINDINGS ARE DRIVEN TO ZERO IN ITS ZONES, each finding
   FIXED (the error handled or discarded explicitly with its reason; the
   literal changed; the conversion bounded with a check and a test; the
   path confined; the cookie's attribute set; the timeout configured) or
   SUPPRESSED where lawful inline on the reported line in the parsed
   form `//nolint:gosec // <rule>: <the reason> (fix-lint-gosec,
   R-LG-n)`, the reason naming the input's source and the fact that
   makes it safe. No path-wide exclude is added (RULING R-LG-9, design
   3.11: the gosec test excludes the advice deferred are ruled NONE,
   from the count by rule).
2. G115 (RULING R-LG-1, design 3.2): each of the 45 sites is either a
   BOUNDS CHECK (the conversion of an untrusted input guarded, with a
   test that the over-range input is refused or handled: the zip entry
   size at `internal/server/server.go:966`, the archive offsets of
   `internal/importfmt/ziprange.go`, the token byte at
   `internal/auth/key.go:53`, the hex digit at `internal/tui/wash.go:68`,
   the script import sizes) or a NOLINT THAT STATES THE BOUND (a
   conversion bounded by construction: the shift that selects a byte of
   a stamp, a slice's length into an int, a count the platform guarantees).
3. G104 (RULING R-LG-2, design 3.3): the close form of the resource
   class (`defer x.Close()`, `_ = x.Close()` with its reason on a
   read-side close, a checked `Close` on a written resource with a
   test); the other 37 discarded returns handled or discarded with the
   reason.
4. THE LITERALS (RULING R-LG-3, design 3.4): a file or directory the
   service owns takes 0600 or 0750; a file another principal reads keeps
   its mode under a directive naming the reader; a test's own temp files
   take the literals.
5. THE PATHS, THE SUBPROCESSES AND THE STATEMENTS (RULINGS R-LG-4 to
   R-LG-7, design 3.5 to 3.8): each site's input is named (the user's
   own argument, the operator's configuration, a key under a
   confinement, a constant identifier list) and the directive carries
   the name; a network input without a confinement is a product fault.
6. THE LANE'S ROUTE TO THE BASELINE (the lint gate's design 10): the
   copy under `$TMPDIR/fix-lint-gosec-baseline.txt`, lowered with
   `write`, read as the gate, its diff the evidence; the master lowers
   the committed file at landing.
7. THE END OF THE DEBT LIST (RULING R-LG-10, design 9): the file at
   zero; `scripts/lint-baseline.sh` and `scripts/lint-baseline.txt`
   deleted; the directive-form guard kept as `scripts/lint-directives.sh`
   (the script's step 1 verbatim) and called by the `lint` recipe and
   the battery before the plain `golangci-lint run ./...`; the
   committed-tree battery's pinned route removed with the variable it
   pinned; `.golangci.yml`'s comment corrected; the docs page's lint
   section corrected; the lint gate's two requirements MODIFIED to
   their final letters (design 9.7).

THE ORDER (design 5): the classes walk L2, L3, L4, L5; within a class
the zones in the advice's order, two at a time, file-disjoint: wave 1
Z1 with Z2, wave 2 Z3 with Z4, wave 3 Z5 with Z6, wave 4 Z7 alone. A
zone holds one lane at a time, of any class; this class's lane on a
zone starts when L4's lane has left it.

## Capabilities

### Modified capabilities

- `ci-release`: "The lint baseline is a dated debt list" is RENAMED to
  "The lint gate is plain and guarded" (a RENAMED block) and modified
  to its final letter under the new name: the list was emptied by the
  four debt changes and deleted with its script; `just lint` runs, when the
  linter is installed, the plain
  `golangci-lint run ./...` and fails on any finding; the
  directive-form guard survives in `scripts/lint-directives.sh`; no
  baseline, ratchet or path-wide exclude is reintroduced. And "The lint
  gate is honest", the lint gate's letter as `fix-lint-mechanical`
  landed it, is carried whole under the same MODIFIED section with one
  amendment: its scenario "A finding is planted" reads "a scratch file
  carries a finding in any package and linter", the baseline it named
  gone with the file.
- `security`: "Hardened static analysis" is modified in its R-L6 clause
  (the gosec test excludes are ruled none, from the count by rule:
  R-LG-9), carrying the clauses L3 and L4 added before it; the delta's
  text stands on the letters they leave at their archive.

### New capabilities

None.

## Impact

The files, by zone, read from the JSON (the count is this class's
findings in the file; design 4 carries the per-rule split and the test
files):

- Z1 (26 findings, 11 product files): `internal/server/tus.go` 8
  (G304 4, G301 2, G104 2), `routes_storage.go` 4 (G104), `server.go` 4
  (G104 3 and the G115 at `:966`), `routes_oidc.go` 2 (the two
  cookies, G124), `routes_ui.go` 2 (G705), and one each in
  `middleware_compress.go` (G705), `routes_admin.go`
  (G705), `routes_plugin.go` (G304), `routes_remoteimport.go` (G118,
  L4's to rule; stays this class's where the rooted run stays),
  `routes_reports.go` (G705), `routes_schedules.go` (G118, the same).
- Z2 (203 findings, 49 test files): `it_oidc_test.go` 37,
  `it_tus_test.go` 19, `it_auth_test.go` 13, `it_plugins_test.go` 12,
  `it_security_sessions_test.go` 12, `it_auth_pen_test.go` 6,
  `it_mcp_test.go` 6, `it_notify_test.go` 6, `it_plugin_detectors_test.go`
  6, `tus_internal_test.go` 6, `it_remoteimport_stream_test.go` 5, and
  thirty-eight more with one to four each (design 4.2).
- Z3 (144 findings, 43 files): `cmd/testorama/autodiscovery_e2e_test.go`
  9, `internal/commands/full/setcmd.go` 9, `cmd/testorama/e2e_test.go`
  8, `testo_e2e_test.go` 8, `internal/commands/full/setcmd_test.go` 8,
  `internal/commands/tus_test.go` 8, `internal/commands/upload.go` 8
  (the user's own paths, G304), `tus_e2e_test.go` 6,
  `internal/commands/discovery_test.go` 6, `internal/commands/full/urlsource.go`
  6, and thirty-three more with one to four each (design 4.3).
- Z4 (47 findings, 13 files): `internal/query/collab.go` 13 (G104
  closes), `internal/snapshot/import.go` 7, `import_security_test.go`
  5, `readpaths_baseline_test.go` 4 (HELD), `case_fields_golden_test.go`
  3, `resolve.go` 3, and seven more with one or two each (design 4.4).
- Z5 (253 findings, 49 files): `internal/importfmt/allure3_test.go` 17,
  `pluginadapt_test.go` 17, `internal/triage/custom_patterns.go` 15,
  `internal/importfmt/ziprange.go` 13 (seven G115 among them),
  `estimate_test.go` 12, `internal/triage/fingerprint_backfill.go` 12,
  `importfmt_test.go` 11, `internal/triage/seed_job.go` 10, and
  forty-one more with one to nine each (design 4.5).
- Z6 (38 findings, 17 files): `examples/synthetic/audit/harness.go` 7,
  `explain.go` 4, `plugins/junit/junit_test.go` 4,
  `plugins/examples/ci-feedback/state.go` 3,
  `plugins/examples/defect-automation/state.go` 3,
  `plugins/xcresult/payload_ref_confinement_test.go` 3, and eleven more
  with one or two each (design 4.6).
- Z7 (547 findings, 125 files): `internal/ops/gc.go` 24 (G104 closes),
  `cmd/devtool/report_test.go` 20, `cmd/testorama-srv/startup_test.go`
  20, `cmd/devtool/examples_test.go` 17, `internal/offline/fixture.go`
  17, `internal/db/backfill_messages.go` 14 (G701),
  `internal/ingest/plugin_activation_test.go` 14,
  `internal/ingest/profile_harness_test.go` 13 (HELD),
  `internal/plugin/testplugin/main.go` 13, `internal/auth/spaces.go` 12,
  `internal/db/backfill_props_num.go` 12 (G701), `internal/ops/quota.go`
  12, and one hundred and thirteen more with one to eleven each
  (design 4.7).

- THE FILES OF THE END (design 9): `scripts/lint-baseline.sh` and
  `scripts/lint-baseline.txt` deleted; `scripts/lint-directives.sh`
  new; `justfile` (the `lint` recipe and the battery's lint line);
  `.golangci.yml` (two comments); `docs-site/docs/developers/test-strategy.md`
  (the gates table's three rows and the lint section); `DEVELOPMENT.md`
  (the catchup battery's row).
- No migration, no API change. A product behaviour change by design is
  named with its test: a bounds check that refuses an input, a file mode
  that tightens, a cookie attribute that is set, a `WaitDelay`-class
  fix that is not this change's (it is L4's `run.go` reading). The
  findings that read as a product fault are named (Open questions).
- Zones: disjoint from every other open change's files except the test
  files `add-db-template-fixture` holds (37 findings in eight test
  files: the residue, task 6; `internal/ops/oneshot_test.go` and
  `internal/db/storage_v2_test.go` are NOT ROUTED by the fixture's
  design 10 and are paid in wave 4); by the
  time this class runs, the template fixture
  has landed (the ledger's item 5 precedes item 7).
- The docs: the lint section's correction (design 9), LAST in the page's
  order (the six changes in flight before it have landed).

## Open questions

None at spec time. THE LAW FOR A PRODUCT FAULT: a finding that names a
real weakness (an unconfined network input, an unbounded conversion of
an untrusted value, a served artifact without its headers, an open
redirect the security spec forbids) is not suppressed; the lane stops at
that finding, writes it BLOCKED with the finding, and the master routes
it to the product-correctness group (the ledger's item 8) as a SECURITY
bug; the key keeps that finding until the fix lands, and this change,
and the debt list's deletion, wait. The reading names the candidates,
and the opus review rules each:

- G115 at `internal/server/server.go:966`
  (`int64(f.UncompressedSize64) > s.cfg.Limits.MaxFileBytes`): a zip
  entry that claims a size above `MaxInt64` converts NEGATIVE and
  passes the cap. A BOUNDS CHECK in `uint64`, with a test (a crafted
  entry refused). Product behaviour: the cap holds where it did not.
- G115 at `internal/auth/key.go:53` (`isBase62(byte(c))` for a rune
  `c`): a rune above 0xFF whose low byte is a base62 digit passes the
  token-shape check. A BOUNDS CHECK (`c` must be a single byte), with a
  test. The same shape at `internal/tui/wash.go:68`.
- G115 at `internal/importfmt/ziprange.go` (seven offsets and sizes
  parsed from an archive's bytes) and `internal/importfmt/archive.go:185`,
  `internal/script/imports.go:70`, `:183`: bounds checks against the
  file's size and `MaxInt64`, with tests (the hostile archives of
  `adversarial_test.go` extended; the script's sizes are already bounded
  on the next line, so the guard moves into `uint64` before the
  conversion and the existing overrun tests are the oracle).
- G115 at `internal/db/free_unix.go:15` (`uint64(st.Bavail) * uint64(st.Bsize)`):
  the finding is `uint64(st.Bsize)`, the block size (`Bavail` is
  already `uint64` on linux), so no check: the NOLINT stating the statfs
  block size is a positive small integer by construction, the same as
  diskcap; a BSD build's signed `Bavail` gets its own check there if
  ever linted.
- G705 at `internal/server/routes_reports.go:1005` (a stored artifact
  written to the response): the content type, the `Content-Disposition`
  and `nosniff` it is served under are named; an artifact served
  inline as HTML is a SECURITY fault (the security spec's "Ingested
  content is untrusted"), routed.
- G710 at `internal/commands/full/serve.go:388` (the http to https
  redirect on `r.Host`): the security spec's "No open redirects" law is
  read against `redirectHost`; a redirect to a host the request names
  is routed with the finding unless the law's own letter allows it.
- G702 at `internal/tui/exec.go:128`, `:158` (an attachment's path or
  URL handed to the opener): the validator that confines the URL's
  scheme and the path to the storage root is named, or routed.
- G701 and G201 (`internal/db/backfill*.go`, 19 sites;
  `internal/ops/usage.go:88`): each statement's variable part is an
  identifier from a package constant list (named in the directive); a
  statement whose text carries a user value is routed as a SECURITY
  bug.
- G122 (`internal/commands/full/setcmd.go:308`, `internal/commands/tus.go:596`,
  `internal/config/dir.go:729`): a walk over a directory a network
  client can write concurrently takes the root-scoped `os.Root` form;
  a walk over a directory the service or the user owns is suppressed
  naming the ownership.
- G602 (`internal/triage/seed_job.go:478`: `a[i] != b[i]`; `internal/commands/verbosity.go:283`:
  `args[i]`): the loop's bound is read against both slices' lengths; a
  real out-of-range is a bounds check with a test, a false alarm a
  directive stating the bound.
- G124 at `internal/server/routes_oidc.go:268`: the OIDC state cookie's
  DELETION lacks `Secure` (its comment tracks the parity follow-up):
  the attribute is set to the state cookie's conditional, and the
  follow-up closes.

## Follow-ups to ledger

- THE PRESET'S WIDTH (R-L4): with G104 paid, the master may re-read
  whether `std-error-handling` still excludes anything the tree writes;
  narrowing it would be a MODIFIED "Hardened static analysis" with its
  count. Not this change's.
- THE CONTEXT DISCIPLINE AS ITS OWN REQUIREMENT (L4's follow-up):
  unchanged.
- THE CI WORKFLOW'S OWN LINT STEP (the lint gate's ledger item, for the
  day pull requests resume): with the baseline gone it needs no route
  but the plain run; the action's pinned version (v2.1.0 against the
  box's v2.15.0) is the remaining ledger line.
- THE DIRECTIVES' COUNT: this class writes several hundred scoped
  directives (the tests' paths and permissions, the users' own
  arguments); each names its fact; a directive that later suppresses
  nothing becomes a nolintlint finding in a NEW key, which the gate
  refuses. Not a follow-up: the gate's own law.
