# Tasks

- [x] 1. Red: a first push under a user with exactly one space mints
      the project IN that space (resolution 3)
- [x] 2. Red: an explicit space parameter (CLI flag + API field; slug
      and id both) wins at mint (resolution 1); a wrong/foreign space
      400s naming what was sent
- [x] 3. Red: a user with multiple spaces and no explicit space gets
      the honest refusal naming their spaces (not silent ungrouped);
      auth=none keeps ungrouped
- [x] 4. BLOCKED — the token-scoped space (resolution 2): the token
      model carries NO space scope today (api_keys holds projects +
      scopes + pinned version only; PATs are capped key rows — no
      space binding exists to resolve). Skipped cleanly; the tier is
      documented in ingest/space.go. The owner's wording for the gap:
      "if user (or token) belongs to only one space this is the
      default" — the TOKEN half rides the OWNER resolution instead
      (a PAT resolves its owner's single space), which the same
      wording sanctions. A true token→space scope (mint keys scoped
      to one space) needs an api_keys schema change — its own change.
- [x] 5. Existing projects unchanged (the space only resolves at
      mint; a re-push never moves a project)
- [x] 6. The CLI: the flag documented (help + the quick-start's push
      mention); the API explorer entry
- [x] 7. Gates: the ingest + server upload suites; the docs build;
      vocabulary
