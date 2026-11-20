# security-audit-skill Specification

## Purpose
TBD - created by archiving change add-security-gates. Update Purpose after archive.

## Requirements

### Requirement: security-audit skill
A project skill `security-audit` SHALL live at
`.agents/skills/security-audit/SKILL.md`, the canonical skill folder.
`.claude/skills/security-audit` SHALL be a relative symlink to
`../../.agents/skills/security-audit`, so Claude Code discovers the
same file. No copy is kept. The skill's description SHALL trigger on
work that touches any of:
- `internal/auth/`
- `internal/server/routes_*`
- `internal/db/migrations/`
- `internal/netguard/`
- upload/tus handling
- `internal/mcp/`
- `internal/plugin/`
- CSP/attachment-serving code
- `web/src/api/`
- any web code that renders ingested content

The skill SHALL contain:
- the Testorama threat model:
  - assets: user and org data, credentials, blobs;
  - actors: anonymous, cross-tenant user, low-role user, CI service
    principal, malicious plugin, malicious report content;
  - entry points: REST API, SPA, OIDC callback, uploads/tus, MCP,
    plugin host, outbound fetches;
- the auth checklist from the design doc (OIDC, LDAP, sessions/PATs,
  passwords, web headers/CSP, attachments, SSRF, audit logging);
- the web checklist from the web-hardening spec;
- the dependency checklist from the dependency-policy spec;
- an implementer workflow: run `just security`, triage the output,
  write the adversarial test *before* the fix, and extend the tenancy
  matrix for every new route;
- a reviewer workflow: an adversarial pass ("can tenant A read or
  change tenant B's data, can a low-privilege principal escalate, can
  ingested content run script"), where each finding carries a severity,
  a `file:line`, the attacker precondition, and a failing test or an
  exact reproduction. A finding without those SHALL be marked as
  unverified.

#### Scenario: Skill triggers on auth work
- **WHEN** a lane edits `internal/auth/oidc.go`
- **THEN** the skill's description matches the work, so the agent loads
  the checklist

#### Scenario: One file, two discovery paths
- **WHEN** `.agents/skills/security-audit/SKILL.md` is edited
- **THEN** `.claude/skills/security-audit/SKILL.md` resolves to the same
  content, and `just check committed` fails if the symlink is missing
  or broken

### Requirement: Security pass in the existing review step
There SHALL NOT be a separate security agent. When a change's diff
touches any of the skill's trigger paths, the existing fresh-context
review (AGENTS.md law #4) SHALL load the `security-audit` skill and run
its reviewer workflow in addition to the normal review. That change
SHALL NOT be committed while its HIGH/CRITICAL findings are open,
unless the user explicitly accepts them. `AGENTS.md` and the
`testorama-lane` skill SHALL document this. The built-in
`/security-review` command remains an optional ad-hoc check.

#### Scenario: Auth change review
- **WHEN** a change modifies `internal/auth/sessions.go`
- **THEN** its review loads `security-audit`, reports findings in the
  required format, and the commit waits until HIGH/CRITICAL findings
  are fixed or accepted by the user

### Requirement: LDAP checklist carried into add-ldap-auth
The skill's LDAP section SHALL require all of the following:
- filter escaping via `ldap.EscapeFilter` for every user-supplied
  value;
- LDAPS or StartTLS with certificate verification on (no
  `InsecureSkipVerify`);
- rejection of an empty password before any bind (an empty password
  makes the bind unauthenticated, which servers report as success);
- dial and search timeouts;
- one generic error for unknown user and for wrong password;
- login rate limiting through the existing limiter.

When add-ldap-auth is specced, its spec SHALL include these as
requirements.

#### Scenario: Empty-password bypass
- **WHEN** the LDAP login is called with a valid username and an empty
  password
- **THEN** it is rejected before any bind, with the same error as a
  wrong password
