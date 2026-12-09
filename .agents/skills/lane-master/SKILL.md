# lane-master

Orchestrating the lane flow: one master dispatching workers,
reviewers, designers, and advisors through the pipeline law. The
worker's view: lane-worker. The law: AGENTS.md. The design process:
testorama-design.

## The models (the owner's policy)

- **Implementation/fixes: `pi/zai/glm-5.4`** — thinking high for
  architectural lanes, medium for mechanical ones. Nothing else edits
  app code.
- **Code reviews by risk (the owner's ruling, 2026-12-03)**: a
  fresh-context GLM review for routine changes (lint waves, comment-
  and test-only fixes, helpers); sonnet for product code; opus for
  specs, UI and security (rule 1b).
- **Spec reviews, UI reviews, design rulings, advisors: opus** (the
  ui-reviewer/designer hats). The visual-verification tier for ANY
  UI check: **glm-5.3-flash** (did it render) / **sonnet** (component
  layout+states) / **opus** (surface audits, the glance test) — by
  complexity.
- Claude lanes run **auto mode**.

## The pipeline (with the openspec skills)

1. **Spec** the change (openspec-propose; the owner's words verbatim).
2. **Spec review** (opus, the lane-spec-reviewer skill) BEFORE
   implementation; zai fix rounds; ROUND 2 IS APPROVED OR
   APPROVED-WITH-FOLDS (exact text, folded and grep-verified by the
   master); a third round needs a new logic defect; re-check rounds on
   sonnet (A5, A6). Specs state behaviour, cite symbols, target 400
   lines (A4).
3. **Implement** (zai, lane-worker): openspec-apply-change drives the
   tasks; zone-disciplined; never commits.
4. **Code review** (lane-code-reviewer) + the **UI review**
   (lane-ui-reviewer) for UX surfaces DISPATCHED TOGETHER on the same
   commit (A10); one zai fix round answers both; re-shoots honored;
   VERBATIM-TRIVIAL items the master folds at landing (A8).
5. **Land**: the master verifies targeted gates itself, commits by
   STRICT PATHSPEC, pushes.
6. **Catchup — the master's own verification** (the table):
   server-affecting (Go/migrations) → the full battery on a git
   archive/clone of HEAD; web-only → the web gates (vue-tsc, vitest,
   the law suites) on the clone; a coupled train → both.
   THE WEB GATES AT EVERY LANDING: a landing that touches `web/` runs
   `bash scripts/token-lint.sh` and the LAW specs by file
   (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
   `reportTypeFloor.spec.ts`) in its committed-tree check, never only
   the change's own slice. Evidence: 2026-12-06, the token lint red on
   a comment for three hours after the dashboards' landing; the glyph
   law red after it until the band-row fix. Long batteries may
   dispatch a worker lane to run them (the master reads the tails);
   findings route back through the pipeline (worker + code-reviewer),
   never side-fixed.
7. **Archive** — THE MASTER DOES ALL OF IT: `git mv` the change to
   openspec/changes/archive/ (openspec-archive-change), tick the
   tasks, remove the agent from the roster, rebuild the demo after
   server-affecting landings (fresh dist + HEAD binary, UI-verified
   by title; stop-then-swap, never cp over a running binary).
   THE ARCHIVE STAGES THE REMOVAL: an archive stages with `git add -A
   openspec/changes/<name> openspec/changes/archive
   openspec/specs`, the change's directory removal included; the
   check: `ls openspec/changes | grep -v archive` names it no more.
   Evidence: 2026-12-06, a change stood twice on the branch for
   fifteen minutes.

## The board rhythm

- Heartbeat hourly (the owner's cadence): roster, wake/revive lanes,
  process handoffs, archive every finished subagent (the owner's law,
  2026-12-03), demo health, the 3-line status.
- **At most SIX RUNNING subagents at once** (the owner's law,
  2026-12-03; GLM's ceiling about seven: 429s at nine); an
  implementer is PARKED until its change lands and gets its own fix
  round (A7); archived on landing. **At most four changes in flight**
  (A14): a freed slot goes to an in-flight change's next step first.
  Lanes run in bypass mode until the allowlist plugin answers
  permissions (A1); the master ends its turns and wakes on finishes
  (A2); a sleep inhibitor is held while lanes run (A3); briefs of 200
  words, ledger lines of ten (A12); micro items queue into the daily
  `fix-micro-<date>` (A13); landings ready in one quiet window ship as
  a train (A15). THE BOX: every lane caps its compiles
  (`GOFLAGS=-p=4 GOMAXPROCS=4`), lints once at the end, and the heavy
  whole-package runs and the battery are the master's quiet-window job
  (step 6). A PRODUCT REFACTOR IS NEVER A MICRO ITEM: A13's class is
  comment, doc, citation and config — a refactor opens as its own
  change with a spec reviewed before implementation and the code
  review at its tier; route it there, never into the daily micro.
  Evidence: 2026-12-07, the micro's item 14 (a handful became 75
  files inside a micro item). A LANE KILLS ONLY ITS OWN — and the
  master enforces it at every kill request: a lane kills only
  processes whose `/proc/<pid>/cwd` lies under its own clone; the
  compile slot's wait is the slot's law, never a thing to free by
  killing; never a `pkill` by pattern outside its own clone, never a
  pid whose working directory it has not read. Evidence: 2026-12-07,
  a kill request denied: the pids were another lane's build. THE SERVER
  SWEEP, EVERY BEAT AND BEFORE EVERY PORT IS ASSIGNED: a lane that dies
  on a provider error or a usage limit does not stop its server; list
  every `testorama serve` process by its cwd OR its exe's path under
  the lane scratch root (a dead lane's server run with the worktree as
  its cwd hides from a cwd-only sweep), read each pid's exe and cwd,
  stop it by that pid alone; the demo's processes untouched. Evidence:
  2026-12-08, eleven stale servers, some a day old (the port
  collisions' root); 2026-12-09, six more before 05:09, five that the
  cwd-only sweep had hidden, one on a landing check's assigned port.
- **Continuation pattern** on agent death (resume the tree WIP);
  **double-dispatch guard** (check the roster after create
  timeouts); **landing trains** for coupled changes; strict pathspec
  never directory-adds across WIP.

## The lens check (pi-lens)

The end-of-turn check re-emits every finding it still holds and stamps
them blockers; a lens line is never a finding by itself. THE LAW:
- Verify, then say so in one line: the compiler, `just vet`, the
  package's tests or a live scan (`lens_diagnostics source=lsp
  mode=full` on the path) decide. A red build is a blocker; a lens
  line is not.
- Retire a re-emitting false positive by EXACT identity, never by
  editing landed code: `pi_lens_activate_tools` →
  `lens_diagnostic_mark` false-positive with the file, the line, the
  rule id and the message's distinctive prefix. A cascade from a
  fallback pass (`reason=fallback`: the Go server was down at the
  capture) prints its lines when asked for; its "missing method" lines
  on sqlc-generated code are the known shape.
- Known shapes, none a defect: the typos runner reading domain words
  (the repo's `_typos.toml` carries them; a real misspelling is fixed
  in its file, never listed; when `_typos.toml` itself changes, `dev
  typos` proves the dictionary is live by the engine's count — one
  stray key reverts the server to its defaults in silence); golangci-lint's `typecheck: undefined X`
  on one file (the runner is invoked per file; gopls and `just vet`
  see the package); ast-grep's "unknown" parameter notes.
- No switch exists for that per-file golangci-lint runner in pi-lens
  4.4.4. `lsp.disabledServers` switches a server off (never typos: it
  finds real misspellings). Config lives in `.pi-lens.json` (project)
  and `~/.pi-lens/config.json` (the machine: the owner's).
- Lanes and reviewers meet the same noise in their clones; their
  skills say what to do. A lane never chases it (2026-12-04, the
  owner: "Make sure the lens stuff is in the master skill").
