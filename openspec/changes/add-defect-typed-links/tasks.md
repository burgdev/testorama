# Tasks

- [ ] 1. THE MODEL: migration (defect_extlinks + link_types, the
      seeds, defect_issues rewrite to type_key='issue'); the service
      layer (type checks, unknown => other); OpenAPI; red-first
- [ ] 2. THE TYPE SETTINGS: the org-settings Link types editor
      (label, icon picker from the palette, has_state toggle, drag
      order; the builtin issue protections; 409 on in-use delete);
      the snapshot/settings export
- [ ] 3. THE ICONS: the TorIcon LINK_ICONS palette (~24 curated
      glyphs, static imports); the icon-name storage + link fallback;
      link_templates.icon served by the same palette
- [ ] 4. THE UI: the Links tab (grouped by type, issue first, closed
      dimmed-but-visible); the add bar with the type picker
      (buttons-when-room); the open/close lifecycle on manual rows
      (tracker rows read-only state); counts = open issue-type only;
      the tracker glyph beside the type icon
- [ ] 5. THE COMPOSER + TRACKER: CreateIssueSync/issues-create keep
      their names, creating issue-type links; the webhook round-trip
      unaffected (adversarial test)
- [ ] 6. Gates: go + web batteries; the ULID law (dfx_); the copy
      laws; DOM evidence
