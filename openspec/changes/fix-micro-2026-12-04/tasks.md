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
- [x] 2. THE GLM REVIEW (routine, ruling 1; by reading: each diff is the
      item). ORACLE: the record.
- [x] 3. THE MASTER LANDS by pathspec; archived. ORACLE: the note.

## DONE (the master's landing note, 2026-12-04 04:45 by the box clock)

- Task 2: the GLM review APPROVED-WITH-FOLDS, 0 fix-first
  (`_work/briefs/code-review-fix-micro-2026-12-04.round1.md`): lineage A
  true on the landed tree (the Preferences link in the rail's tail and
  the More sheet as anchors at every width and auth state; 79 of 79
  specs over the three touched files; the alpha wording in all three
  places; the config key under the docs hooks); lineage B byte for byte
  as merged, three mutants red; the re-pin of 93 cites digits only, 47
  re-read on HEAD. Two verbatim folds landed with this note: the More
  trigger's aria-label in the sheet's new order; two citations
  annotated (the removed adapter and the block now `:822-839`).
- Task 3: lineage A landed at `4f6bddcf`, lineage B inside the R9b
  merge `fb8e1391` with its re-pin `66149578`; archived here.
- ROUTED: on a merged plugin row at 390 the plugin id is title-only
  (R9b's UI fix round 4 groups the proposals by plugin: the ruling in
  its design 10); `scripts/docs-versions-check.mjs` fails at HEAD since
  R9b's zone S regenerated the canonical spec without the dated copy
  (R9b's fix round 4 recuts it).
