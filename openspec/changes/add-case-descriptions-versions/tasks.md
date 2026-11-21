# Tasks

- [ ] 0. THE SOURCE (the gap): ingest does NOT parse description/
      descriptionHtml today (importfmt drops them) — parse both at
      ingest (allure2, allure3, the report format); descriptionHtml
      sanitized through the fix-case-view allowlist
- [ ] 1. THE GO SEAM: test_cases.description + the pin semantics +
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
- [ ] 2. THE UI: the description editor (markdown, the fix-case-view
      renderer) with the pin/reset; the revision timeline on the
      Activity tab (the version tags rendered); the label chips
- [ ] 3. THE SETTINGS: the two keys in the settings surfaces
      (cases.version_label, cases.label_keys with the curated
      defaults)
- [ ] RULING CARRIED (asked, not picked): do SYNCED (non-manual)
      description changes append a revision (author system, tagged
      from that result)? The owner's 'each change increases the
      version' suggests YES — BLOCKED for the owner's word.
- [ ] 4. Gates: + the millions bar (the per-result description sync
      on the ingest path); a docs task per rule 6; go + web batteries; the ULID law; the copy laws;
      markdown rendering via the shared foundation (no second
      renderer)
