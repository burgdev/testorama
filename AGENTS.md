# AGENTS.md — Testorama

Self-hosted, Allure-native test-results platform. Go single static binary,
SQLite default / Postgres optional, embedded Allure viewer, Vue 3 SPA in
`web/`. Architecture context: `DESIGN.md`, `PRODUCT.md`, `DEVELOPMENT.md`,
`openspec/`.

**Working a lane (implement / fix / review / continue)? Read
`.agents/skills/testorama-lane/SKILL.md` first.** Skills live under
`.agents/skills/` and are added only with the owner's approval.
`.claude/skills` is a SINGLE symlink to `../.agents/skills`
(Claude-Code discoverability — the user: "just link .agents/skills to
.claude"; guarded by `scripts/check-skill-links.sh` in the CI lane);
no real skill content ever lives in `.claude/`, and there is still no
`CLAUDE.md`.

## Commands — always through just

```sh
just help               # the grouped menu — start here
just setup             # once per worktree: TMPDIR + toolchain checks
just check [fast|full] # verify tiers: no arg = lane gate; fast = cached inner loop
just check committed   # build + vet the COMMITTED tree (post-commit gate)
just testf RUN PKG     # focused race suite: just testf TestE2ETus ./cmd/testorama
just build [dev|release]
just web / just docs / just demo   # workspace dispatchers
just docs build        # Zensical strict docs build
```

Raw `go test` / `npm` / `pnpm` invocations are forbidden in lanes — the
recipes carry the TMPDIR/disk-cap and toolchain conventions.

## Hard rules

1. **Vocabulary**: `testrun` / `testcase` everywhere; the word "launch"
   does not exist (gate: `grep -ri launch` minus `archive/ _work/
   node_modules/ _site/ vendor/` = 0).
1b. **THE PIPELINE LAW** (the owner, 2026-11-21, verbatim):
    "Spec, review, apply, check, commit, review, check, commit" —
    every change, no exceptions: (1) the spec exists; (2) the SPEC is
    REVIEWED (opus) BEFORE implementation starts; (3) apply;
    (4) the gates/check; (5) a fresh-context CODE REVIEW of the
    delivery — sonnet OR opus by complexity (the owner, 2026-11-21:
    "Review is either sonnet or claude, depending on complexity"):
    sonnet for routine changes, opus for complex, architectural, or
    security-critical ones (UX work additionally gets the opus UX
    review); (6) fix-first verdicts get a fix round, then re-check;
    (7) commit (strict pathspec) + catchup; (8) the committed tree
    re-checked. Skipping any review step to move faster is a
    violation, not an optimization.
2. Implementers never commit. The orchestrator commits with pathspecs,
   then runs `just check committed-full` (the catchup battery: build,
   vet, lint, full race suite, web gates, token lint — on the clean
   committed tree, never the worktree).
3. Parallel lanes own disjoint file zones; `go.mod`, `web/package.json`
   and shared wiring files have exactly one owner at a time.
4. One fresh-context review per change, fix-first. Security-critical code
   (SSRF, auth, CSP, attachments) gets adversarial tests, not happy paths.
5. Raw portable SQL + sqlc migrations only (`internal/db/migrations/`),
   no ORM; dev DBs regenerate.
6. Docs ship with the change: how-to page + `docs/zensical.toml` nav +
   spec deltas; a change archives only with tasks ticked and specs updated.
7. **Every change has a spec** (user law): before a lane starts, the
   change exists in `openspec/changes/` (proposal + specs + tasks) —
   either a new spec for new work, or an UPDATE to the current lane's
   spec when the work grows or pivots (mid-work updates are fine and
   expected). No spec, no lane. Explicit user instructions ARE spec
   content: they land verbatim in the change's proposal/specs (never in
   side files), and the lane report restates each carried requirement
   with its delivered state — deferred items come back as BLOCKED with
   the user's wording, never silently dropped.
8. **Allure parity** (user law): report/tree/icon/hierarchy surfaces
   follow `.agents/skills/allure-parity/SKILL.md` — the vendored
   AWESOME report is the parity oracle; `@allurereport/web-components`
   is reused, never re-invented (thin Vue wrappers fine; custom only
   for different features/behavior); screenshot pairs (ours vs
   awesome, same run) are the evidence.
9. **ULID display law**: ids shown to readers use the entity prefix +
   the LAST 7 characters of the ULID (runs: `RUN-2S4RW67`, defects:
   `DFC-2S4RW67`, cases: `CASE-B29BC54` — the last 7 of the c-hash24,
   full id in the title; suggestions: `SUG-`); the first 10 ULID chars are a timestamp and collide
   within ~17 minutes, so front-cuts are forbidden; the full id rides
   in the tooltip/title.
10. **Design resources are law** (user law): any web UI (and TUI)
   design or redesign work USES the impeccable skill plus `DESIGN.md`
   and `PRODUCT.md` as its references — tokens and product truth come
   from there, not from memory. Interactions must work correctly
   (hover/focus/active, keyboard, real state) and purposeful animation
   is added wherever it aids understanding (impeccable motion guidance,
   reduced-motion respected).
