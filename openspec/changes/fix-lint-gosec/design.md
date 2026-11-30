# Design: fix the lint debt's gosec class, and end the debt list

Advice carried as content: the opus advisor's answer of 2026-11-29
(`openspec/advice/2026-11-29-open-questions.md`), its LINT sections (a),
(b) row L5, (c) and (d), written for the owner's delegation "Keep
finishing all open tasks, use opus advisor if u have questions."
(verbatim). This change is the advice's L5, the last of the four debt
changes the lint gate's design 10 (openspec fix-lint-gate) set the
contract for; it walks behind L2, L3 and L4, and it deletes the debt
list.

## 1. Context: the reading this design is written from

THE SOURCE. `$HOME/.tmp-ci/flg-R4.json` is the born reading (2487
findings in 193 keys, identical to `scripts/lint-baseline.txt`, born
2026-11-29 at `91c6928c`): 1258 gosec findings in 47 keys, every count
and line here read from it, the cited product files read at HEAD
`f44d7160`. The linter's `Text` carries the rule id first (`G104:
Errors unhandled`), so the count by rule is a grouping on that prefix:
the uncapped reading the lint gate's R-L6 deferred to this change. A
lane re-reads the lines on ITS OWN tree (`--output.json.path
$TMPDIR/fls-issues.json`): by then L2, L3 and L4 have removed the
findings that sat on their lines (design 6), and the lane's numbers are
its own. No linter, test or build ran for this design.

THE CLASS BY RULE, with the product, test and zone split of the reading:

| Rule | n | Product | Test | Z1 | Z2 | Z3 | Z4 | Z5 | Z6 | Z7 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| G104 errors unhandled | 563 | 294 | 269 | 9 | 99 | 24 | 33 | 121 | 8 | 269 |
| G304 file path via a variable | 164 | 58 | 106 | 5 | 15 | 33 | 3 | 20 | 16 | 72 |
| G306 WriteFile mode above 0600 | 148 | 21 | 127 | 0 | 25 | 30 | 1 | 47 | 3 | 42 |
| G301 directory mode above 0750 | 93 | 24 | 69 | 2 | 23 | 15 | 1 | 15 | 3 | 34 |
| G204 subprocess with a variable | 65 | 19 | 46 | 0 | 6 | 27 | 0 | 2 | 5 | 25 |
| G703 path traversal by taint | 63 | 14 | 49 | 0 | 14 | 4 | 1 | 23 | 1 | 20 |
| G115 integer overflow conversion | 45 | 32 | 13 | 1 | 0 | 1 | 4 | 15 | 0 | 24 |
| G701 SQL injection by taint | 29 | 19 | 10 | 0 | 0 | 0 | 0 | 0 | 0 | 29 |
| G101 hardcoded credentials | 21 | 4 | 17 | 0 | 7 | 1 | 2 | 0 | 1 | 10 |
| G124 cookie attributes | 16 | 2 | 14 | 2 | 10 | 0 | 0 | 0 | 0 | 4 |
| G122 walked path in a Walk callback | 12 | 3 | 9 | 0 | 1 | 2 | 1 | 5 | 0 | 3 |
| G302 file mode above 0600 | 8 | 3 | 5 | 0 | 0 | 1 | 1 | 0 | 1 | 5 |
| G705 XSS by taint | 6 | 5 | 1 | 5 | 0 | 0 | 0 | 1 | 0 | 0 |
| G404 weak random | 5 | 3 | 2 | 0 | 0 | 0 | 0 | 2 | 0 | 3 |
| G702 command injection by taint | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 4 |
| G710 open redirect by taint | 3 | 1 | 2 | 0 | 1 | 1 | 0 | 0 | 0 | 1 |
| G602 slice index out of range | 3 | 2 | 1 | 0 | 0 | 1 | 0 | 2 | 0 | 0 |
| G201, G202 SQL string formatting | 3 | 1 | 2 | 0 | 2 | 0 | 0 | 0 | 0 | 1 |
| G118 goroutine on a background context | 2 | 2 | 0 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| G107, G117, G706, G102, G112 | 5 | 3 | 2 | 0 | 0 | 4 | 0 | 0 | 0 | 1 |

(the last two rows carry the tail: G201 2 and G202 1; G107 1 test,
G117 1 product, G706 1 product, G102 1 product, G112 1 test.)

WHAT THE EARLIER CLASSES REMOVE FROM THIS ONE: 224 lines carry a finding
of this class and one of another (L3 198, L4 19, L2 7): the 196 G104
findings beside an errcheck handling or a sqlclosecheck defer (L3's
lines; 106 and 90), the two G701 on L3's other lines
(`internal/db/specimen_message_evidence_test.go:86`,
`internal/ingest/owner_shape_seed_test.go:200`: an errcheck fix does not
change gosec's taint reading, so they STAY: L5's, paid in wave 4), the
two G118 beside L4's `contextcheck`
suppression on the rooted-run goroutines (L4 keeps the server's root
there, its design 3.2: the two STAY, 3.8), seven beside a nolintlint
directive (L2's, which stay: a directive that suppressed nothing
suppressed no gosec finding; five of the seven sit on the e2e files'
void `noctx` directives). The 20 gosec findings beside a noctx site
(17 lines: 16 G204, 3 G702, 1 G102; `tui/exec.go:128`, `:158`, `:177`
carry G204 and G702 each) STAY: the context-carrying API does not
change gosec's reading of the argv or the address.

## 2. The findings by zone (from the JSON)

| Zone | Directories | Findings | Files | Product | Test | The rule mix (n) | Keys |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 26 | 11 | 26 | 0 | G104 9, G705 5, G304 5, G124 2, G118 2, G301 2, G115 1 | 1 (`internal/server gosec` 229, shared with Z2) |
| Z2 | `internal/server` test files | 203 | 49 | 0 | 203 | G104 99, G306 25, G301 23, G304 15, G703 14, G124 10, G101 7, G204 6 | 1 (shared with Z1) |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 144 | 43 | 59 | 85 | G304 33, G306 30, G204 27, G104 24, G301 15, G703 4, G122 2, and nine of one | 3 |
| Z4 | `internal/query`, `internal/snapshot` | 47 | 13 | 26 | 21 | G104 33, G115 4, G304 3, G101 2, and four of one | 2 |
| Z5 | `internal/triage`, `internal/importfmt` | 253 | 49 | 133 | 120 | G104 121, G306 47, G703 23, G304 20, G301 15, G115 15, G122 5 | 2 |
| Z6 | `examples/**`, `plugins/**` | 38 | 17 | 23 | 15 | G304 16, G104 8, G204 5, G306 3, G301 3 | 9 |
| Z7 | the rest | 547 | 125 | 247 | 300 | G104 269, G304 72, G306 42, G301 34, G701 29, G204 25, G115 24, G703 20, G101 10 | 30 |
| All | | 1258 | 307 | 514 | 744 | | 47 |

THE KEY OF Z1 AND Z2 IS THE SAME PACKAGE'S (`internal/server gosec`
229): it reads zero when both zones have landed; the by-file oracle
distinguishes them (M-G1).

## 3. The lawful fix per rule, and its test

### 3.1 The form of every suppression

Inline, on the reported line, `//nolint:gosec // G<rule>: <the fact that
makes it safe> (fix-lint-gosec, R-LG-n)`. The rule id first (a reader
sees which rule), the fact second (the input's source and the
confinement, the bound, the ownership), the ruling last. No em-dash.
The guard's regex is satisfied by construction; nolintlint's
`require-explanation` and `require-specific` are satisfied by a reason
and a linter name. A MULTI-RULE LINE (24 lines carry G306 and G703, 12
G122 and G304, 4 lines carry two or more G115 (12 findings:
`internal/ids/ids.go:94` and `:95` three each, `internal/offline/fixture.go:222`
four, `internal/query/compare_test.go:588` two), 8 G104 and G306, 7
G104 and G301) takes ONE directive per line naming every rule that
stays in its reason (`//nolint:gosec // G306: <fact>; G703: <fact>
(fix-lint-gosec, R-LG-3, R-LG-4)`), or one fix that clears both (a
0600 literal clears G306 and leaves G703 to its own directive); never
one directive per finding: one `//nolint:gosec` suppresses every gosec
finding of its line, so a second reads as unused under nolintlint's
`require-specific`, a new key the gate refuses. A LINE THAT ALREADY CARRIES L4'S
DIRECTIVE (the two G118 lines `routes_remoteimport.go:630` and
`routes_schedules.go:625`, suppressed by L4 for `contextcheck`;
`internal/plugin/process.go:120`, suppressed by L4 for `noctx`;
`internal/commands/run.go:292`, whose standing `//nolint:gosec` L4
extends with `noctx`) takes the COMMA LIST
`//nolint:contextcheck,gosec // <both reasons>` (or `noctx,gosec` on
the `process.go` line), both reasons kept: L4's reason first, this
class's after it; never a second directive on the line.
A directive is never written for a finding that is a product fault
(the proposal's Open questions): that finding is BLOCKED and routed.

### 3.2 G115: a bounds check or a nolint that states the bound (RULING R-LG-1)

The advice's sentence, verbatim: "each G115 is either a bounds check or
a nolint that states the bound." THE RULE: a conversion of an input
that comes from OUTSIDE the function (an archive's bytes, a request's
size, a token's bytes, a script's import sizes, a filesystem's counts)
is BOUNDED: the conversion is guarded (`if x > math.MaxInt64` or the
comparison moved into the wider type) and a TEST proves the over-range
input is refused or handled (M-G2: RED before, where the crafted input
passed; GREEN after; the mutant that removes the check turns it red
again). A conversion bounded BY CONSTRUCTION (a shift that selects one
byte of a wider value, a slice's length into an int on a 64-bit host, a count a
platform guarantees positive, a value a check on the line above already
bounded) takes the directive that STATES the bound. THE SITES (45; the
lane rules each, the opus review reads each product one):

| Site | Conversion | The ruling |
| --- | --- | --- |
| `internal/server/server.go:966` | `int64(f.UncompressedSize64) > MaxFileBytes` | BOUNDS CHECK: the comparison in `uint64` (a claimed size above `MaxInt64` converts negative today and passes the cap), a crafted entry refused: a test |
| `internal/importfmt/archive.go:185` | `int64(zf.UncompressedSize64)` into a `FileInfo` | BOUNDS CHECK: a size above `MaxInt64` is a corrupt entry: a test |
| `internal/importfmt/ziprange.go:256`, `:275`, `:276`, `:277`, `:294`, `:298`, `:302` | `int64(binary.LittleEndian.Uint64(...))`: an archive's offsets and sizes | BOUNDS CHECKS against the archive's size and `MaxInt64` (the zip64 records): the hostile archives of `adversarial_test.go` extended |
| `internal/triage/fingerprint_types.go:288` | `uint32(len(sections))` | NOLINT stating the real bound: one message's assertion sections (the status, the message's lines, at most `cfg.lines()` frames, the kept literals' lines, one raw frame: `AssertionStrictSections`, `:257`) under the ingest size caps (`Limits.MaxFileBytes`, one file of an upload, default 50 MB; `Limits.MaxBodyBytes`, one request body, default 100 MB), far below 2^32; or a refusal above `math.MaxUint32` |
| `internal/auth/key.go:53` | `byte(c)` of a rune before `isBase62` | BOUNDS CHECK: `c` must be one byte (`c < 0x80`), a token with a multi-byte rune whose low byte is a digit refused: a test |
| `internal/tui/wash.go:68` | `hexVal(byte(c))` of a rune | BOUNDS CHECK: the same shape, a test |
| `internal/db/db.go:323` | `uint64(pages * pageSize)` | READ: the page count of a PRAGMA, non-negative; NOLINT stating it, or a `pages > 0` check |
| `internal/db/free_unix.go:15` | `uint64(st.Bsize)` of `uint64(st.Bavail) * uint64(st.Bsize)` (`Bavail` is already `uint64` on linux) | NOLINT: the statfs block size is a positive small integer by construction, the same as diskcap (`ops/diskcap_unix.go:17`); a BSD build's signed `Bavail` gets its own check there if ever linted |
| `internal/ids/ids.go:94` (3), `:95` (3) | `byte(s.ms>>40)` and its five siblings | NOLINT: the shift selects one byte of the millisecond stamp (bits 40 to 47, 32 to 39, and so on); the truncation is the encoding |
| `internal/model/ids.go:156` | `uint64(ts)` of a millisecond timestamp | NOLINT stating the bound: `ts` is the ingest clock's UnixMilli (post-epoch, below 2^48), and the encoder takes its low 48 bits; or a clamp to `[0, 1<<48)` with a table test |
| `internal/offline/fixture.go:220`, `:244` | `byte(sum >> (8 * k))` | NOLINT: the shift selects the k-th byte of a checksum |
| `internal/offline/fixture.go:222` (4) | `byte(i)`, `byte(i>>8)`, `byte(seed)`, `byte(seed>>8)` | NOLINT: a fixture id, the low bytes of a loop index and a seed by construction |
| `internal/ops/diskcap_unix.go:17` | `uint64(st.Bsize)` | NOLINT: the statfs block size, a positive small integer by construction |
| `internal/script/imports.go:70`, `:183` | `int(size)`, `int(l)` of a script's import sizes | BOUNDS CHECK: both are already bounded on the next line (`end > len(...) || end < pos`), so the guard moves into `uint64` before the conversion (`if size > uint64(len(data)-pos)`), no directive; the existing overrun tests plus the mutant are the oracle |
| `internal/units/units.go:77` | `uint64(math.MaxInt64 / int64(mul))` | READ: `mul` positive: the check is the `mul == 0` refusal at `:51` plus the unit table's constants (`unitSteps`); NOLINT stating the check, else the check |
| `internal/units/units.go:80` | `int64(n) * mul` | NOLINT: `n` is bounded by the comparison at `:77` |
| the 13 test sites (`cmd/testorama/upload_url_e2e_test.go:376`; `internal/query/compare_test.go:588` (2), `virtual_resolution_test.go:130`, `:131`; `internal/importfmt/estimate_test.go:387` to `:390`, `:393`; `ziprange_test.go:286`; `internal/model/ids_test.go:200`; `internal/script/worker_test.go:2460`) | fixture bytes, digit runes, zip constants, memory readings, an rlimit | NOLINT each, stating the fixture's bound (a digit below ten, a positive constant, a slice's length minus a smaller constant, a byte count far below `MaxInt64`) |

THE TEST OF A BOUNDS CHECK (M-G2): red before only where the crafted
input passes at HEAD; where a check exists, the existing test and the
mutant are the oracle; green after; the mutant red. THE REVIEW: opus
reads every product G115 and confirms the ruling (a check that is not
needed is a review finding; a directive that states no bound is a
review finding).

### 3.3 G104: the discarded error return (RULING R-LG-2)

563 at the birth. THE PARTITION, one script over the JSON, parts that
sum. THE 196 ON L3'S LINES leave with L3 (106 beside a sqlclosecheck
defer, 90 beside an errcheck handling; among them the twelfth
`t.Cleanup` closure, `cmd/devtool/report_test.go:22`'s `Chdir`). THE
REST, 367: the 330 bare `x.Close()` statements not on a sqlclosecheck
line (436 in all, so 106 of them are on L3's lines), and 37 other
discarded returns, of which 11 are `t.Cleanup(func() { x.Close() })`
closures (a close in the close form, never counted twice) and 26 the
rest: `Setenv` 8 (`internal/config/vars_test.go`), `Remove` 7
(`internal/storage/fs.go` 3, `internal/storage/s3.go`,
`internal/tui/exec.go`, `internal/tui/model.go` 2), `Write` 4
(`internal/commands/full/config.go`, to stdout), `Read` 3 (a `rng.Read`
in tests), `Register` 2 (`internal/ops/jobs_test.go`), a `Close` and a
`Remove` inside one cleanup closure at `internal/storage/fs.go:247`
(two findings on one line), and a close method at
`internal/server/it_visibility_test.go:539`. So 563 = 196 + 367 = 196 +
330 + 11 + 26. THE FIX is
the resource class's CLOSE
FORM (`fix-lint-resources`, R-LR-1, carried verbatim as this class's
law): `defer x.Close()` where deferral is right; `_ = x.Close()` with
its reason where the error has no meaning (a read-side close: rows of a
SELECT, a read-only file, a response body read to its end;
`t.Cleanup(func() { _ = d.Close() })`); a CHECKED `Close` with a test
where the resource was written (a written file, a flushed encoder, a
written body: the error surfaces to the caller). THE OTHERS: handled
(`os.Setenv` in a test through `t.Setenv`, which needs no discard;
`Remove` of a temp file: `_ =` with the reason; `Write` to a buffer
that cannot fail: `_ =` or `buf.WriteString` whose error the type makes
impossible: the bytes.Buffer's `Write` never returns an error, and the
lane may switch to `fmt.Fprintf(&buf, ...)` whose error is equally
impossible: `_ =` with the reason "a bytes.Buffer never fails"); a
product site whose discarded error MATTERS is handled with a test
(M-G3: a scratch edit that swallows the error turns the test red), or
BLOCKED with the finding.

### 3.4 G306, G301, G302: the mode literals (RULING R-LG-3)

249 findings: G306 148 (`WriteFile` and `OpenFile` above 0600), G301 93
(`MkdirAll` above 0750), G302 8 (`OpenFile` above 0600); 201 in tests,
48 in product code (G306 127 and 21, G301 69 and 24, G302 5 and 3). THE RULE: a file or directory the SERVICE OWNS (its
state, its journal, its lock, its scratch, its upload directories,
the storage root) takes 0600 and 0750, the literal changed; a file
ANOTHER PRINCIPAL READS (a crash log an operator pastes, a fixture an
operator inspects, a generated doc artifact committed to the tree)
keeps its mode under the directive naming the reader; a TEST'S OWN temp
files take the literals (a test's files are the test's own), and a test
that NEEDS a wider mode (a permission-sensitive assertion, a chmod of a
test binary to 0755 so it can run) takes the directive naming the need.
THE PRODUCT SITES, read at HEAD: `internal/commands/run.go:500` (a
written state file, 0644: 0600), `internal/commands/full/setcmd.go:421`,
`:432`, `full/init.go:150`, `internal/importfmt/journal.go:156`,
`stream.go:406`, `internal/offline/export.go:221` (0600); the
directories `internal/db/db.go:151` (the data directory: 0750 unless
the container's second user reads it: the Dockerfile read, opus
rules), `internal/server/tus.go:217`, `:228` (the upload directories:
0750), `internal/storage/fs.go:45`, `:85`, `:236`, `:239` (the storage
root: 0750 unless nginx reads the blobs from the disk in the split
deployment: the compose files read, opus rules), `internal/tui/crash.go:45`,
`tui/state.go:64`, `internal/dogfood/dogfood.go:159`, `:165`, `:187`,
`internal/offline/fixture.go:54`, `:84`, `:188`, `:204`, `:209` (a
fixture: the directive names the operator who reads it),
`cmd/gendocs-cli/main.go:424` (a committed artifact: 0644 is the
tree's mode: the directive names the reader "the repository"),
`examples/synthetic/audit/report.go:97`, `audit/harness.go:143` (a
log: 0600 or the directive), `cmd/devtool/examples.go:111`, `:322`,
`internal/plugin/gendocs/main.go:55`, `internal/plugin/testplugin/main.go:667`,
`:708`, `:709`, `:711`, `:720`, `:723` (a test plugin: the literals).
THE ORACLE (M-G4): the package's tests; the Docker image's startup test
(`cmd/testorama-srv/startup_test.go`) at the master's battery, since a
tightened data directory could refuse the container's user: the lane
runs it for every product mode it tightens.

### 3.5 G304, G703, G122: the paths (RULINGS R-LG-4 and R-LG-5)

G304 (164: a path through a variable), G703 (63: the same by taint
analysis), G122 (12: a walked path used in a `filepath.Walk` callback).
R-LG-4, THE INPUT'S SOURCE, one of four: (a) THE USER'S OWN ARGUMENT
(a CLI's input file, an output target, a configured path: the tool's
purpose): the directive names it (`G304: the user's own path, given as
this command's argument`); (b) THE OPERATOR'S CONFIGURATION (a config
file, a plugin directory, a template path): the directive names the
config key; (c) A KEY UNDER A CONFINEMENT (an upload's storage key, a
snapshot entry, a plugin's manifest path, a blob reference): the
confinement is NAMED (the resolver and its test: `internal/storage/fs`'s
key resolver, the importfmt's confinement tests, the tus key mapping),
and where none exists the finding is a PRODUCT FAULT (BLOCKED: a
traversal), never a directive; (d) THE SERVICE'S OWN PATH (a state
file, a scratch directory under the config dir): the directive names
the owner. THE TEST SITES (106 G304, 49 G703): a `t.TempDir()` child or
a fixture's path: the directive names the test's own path. R-LG-5, THE
WALK (G122): a walk over a directory a network client can write
concurrently takes the root-scoped form (`os.OpenRoot` and its
`Name`-relative reads, Go 1.24) where the walk reads a path it was
handed; a walk over a directory the service or the user owns keeps
`filepath.WalkDir` under the directive naming the ownership. THE
PRODUCT SITES: `internal/commands/upload.go` (8), `tus.go:300`, `:596`,
`upload_chunk.go:125`, `watch.go:1007`, `:1245`, `full/setcmd.go:308`,
`:360`, `run.go:473`, `credstore.go:94` (the credentials file: its
directory's mode and the file's 0600 are named), `discovery.go:163`:
(a), (b) and (d); `internal/server/tus.go:688`, `:744`, `:948`,
`:1081`, `routes_plugin.go:584`: (c), the confinement named or routed;
`internal/config/dir.go:349`, `:373`, `:710`, `:729`,
`internal/config/cfgfile/file.go:582`, `internal/config/vars.go:130`:
(b); `internal/live/volume.go:587`, `:626`, `internal/storage/fs.go:274`,
`internal/plugin/scratch.go:94`, `:123`, `internal/plugin/manifest.go:159`,
`internal/triage/settings.go:176`, `internal/triage/templates.go:40`:
(b) or (c), read; `internal/tui/crash.go:46`, `internal/tui/model.go:1406`,
`internal/tui/state.go:49`, `internal/offline/export.go:232`,
`internal/dogfood/dogfood.go` (3), `cmd/devtool/exec.go:266`,
`cmd/gendocs-cli/main.go:176`, `:421`, `internal/apiclient/batch.go:56`,
`internal/plugin/gendocs/main.go:52`, `internal/plugin/testplugin/main.go`
(4), `examples/synthetic/audit/harness.go:80`, `:382`,
`plugins/junit/convert.go:33`, `:224`, `plugins/conformance/conformance.go:367`,
`:379`, `plugins/examples/ci-feedback/state.go:213`,
`plugins/examples/defect-automation/state.go:189`: (a), (b) or (d),
each read. THE G703 PRODUCT SITES (`setcmd.go:316`, `run.go:500`,
`watch.go:1245`, `db/db.go:151`, `dogfood.go:187`, `offline/fixture.go`
5, `testplugin/main.go` 3, `audit/harness.go:80`): the same four
sources. THE G122 PRODUCT SITES (`setcmd.go:308`, `tus.go:596`,
`config/dir.go:729`): the walk rule.

### 3.6 G204, G702, G107: the subprocesses (RULING R-LG-6)

G204 (65: 19 product, 46 test), G702 (4 product), G107 (1 test). THE
RULE: a subprocess whose binary and argv are the REGISTRY'S OWN (the
devtool running the `justfile`'s commands: `cmd/devtool/exec.go:110`), a
GENERATOR'S OWN (`cmd/gendocs-cli/main.go:142`), a HARNESS'S OWN
(`examples/synthetic/audit/harness.go:115`, `:132`, `:147`, `:392`),
the PLUGIN HOST's (the binary a validated manifest names inside the
plugin directory the operator configured: `internal/plugin/process.go:120`:
the directive names the manifest validation and the directory's trust)
takes the directive naming the source; a subprocess whose ARGV CARRIES
A NETWORK INPUT (the TUI's opener with an attachment's path or URL:
`internal/tui/exec.go:114`, `:119`, `:128`, `:158`, `:177`, G702 at
three of them; the CLI's opener with an attachment URL:
`internal/commands/full/offline.go:183`, `:185`, `:191`,
`internal/commands/full/query.go:252`, `:254`, `:256`) takes the
directive naming the VALIDATOR (the URL scheme allowlist the security
spec's "Safe URLs in links" rules, the storage root's confinement of a
path) where one exists, or is a PRODUCT FAULT (BLOCKED); an opener
started through a SHELL is never lawful (none is: every site is
`exec.Command` with an argv, no `sh -c`; recorded). THE TEST SITES (46
G204): the suite's own build of the binary under test, `bash` and a
script of the repo: the directive names the suite's own command (the
e2e files' existing directives of this shape, in the parsed form since
the lint gate, are the precedent: `e2e_test.go:171` keeps its reason).
G107 (`autodiscovery_e2e_test.go:358`, an `http.Get` of the test's own
server URL): the directive names the test's own server.

### 3.7 G701, G201, G202: the statements (RULING R-LG-7)

G701 (29: 19 product in the three backfill files
`internal/db/backfill.go`, `backfill_messages.go`, `backfill_props_num.go`,
10 test), G201 (`internal/ops/usage.go:88` product;
`internal/server/it_triage_test.go:643` test), G202
(`internal/server/it_defectview_d0_test.go:66` test). OWNERSHIP: L3 owns
the 196 G104 findings on its lines (the close form removes them); L5
owns every G701, the two on L3's lines included
(`internal/db/specimen_message_evidence_test.go:86`,
`internal/ingest/owner_shape_seed_test.go:200`: an errcheck fix does not
change gosec's taint reading, so they stay this class's, paid in wave
4). THE RULE: each statement's VARIABLE PART is read: an IDENTIFIER
from a package constant list (`dbAllocTables` at `ops/usage.go:88`; the
backfills' column and table names) takes the directive naming the list
("G701: the
statement is a constant of this file through `d.Rebind` (the
placeholder dialect); every value is bound; no user input reaches the
text"); a statement whose text carries a USER VALUE is a SECURITY
fault (BLOCKED, the ledger's item 8 as a security bug). The backfills'
19 sites are read one by one: the taint the analyser follows is the
`Rebind` call (the query text passes through a function), and each
statement is a constant with bound values; a single site where a
`strings.Join` of a variable identifier list feeds the text names the
list and where the list comes from. THE TEST SITES: a table name from
the test's own list: the directive names it.

### 3.8 The tail: G705, G710, G102, G112, G117, G118, G706, G602, G404 (RULING R-LG-8)

- G705 (6, a response write by taint): `internal/server/middleware_compress.go:206`
  (the response's own bytes through the compressor), `routes_admin.go:378`
  (the config export: a YAML body under its `application/yaml;
  charset=utf-8` content type, which the directive names),
  `routes_ui.go:269` (the embedded UI's own bytes) and `:431` (NOT
  those: the 404 page, built from the request's path and an error
  payload, each through `htmlTextEsc`, under `text/html`, `nosniff` and
  the shell's CSP): the directive names the bytes' source, and at
  `:431` the ESCAPE; `routes_reports.go:1005` (a
  STORED artifact written to the response): the content type,
  `Content-Disposition` and `nosniff` it is served under are named, or
  the finding is a SECURITY fault (the proposal's Open questions);
  `internal/importfmt/synthesize_roundtrip_test.go:108` (an
  `httptest` recorder): the test's own.
- G710 (3): `internal/commands/full/serve.go:388` (the http to https
  redirect on `r.Host` through `redirectHost`): read against the
  security spec's "No open redirects" (the proposal's Open questions);
  the two test sites are fake IdPs redirecting to the test's own
  callback: the directive names the fake.
- G102 (1): `full/serve.go:279`, the redirect listener on every
  interface by design (port 80 of the configured address): the
  directive names the design.
- G112 (1): `internal/netguard/netguard_test.go:76`, a test server with
  no `ReadHeaderTimeout`: the timeout is SET (a test server is a server).
- G117 (1): `internal/commands/full/login.go:192`, the login request's
  body marshaled (a password field by design): the directive names the
  TLS transport and "never logged" (the security spec's "Tokens never
  in URLs or logs" is the law it rests on).
- G118 (2): `routes_remoteimport.go:630`, `routes_schedules.go:625`
  (the `context.Background()` fallback at `:633` and `:628` when no
  root is set): L4's ruling keeps the rooted run under its
  `contextcheck` suppression (its design 3.2), so G118 STAYS; this
  class extends that line's directive to the comma list
  (`//nolint:contextcheck,gosec // <L4's reason>; G118: the run's context is the server's root, the fallback a background the registry's job owns (fix-lint-gosec, R-LG-8)`),
  naming the same lifetime.
- G706 (1): `internal/commands/full/mcp.go:68`, `slog.Info("testo mcp: "
  + keyNote)`: the structured form (`slog.Info("testo mcp", "key",
  keyNote)`) removes the concatenation; if the taint rule still
  reports, the directive names `keyNote`'s source (a label of the key's
  origin, never the key).
- G602 (3): `internal/triage/seed_job.go:478` (`a[i] != b[i]`), `internal/commands/verbosity.go:283`
  (`args[i]`), `internal/triage/fpolicy_read_test.go:1531`: the loop's
  bound is read against EVERY indexed slice's length; a real
  out-of-range is a bounds check with a test (M-G2's shape), a false
  alarm the directive stating the bound.
- G404 (5): `internal/offline/fixture.go:53` (a seeded generator: the
  fixture IS the point), `internal/triage/plugindetector.go:1351` (a
  shuffle seed: read whether the shuffle's predictability matters: a
  sample that must be unbiased but need not be unpredictable takes the
  directive naming it), `internal/tui/sse.go:264` (a backoff jitter:
  the directive names it), and two tests with a fixed seed: the
  directive names the fixture.

### 3.9 G101: the credentials (RULING R-LG-9, the reading the advice deferred)

21: 4 product false matches and 17 test fixtures. THE PRODUCT FOUR,
read at HEAD: `internal/commands/full/login.go:539`
(`credLabel = "none (auth mode none or anonymous read)"`: a LABEL of
the credential's origin printed by `whoami`), `internal/query/requirements.go:73`
(a SQL constant: the match is a word of the text), `internal/tracker/def.go:60`
(`secretGuidanceText`: guidance naming the environment variables' names,
not a value), `plugins/examples/defect-automation/config.go:23` (read:
a field's doc or default): each takes the directive naming the false
match ("G101: a label, not a credential"); a REAL credential in product
code is a SECURITY fault (BLOCKED). THE TEST SEVENTEEN: fixture
credentials for local test servers (`it_auth_test.go:32`, the config
export tests' DSNs with a password, the OIDC fakes' client secrets):
the fixture is made un-credential-shaped where cheap (a random value
from the test's own generator, a name the rule does not match), else
the directive names the fixture ("G101: a fixture credential for a
local test server, never deployed"). THE EXCLUDE RULING (R-LG-9) is
design 3.11.

### 3.10 G124: the cookies (RULING R-LG-8's first clause)

16: 2 product, 14 test. THE PRODUCT TWO: `internal/server/routes_oidc.go:242`
(the OIDC state cookie: `Secure: s.oidcSecure(r)`, conditional on the
request's TLS by design for the http development mode: the directive
names the condition) and `:268` (the DELETION cookie, no `Secure`; its
comment tracks the parity follow-up of add-security-gates): the
attribute is SET to the state cookie's conditional (`Secure:
s.oidcSecure(r)`), and the follow-up closes with this change (recorded
in the task note). THE TEST FOURTEEN: requests that CARRY a cookie
(`req.AddCookie(&http.Cookie{Name: ..., Value: ...})`: a request's
cookie has no attributes to set; the rule reads a cookie literal): the
directive names it ("G124: a request's cookie, no attributes exist on
the wire side"). An `http.SetCookie` in a test server without
`HttpOnly` where the test asserts the token's readability: the
directive names the assertion.

### 3.11 The gosec test excludes: the reading, and the ruling (RULING R-LG-9)

The lint gate's R-L6, verbatim: "no gosec exclusion for test files is
added before the uncapped count by rule is read"; the advice's (c):
"G101 fixture credentials, G304 test file paths) only after the
uncapped count by rule is read, and only if they dominate." THE READING
(the JSON's, by rule, the test files' 744 gosec findings): G104 269
(36 percent), G306 127 (17), G304 106 (14), G301 69 (9), G703 49 (7),
G204 46 (6), G124 10, G701 10, G101 7 (1 percent), and the tail. G101
is 7 in tests (1 percent of the test findings, 0.6 percent of the
class); G304 is 106 in tests (14 percent of the test findings, 8
percent of the class), the THIRD rule of the test files behind G104
and G306, which the advice does NOT propose excluding. THE RULING
R-LG-9: NEITHER DOMINATES; NO GOSEC EXCLUSION FOR TEST FILES IS RULED.
The test files are paid like the product ones, under the same rulings
(the literal fixes for G306 and G301, the close form for G104, the
directives for the fixtures' paths and credentials); R-L5 ("gosec stays
on test files") stands whole. The ruling is carried in the delta's
letter (the R-L6 clause resolved: "no gosec exclusion for test files is
added", the reading quoted) and in `.golangci.yml`'s comment. A future
reading that changes the picture (a class of test findings a later
change multiplies) is a MODIFIED "Hardened static analysis" with its
count, never a quiet exclusion.

## 4. The zones and their files (from the JSON)

THE ZONE RULINGS (RULING R-LG-11, the four changes' shared ruling): Z1
is every product file of `internal/server`, Z2 every test file of it,
Z3 includes `internal/commands/full`, Z6 is the top-level `plugins/**`
and `examples/**`, `internal/plugin/**` is Z7. The full file list of a
zone is the JSON's grouping filtered to the zone's directories (the
lane's python script over `flg-R4.json`, or its own tree's JSON); this
section names the product files whole (the opus review's list) and the
test files with three or more findings.

### 4.1 Z1, `internal/server` product files (26 findings, 11 files)

`tus.go` 8, `routes_storage.go` 4, `server.go` 4, `routes_oidc.go` 2,
`routes_ui.go` 2, `middleware_compress.go` 1, `routes_admin.go` 1,
`routes_plugin.go` 1, `routes_remoteimport.go` 1, `routes_reports.go`
1, `routes_schedules.go` 1. Key: `internal/server gosec` (shared).

### 4.2 Z2, `internal/server` test files (203 findings, 49 files)

`it_oidc_test.go` 37, `it_tus_test.go` 19, `it_auth_test.go` 13,
`it_plugins_test.go` 12, `it_security_sessions_test.go` 12,
`it_auth_pen_test.go` 6, `it_mcp_test.go` 6, `it_notify_test.go` 6,
`it_plugin_detectors_test.go` 6, `tus_internal_test.go` 6,
`it_remoteimport_stream_test.go` 5, `it_analytics_test.go` 4; the
other thirty-seven files carry one to four each. Key: shared with Z1.

### 4.3 Z3, `cmd/testorama`, `internal/commands`, `internal/commands/full` (144 findings, 43 files)

PRODUCT (20 files, 59 findings): `internal/commands/full/setcmd.go` 9,
`internal/commands/upload.go` 8, `internal/commands/full/urlsource.go`
6, `internal/commands/full/config.go` 4, `full/job.go` 4,
`internal/commands/run.go` 4, `full/offline.go` 3, `full/query.go` 3,
`internal/commands/tus.go` 3, `watch.go` 3, `full/login.go` 2,
`full/serve.go` 2, and one each in `internal/commands/credstore.go`,
`discovery.go`, `full/groups.go`, `full/init.go`, `full/mcp.go`,
`upload_chunk.go`, `usage_render.go`, `verbosity.go`. TEST (23 files,
85 findings): `cmd/testorama/autodiscovery_e2e_test.go` 9,
`e2e_test.go` 8, `testo_e2e_test.go` 8, `tus_e2e_test.go` 6,
`upload_url_e2e_test.go` 4, `errors_e2e_test.go` (and the other e2e
files), `internal/commands/full/setcmd_test.go` 8,
`internal/commands/tus_test.go` 8, `internal/commands/discovery_test.go`
6, and the rest with one to four each. Keys: `cmd/testorama gosec` 42,
`internal/commands gosec` 53, `internal/commands/full gosec` 49.

### 4.4 Z4, `internal/query`, `internal/snapshot` (47 findings, 13 files)

PRODUCT (5 files, 26 findings): `internal/query/collab.go` 13 (G104),
`internal/snapshot/import.go` 7 (G104), `internal/query/resolve.go` 3,
`internal/query/settings.go` 2, `internal/query/requirements.go` 1
(G101). TEST (8 files, 21 findings): `internal/snapshot/import_security_test.go`
5, `internal/query/readpaths_baseline_test.go` 4 (HELD),
`case_fields_golden_test.go` 3, `compare_test.go` 2, `dashboards_test.go`
2, `props_cast_lint_test.go` 2, `virtual_resolution_test.go` 2, and one
more. Keys: `internal/query gosec` 34, `internal/snapshot gosec` 13.

### 4.5 Z5, `internal/triage`, `internal/importfmt` (253 findings, 49 files)

PRODUCT (25 files, 133 findings): `internal/triage/custom_patterns.go`
15, `internal/importfmt/ziprange.go` 13 (seven G115),
`internal/triage/fingerprint_backfill.go` 12, `seed_job.go` 10,
`case_runs.go` 9, `pattern_preview.go` 9, `subject_runs.go` 9,
`verify.go` 8, `consumer.go` 6, `defect_merge.go` 6, `mutes.go` 6,
`internal/importfmt/archive.go` 3, `stream.go` 3,
`internal/triage/backfill.go` 3, `categories.go` 3, `custom_backfill.go`
3, `fingerprint_aliases.go` 3, `retriage.go` 3, and one to two each in
`internal/importfmt/journal.go`, `pluginadapt.go`, `local.go`,
`internal/triage/fingerprint_types.go` (the G115), `plugindetector.go`
(G404), `settings.go`, `templates.go`. TEST (24 files, 120 findings):
`internal/importfmt/allure3_test.go` 17, `pluginadapt_test.go` 17,
`estimate_test.go` 12, `importfmt_test.go` 11, `stream_test.go` 9, and
the rest with one to eight each. Keys: `internal/triage gosec` 127,
`internal/importfmt gosec` 126.

### 4.6 Z6, `examples/**`, `plugins/**` (38 findings, 17 files)

`examples/synthetic/audit/harness.go` 7, `explain.go` 4,
`plugins/junit/junit_test.go` 4, `plugins/examples/ci-feedback/state.go`
3, `plugins/examples/defect-automation/state.go` 3,
`plugins/xcresult/payload_ref_confinement_test.go` 3,
`plugins/conformance/conformance.go` 2, `plugins/junit/convert.go` 2,
`plugins/otr/otr_test.go` 2, and eight files with one each
(`examples/synthetic/audit/report.go`,
`plugins/examples/defect-automation/config.go`, and six test files).
Keys: nine (`plugins/examples/ci-feedback gosec` 3,
`plugins/junit gosec` 7, `examples/synthetic/audit gosec` 12, and six
of one to four). Product files: `harness.go`, `explain.go`, `report.go`,
the two plugins' `state.go`, `conformance.go`, `convert.go`,
`defect-automation/config.go`.

### 4.7 Z7, the rest (547 findings, 125 files)

PRODUCT (48 files, 247 findings): `internal/ops/gc.go` 24,
`internal/offline/fixture.go` 17, `internal/db/backfill_messages.go` 14,
`internal/plugin/testplugin/main.go` 13, `internal/auth/spaces.go` 12,
`internal/db/backfill_props_num.go` 12, `internal/ops/quota.go` 12,
`internal/db/backfill.go` 11, `internal/tui/exec.go` 11,
`internal/ingest/service.go` 10, `internal/ops/usage.go` 9,
`internal/storage/fs.go` 9, `internal/offline/export.go` 7,
`internal/tui/model.go` 7, `internal/auth/users.go` 6,
`internal/ids/ids.go` 6, `internal/config/dir.go` 5, and thirty-one more
with one to four each (design 3 names their sites). TEST (77 files, 300
findings): `cmd/devtool/report_test.go` 20, `cmd/testorama-srv/startup_test.go`
20, `cmd/devtool/examples_test.go` 17, `internal/ingest/plugin_activation_test.go`
14, `internal/ingest/profile_harness_test.go` 13 (HELD),
`internal/tui/pipe_test.go` 11, `internal/config/vars_test.go` 11,
`internal/offline/export_test.go` 10, `internal/plugin/host_test.go` 10,
`internal/netguard/netguard_test.go` 9, and the rest with one to nine
each; the HELD files (eight, 37 findings; `internal/ops/oneshot_test.go`
and `internal/db/storage_v2_test.go` are NOT ROUTED by the fixture's
design 10, `sqlitePassDB` NO-SCHEMA and `package db` INTERNAL-TEST, and
are paid in wave 4) are the residue (task 6).
Keys: 30 (`internal/db gosec` 67, `internal/ops gosec` 60,
`internal/offline gosec` 43, `internal/tui gosec` 39, ...).

## 5. The order

THE WAVES: wave 1 Z1 with Z2 (the same package: product and test files,
two lanes in two worktrees), wave 2 Z3 with Z4, wave 3 Z5 with Z6, wave
4 Z7 alone (the largest: 547 findings, 125 files, one lane, the longest
of the debt). A zone holds one lane at a time, of any class; this
class's lane on a zone starts when L4's lane has LEFT it (the classes
visit a zone in the order L2, L3, L4, L5), so the lane's JSON holds the
numbers the earlier classes left, never the birth's.

THE START, AGAINST THE WORK IN FLIGHT. THE BOX IS A STANDING CONDITION:
no lane runs lint or a test until the master records the box free. The
race battery's `RACE_P` measurement held it and was lifted on
2026-11-30; the template fixture's readings (`add-db-template-fixture`,
design 8) hold it again when they run. The anatomy's P lane and the
sweep's lanes hold web test files only, so no file here. The ledger's
order puts the template fixture (item 5) before the lint debt (item
7), so by this class's waves the held test files are landed; if a
holder is still open on a file, the lane takes none of it and the
finding is the residue (task 6). The docs page
(`docs-site/docs/developers/test-strategy.md`)
is shared: this change's correction (design 9) is LAST in the page's
order, after the six changes in flight have landed their paragraphs;
the task waits its turn.

THE SLOT. The lanes' inner loops take no race slot; a lane's gate takes
one; at most two lint lanes, in the Go slot the template fixture is not
using.

## 6. The lane's route to the baseline (the lint gate's design 10, carried)

1. `cp scripts/lint-baseline.txt $TMPDIR/fix-lint-gosec-baseline.txt` at
   the lane's start.
2. The fixes, in the lane's worktree.
3. `LINT_BASELINE=$TMPDIR/fix-lint-gosec-baseline.txt bash
   scripts/lint-baseline.sh write` on the lane's tree: lowers the gosec
   keys, REFUSES a rise or a new key (a directive that suppresses
   nothing is a nolintlint finding in a NEW key: refused; a fix that
   adds a finding of another linter: refused; the lane answers for it).
4. The gate: `LINT_BASELINE=$TMPDIR/fix-lint-gosec-baseline.txt just check`.
5. THE EVIDENCE: the copy's diff against the committed file, every line
   lowered or dropped, quoted per key with both numbers.
6. THE MASTER LOWERS THE COMMITTED FILE at landing (the code by strict
   pathspec, `write` on the committed tree, the diff read against the
   lane's evidence, the file landed as its own commit, then the
   committed-tree battery), until the last key reads zero (design 9).

## 7. The oracles (law L4: a gate is proven red under a named mutant)

- M-G1 THE ZONE READS ZERO: the lane's own JSON holds zero gosec finding
  in the zone's files (Z1 and Z2 by file; the package's key reads zero
  once both have landed); the copy's gosec keys of the zone's packages
  lowered or dropped; `write` refused nothing.
- M-G2 THE BOUNDS CHECK, RED FIRST: for every product G115 bounded: red
  before only where the crafted input passes at HEAD (accepted BEFORE:
  the overflow passes the cap or the check) and refused AFTER; where a
  check exists, the existing test and the mutant are the oracle
  (`internal/script/imports.go:70`, `:183`); the mutant that removes the
  check turns the test red again, recorded. The same shape for a real
  G602.
- M-G3 THE HANDLED ERROR: for a product G104 handled: a scratch edit
  that swallows the error turns the test red; the close form's read-side
  discards carry their reason (no mutant: a discard of a meaningless
  error changes nothing a test can see).
- M-G4 THE MODE: for every product mode tightened: the package's tests
  and `cmd/testorama-srv/startup_test.go` (the container's user still
  starts on the tightened directory) green; a scratch run of the image's
  entrypoint on the tightened data directory where the Dockerfile runs
  as a second user (the master's battery covers it).
- M-G5 THE DIRECTIVE IS PARSED AND SPECIFIC: every directive the lane
  wrote parses (the linter's `Report.Warnings` empty), carries its rule
  id and its ruling, and suppresses exactly the finding it names (the
  lane's JSON after the edit: the finding gone, no new nolintlint
  finding); the void-directive guard green (a scratch void directive in
  a tracked file of the lane's tree fails the script before the linter
  runs: the lint gate's M6 on this tree).
- M-G6 THE COMMITTED FILE IS UNCHANGED BY THE LANE; the gate's verdict
  line names the copy.
- M-G7 THE PACKAGE IS GREEN: `just testf '.' ./<package>` for each
  touched package (the server package: the touched families, and the
  server battery at the landing); the security suites (the isolation
  sweep, the standing-filter sweep, the ref grammars) at the landing,
  since a confinement named in a directive is proven by them.
- M-G8 THE COOKIE: the deletion cookie's `Secure` attribute asserted by
  the OIDC suite (the state cookie's parity test extended).
- THE END (design 9): M-G9 A FINDING IS RED AGAIN: a planted finding in
  a scratch copy (an unexported unused function) fails `just lint`
  naming package, linter and line, with no baseline in between (the
  lint gate's M1 after the deletion). M-G10 THE GUARD OUTLIVES THE
  SCRIPT: a scratch void directive fails `scripts/lint-directives.sh`
  before the linter runs, naming file and line (the lint gate's M6 on
  the new script). M-G11 THE ZERO: `golangci-lint run ./...` on the
  committed tree prints `0 issues` and exits 0 (the first zero since
  the strict set was enabled on 2026-11-06). M-G12 THE ROUTE IS DEAD:
  `LINT_BASELINE` exported to a scratch file changes nothing (no script
  reads it; the recipe pins nothing): recorded. M-G13 THE BATTERY: the
  committed-tree battery's lint leg is the plain run after the guard,
  green, its line quoted.

## 8. The review tiers (the advice's row L5)

- THE SPEC REVIEW: opus (the fallback reviewer first while the Claude
  quota is out, the opus confirmation owed on the record once it
  returns, against the same brief).
- THE CODE REVIEW, per wave: OPUS on every product file (the G115
  rulings one by one: a check that is not needed and a directive that
  states no bound are findings; the confinements named in directives
  read against their code; the product-fault candidates ruled), by
  mutation over M-G2, M-G3 and M-G5; SONNET on the test files. The
  last task (design 9) is reviewed by OPUS whole (the recipe, the new
  script, the two spec letters). Fix-first verdicts get a fix round.
- A finding a lane reads as a product fault is routed and ruled by the
  owner (BLOCKED with the finding), as a SECURITY bug when it is one.

## 9. The end of the debt list (RULING R-LG-10)

THE LAST WAVE LANDED, the committed file regenerated, one check: the
file holds no key (the script's `write` dropped the last one; the file
is its header alone). Then, in one change of its own commit pair:

1. THE GUARD SURVIVES THE SCRIPT. The lint gate's "The lint gate is
   honest" rules: "The lint SHALL refuse, before the linter runs, a
   `//nolint` directive whose linter list carries anything but linter
   names"; the guard lives in `scripts/lint-baseline.sh` step 1 (the
   lint gate's design 6.3: the file walk's two branches, the fewer-than-
   ten refusal, the awk block and its regex, the red line naming file
   and line). DELETING THE SCRIPT WITHOUT MOVING THE GUARD would break
   that law and reopen the door the lint gate closed (33 void
   directives the config had taught). So the guard moves VERBATIM to
   `scripts/lint-directives.sh` (its header comment stating the law and
   its origin), exit 0 on no void directive, exit 1 naming each; M-G10
   is its oracle.
2. THE RECIPE. `lint` (the shebang recipe) becomes: `set -euo pipefail;
   mkdir -p "$TMPDIR"; if command -v golangci-lint >/dev/null; then
   bash scripts/lint-directives.sh; golangci-lint run ./...; else
   echo "lint: golangci-lint is not installed, running go vet (the
   reduced leg)"; go vet ./...; fi`. The installed leg runs the guard
   and the plain `golangci-lint run ./...` as TWO STATEMENTS, so a guard
   failure exits wherever it sits (a failing command of an `&&` list
   does not trip `set -e`: the recipe failed only because the list
   happened to be its last statement); the plain run exits 1 on any
   finding: "any finding is red again with no baseline in between" (the
   lint gate's own scenario "The last key is paid").
3. THE BATTERY'S LINE. `_check-committed-full`'s
   `LINT_BASELINE=scripts/lint-baseline.txt just lint` becomes
   `just lint` (the archive carries the justfile and the new script; the
   pinned route is gone with the variable it pinned).
4. THE DELETIONS. `git rm scripts/lint-baseline.sh
   scripts/lint-baseline.txt`.
5. THE CONFIG'S COMMENTS. `.golangci.yml`: the comment that says the
   script "refuses the void form before the linter runs" names
   `scripts/lint-directives.sh`; the R-L6 comment becomes R-LG-9's
   ruling ("no gosec exclusion for test files: the count by rule was
   read at the birth, G101 7 and G304 106 of the test files' 744,
   neither dominant; fix-lint-gosec, design 3.11").
6. THE DOCS. `docs-site/docs/developers/test-strategy.md`: the gates
   table's three rows (lines 26, 27 and 34 at HEAD) say lint
   (`golangci-lint run ./...` after `scripts/lint-directives.sh`, the
   void-directive guard) instead of the debt list; the section "The
   lint gate's debt list" becomes "The lint gate": the honest recipe,
   the guard's script, one sentence of history (the dated debt list born
   2026-11-29 at 2487 findings in 193 keys, emptied by the four debt
   changes and deleted with its script), and the law that no baseline,
   ratchet or path-wide exclude returns (a finding is paid or suppressed
   inline with its reason). `DEVELOPMENT.md`'s catchup battery row says
   the lint is the plain run. The page's order: LAST.
7. THE THREE LETTERS. `ci-release`'s "The lint baseline is a dated
   debt list" is RENAMED to "The lint gate is plain and guarded" (a
   RENAMED block: FROM the old name, TO the new) and takes its FINAL
   letter under the new name (the MODIFIED block of this change): the
   list WAS, the plain run IS, the guard survives, nothing returns.
   `ci-release`'s "The lint gate is honest" (the lint gate's letter as
   `fix-lint-mechanical` landed it, carried whole) takes ONE amendment:
   its scenario "A finding is planted" reads "a scratch file carries a
   finding in any package and linter", the baseline it named gone
   with the file; it is a second block under the ONE
   `## MODIFIED Requirements` section (the delta parser keys a file's
   sections by title, so a second section of the same name would
   replace the first).
   `security`'s
   "Hardened static analysis" takes the R-L6 clause resolved (R-LG-9),
   on the letters L3 and L4 left.
8. THE BATTERY: the committed-tree battery, its lint leg the plain run
   (M-G13), `0 issues` on the committed tree (M-G11), the legs after it
   running; then the archive, which cannot happen before `fix-lint-mechanical`, `fix-lint-resources` and `fix-lint-context` have archived (task 8's gate, each delta's block diffed against the main block at the archive), which cannot happen before `fix-lint-mechanical`, `fix-lint-resources` and `fix-lint-context` have archived (task 8's gate, each delta's block diffed against the main block at the archive).

## 10. Rulings

- R-LG-1 G115: a bounds check with a test, or a nolint that states the
  bound.
- R-LG-2 G104: the close form (the resource class's R-LR-1), the
  others handled or discarded with the reason.
- R-LG-3 The mode literals: the service's own files and directories
  0600 and 0750; a file another principal reads keeps its mode under a
  directive naming the reader; a test's own files take the literals.
- R-LG-4 The paths: the input's source named (the user's own argument,
  the operator's configuration, a key under a named confinement, the
  service's own), a network input without a confinement routed.
- R-LG-5 The walk: the root-scoped form where a network client writes
  the directory, the ownership named otherwise.
- R-LG-6 The subprocesses: the registry's, the generator's, the
  harness's and the host's own named; a network input in the argv
  confined by a named validator or routed; never a shell.
- R-LG-7 The statements: a constant identifier list named, a user value
  in the text routed as a security bug.
- R-LG-8 The tail, per rule (3.8), and the cookies (3.10).
- R-LG-9 The gosec test excludes: none ruled (the reading of 3.11).
- R-LG-10 The end of the debt list (section 9), the guard surviving in
  its own script.
- R-LG-11 The zones (the four changes' shared ruling).

## 11. Risks and trade-offs

- A DIRECTIVE THAT HIDES A REAL FINDING: bounded by the rule id and the
  fact in every reason, the opus review's reading of each product
  directive against its code, and the security suites at the landing
  (M-G7) that prove a named confinement.
- A BOUNDS CHECK THAT CHANGES WHAT AN INPUT DOES (a size now refused):
  that is the point; M-G2 proves it red first; the refused inputs are
  hostile by construction.
- A TIGHTENED MODE THAT BREAKS A DEPLOYMENT (a second user in the
  container, an nginx reading the blobs): M-G4, and the two sites the
  reading names for the opus review (`db/db.go:151`, `storage/fs.go`).
- THE COUNT OF DIRECTIVES: several hundred, each a sentence; the
  guard parses them, nolintlint keeps them honest, a dead one is a new
  key the gate refuses.
- THE LAST WAVE IS LONG (Z7: 547 findings in 125 files, one lane): the
  master may split it by package into consecutive sittings of ONE lane
  (the same worktree, landed in two or three strict pathspecs), never
  two lanes in the zone.
- DELETING THE GUARD WITH THE SCRIPT: ruled against (R-LG-10); M-G10 is
  the oracle on the new script.
- A DIFFERENT LINTER VERSION IN CI (v2.1.0 against the box's v2.15.0):
  the plain run's count may differ there; the CI workflow's step is the
  lint gate's ledger item, unchanged here.

## 12. Open questions

None blocking. The product-fault candidates are listed in the proposal
with their lines; each is BLOCKED with the finding when a lane meets
it, and the opus review rules it (a SECURITY bug when it is one).
