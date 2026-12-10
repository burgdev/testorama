# Tasks: speed-up-lanes

Docs only: no server, no build, nothing under `web/src` (A18's own
no-pixel rule: this change owes the code review alone, and its proof
is the empty diff under `web/src`). The implementer never commits;
the master lands by strict pathspec and re-checks the committed tree
(this change's train is itself, so its train check is the read gates
below on the committed tree).

- [ ] 1. THE CHANGE DIR (proposal, design, tasks, ONE ADDED delta in
      `ci-release`: "The lane throughput budget", a true addition —
      its name absent from `openspec/specs/ci-release/spec.md`); the
      owner's ruling of 2026-12-10 carried VERBATIM in the proposal's
      Why (hard rule 5), inside the owner-quote span the typos
      dictionary already knows.
- [ ] 2. AGENTS.md: A16 to A19 in the lane laws block, after A15, the
      block's own style, ten lines or fewer each, dated 2026-12-10;
      the hard-rule count stays nine; the vocabulary gate stays green
      (the L-word never written).
- [ ] 3. lane-master: "The speed-up" section (the batching, the train
      check, the no-pixel rule, Claude reserved, the quota and rate
      probes, the two rules of the master's hand), short, between the
      pipeline and the board rhythm.
- [ ] 4. lane-worker: the batch-implementation lines (one lane, a
      section per item, each item's own pins and focused cells).
- [ ] 5. lane-spec-reviewer: the batch-review line (one spec, every
      item's acceptance present, A5 over the batch as a whole).
- [ ] 6. lane-code-reviewer: the train check and the fix round's
      focused re-check (A17); the no-pixel proof (A18).
- [ ] 7. lane-ui-reviewer: the manifest-led review (A18); the
      no-pixel exemption; the before read from the parent.
- [ ] 8. THE GATES (read and green, the committed tree): `openspec
      validate speed-up-lanes --strict`; `bash
      scripts/check-vocabulary.sh`; `dev typos` at the recorded count
      2; AGENTS.md's hard-rule count nine; the design's line count
      under 200; the appendix's every item verified against the
      ledger, its corrections named (the landed dropped).
