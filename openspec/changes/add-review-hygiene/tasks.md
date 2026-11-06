# Tasks

- [ ] 1. Tracker leak: initTracker lifetime fix (server.go:377) + the
       closed-DB spam regression test
- [ ] 2. CSP-test mystery: root-cause + fix (test or code, not
       suppression)
- [ ] 3. isShellPath drift-law guard: router-table ⇄ allowlist test
- [ ] 4. "launch" gate back to hard 0 (allowlist legitimate uses or
       reword prose)
- [ ] 5. N3 flaky-data: cnt_flaky=1 but no row flagged — fix + test
- [ ] 6. N6 dashboards: exclude hidden runs from aggregates + test
- [ ] 7. KPI latest-run: empty-run targeting fix + test
- [ ] 8. add-spaces 6.1: space landing page (member projects +
       aggregate health)
- [ ] 9. add-spaces 6.2: space scope for dashboards/metrics/exports
- [ ] 10. add-import-parallel + add-report-redesign +
        add-integration-hardening remainders: verify, complete or
        re-spec
- [ ] 11. Review (sonnet-5-5), fix round, commit, archive; close
        openspec/FOLLOWUPS.md as a pointer
- [ ] 12. (from storage-tail review) Pin docs one-liner: the pin
        exemption is TTL-only; the DELETE-intent branch is pin-blind —
        one line in docs/how-to/storage-analytics.md pin section
- [ ] 13. (from storage-tail review) Negative test: visibility filter
        (not hidden run) causing empty case history stays SILENT (no
        page.state) — internal/query/service.go:1366
