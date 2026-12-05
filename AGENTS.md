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
`--json` for their result lines (the full log to a file); `dev lint`,
`dev sqlc`, `dev visual`, `dev audit-sheets` and `dev typos` wrap the rest. The
devtool caps each lane's compile at four workers and the heavy gates
take a machine-wide compile slot of two (A11). Raw `go test`/`npm`/`pnpm` are forbidden in
lanes. THE BOX (the owner's rulings, 2026-12-03): a lane runs the
devtool (its compile capped at four workers; `--uncapped` only for the
quiet window) and runs `dev lint` ONCE, at the end; the heavy whole-package runs and the battery
run only in the quiet window the master names; at most six subagents
run at once and every finished one is archived each beat.

## The lane laws (the owner's rulings, 2026-12-03, "Do all the lane improvements")

- **A1 Permissions**: a trusted Paseo plugin answers lane permission
  requests against a committed allowlist (the devtool and just recipes,
  read-only git, file reads, writes under `$TMPDIR` and `$HOME/.tmp-ci`,
  edits inside the lane's zone) and escalates the rest; until it is
  installed, lanes run in bypass mode (they work in clones; the
  worktree is read-only for them by rule).
- **A2 Event-driven master**: the master ends its turns and wakes on a
  lane's finish; the hourly heartbeat is the fallback only.
- **A3 No sleep while lanes run**: a `systemd-inhibit` on sleep is held
  while any lane runs; the governor is never in powersave.
- **A4 Specs state behaviour**: rulings, behaviour and acceptance (what
  a test pins, which mutant reds), code cited by symbol not line
  number, a design of 400 lines or fewer; test mechanics are the
  implementer's and are checked in the code review.
- **A5 Two-round spec reviews**: round 2 is APPROVED or
  APPROVED-WITH-FOLDS (the reviewer's exact replacement text, folded
  and grep-verified by the master); a third round needs a new logic
  defect, named as such.
- **A6 Re-check rounds on sonnet**: opus does round 1 and any round
  with a logic change.
- **A7 Parked implementers**: an implementer is archived only when its
  change lands, and its fix round goes to the same agent; the cap of
  six counts running subagents, not parked ones.
- **A8 Verbatim-trivial folds**: a review item marked VERBATIM-TRIVIAL
  (a comment, a doc line, a citation, a message string; no logic, no
  assertion) carries its exact patch, which the master applies at the
  landing and names in the commit, with no fix round.
- **A9 Reviewers verify by mutation**: the lane's logged gates are
  read; focused tests and the risky mutants run on the shared caches;
  whole suites and the cold lint run once, at the quiet-window
  committed-tree check.
- **A10 Code and UI reviews in parallel** on the same commit; one fix
  round answers both.
- **A12 Short briefs and ledger lines**: a brief is 200 words or fewer;
  a ledger entry is ten lines that link the records.
- **A13 A daily micro-change**: comment, doc, citation and config
  fixes queue into one `fix-micro-<date>` change: one spec-as-list,
  one lane, one GLM review, one landing.
- **A14 Work in progress capped at four changes**; a slot freed by a
  landing goes to an in-flight change's next step before any new change
  opens.
- **A15 Landing trains**: landings ready in one quiet window ship as a
  train with one committed-tree check.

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
