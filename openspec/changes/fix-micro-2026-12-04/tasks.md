# Tasks: fix-micro-2026-12-04

- [x] 1. THE LIST (zone: the six places named in proposal.md; item 5
      RED FIRST (the rail's tail lacks Preferences: the nav law spec),
      then GREEN; export
      `GOFLAGS=-p=4 GOMAXPROCS=4`; the OpenAPI artifact through `just
      dev openapi`): each item as written, the Docusaurus build green
      (`just dev docs build`), the OpenAPI diff exactly the wording,
      `just lint` once at the end. ORACLE: the four diffs.
      DONE (2026-12-03, the lane; TWO COMMITS ON TWO LINEAGES, the master
      merges): the branch half is the commit carrying this note (items 1,
      2, 3, 5); the R9b-shaped half is `a90ad9b3` on `519d98f5` (items 4
      and 6: the R9b spec files and zone W's section exist assembled only
      there). Item 1: `docs-site/docusaurus.config.ts` (the config is
      TypeScript, not `.js`): the key under `markdown.hooks`, the build
      log free of the deprecation. Item 2: the description in
      `internal/server/openapi.go` + `api/openapi-v1.json` through `just
      dev openapi` (one line each), and the dated docs copy
      `static/openapi-specs/2026-11-09.json` follows byte-for-byte
      (`docs-versions-check`'s own rule). Item 3: the comment beside
      `sqlcInstallLine`. Item 4: 27 citations re-pinned against
      `519d98f5`'s tree (the table in the report). Item 5: RED
      (`shellNavOverhaul.spec.ts`: `expected [ 'Settings' ] to deeply
      equal [ 'Preferences', 'Settings' ]`, five legs incl. every auth
      state; `bottomBar.spec.ts`: the More sheet's order), GREEN 30/30;
      the More sheet drops its separate append (ONE list). Item 6 (the
      lane's choice, option b): the badge drops off merged rows, the
      row's `title` carries the plugin id and the key (a merged row's
      chip, count and two verbs leave the 350px pane no room for a whole
      key; a container query is unruled); the author's floor
      `min-width: 7ch`; RED 3, GREEN 67/67; pairs at 1440 and 390.
      GATES: vue-tsc, eslint, the zone slice (one red, PRE-EXISTING by
      A/B on HEAD: `mobileReportCompact`'s registry CSS pin), the docs
      build, the OpenAPI diff, the vocabulary gate, `openspec validate`
      (both changes), `dev lint` once: green. FOR THE MASTER, also
      pre-existing at HEAD: `TestAPIVersionFixtureGate` reds at both
      versions on `case-history` (a `defects: []` key the goldens lack).
      ORACLE: `_work/briefs/impl-fix-micro-2026-12-04.report.md`.
- [ ] 2. THE GLM REVIEW (routine, ruling 1; by reading: each diff is the
      item). ORACLE: the record.
- [ ] 3. THE MASTER LANDS by pathspec; archived. ORACLE: the note.
