# Design — fix-codeql-first-sweep

Triage annex: `triage.md` (48 check-run alerts on tip `c101c041`, logs under
`~/.tmp-ci/cql-triage-logs/`). Zero lines under `web/src` (A18: code review
alone; the 12 `web/src` JS SARIF alerts belong to a separate lane).

## 1. Rulings (code cited by symbol)

- **R1 — Storage jail & JSON upload result-id sanitization**:
  - `storage.ValidateKey` (`internal/storage/storage.go`): reject `\`, `\x00`,
    and Windows drive/volume prefixes (`filepath.VolumeName(key) != ""` and
    OS-independent ASCII `<letter>:` check so Linux CI pins Windows keys too).
  - `storage.FS.path` (`internal/storage/fs.go`): compute `dst` for BOTH the
    `blobKeyHash` fanout branch and the generic branch, then assert
    containment against `cleanRoot := filepath.Clean(f.root)` via
    `filepath.Rel(cleanRoot, dst)` (reject `".."` / `"../"` / error) and a
    root-prefix check that does not double the separator when `cleanRoot`
    already ends in `filepath.Separator` (`/` or `C:\`). Closes the
    `windows/amd64` escape and clears `go/path-injection` + `go/zipslip`
    (`Server.decodeZip`).
  - `Server.decodeJSONResults` (`internal/server/server.go`): normalize
    `uuid` via `sanitizeUploadName` on both single-object and array paths.
- **R2 — Remote-listing URL scheme allowlist**:
  - `importfmt.parseListing` (`internal/importfmt/listing.go`): replace the
    `mailto:`/`javascript:` prefix denylist with an explicit allowlist on
    parsed `ref` and `resolved` (`ref.Scheme == "" || EqualFold("http") ||
    EqualFold("https")`, plus `EqualFold(resolved.Scheme, base.Scheme)` and
    `EqualFold(resolved.Host, base.Host)`).
- **R3 — Plugin directory symlink containment**:
  - `Server.validatePluginDir` (`internal/server/routes_plugin.go`): after
    existing `filepath.IsAbs` and lexical `filepath.Rel`, resolve
    `filepath.EvalSymlinks` on both `rt.dir` and `dir`, reject any `realDir`
    not strictly beneath `realRoot` (`filepath.Rel(realRoot, realDir)` +
    `strings.HasPrefix(safeDir, realRoot+string(filepath.Separator))`), and
    pass reconstructed `safeDir` to `plugin.LoadManifest` and
    `plugin.ValidateRegistrationDir`.
- **R4 — Netguard blunt Teredo `2001::/32` refusal (Adj-1)**:
  - `netguard.deny6` / `netguard.embeddedIPv4`
    (`internal/netguard/netguard.go`): add `"2001::/32"` to `deny6`
    (`AllowPrivate` and `AllowHosts` still override `deny6`) and drop the
    Teredo branch from `embeddedIPv4`, closing RFC 4380 XOR-obfuscated
    client IPv4 (`^b[12..15]`), raw trailing octets (`b[12..15]`), and
    private Teredo server IPv4 (`b[4..7]`) alike.
- **R5 — Byte-size parser bounds (Adj-2 + FP visibility)**:
  - `units.ParseBytes` (`internal/units/units.go`): fractional path rejects
    `math.IsInf(total, 0) || total >= float64(math.MaxInt64)`; integer path
    checks `n > math.MaxInt64 || n > uint64(math.MaxInt64/mul)`.
- **R6 — Zero-cost CodeQL visibility refactors (remaining 15 of 17 FPs)**:
  - `query.parseOrder` (`internal/query/compile.go`): split `case "ASC", "":
    dir = "ASC"` and `case "DESC": dir = "DESC"` (6 `go/sql-injection` FPs).
  - `Server.serveUIShell404` (`internal/server/routes_ui.go`): apply
    `html.EscapeString(r.URL.Path)` in `<code>` while keeping `htmlTextEsc`
    on constant-message JSON `payload` in `<pre>` (5 `go/reflected-xss` FPs).
  - `metrics.mergeDims` (`internal/metrics/parse.go`): clone `base` via
    `maps.Clone` (handling nil `base`) so no `+` enters `make` (2
    `go/allocation-size-overflow` FPs).
  - `config.ValidateOrgRouting` (`internal/config/config.go`) explicitly
    refuses `//` and `/\`; `server.newOrgRouting`
    (`internal/server/middleware_orgurl.go`) refuses `\` prefixes (returning
    `prefix: ""`) and collapses extra leading `/` via `strings.TrimLeft` to
    one `/` (deliberate hardening on hand-built configs, where today
    `newOrgRouting` returns `//o` and `/\o`; 2 `go/bad-redirect-check` FPs).
- **R7 — CodeQL config, workflow wiring, and 8 owner UI dismissals**:
  - Add `.github/codeql/codeql-config.yml` wired via `config-file:` in
    `.github/workflows/security.yml`'s `Initialize CodeQL` step (keeping
    `queries: security-extended`). `paths-ignore`: single-quoted
    `'openspec/**'`, `'internal/script/bench/**'`, `'web/tests/**'` (all
    non-shipped; comments name each reason). `query-filters`: exclude
    `go/log-injection` with comment (structured `log/slog` handlers
    quote/escape both messages and attribute values; re-enable if a
    raw-line logger is introduced).
  - Document the config and the 8 post-merge UI dismissals (6 importer
    `go/request-forgery`, 2 `*Server` `go/bad-redirect-check` smears) in
    `DEVELOPMENT.md` (`Security gates`); dismissal itself is an unticked
    owner post-merge task in `tasks.md`.

## 2. Acceptance (Pins & Mutants)

| ID | Pin (behavioural test) | Mutant (must red the pin) |
|---|---|---|
| M1 | `ValidateKey` rejects `\`, `\x00`, `C:/...`, `C:\...`, `C:foo`; `FS.path` wraps both blob-fanout & generic branches and handles `/` / `C:\` roots | Drop `\` or drive-prefix check in `ValidateKey`, or bypass `FS.path` root check |
| M2 | `decodeJSONResults` (single & array) normalizes `../../`, `a/b/../../c`, and `..\..\` `uuid`s via `sanitizeUploadName` | Remove `sanitizeUploadName` call in `decodeJSONResults` |
| M3 | `parseListing` drops opaque and authority-bearing `data:`, `vbscript:`, `JAVASCRIPT:`, and cross-scheme `https:` on `http:` base while keeping `http:` and relative children | Remove `resolved.Scheme` equality check in `parseListing` |
| M4 | `validatePluginDir` refuses symlink dir pointing outside `rt.dir` and non-existent candidate dir under real or symlinked root, while accepting real subdirs under both real and symlinked roots | Remove `filepath.EvalSymlinks` resolution in `validatePluginDir` |
| M5 | `Guard.CheckIP` denies Teredo `2001::/32` across XOR loopback (`80ff:fffe`), XOR metadata (`5601:5601`), private server IPv4 (`2001:0000:7f00:0001:...`), and raw `...7f00:0001` | Remove `"2001::/32"` from `deny6` in `netguard.go` |
| M6 | `units.ParseBytes` refuses `9223372036854775296.5b`, `9223372036854775807.5b` & `8388607.999999999999999tb` with overflow error while keeping `9223372036854774784.5b`, `9223372036854775807b` & `1.5mb` green | Revert `>=` to `>` on `float64(math.MaxInt64)` in `ParseBytes` |
| M7 | `ValidateOrgRouting` refuses `//o` & `/\o`; `newOrgRouting` rejects `\` (`prefix == ""`) and collapses `//o` -> `/o`; `TestUIShell404Page`, `query`, and `metrics` tests green | Drop leading-slash collapse or `\` refusal in `newOrgRouting` |
| M8 | `zizmor` passes on `.github/workflows/security.yml`; `.github/codeql/codeql-config.yml` parses cleanly with exact 3 single-quoted `paths-ignore` and 1 `query-filters` entry | Remove `config-file` wiring or break YAML syntax |

## 3. Zone Map (disjoint; `web/src` untouched)

- `internal/storage/storage.go`, `internal/storage/fs.go`, `internal/storage/storage_test.go`
- `internal/server/server.go`, `internal/server/routes_ui.go`, `internal/server/routes_plugin.go`, `internal/server/middleware_orgurl.go`, and focused `internal/server/*_test.go`
- `internal/importfmt/listing.go`, `internal/importfmt/importfmt_test.go`
- `internal/netguard/netguard.go`, `internal/netguard/netguard_test.go`
- `internal/units/units.go`, `internal/units/units_test.go`
- `internal/query/compile.go`
- `internal/metrics/parse.go`
- `internal/config/config.go`, `internal/config/config_test.go`
- `.github/codeql/codeql-config.yml`, `.github/workflows/security.yml`, `DEVELOPMENT.md`
- `openspec/changes/fix-codeql-first-sweep/`
- **OUTSIDE (never touched)**: `web/src/**`, `web/tests/**`, `docs/` (forbidden by `check-layout.sh`).
