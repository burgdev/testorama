# Tasks

- [ ] 1. THE MODEL: external_links (lnk_) + link_types, the seeds,
      defect_issues rewrite to type_key='issue' owner_kind='defect';
      org_id/project_id stamps (the house pattern); the service
      layer (type checks, unknown => other); OpenAPI; red-first
- [ ] 1b. THE CLEANUP: polymorphic owner_id gets NO FK cascade —
      explicit cleanup on defect delete + in purgeCases + an
      orphan-sweep test
- [ ] 2. THE TYPE SETTINGS: the org-settings Link types editor
      (label, icon picker from the palette, has_state toggle, drag
      order; the builtin issue protections; 409 on in-use delete);
      the snapshot/settings export
- [ ] 3. THE ICONS: the TorIcon LINK_ICONS palette (~24 curated
      glyphs, static imports); the icon-name storage + link fallback;
      link_templates.icon served by the same palette
- [ ] 4a. THE TESTCASE OWNER: the .../testcases/{case}/links
      routes + OpenAPI + permissions (case-view's Links tab depends
      on this)
- [ ] 4b. THE UI: the Links tab (grouped by type, issue first, closed
      dimmed-but-visible); the add bar with the type picker
      (buttons-when-room); the open/close lifecycle on manual rows
      (tracker rows read-only state); counts = open issue-type only;
      the tracker glyph beside the type icon
- [ ] 5. THE MERGE: source links MOVE to the survivor, deduped on
      url (MergeDefects writes none today)
- [ ] 5b. THE COMPOSER + TRACKER: CreateIssueSync/issues-create keep
      their names, creating issue-type links; the webhook round-trip
      unaffected (adversarial test)
- [ ] 6. Gates: + a docs task per rule 6 (the how-to page + nav); go + web batteries; the ULID law (dfx_); the copy
      laws; DOM evidence
