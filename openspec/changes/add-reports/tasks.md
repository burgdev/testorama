## 1. Vendored viewer

- [ ] 1.1 Vendor pinned @allurereport/web-awesome dist + VENDORED.md (version, upgrade
      checklist); serve at /report-viewer/{launchId}/ (immutable per vendored version);
      inject brand.css (brand palette slots + unified font stack per DESIGN.md)
- [ ] 1.2 Golden fetch-contract fixture (headless recording) + CI gate

## 2. Synthesizer

- [ ] 2.1 Data-file synthesizer: widgets, tree, test-case files, attachment refs
      (decompress-on-get), placeholders for pruned/missing
- [ ] 2.2 History synthesis policies (branch / baseline / merged) from aggregates
- [ ] 2.3 Per-launch ETag (counters + case-stats hash), live re-synthesis while live,
      "report unavailable" fallback + branding options at synthesis time

## 3. UI + tests & commit

- [ ] 3.1 SPA mount: launch Report tab (iframe), link-mode rendering incl. named
      multi-links (label + URL, user-supplied, any format, noopener, never iframed)
- [ ] 3.2 Integration: embedded render e2e on fixture launches (assert synthesized files
      against the golden set incl. history policies), ETag revalidation, fallback path,
      link mode; dual review, fix, commit
