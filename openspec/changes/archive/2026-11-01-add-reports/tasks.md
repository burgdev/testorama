## 1. Vendored viewer

- [x] 1.1 Vendor pinned @allurereport/web-awesome dist + VENDORED.md (version, upgrade
      checklist); serve at /report-viewer/{launchId}/ (immutable per vendored version);
      inject brand.css (brand palette slots + unified font stack per DESIGN.md)
- [x] 1.2 Golden fetch-contract fixture (headless recording) + CI gate
      (internal/reports/testdata/golden-fetch-paths.json + TestGoldenFetchContract;
      vendored assets walked from the manifest at test time)

## 2. Synthesizer

- [x] 2.1 Data-file synthesizer: widgets, tree, test-case files, attachment refs
      (decompress-on-get), placeholders for pruned/missing
- [x] 2.2 History synthesis policies (branch / baseline) from aggregates
      (launch props `report.history` / `report.history.baselines`; trend feeds the
      dynamics chart — TestHistoryPolicies)
      - [ ] merged-shard (`all` scoped to the matrix shards of one logical run,  <!-- deferred: web report wave (no-iframe integration landed) -->
            `parent_launch_id`): NOT delivered — no migrations in this change, and
            the column does not exist yet (introduced by add-ui-shell's launch
            grouping). Today `report.history=all` spans every project launch
            (cross-branch trend), which is a superset, not merged-shard grouping.
- [x] 2.3 Per-launch ETag (counters + case-stats hash), live re-synthesis while live,
      "report unavailable" fallback + branding options at synthesis time

## 3. UI + tests & commit

- [ ] 3.1 SPA mount: launch Report tab (iframe), link-mode rendering incl. named  <!-- deferred: web report wave (no-iframe integration landed) -->
      multi-links (label + URL, user-supplied, any format, noopener, never iframed)
      — BLOCKED on add-ui-shell (no SPA in the tree yet); backend surface delivered:
      GET …/launches/{l}/report answers {mode, url, links, viewer} for the tab to
      route on (TestReportStatusAndLinkMode)
- [x] 3.2 Integration: embedded render e2e on fixture launches (assert synthesized files
      against the golden set incl. history policies), ETag revalidation, fallback path,
      link mode — dual review, fix, commit
      (internal/reports/synthesize_test.go + internal/server/it_reports_test.go;
      dual review + commit still pending — not committed per zone rules)
