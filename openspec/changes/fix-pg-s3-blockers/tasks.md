# Tasks: fix-pg-s3-blockers

THE LAWS: a private self-contained clone on a lane branch from `main`
(this spec was written at `a65e02b2`); the shared worktree READ-ONLY
(read with `git --no-optional-locks`); logs under
`~/.tmp-ci/fix-pg-s3-logs/`; `TMPDIR=~/.tmp-ci`; every Go test through
`bash scripts/compile-slot.sh ./devtool test '<Focus>' '<pkg>'`, never a
raw `go test`; `dev build` after the Go edits; `dev lint` ONCE at the
very end; THE BOX's caps. A4: the specs state what a test pins and which
mutants red; the mechanics (setups, fixtures, legs) are the
implementer's. The owner's standing word and the user's items 1, 2 and
10 are in the proposal, verbatim. The design is `design.md` (ten
sections, under 400 lines). No pixel moves: `web/` stays byte-identical
(the A18 proof in 5.2). Never commit: the master lands by pathspec.

## 1. The two project reads group by both primary keys (design §2)

- [x] 1.1 `internal/query/service.go`: `(*Service).Projects` and
  `(*Service).GetProject` read `GROUP BY p.id, sp.id`; nothing else in
  either statement moves (the diff is two lines — `git diff --stat`:
  `internal/query/service.go | 4 +-`).
- [x] 1.2 `dev test 'TestProjectsListing' './internal/query -v'` green:
  `--- PASS: TestProjectsListingPostgres` (the leg RAN on this box's
  docker — 6.51 s, its own `datcollate = C` assertion passed before the
  reads), `--- PASS: TestProjectsListingCarriesServerSpaceSlug`,
  `--- PASS: TestProjectsListingGroupsBySpace`
  (`impl-60-all-pins-final.log`; the first run
  `impl-10-query-pg-leg.log`).
- [x] 1.3 M1 recorded, each red logged under its own name and the edit
  reverted sha-identical (`pre-mutant/SHA256SUMS`): M1a, `GROUP BY p.id`
  on `Projects` → the leg reds with the 42803 line at the listing
  (`mutants/M1a-Projects-group-by-p-id.log`); M1b, on `GetProject` →
  every listing assertion passes, then the leg reds at the single read
  (`mutants/M1b-GetProject-group-by-p-id.log`).

## 2. The disk checker is a true nil without a filesystem (design §4)

- [x] 2.1 `internal/ops/diskwire.go` (new): `DiskWiring{Checker
  *Checker; Disk ingest.DiskChecker}` and `WireDisk(st
  storage.Storage) DiskWiring` — both set to one `NewChecker(fsys.Root())`
  when `storage.AsFS(st)` finds a filesystem, both left nil otherwise;
  the doc comment states the typed-nil law. Landed as written
  (`DiskWiring`, `WireDisk`; the `Disk` field assigned only on the
  filesystem branch).
- [x] 2.2 `internal/ops/diskcap.go`: `(*Checker).CheckDisk` answers
  `ingest.DiskUsage{}, nil` on a nil receiver, before its context check;
  the comment says "no cap". Landed as written.
- [x] 2.3 `internal/commands/full/serve.go` and `cmd/testorama-srv/serve.go`:
  the `var checker *ops.Checker` block and the `if fsys := …` guard
  replaced by `disk := ops.WireDisk(st)`; `ingest.Options{Disk:
  disk.Disk}`; `server.NewWithOptions(…, disk.Checker, …)`. No other
  line of either serve moves (the full serve's other lines are 3.1's).
- [x] 2.4 `dev build` green (the full binary — `impl-40-dev-build.log`:
  `go build -o bin/testorama ./cmd/testorama`) AND `just build srv`
  green (the serverless flavor under `Dockerfile.srv`'s own overlay and
  tags; the recipe takes the compile slot itself — the devtool's `build`
  has no srv entry; `impl-41-build-srv.log`: `srv: testo-server 56.46 MB
  / 725 packages (tui/client/sqlite hits: 0; web embeds: 0)` — the
  closure guard holds: `ops` pulled nothing fat); the serverless
  flavor's own tests green (`impl-42-srv-pkg.log`: 19 PASS, `ok …
  30.577s`; one SKIP, `TestSrvSandboxWorkerSlotPercentiles` — "on
  demand: TESTORAMA_SCRIPT_PERF=1", pre-existing and unrelated).

## 3. The banner states the real bind address (design §6)

- [x] 3.1 `internal/commands/full/serve.go`: the banner's content is one
  record (scheme, the listener's own address, the db/storage/auth
  schemes, `base_url` from `eff.BaseURL`, absent when empty); the piped
  line and the styled line render from the same field list
  (`servingRecord`, `newServingRecord`, `.fields()`, `.piped()`,
  `.styled(bannerStyle)` — `*cli.UI` satisfies the style interface);
  `listenerURL` keeps its name and loses its loopback substitution (its
  comment rewritten to the new law). The built binary, booted twice
  (`impl-50-banner-wildcard.log`, `impl-50-banner-loopback.log`; each
  serve stopped by its pid):
  `testorama: serving on http://[::]:45087 (db=sqlite storage=fs auth=none base_url=https://testo.example)`
  and `testorama: serving on http://127.0.0.1:39883 (db=sqlite storage=fs auth=none)`.
- [x] 3.2 The e2e reader's cells stay green (`impl-31-e2e-banner.log`:
  `--- PASS: TestServeBannerURLParsing` with its five subtests, and
  `--- PASS: TestE2EServeInsecureBindOptIn` — the real `0.0.0.0:0` boot
  whose banner URL moved, read by `waitForServeBanner`) and the TLS
  family stays green (`impl-21-full-pins.log`:
  `TestTLSListenerTakesTheServeContext`, `TestTLSListenerRoundTrip` — the
  `listenerURL` pin — `TestTLSListenerBadCertFails`).

## 4. The pins and the mutants (design §7)

- [x] 4.1 P1 — `internal/query/projects_postgres_test.go`
  (`TestProjectsListingPostgres`): kept byte-identical to the spec pass's
  file (sha256 `ed5e2e75a61c7d18…`, the round-1 reviewer's copy too). The
  red proof on the unmodified query is RECORDED by the spec pass
  (`10-red-proof-projects-postgres.log`).
- [x] 4.2 P2, P3 — `internal/ops/diskwire_test.go`: PASS
  (`impl-60-all-pins-final.log`) — the S3-opened backend yields a nil
  `Disk` (interface compare) and a nil `Checker`; a filesystem backend
  yields one checker for both; `CheckDisk` on a nil `*Checker` in the
  interface answers the zero usage and no error, over no positive cap,
  a cancelled context notwithstanding.
- [x] 4.2b P2b — one leg per call site, the `go/ast` mechanic (the
  repo's idiom; neither serve factored):
  `internal/commands/full/serve_wiring_test.go`
  (`TestServeTakesTheDiskPairFromWireDisk`, PASS `impl-21-full-pins.log`)
  and `cmd/testorama-srv/serve_wiring_test.go`
  (`TestSrvServeTakesTheDiskPairFromWireDisk`, PASS `impl-22-srv-leg.log`):
  each reads ITS OWN `serve.go` — exactly one `x := ops.WireDisk(…)`, the
  options literal's `Disk` is `x.Disk`, `server.NewWithOptions`'s fifth
  argument is `x.Checker`, no `*ops.Checker` local, no `ops.NewChecker`
  call; a site not found reds.
- [x] 4.3 P4 — `internal/commands/full/serve_banner_test.go`: PASS —
  the wildcard-bind line byte for byte with `base_url=` (a listener
  reporting `0.0.0.0:8080`, and its dual-stack twin reporting
  `[::]:8080`), a REAL `0.0.0.0:0` bind printing the address the listener
  reports (never `127.0.0.1`), the styled rendering's fields in the same
  order (a recording style; stripped, the piped line), the loopback line
  without a `base_url` token and with the bound port.
- [x] 4.4 The mutants, each applied, run, logged red by name, reverted
  sha-identical (`pre-mutant/SHA256SUMS`; every log under `mutants/`):
  M1 (1.3: `M1a-…log`, `M1b-…log`), M2 (the typed pointer stored into
  `Disk` inside `WireDisk` → P2: `M2-typed-pointer-into-interface.log`,
  red naming `(*ops.Checker)(nil)`), M2b (the nil guard removed → P3:
  `M2b-nil-guard-removed.log`, the panic), M2c (the pre-change lines
  restored at `internal/commands/full/serve.go` ALONE → its P2b leg reds
  with three named misses, the srv leg `ok` — `M2c-a-full-serve-prechange-lines.log`;
  restored at `cmd/testorama-srv/serve.go` ALONE → its leg reds, the full
  leg `ok` — `M2c-b-srv-serve-prechange-lines.log`), M3 (the loopback
  substitution restored → P4: `M3-loopback-substitution-restored.log`,
  `http://127.0.0.1:8080`), M3b (the `base_url` field dropped → P4:
  `M3b-base-url-field-dropped.log`). M2, M2b, M3 and M3b were re-run on
  the FINAL pin files after the lint fixes changed them (`*-final-pin.log`).

## 5. The gates and the handoff

- [x] 5.1 `dev lint`: TWO runs, both at the end — the first
  (`impl-70-dev-lint.log`) red on four findings, all in this lane's own
  test files and none in production code (G101 a credential-shaped
  fixture URL; G102 the pin's own wildcard bind; SA4023 ×2 a premise
  staticcheck could settle) — fixed (a credential-free URL; a reasoned
  `//nolint:gosec` in the house style; the typed nil produced through a
  function, as the serve produced it); the second
  (`impl-71-dev-lint-confirm.log`) green: `lint-directives: green … no
  void //nolint directive`, `0 issues.` `bash scripts/check-vocabulary.sh`
  green (`impl-80-vocab.log`: 3218 files) and the law by hand over the
  untracked files: 0 hits (`impl-81-vocab-untracked.log`); `./devtool
  typos` at the recorded count (`impl-82-typos.log`), none in this
  change's files.
- [x] 5.2 The handoff: the files-touched list COMPLETE (the master's
  pathspec — §7); the focused gates' result lines (§7); the six
  mutants' red lines (4.4); the A18 proof (`git diff --stat -- web/`
  empty); what the spec was silent on, with the decision taken (§7);
  the landing's proof of
  item 1 is `TestProjectsListingPostgres` PASSING on the committed tree
  at the train's check (A17) — a SKIP (no docker) is not a proof; the
  Postgres + S3 end-to-end job is the `add-ci-pg-s3-e2e` lane's,
  landing after this change.

## 6. The spec's own gates (this file's author; evidence under
`/home/tobias/.tmp-ci/fix-pg-s3-logs/`)

- [x] 6.1 The red proof on the unmodified query: P1 run against
  `a65e02b2`'s `service.go`, rc 1 with `SQLSTATE 42803`
  (`10-red-proof-projects-postgres.log`); the cure's scratch probe
  green, the edit reverted byte-for-byte (`11-probe-cure-green.log`).
- [x] 6.2 The rooted assembler: `python3 build-deltas.py --check --root
  <clone>` rc 0, `TOTAL lost words: 0` (`gate-deltas-check.log`); its
  negative control — a drifted delta and a drifted root each print
  `CHECK FAILED` (`gate-deltas-control.log`).
- [x] 6.3 `openspec validate fix-pg-s3-blockers --strict` — "Change
  'fix-pg-s3-blockers' is valid" (`gate-validate.log`; its own control:
  a requirement whose first line carries no SHALL is refused by name —
  the two `server-ops` letters were reworded to state the law on their
  first line, as `Health endpoints` does).
- [x] 6.4 `bash scripts/check-vocabulary.sh` — "vocab: OK — 3218 files
  walked" (`gate-vocab.log`).
- [x] 6.5 `./devtool typos` — 2 findings over 4828 files, at the
  dictionary's recorded count 2 (both the pre-existing web lines;
  none in this change's files) (`gate-typos.log`).

## 7. The implementation lane's evidence (2026-12-18; logs under
`/home/tobias/.tmp-ci/fix-pg-s3-logs/`; the record
`_work/briefs/impl-fix-pg-s3-blockers.report.md`)

**The files-touched list — the master's pathspec (COMPLETE).** Modified:
`internal/query/service.go` (the two `GROUP BY` lines),
`internal/ops/diskcap.go` (the nil guard),
`internal/commands/full/serve.go` (the wiring call; the banner record
and its renderings; `listenerURL`), `cmd/testorama-srv/serve.go` (the
wiring call alone). New: `internal/ops/diskwire.go`,
`internal/ops/diskwire_test.go`,
`internal/commands/full/serve_wiring_test.go`,
`internal/commands/full/serve_banner_test.go`,
`cmd/testorama-srv/serve_wiring_test.go`,
`internal/query/projects_postgres_test.go` (the spec pass's pin, kept),
and `openspec/changes/fix-pg-s3-blockers/**` (proposal, design, tasks,
the two deltas). `git diff --stat`: 4 files, 93 insertions, 36
deletions; `git diff --stat -- web/` empty (A18).

**The gates.** Every pin on the final tree (`impl-60-all-pins-final.log`):
P1 `--- PASS: TestProjectsListingPostgres (6.51s)` on this box's docker
(`datcollate = C` asserted inside), both SQLite listing pins PASS; P2 ×2
and P3 PASS; P2b's two legs PASS; P4 ×2 PASS. The e2e reader
(`impl-31-e2e-banner.log`): `TestServeBannerURLParsing` and
`TestE2EServeInsecureBindOptIn` PASS. The TLS family (`impl-21-full-pins.log`):
three PASS. The srv package (`impl-42-srv-pkg.log`): 19 PASS, one
on-demand SKIP (`TESTORAMA_SCRIPT_PERF=1`, pre-existing). Builds:
`dev build` (`impl-40-dev-build.log`), `just build srv`
(`impl-41-build-srv.log`, 725 packages, no fat imports). `dev lint`
twice (5.1). Vocabulary (5.1), typos (5.1). The spec's own gates
re-run on the final files: the assembler `--check` rc 0 with 0 lost
words, `openspec validate --strict` valid, the design 331 lines
(`gate-*-final.log`). The built binary's banner, booted twice and stopped
by pid (`impl-50-banner-*.log`): the wildcard boot printed
`http://[::]:45087 … base_url=https://testo.example`, the loopback boot
`http://127.0.0.1:39883` with no `base_url` token.

**What the spec was silent on, and the decision.**

- THE DUAL-STACK READING. On a host that maps IPv4 (`supportsIPv4map`),
  Go's `favoriteAddrFamily` (`net/ipsock_posix.go`) listens on `AF_INET6`
  for a wildcard bind, so `net.Listen("tcp", "0.0.0.0:0")` — and the
  repo's `server.ListenTCP` — REPORT `[::]:<port>` (`probe-addr-reported.log`;
  go1.27.5 here). The banner prints the address the listener reports, as
  the law says: `[::]:8080` on such a host for a `0.0.0.0:8080` bind,
  `0.0.0.0:8080` where IPv6 is off — the law's two spellings, never a
  loopback. The delta's banner scenario names the `0.0.0.0:8080`
  reading; its WHEN could say "on a host whose listener reports the IPv4
  wildcard (a dual-stack host reports `[::]:8080` for the same bind)" —
  a wording fold for the master (A8-shaped). Design §6/§9's
  `http://0.0.0.0:<port>` for `TestE2EServeInsecureBindOptIn` reads
  `http://[::]:<port>` on this box; that cell stays green either way
  (`portOfURL` takes the port alone) — the same fold.
- P2b's mechanic: the `go/ast` read (the repo's idiom,
  `serve_context_test.go`/`srv_test.go`), no factoring of either serve —
  the allowance both zone entries carry is unused.
- `(*Checker).State` stays non-nil-safe (design §8): reached only through
  the server's pointer field.
- The lint's four findings were the pin files' own (5.1); one directive
  added, with its reason, for the pin's wildcard bind (G102) — the house
  style for a deliberate bind.
- The srv package's one SKIP is attributed (2.4): on-demand, pre-existing.
