# Tasks — fix-guards-complete-legible

Section 0 records the spec lane's library inspection, baseline measurements,
and spec gates on tip `412eeea5` (clone `~/.tmp-ci/guards-spec`, branch
`guards-spec`, logs `~/.tmp-ci/guards-spec-logs/`). Sections 1–3 open ONLY
after spec approval. Keep `git diff <base>..<tip> -- web/src` EMPTY (A18).

## 0. Measure, spec & spec gates (done on tip `412eeea5`)

- [x] 0.1 Read CodeQL's Go libraries verbatim from `github/codeql` for
      `go/bad-redirect-check` (`BadRedirectCheck.ql`, `StringOps.qll`,
      `BadRedirectCheckGood.go`, `BadRedirectCheck/main.go`) and
      `go/request-forgery` (`RequestForgery.ql`, `RequestForgery.qll`,
      `RequestForgeryCustomizations.qll`, `UrlConcatenation.qll`,
      `SafeUrlFlow.qll`, `SafeUrlFlowCustomizations.qll`, `Sanitizers.qll`,
      `UrlCheck.qll`, `RedirectCheckBarrierGuard.qll`, `RegexpCheck.qll`,
      `NetHttp.qll`, `Regexp.qll`, `ext/net*.model.yml`, `ext/regexp.model.yml`),
      and verified all 8 SARIF flows from `~/.tmp-ci/cql-triage-logs/analysis-go.sarif.json`.
- [x] 0.2 Measured baseline behaviour on tip `412eeea5`: legitimate and hostile
      inputs for `storage.ValidateKey` and `importfmt.safeRel`
      (`measure-{storage,importfmt}.log`), cancelled-context bare
      `(*net.ListenConfig).Listen` behaviour in `cmd/testorama-srv`
      (`measure-srv-listen.log`), and focused baselines across
      `internal/storage`, `internal/importfmt`, `internal/offline`,
      `internal/commands/full`, `cmd/testorama-srv`, and `cmd/testo-client`.
- [x] 0.3 Assembled all 3 `MODIFIED` deltas (`server-ops` x1, `security` x2)
      via `~/.tmp-ci/guards-spec-logs/build-deltas.py --root`, verified
      `build-deltas.py --check --root` exits `0` with `TOTAL lost words: 0`,
      and passed `openspec validate fix-guards-complete-legible --strict`,
      `bash scripts/check-vocabulary.sh`, `bash scripts/check-layout.sh`,
      `devtool typos`, and A4 design line-count check (`design.md` <= 120 lines).

## 1. Item 1 — Complete `go/bad-redirect-check` guards & update baseline

- [x] 1.1 `internal/storage/storage.go` (`storage.ValidateKey`): add explicit
      `if strings.HasPrefix(key, "//") || strings.HasPrefix(key, "/\\")`
      returning `"storage: scheme-relative key %q"` after the NUL check and
      before `strings.Contains(key, "\\")` and `strings.HasPrefix(key, "/")`.
      Pin scheme-relative refusal, single-slash/backslash refusal, and
      legitimate single-letter-segment keys (`p/...`, `a/b.json`, `tus-staging`)
      in `internal/storage/storage_test.go` (M1a).
- [x] 1.2 `internal/importfmt/safe.go` (`importfmt.safeRel`): add explicit
      `if strings.HasPrefix(p, "//") || strings.HasPrefix(p, "/\\")` returning
      `fmt.Errorf("%w: %q: scheme-relative path", ErrUnsafePath, p)` right
      after `if p == ""` and before `strings.Contains(p, "\\")` (keeping
      existing control-byte and leading-slash checks unmoved; `//` carries no
      backslash so both arms are reachable with zero accept/reject outcome
      change). Pin scheme-relative refusal (`ErrUnsafePath` + scheme-relative),
      single-slash/backslash refusal, and legitimate single-letter-segment
      paths (`""`, `a/b.json`, `widgets/summary.json`) in
      `internal/importfmt/adversarial_test.go` (M1b).
- [x] 1.3 `DEVELOPMENT.md` (`Security gates`): update the CodeQL post-merge UI
      dismissal baseline from 8 alerts down to the **6 `go/request-forgery`
      importer alerts** (retiring the 2 cleared `go/bad-redirect-check` smears
      and noting why `go/request-forgery` stays enabled in
      `.github/codeql/codeql-config.yml`).

## 2. Item 2 — Exported `server.ListenTCP` across full, offline & serverless binds

- [x] 2.1 `internal/server/listen.go` (new) & `internal/server/listen_test.go`
      (new): export `server.ListenTCP(ctx context.Context, addr string)
      (net.Listener, error)` with `if ctx == nil { return nil,
      errors.New("server: nil context") }` ahead of non-blocking `select` on
      `<-ctx.Done()` preceding `(*net.ListenConfig).Listen(ctx, "tcp", addr)`.
      Pin `nil`-context fail-closed refusal (no panic, no `context.Background()`
      substitution, no bind), cancelled-context refusal on free numeric,
      occupied loopback, and empty-host addresses, live bind, and guard
      ordering (M2a).
- [x] 2.2 `internal/commands/full/serve.go` & `serve_context_test.go`: replace
      the private `listenTCP` helper with `server.ListenTCP` across all three
      bind sites (plain `Serve`, `:80` redirect `Serve`, `newTLSListener`);
      update `serve_context_test.go` to pin zero direct `.Listen(` calls in
      `serve.go` and three `server.ListenTCP(ctx, ...)` calls (M2a).
- [x] 2.3 `internal/offline/offline.go`, `internal/commands/full/tui_offline.go`,
      `internal/commands/full/report.go`, and `internal/offline/{offline,export,rss}_test.go`:
      change `(*Scratch).Listen` to `Listen(ctx context.Context) (*Listener,
      error)` using `server.ListenTCP(ctx, cfg.Addr)` before `server.New`
      (removing `//nolint:noctx`); update `tuiOffline` and `Report` to pass
      `guard.ctx` and existing offline tests to pass `t.Context()`. Pin
      cancelled-context refusal on `(*Scratch).Listen`, zero bare `.Listen(`
      in `offline.go`, and `guard.ctx` wiring at both callers (M2b).
- [x] 2.4 `cmd/testorama-srv/serve.go` & `cmd/testorama-srv/srv_test.go`:
      bind via `server.ListenTCP(ctx, cfg.Addr)` and declare function-valued
      `var srvSignalContext = func() (context.Context, context.CancelFunc) {
      return signal.NotifyContext(context.Background(), os.Interrupt,
      syscall.SIGTERM) }` at declaration (tests overriding it restore via
      `t.Cleanup`). Pin direct `serve(args)` call without setup (uses its
      non-nil default, never sees `nil` `ctx`), cancelled-context refusal on
      free numeric and occupied loopback addresses, zero direct `.Listen(` in
      `cmd/testorama-srv/serve.go`, and confirm `TestSrvClosureGuard` and
      `TestThinNoHeavyDeps` remain green (M3).

## 3. Proofs, mutants, gates & live CodeQL measure

- [x] 3.1 Run focused Go tests (`dev test`) across `internal/storage`,
      `internal/importfmt`, `internal/server`, `internal/commands/full`,
      `internal/offline`, `cmd/testorama-srv`, and `cmd/testo-client`, and
      prove mutants M1a, M1b, M2a, M2b, and M3 red in scratch replays (restored
      byte-exact).
- [ ] 3.2 Run landing gates: `git diff <base>..<tip> -- web/src` empty (A18);
      `python3 ~/.tmp-ci/guards-spec-logs/build-deltas.py --check --root <clone>`
      exits `0` (`TOTAL lost words: 0` on the pre-archive form committed here);
      archive-reconciliation contract against open `fix-codeql-first-sweep`:
      (a) at `fix-codeql-first-sweep`'s archive, the master folds
      `openspec/changes/fix-codeql-first-sweep/tasks.md` task `6.2` (the two
      `go/bad-redirect-check` smears) as **superseded** by
      `fix-guards-complete-legible` (marked superseded, not ticked; this lane
      never touches `openspec/changes/fix-codeql-first-sweep/`); and (b) when
      `fix-guards-complete-legible` archives after `fix-codeql-first-sweep`,
      re-run `python3 ~/.tmp-ci/guards-spec-logs/build-deltas.py --root <clone>`
      so `security :: Ref grammars` re-derives with `0` lost words and
      `security :: Triaged baselines` runs its built-in **superseding
      reconciliation** (editing `fix-codeql-first-sweep`'s `eight` count to
      `six` and retiring its two smear clauses with the reason, never leaving
      contradictory `eight` and `only the six` clauses side by side, with `0`
      unexpected lost words), then verify `--check --root` exits `0`;
      `openspec validate fix-guards-complete-legible --strict`;
      `bash scripts/check-vocabulary.sh`; `bash scripts/check-layout.sh`;
      `devtool typos`; `dev lint` (once at end, confirming zero `noctx` or
      `contextcheck` findings and retired `//nolint:noctx`).
- [ ] 3.3 **Live CodeQL measure after push to PR head**: verify the PR's next
      CodeQL check run reports **6 alerts** (down from 8) — both
      `go/bad-redirect-check` warnings (`internal/importfmt/safe.go` and
      `internal/storage/storage.go`) GONE, and exactly the 6 Critical
      `go/request-forgery` alerts in `internal/importfmt/` remaining for owner
      post-merge UI dismissal.
