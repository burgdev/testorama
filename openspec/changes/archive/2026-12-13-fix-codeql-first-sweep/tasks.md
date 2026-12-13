# Tasks — fix-codeql-first-sweep

Section 0 records the spec lane's triage and verification on tip `c101c041`
(clone `~/.tmp-ci/cql-triage`, logs under `~/.tmp-ci/cql-triage-logs/`).
Sections 1–5 open ONLY after spec approval. Section 6 is the owner's
post-merge GitHub Code Scanning UI task and stays unticked at landing.
Keep `git diff <base>..<tip> -- web/src` EMPTY (A18).

## 0. Triage, spec & spec gates (done on tip `c101c041`)

- [x] 0.1 Triaged all 48 PR #1 CodeQL check-run `151123701930` annotations
      against full Go (`2387215414`) and JS/TS (`2387213862`) SARIF flows:
      6 real, 40 false positives, 2 not shipped, plus 2 adjacent real bugs
      and 44 additional JS SARIF results recorded in `triage.md`.
- [x] 0.2 Ran existing focused security suites (`internal/netguard`,
      `internal/units`, `internal/storage`, `TestUIShell404Page`,
      `TestRemoteImportSSRF`) and targeted boundary measurements for every
      alert class (`~/.tmp-ci/cql-triage-logs/`).
- [x] 0.3 Assembled all 6 `MODIFIED` deltas across `security` (4), `ingest`
      (1), and `plugins` (1) via `~/.tmp-ci/cql-triage-logs/build-deltas.py --root`,
      verified `build-deltas.py --check --root` exits `0` with
      `TOTAL lost words: 0`, and passed `openspec validate
      fix-codeql-first-sweep --strict`, `bash scripts/check-vocabulary.sh`,
      `bash scripts/check-layout.sh`, `./devtool typos`, and A4 line-count
      checks (`design.md` <= 120 lines).

## 1. Real security fixes (6 alerts)

- [x] 1.1 `internal/storage/storage.go` (`ValidateKey`) & `internal/storage/fs.go` (`FS.path`):
      reject `\`, `\x00`, and Windows drive/volume prefixes (`filepath.VolumeName`
      plus OS-independent ASCII `<letter>:` check) in `ValidateKey`; wrap BOTH
      the `blobKeyHash` fanout branch and the generic branch in `FS.path` with
      one post-join containment check strictly beneath `filepath.Clean(f.root)`
      (`filepath.Rel` and a root-prefix check that does not double the
      separator when `cleanRoot` already ends in `filepath.Separator`, e.g.
      `/` or `C:\`). Pin in `internal/storage/storage_test.go` (M1).
- [x] 1.2 `internal/server/server.go` (`Server.decodeJSONResults`): pass
      client-supplied `uuid` through `sanitizeUploadName` on both single-object
      and array branches before appending `-result.json`. Pin in focused server
      upload test (M2).
- [x] 1.3 `internal/importfmt/listing.go` (`parseListing`): replace the
      `mailto:`/`javascript:` denylist with explicit `http`/`https` and
      same-scheme allowlist (`resolved.Scheme` equal to `base.Scheme` and
      `resolved.Host` equal to `base.Host`, case-insensitively). Pin opaque
      and authority-bearing `data:`, `vbscript:`, `JAVASCRIPT:`, and
      cross-scheme `https:` refusals plus valid `http:`/relative acceptance in
      `internal/importfmt/importfmt_test.go` (M3).
- [x] 1.4 `internal/server/routes_plugin.go` (`Server.validatePluginDir`):
      resolve `filepath.EvalSymlinks` on both `rt.dir` and `dir`, assert
      containment beneath the resolved root (`filepath.Rel` + root-prefix
      check), and pass the reconstructed `safeDir` to `plugin.LoadManifest`
      and `plugin.ValidateRegistrationDir`. Pin symlinked dir outside root
      refusal, real subdir acceptance under both a real and a symlinked plugin
      root, and non-existent candidate dir refusal under a symlinked root in
      focused server plugin test (M4).

## 2. Adjacent real fixes (2 findings)

- [x] 2.1 `internal/netguard/netguard.go` (`deny6`, `embeddedIPv4`):
      add `"2001::/32"` to `deny6` (`AllowPrivate` and `AllowHosts` still
      override `deny6`), drop the Teredo branch from `embeddedIPv4`, and
      update the comment. Pin `Guard.CheckIP` refusal (`KindPrivateIP`) for
      RFC 4380 XOR loopback (`80ff:fffe`), XOR metadata (`5601:5601`),
      private Teredo server IPv4 (`2001:0000:7f00:0001:...`), and existing
      raw fixture (`...7f00:0001`) in `internal/netguard/netguard_test.go` (M5).
- [x] 2.2 `internal/units/units.go` (`ParseBytes`): change fractional overflow
      guard to `math.IsInf(total, 0) || total >= float64(math.MaxInt64)` and
      add explicit `n > math.MaxInt64` ahead of `n > uint64(math.MaxInt64/mul)`.
      Pin `9223372036854775296.5b`, `9223372036854775807.5b`, and
      `8388607.999999999999999tb` overflow refusals plus
      `9223372036854774784.5b` / `9223372036854775807b` / `1.5mb` acceptance
      in `internal/units/units_test.go` (M6).

## 3. CodeQL visibility refactors (remaining 15 of 17 false positives)

- [x] 3.1 `internal/query/compile.go` (`parseOrder`): assign literal `"ASC"`
      and `"DESC"` constants in the direction switch (`case "ASC", "": dir = "ASC"`,
      `case "DESC": dir = "DESC"`).
- [x] 3.2 `internal/server/routes_ui.go` (`Server.serveUIShell404`): escape
      `r.URL.Path` with stdlib `html.EscapeString` (keeping `htmlTextEsc` on
      constant-message JSON `payload` in `<pre>`).
- [x] 3.3 `internal/metrics/parse.go` (`mergeDims`): allocate via `maps.Clone`
      (handling nil `base`) so no `+` enters `make`.
- [x] 3.4 `internal/config/config.go` (`ValidateOrgRouting`) &
      `internal/server/middleware_orgurl.go` (`newOrgRouting`): add explicit
      `//` and `/\` guards (`ValidateOrgRouting`: `prefix[1] == '/' || prefix[1] == '\\'`;
      `newOrgRouting`: reject `\` and collapse leading `/` via `strings.TrimLeft`
      before prepending one `/`). Pin in config/server tests (M7).

## 4. CodeQL config, workflow wiring & baseline docs

- [x] 4.1 Create `.github/codeql/codeql-config.yml` with single-quoted
      `paths-ignore` globs (`'openspec/**'`, `'internal/script/bench/**'`,
      `'web/tests/**'`, each carrying its non-shipped reason comment) and
      `query-filters` excluding `go/log-injection` with comment (structured
      `log/slog` handlers quote/escape both messages and attribute values;
      re-enable if a raw-line logger is ever introduced).
- [x] 4.2 Wire `config-file: ./.github/codeql/codeql-config.yml` into
      `.github/workflows/security.yml` (`Initialize CodeQL`, keeping
      `queries: security-extended`) and verify `zizmor` passes (M8).
- [x] 4.3 Record the CodeQL exclusions and the 8 post-merge UI dismissal
      baselines in `DEVELOPMENT.md` (`Security gates`).

## 5. Proofs, mutants & landing gates

- [x] 5.1 Run focused Go tests for all touched packages (`internal/storage`,
      `internal/server`, `internal/importfmt`, `internal/netguard`,
      `internal/units`, `internal/query`, `internal/metrics`, `internal/config`)
      via `dev test` and prove mutants M1–M8 red in scratch copies, restored
      cleanly.
- [x] 5.2 Run landing gates: `git diff <base>..<tip> -- web/src` empty (A18);
      `python3 ~/.tmp-ci/cql-triage-logs/build-deltas.py --check --root <clone>`
      exits `0` (`TOTAL lost words: 0`; delta-drift rule: open change
      `fix-ci-gates-alpha` also modifies `security :: Ingested content is
      untrusted` on disjoint anchors, so whichever change archives second MUST
      re-run its rooted `build-deltas.py --root` against the post-archive main
      spec and re-verify `--check --root` exits `0` with `0` lost words);
      `openspec validate fix-codeql-first-sweep --strict`;
      `bash scripts/check-vocabulary.sh`; `bash scripts/check-layout.sh`;
      `./devtool typos`; `dev lint` (once at the end); `just _sec-actions`
      (zizmor).

## 6. Owner post-merge UI dismissals (after merge to `main` — stays unticked at landing)

- [ ] 6.1 Dismiss the 6 `go/request-forgery` alerts in `internal/importfmt/`
      (`archive.go` `Location.openArchive`, `estimate.go` `Location.headSize`,
      `Location.rangeGet`, `Location.rangeGetSuffix`, `listing.go`
      `Location.httpOpenOnce`, `Location.fetchPrefixCap`) as **False positive**
      in GitHub Code Scanning UI with the exact reasons recorded in
      `proposal.md` (citing `netguard.Guard`, `guardedImportClient`,
      `importfmt.underRoot`, `internal/netguard`, and
      `TestRemoteImportSSRFDefaultDeny`).
- [ ] 6.2 SUPERSEDED by `fix-guards-complete-legible` (the two checks made complete: both alerts gone from the PR's CodeQL check; six remain under 6.1): Dismiss the 2 `go/bad-redirect-check` taint-smear alerts
      (`internal/storage/storage.go` `storage.ValidateKey`,
      `internal/importfmt/safe.go` `importfmt.safeRel`) as **False positive**
      in GitHub Code Scanning UI with the exact reasons recorded in
      `proposal.md` (citing `*Server` struct-field taint smearing into
      `s.orgRoutes`; neither function validates redirects).
