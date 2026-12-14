# Proposal: fix-codeql-first-sweep

<change type="fix-security" scope="storage, server, importfmt, netguard, units, query, metrics, config, ci, docs">CodeQL first-sweep security fixes, visibility refactors, config, and triaged baselines</change>

## Why

The repository became public on 2026-12-13 and GitHub's `CodeQL` workflow (`security-extended`, go + javascript-typescript) ran for the first time on PR #1 (check-run `151123701930`), reporting **48 new alerts** (6 critical, 23 high, 19 medium; 29 `failure`, 19 `warning`; Go SARIF `2387215414` = 46 results, JS/TS SARIF `2387213862` = 46 results with 2 on the check-run).

Full source and unit-boundary triage on tip `c101c041` (annex `triage.md`, 48 rows, logs under `~/.tmp-ci/cql-triage-logs/`) classified all 48 alerts as **6 real**, **40 false positives**, and **2 not shipped**, and surfaced **2 adjacent real bugs** (`netguard.embeddedIPv4` Teredo RFC 4380 XOR omission; `units.ParseBytes` fractional IEEE-754 `MaxInt64` overflow). By A16, all Go fixes, CodeQL visibility refactors, CodeQL config, and baseline documentation batch into one change (`fix-codeql-first-sweep`) with **zero edits under `web/src`** (A18: code review alone, no UI review owed; the 12 additional `web/src` JS SARIF results belong to a separate lane).

## Owner-requirements table

| Ruling / Ask | Disposition |
|---|---|
| Spec-as-list with 48-row triage table as annex (`triage.md`); `design.md` <= 120 lines (rulings, acceptance, zone map); cite code by symbol | Absorbed whole (`proposal.md`, `design.md` <= 120 lines, `tasks.md`, `triage.md`) |
| (1) Fix the 6 real + 2 adjacent findings with pins and mutants: storage key grammar (`\`, `\x00`, Windows volume prefixes), JSON upload `uuid` sanitization, `FS.path` root containment (both branches, no root separator doubling), `parseListing` explicit http/https same-scheme allow, plugin dir symlink resolution under root, `netguard` blunt Teredo `2001::/32` refusal, `units.ParseBytes` bounds on both paths | Absorbed whole (§What Changes items 1–5; `design.md` §1–§2; `tasks.md` §§1–2) |
| (2) Make the 17 false positives legible via zero-cost visibility refactors (`parseOrder` switch, `serveUIShell404` escaping, `mergeDims` clone, `units.ParseBytes` integer bound, `FS.path` containment for `go/zipslip`, `ValidateOrgRouting` & `newOrgRouting` redirect guards) | Absorbed whole (§What Changes item 6; `design.md` §1–§2; `tasks.md` §3) |
| (3) `.github/codeql/codeql-config.yml` wired into `.github/workflows/security.yml` `Initialize CodeQL`: `paths-ignore` for `'openspec/**'`, `'internal/script/bench/**'`, and `'web/tests/**'` (32 non-shipped test/fixture/harness alerts, reason written); `query-filters` excluding `go/log-injection` with comment (structured loggers quote/escape both messages and attribute values; re-enable if raw-line logger introduced) | Absorbed whole (§What Changes item 7; `design.md` §1; `tasks.md` §4) |
| (4) Name the 8 UI dismissals for the owner (6 importer `go/request-forgery` citing `netguard.Guard`, `guardedImportClient`, `underRoot`; 2 `*Server` taint smears) as an unticked post-merge owner task (PR-only alerts cannot be dismissed before merge) | Absorbed whole (§Owner Post-Merge UI Dismissals; `tasks.md` §6 unticked) |
| (5) Zero lines under `web/src` (12 SPA SARIF results belong to a separate lane) | Absorbed whole (`design.md` §3 zone map; `git diff <base>..<tip> -- web/src` empty gate) |
| Deltas through rooted `~/.tmp-ci/cql-triage-logs/build-deltas.py` (`--check --root`, 0 lost words): `security` (4 requirements), `ingest` (SSRF guard), `plugins` (directory containment); behavioural scenarios true of the landed tree (A4) | Absorbed whole (`~/.tmp-ci/cql-triage-logs/build-deltas.py`, 6 `MODIFIED` requirements across 3 capabilities, 0 lost words) |
| Gates: `openspec validate --strict`, vocabulary, `./devtool typos`, A4 line counts | Verified in spec commit (`tasks.md` §0) and landing gate (`tasks.md` §5) |

## What Changes

1. **Storage jail & JSON upload result-id sanitization** (`internal/storage/storage.go`, `internal/storage/fs.go`, `internal/server/server.go` — fixes 2 real `go/path-injection` on shipped `windows/amd64` + clears 1 `go/zipslip` FP):
   - `storage.ValidateKey` rejects backslashes (`\`), NUL bytes (`\x00`), and Windows drive/volume prefixes (`filepath.VolumeName` and OS-independent ASCII `<letter>:` prefix check).
   - `storage.FS.path` wraps BOTH the `blobKeyHash` fanout branch and the generic branch in one post-join containment check strictly beneath `filepath.Clean(f.root)` (`filepath.Rel` and root-prefix check that does not double the separator when the cleaned root already ends in `filepath.Separator`, e.g. `/` or `C:\`).
   - `Server.decodeJSONResults` (single-object and array arms) passes `uuid` through `sanitizeUploadName` before appending `-result.json`, matching `decodeMultipart` and `decodeZip`.
2. **Importer listing URL scheme allowlist** (`internal/importfmt/listing.go` — fixes 1 real `go/incomplete-url-scheme-check`):
   - `importfmt.parseListing` replaces the `mailto:`/`javascript:` prefix denylist with an explicit allowlist: reject non-empty schemes outside `http`/`https`, and require `strings.EqualFold(resolved.Scheme, base.Scheme)` alongside `strings.EqualFold(resolved.Host, base.Host)`.
3. **Plugin registration directory symlink containment** (`internal/server/routes_plugin.go` — fixes 3 real `go/path-injection` in `LoadManifest` and `checkEntrypoint`):
   - `Server.validatePluginDir` resolves symlinks on both `rt.dir` and `dir` (`filepath.EvalSymlinks`), verifies that the resolved directory lies strictly inside the resolved plugin root (`filepath.Rel` and root-prefix check), and passes the reconstructed root-confined path to `plugin.LoadManifest` and `plugin.ValidateRegistrationDir`.
4. **Netguard blunt Teredo `2001::/32` refusal** (`internal/netguard/netguard.go` — fixes Adj-1):
   - Refuse the whole deprecated Teredo prefix (`"2001::/32"`) in `netguard.deny6` (`AllowPrivate` and `AllowHosts` still override `deny6`) and drop the Teredo branch from `netguard.embeddedIPv4`, closing RFC 4380 XOR-obfuscated client octets (`^b[12..15]`), raw trailing octets (`b[12..15]`), and private Teredo server IPv4 addresses (`b[4..7]`) alike.
5. **Byte-size parser upper bounds** (`internal/units/units.go` — fixes Adj-2 + clears 1 `go/incorrect-integer-conversion` FP):
   - `units.ParseBytes` checks `math.IsInf(total, 0) || total >= float64(math.MaxInt64)` on the fractional branch (closing the IEEE-754 `2^63` wrap to `math.MinInt64`) and adds explicit `n > math.MaxInt64` ahead of `n > uint64(math.MaxInt64/mul)` on the integer branch.
6. **CodeQL visibility refactors for remaining 15 false positives** (total 17 with `FS.path` and `units.ParseBytes`):
   - `query.parseOrder` (`internal/query/compile.go`): assign literal `"ASC"` / `"DESC"` constants in the direction switch (clears 6 `go/sql-injection` FPs).
   - `Server.serveUIShell404` (`internal/server/routes_ui.go`): escape `r.URL.Path` via stdlib `html.EscapeString` while keeping `htmlTextEsc` on the constant-message JSON payload in `<pre>` (clears 5 `go/reflected-xss` FPs).
   - `metrics.mergeDims` (`internal/metrics/parse.go`): allocate via `maps.Clone(base)` instead of `make(map[string]string, len(base)+len(overlay))` (clears 2 `go/allocation-size-overflow` FPs).
   - `config.ValidateOrgRouting` (`internal/config/config.go`) explicitly refuses `//` and `/\` prefixes, and `server.newOrgRouting` (`internal/server/middleware_orgurl.go`) refuses `\` prefixes and collapses extra leading `/` to one `/` (deliberate hardening on hand-built configs; clears 2 boot-config `go/bad-redirect-check` FPs).
7. **CodeQL config & baseline documentation** (`.github/codeql/codeql-config.yml`, `.github/workflows/security.yml`, `DEVELOPMENT.md` — clears 15 `go/log-injection` FPs + 2 not-shipped check-run alerts + 32 non-shipped `web/tests/**` SARIF results):
   - Wire `config-file: ./.github/codeql/codeql-config.yml` into `.github/workflows/security.yml`'s `Initialize CodeQL` step (keeping `queries: security-extended`).
   - `paths-ignore`: single-quoted `'openspec/**'`, `'internal/script/bench/**'`, `'web/tests/**'` (with comments stating each is non-shipped: archived evidence, benchmark fixture, SPA attack fixtures + local-only `serve-src.mjs` harness).
   - `query-filters`: exclude `go/log-injection` with comment stating structured `log/slog` handlers quote/escape both messages and attribute values, so forged log lines are impossible; re-enable if an unstructured raw-line logger is ever introduced.
   - Document the CodeQL config and the 8 owner post-merge UI dismissals in `DEVELOPMENT.md` (`Security gates`).

## Owner Post-Merge UI Dismissals (8 alerts, unticked owner task)

PR-only Code Scanning alerts cannot be dismissed before merge to `main`. After merge, the owner dismisses the following 8 alerts as **False positive** in GitHub Code Scanning UI with these exact reasons:

1. `go/request-forgery` (`internal/importfmt/archive.go`, `Location.openArchive`): `False positive: server-side remote imports validate http/https scheme and no userinfo in acceptRemoteImport, pre-check netguard.Guard.CheckHost, and execute every fetch through guardedImportClient (netguard.Guard.Transport with Proxy: nil, resolve-check-dial-literal DialContext, and same-host/no-downgrade/max-5 CheckRedirect) plus importfmt.underRoot; pinned by internal/netguard and TestRemoteImportSSRFDefaultDeny.`
2. `go/request-forgery` (`internal/importfmt/estimate.go`, `Location.headSize`): `False positive: guarded by netguard.Guard (CheckHost, DialContext, CheckRedirect), guardedImportClient, acceptRemoteImport scheme/userinfo validation, and importfmt.underRoot; CodeQL cannot model transport-level SSRF enforcement on http.Client.Transport; pinned by internal/netguard and TestRemoteImportSSRFDefaultDeny.`
3. `go/request-forgery` (`internal/importfmt/estimate.go`, `Location.rangeGet`): `False positive: guarded by netguard.Guard (CheckHost, DialContext, CheckRedirect), guardedImportClient, acceptRemoteImport scheme/userinfo validation, and importfmt.underRoot; CodeQL cannot model transport-level SSRF enforcement on http.Client.Transport; pinned by internal/netguard and TestRemoteImportSSRFDefaultDeny.`
4. `go/request-forgery` (`internal/importfmt/estimate.go`, `Location.rangeGetSuffix`): `False positive: guarded by netguard.Guard (CheckHost, DialContext, CheckRedirect), guardedImportClient, acceptRemoteImport scheme/userinfo validation, and importfmt.underRoot; CodeQL cannot model transport-level SSRF enforcement on http.Client.Transport; pinned by internal/netguard and TestRemoteImportSSRFDefaultDeny.`
5. `go/request-forgery` (`internal/importfmt/listing.go`, `Location.httpOpenOnce`): `False positive: guarded by netguard.Guard (CheckHost, DialContext, CheckRedirect), guardedImportClient, importfmt.safeRel, and importfmt.underRoot; CodeQL cannot model transport-level SSRF enforcement on http.Client.Transport; pinned by internal/netguard and TestRemoteImportSSRFDefaultDeny.`
6. `go/request-forgery` (`internal/importfmt/listing.go`, `Location.fetchPrefixCap`): `False positive: guarded by netguard.Guard (CheckHost, DialContext, CheckRedirect), guardedImportClient, acceptRemoteImport scheme/userinfo validation, and importfmt.underRoot; CodeQL cannot model transport-level SSRF enforcement on http.Client.Transport; pinned by internal/netguard and TestRemoteImportSSRFDefaultDeny.`
7. `go/bad-redirect-check` (`internal/storage/storage.go`, `storage.ValidateKey`): `False positive: not a redirect check — storage.ValidateKey rejects leading slashes on object-storage keys (called with constant "tus-staging" (tusStagingDir) from FS.StagingDir); the reported flow into middleware_orgurl Location headers is CodeQL *Server struct-field taint smearing from s.tus to s.orgRoutes.`
8. `go/bad-redirect-check` (`internal/importfmt/safe.go`, `importfmt.safeRel`): `False positive: not a redirect check — importfmt.safeRel rejects leading slashes on relative import paths; the reported flow into middleware_orgurl Location headers is CodeQL *Server struct-field taint smearing across offline server construction into s.orgRoutes.`

## Impact

- **Deltas** (assembled by `~/.tmp-ci/cql-triage-logs/build-deltas.py`, 0 lost words): `security` (4 `MODIFIED`: `Ref grammars hold under the standing attack table`, `Ingested content is untrusted`, `Hardened static analysis`, `Triaged baselines`), `ingest` (1 `MODIFIED`: `SSRF guard on server-side fetches`), `plugins` (1 `MODIFIED`: `Plugin core (manifest, lifecycle, version negotiation)`).
- **Open delta overlap (delta-drift rule)**: open change `fix-ci-gates-alpha` also modifies `security :: Ingested content is untrusted` (its `TorMarkdown` D11 paragraph and scenario). The anchors are disjoint (zero lost words today), and whichever change archives second MUST re-run its rooted `build-deltas.py --root` against the post-archive main spec and verify `--check --root` exits `0` with `TOTAL lost words: 0`.
- **Annex**: `triage.md` (48-row table, measurements, ranked list, and JS SARIF appendix).
- **No UI review (A18)**: `git diff <base>..<tip> -- web/src` is empty.
