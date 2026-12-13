# CodeQL First-Sweep Triage — 2026-12-13

- **Scope**: GitHub PR #1 check-run `151123701930` (`CodeQL`, `security-extended`, commit `bc464201f1f59eef777d2975a8ac4939e87315ff`, base branch tip `c101c041cdd6138f4aced9ca64afb0482b1464dc`)
- **Analyses inspected**:
  - Go SARIF (`repos/burgdev/testorama/code-scanning/analyses/2387215414`): 46 results (all 46 in check-run annotations)
  - JS/TS SARIF (`repos/burgdev/testorama/code-scanning/analyses/2387213862`): 46 results (2 in check-run annotations; 44 additional `web/` results noted in Appendix)
- **Check-run totals**: 48 alerts (6 critical, 23 high, 19 medium; 29 `failure`, 19 `warning`)
- **Review tier**: GLM-5.4 pre-review under owner fallback ruling (A19) pending Claude reset
- **Evidence logs**: `~/.tmp-ci/cql-triage-logs/` (`annotations.json`, `analysis-go.sarif.json`, `analysis-js.sarif.json`, `test-*.log`, `triage-measurements.log`, `triage-measurements-server.log`)

## Summary Counts

| Verdict | Count | Breakdown |
|---|---:|---|
| **REAL** | **6** | 2 storage `go/path-injection` (Windows backslash escape via unsanitized `decodeJSONResults` `uuid` + `ValidateKey`), 1 `go/incomplete-url-scheme-check` (authority-bearing `data://`/`vbscript://` in `parseListing`, Low impact), 3 plugin `go/path-injection` (symlink dir inside plugin root bypasses `validatePluginDir`, Low impact, admin-only + symlink precondition) |
| **FALSE POSITIVE** | **40** | 6 `go/request-forgery` (`netguard.Guard`), 6 `go/sql-injection` (`parseOrder` allowlist), 5 `go/reflected-xss` (`htmlTextEsc` in text nodes), 2 `go/allocation-size-overflow` (`mergeDims` on upload-capped JSON), 1 `go/incorrect-integer-conversion` (`units.ParseBytes` integer path guarded by `MaxInt64/mul`), 1 `go/zipslip` (`sanitizeUploadName` + `ValidateKey`), 4 `go/bad-redirect-check` (2 boot config + 2 `*Server` taint smear), 15 `go/log-injection` (structured `log/slog` quoting) |
| **NOT SHIPPED** | **2** | `internal/script/bench/reference.js:58` (benchmark fixture; also FP — .NET trace regex, not URL), `openspec/changes/archive/2026-11-11-redo-docs/evidence/sweep/audit.mjs:78` (archived Playwright sweep script) |
| **Total (check-run)** | **48** | Matches `annotations.tsv` 1:1 |

**Adjacent real bugs discovered during boundary verification (not on the exact CodeQL alert lines, folded into the same batch)**:
- **Adj-1 — `internal/netguard/netguard.go` (`deny6` / `embeddedIPv4`, Teredo `2001::/32`)**: Under RFC 4380 §4, `2001::/32` embeds both un-inverted server IPv4 (`b[4..7]`) and XOR-inverted client IPv4 (`^b[12..15]`); `CheckIP` passes RFC 4380 XOR loopback (`80ff:fffe`), metadata (`5601:5601`), and private Teredo server IPv4 (`2001:0000:7f00:0001:...`). Ruled blunt refusal of `"2001::/32"` in `deny6` (dropping Teredo from `embeddedIPv4`).
- **Adj-2 — `internal/units/units.go` (`ParseBytes`, fractional path)**: `total > float64(math.MaxInt64)` misses that IEEE-754 `float64(math.MaxInt64)` rounds up to `2^63` (`9223372036854775808.0`), so `ParseBytes("9223372036854775296.5b")`, `ParseBytes("9223372036854775807.5b")`, and `ParseBytes("8388607.999999999999999tb")` return `val = -9223372036854775808` (`math.MinInt64`), `err = nil` (CLI flags only).

---

## 48-Row Triage Table

| # | Level (Sec-Sev) | Rule ID | Site & Symbol | Class | Verdict | Least Fix (if Real) / Least Road (if FP / Not Shipped) |
|---:|---|---|---|---|---|---|
| 1 | failure (7.8) | `js/regex/missing-regexp-anchor` | `internal/script/bench/reference.js:58` (`EXCLUDES`) | Regex / URL check | **NOT SHIPPED** (also FP: `/Microsoft\.NET\/Framework/` matches .NET stack frames, not URLs; read only by bench/tests, never bundled in `web/` or served) | **CodeQL config**: add `internal/script/bench/**` to `paths-ignore` in `.github/codeql/codeql-config.yml` (cost: benchmark JS fixtures not scanned). |
| 2 | failure (7.0) | `js/insecure-temporary-file` | `openspec/changes/archive/2026-11-11-redo-docs/evidence/sweep/audit.mjs:78` | Temp file | **NOT SHIPPED** (archived Nov 2026 Playwright sweep script under `openspec/changes/archive/`) | **CodeQL config**: add `openspec/**` to `paths-ignore` in `.github/codeql/codeql-config.yml` (cost: archived/dev evidence scripts not scanned). |
| 3 | failure (7.5) | `go/path-injection` | `internal/plugin/host.go:423` (`checkEntrypoint` `os.Lstat`) | Path injection (plugin host) | **REAL (Low — admin-only + symlink precondition)**: lexical `..`/abs/sibling blocked by `validatePluginDir` (`filepath.Rel`), but a symlink dir inside `rt.dir` pointing outside returned `err=<nil>` and reached `os.Lstat` outside root | **Fix**: in `Server.validatePluginDir`, resolve `filepath.EvalSymlinks` on both `root` and `dir`, verify `filepath.Rel(realRoot, realDir)` + `strings.HasPrefix(safeDir, realRoot+sep)`, pass reconstructed `safeDir` to `LoadManifest`/`ValidateRegistrationDir`. **Pin**: test symlinked plugin dir outside root refused. **Mutant**: drop `EvalSymlinks` -> test reds. |
| 4 | failure (7.5) | `go/path-injection` | `internal/plugin/host.go:435` (`checkEntrypoint` `os.ReadFile`) | Path injection (plugin host) | **REAL (Low — same root cause as #3)**: symlink dir inside `rt.dir` pointing outside lets `os.ReadFile` read pinned entrypoint outside plugin root | Same fix, pin, and mutant as #3 (shared `validatePluginDir` boundary; reconstructed `safeDir` also clears CodeQL taint). |
| 5 | failure (7.5) | `go/path-injection` | `internal/plugin/manifest.go:169` (`LoadManifest` `os.ReadFile`) | Path injection (plugin host) | **REAL (Low — same root cause as #3)**: symlink dir inside `rt.dir` pointing outside lets `LoadManifest` read `plugin.yaml` outside plugin root (`err=<nil>` measured) | Same fix, pin, and mutant as #3. |
| 6 | failure (8.8) | `go/sql-injection` | `internal/query/requirements.go:286` (`Service.ListRequirements`) | SQL injection | **FALSE POSITIVE**: guarded by `parseOrder` (`compile.go`, `dir` switch `ASC`/`DESC` + static `reqBoundary.resolve()` column map) and `?` bind params; CodeQL keeps `dir` tainted because `case "ASC", "DESC":` does not assign a string literal | **Refactor (make guard visible)**: in `internal/query/compile.go` (`parseOrder`), split `case "ASC", "": dir = "ASC"` and `case "DESC": dir = "DESC"`. Clears #6–#11 together with zero suppressions. |
| 7 | failure (8.8) | `go/sql-injection` | `internal/query/service.go:454` (`Service.pageTestRuns`) | SQL injection | **FALSE POSITIVE**: same `parseOrder` (`resolveTestRun` static column map + `ASC`/`DESC` switch + `?` binds) | Same 2-line `parseOrder` literal-assignment refactor as #6. |
| 8 | failure (8.8) | `go/sql-injection` | `internal/query/service.go:1096` (`Service.ListResults`) | SQL injection | **FALSE POSITIVE**: same `parseOrder` (`resolveResult` static column map + `ASC`/`DESC` switch + `?` binds) | Same 2-line `parseOrder` literal-assignment refactor as #6. |
| 9 | failure (8.8) | `go/sql-injection` | `internal/query/service.go:1325` (`Service.listCases`) | SQL injection | **FALSE POSITIVE**: same `parseOrder` (`resolveCase` static column map + `ASC`/`DESC` switch + `?` binds) | Same 2-line `parseOrder` literal-assignment refactor as #6. |
| 10 | failure (8.8) | `go/sql-injection` | `internal/query/service.go:1645` (`Service.ListCaseHistory`) | SQL injection | **FALSE POSITIVE**: same `parseOrder` (`resolveResult` static column map + `ASC`/`DESC` switch + `?` binds) | Same 2-line `parseOrder` literal-assignment refactor as #6. |
| 11 | failure (8.8) | `go/sql-injection` | `internal/query/service.go:3278` (`Service.WriteTestRunsCSV`) | SQL injection | **FALSE POSITIVE**: same `parseOrder` (`resolveTestRun` static column map + `ASC`/`DESC` switch + `?` binds) | Same 2-line `parseOrder` literal-assignment refactor as #6. |
| 12 | failure (7.8) | `go/reflected-xss` | `internal/server/middleware_compress.go:185` (`compressWriter.Write`) | Reflected XSS | **FALSE POSITIVE**: dispatch wrapper for `routes_ui.go:413 -> 425` (`serveUIShell404`), which escapes `r.URL.Path` via `htmlTextEsc` (`&`, `<`, `>`) into `<code>%s</code>` under `uiBaseCSP` + `nosniff`; CodeQL does not recognize custom `strings.NewReplacer` `htmlTextEsc` | **Refactor (make guard visible)**: in `internal/server/routes_ui.go` (`serveUIShell404`), replace `htmlTextEsc.Replace(r.URL.Path)` with `html.EscapeString(r.URL.Path)` (keep `htmlTextEsc` on constant-message JSON `payload` in `<pre>`). Clears #12, #13, #14, #16, #17 in 1 line. |
| 13 | failure (7.8) | `go/reflected-xss` | `internal/server/middleware_compress.go:206` (`compressWriter.Write`) | Reflected XSS | **FALSE POSITIVE**: buffered-threshold write path of same `routes_ui.go:413 -> 425` flow | Same 1-line `html.EscapeString(r.URL.Path)` refactor in `serveUIShell404` as #12. |
| 14 | failure (7.8) | `go/reflected-xss` | `internal/server/routes_ui.go:425` (`Server.serveUIShell404`) | Reflected XSS | **FALSE POSITIVE**: `r.URL.Path` passes `htmlTextEsc` into `<code>` text node (`TestUIShell404Page` passes); `message` callers are compile-time constants (`routes_ui.go:81,106`) | Same 1-line `html.EscapeString(r.URL.Path)` refactor as #12. |
| 15 | failure (7.5) | `go/zipslip` | `internal/server/server.go:1087` (`Server.decodeZip`) | Archive extraction | **FALSE POSITIVE**: `sanitizeUploadName(f.Name)` (`uploadutil.go`) converts `\`->`/`, cleans, strips leading `/`, drops `.`/`..` (`"../../escape.txt"` -> `"escape.txt"` measured), never writes directly to disk, then `storage.ValidateKey` re-validates; CodeQL cannot model `sanitizeUploadName` | **Resolved by #18/#19 fix**: adding the post-join `filepath.Rel` + `strings.HasPrefix(dst, cleanRoot+sep)` containment guard in `storage.FS.path` makes the jail barrier visible to CodeQL for both `go/zipslip` and `go/path-injection`. |
| 16 | failure (7.8) | `go/reflected-xss` | `internal/server/tus.go:520` (`locationWriter.Write`) | Reflected XSS | **FALSE POSITIVE**: `http.ResponseWriter.Write` wrapper reached by CodeQL virtual dispatch from `routes_ui.go:413 -> 425` | Same 1-line `html.EscapeString(r.URL.Path)` refactor in `serveUIShell404` as #12. |
| 17 | failure (7.8) | `go/reflected-xss` | `internal/server/versioning.go:218` (`shapingWriter.Write`) | Reflected XSS | **FALSE POSITIVE**: `http.ResponseWriter.Write` wrapper reached by CodeQL virtual dispatch from `routes_ui.go:413 -> 425` | Same 1-line `html.EscapeString(r.URL.Path)` refactor in `serveUIShell404` as #12. |
| 18 | failure (7.5) | `go/path-injection` | `internal/storage/fs.go:192` (`FS.Put` `os.Rename`) | Path injection (storage jail) | **REAL (High — Windows-shipped binary `testorama_windows_amd64.exe` + live Linux HTTP 500s / separator divergence)**: `storage.ValidateKey` accepts `\`, `\x00`, and Windows drive prefixes (`err=<nil>`); over live HTTP today `ingest.sanitizeName` already returns 400 `bad-filename` to leading `..\..\escape`/`../../escape`, while `decodeJSONResults` leaves `a/b/../../c` (HTTP 500 at `ValidateKey`), `a\u0000b` (HTTP 500 at `os.Rename`: `invalid argument`), and `a\..\b`/`dir\file` (HTTP 200 literal `\` on Linux, separator divergence on Windows); direct `FS` callers break out of `f.root` on Windows at `os.Rename` — by construction from the key grammar and Windows path rules, not by reproduction (no Windows run on this box): `filepath.Join`/`Clean` collapse backslash traversal (`ValidateKey` splits on `/` only) | **Fix**: (1) reject `\`, `\x00`, and Windows drive/volume prefixes in `storage.ValidateKey`; (2) wrap BOTH `blobKeyHash` fanout and generic branches in `storage.FS.path` with one post-join root-containment check (`filepath.Rel` + non-doubling root-prefix check); (3) run `sanitizeUploadName(name)` in `Server.decodeJSONResults` (single & array). **Pin**: M1 & M2. |
| 19 | failure (7.5) | `go/path-injection` | `internal/storage/fs.go:239` (`FS.stage` `os.MkdirAll`) | Path injection (storage jail) | **REAL (High — same root cause as #18)**: `os.MkdirAll(filepath.Dir(dst), 0o750)` creates directories outside `f.root` on shipped `windows/amd64` when backslash traversal passes `ValidateKey` — by construction from the key grammar and Windows path rules, not by reproduction (no Windows run on this box) — and shares the live Linux 500s (`a/b/../../c`, `a\u0000b`) and `a\..\b` / `dir\file` separator divergence | Same 3-part fix, pins, and mutants as #18 (M1 & M2). |
| 20 | failure (8.1) | `go/incorrect-integer-conversion` | `internal/units/units.go:80` (`ParseBytes`) | Integer conversion | **FALSE POSITIVE (at line 80; adjacent REAL bug at lines 73–75)**: line 77 (`n > uint64(math.MaxInt64/int64(mul))`) bounds `n <= math.MaxInt64` (`"9223372036854775808b"` & `MaxUint64` both refused with overflow error). CodeQL misses the bound across division. *(Adjacent real bug: fractional branch `total > float64(math.MaxInt64)` wraps `"9223372036854775296.5b"` / `"9223372036854775807.5b"` to `-9223372036854775808`, `err=nil`.)* | **Refactor + adjacent fix**: add `n > math.MaxInt64 \|\| n > uint64(math.MaxInt64/mul)` at line 77 (clears CodeQL alert) AND change line 73 to `math.IsInf(total, 0) \|\| total >= float64(math.MaxInt64)` (fixes Adj-2). **Pin**: M6. |
| 21 | failure (9.1) | `go/request-forgery` | `internal/importfmt/archive.go:51` (`Location.openArchive`) | SSRF (importer) | **FALSE POSITIVE**: all server callers (`routes_remoteimport.go`, `routes_schedules.go`) enforce `http`/`https`, reject `u.User`, pre-check `netguard.Guard.CheckHost`, and inject `guardedImportClient` (`netguard.Guard.Transport` with `Proxy: nil` + `DialContext` resolve-check-dial-literal + `CheckRedirect` same-host/no-downgrade/max-5) plus `importfmt.underRoot`; CodeQL cannot model `netguard` through `http.Client.Transport`. *(Adjacent real bug Adj-1 in `netguard` Teredo `2001::/32` noted separately.)* | **GitHub UI dismissal (`false positive`)** citing `netguard.Guard` (`CheckHost`, `DialContext`, `CheckRedirect`) + `guardedImportClient` + `underRoot` (pinned by `internal/netguard` and `TestRemoteImportSSRFDefaultDeny`). Do NOT exclude `go/request-forgery` globally or `internal/importfmt/**` path-wide (would hide real bugs like #27). |
| 22 | failure (9.1) | `go/request-forgery` | `internal/importfmt/estimate.go:765` (`Location.headSize`) | SSRF (importer) | **FALSE POSITIVE**: same `guardedImportClient` (`netguard.Guard`) + `acceptRemoteImport` + `underRoot` | Same GitHub UI dismissal (`false positive`) as #21. |
| 23 | failure (9.1) | `go/request-forgery` | `internal/importfmt/estimate.go:794` (`Location.rangeGet`) | SSRF (importer) | **FALSE POSITIVE**: same `guardedImportClient` (`netguard.Guard`) + `acceptRemoteImport` + `underRoot` | Same GitHub UI dismissal (`false positive`) as #21. |
| 24 | failure (9.1) | `go/request-forgery` | `internal/importfmt/estimate.go:825` (`Location.rangeGetSuffix`) | SSRF (importer) | **FALSE POSITIVE**: same `guardedImportClient` (`netguard.Guard`) + `acceptRemoteImport` + `underRoot` | Same GitHub UI dismissal (`false positive`) as #21. |
| 25 | failure (9.1) | `go/request-forgery` | `internal/importfmt/listing.go:113` (`Location.httpOpenOnce`) | SSRF (importer) | **FALSE POSITIVE**: same `guardedImportClient` (`netguard.Guard`) + `safeRel` + `underRoot` | Same GitHub UI dismissal (`false positive`) as #21. |
| 26 | failure (9.1) | `go/request-forgery` | `internal/importfmt/listing.go:158` (`Location.fetchPrefixCap`) | SSRF (importer) | **FALSE POSITIVE**: same `guardedImportClient` (`netguard.Guard`) + `acceptRemoteImport` + `underRoot` | Same GitHub UI dismissal (`false positive`) as #21. |
| 27 | failure (7.8) | `go/incomplete-url-scheme-check` | `internal/importfmt/listing.go:351` (`parseListing`) | Incomplete URL scheme check | **REAL (Low — parser scheme bug, non-XSS)**: opaque `data:`/`vbscript:` are dropped by `resolved.Host != base.Host`, but authority-bearing `data://example.test/dir/child-data.json`, `vbscript://example.test/dir/child-vbs.json`, `JAVASCRIPT://example.test/dir/child-js.json`, and `https://...` on `http://` base are **accepted** (`ok=true, count=1` measured); bounded to bogus listing filenames re-fetched over `l.URL`'s original `http(s)` scheme | **Fix**: remove the `mailto:`/`javascript:` denylist at `listing.go:351`; after `url.Parse` and `base.ResolveReference`, require `(ref.Scheme == "" || strings.EqualFold(ref.Scheme, "http") || strings.EqualFold(ref.Scheme, "https")) && strings.EqualFold(resolved.Scheme, base.Scheme) && strings.EqualFold(resolved.Host, base.Host)`. **Pin**: `parseListing` drops opaque and authority-bearing `data:`, `vbscript:`, `JAVASCRIPT:`, and cross-scheme `https:` anchors on `http:` base while keeping `http:` and relative links. **Mutant**: drop `resolved.Scheme` check -> test reds. |
| 28 | failure (8.1) | `go/allocation-size-overflow` | `internal/metrics/parse.go:493` (`mergeDims`, `len(base)`) | Allocation size overflow | **FALSE POSITIVE**: `base` and `overlay` are already-allocated `map[string]string` decoded from upload-size-capped JSON (`MaxFileBytes`), so `len(base)+len(overlay) << math.MaxInt` cannot overflow; CodeQL flags arithmetic `+` in `make` | **Refactor (make guard visible)**: in `internal/metrics/parse.go` (`mergeDims`), clone `base` via `maps.Clone` (or `make(map[string]string, max(len(base), len(overlay)))`) so no `+` reaches `make`. Clears #28 and #29 cleanly. |
| 29 | failure (8.1) | `go/allocation-size-overflow` | `internal/metrics/parse.go:493` (`mergeDims`, `len(overlay)`) | Allocation size overflow | **FALSE POSITIVE**: second operand (`len(overlay)`) of the same `make(map[string]string, len(base)+len(overlay))` expression | Same 1-line `mergeDims` refactor as #28. |
| 30 | warning (6.1) | `go/log-injection` | `internal/auth/middleware.go:298` (`Middleware.Wrap`) | Log injection | **FALSE POSITIVE**: structured `log/slog` call with constant message and attribute `"project", boundedHeader(project)`; both shipped handlers (`slog.NewJSONHandler`, `prettyHandler`/`slog.NewTextHandler` in `internal/commands/logging.go`) quote/escape `\n`, `\r`, `\x1b` (`lines=1` measured) | **CodeQL config**: exclude `go/log-injection` in `.github/codeql/codeql-config.yml` (cost named: future unstructured `log.Printf` or non-constant `slog` message would not be caught by CodeQL; pair with `.semgrep/` check forbidding `log.Printf`/non-literal `slog` msg if desired). Clears #30–#34, #36–#43, #45, #47 (all 15). |
| 31 | warning (6.1) | `go/log-injection` | `internal/auth/middleware.go:622` (`Middleware.checkProject`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"project", boundedHeader(pid)` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 32 | warning (6.1) | `go/log-injection` | `internal/triage/service.go:1318` (`Service.BulkSuggestions`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"id", id` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 33 | warning (6.1) | `go/log-injection` | `internal/triage/policy.go:290` (`Service.EffectiveResolutionPolicy`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"defect", defectID` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 34 | warning (6.1) | `go/log-injection` | `internal/triage/defects.go:994` (`Service.BulkDefects`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"id", id` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 35 | warning (6.1) | `go/bad-redirect-check` | `internal/storage/storage.go:72` (`ValidateKey`) | Open redirect check | **FALSE POSITIVE**: not a redirect check at all — `ValidateKey("tus-staging")` rejects leading `/` (`StagingDir("tus-staging")` via `tusStagingDir` -> `s.tus`), and CodeQL smeared taint across `*Server` fields into `s.orgRoutes` (`middleware_orgurl.go:372,437`) | **GitHub UI dismissal (`false positive`)** citing `*Server` struct-field taint smearing from `storage.ValidateKey` (which rejects leading `/`, never validates redirects). |
| 36 | warning (6.1) | `go/log-injection` | `internal/auth/middleware.go:694` (`Middleware.checkProject` KindSuggest) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"project", boundedHeader(pid)` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 37 | warning (6.1) | `go/log-injection` | `internal/auth/oidc_rs.go:811` (`oidcRS.keyFor`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"kid", kid` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 38 | warning (6.1) | `go/log-injection` | `internal/auth/origin_gate.go:82` (`OriginGate.Wrap`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attributes `"host", boundedHeader(r.Host), "path", r.URL.Path` (`lines=1` measured with `\n`/`\r`/`\x1b` in both handlers) | Same `go/log-injection` CodeQL config exclusion as #30. |
| 39 | warning (6.1) | `go/log-injection` | `internal/auth/origin_gate.go:90` (`OriginGate.Wrap`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attributes `"host", "path"` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 40 | warning (6.1) | `go/log-injection` | `internal/auth/origin_gate.go:102` (`OriginGate.Wrap`, `origin` arg) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"origin", boundedHeader(origin)` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 41 | warning (6.1) | `go/log-injection` | `internal/auth/origin_gate.go:102` (`OriginGate.Wrap`, `path` arg) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"path", r.URL.Path` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 42 | warning (6.1) | `go/log-injection` | `internal/server/routes_reports.go:916` (`Server.serveAttachmentRow`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"ref", id` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 43 | warning (6.1) | `go/log-injection` | `internal/server/routes_mcp.go:194` (`Server.mcpAuthorize`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attributes `"principal", principal.Name, "ip", s.clientIP(r)` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 44 | warning (6.1) | `go/bad-redirect-check` | `internal/server/middleware_orgurl.go:109` (`newOrgRouting`) | Open redirect check | **FALSE POSITIVE**: normalizes operator boot config `Config.OrgPathPrefix` (already validated by `ValidateOrgRouting` to `/<dns-label>`), never HTTP request input; `orgURL`/`canonicalProjectURL` emit `/<prefix>/<slug>...` or `/projects/...` | **Refactor (make guard visible + harden hand-built configs)**: in `newOrgRouting`, strip all leading `/` (`strings.TrimLeft(rt.prefix, "/")`) before prepending one `/` and reject `\` in `rt.prefix` (so even hand-built `orgRouting` cannot hold `//` or `/\`). |
| 45 | warning (6.1) | `go/log-injection` | `internal/auth/users.go:510` (`UserStore.UserByEmail`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"email", canonicalEmail(email)` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 46 | warning (6.1) | `go/bad-redirect-check` | `internal/config/config.go:1079` (`ValidateOrgRouting`) | Open redirect check | **FALSE POSITIVE**: validates boot-time `TESTORAMA_ORG_PATH_PREFIX` (not HTTP input) AND `!isDNSLabel(prefix[1:])` already forbids `/` and `\` (only `[a-z0-9-]`) | **Refactor (make guard visible)**: add explicit `prefix[1] == '/' || prefix[1] == '\\'` before `!isDNSLabel(prefix[1:])` in `ValidateOrgRouting` (1 line; satisfies CodeQL pattern directly). |
| 47 | warning (6.1) | `go/log-injection` | `internal/server/handlers.go:490` (`Server.serveFileRef`) | Log injection | **FALSE POSITIVE**: structured `log/slog` with constant message + quoted attribute `"ref", ref` | Same `go/log-injection` CodeQL config exclusion as #30. |
| 48 | warning (6.1) | `go/bad-redirect-check` | `internal/importfmt/safe.go:42` (`safeRel`) | Open redirect check | **FALSE POSITIVE**: not a redirect check at all — `safeRel` rejects leading `/` for import relative paths, and CodeQL smeared taint through `offline.go` -> `server.New` -> `*Server` -> `s.orgRoutes` (`middleware_orgurl.go:372,437`) | **GitHub UI dismissal (`false positive`)** citing `*Server` struct-field taint smearing from `importfmt.safeRel` (which rejects leading `/`, never validates redirects). |

---

## Verification & Measurement Outputs

All tests ran in `~/.tmp-ci/cql-triage` through `just dev test` or `TESTORAMA_COMPILE_SLOT_DIR="$HOME/.tmp-ci" GOFLAGS=-p=4 GOMAXPROCS=4 bash scripts/compile-slot.sh go test ...` (no live server attacks or weaponized scripts; temporary diagnostic `*_test.go` files removed immediately after logging).

### 1. Existing Security Regression Tests

```text
just dev test Test ./internal/netguard                 -> PASS (1.021s)  [~/.tmp-ci/cql-triage-logs/test-netguard.log]
just dev test TestParseBytes ./internal/units          -> PASS (1.015s)  [~/.tmp-ci/cql-triage-logs/test-units.log]
just dev test TestFSConformance ./internal/storage     -> PASS (1.145s)  [~/.tmp-ci/cql-triage-logs/test-storage.log]
just dev test TestUIShell404Page ./internal/server     -> PASS (15.960s) [~/.tmp-ci/cql-triage-logs/test-server-ui404.log]
just dev test TestRemoteImportSSRF ./internal/server   -> PASS (10.767s) [~/.tmp-ci/cql-triage-logs/test-server-ssrf.log]
```

### 2. Targeted Boundary Measurements

Logs: `~/.tmp-ci/cql-triage-logs/triage-measurements.log` and `~/.tmp-ci/cql-triage-logs/triage-measurements-server.log`.

- **Storage jail (`ValidateKey`) & Upload decoders (`decodeZip`, `decodeJSONResults`)** — `#15, #18, #19`:
  - `sanitizeUploadName("../../escape.txt")` = `"escape.txt"`; `sanitizeUploadName("/etc/passwd")` = `"etc/passwd"`; `sanitizeUploadName("..\\..\\escape.txt")` = `"escape.txt"`
  - `decodeZip` on zip entry `"../../escape.txt"`: `ok=true, status=200, sanitizedName="escape.txt"` (cannot escape)
  - `decodeJSONResults` on `{"uuid":"../../escape"}`: `ok=true, status=200, fileName="../../escape-result.json"` (unsanitized; caught by `ValidateKey` on `/` only, causing storage error)
  - `decodeJSONResults` on `{"uuid":"..\\..\\escape"}`: **`ok=true, status=200, fileName="..\\..\\escape-result.json"`**
  - `storage.ValidateKey`:
    - `"../escape.txt"` -> `err=storage: invalid key segment`
    - `"/etc/passwd"` -> `err=storage: absolute key`
    - `"p/demo/l/r1/raw/../../escape.txt"` -> `err=storage: invalid key segment`
    - **`"p/demo/l/r1/raw/..\\..\\escape.txt"` -> `err=<nil>`**
    - **`"..\\..\\escape.txt"` -> `err=<nil>`**
    - **`"p/demo/l/r1/raw/nul\x00byte.txt"` -> `err=<nil>`**
    - **`"C:\\Windows\\Temp\\x.txt"` -> `err=<nil>`**
    - **`"C:/Windows/Temp/x.txt"` -> `err=<nil>`**
  - Live Linux HTTP POST (`POST /api/v1/projects/demo/uploads`, confirmed in Round 1 review):
    - `{"uuid":"..\\..\\escape"}` and `{"uuid":"../../escape"}` -> **HTTP 400 `bad-filename`** (`ingest.sanitizeName` already blocks leading traversal before `ValidateKey`).
    - `{"uuid":"a/b/../../c"}` -> **HTTP 500 `internal`** (passes `sanitizeName`'s clean check without mutating `f.Name`, then crashes `storage.ValidateKey`).
    - `{"uuid":"a\u0000b"}` -> **HTTP 500 `internal`** (passes both `sanitizeName` and `ValidateKey`, crashes `os.Rename` with `invalid argument`).
    - `{"uuid":"a\\..\\b"}` and `{"uuid":"dir\\file"}` -> **HTTP 200** (writes a literal `\` filename on Linux; diverges on Windows `testorama_windows_amd64.exe`).
  - Shipped Windows target confirmed in `.goreleaser.yml` / `.github/workflows/build.yml:152` (`testorama_windows_amd64.exe`).

- **Importer HTML listing scheme check (`parseListing`)** — `#27`:
  - `data:text/html,hello` -> `ok=false, count=0`
  - `vbscript:msgbox` -> `ok=false, count=0`
  - `javascript:void(0)` / `JAVASCRIPT:void(0)` -> `ok=false, count=0`
  - **`data://example.test/dir/child-data.json` -> `ok=true, count=1, entries=[{Path:child-data.json Size:-1 IsDir:false}]`**
  - **`vbscript://example.test/dir/child-vbs.json` -> `ok=true, count=1, entries=[{Path:child-vbs.json Size:-1 IsDir:false}]`**
  - **`JAVASCRIPT://example.test/dir/child-js.json` -> `ok=true, count=1, entries=[{Path:child-js.json Size:-1 IsDir:false}]`**
  - **`https://example.test/dir/child-https.json` (on `http://` base) -> `ok=true, count=1, entries=[{Path:child-https.json Size:-1 IsDir:false}]`**

- **Plugin directory validation (`validatePluginDir`)** — `#3, #4, #5`:
  - `relative` (`"sub"`) -> `err=dir must be an absolute path`
  - `dotdot_escape` (`<root>/../outside-plugin`) -> `err=dir ... must live under the configured plugin root ...`
  - `outside_abs` (`<base>/outside-plugin`) -> `err=dir ... must live under the configured plugin root ...`
  - `sibling_prefix` (`<root>-evil`) -> `err=dir ... must live under the configured plugin root ...`
  - **`symlink_dir_inside_root` (`<root>/linked -> <base>/outside-plugin`) -> `err=<nil>`** (loads `plugin.yaml` and entrypoints outside `rt.dir`)

- **SSRF guard (`netguard.CheckIP`)** — `#21–#26` + **Adj-1**:
  - `127.0.0.1`, `169.254.169.254`, `::1`, `::ffff:127.0.0.1`, `2002:7f00:0001::`, `2001:0000::7f00:0001` -> all `err=netguard: private destination denied`
  - **`2001:0000:4136:e378:8000:63bf:80ff:fffe` (RFC 4380 Teredo XOR of `127.0.0.1`) -> `err=<nil>`**
  - **`2001:0000:4136:e378:8000:63bf:5601:5601` (RFC 4380 Teredo XOR of `169.254.169.254`) -> `err=<nil>`**

- **Byte-size parser (`units.ParseBytes`)** — `#20` + **Adj-2**:
  - `"9223372036854775807b"` -> `val=9223372036854775807, negative=false, err=<nil>`
  - `"9223372036854775808b"` -> `val=0, err=invalid size "9223372036854775808b": overflows 64-bit`
  - `"18446744073709551615b"` -> `val=0, err=invalid size "18446744073709551615b": overflows 64-bit`
  - **`"9223372036854775807.5b"` -> `val=-9223372036854775808, negative=true, err=<nil>`**
  - **`"9223372036854775808.1b"` -> `val=-9223372036854775808, negative=true, err=<nil>`**
  - **`"8388607.999999999999999tb"` -> `val=-9223372036854775808, negative=true, err=<nil>`**

- **SQL `ORDER BY` (`query.parseOrder`)** — `#6–#11`:
  - `["created:desc;DROP"]` -> `err=bad-order: invalid order direction "desc;DROP" for field "created" (want asc|desc)`, `clause=""`
  - `["' OR 1=1--:asc"]` -> `err=bad-order: ordering by property "' OR 1=1--" is not supported yet; order by a built-in field`, `clause=""`

- **Structured logger quoting (`slog.NewJSONHandler` & `prettyHandler`)** — `#30–#34, #36–#43, #45, #47`:
  - Input `"normal\nlevel=ERROR msg=\"forged line\"\r\n\x1b[31mred"` and `"/a\nb"`:
  - `json_lines=1`: `...,"host":"normal\nlevel=ERROR msg=\"forged line\"\r\n\u001b[31mred","path":"/a\nb"}\n`
  - `text_lines=1`: `... host="normal\nlevel=ERROR msg=\"forged line\"\r\n\x1b[31mred" path="/a\nb"\n`

- **Metrics dimension merge (`metrics.mergeDims`)** — `#28–#29`:
  - `mergeDims(a, b)` -> `merged_len=3`, empty maps -> `nil`; inputs bounded by upload cap `MaxFileBytes`.

---

## Ranked Real List (by Severity & Reachability)

1. **[HIGH — Project writer `results:write` / `auth=none` unauthenticated, Windows-shipped binary + live Linux 500s / separator divergence]** `#18` `internal/storage/fs.go:192` (`FS.Put` `os.Rename`) & `#19` `internal/storage/fs.go:239` (`FS.stage` `os.MkdirAll`) — Cross-platform storage jail gap: `storage.ValidateKey` accepts `\`, `\x00`, and Windows drive prefixes (`err=<nil>`), permitting writes outside `f.root` on shipped `testorama_windows_amd64.exe` for direct `FS` callers — by construction from the key grammar and Windows path rules, not by reproduction (no Windows run on this box) — and separator divergence on `a\..\b` / `dir\file` uploads; over live HTTP today `ingest.sanitizeName` already returns HTTP 400 `bad-filename` for leading `..\..\escape` / `../../escape`, while `decodeJSONResults` yields live Linux HTTP 500s on `a/b/../../c` (fails `ValidateKey`) and `a\u0000b` (fails `os.Rename`: `invalid argument`), plus literal-backslash HTTP 200 writes on `a\..\b` and `dir\file`.
2. **[LOW — Authenticated `imports:write` against untrusted remote listing]** `#27` `internal/importfmt/listing.go:351` (`parseListing`) — Incomplete URL scheme check accepts authority-bearing `data://`, `vbscript://`, `JAVASCRIPT://`, and cross-scheme `https://` anchors matching `base.Host` (`ok=true, count=1`); impact bounded to bogus listing filenames re-fetched over `l.URL`'s original `http(s)` scheme (non-XSS).
3. **[LOW — Instance-admin `plugins:write` + pre-existing symlink inside operator `rt.dir`]** `#5` `internal/plugin/manifest.go:169` (`LoadManifest`), `#3` `internal/plugin/host.go:423` (`checkEntrypoint` `os.Lstat`), `#4` `internal/plugin/host.go:435` (`checkEntrypoint` `os.ReadFile`) — Lexical `..`/abs/sibling escapes are blocked, but `validatePluginDir` does not resolve symlinks on `dir`, returning `err=<nil>` for a symlink directory inside `rt.dir` pointing outside `rt.dir` (inconsistent with D-S1.6 symlink refusal in `checkEntrypoint`).

**Adjacent real findings (folded into the same batch)**:
- **Adj-1 [MEDIUM-LOW — `imports:write` / tracker egress; requires Teredo routing]** `internal/netguard/netguard.go` (`deny6` / `embeddedIPv4`): RFC 4380 Teredo `2001::/32` omits `^0xff` XOR inversion on client IPv4 (`b[12..15]`) and leaves Teredo server IPv4 (`b[4..7]`) unguarded (`CheckIP` passes `80ff:fffe`, `5601:5601`, and `2001:0000:7f00:0001:...`). Ruled blunt refusal of `"2001::/32"` in `deny6`.
- **Adj-2 [LOW — CLI flags only]** `internal/units/units.go` (`ParseBytes` fractional branch): `total > float64(math.MaxInt64)` fails on IEEE-754 rounding of `MaxInt64` to `2^63`, returning `-9223372036854775808` (`err=nil`) for `"9223372036854775296.5b"` and `"9223372036854775807.5b"`.

---

## False Positives' Road (40 Alerts)

| Class | Alerts | Road | Cost / Trade-off |
|---|---:|---|---|
| `go/sql-injection` (`compile.go:parseOrder`) | 6 | **Visibility refactor** (`case "ASC", "": dir = "ASC"` / `case "DESC": dir = "DESC"`) | Zero cost; removes 6 High (8.8) alerts permanently |
| `go/reflected-xss` (`routes_ui.go:serveUIShell404`) | 5 | **Visibility refactor** (`html.EscapeString(r.URL.Path)`; keep `htmlTextEsc` on constant JSON `payload`) | Zero cost; quotes in reflected path HTML-escaped inside `<code>`, `<pre>` JSON unchanged; removes 5 High (7.8) alerts permanently |
| `go/allocation-size-overflow` (`metrics/parse.go:mergeDims`) | 2 | **Visibility refactor** (`maps.Clone(base)` / no `+` in `make`) | Zero cost; removes 2 High (8.1) alerts permanently |
| `go/incorrect-integer-conversion` (`units/units.go:ParseBytes`) | 1 | **Visibility refactor** (`n > math.MaxInt64 \|\| n > uint64(math.MaxInt64/mul)`) + fix Adj-2 (`total >= float64(math.MaxInt64)`) | Zero cost; removes 1 High (8.1) alert + fixes real fractional overflow |
| `go/zipslip` (`server.go:decodeZip`) | 1 | **Visibility refactor** (covered automatically by `storage.FS.path` post-join containment guard in the #18/#19 fix) | Zero cost; structural defense-in-depth inside storage jail |
| `go/bad-redirect-check` (boot config: `config.go:1079`, `middleware_orgurl.go:109`) | 2 | **Visibility refactor** (explicit `//` & `/\` guard in `ValidateOrgRouting`; `TrimLeft` + `\` check in `newOrgRouting`) | Zero cost; hardens hand-built `orgRouting` too |
| `go/log-injection` (15 structured `log/slog` sites) | 15 | **CodeQL config exclusion** (`query-filters: [{exclude: {id: go/log-injection}}]` in `.github/codeql/codeql-config.yml`) | **Cost**: unstructured raw-line loggers would not be flagged by CodeQL; structured `log/slog` handlers quote/escape both messages and attribute values (re-enable if a raw-line logger is ever introduced) |
| `go/request-forgery` (6 `importfmt` sites) | 6 | **GitHub UI dismissal (`false positive`)** citing `netguard.Guard` + `guardedImportClient` + `underRoot` (`TestRemoteImportSSRFDefaultDeny`) | Zero blind spots (keeps `go/request-forgery` active everywhere and keeps `internal/importfmt/**` scanned); requires owner dismissal clicks in Code Scanning UI |
| `go/bad-redirect-check` (taint smear: `storage.go:72`, `importfmt/safe.go:42`) | 2 | **GitHub UI dismissal (`false positive`)** citing `*Server` struct-field taint smearing (neither function validates redirects; both reject leading `/`) | Zero blind spots (keeps `go/bad-redirect-check` active on real redirect guards); requires 2 owner dismissal clicks |

## Not-Shipped Alerts (2 Check-Run Alerts + 32 `web/tests/**` SARIF Results)

- `#1` `internal/script/bench/reference.js:58` (`js/regex/missing-regexp-anchor`), `#2` `openspec/changes/archive/2026-11-11-redo-docs/evidence/sweep/audit.mjs:78` (`js/insecure-temporary-file`), and the 32 non-shipped `web/tests/**` JS SARIF results (attack fixtures by design and the local-only `serve-src.mjs` harness): add single-quoted `paths-ignore` entries for `'openspec/**'`, `'internal/script/bench/**'`, and `'web/tests/**'` in `.github/codeql/codeql-config.yml` (with written reasons) and wire `config-file: ./.github/codeql/codeql-config.yml` in `.github/workflows/security.yml`.

---

## Adopted Change Shape: `fix-codeql-first-sweep` (A16 Batch)

See `proposal.md` (owner-requirements table, 8 exact post-merge UI dismissal reasons), `design.md` (rulings R1–R7, mutants M1–M8, zone map), `tasks.md` (implementation tasks + unticked owner post-merge UI dismissal task), and `~/.tmp-ci/cql-triage-logs/build-deltas.py` (6 `MODIFIED` requirements across `security` x4, `ingest` x1, `plugins` x1; zero lost words; baselines recorded in `DEVELOPMENT.md` `Security gates`; zero edits under `web/src` per A18).

---

## Appendix: Additional 44 `analysis-js` SARIF Results (Not in Check-Run `151123701930`)

For master visibility on future `javascript-typescript` CodeQL sweeps (not part of the 48 PR check-run annotations):
- `web/tests/**` (32 results — non-shipped test files): 17 `js/incomplete-multi-character-sanitization`, 10 `js/file-system-race` (including 5 in `web/tests/security/serve-src.mjs`), 3 `js/log-injection` (`serve-src.mjs`), 1 `js/bad-tag-filter` (`web/tests/designLaw/scan.ts:944`), 1 `js/incomplete-sanitization` (`attachmentChipVerbs.spec.ts:203`).
- `web/src/**` (12 results — shipped SPA; worth a follow-up JS CodeQL triage lane once main scans):
  - 10 `js/remote-property-injection` (`BoardWidgetView.vue:74`, `ComposedResultDetail.vue:289`, `CaseDetailView.vue:452`, `CompareResultsView.vue:311`, `CasesView.vue:103`, `CompareModeView.vue:994,1013`, `TestRunsView.vue:98`, `useDefectsRoute.ts:300`, `chromeFlags.ts:161`)
  - 1 `js/insecure-randomness` (`web/src/components/report/RunSwitcher.vue:122`)
  - 1 `js/identity-replacement` (`web/src/lib/rsql.ts:296`, replaces `'='` with itself — likely real dead-code bug)
