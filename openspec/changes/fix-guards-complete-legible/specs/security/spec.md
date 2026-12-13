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
(including single-character leading segments such as `p/...` and `a/b`).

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

### Requirement: Triaged baselines
Any finding that is accepted rather than fixed SHALL be recorded where
the tool expects it: an inline suppression with a reason, a
`.semgrepignore`/`.gitleaks.toml` entry with a comment, an
osv-scanner/govulncheck ignore entry with a reason and a review-by
date, or a CodeQL dismissal with a reason. `docs/how-to/security-scanning.md`
SHALL describe this policy. After making `storage.ValidateKey` and `importfmt.safeRel` complete for
`go/bad-redirect-check` (`fix-guards-complete-legible`), the CodeQL
owner post-merge UI dismissal baseline in `DEVELOPMENT.md` (`Security
gates`) SHALL list only the six `go/request-forgery` alerts in
`internal/importfmt/` (guarded by `netguard.Guard`,
`guardedImportClient`, `acceptRemoteImport`, `importfmt.safeRel`, and
`importfmt.underRoot`, where CodeQL's `RequestForgeryCustomizations.qll`
models no transport-level SSRF barrier); `go/request-forgery` SHALL NOT
be excluded via `query-filters` because it guards every other outbound
HTTP fetch in the repository.

#### Scenario: Expired accepted vulnerability
- **WHEN** an osv-scanner ignore entry passes its review-by date
- **THEN** `just security` fails until the entry is renewed with a new
  reason or removed

#### Scenario: CodeQL baseline retains request-forgery coverage and lists only the six importer dismissals
- **WHEN** CodeQL `security-extended` runs on the Go codebase after the
  two `go/bad-redirect-check` checks are completed
- **THEN** both `go/bad-redirect-check` alerts (`internal/importfmt/safe.go`
  and `internal/storage/storage.go`) clear, `go/request-forgery` remains
  enabled in `.github/codeql/codeql-config.yml`, and `DEVELOPMENT.md`
  records exactly the six `internal/importfmt/` `go/request-forgery`
  alerts for owner post-merge UI dismissal
