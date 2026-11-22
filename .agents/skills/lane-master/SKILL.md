# lane-master

Orchestrating the lane flow: one master dispatching workers,
reviewers, designers, and advisors through the pipeline law. The
worker's view: lane-worker. The law: AGENTS.md. The design process:
testorama-design.

## The models (the owner's policy)

- **Implementation/fixes: `pi/zai/glm-5.3`** — thinking high for
  architectural lanes, medium for mechanical ones. Nothing else edits
  app code.
- **Code reviews: sonnet OR opus by complexity** (rule 1b).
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

- Heartbeat ~30 min: roster, wake/revive lanes, process handoffs,
  archive finished, demo health, the 3-line status.
- **2-4 compute-heavy lanes** (contention slows and flakes); lean
  lanes (spec/doc edits) don't count. FAST checks mid-work (build,
  focused tests, zone lint); the ONE full battery is post-review
  (step 6).
- **Continuation pattern** on agent death (resume the tree WIP);
  **double-dispatch guard** (check the roster after create
  timeouts); **landing trains** for coupled changes; strict pathspec
  never directory-adds across WIP.
