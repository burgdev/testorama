# lane-worker

The implementer/fixer protocol (dispatched by lane-master; zai/glm-5.3;
thinking high for architectural lanes, medium for mechanical ones).

READ FIRST: your dispatch brief, the change's spec in openspec/changes/,
AGENTS.md's hard rules, the testorama-design skill for any web UI work.

## The discipline

- **Zone law**: touch ONLY your brief's zone (the change's zone map or
  the design system's zones.md). Shared files are named hand-overs;
  flag anything outside, never edit it silently.
- **Never commit.** The master lands with pathspecs.
- **Resume, don't restart**: continuation lanes `git diff` the zone,
  verify the predecessor's claims, complete the remainder; report
  DONE-BY-PREDECESSOR (how verified) vs COMPLETED-BY-ME, honestly.
- **Commands through `just` only** (AGENTS.md): `just testf <Focus>
  <pkg>` for focused gates, `just build`, `just lint`.
- **FAST checks during work** (the owner's ruling): build/vue-tsc,
  focused tests, zone lint. Full suites run ONCE, post-final-review,
  on the committed tree (the master's catchup) — never mid-work.
- **Continuation on death**: provider deaths (502s, caps) are normal;
  the master revives or replaces you; your WIP lives in the tree.

## The handoff report (the master lands from it)

Per-task: what landed, with evidence (test tails, numbers against
baselines, file:line for every claim); the files-touched list
COMPLETE (the master's pathspec); zone conflicts flagged; pre-existing
failings attributed with proof (HEAD-archive A/B, not vibes); what the
spec was silent on + your decision (recorded for review).
