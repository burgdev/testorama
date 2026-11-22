# lane-master

Orchestrating the Testorama lane-development flow: one master agent
dispatching lane workers, reviews, and advisors through the pipeline
law. This is the orchestrator's protocol (the worker's view is the
`testorama-lane` skill; the law is AGENTS.md).

## The models (the owner's policy)

- **Implementation and fix rounds: `pi/zai/glm-5.3`.** Nothing else
  edits app code. `thinking: high` for architectural lanes;
  `thinking: medium` for mechanical ones (small fixes, sweeps) —
  medium turns are ~2x faster.
- **Code reviews: `claude/claude-sonnet-5-5` OR `claude/claude-opus-5-5`
  by complexity** (AGENTS.md rule 1b): sonnet for routine/mechanical,
  opus for architectural, concurrency-heavy, or security-critical.
- **Spec reviews (before implementation), UX reviews, and advisors:
  opus.** UX work always gets the opus UX pass (the case-view lesson:
  the review the surface missed was the one that caught it).
- Claude lanes run in **auto mode** (the owner: don't ask for
  everything).

## The pipeline per change (the pipeline law, operationalized)

1. **Spec**: the change exists in `openspec/changes/` first (proposal
   + specs + tasks; the owner's words carried verbatim).
2. **Spec review** (opus, fresh context) BEFORE implementation. Fix
   rounds (zai) until approved; re-review only when a fix touched
   logic — grep-verifiable fixes are verified by the master directly.
3. **Implement** (zai lane): zone-disciplined (the change's zone map
   or zones.md), NEVER commits, reports per-task with evidence.
4. **Code review** (sonnet or opus by complexity) + the UX review for
   UX surfaces. Fix-first verdicts get one zai fix round; the UX
   reviewer's demands (re-shoots, re-checks) are honored.
5. **Land**: the master verifies targeted gates itself, commits by
   STRICT PATHSPEC (never directory adds across other lanes' WIP),
   pushes.
6. **Catchup**: the full battery runs ONCE — post-final-review, on
   the committed tree (git archive/clone, not the worktree). During
   development and fix rounds lanes run FAST checks only (build,
   vue-tsc, `just testf <focused>`, zone lint). The owner's speed
   ruling: full checks only after the final review.
7. **Archive** the change + tick tasks; rebuild the demo after
   server-affecting landings (fresh dist + HEAD binary, UI-verified
   by title not just healthz; stop-then-swap the binary — never cp
   over a running one).

## The board rhythm

- A standing heartbeat (~30 min): roster check, wake stalled lanes,
   process finished handoffs through the pipeline, archive finished
   agents (the roster is the working set), demo/demo-version health,
   the 3-line status.
- **2-4 compute-heavy lanes max** (box contention slows everything
   and flakes suites); lean lanes (spec edits, docs) don't count.
- **Continuation pattern**: agents die (provider 502s, usage caps);
   dispatch a fresh lane that RESUMES the tree WIP (git diff the
   zone, verify the predecessor's work, complete the remainder,
   report DONE-BY-PREDECESSOR vs COMPLETED-BY-ME honestly).
- **Double-dispatch guard**: `create_agent` timeouts may still create
   the agent — CHECK THE ROSTER before retrying (the two-parallel-
   lanes-on-one-brief incident).
- **Landing trains**: coupled changes sequence (e.g. a migration
   referencing another lane's uncommitted migration number lands in
   one train, 54 then 55).
- Queued work dispatches as zones free; the standing queue and the
   owner-gated ledger live in the board notes.

## The patterns that earned their place

- The advisor lane (opus) for open design questions (the editor
  choice: keep-the-textarea with receipts).
- The scratch-probe method for UX rulings (real tokens, both themes,
  screenshotted — the focus-ring probe caught the never-rendered
  gap).
- The reviewer's oracle privilege: reviewers may write scratch tests
  and probe servers to prove findings; they never edit app code.
- Evidence over claims: red-proofed tests (break it, see it fail,
  fix it), both-ways regression proofs, screenshot pairs, perf
  numbers with baselines.
