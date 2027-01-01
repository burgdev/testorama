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
   The spec is the branch's first commit, and it opens the draft pull
   request (`just lane-pr open`). `_work/pr.md` holds a `Title:` line, a
   `Labels:` line, an empty line and the body, the owner's request
   verbatim under a heading that says `owner's request`.
3. **Implement** (zai, lane-worker): openspec-apply-change drives the
   tasks; zone-disciplined; never commits. A LANE WORKS IN ITS CHANGE'S
   WORKSPACE: `just lane-new <change> origin/main <box>` (minutes: 60
   for a fix, 60 to 180 for a feature) from your own worktree
   (`origin/main` by default) makes the Paseo worktree workspace on
   branch `<change>`, links the shared install, copies the type check's
   seed, the journey world and the base's build in and gives it a block
   of ten ports. Its line names the id, the path, the ports and the
   base's commit: read the commit, since Paseo cuts from the cached ref
   when its fetch fails. A provisioning that failed is finished by
   `just lane-provision <path>` (a block above the ceiling excepted:
   `provision` keeps the block, so archive, release and make the
   workspace anew, as the failure's line says). DISPATCH BY THE
   WORKSPACE ID: `create_agent({ workspaceId, … })` or
   `paseo run --workspace <id>`; the brief names the workspace. The
   change's spec, implementation and fix rounds run in that one
   workspace. THE AGENT-WIDE INSTRUCTION TO COMMIT AND PUSH THE LANE'S
   BRANCH DOES NOT APPLY: the master commits, pushes and merges. THE
   MASTER ALONE MAKES WORKSPACES, through `just lane-new`. Clones stay
   for CI, a cold contributor, the master's own checks and the before
   side of an evidence pair.
   THE TYPE CHECK ONCE PER LANE (the owner's ruling of 2026-12-26): the
   implementer checks before the handoff and after each fix round, its
   log named in the handoff; a handoff without it is returned.
   Reviewers build nothing: they read the workspace's `_work` and tree,
   the implementer's build, pair and logs (A9); a probe the master
   grants by name, an evidence pair or a journey rebuild bundles only
   (`dev web bundle`). The pull request's `web` job is the second check.
4. **Code review** (lane-code-reviewer) + the **UI review**
   (lane-ui-reviewer) for UX surfaces DISPATCHED TOGETHER on the same
   commit (A10); one zai fix round answers both; re-shoots honored;
   VERBATIM-TRIVIAL items the master folds on the branch (A8). A FIX
   ROUND TO AN ARCHIVED AUTHOR GOES THROUGH A NEW LANE THAT RESUMES, OR
   A SEND IN THE BACKGROUND (the CLI's send blocks). The master posts
   each verdict on the pull request as one comment: the commit it read,
   the findings, how each was closed.
5. **Open and check**: at the handoff read the zone (`git diff
   --name-only` against the brief's list), run the cheap gates, commit
   by STRICT PATHSPEC in the change's workspace, push, and mark the
   pull request ready. Dispatch the reviews on that commit at once: CI
   and the reviewers run together. One fix round answers both.
6. **Merge**: when the reviews approve and `ci` and the security gates
   are green, apply the verbatim folds (A8), archive the spec on the
   branch (`openspec-archive-change`), add the ledger entry (A24), push,
   then `just lane-pr approve <change> <reviewed commit>` (a verbatim
   fold outside `openspec/` is named: `--folds <path>...`) and
   `just lane-pr merge <change>`. A branch behind `main` merges as it
   is, unless GitHub reports a conflict or a file of it changed on
   `main` since its last green `ci`: then merge `main` into it and let
   `ci` run again; files resolved by hand owe a re-check before
   `approve`. A lot that is not the change's last leaves the spec open.
7. **After the merge**: copy out of `_work/` the evidence the pull
   request names; `archive_workspace(<id>)` (it refuses on an
   uncommitted file: read the warning, never force); `just lane-release
   <change>`; start `just lane-seeds` in the base workspace. The base
   workspace is made once, with `just lane-new lane-base`. Read
   `main`'s battery when it ends. The demo stays stopped until the
   owner asks for it.

The token lint and the law specs run in the pull request's `web` job;
the implementer runs them before its handoff when it touched `web/`.

## The release checklist

The cut's order, read before every cut (the handbook's: `DEVELOPMENT.md`,
"Cutting a release"):

1. The chart names the tag: `deploy/helm/testorama/Chart.yaml`'s
   `appVersion` is the tag about to be cut, with its `v`, bumped BY HAND in
   the commit ahead of the cut (the release recipe writes nothing under
   `deploy/helm/`).
2. The quiet-box run is green, before the cut: `just scale quiet-box`
   green on a quiet box, turbo off, the log named; or the owner's waiver
   in the ledger (the journey battery's strict form, owed by hand before
   a release; the alpha.8 confirmation's D1 found it on no list).
3. Then the cut (`just release cut`), the push, and the release run watched
   from its first gate: the `tag-guard` refuses a tag the chart does not
   name before any other job spends a minute (the alpha.5 cut's first run
   failed there: the chart still named alpha.3).

## The speed-up (the owner's rulings, 2026-12-10: A16 to A19)

- **Batch like items (A16)**: regroup the queue by class (one
  surface, one law, one tier) BEFORE opening a lane; one proposal,
  one spec with a section per item, one implementation lane, one code
  review, one UI review where pixels move; the batch names every
  item it absorbs and every item it returns; an item that outgrows
  it returns to the queue, never swells it.
- **One battery per train (A17)**: the pull request's checks are
  focused; `main`'s battery is the full one. Read it before you merge
  anything else on a red.
- **No pixel, no UI review (A18)**: a change that provably moves no
  pixel (a test, a comment, a doc, a gate, a spec) owes the code
  review alone — demand its proof (a pixel-identical pair or an empty
  diff under `web/src`) and read it yourself; where an evidence rig
  exists, the UI review reads the rig's manifest instead of building
  its own servers (the rig is its own change: add-ui-evidence-rig). THE
  SCREEN DECIDES (the owner's ruling of 2026-12-20): an empty diff under
  `web/src` is no proof when the server's data moves a cell. The cheap
  form (ruled on the owner's delegation, 2026-12-20) reads the evidence
  pair; a change that also moves markup, a style or a control owes the
  full form. THE EVIDENCE PAIR is the lane's: the before built at the
  change's base on `main`, the after at the reviewed tip, both shot by
  ONE committed recipe (the surface's own journey cells, or the rig),
  each side's log naming its commit and every shot's sha256; the
  reviewer opens every shot that differs, reads axe and the computed
  ratios where the data chooses a colour or a role, and builds a server
  only for a side it doubts. THE SCREEN REACHED DECIDES TOO: a change
  that alters which screen a reader settles on in any reachable
  condition (a redirect's target, a route swapped, a state replacing a
  state; inside a race, a failure or a role) owes the cheap form, its
  pair shot on arrival INSIDE that condition, the journey cell that
  stages the condition asserting the screen reached; an arrival shot
  byte-identical to the screen's reviewed shot proves the reviewed
  screen arrived whole. Exempt, the code review alone: a fix that only
  removes a transient (a flash, a bounce, an error that heals) while
  the settled screen is unchanged, its cell asserting the transient
  gone; replacing a wrong SETTLED screen is not that exemption.
- **Claude reserved (A19)**: the fallbacks first — GLM-5.4 for code,
  implementations and spec round 1; GLM-5.3 for re-check rounds and
  UI reviews; flash for mechanical folds and probes only (its round 1
  missed, in three specs of three, what GLM-5.4 found in round 2);
  Claude (opus, sonnet) for ONE batched confirmation per landed train
  (one fresh context reading several approved changes: their specs,
  their review records, their diffs), a contested ruling, a
  disagreement between fallback rounds, and nothing else. Every
  fallback verdict stays PRE-REVIEW; the batched confirmation is the
  re-confirmation at the standing tiers, in one context.
- **THE QUOTA AND RATE PROBES (A19)**: a spent pool (the five-hour
  quota, 429 code 1308) is probed in its neighbouring pools with ONE
  request each before anyone waits — a limit's scope is measured,
  never inferred from two failures in the same minute; a per-minute
  rate (429 code 1302) is met with fewer lanes at once, a pause, and
  a reopen.
- **THE GUARD RAILS THAT DO NOT MOVE**: pins with named mutants, their
  logs read in review (A9); the fail-closed gates; the vocabulary,
  zones, validate and lint gates; the archive simulation; the
  two-round spec law for product code (A5); the ledger; implementers
  never land.
- **TWO RULES OF THE MASTER's HAND (2026-12-10)**: (i) A BEFORE IS
  READ FROM THE PARENT OPERATOR — no brief names a before by hash:
  every brief says `<landing>^` and the reviewer reads it from git
  (two briefs that day named a before from recollection, once a
  ledger commit after the landing, once the landing's own child, and
  both reviewers caught it with git receipts); (ii) A LIMIT's SCOPE
  IS MEASURED — one request on a neighbouring model pool before
  anyone waits on a quota.
- **A RE-CHECK RE-MEASURES ONLY WHAT THE TWO RECORDS DISAGREE ON**
  (2026-12-11): where they agree, read their logs and replay the
  mutants alone; at most one build.
- **A LANE's FOCUSED CELLS INCLUDE EVERY STANDING SPEC THAT PINS A
  TOUCHED FILE** (2026-12-11), and the pull request's `web` job runs
  every unit spec. Evidence: 2026-12-11, `auditFixCluster2.spec.ts` red
  on the tip since the compare landing (5f64aaa2) grew a rule its pin
  read as text.
- **THE REVIEW OF A REVIEW** (2026-12-11): a finding ledgered from a
  reading is a hypothesis; the measure is the finding.
- **A LEDGER BEAT's TIME IS READ FROM THE CLOCK** (2026-12-12): the
  commit helper stamps it; never estimated.
- **A CLONE IS NAMED AS A CLONE IN PROSE** (2026-12-12): never by its
  branch or a check's label (the typos gate reads them as words: five
  refusals in one day).
- **A BRIEF CITES THE LEDGER's BEATS, NEVER ITS LINES** (2026-12-12):
  lines move.
- **THE LANDING CHECK's ORDER IS THE LAW FOR ANY CLONE THAT RUNS THE
  GATE's RECIPES** (2026-12-12): a real install, then the web build
  and the embed before a Go build (the gate's own journey recipe
  built a server with no web app otherwise).
- **A STALE COMPILE-SLOT FILE IS CLEARED BEFORE A WAIT BEGINS**
  (2026-12-12): never under a helper's loop.
- **A DELTAS CHECK IS READ BY ITS OWN EXIT CODE AND ITS `CHECK FAILED`
  LINE, NEVER BY ITS SUMMARY LINE** (2026-12-12): a zero lost-word
  count can hide a drifted delta whose archive erases another change's
  landed requirement (the gates batch's fifth round landed past such a
  red on a grepped summary; the re-check caught it).

## The board rhythm

- Heartbeat hourly (the owner's cadence): roster, wake/revive lanes,
  process handoffs, archive every finished subagent (the owner's law,
  2026-12-03), demo health, the 3-line status.
- **THE BEAT READS A LONG LANE's LAST UPDATE, NEVER ITS STATUS**
  (2026-12-11): running is a fact; a lane silent for an hour is a
  finding — stop ITS server by its verified pid and the blocked call
  returns. Evidence: 2026-12-10, the picker spec's fourth review hung
  five hours.
- **At most SIX RUNNING subagents at once** (the owner's law,
  2026-12-03; GLM's ceiling about seven: 429s at nine); a change's
  workspace is parked until its pull request merges (A7). **At most four
  open pull requests** (A14): a freed slot goes to an in-flight change's
  next step first. Lanes run in bypass mode until the allowlist plugin
  answers permissions (A1); the master ends its turns and wakes on
  finishes (A2); a sleep inhibitor is held while lanes run (A3); briefs
  of 200 words, ledger lines of ten (A12); micro items queue into the
  daily `fix-micro-<date>` (A13); ready pull requests merge one after
  another (A15); every beat reads the open pull requests, their checks
  and the boxes that ended. THE BOX: every lane caps its compiles
  (`GOFLAGS="-p=4 -trimpath" GOMAXPROCS=4`), lints once at the end, and
  the heavy whole-package runs on the box are the master's quiet-window
  job; the battery is `main`'s. A PRODUCT REFACTOR IS NEVER A MICRO
  ITEM: A13's class is comment, doc, citation and config — a refactor
  opens as its own change with a spec reviewed before implementation and
  the code review at its tier; route it there, never into the daily
  micro.
  Evidence: 2026-12-07, the micro's item 14 (a handful became 75
  files inside a micro item). A LANE KILLS ONLY ITS OWN — and the
  master enforces it at every kill request: a lane kills only
  processes whose `/proc/<pid>/cwd` lies under its own workspace (or
  a before clone it made); the compile slot's wait is the slot's law,
  never a thing to free by killing; never a `pkill` by pattern outside
  its own trees, never a pid whose working directory it has not read.
  Evidence: 2026-12-07, a kill request denied: the pids were another
  lane's build. THE SERVER
  SWEEP, EVERY BEAT AND BEFORE EVERY PORT IS ASSIGNED: a lane that dies
  on a provider error or a usage limit does not stop its server; list
  every `testorama serve` process by its cwd OR its exe's path under
  a lane workspace or the lane scratch root (a dead lane's server run
  with the master's worktree as its cwd hides from a cwd-only sweep),
  read each pid's exe and cwd, stop it by that pid alone; the demo's
  processes untouched. A workspace's journey and shard ports are its
  block's, so its brief assigns none; the allocator reads no listener,
  and a held port is passed over with `JOURNEY_PORT`. Evidence:
  2026-12-08, eleven stale servers, some a day old (the port
  collisions' root); 2026-12-09, six more before 05:09, five that the
  cwd-only sweep had hidden, one on a landing check's assigned port.
- **Continuation pattern** on agent death (resume the tree WIP);
  **double-dispatch guard** (check the roster after create timeouts);
  **merge trains** (A15), none held to fill one; strict pathspec never
  directory-adds across WIP.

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
- Lanes and reviewers meet the same noise in their trees; their
  skills say what to do. A lane never chases it (2026-12-04, the
  owner: "Make sure the lens stuff is in the master skill").
