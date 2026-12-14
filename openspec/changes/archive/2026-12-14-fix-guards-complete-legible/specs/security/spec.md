# security Specification (delta)

## MODIFIED Requirements

### Requirement: Ref grammars hold under the standing attack table
The repository SHALL carry attack tables (files refs, tracker names,
project segments, stored widget options) covering %-encodings, path
normalization, traversal, suffix tricks, backslashes, unicode folds,
null bytes and overlong UTF-8 — each row declaring its honest answer
class, with byte-identity to the canonical miss where applicable and
over-blocking guards (legitimate refs still serve). Relative storage keys (`storage.ValidateKey`) and location-relative
import paths (`importfmt.safeRel`) SHALL explicitly refuse scheme-relative
prefixes (`//` and `/\`) before backslash and single-leading-slash
checks (`fix-guards-complete-legible`), making both leading-slash guards
complete and directly legible to CodeQL's `go/bad-redirect-check` query
without changing acceptance of any legitimate key or relative path
(including single-character leading segments such as `p/...` and `a/b`). Storage keys and JSON upload filenames SHALL obey the same
cross-platform containment law (`fix-codeql-first-sweep`): `storage.ValidateKey` SHALL reject backslashes, NUL bytes, and Windows
drive or volume prefixes (`filepath.VolumeName` plus an OS-independent
ASCII `<letter>:` check) alongside empty, absolute, `.`, and `..`
segments; `storage.FS.path` SHALL wrap BOTH the `blobKeyHash` fanout
branch and the generic branch in a single post-join containment check
strictly beneath the cleaned storage root (`filepath.Rel` and root-prefix
check that does not double the separator when `cleanRoot` already ends in
`filepath.Separator`, such as `/` or `C:\`); and
`Server.decodeJSONResults` (single-object and array arms) SHALL normalize
client-supplied result ids through `sanitizeUploadName`, matching the
multipart and zip decoders.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Attack table rejects every hostile ref
- **WHEN** the standing attack table runs against the ref grammars (files refs, tracker names, and friends)
- **THEN** every hostile entry is rejected by the grammar under test

#### Scenario: Storage keys and relative import paths refuse scheme-relative prefixes explicitly
- **WHEN** `storage.ValidateKey` or `importfmt.safeRel` receives a
  scheme-relative prefix (`//evil.example/x`, `/\evil.example/x`, `//`,
  or `/\`)
- **THEN** both validators refuse the input with an explicit
  scheme-relative rejection (`importfmt.safeRel` wrapping
  `ErrUnsafePath`), while single-leading-slash and backslash inputs stay
  refused and legitimate single-letter-segment keys and paths
  (`p/demo/l/r1/raw/result-1.json`, `a/b.json`, `tus-staging`) remain
  accepted

#### Scenario: Storage keys and JSON uploads reject cross-platform traversal
- **WHEN** a storage key carries a backslash, NUL byte, or Windows drive
  prefix (such as `p/demo/l/r1/raw/..\..\escape.txt`, `C:/Windows/Temp/x`,
  `C:foo.txt`, or `a\x00b`), or a JSON result upload carries internal
  traversal segments or backslashes in `uuid` (such as `a/b/../../c` or
  `a\..\b`)
- **THEN** `storage.ValidateKey` rejects the hostile key, `storage.FS.path`
  enforces root containment across both the blob-fanout and generic
  branches without doubling a root trailing separator, and
  `Server.decodeJSONResults` normalizes the result id through
  `sanitizeUploadName` before storage

### Requirement: Triaged baselines
Any finding that is accepted rather than fixed SHALL be recorded where
the tool expects it: an inline suppression with a reason, a
`.semgrepignore`/`.gitleaks.toml` entry with a comment, an
osv-scanner/govulncheck ignore entry with a reason and a review-by
date, or a CodeQL dismissal with a reason. `docs/how-to/security-scanning.md`
SHALL describe this policy. Repository-scoped CodeQL exclusions SHALL live in
`.github/codeql/codeql-config.yml` wired into `.github/workflows/security.yml`'s
`Initialize CodeQL` step (`config-file`), with `paths-ignore` restricted
strictly to non-shipped trees (`openspec/**`, `internal/script/bench/**`,
and `web/tests/**`, each single-quoted in YAML with its reason comment and
excluding zero shipped code) and `query-filters` excluding
`go/log-injection` with a comment stating the invariant (structured
`log/slog` handlers quote/escape both messages and attribute values, so
forged log lines are impossible; re-enable if an unstructured raw-line
logger is ever introduced). False-positive CodeQL alerts whose runtime
guard the analysis cannot model across transports (the
six `go/request-forgery` importer alerts guarded by `netguard.Guard`,
`guardedImportClient`, `acceptRemoteImport`, `importfmt.safeRel`, and
`importfmt.underRoot`, where CodeQL's `RequestForgeryCustomizations.qll`
models no transport-level SSRF barrier; the two `go/bad-redirect-check`
`*Server` taint smears in `storage.ValidateKey` and `importfmt.safeRel`
originally listed by `fix-codeql-first-sweep` were retired by completing
their `//` and `/\` checks in `fix-guards-complete-legible`) SHALL be
dismissed by the owner in GitHub Code Scanning UI after merge (PR-only
alerts cannot be dismissed before merge) and documented alongside the
CodeQL config in `DEVELOPMENT.md` (`Security gates`, the active docs
location after `fix-repo-layout`); `go/request-forgery` SHALL NOT be
excluded via `query-filters` because it guards every other outbound HTTP
fetch in the repository (`fix-codeql-first-sweep`, reconciled by
`fix-guards-complete-legible`).

#### Scenario: Expired accepted vulnerability
- **WHEN** an osv-scanner ignore entry passes its review-by date
- **THEN** `just security` fails until the entry is renewed with a new
  reason or removed

#### Scenario: CodeQL config limits exclusions to non-shipped paths and structured logging
- **WHEN** CI initializes CodeQL from `.github/workflows/security.yml`
- **THEN** `Initialize CodeQL` loads `.github/codeql/codeql-config.yml`
  alongside `queries: security-extended`, ignoring only `'openspec/**'`,
  `'internal/script/bench/**'`, and `'web/tests/**'`, excluding only
  `go/log-injection` with its re-enable comment, leaving `web/src/**` and
  all shipped Go packages scanned, and recording the six `internal/importfmt/` `go/request-forgery` post-merge
  UI dismissals in `DEVELOPMENT.md` (with both `go/bad-redirect-check`
  alerts cleared at source)

#### Scenario: CodeQL baseline retains request-forgery coverage and lists only the six importer dismissals
- **WHEN** CodeQL `security-extended` runs on the Go codebase after the
  two `go/bad-redirect-check` checks are completed
- **THEN** both `go/bad-redirect-check` alerts (`internal/importfmt/safe.go`
  and `internal/storage/storage.go`) clear, `go/request-forgery` remains
  enabled in `.github/codeql/codeql-config.yml`, and `DEVELOPMENT.md`
  records exactly the six `internal/importfmt/` `go/request-forgery`
  alerts for owner post-merge UI dismissal
