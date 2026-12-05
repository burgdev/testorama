# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows each
wave's implementation (OPUS on every product file, the advice's tier for
L5, because a gosec finding is a security reading and every G115 is a
ruling; SONNET on the test files); fix-first verdicts get a fix round;
UX work gets no UI review here (no UI file is touched). Implementers
never commit; the master lands by strict pathspec and re-checks the
committed tree. Commands go through `just`. Every task names its ZONE
(design 4) and its ORACLE (design 7). A BEFORE red is recorded, never
asserted: its log lands under `$TMPDIR` with this change's prefix
(`fls-`), never a bare `/tmp` name. THE LANE'S ROUTE (design 6): the
committed `scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-gosec-baseline.txt` at the lane's start, the copy is
lowered with `LINT_BASELINE=$TMPDIR/fix-lint-gosec-baseline.txt bash
scripts/lint-baseline.sh write` on the lane's tree, the lane's lint leg
is read with the same `LINT_BASELINE`, and the copy's diff is the task
note's evidence; the lane never edits the committed file. THE CLOSE
FORM (`fix-lint-resources`, R-LR-1) is law for every `Close` a lane
writes (design 3.3). THE ORDER (design 5): wave 1 Z1 with Z2, wave 2
Z3 with Z4, wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in
different zones, each in its own worktree; the classes visit a zone in
the order L2, L3, L4, L5, so each of this change's lanes starts when
L4's lane has left its zone, and reads ITS OWN numbers (the earlier
classes removed the findings on their lines). THE START AGAINST THE
WORK IN FLIGHT: THE BOX IS A STANDING CONDITION: no lane runs lint or a
test until the master records the box free (the race battery's `RACE_P`
measurement held it and was lifted on 2026-11-30; the template
fixture's readings, `add-db-template-fixture` design 8, hold it again
when they run); the anatomy's P lane and the sweep's lanes hold web
test files only, so no file here. The ledger's order puts the template
fixture before the lint debt, so the held test files are landed by
these waves; a holder still open on a file blocks that file and its
findings are the residue
(task 6); the docs page is shared and this change's correction is LAST
in its order (task 7 waits its turn). A finding that names a real
weakness is not suppressed: BLOCKED with the finding in the task note
and routed as a SECURITY bug (the proposal's Open questions); the opus
review rules each. THE LINT FORM WITH A DASH may be quoted only inside
backticks, and is better described.

- [x] 0. THE OPUS SPEC REVIEW (the fallback reviewer first while the
      Claude quota is out, the OPUS review of record once
      it returns, 23:00 Europe/Zurich, against the same brief). The
      review rules on design 3 (R-LG-1 to R-LG-9: the G115 table and its
      45 rulings, the close form for G104, the mode literals and the
      two deployment-sensitive directories, the paths' four sources and
      the walk, the subprocesses, the statements, the tail, the
      cookies, and R-LG-9's reading that rules NO gosec test exclude),
      design 4 (the zone rulings, R-LG-11), design 5 and 6 (the order,
      the route), design 9 (R-LG-10: the guard surviving in
      `scripts/lint-directives.sh`, the recipe, the battery's line, the
      deletions, the docs, the three letters), the deltas in `ci-release`
      (the RENAMED block: "The lint baseline is a dated debt list" to
      "The lint gate is plain and guarded", its final letter under the
      new name, and "The lint gate is honest": its planted-finding
      scenario's WHEN freed of the baseline)
      and `security` ("Hardened static analysis": R-L6 resolved, on the
      letters L3 and L4 leave) and the owner's delegation carried
      verbatim in the proposal; its verdict is folded into design.md.
      Review tier of the code review: opus on product files, sonnet on
      tests, per wave. ORACLE: the review record; `npx --no-install
      openspec validate fix-lint-gosec --strict` ends `Change
      'fix-lint-gosec' is valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and recomputed every count from the
      born JSON; FIX-FIRST, ten corrections and the master's ruling on the
      optional note (the final letter RENAMED to what it says), folded in
      one round; a re-review left three: the delta carried the context
      class's letter from before its fix and the resources class's old
      close form (the last change to archive would have silently reverted
      both in the main spec); one directive per line on the same-linter
      multi-rule lines; a MODIFIED block for the gate's own letter so the
      main spec carries the final letters. Folded in a second round and
      proven by diff: three hunks against the context class's corrected
      letter, two against the mechanical class's landed one, the master's
      own counts the same. THE OPUS REVIEW IS OWED on the record against
      _work/briefs/spec-review-lint-debt.md; taken 2026-11-30, the note below.)

      (THE OPUS REVIEW OF RECORD, 2026-11-30, after the quota returned:
      every count matched the JSON to the finding (1258 in 47 keys, the
      per-rule product and test split, every zone's total and file
      count, the 45 G115 sites, the 196 G104 on L3's lines), the zones
      file-disjoint, the rulings lawful as written (R-LG-9 not an
      amendment of SG-1; the G204 and G702 treatment; the baseline
      route). FIX-FIRST on nine items, folded by a GLM round with every
      citation verified at HEAD: the G115 table's wrong conversions
      (the block size at free_unix.go:15, the already-guarded imports,
      the unreachable refusal at ids.go:156, the uint32 bound and the
      units wording); the held files recounted (eight, 37; two files
      the fixture does not route, paid in wave 4); the archive order
      gated on the three classes ahead; the L3 and L5 overlap (two G701
      sites L5's) and three cross-references; the ci-release delta's
      letter and scenario and the recipe's two statements; the stale
      measurement text. The master folded the round's four leftovers:
      this delta's copy of the context class's letter synced to its
      amended form (the touch scenario by a planted value; the scope
      parenthetical gone; the lifecycle clause); the slice's length
      qualified into an int; the archive gate in design 9.8; the
      linter's presence in the proposal. A fresh opus re-review of both lint folds was taken (2026-11-30, replicated-cerf: FIX-FIRST on six small items, folded; the fallback confirmed the fold; THE OPUS CONFIRMATION OF THE THIRD ROUND, 2026-11-30 09:00: CONTEXT and GOSEC both APPROVED, every item read as folded, no duplicated sentence in either change, the chained letter equal, the spec debt of this change CLOSED.)
- [x] 1. WAVE 1, Z1 WITH Z2 (`internal/server`: Z1 the product files,
      Z2 the test files; design 4.1 and 4.2; two lanes,
      file-disjoint). (THE MASTER'S NOTE, 2026-12-02 00:25: WAVE 1
      STARTS NOW, both zones: L2, L3 and L4 (the context class out of
      order by the master's note in its own change) have LANDED on Z1
      and Z2, so the zone is L5's; the box free (the race battery's
      measurement landed 2026-11-30, the fixture's readings not begun,
      no lane holding a slot); the born JSON (`flg-R4.json`,
      2026-11-29) predates FOUR landings that edited this package
      (the env planes 5139e546, the context class a0a4b9c9, mechanical
      2638c98c, resources 817ee904): each lane reads the born JSON,
      then its OWN JSON on the current tree, and reconciles the two by
      file and line in its record; `just lint` at HEAD reads GREEN at
      1972 findings in 184 keys, the package's one key its own
      `gosec 176` (lowered by the resources class's cross-class lines
      from 229); the G118 pair's lines (`routes_remoteimport.go`,
      `routes_schedules.go`) carry the context class's
      `//nolint:contextcheck` directives already: the comma-list
      extension design 3.1 names is this wave's, read as they stand.)
      ZONE Z1 (26 findings, 11 product files): the G115
      at `server.go:966` FIRST (the cap compared in `uint64`; M-G2: a
      zip entry claiming a size above `MaxInt64` refused, red before),
      the G705 sites (`middleware_compress.go:206`, `routes_admin.go:378`,
      `routes_ui.go:269`, `:431`: the bytes' source named;
      `routes_reports.go:1005`: the artifact's content type,
      disposition and `nosniff` named, or BLOCKED), the G124 pair
      (`routes_oidc.go:242` the conditional named; `:268` the deletion
      cookie given `Secure: s.oidcSecure(r)`, the parity test extended:
      M-G8), the G304 of `tus.go` (4) and `routes_plugin.go:584` (the
      confinement named or BLOCKED), the G301 of `tus.go:217`, `:228`
      (the upload directories 0750: M-G4 with the srv startup test),
      the G104 of `tus.go` (2), `routes_storage.go` (4), `server.go`
      (3) in the close form, and the G118 pair
      `routes_remoteimport.go:630` and `routes_schedules.go:625` (L4's
      `contextcheck` lines, extended to the comma list of design 3.1
      and 3.8: the rooted run's `context.Background()` fallback at
      `:633` and `:628` named). ZONE Z2 (203 findings, 49 test files):
      `it_oidc_test.go` 37 (the fake IdP's cookies: G124 on the
      requests' cookies, the directive naming the wire side;
      `it_oidc_test.go:88` the fake's redirect), `it_tus_test.go` 19,
      `it_auth_test.go` 13 (`:32` the fixture credential:
      un-credential-shaped or the directive), `it_plugins_test.go` 12,
      `it_security_sessions_test.go` 12, and the rest of design 4.2:
      the mode literals (G306 25, G301 23), the temp paths (G304 15,
      G703 14), the closes (G104 99), the suite's own commands (G204 6:
      the directives of the parsed form, the e2e files' precedent).
      READING BEFORE: the zone's findings on the lane's OWN JSON (the
      birth's `flg-R4.json` for the comparison). ORACLE: M-G1 (Z1 and
      Z2 by file; `internal/server gosec` reads zero on the copy once
      BOTH have landed); M-G2 for the G115; M-G4 for the modes; M-G5
      (every directive parsed, specific, suppressing exactly its
      finding); M-G6; M-G7 (`just testf` for the touched families; the
      OIDC suite for M-G8; the server battery and the security sweeps
      at the landing); the evidence diff per key with both numbers.
      REVIEW: OPUS on the product files (the G115 and the G705 ruling
      by ruling), sonnet on the test files.
      (THE Z2 HALF DONE, 2026-12-02 02:20, BY THE Z2 LANE, in its own
      clone of the branch, HEAD 48571b22 (one ledger commit past the
      9be80db2 the brief names); the code at 94c28c59 in the clone (the
      worktree never edited, nothing pushed): 47 test files, 164
      insertions and 148 deletions, no product file. THE READING BEFORE,
      on the lane's OWN JSON (`$TMPDIR/fls-issues-before.json`, at
      48571b22): 154 gosec findings in 47 test files (the born
      `flg-R4.json`: 203 in 49), RECONCILED by file and line through
      the diff hunks of the five landings that touched the package's
      test files since the birth (14241fb0 the usage-view plane,
      5139e546 the env planes, a0a4b9c9 the context class, 2638c98c
      mechanical, 817ee904 resources; `fls-z2-reconcile.txt`): STAYED
      69 (the same line), MOVED 84 (line shifts; every file's tally
      closed on both sides), GONE 50 (48 G104 and 2 G301, every one
      removed by 817ee904: the 14 `io.Copy` plus `Close` pairs of
      `it_oidc_test.go` behind its `drainBody`, the bare `MkdirAll`
      plus `WriteFile` pairs of `it_auth_test.go` behind its
      `writeTestConfig`, the `rows.Close()` of `it_metrics_test.go` and
      `it_snapshot_security_test.go`, the `rj.Write` and `fw.Write` of
      `it_tus_test.go` behind `writePart`, two lines of
      `tus_internal_test.go`; `fls-z2-gone-attribution.txt`), NEW 1
      (the G301 of `writeTestConfig` itself, `it_auth_test.go:559`):
      203 = 69 + 84 + 50 and 154 = 69 + 84 + 1; two files left the
      list (`it_metrics_test.go`, `it_snapshot_security_test.go`). By
      rule on the lane's reading: G104 51, G306 25, G301 22, G304 15,
      G703 14, G124 10, G101 7, G204 6, G122 1, G201 1, G202 1, G710
      1. THE FIXES (154 = 87 fixed plus 67 under 59 directives): G104
      51 in the close form: 39 `defer x.Body.Close()` right after the
      error check (at the three `it_case_collab_test.go` sites, whose
      `Do` error the code discards, in the bare close's place after
      the status check: govet's httpresponse refuses a defer that is
      the next statement after the `Do`); 6 explicit discards with
      their reason (inside loops: `it_auth_pen_test.go:115`,
      `it_mode_none_gate_test.go:166`, `it_tus_test.go:623`; where a
      defer would be wrong: `penSubscribe` at `it_auth_pen_test.go:142`,
      the body going to a reader goroutine; the capture listener's
      accept loop at `it_analytics_test.go:359`; the MCP listening
      stream at `it_mcp_test.go:209`, closed at once because it stays
      open server-side and a defer would hold it through the
      full-client flow); 2 in `t.Cleanup` closures (`_ = ln.Close()`,
      `_ = d.Close()`), 1 in the `once` closure (`sseReader.close`),
      3 CHECKED closes of the written multipart writer (`mw.Close()`
      in `it_tus_test.go`, the file's `writePart` precedent: the
      boundary is part of the fixture). G306 15 and G301 20 as the
      literals 0600 and 0750 (the test's own temp files and
      directories; no product code of the package or of the plugin
      host reads a mode, read). G201 1 BOUND, not suppressed
      (`it_triage_test.go:640`: the case id through `e.dbh.Rebind` and
      a placeholder; the spec was silent on a test's bound value, and
      a real fix outranks a directive). THE 59 DIRECTIVES, each in the
      parsed form with its rule id, its fact and its ruling: G304 15
      (the test's own path: a `t.TempDir()` child, a committed
      fixture or golden), G703 14 (the seven plugin-binary lines,
      naming G306 too; `plugins.yaml`; the six fixture-server lines
      of the three remoteimport files, the leading-slash Clean join
      named), G124 10 (a request's cookie, no attributes on the wire
      side), G101 7 (`adminToken`, `scrapeToken`, `whSecret`: fixture
      credentials for the local test server, never deployed; the
      redaction test's DSN config, which must carry a password; the
      hostile IdP's discovery document; the "url userinfo" case's
      https://u:p@x.test/ in the validation matrix, read by gosec as a
      password in a URL, the hostile input the validator refuses; the
      "plugin grants" census label's directive REMOVED by the review,
      the key renamed), G204 6 (five `go build` of a
      plugin of this repository into the test's temp dir; chromium
      found on PATH by name), G306 7 (the plugin binaries, written
      executable so the host can run them) and 3 (the committed
      goldens: 0644 the repository's file mode), G301 2 (the testdata
      directories the goldens live in), G202 1 (the test's own table
      list), G710 1 (the fake IdP's redirect to the callback the
      server under test sent), G122 1 (the test's own `WalkDir` over
      the repository's web sources). M-G8, THE TEST HALF:
      `TestOIDCProxySecureCookies` finds the callback's deletion
      cookie (empty value, MaxAge below zero) and asserts its Secure
      flag: RED on this copy alone, as it must be (the product half
      is Z1's `routes_oidc.go:268`; `fls-testf-D-oidc-mcp.log`, the
      batch's one red at `it_oidc_test.go:808`), GREEN with that line
      applied on a SCRATCH edit of the clone, reverted at once and
      never committed (`fls-testf-MG8-pair-scratch.log`: ok
      30.800s). THE ORACLES: M-G1 the lane's JSON after
      (`fls-issues-after.json`) reads ZERO gosec findings in the
      zone's files; the package key reads 22, Z1's residue alone in
      ten product files (the same 22 as before the lane: 176 minus
      154); the JSON's total 1972 to 1818, exactly the zone's 154, so
      no other key moved. M-G5 no `Report.Warnings`, no nolintlint
      finding in the zone (the nine listed are the e2e files' own,
      outside it), every directive carrying its rule id and its
      ruling; the guard RED under a planted void directive, naming
      file and line before the linter runs (`fls-guard-planted.log`:
      `it_obs_test.go:486`, "nothing linted"), the file restored
      byte-identical; the guard alone over the tree: 0 void. M-G6 the
      committed `scripts/lint-baseline.txt` untouched by the lane;
      the copy `$TMPDIR/fix-lint-gosec-baseline.txt` lowered by
      `write` (refused nothing: `fls-baseline-write.log`) by the one
      line `internal/server gosec 176` to `22`, 1972 to 1818 findings
      in 184 keys; `LINT_BASELINE=<the copy> just lint` GREEN
      (`fls-lint-gate.log`: "lint-baseline: green: 1818 findings in
      184 keys, none above the baseline (the copy, 2026-12-02)").
      M-G7 the touched families through `just testf`, the web bundle
      built first (`just web`, `fls-web-build.log`), every log under
      `$TMPDIR/fls-testf-*.log`: A `ok 149.273s` (`it_analytics_test.go`,
      `it_auth_fixes_test.go`, `it_auth_pen_test.go`, `TestMain`);
      B `ok 512.684s` (`it_auth_test.go`, `it_case_collab_test.go`,
      `it_users_test.go`); C `ok 124.137s` (`it_cifeedback_test.go`,
      `it_defectauto_test.go`, `it_notify_test.go`, `it_plugins_test.go`:
      the plugin binaries ran from their 0750 directories); D
      `FAIL 264.720s`, its one red the M-G8 line (`it_mcp_oidc_test.go`
      and `it_mcp_test.go` green, `it_oidc_test.go` otherwise green);
      E `ok 131.105s` (`it_milestone_field_drift_test.go`,
      `it_milestones_api_test.go`, `it_mode_none_gate_test.go`);
      `it_obs_test.go` alone `ok 63.448s`; Fb `ok 53.232s`
      (`it_detectors_test.go`, `it_documents_test.go`,
      `it_files_isolation_test.go`, `it_prefill_isolation_test.go`,
      `it_reports_test.go`); F6 `ok 31.039s` (`it_defectview_d0_test.go`,
      five of its six); G red on three pre-existing reds, its other
      tests green (`it_remoteimport_failure_test.go`,
      `it_remoteimport_identity_test.go`,
      `it_remoteimport_stream_test.go`, `it_remoteimport_test.go`,
      eight of `it_orgs_tenancy_test.go`); H `ok 119.427s`
      (`it_plugin_detectors_test.go`, `routes_plugin_gen_test.go`); I
      `ok 286.815s` (`it_schedules_test.go`,
      `it_security_sessions_test.go`, `it_security_usercontent_test.go`,
      `it_tls_trust_test.go`); J `ok 44.522s` (`it_serverless_test.go`,
      `it_storage_ops_test.go`, `it_templates_test.go`, `it_test.go`,
      `tus_internal_test.go`); K red on five waits under the box's
      load (load average 5.9, the other lanes' runs), `it_tus_test.go`
      and the rest green; the five ALONE `ok 12.131s`
      (`fls-testf-K2-triage-tracker-alone.log`:
      `TestTriagePrefillValueCannotInjectURLStructure`,
      `TestTriageVerifyWindowIgnoresPreFixFailures`,
      `TestTriageScopeOnlyVerifiedWindow`, `TestTrackerWebhookFloodGuardE2E`,
      `TestTrackerConfigLayeringE2E`): attributed to the load; L red
      on two pre-existing golden drifts, `it_visibility_test.go` and
      `openapi_test.go` green. THE PRE-EXISTING REDS, each proven by
      the HEAD A/B (the lane's diff stashed, the same test alone, the
      same message; named, not fixed, outside the zone):
      `TestDefectD0AbsorbAttach` HANGS at HEAD and on the lane's tree
      alike (`fls-testf-F3-d0-HEAD-ab.log`: the 8m timeout at
      48571b22; `fls-testf-F2-d0-alone.log`: 25m on the lane's tree;
      the test's goroutine sits in `triageEnv.put` on `client.Do`, a
      server goroutine on `database/sql.(*DB).conn`: a request
      blocked on the pool; the lane's edit in that file is one
      trailing comment), and its two siblings' reds in the same
      batches appeared only while it ran in parallel (the pair green
      alone on both trees: HEAD `ok 6.207s`, the lane's `ok 6.572s`);
      `TestOrgStampLaneInventory` (the inventory gap on
      `/api/v1/config/link-types`, unclassified),
      `TestOrgsCrossOrgRouteSweep` (no sweep seed for
      `/defects/{id}/fingerprints/{fingerprint}`) and
      `TestOrgsAttachmentRefOrgStampSweepSurvival` (org-B usage
      `blob_bytes` without the attachment's 37 bytes), the same three
      at HEAD (`fls-testf-G2-orgstenancy-HEAD-ab.log`);
      `TestAPIVersionFixtureGate/2026-11-09` (the case-history body
      drifts without a version bump) and `TestUIPathsSubsetOfGolden`
      (`DELETE /api/v1/projects/*/grouping-presets` and the
      styleguide's `GET /api/v1/login`: UI paths absent from the
      golden), identical messages on both trees (`fls-testf-L2-...`,
      `fls-testf-L3-...`). ALSO OUTSIDE THE ZONE, named: `internal/server
      contextcheck 1` (`routes_plugin.go:1292`, a product line, not
      this class's); the lint gate's standing `//nolint:gosec // see
      the comment above` at `it_detectors_test.go:251` (parsed,
      lawful, not the lane's: left as found) and the older `// #nosec
      G304 --` at `baseline_db_test.go:91` (not a `//nolint`, the
      guard does not read it: left as found); the linter's lock
      collided with the lane beside it ("parallel golangci-lint is
      running"), retried until free, nothing killed. `gofmt -l` clean
      on the 47 files, `go vet ./internal/server/` clean, the
      vocabulary gate OK (3008 files), no em-dash on an added line
      (0). STOPPED BEFORE THE REVIEW (sonnet on the test files, the
      master's.)

      (THE Z1 DONE NOTE, 2026-12-02, on the clone `lg1-clone` over
      `48571b22`: two commits, `ac986ab4` the ten product files and
      `a1eb3876` one NEW test file outside the zone (named below), the
      lane identity Tobias Burgherr with the bot's GIT_ variables unset.
      THE RECONCILIATION: the born JSON's 26 in 11 files read 22 in 10
      files on this tree (`fls-z1-before.json`, 1972 in 184 keys, the
      master's HEAD reading; the table `fls-z1-reconciliation.txt`):
      `routes_storage.go`'s four G104 (born :552, :557, :570, :575) GONE,
      paid by the resources class on its cross-class lines; fourteen
      MOVED by the four landings' line shifts (`routes_oidc.go` +1,
      `routes_plugin.go` +117, `routes_remoteimport.go` +9,
      `routes_reports.go` +16, `routes_schedules.go` +8, `routes_ui.go`
      -6, `server.go` +64, `tus.go` :948 and :1081 +5); eight at the
      born line (`middleware_compress.go:206`, `routes_admin.go:378`,
      `tus.go` :217, :228, :688, :695, :744, :750); none new. By rule:
      G104 9 to 5, the rest as born. THE FIXES, by file, each directive
      on its reported line with its rule id and `(fix-lint-gosec,
      R-LG-n)`: `server.go` :1033 the G115 FIRST, the cap compared in
      `uint64` (`f.UncompressedSize64 > uint64(s.cfg.Limits.MaxFileBytes)`),
      the widening itself under `G115: the cap is positive by
      construction (config.applyEnv refuses a non-positive upload limit
      on every load path)` (R-LG-1); :968 and :988 `_ = part.Close()`
      and :1045 `_ = rc.Close()`, read-side closes inside loops, the
      reason on the line (R-LR-1). `tus.go` :217 and :228 the staging
      directories 0750 (R-LG-3); :688, :744, :953 `G304: id is tusd's
      own minted upload id (filestore uid.Uid; the hook's FileInfo, or
      the .info beside a directory entry recoverStaged filtered through
      tusIDRe)`, :1086 `G304: id is the staging directory's own entry
      name after recoverStaged's tusIDRe check` (R-LG-4);
      :695 and :750 `_ = f.Close()`, read-side (R-LR-1). `routes_oidc.go`
      :243 the state cookie `G124: Secure is conditional by design:
      set whenever the externally visible scheme is https (oidcSecure:
      the operator's base_url when set, else the request's own TLS), off
      only for the http development mode`; :271 the DELETION cookie
      GIVEN `Secure: s.oidcSecure(r)` (the add-security-gates parity
      follow-up closed), `G124: Secure is the state cookie's own
      conditional by design` (R-LG-8). `middleware_compress.go` :206
      `G705: buf holds the handler's own response bytes buffered below
      the threshold, passed on byte for byte`; `routes_admin.go` :378
      `G705: the config export, a YAML document served as
      application/yaml; charset=utf-8 under the securityHeaders nosniff
      baseline`; `routes_ui.go` :263 `G705: the embedded UI bundle's own
      bytes (web.Dist, an embed.FS) under the suffix allowlist's
      content type, nosniff and the shell CSP`, :425 `G705: the 404
      page's two request-derived parts (the path, the JSON payload)
      each pass htmlTextEsc before the template; text/html under
      nosniff, no-store and the shell's uiBaseCSP`; `routes_reports.go`
      :1021 `G705: the synthesizer's own JSON (json.Marshal output over
      the run's snapshot) served as application/json; charset=utf-8
      under the securityHeaders nosniff baseline; no
      Content-Disposition on this data plane (the attachment download
      plane serves the stored bytes with attachment and nosniff)`
      (R-LG-8). `routes_remoteimport.go` :639 and `routes_schedules.go`
      :633 L4's line extended to `//nolint:contextcheck,gosec // <L4's
      reason verbatim>; G118: the run's context is the server's root
      (s.imports.ctx), the background fallback a lifetime the
      registry's job owns under its lease and heartbeat` (R-LG-8).
      `routes_plugin.go` :701 `G304: the operator's configuration: root
      is plugins.yaml's dir (an absolute path validated at load), n a
      directory entry's own single-segment name, the manifest a
      constant name` (R-LG-4). THE KEYS: `internal/server gosec` 176
      to 154 on the copy `fix-lint-gosec-baseline-z1.txt` (the lane's
      own name beside Z2's); the 154 left are Z2's, every one in a
      test file; the evidence diff (`fls-z1-evidence.diff`) is that
      one line. THE ORACLES, logs under `$HOME/.tmp-ci/fls-z1-`:
      M-G1 the final full run reads 0 gosec in the zone's eleven files
      (`fls-z1-final-lint.log`). M-G2 `TestZipClaimedSizeAboveMaxInt64Refused`
      RED at HEAD, `claimed-size zip = 400, want 413: map[error:bad-zip
      message:unexpected EOF status:400]` (the claim passed the cap and
      fell to the reader's EOF; `fls-z1-mg2-red-HEAD.log`), GREEN after
      (`ok 6.048s`, again `5.819s`; `fls-z1-mg2-green.log`), RED again
      under the mutant that restores the int64 comparison
      (`fls-z1-mg2-mutant.log`); `TestZipClaimedSizeMaxInt64Refused`,
      the signed-boundary control, passed at HEAD too. M-G4 `just
      testf '.' ./cmd/testorama-srv` `ok 18.652s` (`fls-z1-mg4-srv-startup.log`).
      M-G5 the package after: `Report.Warnings` empty, no nolintlint
      finding (`fls-z1-after-pkg.json`); the tree's nolintlint 37
      before and after; the void form planted at `tus.go:657` fails the
      guard in 3s naming file and line, `nothing linted`
      (`fls-z1-m5-guard-void.log`), the file without it green
      (`fls-z1-m5-guard-clean.log`); gosec's G124 reads at the
      composite literal's brace, so the two G124 directives sit on the
      `http.SetCookie` lines (:243, :271), where nolintlint finds them
      used. M-G6 the committed file and script unchanged by the lane
      (`git diff --quiet 48571b22 HEAD`); the verdict names the copy.
      M-G7, each `just testf` on `./internal/server`: server-upload
      `ok 8.818s`; oidc `ok 101.483s`; ui-shell ten `ok 30.977s`;
      config-export `ok 24.268s`; compress `ok 1.118s`; plugin-reload
      `ok 52.928s`; reports-documents `ok 37.550s`; tus `ok 67.713s`
      (the third run at load 2.95, HEAD's `ok 70.760s` beside it; the
      first two runs red under the Z2 lane's concurrent race run at
      951 percent CPU: `TestTusPoolTeardownStress`,
      `TestTusPoolShutdownMidDrain`, 503 org-resolution-unavailable,
      and all four red tests `ok 34.450s` in isolation,
      `fls-z1-testf-ab-mine.log`); PRE-EXISTING, attributed by the HEAD
      A/B: `TestUIPathsSubsetOfGolden` red at HEAD too (the web lane's
      path drift: `grouping-presets`, the styleguide fixtures'
      `/api/v1/login`), and the remoteimport-schedule family red at
      HEAD as a whole (5 tests, `never reached "done" within 20s`,
      `fls-z1-testf-remoteimport-schedule-HEAD.log`), red at mine
      twice with a shifting set, this machine's load, never the two
      comment-only edits. M-G8's product half: the parity test
      `TestOIDCProxySecureCookies` extended in a SCRATCH edit (the
      callback's `OIDCStateCookie` with the empty value and `MaxAge < 0`
      must be Secure behind the https proxy) RED at HEAD (`state
      deletion cookie Secure=... Max-Age=0; HttpOnly; SameSite=Lax
      ... must be true`, `fls-z1-mg8-HEAD.log`), GREEN at mine (`ok
      24.106s`, `fls-z1-mg8-mine.log`); the scratch reverted, the test
      half is Z2's, the extension's text kept for it in
      `fls-z1-mg8-scratch-it_oidc_test.go`. THE ROUTE: `write` on the
      copy refused nothing (`1950 findings in 184 keys`, `48571b22`
      then `a1eb3876`), `LINT_BASELINE=<the copy> just lint` `green:
      1950 findings in 184 keys, none above the baseline` naming the
      copy (`fls-z1-final-gates.log`); the vocabulary gate `OK`; no
      em-dash on an added line; gofmt clean. BLOCKED: none. ONE READING
      CORRECTED for the opus review: `routes_reports.go:1021` (born
      :1005) is NOT a stored artifact's response, as design 3.8 reads
      it; it is `serveSynthesized`'s JSON data file (`snap.Data`'s
      marshal output) under `application/json; charset=utf-8`, the
      `securityHeaders` nosniff baseline (middleware_headers.go, mounted
      outermost at server.go:637), and no Content-Disposition, which
      this data plane never sets (the attachment download plane sets
      attachment and nosniff for the stored bytes, routes_reports.go
      :570 to :574). No XSS reaches a browser from it: ruled a
      directive naming what is served, not a security fault; the
      review rules it. OUTSIDE THE ZONE, named and not fixed: (1) the
      NEW test file `internal/server/it_zip_claim_test.go` (commit
      `a1eb3876`), M-G2's oracle, lint-clean on every linter (its two
      field-width conversions under R-LG-1's directive), disjoint from
      Z2's 49 files: the master lands it by pathspec or hands it to
      Z2; (2) `internal/storage/fs.go:85` creates the SAME tus staging
      directory, the fs-rooted default, at 0755 while tus.go's override
      and TMPDIR fallback now read 0750: Z7's site (design 3.4 names
      `:85`), wave 4's; (3) `routes_storage.go`: zero findings on this
      tree, untouched.)
- [x] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). ZONE Z3
      STARTED (2026-12-02, the master): Z3 and Z4 beside each other,
      two lanes on GLM, visible, in their own clones on 9b119110
      (mechanical, resources and context have visited Z3 and Z4;
      context has no Z4 wave). The lanes read their class findings on a
      FRESH linter cache (the spec fix-lint-gate-fresh-cache). The
      reports owed at `_work/briefs/impl-lint-gosec-z3.report.md` and
      `_work/briefs/impl-lint-gosec-z4.report.md`; the sonnet review
      after the Claude limit lifts (14:10).
      (144 findings, 43 files; 20 product, 23 test): the G602 at
      `internal/commands/verbosity.go:283` (read: a real index or a
      stated bound) and Z3's one G115, `cmd/testorama/upload_url_e2e_test.go:376`
      (a fixture, `buf[i] = byte(i * 31)`: the bound stated; sonnet),
      `internal/commands/upload.go`
      (8 G304: the user's own paths, named), `full/setcmd.go` 9 (the
      walk at `:308`: the ownership or the root-scoped form; the modes
      at `:418`, `:421`, `:428`, `:432`), `internal/commands/full/offline.go`
      and `full/query.go` (the opener's argv: the URL validator named
      or BLOCKED), `full/serve.go` (`:279` G102 by design, named;
      `:388` G710 read against "No open redirects"), `full/login.go`
      (`:192` G117 the request's own body over TLS; `:539` G101 a
      label), `full/mcp.go:68` (G706: the structured form first),
      `run.go:500` (G306 0600, G703 the state file's owner named),
      `tus.go` (3), `watch.go` (3), `full/urlsource.go` (6), and the
      test files (`cmd/testorama/autodiscovery_e2e_test.go` 9,
      `e2e_test.go` 8, `testo_e2e_test.go` 8, `full/setcmd_test.go` 8,
      `internal/commands/tus_test.go` 8, `discovery_test.go` 6, the
      rest). ZONE Z4 (47 findings, 13 files): `internal/query/collab.go`
      13 and `internal/snapshot/import.go` 7 (G104: the close form),
      `resolve.go` 3, `settings.go` 2, `requirements.go:73` (G101: the
      SQL constant's word, named); the test files
      (`import_security_test.go` 5, `case_fields_golden_test.go` 3,
      `compare_test.go:588` the memory readings' bound, the two digit
      runes of `virtual_resolution_test.go`, ...); NOT
      `readpaths_baseline_test.go` if held (task 6). ORACLE: M-G1 (Z3
      and Z4 by file; the five keys read zero on the copy); M-G2 where
      a bounds check was ruled; M-G3 for a handled product error;
      M-G5; M-G6; M-G7 (`just testf '.' ./internal/commands/...`,
      `./cmd/testorama` with the e2e fixture's bound, `./internal/query`,
      `./internal/snapshot`); the evidence diff per key. REVIEW: OPUS
      on the product files, sonnet on the tests.
      (THE Z3 HALF DONE, 2026-12-02, BY THE Z3 LANE, in its own clone of
      the branch, HEAD f586aa15 (one ledger commit past the d353c469 the
      brief names); the code at b5e3ccf5 in the clone (41 files changed
      plus one NEW test file `internal/commands/full/config_export_test.go`,
      220 insertions and 138 deletions; the worktree never edited, nothing
      pushed). THE READING BEFORE, on a FRESH linter cache (the spec
      fix-lint-gate-fresh-cache, R-C1: `GOLANGCI_LINT_CACHE` an empty
      dir; `lg3-born.json`, 1626 findings in 161 keys, that spec's own
      fresh number): 141 gosec findings in 41 files (the born
      `flg-R4.json`: 144 in 43), RECONCILED by file, line and rule
      (`lg3-logs/z3-reconciliation.txt`): STAYED 97, MOVED 44 (line
      shifts), GONE 3 (`full/groups.go:481` and `usage_render.go:24`,
      two G104 paid by the resources class 1904d6c0; `full/serve.go:279`,
      the G102, left when the context class 6ec8df71 replaced
      `net.Listen` with `listenCfg.Listen`, which gosec's G102 does not
      read: nothing left to direct); 144 = 97 + 44 + 3. By rule: G304
      33, G306 30, G204 27, G104 22 (born 24), G301 15, G703 4, G122 2,
      and one each of G302, G710, G706, G602, G117, G115, G107, G101;
      product 56 in 18 files, test 85 in 23. THE FIXES (141 = 67 fixed
      plus 74 under 70 directives, each in the parsed form with its rule
      id, its fact and `(fix-lint-gosec, R-LG-n)`; `lg3-logs/census.txt`):
      G104 22: `full/config.go` :78 to :84, the four stdout writes,
      HANDLED through one checked write (M-G3: `TestConfigExportSurfacesStdoutWriteError`,
      four formats, RED at HEAD `configExportCmd returned nil for a dead
      stdout`, `lg3-logs/mg3-red-HEAD.log`; GREEN after `ok 1.128s`,
      `mg3-green.log`; the control row green on both trees), a product
      behaviour change by design 3.3 (a lost stdout now exits non-zero);
      `full/urlsource.go` :137, :147, :155, :167, :189, :207 and
      `full/job.go` :34, :39, :44, :48 `_ = x.Close()` with the reason on
      the line (abort paths returning their own error; :207 the success
      path's release, a read-side close and the staged file's removal);
      the tests in the close form (`testo_e2e_test.go` :983, :994 and
      `mcp_e2e_test.go:527` a `defer` after the error check;
      `upload_duplicates_test.go` :76, :81 one `defer rows.Close()`, the
      two bare closes gone; `tus_e2e_test.go:56` `_, _ = rng.Read`,
      math/rand never fails; `verbosity_test.go:394` and
      `runstatus_test.go:495` `_ =` with the reason). G306 29, G301 14
      and G302 1 as the literals 0600 and 0750 (the tests' own files;
      `testo_e2e_test.go:41` the bash fixture 0600: read by bash, never
      executed by path). G706 1: `full/mcp.go` :68 (and :60, the same
      concatenation) in the structured form, no directive needed. THE
      MODES, product (R-LG-3; M-G4: the package `ok 200.970s`,
      `cmd/testorama-srv` `ok 80.235s`; the modes as the built binary
      leaves them, `lg3-logs/mg4-modes.log`): `full/setcmd.go` :420 and
      :431 the project file and its staged copy 0600; :302, :417, :427
      the scratch and the config dir's `projects/` 0750 (where `set
      project` creates a missing config dir, that parent is created
      0750 where it was 0755: the product's own convention reads the
      config dir 0700, export.go:222); `full/init.go:150` the starter
      config 0600. THE DIRECTIVES, 70 lines, 74 findings: G304 33 and
      G703 4 under R-LG-4 (the user's own results dir: `upload.go` 8,
      `tus.go` 3, `watch.go` 2, `upload_chunk.go:125`; the user's own
      arguments: `setcmd.go:359` the project id, `run.go` :473 the env
      file name and :500, `discovery.go:163` the env file; the
      operator's config dir in the staged copy `setcmd.go` :307, :315;
      the service's own: `credstore.go:94` the 0600 login store,
      `watch.go:1242` the journal under TMPDIR with the ref through
      `url.QueryEscape`, `upload.go:1011` the staged batch dir; the
      tests' own `t.TempDir()` paths and the committed fixtures); G204
      27 and G107 1 under R-LG-6 (the suite's own binary, git, go
      toolchain and server URL; the two openers: `offline.go` :187,
      :189, :195 with the process's own loopback listener URL,
      `query.go` :256, :258, :260 with the operator's configured API
      URL and the id through `url.PathEscape`); G122 2 beside its G304
      (R-LG-5: the user's walked results dir `tus.go:607`, the
      operator's config dir `setcmd.go:307`); G115 `upload_url_e2e_test.go:376`
      the fixture's fill byte, the bound stated (R-LG-1); G602
      `verbosity.go:283` the guarded index, the bound stated (R-LG-8);
      G117 `login.go:192` the login body by design (R-LG-8); G101
      `login.go:539` a label (R-LG-9); G710 `serve.go:394` the
      scheme-upgrade redirect whose host is the request's own Host
      header, never a parameter (R-LG-8; the probe
      `lg3-logs/g710-host-probe.log`: a Host carrying `@` or `/` is
      refused by net/http with 400 before the handler runs); G301
      `run.go:179` and G306 `run.go:500`, the user's results dir and
      its Allure environment.properties, KEPT under the directive
      naming the reader (R-LG-3; the readings corrected for the
      review, below). THE KEYS: `cmd/testorama gosec` 42,
      `internal/commands gosec` 52, `internal/commands/full gosec` 47
      DROPPED on the copy `$HOME/.tmp-ci/lg3-baseline.txt`; 1626 to
      1485 findings, 161 to 158 keys, exactly the zone's 141 and
      nothing else (`lg3-logs/evidence.diff`). THE ROUTE: the copy in
      R-C2's form (the committed header through its Born line, the
      correction line, the fresh key lines), because `write` on a
      fresh cache REFUSES the committed file on exactly the two keys
      R-C2 names (`internal/server contextcheck` 1 to 7,
      `internal/triage contextcheck` 48 to 50;
      `lg3-logs/rC2-write-refused-on-plain-copy.log`, `rC2-at-HEAD.diff`;
      the correction has not landed); on that copy `write` refused
      nothing (`lg3-logs/baseline-write.log`). THE ORACLES, logs under
      `$HOME/.tmp-ci/lg3-logs/`: M-G1 the lane's JSON after
      (`lg3-after.json`, on b5e3ccf5, a fresh cache) reads 1485 in 158
      and ZERO findings of ANY linter in the zone's files. M-G5 no
      `Report.Warnings`; nolintlint 5 tree-wide before and after, none
      in the zone; the void form planted at `run.go:164` fails the
      guard in 12s naming file and line, `nothing linted`
      (`mg5-guard-void.log`), the file restored byte-identical. M-G6
      `scripts/lint-baseline.txt` and `.sh` unchanged by the lane.
      M-G7 `just testf '.' ./internal/commands/...` `ok 13.372s` and
      `ok 200.970s`; `./cmd/testorama` with the recipe's default 20m
      `ok 136.860s`. `LINT_BASELINE=<the copy> just lint` on the
      committed tree, a fresh cache: `green: 1485 findings in 158
      keys, none above the baseline` (`lint-gate-final.log`); TWO of
      the lane's nine fresh full readings red on `internal/ingest
      gosec 105`, the R-C4 variance (37 G701 more; one at load 26 to
      29, one at 7 to 15),
      (`lint-gate-run1-ingest-outlier.log`; the second, a re-taken
      `write` on a plain copy, `rC2-write-refused-on-plain-copy.log`),
      RULED by the master while this lane ran (158fa203, outcome (a):
      the path-scoped exclusion, the key 68 to 66 at that spec's
      landing); the other seven read 68.
      `just build`, `just vet`, gofmt clean; the vocabulary gate OK
      (3034 files); no em-dash on an added line. BLOCKED: none; nothing
      held for task 6. READINGS CORRECTED FOR THE OPUS REVIEW: (1)
      `run.go:500` is no state file (design 3.4 and this task read it
      so): `mergeEnvProperties` writes the user's results tree's
      Allure `environment.properties`, renamed over the operator's or
      the framework's own file, so R-LG-3's second clause names its
      readers; one literal restores the design's 0600 if the review
      overrules. (2) `run.go:179`, the results dir given as `-d`, the
      same reading. OUTSIDE THE ZONE, named, not fixed: the R-C4
      outlier (above); the linter's lock is `os.TempDir()/golangci-lint.lock`,
      shared by every lane whatever its cache (this lane's lint runs
      took a private TMPDIR, which makes the lock private: R-C1's
      private cache alone does not); the zone's older `//nolint:gosec`
      directives in earlier forms, parsed and lawful, left as found.
      FIX ROUND 1 (2026-12-02, the Z3 lane, on the sonnet review of record,
      `_work/briefs/code-review-lint-gosec-z3.round1.md`: FIX-FIRST on three
      text-and-test items, no product behaviour change; every oracle was
      green). The clone REBASED onto 5151ef06 first: the two commits now
      43b2ea4c (the code) and e51e8ab7 (this note), the patch identical
      but for serve.go's hunk header (the server's Close, 5bf61b23, put 39
      lines above the G710 directive, which is at `serve.go:433` on the
      rebased tree; every other line reference in this note unmoved: only
      `serve.go` and `serve_stop_test.go` moved in the zone). F1, the
      reconciliation's split above corrected: STAYED 97, MOVED 44, 144 =
      97 + 44 + 3, recomputed from the lane's own `R4-z3.tsv` (144)
      against `born-z3.tsv` (141) by multiset of file, line and rule (the
      born-only 47 against the mine-only 44, matched by file and rule: 44
      moved; 3 gone, the same three; 0 new); the same two figures in the
      lane's report are corrected by its FIX ROUND 1 section. F2,
      `TestConfigExportSurfacesStdoutWriteError` reads the ambient config
      dir no more: its body's first line
      `t.Setenv("TESTORAMA_CONFIG_DIR", t.TempDir())`, the control row's
      form. The reviewer's scenario reproduced WITHOUT the line: a broken
      `testorama.yaml` under an ambient TESTORAMA_CONFIG_DIR turned the
      test RED against the FIXED code for an unrelated reason, `the error
      does not name the export's write: config: testorama.yaml: yaml: ...`
      four times (`lg3-logs/fix1/f2-immunity-B-mutant.log`); WITH the line
      the same dir leaves it GREEN (`f2-immunity-A-fixed.log`). The oracle
      holds: with the F2 test, HEAD's `config.go` (the four discarded
      writes) RED `--- FAIL: TestConfigExportSurfacesStdoutWriteError`,
      four times `config_export_test.go:40: configExportCmd returned nil for
      a dead stdout, want the write's error`, `FAIL ... 0.208s`
      (`f2-red-HEAD.log`); the fixed `config.go` GREEN `ok ... 1.139s`
      (`f2-green.log`). F3, the comments corrected (`config.go` above the
      checked write, `config_export_test.go` the header): the silent exit
      0 was real for a write that RETURNS an error (ENOSPC on a full disk,
      EIO); a closed pipe on fd 1 ends the process by SIGPIPE before the
      write returns; the test's pipe is not fd 1 and returns EPIPE, which
      is why the test is valid. Only the prose claimed too much. THE GATES,
      on the rebased tree with the three edits (logs under
      `lg3-logs/fix1/`): `just testf '.' ./internal/commands 10m` `ok
      12.704s` (`testf-commands.log`); `just testf '.'
      ./internal/commands/full 20m` `ok 184.464s` (`testf-full.log`); `just
      vet` exit 0 (`vet.log`); gofmt 0 files; `just lint` with the lane's
      copy on a FRESH cache (private TMPDIR): RED on 46 keys, EVERY one
      "fell without the file being lowered" (counts other lanes lowered
      after the copy was taken: mechanical Z7, resources Z6, the server's
      Close), 0 new, 0 higher, 0 in the zone's three packages, 0 findings
      of any linter in the zone's files (1341 tree-wide; `lint-gate.log`);
      the vocabulary gate `vocab: OK`; `openspec validate fix-lint-gosec
      --strict` valid. Files: `config.go`, `config_export_test.go`, this
      note.
      (THE Z4 HALF DONE, 2026-12-02, BY THE Z4 LANE, in its own clone
      of the branch, `$HOME/.tmp-ci/lg4-clone` over `f586aa15` (the
      brief named `d353c469`: one ledger commit past it,
      `openspec/FOLLOWUPS.md` only); the code at `16bcd2f6` in the
      clone (8 files, 16 insertions and 16 deletions; the lane identity
      Tobias Burgherr, the bot's GIT_ variables unset; the worktree never
      edited, nothing pushed). THE READING BEFORE, on a FRESH private
      cache (`$HOME/.tmp-ci/lg4-born.json`, 12:52 to 12:58, load 12 to
      20; `lg4-logs/lg4-born.stderr`): 1663 findings in 161 keys (the
      committed file reads 1618: the three keys of the fresh-cache
      spec's reading, `fix-lint-gate-fresh-cache` R-C3 and R-C4, named
      under the route below); the zone 20 gosec findings in 8 files (the
      born `flg-R4.json`: 47 in 13), RECONCILED by file and line
      (`$HOME/.tmp-ci/lg4-logs/lg4-reconciliation.txt`): GONE 27, every
      one a G104 on a bare `Close()` that `1904d6c0` (fix-lint-resources
      task 2, Z4) replaced with the close form, proven by that commit's
      diff (`collab.go` 13, `resolve.go` 3, `settings.go` 2,
      `dashboards_test.go` 2, `internal/snapshot/import.go` 7); MOVED 5
      (`import_security_test.go` :63 to :64, :73 to :74, :85 to :86 (the
      `errors` import line above); :506 to :499, :518 to :511 (the two
      helpers' shorter bodies), the same commit); STAYED 15 at the born
      lines; 47 = 27 + 5 + 15 and 20 = 5 + 15. By rule on this reading:
      G104 6, G115 4, G304 3, G101 2, G301, G306, G302, G703, G122 one
      each. The keys as committed: `internal/query gosec` 14 and
      `internal/snapshot gosec` 6 (born 34 and 13). THE FIXES (20 = 7
      fixed plus 13 under 10 directives): G104 6, read-side closes
      inside loops, `_ = rows.Close()` with its reason on the line
      (R-LG-2, the close form R-LR-1): `readpaths_baseline_test.go:298`
      (the drained rows of a SELECT, `rows.Err` checked above, one close
      per pass of the best-of-five loop), `import_security_test.go`
      :64, :74, :499 (before the Fatal) and :86, :511 (per table inside
      the loop). G302 1 FIXED, the literal:
      `readpaths_baseline_test.go:318` 0o644 to 0o600 (the test's own
      report file; R-LG-3). THE 10
      DIRECTIVES, each on its reported line, in the parsed form with its
      rule id and its ruling: `requirements.go:73` G101 (the product
      file's one): a SQL constant of the coverage projection; the match
      is the NAME (`reqPassedSub`, its word Passed against gosec's
      credential pattern `pass`) and the SQL text's entropy under that
      name, never a credential (R-LG-9); `case_fields_golden_test.go`
      :71 G301 and :74 G306: the committed golden and its directory
      (`web/tests/fixtures/case-fields.json`, tracked in the
      repository): the tree's modes 0755 and 0644 kept for the web test
      runner and the repository (R-LG-3; Z2's landed precedent for
      committed goldens), :80 G304: the test's own committed golden, a
      repository-relative constant (R-LG-4); `compare_test.go:588`
      G115 twice under ONE directive: `runtime.MemStats.HeapAlloc`, the
      process's live heap in bytes, far below MaxInt64 on any host, a
      signed difference wanted (R-LG-1); `props_cast_lint_test.go:70`
      G122 and G304 under one directive: the walk over the repository's
      own checkout (root `..`), which no network client writes, the path
      the WalkDir itself handed the callback (R-LG-5, R-LG-4);
      `readpaths_baseline_test.go:318` G304 and G703 under one
      directive: `$TESTORAMA_READPATHS_REPORT`, the operator's own
      evidence path, unset in CI (R-LG-4); `virtual_resolution_test.go`
      :130 and :131 G115: the seed loop's index, 1 or 2, a digit rune by
      construction (R-LG-1); `hostile_corpus_test.go:95` G101 (Password
      in URL): the hostile corpus's credentialed-lane `base_url`, the
      attacker's input the lane guard refuses (`isBadTracker`) and the
      test asserts never lands (R-LG-9). THE ORACLES, logs under
      `$HOME/.tmp-ci/lg4-logs/`: M-G1 the AFTER JSON on a fresh cache
      (`$HOME/.tmp-ci/lg4-after.json`, 13:20) holds ZERO gosec finding
      in the zone's files and ZERO nolintlint; the tree's nolintlint 5
      before and after; `Report.Warnings` empty; the JSON's total 1663
      to 1643, exactly the zone's 20, no other key moved
      (`lg4-after-keys.txt` against `lg4-born-keys.txt`). M-G2: no
      product G115 in the zone (the four are test fixtures under
      R-LG-1's nolint stating the bound): no bounds check owed, no
      red-first test. M-G3: no product G104 handled (the six are
      read-side test discards with their reason: no mutant by the
      oracle's letter). M-G4: no product mode tightened (the one literal
      is a test's own file; the package green, below). M-G5 the guard
      RED under the void form planted at `compare_test.go:588`, naming
      file and line, "nothing linted", in 3 s (`lg4-m5-guard-void.log`),
      the file restored byte-identical; the guard alone over the tree:
      0 void. M-G6 `scripts/lint-baseline.txt` and `.sh` untouched
      (`git diff --quiet HEAD` on both). M-G7 the families through `just
      testf`, the logs `lg4-testf-*.log`: `./internal/query` F1 `ok
      78.966s` (`TestCaseFieldsGolden`, `TestNoPropertyTextCast`,
      `TestVirtual*`, `TestPairTransitionTable`), F2 `ok 75.270s`
      (`TestCompare*`, the memory bound among them), F3 `ok 95.588s`
      (`TestRequirement*`, `TestReq*`), F4 `ok 133.229s`
      (`TestReadPathsBaseline`); `./internal/snapshot` whole `ok
      341.586s` (20 tests, at load 20); the whole query package ONCE at
      the end, twice: the first CUT at the 25 m ceiling
      (`lg4-testf-Q-whole.log`: `panic: test timed out after 25m0s`,
      ten tests running at the cut,
      no `--- FAIL` before it; load 17 to 37, the other lanes' runs),
      the second `ok 1257.053s` (`lg4-testf-Q-whole-2.log`, 225 tests,
      started at load 7.8; the manifest's quiet reading 849.669 s).
      `just build`, `just vet`, gofmt, the vocabulary gate (3034 files)
      green (`lg4-build.log`, `lg4-vet.log`, `lg4-gofmt.log`,
      `lg4-vocabulary.log`); no em-dash on an added line (0).
      THE ROUTE, on a fresh cache: `write` on the copy of the committed
      file REFUSED on exactly two keys, both outside the zone and both
      the fresh-cache spec's own (`lg4-write-fresh.log`): `internal/server
      contextcheck: counted 7, recorded 1` and `internal/triage
      contextcheck: counted 50, recorded 48` (R-C3's residue, the context
      class's; R-C2's one-time correction the master's at the landing);
      nothing written. The copy `$HOME/.tmp-ci/lg4-baseline.txt` then
      BUILT as `write` writes a key that fell to zero
      (`lg4-baseline-build.log`): the committed file with its two zone
      keys dropped, `internal/query gosec 14` and `internal/snapshot
      gosec 6`, and one Regenerated line; 161 keys to 159; the diff
      against the committed file is those two lines and that one line,
      nothing else. THE GATE, `just lint` with the copy on a fresh cache
      (`lg4-lint-gate.log`, 1643 issues): RED on THREE keys, every one
      outside the zone and every one named by the fresh-cache spec: the
      two above and `internal/ingest gosec: counted 105, recorded 68`
      (R-C4's G701 variance: 39 G701 in `internal/ingest`, 37 of them
      the spec's own list); every other key within the copy, none fell,
      the zone's two absent and counting zero. THE VARIANCE in this
      lane's five fresh readings: `internal/ingest gosec` 105 three
      times (loads 12 to 20, 6 to 15, 16 to 17) and 68 twice (loads 13
      and 19): data for R-C4's experiment, not this class's. A SCRATCH
      reading, NOT the evidence (`lg4-lint-gate-rc2-scratch.log`): the
      copy with R-C2's correction applied to the three keys in a
      scratch copy, 1606 issues, RED on `internal/ingest gosec` alone
      ("fell without the file being lowered": the run read 68): the
      gate on this tree reads green modulo the master's fresh-cache
      landing (R-C2 and R-C4's rule), never by a lane's hand.
      `npx --no-install openspec validate fix-lint-gosec --strict`:
      valid. HELD FOR TASK 6: none. `readpaths_baseline_test.go`
      (design 4.4's HELD) is NOT held: the fixture's lane 3 (its task
      5, zone Q) has not started (its tasks 1 to 8 open, no STARTED
      note), so its four findings are paid here; that lane will find
      :298 and :318 edited, the inline open it routes being :331 below
      both: named for the master's coordination. `querycount_test.go`:
      no gosec finding in either reading, nothing to hold. OUTSIDE THE
      ZONE, named and not fixed: (1) `readpaths_baseline_test.go:298`
      sqlclosecheck "Close should use defer" (the `internal/query
      sqlclosecheck 1` key): the resources class's residue (its task 6
      names the file), on the line this class's G104 edit touched; left
      as found, its key unmoved, its form that lane's. (2) The three
      fresh-cache keys above: the master's. (3) The routed finding of
      fix-usage-view-instance-plane (`getFilterRow` at
      `internal/query/service.go:2845`, a failed read as a 404): no
      G-rule sits on it in either reading (no gosec finding in
      `service.go` at all), so nothing was changed there; the routing
      stands. DECISIONS THE SPEC WAS SILENT ON, recorded for the
      review: (a) the copy built by hand where `write` refused on the
      fresh cache's two out-of-zone keys, its diff two dropped lines
      and one Regenerated line; (b) the committed golden's file and
      directory kept at the tree's modes under R-LG-3's directive
      rather than the literals (Z2's landed precedent); (c) the
      `readpaths_baseline_test.go:318` literal fixed to 0o600 rather
      than directed (the test's own report file, R-LG-3's first
      clause).

      (THE Z4 HALF LANDED 2026-12-02, the master: the code 16bcd2f6
      applied by pathspec onto 5151ef06; the review of record
      `_work/briefs/code-review-lint-gosec-z4.round1.md` APPROVED, two
      non-blocking notes; THE BASELINE COMMIT IS DEFERRED to the
      fresh-cache landing. THE Z3 HALF's fix round and re-read are owed.)

- [x] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5

      STARTED (2026-12-03, the master): context's Z5 and Z6 on the tree
      (cb8e1711, ec838711; the order law kept); two lanes on GLM,
      visible, in their own clones on the branch tip. The reports owed at
      `_work/briefs/impl-lint-gosec-z5.report.md` and
      `impl-lint-gosec-z6.report.md`. THE OWNER'S RULING (2026-12-03,
      "Yes" to the master's proposal 1): this wave's code review is a
      FRESH-CONTEXT GLM REVIEW (routine class), sonnet for product code,
      opus for specs, UI and the security review.
      (253 findings, 49 files; 25 product, 24 test): the G115 of
      `internal/importfmt/ziprange.go` (7: bounds checks against the
      archive's size and `MaxInt64`, the hostile archives of
      `adversarial_test.go` extended: M-G2) and `archive.go:185`,
      `internal/triage/fingerprint_types.go:288` (the length's bound
      stated); `internal/triage/custom_patterns.go` 15,
      `fingerprint_backfill.go` 12, `seed_job.go` 10 (`:478` G602: the
      bound read, a check with a test if real), `case_runs.go` 9,
      `pattern_preview.go` 9, `subject_runs.go` 9, `verify.go` 8 and
      the rest of the product files (the close form for G104 121, the
      modes for G306 and G301, the paths' sources for G304 20 and G703
      23, the walks' ownership for G122 5, `plugindetector.go:1351`
      G404 read); the test files (`internal/importfmt/allure3_test.go`
      17, `pluginadapt_test.go` 17, `estimate_test.go` 12 with its G115
      fixtures' bounds stated, `importfmt_test.go` 11, ...). ZONE Z6
      (38 findings, 17 files): `examples/synthetic/audit/harness.go` 7
      (the harness's own binaries and paths, named; the listener's mode
      and log), `explain.go` 4, `report.go`, the plugins' `state.go`
      (the host-handed paths' confinement named), `plugins/junit/convert.go`
      (`:33`, `:224`), `plugins/conformance/conformance.go` (`:367`,
      `:379`), `defect-automation/config.go:23` (G101 read), and the
      test files (`junit_test.go` 4, `payload_ref_confinement_test.go`
      3, ...). ORACLE: M-G1 (Z5 and Z6 by file; the eleven keys read
      zero on the copy); M-G2 for every ziprange bound; M-G5; M-G6;
      M-G7 (`just testf '.' ./internal/importfmt/...`,
      `./internal/triage` with the heavy manifest's ceiling,
      `./plugins/...`, `./examples/synthetic/...`); the evidence diff
      per key. REVIEW: OPUS on the product files (the eight G115
      rulings of ziprange and archive read one by one), sonnet on the
      tests.

      (THE Z6 HALF DONE, 2026-12-03, BY THE Z6 LANE, in its own clone of
      the branch, `$HOME/.tmp-ci/lg6-clone` over `4278e2c7` (the brief
      named `e25e1e42`: two commits past it, the context Z3 review's
      fold `aad083e8` and the archive `4278e2c7`, neither in the zone);
      the code at `8dba614c` in the clone (16 files, 40 insertions and
      34 deletions; the identity tbxy-agent[bot], the environment's GIT_
      variables kept; the worktree never edited, nothing pushed). THE
      READING BEFORE: the gate's own `check` first, on a fresh private
      cache of its own (`lg6-logs/born-check.log`): `green: 1075
      findings in 106 keys, none above the baseline`, the committed
      file's numbers; then the class's JSON on another fresh cache
      (`$HOME/.tmp-ci/lg6-born.json`, 09:42 to 09:48, load 44 to 68):
      1075 in 106, `Report.Warnings` empty; the zone 34 gosec findings
      in 16 files (the born `flg-R4.json`: 38 in 17), RECONCILED by
      file, line and rule (`lg6-logs/z6-reconciliation.txt`): GONE 4
      (explain.go :70, :75, :125, :130, G104 on bare `Close()`s that
      `75111c36` (fix-lint-resources wave 3, the Z6 half) replaced with
      the deferred close form and `rows.Err`), MOVED 7 (harness.go's six
      by that commit's and the context class's `ec838711` line shifts:
      G204 115 to 121, 132 to 141, 147 to 159, 392 to 415; G302 143 to
      152; G304 382 to 405; config.go's G101 23 to 22), STAYED 27; 38 =
      27 + 7 + 4 and 34 = 27 + 7; none new. By rule: G304 16, G204 5,
      G104 4 (born 8), G306 3, G301 3, G703, G302, G101 one each;
      product 19 in 7 files, test 15 in 9. The keys as committed:
      `examples/synthetic/audit gosec 8`, `plugins/conformance gosec 2`,
      `plugins/cucumberjson gosec 2`, `plugins/examples/ci-feedback
      gosec 3`, `plugins/examples/defect-automation gosec 4`,
      `plugins/examples/txt-report gosec 1`, `plugins/junit gosec 7`,
      `plugins/otr gosec 3`, `plugins/xcresult gosec 4` (34).
      THE FIXES (34 = 11 fixed plus 23 under 23 directives): G302 1 and
      G306 1 FIXED, the literals (R-LG-3): `harness.go:152` the scratch
      server's `serve.log` and `report.go:97` the audit's
      `results.json`, 0o644 to 0o600, the harness's own files under its
      0700 scratch root, read by the operator who ran the audit; G301 3
      and G306 2 FIXED, the literals (R-LG-3): the tests' own trees,
      `junit_test.go:57`, `cucumberjson_test.go:541` and
      `payload_ref_confinement_test.go` :18 (0o755 to 0o750), :23 and
      :55 (0o644 to 0o600; `payloadRefPath` reads no mode); G104 4 FIXED
      in the close form (R-LG-2, R-LR-1): `ci-feedback/state.go` :218,
      :222 and `defect-automation/state.go` :194, :198, the abort paths
      after a failed `Write` or `Sync`, `_ = fh.Close()` with its reason
      on the line (Z3's landed form).
      THE 23 DIRECTIVES, each on its reported line, in the parsed form
      with its rule id and `(fix-lint-gosec, R-LG-n)`: G304 16 under
      R-LG-4: `harness.go:405` the harness's own scratch root (the
      `-dir` flag, else `$TMPDIR/testorama-audit`) and a sanitized name;
      `plugins/junit/convert.go` :33 and :224 the host-handed source
      (`format.detect` and `format.convert`'s path: importfmt's staged
      source, `pluginadapt.go`'s `stageLocation`, a local import
      location's root or the service's own `MkdirTemp` staging dir; the
      walk's entries relative to it; the plugin is the host's own
      subprocess); `ci-feedback/state.go:213` and
      `defect-automation/state.go:189` the operator's configuration
      (`f.path`: the credential's `state_path`, plugins.yaml, delivered
      by the host over `config.deliver`; else `state.json` under the
      host-provided `TESTORAMA_PLUGIN_DIR`); the tests' own:
      `conformance.go` :367, :379, `junit_test.go:123`,
      `otr_test.go:127` and `compat_py_test.go:126` a `t.TempDir()`
      scratch joined with a `DirEntry` name `ReadDir` listed from that
      same scratch (a base name without a separator);
      `junit_test.go:197` the scratch and a constant name;
      `otr_test.go:325` the scratch joined with the attachment source
      the plugin under test wrote into it; the four
      `conformance_test.go`s (:32, :32, :29, :32) the test's own working
      directory (`os.Getwd`) and the constant manifest name; G204 5
      under R-LG-6: `harness.go` :121 (`go build` of two constant
      package paths into the scratch bin dir), :141 (`git rev-parse` on
      the `-repo` checkout), :159 (the server binary the harness built
      itself), :415 (`runTimed`'s argv: every caller's `arg[0]` a binary
      the harness built, the argv its own literals and scratch paths);
      `junit_test.go:441` the suite's own `go build` of the plugin under
      test into its temp dir; G703 `harness.go:80` under R-LG-4: the
      scratch root's `MkdirAll` (`dir` the user's `-dir` flag, else
      `$TMPDIR/testorama-audit`; the taint source `os.Getenv` and the
      flag; `sub` a constant of the literal list); G101
      `defect-automation/config.go:22` under R-LG-9:
      `keyFlakyCountsAsPass = "flaky_counts_as_pass"`, the identifier's
      word Pass against gosec's credential pattern, the value the NAME
      of a config key.
      THE KEYS: the nine above DROPPED on the copy
      `$HOME/.tmp-ci/lg6-baseline.txt`; 1075 to 1041 findings, 106 to 97
      keys, exactly the zone's 34 and nothing else
      (`lg6-logs/evidence.diff`: those nine lines and the Regenerated
      line). THE ROUTE: `write` on the copy refused nothing
      (`lg6-logs/baseline-write.log`: `written: ... 1041 findings in 97
      keys`); `LINT_BASELINE=<the copy> just lint` `green: 1041 findings
      in 97 keys, none above the baseline` naming the copy
      (`lg6-logs/lint-gate.log`).
      THE ORACLES, logs under `$HOME/.tmp-ci/lg6-logs/`: M-G1 the AFTER
      JSON on a fresh cache (`$HOME/.tmp-ci/lg6-after.json`, 10:04)
      reads ZERO findings of ANY linter in the zone's files
      (`z6-after-all.tsv`), `Report.Warnings` empty, nolintlint 2
      tree-wide before and after, none in the zone; the JSON's total
      1075 to 1041 and the nine keys the only diff (`keys-diff.txt`).
      M-G2: no G115 in the zone, none owed. M-G3: no product G104
      HANDLED (the four are abort-path discards with their reason: no
      mutant by the oracle's letter). M-G4 the two product modes
      tightened: `just testf '.' ./examples/synthetic/audit 15m` `ok
      1.053s`; `just testf '.' ./cmd/testorama-srv 15m` `ok 158.721s`
      (`mg4-srv-startup.log`). M-G5 the void form planted at
      `plugins/junit/convert.go:33` fails the guard in 12 s naming file
      and line, "nothing linted", before the linter runs
      (`m5-guard-void.log`); the file restored byte-identical. M-G6
      `scripts/lint-baseline.txt` and `.sh` untouched by the lane (the
      clone's diff: the sixteen zone files alone). M-G7 the nine
      packages through `just testf`, `15m` each: `./plugins/conformance`
      `[no test files]`; `./plugins/cucumberjson` `ok 1.981s`;
      `./plugins/examples/ci-feedback` `ok 3.132s`;
      `./plugins/examples/defect-automation` `ok 1.056s`;
      `./plugins/examples/txt-report` `ok 1.192s`; `./plugins/junit` `ok
      2.877s`; `./plugins/otr` `ok 1.854s`; `./plugins/xcresult` `ok
      5.871s`; `./examples/synthetic/audit` `ok 1.053s` (`testf-*.log`).
      `just build` exit 0, `just vet` exit 0, gofmt 0 files, the
      vocabulary gate `OK` (3025 files), `npx --no-install openspec
      validate fix-lint-gosec --strict` valid; no em-dash on an added
      line (0); no pre-existing red met. HELD FOR TASK 6: none.
      READINGS CORRECTED FOR THE OPUS REVIEW: (1) `harness.go:80` (the
      G703) is the scratch root's `MkdirAll`, tainted by
      `os.Getenv("TMPDIR")` and the `-dir` flag, not the `go.mod` stat
      the design's site list reads it beside (the stat line carries no
      finding); (2) `defect-automation/config.go:22` (the G101) is the
      key-NAME constant `keyFlakyCountsAsPass = "flaky_counts_as_pass"`
      (gosec v2's rule: the identifier's word Pass against the pattern,
      the value 20 characters over the entropy floor), not a field's doc
      or default as design 3.9 reads it; the directive names the match.
      DECISIONS THE SPEC WAS SILENT ON, recorded for the review: (a) the
      two audit modes FIXED to 0600 rather than directed (design 3.4
      allows "0600 or the directive"): the scratch root is the harness's
      own 0700 directory and its reader the operator who ran the audit,
      no second principal; (b) the four abort-path closes in Z3's landed
      `_ = x.Close() // an abort path: ...` form, the ruling cited.
      OUTSIDE THE ZONE, named and not fixed: the zone's older
      `//nolint:gosec // ...` directives in earlier forms
      (`conformance.go` :103, :139, :156; the four
      `conformance_test.go`s' manifest writes;
      `cucumberjson_test.go:548`): parsed and lawful, left as found
      (Z3's precedent); no finding sat on them. The linter's lock kept
      private by a private TMPDIR; no collision met (the load 44 to 68
      during the readings: the lanes beside).
      (THE Z6 HALF LANDED 2026-12-03, the master: the code 8dba614c
      applied by pathspec; THE FIRST REVIEW UNDER THE OWNER'S RULING 1,
      a fresh-context GLM review by mutation,
      `_work/briefs/code-review-lint-gosec-z6.round1.md` APPROVED, its
      three non-blocking notes on the ledger; the baseline lowered
      through the gate at 73f09af6: 567 findings in 60 keys.)
      (THE Z5 HALF DONE, 2026-12-03, BY THE Z5 LANE, in its own clone
      of the branch, `$HOME/.tmp-ci/lg5-clone`, cut over `e25e1e42`
      (the brief's tip) and REBASED onto `d5599548` (GitHub's and the
      worktree's tip alike when the lane returned to its cut session;
      the eleven commits between touch no file of the zone, the patch
      byte-identical: `git diff de4cbcfe 32f75651 -- internal/triage
      internal/importfmt` empty); the code at `32f75651` (was
      `de4cbcfe` over `e25e1e42`) in the clone (33 files, 374
      insertions and 140 deletions, no file outside the zone: the 31
      the findings sat on, `parser_fuzz_test.go` (compile-forced: it
      calls `zip64Fields`, whose signature gained the error), and the
      two test files the M-G2 tests extend); the lane identity the
      environment's `GIT_*` variables (`tbxy-agent[bot]`, kept as the
      brief says); the worktree never edited, nothing pushed). (THE LANE
      CONTINUED: the first session was cut at 11:37 and its second killed
      with the box's reboot at about 16:04; the continuation's first
      session, begun 16:08, was killed with the second reboot at 16:18
      and its restart at 18:14 finishes: the code, the reading before
      it, the mutants and the gates at 15:10 to 15:15 on `32f75651` are
      the first's, verified by the continuation (the clone clean at
      `32f75651`; `git diff de4cbcfe 32f75651 -- internal/triage
      internal/importfmt` empty; every log read to its result line, the
      census recounted: 61 directive lines, 8 naming two rules, 69
      findings under them, 73 fixed; `origin` at `a3f67386` when this
      note was written, two commits past the clone's base `d5599548`,
      `openspec/FOLLOWUPS.md` alone: the zone and this file
      byte-identical, no second rebase); the triage batches, this note
      and the report are the continuation's.) THE
      READING BEFORE, on a FRESH private cache (`$HOME/.tmp-ci/lg5-born.json`,
      09:44 to 09:47, load 44 to 61; the committed list's own check read
      first, `lint-baseline: green: 1075 findings in 106 keys`, the
      born numbers; `lg5-logs/born-check.log`): at `e25e1e42` **1075
      findings in 106 keys**, identical to the committed file; the
      zone **142 gosec findings in 33 files** (the born `flg-R4.json`:
      253 in 49), zero findings of any other linter in the zone's
      files; the keys `internal/importfmt gosec 123` and
      `internal/triage gosec 19`, the committed numbers (unchanged on
      the tip's file, 567 in 60 at `c2750659`). RECONCILED by file,
      line and rule (`lg5-logs/z5-reconciliation.txt`): STAYED 115,
      MOVED 27 (line shifts under the mechanical class's deletions:
      `pluginadapt_test.go` -7, `adversarial_test.go` -1,
      `plugindetector*.go` +3 and -2, `seed_job.go` -2, `retry_test.go`
      and `totalcap_test.go` +2), GONE 111, every one a G104
      (`lg5-logs/z5-gone-attribution.txt`, each read at its born line
      in the parent tree): 101 bare `rows.Close()` in the triage
      product files and 4 in `suggestions_lifecycle_test.go`, the 3
      `w.Write` of `parallel_test.go`, `retry_test.go` and
      `totalcap_test.go` (the resources class, `30c9c974`: R-LR-1 and
      R-LR-5), the 3 `rows.Close()` of the dead `scopesByDefect` (the
      mechanical class, `3064a196`, which deleted it); NEW 0.
      253 = 115 + 27 + 111 and 142 = 115 + 27. By rule on this reading:
      G306 47, G703 23, G304 20, G301 15, G115 15, G104 10, G122 5,
      G602 2, G404 2, G204 2, G705 1; product 29 in 11 files, test 113
      in 22 files. THE FIXES (142 = 73 fixed plus 69 under 61
      directives, each on its reported line in the parsed form with its
      rule id, its fact and `(fix-lint-gosec, R-LG-n)`; eight lines
      name two rules; the tags R-LG-1 11, R-LG-3 with R-LG-4 3, R-LG-4
      35, R-LG-5 with R-LG-4 5, R-LG-6 2, R-LG-8 5;
      `lg5-logs/census.txt`).
      THE PRODUCT FILES (29 in 11): `internal/importfmt/archive.go`
      :185 the G115 BOUNDED, no directive: `zipEntries` refuses a
      member whose `UncompressedSize64` is above MaxInt64 as a corrupt
      entry (`importfmt: zip entry %q declares an uncompressed size
      above MaxInt64: a corrupt entry`), the archive refused whole at
      indexing; the conversion that follows the check carries none
      (gosec reads a `> math.MaxInt64` guard on the line above a
      conversion and stays silent: proven by nolintlint, which read
      the lane's first directive there as unused); at HEAD the size
      wrapped negative into the index and the member failed only at
      Open, as a misleading not-found. `ziprange.go` :294 :298 :302
      the three G115 of the ZIP64 extra field BOUNDED, no directive:
      the reads go through one `zip64Field` closure that refuses a
      value above MaxInt64 (`zip64 extra field (<name>) above MaxInt64:
      a corrupt record`) before the conversion, `zip64Fields` returns
      the error, `zipRangeIndex` refuses the archive at index (a
      range-serving host then falls to the staged download, whose
      `zipEntries` refuses it too: one reading on both transports); at
      HEAD the record indexed with a negative size that the estimate
      summed as exact and Open refused only when opened. :256 :275
      :276 :277 (the locator offset, the EOCD's entries, cdSize,
      cdOff) DIRECTIVES stating the bound already in the code, none
      added: a value above MaxInt64 wraps negative and the next
      statement refuses it (`zoff < 0`; the caller's `entries <= 0`,
      `cdSize <= 0`, `cdOff < 0`), a passing value bounded to the
      archive by the subtraction forms (R-LG-1; the review's own
      criterion: a check that is not needed). :380 :385 :393 :399
      :404 :411 and `archive.go` :372 :384 the G104 in the close form,
      read-side discards with their reason on the line (R-LG-2,
      R-LR-1): the six abort paths of a range-served member's
      `resp.Body.Close()` and the two `gz.Close()` of the tar reader.
      `journal.go` :63 the journal directory 0750 and :156 the journal
      file 0600; `stream.go` :393 :403 the spool batch directories
      0750 and :406 the landed files 0600 (R-LG-3, the service's own
      state: the CLI's per-source spool under
      `os.TempDir()/testorama-import`, read and written by the same
      process; on a multi-user host the journal, which carries the
      source URL, and the landed result files were world-readable
      there). `pluginadapt.go` :418 the staging subdirectories 0750
      (under a 0700 MkdirTemp); :443 `os.Create(dst)` under `G304: dst
      is the staging directory joined with fi.Path, a name
      Location.List re-verified through safeRel at the fetcher
      boundary before the Walk handed it over` (R-LG-4, the
      confinement named: `TestOpenFileRejectsUnsafePaths`,
      `TestHostileArchiveEntriesNeverOpenable`). `local.go` :114
      `os.Open(full)` under `G304: the user's own local results
      directory joined with p after safeRel and joinLocal's own Rel
      re-check under the root` (R-LG-4).
      `internal/triage/fingerprint_types.go` :288 `uint32(len(sections))`
      under `G115: one message's section list (the status, at most
      MessageLines message lines, at most lines() frames, at most
      MessageLines kept-literal lines, one raw frame), both knobs
      capped at 32 by the settings validation (settings.go), so at
      most 98 sections, far below 2^32` (R-LG-1: the bound the design
      asked stated, tighter than the ingest caps it named).
      `plugindetector.go` :1354 under `G404: the probe's sample of at
      most pluginProbeSample group members, shuffled so the second
      call sees an unbiased sample; which members are re-sent is no
      secret and nothing rides on its unpredictability` (R-LG-8).
      `seed_job.go` :476 `stringSliceEq` under `G602: len(a) != len(b)
      returned above, so i < len(a) == len(b) keeps both indexes in
      range` (R-LG-8, a false alarm by construction; `a` and `b` the
      two slices indexed). `settings.go` :176 and `templates.go` :40
      under `G304: the operator's configuration` (configDir joined with
      the constant `triage.yaml`; the server's `ConfigDir/links.yaml`,
      server.go:561) (R-LG-4).
      THE TEST FILES (113 in 22): the literals, every G306 0600 and
      every G301 0750 (the test's own temp files and directories: 44
      and 11; no chmod or mode assertion anywhere in the zone's
      tests), the three G306 KEPT under the directive naming the need
      (the plugin binaries written 0755 so the host the test starts
      can exec them: `pluginadapt_test.go` :102 :333,
      `plugindetector_main_test.go` :128, each beside its G703, R-LG-3
      with R-LG-4); the two G104 `_ =` with the reason (`local_test.go`
      :132, `pluginadapt_test.go` :551); G703 23: the fixture servers'
      `os.Stat`/`http.ServeFile` on the path `filepath.Join(dir,
      filepath.Clean("/"+r.URL.Path))` names the leading-slash Clean
      join (every `..` collapses at the root before the join:
      `adversarial_test.go` 4, `importfmt_test.go` 6, `estimate_test.go`
      2, `retry_test.go` 2, `stream_test.go` 2), the walks' own paths
      under the test's temp copy (`allure3_test.go` 3), the plugin
      dirs' binaries (above), `$TESTORAMA_SEED_SCAN_REPORT`, the
      operator's own evidence path (`plugindetector_trigger_test.go`
      :985); G304 20 and G122 5: the test's own temp children and
      committed fixtures, the suite's own built binaries read back, the
      walks over the test's own tree which no network client writes
      (`allure3_test.go` :655, `estimate_test.go` :333 :340,
      `importfmt_test.go` :123 :163, each one line naming both rules,
      R-LG-5 with R-LG-4); G115 6 (`estimate_test.go` :387 to :393 the
      fixture's EOCD fields read from uint16 and uint32, `eocd` the
      index refused above when negative; `ziprange_test.go` :286 the
      built zip's length minus the EOCD's 22), R-LG-1; G204 2
      (`pluginadapt_test.go` :48, `plugindetector_main_test.go` :36:
      the suite's own `go build` of this repository's plugins into the
      TestMain's temp dir, R-LG-6); G404 1 (`totalcap_test.go` :196,
      the generator seeded 42 for an incompressible fixture) and G602
      1 (`fpolicy_read_test.go` :1531, the same shape as the product
      one), R-LG-8; G705 1 (`synthesize_roundtrip_test.go` :108, the
      test's own httptest server answering the snapshot's JSON as
      application/json to the test's own client, R-LG-8).
      M-G2, RED FIRST (`lg5-logs/mg2-red-HEAD-2.log`, the tests written
      before any fix, at `e25e1e42`): `TestStagedZipCorruptSizeRefused`
      (adversarial_test.go, the design's file; the crafting helper
      `withZip64UncompSize` rewrites the first central record with a
      ZIP64 extra field carrying the named size) RED on both rows
      (`an entry size above MaxInt64 must refuse the archive at
      indexing`), `TestZipRangeCorruptZip64RecordRefused`
      (ziprange_test.go, where the hostile table and its helpers live)
      RED on both rows (`zipRangeIndex err = <nil>, want the
      corrupt-record refusal`); GREEN after (`ok 9.505s`,
      `mg2-green.log`, with the controls: the same rewrite carrying
      the honest size indexes and opens on both transports); the
      mutants, each planted alone, the file restored byte-identical
      (`lg5-logs/mutants.sh`, `mg2-mutant-*.log`): A the staged
      bound's threshold lifted to MaxUint64: the staged test RED on
      both rows; B the zip64Field bound lifted: the range test RED on
      both rows. The four directive sites hold by the EXISTING-CHECK
      clause: `TestZipRangeHostileZIP64Overflow` extended with six
      rows above MaxInt64 (the locator at 2^63 and with every bit set,
      entries, cdSize, cdOff at 2^63, cdOff with every bit set), each
      green at HEAD by the check its directive names; the mutants of
      those checks: C1 `entries <= 0` removed: PANIC
      `makeslice: cap out of range` on the entries row; C2ab both
      cdSize sign guards removed: PANIC `slice bounds out of range`;
      C2 one of the two removed: red on the message (the other guard
      refusing); C3 `cdOff < 0` removed: the every-bit-set row red on
      the message (the transport's 416 refusing behind); C4
      `zoff < 0` removed: GREEN, NOT OBSERVABLE (a negative locator
      offset never reaches the tail slice, the subtraction form refuses
      2^63 by its own overflow and the transport refuses -1 with 416,
      and a hostile server answering a bogus range only hands back a
      record the same checks validate): recorded as the first of three
      guards, not as proven. `FuzzZipEOCD` gained a saturated
      `zip64Fields` call (the bound fuzzed: an error, or no negative).
      M-G4: the six product modes (`journal.go` 2, `stream.go` 3,
      `pluginadapt.go` 1): the importfmt package green (below) and
      `cmd/testorama-srv` `ok 152.062s`
      (`base-e25e1e42/mg4-srv-startup.log`).
      THE ORACLES, logs under `$HOME/.tmp-ci/lg5-logs/`: M-G1 the
      AFTER JSON on a fresh cache, on `e25e1e42` plus the patch
      (`$HOME/.tmp-ci/lg5-after.json`, 10:13 to 10:16) reads **933
      findings in 104 keys**, exactly the zone's 142, the two zone keys
      gone, no other key moved (`base-e25e1e42/after-keys.txt` against
      `born-keys.txt`), ZERO findings of ANY linter in the zone's
      files, `Report.Warnings` empty; nolintlint 2 tree-wide before and
      after (the two `internal/ops` ones, not the zone's); on the
      rebased tree the gate's own reading, below.
      M-G5 the void form (a reason written without the
      second slash) planted at `journal.go:194` fails the guard in
      23 s naming file and line, `nothing linted`, exit 1; the file
      restored byte-identical (sha before = after; a first plant in
      the bare form was lawful to the guard and ran the linter whole:
      `mg5-guard-wrong-plant-a-bare-directive.log`, named); the guard
      alone over the tree: 0 void (`mg5-guard-tree.log`). M-G6
      `scripts/lint-baseline.txt` and `.sh` untouched on either tree
      (sha, `git status` 0). THE ROUTE: `write` on a plain copy of the
      committed file (the fresh-cache spec having landed, `f0cf01dc`)
      refused nothing on either tree (`baseline-write.log`): on
      `e25e1e42` plus the patch 1075 in 106 to 933 in 104
      (`base-e25e1e42/`), and on the rebased tree, from the tip's file
      (567 in 60 at `c2750659`), `written: 425 findings in 58 keys` at
      `32f75651`; the copy's diff against the committed file
      (`evidence.diff`) is the two dropped lines, `internal/importfmt
      gosec 123` and `internal/triage gosec 19`, and the Regenerated
      line, nothing else. `LINT_BASELINE=<the copy> just lint`, fresh
      cache, on the rebased committed tree: `lint-baseline: green: 425
      findings in 58 keys, none above the baseline
      (/home/tobias/.tmp-ci/lg5-baseline.txt, 2026-12-03)`
      (`lint-gate.log`; the same gate on `e25e1e42` plus the patch read
      `green: 933 findings in 104 keys`, `base-e25e1e42/`). By that
      arithmetic the zone's two packages hold no finding of ANY linter
      on the rebased tree (a finding there would be a key the copy
      lacks: red).
      M-G7 `just testf '.' ./internal/importfmt/... 20m` `ok
      763.906s` (on `e25e1e42` plus the patch, load 44 to 25;
      `base-e25e1e42/testf-importfmt.log`); the triage families on that
      tree: the plugin family (`TestPlugin|TestSeed|TestBreaker|TestDetector`,
      20 m) CUT at its ceiling under load 60 to 78, its binary eight
      minutes in the race build, `panic: test timed out after 20m0s`,
      NO `--- FAIL` before the cut, one test 12 s in
      (`base-e25e1e42/testf-triage-F1-plugin.log`); the settings,
      customs, policy and seam families `ok 675.551s`
      (`base-e25e1e42/testf-triage-F2-settings.log`). The branch moved;
      the clone rebased; the whole triage package ONCE in four
      alphabetical batches on the rebased tree: B2-GJ (`^Test[G-J]`, 51
      tests) `ok 1589.917s`; B4-QZ (`^Test[Q-Z]`, 89) `ok 1626.236s`;
      B1-AF (`^Test[A-F]`, 102) `ok 1829.034s`; B3-KP (`^Test[K-P]`, 131)
      `ok 2655.086s`, 44 min under its 45 m ceiling; all four exit 0
      with no `--- FAIL`, the 373 tests once, 18:20 to 20:29 under
      `GOFLAGS=-p=4` and `GOMAXPROCS=4`, load 27 to 5
      (`lg5-logs/testf-triage-B2-GJ.log`, `-B4-QZ.log`, `-B1-AF.log`,
      `-B3-KP.log`); the plugin family again on it: CUT at its 30 m
      ceiling (`panic: test timed out after 30m0s`, `FAIL ... 1800.820s`,
      exit 1), no `--- FAIL` before the cut,
      `TestPluginSeamOwnershipFlipLeavesTheFormerOwnersShareWhenTheNewOwnerServes`
      21 s in when the cut fell and the load at 30
      (`testf-triage-F1-plugin-again.log`); its 77 tests each green in
      the batches above (TestBreaker and TestDetector in B1-AF,
      TestPlugin in B3-KP, TestSeed in B4-QZ), so the reading stands on
      the batches, the dedicated re-read left cut as the first
      sequence's was. (The first batch
      sequence was killed with the lane's session at its 11:37 cut and
      a second start was stopped for the rebase: both logs kept under
      `lg5-logs/cut1/`; the third, on the rebased tree from 15:07, and
      the fourth, from 16:11:59, killed by the box's two reboots, at
      about 16:04 and at 16:18 (`cut2/`, `cut3/`: the fourth SIGTERMed
      six minutes in, `Recipe 'testf' was terminated on line 861 by
      signal 15`); the fifth, from 18:15:17 at the full parallelism,
      stopped at 18:21 for the owner's CPU rule of that hour (`cut4/`);
      the sixth, under `GOFLAGS=-p=4` and `GOMAXPROCS=4`, smallest
      batch first, the reading above; no result line in the first
      five.)
      `just build` exit 0, `just vet` exit 0, gofmt 0 files; the
      vocabulary gate OK (3033 files at `e25e1e42`, 3039 on the tip);
      no em-dash on an added line (0); `openspec validate
      fix-lint-gosec --strict` valid; all re-taken on the rebased tree.
      HELD FOR TASK 6: none. `plugindetector_main_test.go` (design,
      task 6's HELD list) is NOT held: on the tip the template
      fixture's tasks 1 and 2 still read open with no STARTED note
      (`internal/testutil/dbtemplate/` absent from the tree at 09:50
      and at 15:04; a helper lane's tests were seen running in another
      clone at 15:04, the helper of zone H, not lane 1 of zone T, the
      one that routes this file), so its five findings are paid here
      by task 6's own letter (a file never held was paid in its
      wave); that lane will find :36, :118, :124 and :128 edited, its
      own edit being the TestMain at :28 above all four: named for the
      master's coordination. `querycount_test.go` is Z4's and carried
      no gosec finding (the Z4 note's reading).
      OUTSIDE THE ZONE, named and not fixed: (1) a PACKAGE-SCOPED
      `golangci-lint run ./internal/importfmt/... ./internal/triage/...`
      warns `runner/exclusion_rules: Skipped 0 issues by rules:
      [Text: "G701", Path: "^internal/ingest/", Linters: "gosec"]`
      (the fresh-cache spec's R-C4 rule skipping nothing outside its
      package): an artifact of the partial run, the full run empty;
      FAIL_ON_WARNINGS would fail a package-scoped run on it, worth a
      line in that spec. (2) gosec reads a `> math.MaxInt64` guard on
      the line above a conversion as the bound (this lane's finding,
      proven twice by nolintlint): Z7's `script/imports.go:70`, `:183`
      will take the design's "no directive" literally, and any
      directive written there would be a new nolintlint key. (3) The
      spool parent `os.TempDir()/testorama-import` is created by
      whichever of `OpenJournal` or `Spooler.Land` runs first, both
      now 0750, so the parent is private on a multi-user host; the
      operator's `TESTORAMA_IMPORT_SPOOL` keeps whatever mode it has
      (a pre-existing directory is never chmodded).
      DECISIONS THE SPEC WAS SILENT ON, recorded for the review: (a)
      the corrupt ZIP64 record refused at the RANGE index too (a
      behaviour change: a hostile archive that indexed with a
      negative size is now refused at indexing and by the estimate;
      the design's table reads "bounds checks against the archive's
      size and MaxInt64" for these three sites, and the root fix of
      a corrupt record is its refusal, the staged path's own ruling
      applied to both transports); (b) the staged archive refused
      WHOLE on one corrupt entry (the design: "a corrupt entry"), not
      the entry skipped as an unsafe name is: a corrupt size makes
      the directory untrustworthy; (c) the four EOCD and locator
      sites under directives stating the existing checks rather than
      uint64 guards added before the conversions (the review's "a
      check that is not needed"); (d) the M-G2 tests split between
      the design's `adversarial_test.go` (the staged case, the
      helper) and `ziprange_test.go` (the range case, the hostile
      table); (e) the fuzz target's saturated call; (f) the Z4 lane's
      reading on the bot identity kept (the environment's `GIT_*`
      stay, as the brief says).
      (THE Z5 HALF, FIX ROUND 1, 2026-12-03, BY THE Z5 LANE'S
      CONTINUATION, on the review of record
      `_work/briefs/code-review-lint-gosec-z5.round1.md`: the code at
      `19217792` in the clone, the identity `tbxy-agent[bot]`. THE
      REVIEW'S ONE FIX-FIRST ITEM: three `WriteFile` literals of
      `internal/importfmt/allure3_test.go`, :659 (copyTree), :684 and
      :753, stayed `0o644` under directives naming G703 alone while
      suppressing G306 too (design 3.1's "naming every rule that stays";
      R-LG-3's "a test's own temp files take the literals"): the three
      now `0o600`, the directives unchanged, each naming every rule it
      suppresses; the review's patch applied byte for byte (`cmp` of
      `lg5-logs/fix1-review-patch-lines.txt` against
      `fix1-my-patch-lines.txt`: empty); `0o644` left in the zone's
      test files: 0. THE COUNTS: the census above counted the rule ids
      its directives NAME and read 69 under the 61; the review's strip
      (every directive cut, gosec alone on the two packages) read 72 as
      the code stood, the three unnamed G306 the difference; after this
      fix 73 fixed plus 69 under 61 is EXACT as written above (44 G306
      fixed = 41 + 3; the three G306 KEPT are the plugin binaries,
      `pluginadapt_test.go` :102 :333 and `plugindetector_main_test.go`
      :128, naming the exec need). TWO VERBATIM-TRIVIAL FOLDS in the
      review's text: `estimate_test.go:393` the ruling made last
      (`... non-negative; z64 sits where the EOCD was (fix-lint-gosec,
      R-LG-1)`); `ziprange_test.go:426` the honest control's bare `_ =
      rc.Close()` given its reason (`// the test's own read-side close:
      the member was read to its end above`, R-LR-1). THE GATES OF THE
      ROUND under `GOFLAGS=-p=4` and `GOMAXPROCS=4` (the owner's CPU
      rule of the day): `just dev test
      '"TestAllure3|TestMissingIndexedCase|TestHostileAttachmentLink|TestEstimateZip64|TestZipRange"'
      ./internal/importfmt` (the three touched files' families; the
      devtool's delegate to `just testf`) `ok 19.377s`
      (`lg5-logs/fix1-tests.log`); gofmt 0 files (`fix1-gofmt.log`);
      `LINT_BASELINE=<the copy> just lint` ONCE on a fresh private
      cache: `lint-baseline: green: 425 findings in 58 keys, none above
      the baseline (/home/tobias/.tmp-ci/lg5-baseline.txt, 2026-12-03)`,
      0 findings under `internal/importfmt/` or `internal/triage/` in
      its listing, nolintlint 2 tree-wide (the `internal/ops/jobs_test.go`
      pair, not the zone's) (`fix1-lint.log`); the vocabulary gate and
      `openspec validate --strict` re-taken on the tree carrying this
      paragraph: `vocab: OK` (3039 files, `vocabulary-fix1.log`) and
      `Change 'fix-lint-gosec' is valid` (`openspec-validate-fix1.log`).
      The zone unmoved under the clone (its base to `origin` at
      `e99e0170`: empty), no rebase. Everything else of the review stands
      as it read: the four G115 bounds, the ten close-form fixes, the six
      product modes, the 56 other directives' facts, the reconciliation,
      the copy, the zone discipline and the vocabulary law, verified on
      the reviewer's own readings; its four non-blocking notes are the
      master's at the landing.)

- [x] 4. WAVE 4, Z7 ALONE (design 4.7; 547 findings, 125 files; the

      STARTED (2026-12-04, the master): mechanical's, resources' and
      context's Z7 on the tree; the last wave of the lint program's
      classes; one lane on GLM in its own clone on the tip; a fresh-
      context GLM review (ruling 1). The report owed at
      `_work/briefs/impl-lint-gosec-z7.report.md`.
      longest lane; the master may land it in two or three strict
      pathspecs of ONE worktree, never two lanes in the zone). THE
      PRODUCT SITES, by ruling: the G115 (24: `internal/auth/key.go:53`
      and `internal/tui/wash.go:68` the byte checks with tests;
      `internal/db/free_unix.go:15` the block size's bound stated (the
      same as diskcap); `internal/model/ids.go:156` the stamp's bound
      stated, or the clamp with a table test;
      `internal/script/imports.go:70`, `:183` the guard moved into
      `uint64` before the conversion; `internal/db/db.go:323`,
      `internal/units/units.go:77`,
      `:80` read; `internal/ids/ids.go:94`, `:95` (6),
      `internal/offline/fixture.go:220`, `:222` (4), `:244`,
      `internal/ops/diskcap_unix.go:17` the bounds stated); the G701
      of the three backfills (19: each statement a constant with bound
      values, the list named; a user value in a text is BLOCKED as a
      security bug); `internal/ops/usage.go:88` (G201: `dbAllocTables`
      named); the G702 of `internal/tui/exec.go` (the validator named
      or BLOCKED); `internal/offline/fixture.go` 17 (the fixture's
      modes, seed and bytes named); `internal/db/db.go:151` (the data
      directory 0750: the Dockerfile read, M-G4 with the srv startup
      test) and `internal/storage/fs.go` 9 (`:45`, `:85`, `:236`,
      `:239` the storage root's mode: the compose files read whether
      nginx reads the blobs from the disk; `:274` the key's
      confinement named); `internal/plugin/process.go:120` (G204: the
      manifest's validation and the directory's trust named);
      `internal/ops/gc.go` 24, `quota.go` 12, `internal/auth/spaces.go`
      12, `internal/auth/users.go` 6, `internal/ingest/service.go` 10
      (the close form); the rest of the 48 product files of design
      4.7; then the 77 test files (`cmd/devtool/report_test.go` 20,
      `cmd/testorama-srv/startup_test.go` 20, `cmd/devtool/examples_test.go`
      17, `internal/tui/pipe_test.go` 11, `internal/config/vars_test.go`
      11, `internal/offline/export_test.go` 10, `internal/plugin/host_test.go`
      10, `internal/netguard/netguard_test.go:76` (G112: the test
      server's `ReadHeaderTimeout` set), ...); NOT the held files
      (task 6). ORACLE: M-G1 (Z7 by file; the thirty keys read zero on
      the copy); M-G2 for every product bounds check (the token byte,
      the hex digit; the import sizes by its existing-check clause: the
      existing overrun tests and the mutant); M-G3; M-G4 for every
      product mode; M-G5; M-G6; M-G7
      (`just testf '.' ./<package>` per touched package; the auth
      suites, the isolation and standing-filter sweeps at the landing,
      which prove every confinement a directive names); the evidence
      diff per key. REVIEW: OPUS on the product files (every G115
      ruling, every confinement named in a directive read against its
      code), sonnet on the tests; the reviewer re-plants M-G2 and
      M-G5.
      (THE Z7 DONE, 2026-12-04, BY THE Z7 LANE, in its own clone of the
      branch, `$HOME/.tmp-ci/lg7-clone` over `244b84b8` (the brief's
      tip; the branch had moved one ledger commit from `e16d2523`);
      the code at `353681ae` in the clone (109 files: 107 changed, 2
      NEW, `internal/tui/wash_test.go` and `internal/tui/exec_spool_test.go`;
      519 insertions and 339 deletions; the identity tbxy-agent[bot],
      the environment's GIT_ variables kept; the worktree never edited,
      nothing pushed). THE READING BEFORE: `just dev lint` first, on
      the script's own fresh cache (`lg7-logs/born-check.log`):
      `green: 405 findings in 46 keys, none above the baseline
      (scripts/lint-baseline.txt, 2026-12-03)`, the committed file's
      numbers; then the class's JSON on another fresh cache
      (`$HOME/.tmp-ci/lg7-born.json`, 00:06 to 00:10): 405 in 46,
      `Report.Warnings` empty; the zone 360 gosec findings in 105
      files (the born `flg-R4.json`: 547 in 125), RECONCILED by file,
      line and rule (`lg7-logs/z7-reconciliation.txt`): STAYED 258,
      MOVED 102 (line shifts), GONE 187 (176 G104, 5 G306 and 4 G301
      that `5fbabdcc` (fix-lint-resources wave 4, Z7) rewrote; the 2
      G701 of `owner_shape_seed_test.go` that the R-C4 rule of
      `f0cf01dc` excludes), NEW 0; 547 = 258 + 102 + 187, 360 = 258 +
      102. By rule: G104 93, G304 72, G306 37, G301 30, G701 27, G204
      25, G115 24, G703 20, G101 10, G302 5, G702 4, G124 4, G404 3,
      G122 3, G710 1, G201 1, G112 1; product 140 in 38 files, test 220
      in 67. The keys as committed: twenty-nine gosec keys (the
      design's "30" reads 29 on the file) = 360.
      THE FIXES (360 = 145 fixed plus 215 under 184 of the tree's
      189 directive lines; the
      census `lg7-logs/census.txt`): G104 93 FIXED in the close form
      (R-LG-2, R-LR-1): product 17, `storage/fs.go` :193 :247 (two)
      :262 and `storage/s3.go` :294 :295 the abort-path discards with
      their reason, `offline/export.go:174` a read-side close,
      `cmd/devtool/report.go:115` a read-side response close, and the
      TUI's three spools (`tui/exec.go` :68 :69 :72, `tui/model.go`
      :1394 :1395 :1399 :2110 :2111 :2114) through one helper,
      `writeSpool`, whose CLOSE IS CHECKED (the file was written);
      test 76: `_ = x.Close()` with its reason, `_, _ = rng.Read` and
      `_, _ = fmt.Sscanf` (math/rand never fails; an optional knob),
      `_ = os.Setenv` in the scoped env helper, `_ = Register`; G306
      22 and G301 24 FIXED, the literals (R-LG-3): the service's own
      directories 0750 (`db/db.go:151` the data directory,
      `storage/fs.go` :45 the root, :85 the staging dir, :236 tmp,
      :239 the parent; `tui/crash.go:45` and `tui/state.go:64` the
      TUI's own config subtree, the credstore's 0700 beside it;
      `cmd/devtool/examples.go:322`), the service's own files 0600
      (`cmd/devtool/examples.go:111` the state file; `testplugin/main.go`
      :673 :715 :717 :726 :729, its `:714` 0750), and the tests' own
      temp files and directories (32 literals); G302 1 FIXED
      (`examples.go:111`);
      G115 4 FIXED at the root (R-LG-1, M-G2): `auth/key.go:53` and
      `tui/wash.go:68` read their input as BYTES (a multi-byte rune's
      low byte no longer passes as a base62 digit or a hex digit:
      `TestValidTokenFormatRefusesMultiByteRunes` RED at HEAD on four
      bodies, `TestHexRGBParsesBytes` RED at HEAD, `hexRGB("#<U+0141>00000")
      = #A00000`; both GREEN after; the mutant that ranges over runes
      again RED: `mg2-*-red-HEAD.log`, `-green.log`, `-mutant.log`),
      `script/imports.go` :70 and :183 compare in uint64 BEFORE the
      conversion (`TestParseWasmImportsRefusesOverrunSizes`: GREEN at
      HEAD too, the old `end < pos` clause catching the wrap on this
      64-bit host, so the crafted input did not pass before; the
      mutant that drops both guards PANICS, `slice bounds out of
      range [:-9223372036854775789]`); G112 1 FIXED
      (`netguard_test.go:87`, the test server's ReadHeaderTimeout
      set to 10 s).
      THE 189 DIRECTIVE LINES, each `//nolint:gosec // G<rule>: <the fact>
      (fix-lint-gosec, R-LG-n)` on its reported line, one per line
      naming every rule that stays (22 lines name two rules, one three:
      `defects_attach_cost_test.go:39`), the 184 covering born
      findings plus 5 on the lane's own new lines (4 on `imports.go`'s
      new conversions, their bounds stated; 1 on the new
      `exec_spool_test.go`'s own read-back of its temp file);
      `process.go:120` takes the comma list
      `//nolint:noctx,gosec` with L4's reason first: G304 72 (R-LG-4:
      the four sources named per site; the tests' own paths); G703
      20 (R-LG-4: the taint source named, an env var of the operator
      or the test's own t.TempDir); G204 25 and G702 4 (R-LG-6: the
      registry's, the generator's, the harness's, the host's and the
      suite's own; the TUI's openers with the user's own $EDITOR,
      $BROWSER and the deep link of the configured base; never a
      shell); G701 27 (R-LG-7: the 19 backfill statements and
      `ops/usage.go:88` G201 constants with every value bound, no
      user input; the 8 db test probes constants of their callers);
      G115 20 (R-LG-1: the bounds stated: the statfs block size
      twice, the PRAGMA page counts, the six id shifts, the ULID
      stamp, the FNV and fixture bytes, the units quotient and
      product, two fixtures); G306 15, G301 6 and G302 4 (R-LG-3: the
      reader named: the user's export tree, the fixture and dogfood
      trees, the committed artifacts, the crash log, a test plugin's
      executables); G101 10 (R-LG-9: a label, or a fixture the test
      needs credential-shaped); G124 4 (R-LG-8: a request's cookie);
      G122 3 (R-LG-5: the operator's or the test's own walk); G404 3
      (R-LG-8: the seeded fixtures and the backoff jitter); G710 1
      (the fake IdP). BLOCKED: none.
      THE KEYS: the twenty-nine gosec keys DROPPED on the copy
      `$HOME/.tmp-ci/lg7-baseline.txt`, and two more as consequences
      of the G104 fixes on their own lines: `internal/ingest errcheck
      3` (the three Sscanf discards) and `internal/ops nolintlint 2`
      (the void `//nolint:errcheck` replaced by the explicit
      discard); 405 to 40 findings, 46 to 15 keys, nothing else
      (`lg7-logs/evidence.diff`: the 31 key lines and the Regenerated line).
      THE ROUTE: `write` on the copy refused nothing
      (`lg7-logs/baseline-write.log`: `written: ... (2026-12-04 at
      353681ae): 40 findings in 15 keys`); `LINT_BASELINE=<the copy>
      just dev lint`, once, at the end: `green: 40 findings in 15
      keys, none above the baseline (/home/tobias/.tmp-ci/lg7-baseline.txt,
      2026-12-04)` (`lg7-logs/lint-gate.log`).
      THE ORACLES, logs under `$HOME/.tmp-ci/lg7-logs/`: M-G1 the
      AFTER JSON on a fresh cache (`$HOME/.tmp-ci/lg7-after.json`,
      01:52): ZERO gosec finding tree-wide (1258 at the birth), 0
      nolintlint, `Report.Warnings` empty, 40 findings in all, every
      one another linter's in another class's residue. M-G3 the
      checked close: `TestWriteSpoolSurfacesTheCloseError` GREEN
      after, RED under the mutant that swallows the close error
      (HEAD's `tmp.Close()` statement is that mutant). M-G4 every
      product mode tightened: `./internal/storage` `ok 2.166s`,
      `./internal/db` `ok 471.417s`, `./cmd/testorama-srv` `ok
      45.021s` (the container-style boot on the 0750 data directory),
      `./internal/tui` `ok 21.149s`, `./cmd/devtool` `ok 3.663s`,
      `./internal/plugin` `ok 125.442s`. M-G5 the void form planted at
      `units.go:77` fails the guard in 6 s naming file and line,
      "nothing linted", exit 1; the file restored byte-identical
      (`m5-guard-void.log`). M-G6 the committed file and script
      untouched (the commit's 109 files are the zone's). M-G7
      `just dev test '.' <pkg>` per touched package, race, `-count=1`,
      every one green: units, ids, model, tracker `254.6s`, schedule
      `92.8s`, apiclient, blobledger, config/cfgfile, config
      `178.4s`, netguard, storage, offline `68.7s`, live `203.1s`,
      reports `128.9s`, version, tui, script `31.3s`, dogfood,
      plugin/gendocs, plugin/testplugin (no test files), plugin
      `125.4s`, cmd/gendocs-cli, cmd/testo-client, cmd/devtool, db
      `471.4s`, cmd/testorama-srv `45.0s`; the heavy packages by
      families (one name per invocation): ops eleven (`TestRegistryStealAfterWorkerDeath`,
      `TestRegister`, `TestStorageViewReadPathBudget` `310.3s`, the
      usage, reconcile, oneshot, advisory and Postgres families), ingest
      twenty-seven (the plugin activation E2E on the 0750 plugin
      dirs, the profile harness, the dedupe, blob-plane, retry and
      service families), auth eighteen (the token format, the session
      and origin cookies, the OIDC suite, the rate limit, the log
      law); the whole auth package, a 25 m entry of
      `scripts/test-heavy.txt`, was stopped at 889 s under the
      recipe's 20 m default (`testf__auth.log`, not a red). `just
      build` exit 0, `go vet ./...` exit 0, gofmt 0 files, the
      vocabulary gate `OK` (3059 files), `npx --no-install openspec
      validate fix-lint-gosec --strict` valid; no em-dash on an added
      line (0); no pre-existing red met. HELD FOR TASK 6: none: the
      fixture's tasks 2, 4 and 5 read open with no STARTED note on
      the tip, so no file was held and the eight files' findings
      were paid here (`profile_harness_test.go` 13,
      `defects_attach_cost_test.go` 5, `jobs_test.go` 3,
      `usage_rollup_test.go` 3, `usage_perf_test.go` 2,
      `service_test.go` 2; the other two were Z4's and Z5's).
      READINGS CORRECTED FOR THE REVIEW: (1) `offline/export.go` :189
      :218 :221 :229 (the design's `:221` rules 0600): the export is
      the user's own static tree (`testorama report --export DIR`),
      read by the user's browser, a static server or an artifact
      collector, so R-LG-3's second clause applies and the modes stay
      under directives naming the reader; one literal restores 0600
      if the review overrules. (2) `cmd/devtool/examples.go` :111 :322
      and `plugin/gendocs/main.go:55`: the devtool's state file and
      directory take the literals (the developer's own tool); the
      generated schema and reference stay 0644 (a committed artifact,
      as `cmd/gendocs-cli`). (3) `auth/key.go` and `tui/wash.go` are
      bounded by CONSTRUCTION now (no conversion left), which is the
      bounds check's root form. (4) The four G115 on `imports.go`'s
      new lines are the lane's own, directed with their bounds.
      OUTSIDE THE ZONE, NAMED: `just dev test 'A|B' <pkg>` loses the
      focus's quoting (the pipe reaches the shell: `sh: 1: TestUnits:
      not found`), so the families ran one name per invocation;
      `dev test` takes no timeout (the recipe's 20 m default), which
      the heavy packages' ceilings in `scripts/test-heavy.txt`
      outrun; `tui/exec.go` `commandWithArgs` indexes `fields[0]` of a
      blank-only $EDITOR (a panic the rule never reported; not a
      finding, not fixed); the 40 remaining findings are the other
      linters' (errcheck, rowserrcheck, sqlclosecheck, staticcheck,
      ineffassign, contextcheck), not this class's.

- [x] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (the
      master alone), until the last key reads zero. The wave's code
      lands by strict pathspec; on the committed tree the master runs
      `bash scripts/lint-baseline.sh write` (which refuses any rise or
      new key), reads the file's diff against the lane's evidence (the
      same keys lowered or dropped, the same numbers, plus nothing),
      and lands the file as its own commit; then the committed-tree
      battery, its lint leg green with the lowered file. ORACLE: the
      battery's log shows `lint-baseline: green` with the lowered
      total; `git log` shows the code commit and the file commit
      consecutive; the file's diff is lowered counts and dropped keys
      only; the vocabulary gate; no em-dash on an added line (a grep
      over the diff, zero). AFTER THE LAST WAVE AND TASK 6: the file
      holds its header alone (no key): recorded, and task 7 starts.
      (DONE FOR WAVE 1, 2026-12-02: the code at 5536814f (Z1's ten
      product files and the M-G2 test, Z2's forty-seven test files,
      the reviews' six folds, design 3.8's sentence, this directory;
      the vocabulary gate 0, no em dash on an added line), THE FILE
      at b67f9660, consecutive: `internal/server gosec 176` DROPPED,
      the package's last key of this class, nothing risen, 184 keys
      to 183, 1972 findings to 1796; `just lint` on the committed
      tree GREEN. THE REVIEWS OF RECORD: the opus review of Z1
      (f0f85635) FIX-FIRST on two comment texts (a directive's false
      fact about ExportYAML; the deletion cookie's comment reason:
      Secure is no part of a cookie's identity, the gain parity),
      folded by the master, every ruling standing (the G115, the five
      G705 with the reports correction right, the G124 product change
      landing before Z2); the sonnet review of Z2 (1a23cbe5)
      FIX-FIRST on four text-and-rename items (the url-userinfo
      directive's fact; a nolint a key rename cleared; two fixture
      constants renamed un-credential-shaped; a comment pointing at a
      DELETE that is not there), folded by the master with the two
      tests green and the lint zero. The master's verification before
      the commit: the build, gofmt, vet, the M-G2 and M-G8 tests and
      five neighbours green (TestTrackerWebhookFloodGuardE2E red once
      in the batch, green alone twice and on HEAD: the load flake),
      the vocabulary gate.)

- [x] 6. THE HELD FILES (the residue; the files a wave could not take
      because a lane of another change held them: at the birth 37
      findings in eight files the template fixture's design 10 routes
      (`internal/ingest/profile_harness_test.go` 13,
      `internal/db/defects_attach_cost_test.go` 5,
      `internal/triage/plugindetector_main_test.go` 5,
      `internal/query/readpaths_baseline_test.go` 4,
      `internal/ops/jobs_test.go` 3, `internal/ops/usage_rollup_test.go`
      3, `internal/ops/usage_perf_test.go` 2, `internal/ingest/service_test.go`
      2; NOT `internal/ops/oneshot_test.go` (2 findings) and NOT
      `internal/db/storage_v2_test.go` (2 findings): the fixture's
      design 10 lists both NOT ROUTED (`sqlitePassDB`, NO-SCHEMA; and
      `package db`, INTERNAL-TEST), so both are paid in wave 4); by
      this change's time the fixture has landed and most were paid in
      their waves). The master
      schedules this task when each holder has landed; a file never
      held was paid in its wave and this task records it. ORACLE: M-G1
      for the files; M-G7; the evidence diff; the master's lowering as
      in task 5. REVIEW: sonnet (test files).

- [x] 7. THE END OF THE DEBT LIST (design 9, RULING R-LG-10; zones:
      `scripts/` (the new guard script; the two deletions), the
      `justfile` (the `lint` recipe and the battery's line),
      `.golangci.yml` (two comments), the docs page's lint section and
      its three gates-table rows (LAST in the page's order: the task
      waits its turn behind the changes in flight), `DEVELOPMENT.md`'s
      row; the three spec letters are this change's deltas). AFTER task
      6's landing shows the file with no key: (a) the guard moves
      VERBATIM from `scripts/lint-baseline.sh` step 1 to
      `scripts/lint-directives.sh` (the file walk's two branches, the
      fewer-than-ten refusal, the awk block and its regex, the red line
      naming file and line; the header comment stating the law and the
      origin); (b) the `lint` recipe becomes the shebang recipe of
      design 9 (the guard, then the plain `golangci-lint run ./...`,
      the reduced leg when the linter is absent); (c)
      `_check-committed-full`'s lint line becomes `just lint` (the
      pinned route gone with the variable); (d) `git rm
      scripts/lint-baseline.sh scripts/lint-baseline.txt`; (e) the two
      comments of `.golangci.yml` (the guard's new script; R-L6
      resolved as R-LG-9 with the reading); (f) the docs page's rows
      and section, `DEVELOPMENT.md`'s row; (g) the spec letters, three:
      this change's deltas are the final letters (the archive applies
      them: `ci-release`'s RENAMED block and its two MODIFIED blocks
      under one section, `security`'s MODIFIED block; design 9.7). ORACLE: M-G9 (a planted finding in a scratch copy fails
      `just lint` naming package, linter and line, no baseline in
      between); M-G10 (a scratch void directive fails
      `scripts/lint-directives.sh` before the linter runs, naming file
      and line; the same file without it passes); M-G11
      (`golangci-lint run ./...` on the committed tree prints `0
      issues` and exits 0: the first zero since 2026-11-06, recorded);
      M-G12 (`LINT_BASELINE` exported to a scratch file changes
      nothing: recorded); `just -n lint` prints the recipe without a
      parse error; `just check lint` and `just lint` agree on the same
      tree; `golangci-lint config verify` passes and `run` prints no
      warning (the R-L3 rule still excludes, the preset still applies);
      `just docs build` green with the page; every recipe the section
      names exists in `just --list` (a grep, zero misses); the
      vocabulary gate; no em-dash on an added line (a grep over the
      diff, zero). REVIEW: OPUS whole (the recipe, the new script, the
      three letters); the reviewer re-plants M-G9 and M-G10.
      (THE TASK 7 DONE NOTE, 2026-12-04 09:45 by the box clock, BY
      THE TASK 7 LANE, in its own clone of the branch,
      `$HOME/.tmp-ci/lint-end-clone` over `c6dc741d` (the brief's tip
      30129f82 or later: the branch had moved two ledger commits); the
      identity tbxy-agent[bot], the environment's GIT_ variables kept;
      the worktree never edited, nothing pushed; stopped before the
      review). THE STATE THE LANE MET: eight reads of the held clone
      `/home/tobias/.tmp-ci/lint-held-clone`, 180 s apart (08:55 to
      09:25), showed ONE of its three commits (`9e11e387`, the
      resource class's) until the eighth, and a second just after it
      (`4093aaed`, the mechanical class's); the third (the context
      class's) was uncommitted. So the lane's tip is the INTERIM FORM
      (the two files in place behind a switch the recipe reads) and
      the LANDING FORM sits on its own branch. THE COMMITS. On the
      lane branch `design-testorama-allure-architecture`: `2b9e34d9`
      (the task's code) and `f44b48e0` (the interim switch: while
      `scripts/lint-baseline.txt` holds a key the `lint` recipe reads
      through the list's script, as before; the list at its header
      alone, or gone with its script, flips it to the guard and the
      plain run); the tasks note after them. On `lint-end-landing`,
      for the master's landing merge once the list reads zero:
      `407304e0`, the `git rm` of the two files with the switch
      removed, its `lint` recipe `2b9e34d9`'s byte for byte (`git diff
      2b9e34d9 -- justfile` on that branch is empty). On
      `lint-end-scratch-held` (`f96bea23`): the landing form plus the
      held clone's two commits, merged for the plain run's reading
      beside theirs. (a) THE GUARD, `scripts/lint-directives.sh`:
      `:81` `go_files` (identical to the script's), `:95`
      `guard_directives` (the mktemp prefix and the echo prefix carry
      the new name; the awk block and its regex byte-identical; one
      green line added at `:127`), `:101` the fewer-than-ten refusal,
      `:107` the red line, `:126` the summary; the law `:7`, the
      origin `:16`. (b) THE RECIPE, at `2b9e34d9` and on the landing
      branch: `justfile:932` (`lint`), `:937` the guard, `:938` the
      fresh private cache (`mktemp -d "$TMPDIR/lint-cache.XXXXXX"`),
      `:939` its EXIT trap, `:940-941` the run under
      `GOLANGCI_LINT_CACHE` and `FAIL_ON_WARNINGS=1` in the compile
      slot, `:942-944` the reduced leg; at the lane tip `f44b48e0`
      (the interim form) the same recipe at `:938-952`, the switch at
      `:942-943` (its comment `:928-933`).
      (c) THE BATTERY: `justfile:2311-2315`, `just lint` (`:2319-2323`
      at the lane tip). (d) THE
      DELETIONS: on `lint-end-landing` only. (e) THE CONFIG'S
      COMMENTS: `.golangci.yml:10` (the guard's script), `:58` (R-L6
      resolved as R-LG-9 with the reading), and two the task does
      not name, `:32` and `:80` (the baseline script and the baseline
      named again: reworded). (f) THE DOCS: `test-strategy.md:26`,
      `:27`, `:34` (the rows), `:922` (the section "The lint gate"),
      `:975` (the last gate's parenthetical, which named the
      baseline's route); `DEVELOPMENT.md:63`. (g) THE LETTERS: the
      change's delta as it stood, plus, in the "honest" block, the
      fresh, private cache as the RECIPE's (its paragraph and its
      scenario, `specs/ci-release/spec.md:101-115`) and the warning
      sentence with its scenario (`:106`, `:123`); design 9.7 says
      "carried whole, ONE amendment", but the fresh-cache law
      (fix-lint-gate-fresh-cache, archived after the design was
      written) is in the main block the delta replaces, so it is
      carried, reworded for the recipe. ORACLES (the logs under
      `$HOME/.tmp-ci/lint-end-logs/`): M-G9 RED: a planted `unused`
      function in a `git archive` extract of `2b9e34d9` (no .git:
      the find branch), `internal/ids/zz_planted_scratch.go:5:6: func
      zzPlantedUnused is unused (unused)`, 40 issues (the 39 and the
      plant), exit 1 (`13-M-G9-planted.log`; against run A,
      `13-M-G9-diff-vs-A.log`). M-G10 RED then GREEN: a scratch void
      directive at `internal/ids/zz_scratch_void_directive_test.go:7`
      and `:11` refused naming file and line, exit 1; the same file
      in the parsed form green; through the recipe with a stand-in
      linter first on PATH the guard refused BEFORE the linter ran
      (`02-M-G10-guard.log`); the fewer-than-ten refusal on both
      branches (`03-guard-fewer-than-ten.log`). M-G11 OWED to the
      landing merge: the plain run read `39 issues` on the lane tree
      (exactly the list's 14 keys), `17 in 4 keys` on the landing form
      plus the held clone's first commit (its own task 6 note's
      expected numbers), and `7 in 1 key` (`internal/server
      contextcheck 7`, the context class's residue) plus its second
      (`18-H-held-1-commit.log`, `21-H-held-2-commits.log`); its third
      is not in. M-G12: `LINT_BASELINE` exported to a bogus file (every
      count 999) changed nothing, run B's 39 finding lines being run
      A's line for line (`12-AB-agree-and-M-G12.log`); the variable's
      only reader on the tree is the script the landing deletes. THE
      LANE'S ONE `dev lint` (now `just lint`) on `2b9e34d9`: RED, `39
      issues` (`10-A-dev-lint.log`, `10-A-attribution.log`); `just
      check lint` agrees (`11-B-check-lint-M-G12.log`); the caller's
      `GOLANGCI_LINT_CACHE` directory left empty and the recipe's own
      cache directory gone after every run. THE INTERIM FORM
      (`f44b48e0`) on the lane tree: the old route, `green: 39
      findings in 14 keys` (`20-I-interim-old-route.log`); the
      switch's two states proven with a stand-in linter
      (`19-switch-both-states.log`). `just -n lint` parses, both forms
      (`01-just-n-lint.log`, `16-just-n-lint-interim.log`);
      `golangci-lint config verify` exit 0 (`04-config-verify.log`);
      `run` printed no warning on any reading; a DEAD RULE is red
      only under `FAIL_ON_WARNINGS=1` (exit 2 against 0 without:
      `15-dead-rule-warning-red.log`); `just docs build` strict green
      through the devtool in 4m21s, the built page carrying the
      section (`08-docs-build.log`); every recipe the section names in
      `just --list`, zero misses (`07-recipes-named.log`); the
      vocabulary gate OK (`05-vocabulary-gate.log`); no em dash on an
      added line (`06-em-dash-grep.log`); `openspec validate
      fix-lint-gosec --strict` valid (`14-openspec-validate.log`). One
      run discarded and recorded as void: the first reading of the
      scratch branch with two held commits raced the lane's own
      checkout of another branch (`21-*.VOID-raced-tree.log`); the
      recorded one ran in the foreground with the tree held still.
      FLAGGED, OUTSIDE THE ZONE (never edited): `cmd/devtool/delegates.go:296`
      (a comment naming the old script's cache) and
      `cmd/devtool/registry.go:49` (`dev help`: "against the
      baseline"); `openspec/FOLLOWUPS.md` (3 lines),
      `openspec/changes/add-db-template-fixture/tasks.md` (4) and
      `openspec/changes/fix-repo-layout/design.md` (2), records naming
      the route; and fix-lint-mechanical's "honest" block, which
      predates the fresh-cache letter and would drop it at its
      archive. The report:
      `_work/briefs/impl-lint-gosec-task7.report.md`.)

- [x] 8. THE BATTERY AND THE ARCHIVE (the master's). The code of task
      7 lands by strict pathspec; the committed-tree battery runs
      (M-G13: its lint leg is the guard and the plain run, `0 issues`
      on the committed tree, the legs after it running; the battery's
      log under `$TMPDIR` with the `fls-` prefix). Then the change
      archives, and it cannot archive before `fix-lint-mechanical`,
      `fix-lint-resources` and `fix-lint-context` have archived (the
      security delta stands on L3's and L4's letters, the ci-release
      "honest" block on L2's); at the archive, each delta's block is
      diffed against the main block, only this change's hunks differing;
      `grep -E ' gosec [0-9]+$' scripts/lint-baseline.txt`
      is moot (the file is gone); `ls scripts/lint-baseline.*` prints
      nothing; `git log` shows the deletion commit and the archive
      commit consecutive or with only the battery's record between;
      `npx --no-install openspec validate fix-lint-gosec --strict`
      passes; the archive commit carries the change under
      `openspec/changes/archive/` with the tasks' DONE notes whole,
      and the main specs carry the final letters ("The lint gate is
      plain and guarded", renamed from the debt list's requirement,
      "The lint gate is honest", and "Hardened static analysis").

- [x] 9. THE 39 INGEST G701 SITES, READ BY HAND (fix-lint-gate-fresh-cache,
      design R-C4; RULING R-LG-7's READING, never its directive; the
      master schedules it before the archive, task 8). WHY THIS TASK
      EXISTS: gosec's G701 count in `internal/ingest` varies run to run
      on one tree (2 or 39 G701 in fifteen fresh readings, the key
      `internal/ingest gosec` 68 or 105; only that key moves), so a
      reading of it cannot be compared to a file; RULED outcome (a): ONE
      path-scoped exclusion in `.golangci.yml` (`.golangci.yml:61-72`,
      under `linters.exclusions.rules`: `path: ^internal/ingest/`,
      `linters: [gosec]`, `text: G701`), the key 68 to 66 at that
      change's landing, and the 39 ledgered HERE by file and line,
      `internal/ingest` unchanged since `e7d94975` where they were read.
      THE 39 (the 37 of the 1663 reading and the 2 stable ones):
      `casedesc.go:275`, `globals.go:413`, `labelkinds.go:44`, `:50`,
      `:78`, `:106`, `requirements.go:261`, `:348`, `:374`, `:395`,
      `:421`, `:428`, `:438`, `:445`, `:534`, `service.go:818`, `:835`,
      `:862`, `:1135`, `:2270`, `:2291`, `:2318`, `:2459`, `:2502`,
      `:2519`, `:2560`, `:2621`, `:3019`, `:3057`, `:3228`, `:3336`,
      `:3436`, `:3462`, `:3488`, `:4069`, `space.go:71`,
      `textdict.go:45`, and `owner_shape_seed_test.go:140` and `:200`
      (design 3.7's two). THE LAW: each statement's VARIABLE PART is
      read by hand under design 3.7 (R-LG-7): a statement whose text
      carries a USER VALUE is a SECURITY fault (BLOCKED, the ledger's
      item 8 as a security bug, fixed in code); a constant text with
      bound values is recorded as such, naming the list where an
      identifier comes from one. NO DIRECTIVE is written on any of the
      39 while the rule stands: exclusion rules run before the nolint
      filter, so a `//nolint:gosec` on an excluded line is reported
      unused by nolintlint (a new or higher key, red; the round-2
      probe); so design 3.7's planned directive at
      `internal/ingest/owner_shape_seed_test.go:200` (and `:140`) DOES
      NOT APPLY while the rule stands, and the gosec lanes in flight
      are told (no R-LG-7 directive on an `internal/ingest` G701 line,
      fix-lint-gate-fresh-cache R-C5). R-LG-7's other 27 G701 (the 19
      backfill product sites and 8 test sites, every one in
      `internal/db`, stable in every reading) stay in the gate and in
      design 3.7's form, untouched. THE RULE'S EXIT: only when twenty
      fresh readings WITHOUT it agree on `internal/ingest gosec` (the
      variance gone, upstream or by code that removes the taint); then
      R-LG-7's directive form may return, on a line every reading
      reports. Task 7's deletion of the script does not remove the
      rule. ORACLE: the 39 verdicts in this task's DONE note, each by
      file and line (the variable part named: constant, or user value;
      a fault fixed in code with its test); no `//nolint:gosec` on any
      of the 39 lines while the rule stands (a grep, zero); the
      vocabulary gate. REVIEW: OPUS (a gosec finding is a security
      reading).

## THE LANDED WAVES (the master's notes, 2026-12-04 08:50 by the box clock)

- Task 2, wave 2 (Z3 with Z4): the Z3 half at `9471fd4d`, the Z4 half
  at `c088ff1d` (the baseline `c2750659`... see the ledger: the keys
  dropped at the wave's landing).
- Task 3, wave 3 (Z5 with Z6): the Z6 half at `c2750659`, the Z5 half
  at `e9ba1cad` (the baseline `0b8596a0`).
- Task 4, wave 4 (Z7): `15a905ee` (360 findings: 145 fixed, 215 under
  directives; the GLM review APPROVED), the baseline `aa934625`: the
  debt list at 39 findings in 14 keys.

## TASK 9's READING OF RECORD (the master's note, 2026-12-04 08:55 by the box clock)

Read by hand (sonnet, 6722d763; the table of 39 sites at the tip in
`_work/briefs/reading-gosec-task9-ingest-g701.md`): 37 CLEAN, 2 CLEAN
WITH A NOTE, 0 SECURITY FAULT. No statement's SQL text carries a user
value: 27 sites pass one constant statement through `Rebind` with every
value bound; two take their literal from the builder in
`internal/db/ingestplans.go`; the WHERE fragments, the `FOR UPDATE`
suffix, the placeholder lists and the `INDEXED BY` pin vary only by
server config, chunk size or the dialect; user filenames go in the bind
args. THE TWO NOTES: `textdict.go:45` builds `INSERT INTO `+table+``
with the table name from a closed set (two callers: "messages" and
"traces"; ROUTED to the next micro: a two-case switch inside
`textDictID`); `owner_shape_seed_test.go:200`, a seeder test's own
five-name list. The task's "unchanged since e7d94975" was stale (31
files moved in `internal/ingest`); every line was mapped to the tip
and read there: none vanished, none reworded. RULING R-LG-7's outcome
(a), the path-scoped exclusion, stands.

## THE MASTER'S NOTES (2026-12-05)

- Task 6 DONE: no file left held: the held files were paid by their
  waves and by the resources and mechanical passes (`oneshot_test.go`
  and `storage_v2_test.go` in wave 4); the fresh-cache lint `0 issues.`.
- Task 7 DONE: 5f4a4c4c (the guard script, the plain recipe under a
  fresh private cache, the docs page, the "honest" letter), 13da3634
  (the note), abf9114d (the two deletions; opus's two help-text folds);
  opus review APPROVED-WITH-FOLDS; M-G9, M-G10 and M-G12 red and green
  as specified; M-G11: `just lint` printed `0 issues.`, THE FIRST ZERO
  SINCE 2026-11-06; the interim switch never reached the branch; task
  9's hand reading: 37 clean, 2 clean with a note, 0 security faults.
- Task 8 DONE: M-G13 met by the battery's legs read individually on the committed tree on
2026-12-05 (the quiet readings of record: `just lint` `0 issues.`, the
sweep 61 packages `ok`, the web leg's two allowed reds, the builds and
the strict docs build; the server battery's cut at its 20 m alarm is a
ledger item, `fix-server-battery-bound`: R1 and R2 landed, its cost
setter owed a quiet proof run). The deletion commit and this
  archive commit are not consecutive (the ledger's entries between):
  recorded. The main specs carry the final letters through this
  archive. Archived with fix-lint-mechanical in one commit.
