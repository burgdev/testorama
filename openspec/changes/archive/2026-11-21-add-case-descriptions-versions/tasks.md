# Tasks

- [x] 0. THE SOURCE (the gap): ingest does NOT parse description/
      descriptionHtml today (importfmt drops them) — parse both at
      ingest (allure2, allure3, the report format); descriptionHtml
      sanitized through the fix-case-view allowlist
      (DONE, Go seam: model/deschtml.go — the GitLab-style allowlist,
      stdlib-only; ingest/allure2.go parse; importfmt report.go +
      allure3.go carry both fields through the result-file shape)
- [x] 1. THE GO SEAM: test_cases.description + the pin semantics +
      the last-result sync (write ONLY on change via a stored hash;
      LAST = newest by result time, not ingest order — a late old
      run never overwrites; description_source_at); case_revisions
      (crev_ ULIDs) emitting audit rows (Activity reads the ONE
      changelog timeline, joining the revision tag/number); the
      version key QUALIFIED (label:<k> | property:<k> — versions
      usually live in run properties); label promotion VIA the
      existing label_kinds registry (a use_case flag; defaults
      severity/epic/feature/story/owner) — no parallel settings
      list; OpenAPI; red-first
      (DONE, Go seam: migration 00052_case_descriptions; ingest/
      casedesc.go — LAST=newest by result time, strictly-newer guard,
      change-only hashes, manual-only revisions; query/casedesc.go —
      pin/reset/revisions/tag capture; label_kinds.use_case flag;
      cases.version_label validated + resolved project>global;
      OpenAPI schema regions additive; red-first suites in model,
      ingest, importfmt, query. Web routes + surfaces ride the
      case-view sibling)
- [x] 2. THE UI: the description editor (markdown, the fix-case-view
      renderer) with the pin/reset; the revision timeline on the
      Activity tab (the version tags rendered); the label chips
      (DONE, web half: CaseDescriptionCard on the case detail's landing
      tab — TorMarkdown/TorMarkdownEditor foundation, pin chip +
      reset-to-latest with the inline confirm, the 64 KiB byte-cap
      guard, 404-degrades while the seam's routes land; the promoted
      label chips (kind asc, value asc); Activity = the ONE changelog:
      revision rows render the increment with the version tag BESIDE
      it + the CREV- short id (ULID law) + the bounded value excerpt,
      live via case.description.updated SSE; web/tests/
      caseDescription.spec.ts; DOM evidence _work/case-descriptions/)
- [x] 3. THE SETTINGS: the two keys in the settings surfaces
      (cases.version_label, cases.label_keys with the curated
      defaults)
      (DONE, web half, RESHAPED with the seam: label promotion rides
      the label_kinds registry's use_case flag (NO parallel
      cases.label_keys list) — the registry's Offered-as column gains
      the "case label" chip; cases.version_label gets the
      CaseVersionLabelForm in Settings > Labels and properties at the
      project AND global planes (InheritableSetting chain, client-side
      qualified-key validation mirroring ParseCaseVersionKey, the
      global row stores the JSON-encoded string per the Go reader))
- [ ] RULING CARRIED (asked, not picked): do SYNCED (non-manual)
      description changes append a revision (author system, tagged
      from that result)? The owner's 'each change increases the
      version' suggests YES — BLOCKED for the owner's word.
- [ ] 4. Gates: + the millions bar (the per-result description sync
      on the ingest path); a docs task per rule 6; go + web batteries; the ULID law; the copy laws;
      markdown rendering via the shared foundation (no second
      renderer)
