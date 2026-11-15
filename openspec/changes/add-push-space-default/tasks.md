# Tasks

- [ ] 1. Red: a first push under a user with exactly one space mints
      the project IN that space (resolution 3)
- [ ] 2. Red: an explicit space parameter (CLI flag + API field; slug
      and id both) wins at mint (resolution 1); a wrong/foreign space
      400s naming what was sent
- [ ] 3. Red: a user with multiple spaces and no explicit space gets
      the honest refusal naming their spaces (not silent ungrouped);
      auth=none keeps ungrouped
- [ ] 4. The token-scoped space (resolution 2) if the token model
      carries space scope today — else document the gap as BLOCKED
      with the owner's wording
- [ ] 5. Existing projects unchanged (the space only resolves at
      mint; a re-push never moves a project)
- [ ] 6. The CLI: the flag documented (help + the quick-start's push
      mention); the API explorer entry
- [ ] 7. Gates: the ingest + server upload suites; the docs build;
      vocabulary
