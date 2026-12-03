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
   implementation; zai fix rounds until approved; re-review only on
   logic changes — grep-verifiable fixes the master verifies itself.
3. **Implement** (zai, lane-worker): openspec-apply-change drives the
   tasks; zone-disciplined; never commits.
4. **Code review** (lane-code-reviewer) + the **UI review**
   (lane-ui-reviewer) for UX surfaces; one zai fix round; re-shoots
   honored.
5. **Land**: the master verifies targeted gates itself, commits by
   STRICT PATHSPEC, pushes.
6. **Catchup — the master's own verification** (the table):
   server-affecting (Go/migrations) → the full battery on a git
   archive/clone of HEAD; web-only → the web gates (vue-tsc, vitest,
   the law suites) on the clone; a coupled train → both. Long
   batteries may dispatch a worker lane to run them (the master
   reads the tails); findings route back through the pipeline
   (worker + code-reviewer), never side-fixed.
7. **Archive** — THE MASTER DOES ALL OF IT: `git mv` the change to
   openspec/changes/archive/ (openspec-archive-change), tick the
   tasks, remove the agent from the roster, rebuild the demo after
   server-affecting landings (fresh dist + HEAD binary, UI-verified
   by title; stop-then-swap, never cp over a running binary).

## The board rhythm

- Heartbeat hourly (the owner's cadence): roster, wake/revive lanes,
  process handoffs, archive every finished subagent (the owner's law,
  2026-12-03), demo health, the 3-line status.
- **At most SIX subagents at once** (the owner's law, 2026-12-03;
  GLM's request ceiling is about seven: 429s at nine); lean
  lanes (spec/doc edits) count. THE BOX: every lane caps its compiles
  (`GOFLAGS=-p=4 GOMAXPROCS=4`), lints once at the end, and the heavy
  whole-package runs and the battery are the master's quiet-window job
  (step 6).
- **Continuation pattern** on agent death (resume the tree WIP);
  **double-dispatch guard** (check the roster after create
  timeouts); **landing trains** for coupled changes; strict pathspec
  never directory-adds across WIP.
