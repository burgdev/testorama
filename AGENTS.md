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

## The lane laws (the owner's rulings, 2026-12-03, 2026-12-10, 2026-12-20 and 2026-12-25)

- **A1 Permissions**: a trusted Paseo plugin answers lane permission
  requests against a committed allowlist (the devtool and just recipes,
  read-only git, file reads, writes under `$TMPDIR` and `$HOME/.tmp-ci`,
  edits inside the lane's zone) and escalates the rest; until it is
  installed, lanes run in bypass mode (they work in the Paseo worktree
  workspace that `just lane-new` made for the change; the master's
  worktree is read-only for them by rule; in either, the agent-wide
  instruction to commit and push the lane's branch does not apply: the
  master lands; and the master alone makes workspaces, through `just
  lane-new`).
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
- **A9 One build per lot, the reviewer reads** (the owner's ruling of
  2026-12-28): the reviewer READS the implementer's build, pair and
  logs, installs and builds nothing, and asks the implementer for any
  proof that reading cannot give. The mutants are the implementer's,
  their logs the reviewer's. Whole suites and the cold lint run once,
  at the quiet-window committed-tree check; the lander is the
  independent run. The lane's logged type check is one of the gates
  read; a handoff without it is returned.
- **A10 Code and UI reviews in parallel** on the same commit; one fix
  round answers both.
- **A11 The compile slot**: the heavy gates (`testf`, lint, build, web
  build) take a machine-wide compile slot of two — at most two at once
  across every worktree — through `scripts/compile-slot.sh`; a gate
  holds its slot for its whole life, not only its compile, and the slot
  never nests.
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
- **A16 Like items batch into one change**: findings of one class
  (one surface, one law, one tier) combine into ONE proposal and ONE
  spec with a section per item, one implementation lane, one code
  review, and one UI review where pixels move; the master regroups
  the queue by class before opening a lane; a batch names every item
  it absorbs and every item it returns; an item that outgrows the
  batch returns to the queue, never swells it.
- **A17 One committed-tree check per landing train**: the full check
  (the build, the journeys, the cells, the 48 spec files, the gates)
  runs ONCE, on the train's final commit (A15); each landing reads its
  own focused cells at its landing; a fix round's re-check is the
  focused cells of the files it touched and their mutants, then the
  train's check; nothing reaches the demo before its train's check
  is green.
- **A18 The UI review is owed where a change moves a pixel or an
  interaction**: a change that provably moves no pixel (a test, a
  comment, a doc, a gate, a spec) owes the code review alone, its
  proof a pixel-identical pair or an empty diff under `web/src`;
  a UI review reads an evidence rig's manifest (before and after
  pairs, axe, computed ratios) instead of building its own servers
  wherever the rig exists (the rig is its own queued change:
  add-ui-evidence-rig). THE SCREEN DECIDES: a change that alters what
  a reader sees owes the UI review whatever file produces the change;
  an empty diff under `web/src` is no proof when the server's data
  moves a cell; for such a change the review may take the cheap form
  and read the evidence pair (a change that also moves markup, a
  style or a control owes the full form). THE EVIDENCE PAIR is the
  lane's: the before built at the change's base on `main`, the after
  at the reviewed tip, both shot by ONE committed recipe (the
  surface's own journey cells, or the rig), each side's log naming
  its commit and every shot's sha256; the reviewer opens every shot
  that differs, reads axe and the computed ratios where the data
  chooses a colour or a role, and builds a server only for a side it
  doubts. THE SCREEN REACHED DECIDES TOO: a change that alters which
  screen a reader settles on in any reachable condition (a redirect's
  target, a route swapped, a state replacing a state; inside a race,
  a failure or a role) owes the cheap form, its pair shot on arrival
  INSIDE that condition, the journey cell that stages the condition
  asserting the screen reached; an arrival shot byte-identical to the
  screen's reviewed shot proves the reviewed screen arrived whole.
  Exempt, the code review alone: a fix that only removes a transient
  (a flash, a bounce, an error that heals) while the settled screen
  is unchanged, its cell asserting the transient gone; replacing a
  wrong SETTLED screen is not that exemption.
- **A19 Claude is reserved**: lanes run the fallbacks first —
  GLM-5.4 for code, implementations and spec round 1; GLM-5.3 for
  re-check rounds and UI reviews; flash for mechanical folds and
  probes only (its spec round 1 missed what GLM-5.4 found in
  round 2); Claude (opus, sonnet) serves ONE batched confirmation
  per landed train (one fresh context: the approved changes'
  specs, records, diffs), a contested ruling, a disagreement
  between fallback rounds, nothing else; a spent pool is probed
  in neighbouring pools, one request each, before anyone waits;
  a per-minute limit is met with fewer lanes, a pause, a reopen.
  CLAUDE NEVER STANDS IN FOR A GLM LANE: on a spent pool the
  neighbouring GLM tiers are probed, one request each, else the lane
  waits for the reset, named in the ledger.
- **A20 The small class**: a change is SMALL when all of these hold:
  at most ten files outside `openspec/`; no migration; no new or
  changed route, response field, permission or storage format; no
  security surface; no new screen or control; and its acceptance fits
  one page. One lane writes the spec, stops for nothing, and
  implements it. One fresh-context review reads the spec first and
  rules on it (`SPEC VERDICT`), then reads the code (`CODE VERDICT`),
  and reads the page where a pixel moves. A FIX-FIRST on the spec
  returns the whole change. A lane that finds a condition broken stops
  and hands back a spec for the full road. THE TRIAL (the owner,
  2026-12-25): five changes, test files counted in the ten; stop if two
  of them fail on the spec. Its state on 2026-12-29: five changes had
  landed under it by 2026-12-26 (which of them count toward the five is
  not settled: two were micros, and one ran to eleven files by the
  master's ruling), none returned on its spec, and later changes kept
  using it; whether the trial goes on is the owner's to rule.

## Hard rules

1. **Vocabulary**: `testrun`/`testcase` in
   code, identifiers, URLs and the specs; UI copy follows the
   design-system law (the two words in sentence case);
   "launch" does not exist (gate: grep = 0).
2. **THE PIPELINE LAW**: "Spec, review, apply, check, commit, review,
   check, commit" — every change, no exceptions: the spec exists and
   is reviewed (opus) BEFORE implementation (a SMALL change, A20, has
   its spec and its code reviewed in one record after the
   implementation); a fresh-context code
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
