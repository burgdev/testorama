# Security policy

## Supported versions

Testorama is pre-1.0 and moves fast. Security fixes land on `main` and
ship with the next release; we do not maintain backport branches for
older minors yet.

| Version | Supported |
| ------- | --------- |
| `main` (development) | yes - fixes land here first |
| latest tagged release | yes |
| older releases | best effort - upgrade to the latest release |

## Reporting a vulnerability

**Please do not open public issues for security problems.**

Use [GitHub's private vulnerability
reporting](https://github.com/burgdev/testorama/security/advisories/new)
("Report a vulnerability" under the repository's *Security* tab). It
reaches the maintainers privately and lets us coordinate a fix and
advisory through GitHub Security Advisories, including a private fork
for the fix work.

Include what you can of:

- the component and route/feature involved;
- a reproduction (curl, script, or config);
- impact assessment (what an attacker gains);
- any suggested remediation.

## What to expect

- **Acknowledgement** within 72 hours.
- **Assessment & triage** within 7 days (severity, affected versions).
- **Fix or mitigation**: critical/high issues get a fix on `main` as
  the top priority; a security release is cut for anything exploitable
  in a default deployment.
- **Credit** in the advisory, unless you prefer to stay anonymous.
- We follow [coordinated
  disclosure](https://vuls.cert.org/confluence/display/Wiki/Vulnerability+Disclosure+Playbook):
  we ask for up to 90 days before public disclosure, and we're happy to
  coordinate on timing.

## Scope

In scope: anything shipped by this repository - the server, the CLI,
the SPA, the SDK, the Docker images, and the GitHub Actions workflows.

Out of scope for now: the vendored Allure viewer bundles (report
`awesome` parity surfaces - they render in a sandboxed context; please
report upstream to Allure as well), and denial-of-service on
unauthenticated demo deployments (`TESTORAMA_AUTH=none` on a loopback
bind is documented as dev-mode only - the server refuses it on
non-loopback binds).

## Hardening pointer

If you operate a deployment, start with
[Run the security gates](DEVELOPMENT.md (the security gates)) - the same
scanner battery CI runs is one `just security` away - and keep your
instance updated via the [self-host
tutorial](docs/tutorials/self-host.md).
