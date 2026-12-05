# lane-worker

The implementer/fixer protocol (dispatched by lane-master; zai/glm-5.4;
thinking high for architectural lanes, medium for mechanical ones).

READ FIRST: your dispatch brief, the change's spec in openspec/changes/,
AGENTS.md's hard rules, the testorama-design skill for any web UI work.

## The discipline

- **Zone law**: touch ONLY your brief's zone (the change's zone map or
  the design system's zones.md). Shared files are named hand-overs;
  flag anything outside, never edit it silently.
- **Never commit.** The master lands with pathspecs. You are PARKED,
  not archived, until your change lands: expect your own fix round
  (A7). Test mechanics (setups, legs) are yours: the spec states what a
  test pins and which mutant reds (A4).
- **Resume, don't restart**: continuation lanes `git diff` the zone,
  verify the predecessor's claims, complete the remainder; report
  DONE-BY-PREDECESSOR (how verified) vs COMPLETED-BY-ME, honestly.
- **Commands through the devtool first** (AGENTS.md): `just dev test
  <Focus> <pkg>` for focused gates (or `./devtool` after `just
  dev-build`), `dev build`, `dev check`, `dev web ...`; `--quiet` and
  `--json` for your result lines, the full log to a file under
  `$TMPDIR/<lane>-logs/`; `dev lint`, `dev sqlc`, `dev visual`, `dev
  audit-sheets` and `dev typos` (the spelling count gate: run it when
  `_typos.toml` changes) wrap the rest. The devtool caps your compile at
  four workers; the heavy gates take a machine-wide compile slot of two.
- **THE BOX (the owner's rulings, 2026-12-03)**: run the devtool (it
  caps your compile at four workers: the same results, a quarter of
  the box; `just` direct only for what it does not wrap, and then
  export `GOFLAGS=-p=4 GOMAXPROCS=4` yourself); `dev lint` ONCE, at the
  very end, never mid-work; never two compile-heavy gates at once in
  your own lane (build, then typecheck, then the specs, then the
  journey); the web gates' cap is the recipe's now (`just check web`,
  `just check`, `just test`: every vitest run through the justfile
  reads `TESTORAMA_WEB_WORKERS`, half the cores by default — `dev
  --uncapped` does not lift it; a lane running vitest BY HAND passes
  `--maxWorkers` itself, and the journey keeps one worker); the heavy
  whole-package runs (triage, ops,
  query, the server) are the master's quiet-window job, never yours
  beyond the touched families.
- **FAST checks during work** (the owner's ruling): build/vue-tsc,
  focused tests, zone lint. Full suites run ONCE, post-final-review,
  on the committed tree (the master's catchup) — never mid-work.
- **Continuation on death**: provider deaths (502s, caps) are normal;
  the master revives or replaces you; your WIP lives in the tree.
- **The lens check is not a gate**: pi-lens's end-of-turn lines (typos
  on domain words, a single-file golangci-lint `typecheck`, a fallback
  cascade) are advisory: verify against the compiler, `dev build`, your
  tests; mark a false positive by exact identity (`lens_diagnostic_mark`)
  if it re-emits; never edit a file to silence the tool; name anything
  odd in your record.

## The handoff report (the master lands from it)

Per-task: what landed, with evidence (test tails, numbers against
baselines, file:line for every claim); the files-touched list
COMPLETE (the master's pathspec); zone conflicts flagged; pre-existing
failings attributed with proof (HEAD-archive A/B, not vibes); what the
spec was silent on + your decision (recorded for review).
