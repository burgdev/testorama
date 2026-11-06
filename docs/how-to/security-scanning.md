# Run the security gates

Testorama holds multi-user data - users, groups, PATs, sessions, OIDC -
and everything it renders is *ingested test data*, which is attacker
controllable. The security gates are one command, the same one lanes,
the orchestrator and CI run:

```sh
just security            # every gate, exit codes collected, summary line per gate
just security semgrep    # a single gate, fail-fast (go|deps|secrets|semgrep|actions|web|licenses)
just security-setup      # one-time: install the pinned scanners
```

Scanner versions are pinned in the `justfile` security section (design
decision D2 of `openspec/changes/add-security-gates`): a scanner upgrade
changes gate results, so it must be a deliberate commit. CI installs
the same pins via `just security-setup`.

## What the gates check

| Gate | Tool | Blocks on |
| ---- | ---- | --------- |
| `_sec-go` | govulncheck (root + `sdk/go`) | vulnerabilities your code actually **reaches** (call-stack analysis); unreachable module-level advisories only print |
| `_sec-deps` | osv-scanner (`go.sum`, `web/pnpm-lock.yaml`) | npm advisories at **HIGH+**; Go findings are report-only - govulncheck is the Go authority |
| `_sec-secrets` | gitleaks (full git history, `.gitleaks.toml`) | any real secret; only exact named fixture paths are allowlisted |
| `_sec-semgrep` | semgrep (repo rules + `p/golang`, `p/gosec`, `p/owasp-top-ten`, `p/typescript`) | ERROR-severity findings; the repo rules in `.semgrep/` cover SQL string building, missing server timeouts, cookie flags, `InsecureSkipVerify`, `v-html`/`innerHTML` |
| `_sec-actions` | zizmor (`.github/`) | workflow hardening findings (unpinned actions, cache poisoning, excessive permissions) |
| `_sec-web` | `pnpm audit` | npm advisories at HIGH+ (second opinion to `_sec-deps`) |
| `_sec-licenses` | go-licenses + pnpm licenses | any dependency license outside the allowlist; fork `replace` directives in go.mod |

Later slices of the change append gates to the same aggregate: the
org-scope SQL lint and tenancy matrices (SG-3), fuzzing (SG-4) and the
ZAP DAST scan (SG-5). The aggregate's gate list is the single source of
truth.

Missing scanners report themselves with the exact install hint -
`just security-setup` fixes all of them at the pinned versions. Tools
that only exist in CI (CodeQL, Trivy, Scorecard, ZAP) never run
locally; see [the CI tiers](#the-ci-tiers) below.

## What blocks vs. what reports

The signal discipline is deliberate (nothing real gets lost in noise):

- **Blocks**: govulncheck *reachable*, gitleaks, semgrep ERROR rules,
  zizmor, npm HIGH+ (osv + pnpm audit), license gates - and from SG-3
  on, the tenancy isolation matrices.
- **Reports only**: osv on `go.sum` (govulncheck decides Go), the
  semgrep WARNING tier (e.g. outbound HTTP sites pending a netguard
  check - run `just _sec-semgrep` and read the non-ERROR lines), and
  the CI-only tiers: CodeQL, Trivy, Scorecard, ZAP.

## Suppressions and baselines

There are **no blanket excludes**. Every suppression is:

- **inline and specific** - `//nolint:gosec - reason` (nolintlint
  enforces the reason and the linter name), or for semgrep a per-rule
  path entry with a written justification;
- **a baseline with a review date** for osv-scanner: entries in
  `osv-scanner.toml` need a non-empty `reason` and an `ignore_until`
  date; `_sec-deps` **fails the gate once a baseline expires**, so
  "temporary" ignores come back on their own;
- **an exact fixture path** for gitleaks - `.gitleaks.toml` allowlists
  name one file each, with a comment saying why the fake secret is
  fake.

If a finding is wrong, fix the rule or the code - don't silence the
scanner.

## The CI tiers

`.github/workflows/security.yml` runs three tiers:

- **PR / push (blocking)** - the same `just security` aggregate, plus
  the GitHub `dependency-review` action on PRs (HIGH+ advisories and a
  copyleft denylist on the *diff* - see
  [Choose and manage dependencies](dependencies.md)).
- **Nightly (report-only)** - Trivy image + config scans with SARIF
  uploads; the fuzz and ZAP jobs ship disabled until SG-4/SG-5 enable
  them.
- **Weekly (report-only)** - CodeQL (`go` + `javascript-typescript`,
  `security-extended` queries - taint analysis on top of semgrep) and
  the OpenSSF Scorecard.

SARIF results from every tier land in the repository's *Code scanning*
view.

## Optional extras

- The
  [`anthropics/claude-code-security-review`](https://github.com/anthropics/claude-code-security-review)
  action can add an LLM review pass on PRs. It needs an
  `ANTHROPIC_API_KEY` repository secret the owner must add - it is not
  enabled by default.
- Before running Testorama as a public SaaS, commission an **external
  pentest**. The gates here are automation; they don't replace a human
  adversary. The security-audit skill (SG-4) carries the threat model
  for that engagement.

## Reporting a problem

Found something the gates missed? See [SECURITY.md](https://github.com/burgdev/testorama/blob/main/SECURITY.md) -
private reporting only, please.
