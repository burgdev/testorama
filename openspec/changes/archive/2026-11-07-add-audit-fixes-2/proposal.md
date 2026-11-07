# Add audit fixes wave 2 (full-repo run-5 net-new findings)

## Why

audit-runner run-5: the FIRST full-repo pass (all packages, snapshot
c925b31, ~3h50m, validators PASS): 15 confirmed (5 HIGH / 9 MED /
1 LOW). Five findings are already covered by the running
add-audit-fixes-1 lane (PAT ceiling, notify self-subscription,
prefill, tracker-preview, run-3 re-checks). The run-2 /files fix
HELD (rejected/covered - absent). This change takes the NET-NEW set.

Artifacts (READ-ONLY): /home/tobias/git/burgdev/audit-runner/out/
run-5/{REPORT.md,FINDINGS-DETAIL.md,NEEDS-VALIDATION.md,findings.json}
- each record carries demonstrated repro + regression cases +
remediation sketch (the test blueprints).

## NET-NEW findings (fix in this order)

1. **HIGH tracker-egress-unguarded-lane-credentialed-exfil-via-snapshot-def**
   (internal/snapshot/import.go:552): snapshot definitions can
   reference an unguarded tracker egress lane → credentialed
   exfiltration. Independently verified in the audit's phase 5.
2. **HIGH snapshot-import-global-config-sections-project-scope-bypass**
   (internal/server/routes_snapshot.go:244): global config sections
   in a snapshot import bypass project scoping.
3. **MED snapshot-import-id-upsert-cross-project-overwrite**
   (routes_snapshot.go:240): the import ID upsert can overwrite
   another project's objects.
   (1-3 are ONE attack surface: the snapshot import path.)
4. **MED reports-shell-inline-options-script-breakout**
   (internal/offline/export.go:80): the offline report shell's
   inline options allow script breakout.
5. **MED server-visibility-standingresolver-kindkey-boundary-drop**
   (internal/auth/routes.go:389): StandingResolver drops the
   KindKey boundary - the same standing-boundary class as the
   export/triage seams in wave 1.
6. **MED triage-prefill-marker-append-prefix-only-match**
   (internal/triage/templates.go:159): prefill marker append uses
   prefix-only matching.

## Hardening riders (needs_validation, cheap now)

- **testrunreport-unvalidated-link-href-scheme**: report.url /
   report.links bind to href sinks in web/src/views/
   TestRunReportView.vue WITHOUT the isHttpUrl guard that
   ComposedResultDetail.vue applies to the same data class. Apply
   the guard to the three sinks (the validation blocker is browser-
   behavior research; the guard is correct regardless).
- **tui-render-terminal-escape-injection** (internal/tui/wire.go:24,
   api.go:281-303, steps.go:398): the TUI renders untrusted server
   strings verbatim; strip/sanitize control sequences in the render
   path.

## Discipline

Per finding: adversarial regression tests from the audit's
demonstrated repros; byte-identical no-leak refusals; cross-project
assertions on BYTES.

## Zone

internal/snapshot/import.go, internal/server/routes_snapshot.go,
internal/offline/export.go, internal/auth/routes.go (NOTE:
audit-fixes-1 owns internal/auth/pat.go ONLY - routes.go is ours),
internal/triage/templates.go, internal/tui/{wire,api,steps}.go,
web/src/views/TestRunReportView.vue. NOT: internal/plugin, plugins/,
internal/importfmt (platform-fix lane owns them right now), and NOT
internal/auth/pat.go.

## Re-audit

After review + commit: the scoped re-audit closes the loop.
