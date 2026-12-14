# Proposal: fix-guards-complete-legible

<change type="fix-security" scope="storage, importfmt, server, offline, commands, srv, docs">Make the CodeQL redirect-check guards complete, rule on the six importer request-forgery alerts from CodeQL's Go library, and unify all shipped server TCP binds under an exported server.ListenTCP guard</change>

## Why

The owner's standing word is verbatim: **`Fix the open issues first`** — nothing the alpha's notes list as a follow-up ships unfixed. By A16, two closely related guard-completeness items share one class (**guards made complete and legible**) and batch into one proposal with one section per item, zero edits under `web/src` (A18: code review alone, no UI review owed):

1. **Item 1 — The CodeQL Eight (PR #1's one red check)**: After `fix-codeql-first-sweep`'s fix round (`e846629c`) cleared the two `internal/storage/fs.go` `go/path-injection` alerts, GitHub's live CodeQL run (`151182254579` on `8af15a9b`) reports **8 alerts**:
   - **2 Medium (`warning`) `go/bad-redirect-check`**: `internal/importfmt/safe.go` (`importfmt.safeRel`) and `internal/storage/storage.go` (`storage.ValidateKey`) — *"This is a check that this value, which flows into a redirect, has a leading slash, but not that it does not have '/' or '\\' in its second position."*
   - **6 Critical (`failure`, 9.1) `go/request-forgery`**: `internal/importfmt/archive.go` (`Location.openArchive`), `internal/importfmt/estimate.go` (`Location.headSize`, `Location.rangeGet`, `Location.rangeGetSuffix`), and `internal/importfmt/listing.go` (`Location.httpOpenOnce`, `Location.fetchPrefixCap`) — all guarded at runtime by `netguard.Guard` (`CheckHost`, resolve-check-dial-literal `DialContext`, `Proxy: nil`, same-host/no-downgrade/max-5 `CheckRedirect`), `guardedImportClient`, `acceptRemoteImport` scheme/userinfo validation, `importfmt.safeRel`, and `importfmt.underRoot`, pinned by `internal/netguard` and `TestRemoteImportSSRFDefaultDeny`.
2. **Item 2 — The Offline Scratch Listener's Bare Bind (plus Thin Server Bind; returned by `fix-test-mechanics-batch-4`)**: `(*offline.Scratch).Listen()` (`internal/offline/offline.go`) binds with a bare `net.Listen("tcp", cfg.Addr)` (`//nolint:noctx`, `fix-lint-context` R-LC-5 residue) and takes no `context.Context`, even though both callers (`tuiOffline` in `internal/commands/full/tui_offline.go` and `Report` in `internal/commands/full/report.go`) arm a cancellable signal context (`guard.ctx`). Likewise `cmd/testorama-srv/serve.go` (`serve`) still binds through raw `(*net.ListenConfig).Listen(ctx, "tcp", cfg.Addr)` — measured at tip `412eeea5` (`measure-srv-listen.log`): on an already-cancelled context it succeeds (`ln != nil, err == nil`) on `127.0.0.1:0` and returns `EADDRINUSE` instead of `context.Canceled` on an occupied loopback port.

## Owner-requirements table

| Ruling / Ask | Disposition |
|---|---|
| Owner's word: `Fix the open issues first` — nothing the alpha's notes list as a follow-up ships unfixed | Absorbed whole (closes the actionable CodeQL guard items and the returned batch-4 TCP bind items) |
| Class `GUARDS MADE COMPLETE AND LEGIBLE`: one proposal with a section per item; `design.md` <= 120 lines; cite code by symbol (A4) | Absorbed whole (`proposal.md` Items 1–3, `design.md` <= 120 lines, `tasks.md`) |
| Item 1(a): Read CodeQL's Go library (`github/codeql`) for `go/request-forgery` and `go/bad-redirect-check`; quote credited guard shapes with file paths; rule per site | Absorbed whole (§Item 1: library table with exact `github/codeql` paths & quoted predicates, per-site rulings) |
| Item 1(a)(i): Make the two `go/bad-redirect-check` guards complete (`//` and `/\` rejected explicitly), measure zero legitimate values change outcome, pin per site, mutant reverting to leading-slash-only reds | Absorbed whole (§Item 1, `design.md` R1 & M1a–M1b, measured on tip `412eeea5` in `measure-{storage,importfmt}.log`) |
| Item 1(a)(ii): For the six `go/request-forgery` sites, hoist existing guard ONLY if CodeQL credits an honest guard shape; otherwise prove with library text and rule between owner post-merge UI dismissal vs `query-filters` exclusion (naming cost) | Absorbed whole (§Item 1, `design.md` R2: library proves no honest barrier fits `netguard.Guard`; fake regex/name tricks and `query-filters` exclusion refused; owner post-merge UI dismissal kept for the 6 alerts; `DEVELOPMENT.md` updated 8 → 6) |
| Item 1(b): State exact live CodeQL measure target (0 vs 6 alerts) and why | Absorbed whole (**6 alerts**: both `go/bad-redirect-check` alerts GONE; exactly the 6 `go/request-forgery` alerts remain for owner post-merge UI dismissal) |
| Item 2: Export the TCP bind guard from `internal/server` (imported by `internal/commands/full`, `internal/offline`, `cmd/testorama-srv`; banned from `cmd/testo-client`); bind `(*offline.Scratch).Listen(ctx)` on callers' `guard.ctx`; take `cmd/testorama-srv/serve.go` if its shape allows (confirm `TestSrvClosureGuard`); extend `server-ops` delta (`MODIFIED`, base kept whole); pins + mutants red | Absorbed whole (§Item 2, `design.md` R3 & M2–M3, `specs/server-ops/spec.md`, confirmed against `TestSrvClosureGuard` & `TestThinNoHeavyDeps`) |
| Item 3: NOUGHT else (test-mechanics items and help strings are other changes') | Absorbed whole (§Item 3; non-server `examples/synthetic/audit/harness.go` also returned by name per A16) |
| Gates: `openspec validate --strict`, vocabulary, `./devtool typos`, A4, rooted `build-deltas.py` under logs dir (never committed), `--check --root` exit 0 & 0 lost words | Verified in `tasks.md` §0 and §3 |

---

## Item 1 — The CodeQL Eight (Measured Against `github/codeql`)

### 1.1 CodeQL Go library readings (exact files and credited guard shapes)

#### Query A — `go/bad-redirect-check`
Read verbatim from `github/codeql`:
- `go/ql/src/Security/CWE-601/BadRedirectCheck.ql`
- `go/ql/lib/semmle/go/StringOps.qll`
- `go/ql/src/Security/CWE-601/BadRedirectCheckGood.go`
- `go/ql/test/query-tests/Security/CWE-601/BadRedirectCheck/main.go`

Credited guard shapes (`BadRedirectCheck.ql`):
- Trigger: `checkForLeadingSlash(SsaWithFields v)` matches any `StringOps::HasPrefix` with `substr.getStringValue() = "/"` (`strings.HasPrefix(v, "/")`, `strings.Index(v, "/") == 0`, `v[0] == '/'`, or `v[:1] == "/"` in `StringOps.qll`, **regardless of polarity**).
- `isBadRedirectCheck(check, v)` holds iff `check = checkForLeadingSlash(v)` and `not (isCheckedForSecondSlash(v.similar()) and isCheckedForSecondBackslash(v.similar()))`.
- **`isCheckedForSecondSlash(SsaWithFields v)`** credits ANY of:
  1. `StringOps::HasPrefix` with `hp.getSubstring().getStringValue() = "//"` (e.g. `strings.HasPrefix(v, "//")`),
  2. `ElementReadNode` index `1` equality test against `"/"` (`v[1] == '/'` or `v[1] != '/'`),
  3. `isCleaned(v.getAUse())` (`path.Clean`).
- **`isCheckedForSecondBackslash(SsaWithFields v)`** credits ANY of:
  1. `StringOps::HasPrefix` with `hp.getSubstring().getStringValue() = "/\\"` (e.g. `strings.HasPrefix(v, "/\\")`),
  2. `ElementReadNode` index `1` equality test against `"\\"` (`v[1] == '\\'` or `v[1] != '\\'`),
  3. `urlPath(v.getAUse())` (value derives from `net/url.URL.Path`).
- Note that `strings.Contains(v, "\\")` is **not** credited by `isCheckedForSecondBackslash`, which is why both `importfmt.safeRel` (which already calls `path.Clean` and `strings.Contains(p, "\\")`) and `storage.ValidateKey` (which already calls `strings.Contains(key, "\\")`) were flagged once `*Server` struct-field taint smeared into `s.orgRoutes`. CodeQL's own passing test (`BadRedirectCheck/main.go`, `isValidRedir1`) pins `strings.HasPrefix(x, "//")` + `strings.HasPrefix(x, "/\\")`.

#### Query B — `go/request-forgery`
Read verbatim from `github/codeql`:
- `go/ql/src/Security/CWE-918/RequestForgery.ql`
- `go/ql/lib/semmle/go/security/RequestForgery.qll`
- `go/ql/lib/semmle/go/security/RequestForgeryCustomizations.qll`
- `go/ql/lib/semmle/go/security/UrlConcatenation.qll`
- `go/ql/lib/semmle/go/security/SafeUrlFlow.qll` & `SafeUrlFlowCustomizations.qll`
- `go/ql/lib/semmle/go/security/Sanitizers.qll`
- `go/ql/lib/semmle/go/dataflow/barrierguardutil/UrlCheck.qll`
- `go/ql/lib/semmle/go/dataflow/barrierguardutil/RedirectCheckBarrierGuard.qll`
- `go/ql/lib/semmle/go/dataflow/barrierguardutil/RegexpCheck.qll`
- `go/ql/lib/semmle/go/frameworks/stdlib/NetHttp.qll` & `Regexp.qll`
- `go/ql/lib/ext/net.http.model.yml`, `net.url.model.yml`, `net.model.yml`, `regexp.model.yml`

Sink (`NetHttp.qll` `ClientDo`, `RequestForgeryCustomizations.qll` `ClientRequestUrlAsSink`): `http.Client.Do(req)`'s URL is unconditionally a sink regardless of `http.Client.Transport` or `CheckRedirect`. All 6 alerts trace one source (`r.Body` in `Server.acceptRemoteImport` → `st.URL` → `importfmt.OpenLocation` / `importfmt.EstimateSource`, verified in `~/.tmp-ci/cql-triage-logs/analysis-go.sarif.json`).

Complete list of credited barriers/exclusions in `RequestForgery`:
1. **`HostnameSanitizer`** (`RequestForgeryCustomizations.qll`, `UrlConcatenation.qll` `hostnameSanitizingPrefixEdge`): prepending a constant string containing `?`, `#`, `<non-:/\> + /`, or leading `/` + `<non-/\>` so user input cannot control scheme or hostname. **Does not fit**: remote import fetches arbitrary caller-supplied public `http(s)` hosts, not a path under a fixed server host.
2. **`UrlCheckAsBarrierGuard` (`UrlCheckBarrier`)** (`RequestForgeryCustomizations.qll`, `UrlCheck.qll` `urlCheck`): equality comparison comparing the URL node or `url.Hostname()` against a **compile-time constant string** (`exists(eq.getAnOperand().getStringValue())`, `outcome = eq.getPolarity()`). **Does not fit**: requires a compile-time literal hostname (or `""`), so it cannot express `netguard.Guard`'s runtime DNS-resolution + CIDR IP deny-set + IPv4-in-IPv6 unmask + dial-by-literal defense over arbitrary public hosts.
3. **`SafeUrlFlow` exclusion** (`RequestForgery.ql`, `SafeUrlFlowCustomizations.qll` `StdlibSource`): excludes flows originating from `net/http.Request.Host` or `net/http.Request.URL`. **Does not fit**: the URL arrives in JSON `r.Body`.
4. **`DefaultSanitizer` (`SimpleTypeSanitizer`)** (`RequestForgeryCustomizations.qll`, `Sanitizers.qll`): `NumericType` or `BoolType`. **Does not fit**: URLs are strings / `*url.URL`.
5. **`ExternalRequestForgerySanitizer`** (`RequestForgeryCustomizations.qll`, `ExternalFlow.qll` `barrierNode(this, "request-forgery")`): zero stdlib/transport barrier models exist in `go/ql/lib/ext/net*.model.yml`. **Does not fit**.
6. **`RedirectCheckBarrierGuardAsBarrierGuard` (`RedirectCheckBarrier`)** (`RequestForgeryCustomizations.qll`, `RedirectCheckBarrierGuard.qll`): `redirectCheckGuard` matches any call returning `true` whose callee name is case-insensitively `isLocalUrl` / `local_url` / `isValidRedirect` / `valid_redir` (with optional `url`/`uri` suffix). **Refused**: semantically false naming hack — remote import explicitly *refuses* local/private URLs and is not a redirect check.
7. **`RegexpCheckAsBarrierGuard` (`RegexpCheckBarrier`)** (`RequestForgeryCustomizations.qll`, `RegexpCheck.qll`, `frameworks/stdlib/Regexp.qll`, `ext/regexp.model.yml`): any `RegexpMatchFunction` call on the expression (library comment verbatim: *"This is overapproximate: we do not attempt to reason about the correctness of the regexp."*). **Refused**: a regex cannot enforce DNS/CIDR/IPv6-embedding/rebinding/redirect SSRF defense; adding a syntax regex solely to trip CodeQL's overapproximation would silently blind `go/request-forgery` if `guardedImportClient` were ever dropped at a call site.

### 1.2 Per-site rulings & live measure target

- **Site 1 — `internal/storage/storage.go` (`storage.ValidateKey`, `go/bad-redirect-check`) — LEGIBLE BY COMPLETE CHECK**: Add `if strings.HasPrefix(key, "//") || strings.HasPrefix(key, "/\\")` returning `"storage: scheme-relative key %q"` after the NUL check and before `strings.Contains(key, "\\")` and `strings.HasPrefix(key, "/")`. Measured on tip `412eeea5` (`measure-storage.log`): legitimate keys such as `"p/demo/l/r1/raw/result-1.json"` and `"a/b.json"` have `'/'` at index 1 (`key[1] == '/'`), proving that a bare `key[1] == '/'` check would break valid keys, whereas prefix checks on `"//"` and `"/\\"` change **zero** legitimate outcomes while satisfying both `isCheckedForSecondSlash` and `isCheckedForSecondBackslash` on the unmodified SSA parameter `key`.
- **Site 2 — `internal/importfmt/safe.go` (`importfmt.safeRel`, `go/bad-redirect-check`) — LEGIBLE BY COMPLETE CHECK**: Add `if strings.HasPrefix(p, "//") || strings.HasPrefix(p, "/\\")` returning `fmt.Errorf("%w: %q: scheme-relative path", ErrUnsafePath, p)` right after the empty check (`if p == ""`) and before `strings.Contains(p, "\\")` (keeping existing control-byte and leading-slash checks unmoved). Because `//` carries no backslash, ordering the prefix check ahead of `strings.Contains(p, "\\")` makes both the `//` and `/\` branches reachable without changing any accept/reject outcome (measured on tip `412eeea5`, `measure-importfmt.log`: legitimate paths `""`, `"a"`, `"a/b.json"`, `"widgets/summary.json"` keep identical outcomes, `ErrUnsafePath` wrapping is preserved, and both `BadRedirectCheck.ql` predicates hold on SSA parameter `p`).
- **Sites 3–8 — `internal/importfmt/{archive,estimate,listing}.go` (`Location.openArchive`, `Location.headSize`, `Location.rangeGet`, `Location.rangeGetSuffix`, `Location.httpOpenOnce`, `Location.fetchPrefixCap`, 6 × `go/request-forgery`) — OWNER POST-MERGE UI DISMISSAL ROAD**: No honest CodeQL barrier models `netguard.Guard`. Refusing both dishonest sanitizer-tripping tricks (`RedirectCheckBarrier`/`RegexpCheckBarrier`) and a `query-filters` exclusion of `go/request-forgery` (cost: disabling `go/request-forgery` drops SSRF detection across every other outbound HTTP fetch in the repo — trackers, webhooks, notify, OIDC, future importers; refused unless the owner explicitly asks), the six alerts stay on the owner's post-merge UI dismissal list with the exact written reasons already carried in `fix-codeql-first-sweep/proposal.md`. Update `DEVELOPMENT.md` (`Security gates`) from **8** post-merge dismissals down to **6** (retiring the two cleared `go/bad-redirect-check` smears; `fix-codeql-first-sweep` task `6.2` is folded as superseded by the master at `fix-codeql-first-sweep`'s archive, not ticked).
- **Live measure target at end**: The PR's next CodeQL run MUST drop from **8 alerts to 6 alerts** — **0 `go/bad-redirect-check` warnings** (`internal/importfmt/safe.go` and `internal/storage/storage.go` both GONE) and **exactly the 6 Critical `go/request-forgery` alerts** in `internal/importfmt/` remaining for owner post-merge UI dismissal.

---

## Item 2 — Exported `server.ListenTCP` for Offline Scratch Listener & Thin Server

- **Lawful shared home (`internal/server`)**: Export `server.ListenTCP(ctx context.Context, addr string) (net.Listener, error)` in `internal/server/listen.go`. Before the non-blocking `select { case <-ctx.Done(): return nil, ctx.Err(); default: }` and `(*net.ListenConfig).Listen(ctx, "tcp", addr)`, it MUST fail closed on a `nil` context (`if ctx == nil { return nil, errors.New("server: nil context") }` — never panicking, never silently substituting `context.Background()`, never reaching `bind(2)`). Confirmed against the repo's closure laws:
  - `internal/commands/full/serve.go`, `internal/offline/offline.go`, and `cmd/testorama-srv/serve.go` **already import `internal/server`** (zero new package edges).
  - `cmd/testorama-srv/srv_test.go` (`TestSrvClosureGuard`) bans `internal/commands/full` and explicitly keeps `internal/server`.
  - `cmd/testo-client/thin_test.go` (`TestThinNoHeavyDeps`) bans `internal/server` (thin client dependency closure grows by 0 packages / 0 bytes).
- **Full server (`internal/commands/full/serve.go`)**: Replace the private `listenTCP` with `server.ListenTCP` at all three bind sites (plain HTTP `Serve`, `:80` redirect `Serve`, and `newTLSListener`) so one exported guard owns the law; update `serve_context_test.go` to pin zero direct `.Listen(` calls in `serve.go` and three `server.ListenTCP(ctx, ...)` calls.
- **Offline scratch listener (`internal/offline/offline.go` + callers)**:
  - Change `(*Scratch).Listen()` to `(*Scratch).Listen(ctx context.Context) (*Listener, error)` and bind via `server.ListenTCP(ctx, cfg.Addr)` BEFORE `server.New(...)` (retiring `//nolint:noctx` and preserving the bind-before-build stop invariant).
  - Pass `guard.ctx` from both production callers (`tuiOffline` in `internal/commands/full/tui_offline.go` and `Report` in `internal/commands/full/report.go`); pass `t.Context()` at the four existing test call sites (`internal/offline/{offline,export,rss}_test.go`).
- **Thin serverless binary (`cmd/testorama-srv/serve.go`)**: Shape fits cleanly — replace raw `listenCfg.Listen(ctx, "tcp", cfg.Addr)` with `server.ListenTCP(ctx, cfg.Addr)`. Declare `srvSignalContext` as a **function-valued** package var initialized at its declaration: `var srvSignalContext = func() (context.Context, context.CancelFunc) { return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) }` (matching `migrateDB`/`closeServer` in `internal/commands/full/serve.go`, never a bare `context.Context` var left `nil` until `main()` sets it and never an eager init-time call), so `serve(args)` stays free of a `ctx` parameter (zero `contextcheck` churn on its six `Shutdown(context.Background())` lines), direct `serve(args)` calls from tests never see a `nil` context, and `cmd/testorama-srv/srv_test.go` pins both default non-nil calls and cancelled-context refusal on free numeric and occupied loopback addresses without Docker/Postgres (restoring `srvSignalContext` via `t.Cleanup`).

---

## Item 3 — Nought Else (Returned / Out of Scope by Name, A16)

Nothing outside Items 1 and 2 enters this change:
- Test-mechanics follow-ups and CLI/help string edits belong to other changes.
- `examples/synthetic/audit/harness.go` (`freePort(ctx)`, on-demand audit harness outside the shipped server binaries) stays returned outside this change.
- `.github/codeql/codeql-config.yml` and `openspec/changes/fix-codeql-first-sweep/` are untouched (zone law).

## Impact

- **Spec deltas** (assembled by `~/.tmp-ci/guards-spec-logs/build-deltas.py`, `0` lost words, `MODIFIED` keeping every base word intact):
  - `server-ops` (`MODIFIED`: `A cancelled serve refuses every TCP listener bind`) — zero overlap with open changes (`fix-test-mechanics-batch-4` is archived).
  - `security` (`MODIFIED`: `Ref grammars hold under the standing attack table` and `Triaged baselines`).
- **Open delta overlap & superseding reconciliation (delta-drift rule)**:
  - **(a) First-sweep task `6.2` retirement fold**: This lane never edits `openspec/changes/fix-codeql-first-sweep/` (zone law). At `fix-codeql-first-sweep`'s archive, the master folds `openspec/changes/fix-codeql-first-sweep/tasks.md` task `6.2` (the two `go/bad-redirect-check` smears) as **superseded** by `fix-guards-complete-legible` (marked superseded, not ticked; leaving task `6.1`'s six `go/request-forgery` alerts as the sole unticked post-merge owner task).
  - **(b) Archive-time superseding reconciliation of `security :: Triaged baselines`**: Open change `fix-codeql-first-sweep` also modifies `security :: Ref grammars hold under the standing attack table` and `security :: Triaged baselines` (carrying its `eight` count and two-smear clauses). The `specs/security/spec.md` delta committed here is the **pre-archive form** derived against today's main spec (`TOTAL lost words: 0`). When `fix-guards-complete-legible` archives after `fix-codeql-first-sweep`, `security :: Ref grammars` re-derives cleanly with `0` lost words, while `~/.tmp-ci/guards-spec-logs/build-deltas.py --root` automatically enters its **superseding reconciliation mode** for `security :: Triaged baselines` — modifying the first sweep's `eight` count to `six` and retiring the two smear clauses with the reason (preserving 100% of all non-superseded words, never leaving `eight` and `only the six` side by side in the main spec).
- **No UI review owed (A18)**: `git diff <base>..<tip> -- web/src` is empty.
