# AGENTS.md — Testorama

Self-hosted, Allure-native test-results platform. Go single binary,
SQLite/Postgres, embedded Allure viewer, Vue 3 SPA in `web/`.
Architecture: `DESIGN.md`, `PRODUCT.md`, `openspec/`.

**Working a lane (any role)? Load your skill first** — `.agents/skills/`:
`lane-master` (orchestration), `lane-worker` (implement/fix),
`lane-spec-reviewer` / `lane-code-reviewer` / `lane-ui-reviewer`
(reviews), `lane-designer`, `lane-advisor`, `testorama-design` (the
web UI law + process), `allure-parity`. Skills are added only with
the owner's approval.

## Commands — through the devtool, which drives the just recipes

`just dev <command>` is the one entry (`dev help` lists everything;
`just dev-build` once gives the instant `./devtool`). Lanes use
`dev test <Focus> <pkg>` (focused), `dev build`, `dev check` (lane
gate), `dev web ...`, `dev docs`, `dev demo ...`, with `--quiet` and
`--json` for their result lines (the full log to a file). `just lint`,
`just sqlc`, `just visual` and `just audit-sheets` stay direct until
the devtool wraps them. Raw `go test`/`npm`/`pnpm` are forbidden in
lanes. THE BOX (the owner's rulings, 2026-12-03): a lane exports
`GOFLAGS=-p=4 GOMAXPROCS=4` before its go commands and runs `just
lint` ONCE, at the end; the heavy whole-package runs and the battery
run only in the quiet window the master names; at most six subagents
run at once and every finished one is archived each beat.

## Hard rules

1. **Vocabulary**: `testrun`/`testcase` everywhere; "launch" does not
   exist (gate: grep = 0).
2. **THE PIPELINE LAW**: "Spec, review, apply, check, commit, review,
   check, commit" — every change, no exceptions: the spec exists and
   is reviewed (opus) BEFORE implementation; a fresh-context code
   review after (GLM for routine changes, sonnet for product code,
   opus for specs, UI and security: the owner's ruling of 2026-12-03);
   UX work additionally
   gets the opus UI review; fix-first verdicts get a fix round;
   implementers never commit — the master lands by strict pathspec,
   then the committed tree re-checked. Skipping a review step is a
   violation, not an optimization.
3. Parallel lanes own disjoint zones; shared files have exactly one
   owner at a time (the change's zone map or the design system's
   `zones.md`).
4. Raw portable SQL + sqlc migrations only (`internal/db/migrations/`);
   new columns ship as NEW migrations, never edits to applied ones;
   no ORM.
5. Docs ship with the change; every change has a spec in
   `openspec/changes/` (the owner's explicit instructions ARE spec
   content, carried verbatim; deferred items come back BLOCKED with
   the user's wording, never dropped).
6. **Allure parity is the default, not the law**: report/tree/icon
   surfaces match the vendored report WHEN we have no reason to
   differ; deliberate improvements are welcome and expected — but
   they are RULINGS (recorded in the spec/design doc with the why),
   never silent drift.
7. **ULID display law**: ids shown to readers use the entity prefix +
   the LAST 7 chars (`RUN-2S4RW67`, `DFC-`, `CASE-`, `SUG-`, `LNK-`);
   full id in the title; front-cuts forbidden.
8. **Design resources are law**: any web UI design or redesign uses
   the `testorama-design` skill + `DESIGN.md`/`PRODUCT.md` — tokens
   and product truth come from there, not memory; interactions must
   actually work; purposeful animation wherever it aids understanding
   (reduced-motion respected); every UI change is visually verified
   (glm-5.3-flash / sonnet / opus by complexity) with screenshot
   evidence.
9. **The design system laws are pinned**: ids, popovers, clipboard,
   motion, breakpoints, focus rings, dialogs and layers go through
   the `ui/` primitives and tokens — the laws live in
   `web/tests/designSystemLaw.spec.ts` (L1–L20, DESIGN.md §4.3 of the
   add-design-system change) and `web/STYLEGUIDE.md`; the ratchet
   lists are EMPTY and stay empty.
