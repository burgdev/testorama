# Proposal: fix-micro-2026-12-19

<change type="fix_micro" scope="go.mod, cmd/devtool, DEVELOPMENT.md, docs-site">A micro of FOUR items of A13's class (one spec-as-list, one lane that also implements, one GLM review, one landing): the module files are what `go mod tidy` writes, with a static pin in `cmd/devtool` that keeps them so; the "no step names the notes file inside the checkout" pin of the publish job reads every spelling, as the publish-notes review tested; the top-level `token`'s removal date is stated in the release guide and on the API page, with the duty that the removing cut's notes restate it; and the four stale pins of the docs micro are decided per pin — all four moot, no page wrong. Five lines of `go.mod`/`go.sum`, one new test file, one loop in an existing one, two doc sentences; no pixel moves.</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation, config and test-pin fixes of the
day. A16: like items batch into one change, a section per item. A4: this
spec states what each pin holds and which mutant reds; the mechanics are
the implementer's.

THE MASTER'S BRIEF (Dec 19, `~/.tmp-ci/master/brief-fix-micro-2026-12-19.md`),
the items, verbatim:

> 1. **The `go.mod` drift.** `go mod tidy -diff` on `main` answers a stale
> `github.com/testcontainers/testcontainers-go/modules/minio v0.45.0` require
> (the MinIO suite moved to Garage in PR #39) and `testcontainers-go` as a
> direct requirement: apply `go mod tidy` (the diff is five lines), `go build
> ./...` and `go vet` green under the devtool, and a pin in `cmd/devtool` (a
> static test: `go mod tidy -diff` answers nothing at the tip; run it under
> `scripts/compile-slot.sh`). The Dependabot config and `Dockerfile.srv`'s
> module handling unchanged.
> 2. **The reviewer's tightening of a release pin** (N1 of
> `_work/briefs/review-fix-release-publish-notes.prereview-glm54.md`,
> read-only in the shared worktree: its "tested tightening" with the probe
> `cp … ./release-notes.md`): the loop in `cmd/devtool/release_workflow_test.go`
> that asserts "no step names the notes file inside the checkout" matches two
> spellings; apply the tightening exactly as the record gives it (tip green,
> the probe red, M1 and M4 still red).
> 3. **The `token` deprecation's durability.** The alpha.3 release note lives
> only in the GitHub prerelease (the changelog is re-rendered whole at every
> cut). One doc line in `DEVELOPMENT.md`'s release section (where the removal
> cut is described) and one in `docs-site/docs/developers/api.md` next to the
> `data.token` sentence: the top-level `token` is removed at the first release
> cut on or after 2027-02-15, and that cut's notes must restate it. Pin: a
> grep for the date sentence on both pages.
> 4. **The stale docs pins, moot or not.** The batched confirmation's Sonnet
> half noted four pins of the docs micro (P1a, P1b, P1c, P1e in
> `~/.tmp-ci/docs-micro-1218-logs/docs-pins.sh`, a git-ignored log) stale on
> the tree after PR #42 rewrote the pages. They are in no committed gate.
> Decide per pin: if a committed pin or page is wrong, fix it here; if only
> the log script is stale, say "moot" in the proposal and move on. Nothing
> under `web/src`.

and its law for the form: "Write the spec-as-list, THEN implement it in the
same pass, each pin red at baseline then green."

THE TREE, read by this lane at `559ed6a6` (`main` at the dispatch; the
lane's reads and logs under `~/.tmp-ci/micro-1219-logs/`, each pin's red
and green run named below).

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `go.mod`, `go.sum` | what `go mod tidy` writes: the minio module gone, `testcontainers-go` a direct requirement, its two lines gone from go.sum (five changed lines) |
| `cmd/devtool/go_mod_tidy_test.go` | NEW: the static pin `TestGoModTidyAnswersNothing` |
| `cmd/devtool/release_workflow_test.go` | the loop of `TestReleaseWorkflowPublishJob`: every spelling, the record's text verbatim |
| `DEVELOPMENT.md` | one sentence at the end of "Changelog lifecycle: transient sections, fold on stable" |
| `docs-site/docs/developers/api.md` | one clause in the credential paragraph's `token` sentence |

Plus the change folder (`proposal.md`, `tasks.md`, `specs/ci-release/spec.md`,
`specs/docs/spec.md`). Zero `web/src`, zero migrations: an empty diff under
`web/src` is the A18 proof (the code review alone is owed). `.github/dependabot.yml`
and `Dockerfile.srv` are READ and stay byte-identical (a guard, P1g).

## The items (spec-as-list — a section per item, with its pins)

### 1. The module files are tidy (`go.mod`, `go.sum`; the pin `cmd/devtool/go_mod_tidy_test.go`)

**The facts at `559ed6a6`** (`02-tidy-readonly.out`, `05-item1-pin-baseline-red.log`):
`go mod tidy -diff` exits 1 with 34 lines (with context; five changed
lines). `go.mod` requires `github.com/testcontainers/testcontainers-go/modules/minio v0.45.0`
though no Go file imports it — the wire-contract suite moved to Garage in
PR #39 (`internal/storage/s3_garage_test.go`; `s3_config_test.go` names the
old `s3_minio_test.go` in a comment alone) — and lists
`github.com/testcontainers/testcontainers-go v0.45.0 // indirect` though three
files import the core module directly: `examples/synthetic/gen/trace.go`,
`internal/query/projects_postgres_test.go`, `internal/storage/s3_garage_test.go`
(the `exec`, `wait` and `modules/postgres` packages beside it). `go.sum`
carries the module's two lines. Nothing compiled differently; the cost was
at the publish: `.goreleaser.yml`'s `before` hook runs `go mod tidy`, so
every release rewrote both files AFTER the git-state validation had passed
(the publish-notes review's proof tree: ` M go.mod`, ` M go.sum` after the
hook).

**What changes**: `go mod tidy` applied — go.mod's direct block names
`testcontainers-go` where it named the minio module, the indirect line goes,
go.sum's two lines go — and a new static test in `cmd/devtool`,
`TestGoModTidyAnswersNothing`, runs `go mod tidy -diff` at the module root
and fails printing the diff unless it exits 0 with nothing on stdout. The
command is spawned bare: tidy compiles nothing, and the cell runs through the
devtool's `testf`, which holds the compile slot (the slot never nests);
measured 0.09 s warm, 0.15 s under `-race`. `go` absent from the PATH skips
outside CI and fails under it (the sqlc pin's law).

**What stays**: `.github/dependabot.yml` (its `gomod` entry watches the root
module as before; a bump is still reviewed as the two files' diff) and
`Dockerfile.srv`'s module handling (`COPY go.* ./`, `RUN go mod download`) —
byte-identical, P1g. The nested bench module (`internal/script/bench/go.mod`)
is not the root module's to tidy and is not read.

**Pins** (each a command; rc 1 on any red):

- P1 the cell: `./devtool test TestGoModTidyAnswersNothing ./cmd/devtool`
  (`just testf`: `scripts/compile-slot.sh go test -race …`) — RED at the
  baseline with the pin's own message (`go mod tidy -diff answers 34 line(s)
  at the tip (exit 1)`, then the diff; `05-item1-pin-baseline-red.log`);
  GREEN after the tidy.
- P1b `./devtool build` (the server, the dev flavour) green;
  `bash scripts/compile-slot.sh env GOFLAGS=-p=4 GOMAXPROCS=4 go build ./...`
  and the same for `go vet ./...` (`just vet`'s command) green: the devtool's
  cap and the machine-wide slot, the two commands the brief names. CONDUCT
  NOTE: the script's slot pool is `${TMPDIR:-/tmp}`, and the justfile's
  `TMPDIR` is `$HOME/.tmp-ci`; the lane's FIRST `go build ./...` ran the
  script by hand without it and took a slot in the `/tmp` pool
  (`61-go-build-all.log`: outside `just`, the wrong pool for some seconds of
  warm-cache compile, while another lane's `testf` held slot 1 of the real
  one). Both commands were re-run in the machine-wide pool,
  `TMPDIR=$HOME/.tmp-ci` exported as `just` does (`63-…slotted.log`,
  `64-go-vet.log`: slots 2 of 2, green). `./devtool check vet` is not a
  command (`check` takes tiers alone), hence the cap exported by hand.
- P1g the guard: `git diff --quiet 559ed6a6 -- .github/dependabot.yml Dockerfile.srv`.
- P1d the diff's shape: `git diff --numstat 559ed6a6 -- go.mod go.sum` is
  exactly `1 2` for go.mod and `0 2` for go.sum (one line added, four
  removed: five changed lines, the brief's count).

**Mutants** (each applied to the TREE by exact-text replacement and restored
byte for byte — a Go pin reads the tree, so no scratch copy; `with-mutant.sh`
saves, mutates, runs the cell, restores, `cmp`s; each red at P1):

- M1 the tree at the drift (go.mod and go.sum as they are at `559ed6a6`) →
  RED naming the three go.mod lines and the two go.sum lines.
- M2 the direct requirement spelled `// indirect` (the post-tidy form of the
  drift's second half) → RED.
- M3 a stale go.sum line (the two minio lines added back to a tidy go.mod) →
  RED naming them.

### 2. The release pin reads every spelling (`cmd/devtool/release_workflow_test.go`)

**The facts at `559ed6a6`** (`03-item2-tip-baseline-old-loop.log`,
`04-item2-probe-baseline-old-loop.log`): the loop at the end of the
notes-file pins refuses `"> release-notes.md"` and
`"--release-notes release-notes.md"` alone. The record's probe — a new step
`cp "$RUNNER_TEMP/release-notes.md" ./release-notes.md` — PASSES it (rc 0):
the message claims more than the loop reads (N1). The tip's cells are green.

**What changes**: the record's tested tightening, verbatim (N1 of the review):
the loop reads every step's `run` with the runner's temp path removed and
refuses the bare file name:

```go
	for _, s := range steps {
		run, _ := s["run"].(string)
		if strings.Contains(strings.ReplaceAll(run, notesFile, ""), "release-notes.md") {
			t.Fatalf("%s: a step names release-notes.md inside the checkout (goreleaser refuses a dirty tree): %q", releaseWorkflowPath, run)
		}
	}
```

Nothing else in the test moves: the three primary pins (the notes step
writes the temp file, the publish reads it, the edit re-sets the body from
it) stay as they are. `.github/workflows/release.yml` is NOT touched: its
publish job is right; the pin was the thing that read too little.

**Pins**:

- P2a the tip green under the tightened loop:
  `./devtool test 'TestGoreleaserReleaseKeys|TestReleaseWorkflowPublishJob|TestVerifyRelease' ./cmd/devtool`
  rc 0.
- P2b the record's probe, a new step
  `run: cp "$RUNNER_TEMP/release-notes.md" ./release-notes.md` inserted after
  the notes step → RED naming the step (rc 1). At the baseline, under the old
  loop, the same probe passes (rc 0, `04-…log`): that pass IS this item's
  red-at-baseline.

**Mutants** (each applied to the tree and restored byte for byte, as item 1):

- M6 the record's probe (above) → RED at the loop.
- M8 (the lane's) the same copy into a subdirectory
  (`cp "$RUNNER_TEMP/release-notes.md" docs/release-notes.md`) → RED at the loop.
- M1 the notes step writing `> release-notes.md` again → RED at its FIRST pin
  (`the notes step does not write $RUNNER_TEMP/release-notes.md outside the
  checkout`), as before.
- M4 the publish reading `--release-notes release-notes.md` → RED at its
  FIRST pin (`the publish does not read $RUNNER_TEMP/release-notes.md`), as
  before.

### 3. The deprecation's date is stated for the cut and for the reader (`DEVELOPMENT.md`, `docs-site/docs/developers/api.md`)

**The facts at `559ed6a6`**: the removal is stated in the OpenAPI artifact's
`deprecated` line, in `auth.md`, in `set-up-for-your-team.md`, in
`api.md` ("the top-level `token` is the same value, kept for older clients
until the first release cut on or after 2027-02-15") and in
`openspec/specs/auth-tenancy/spec.md` ("The mint answer carries the token
under data"). It is in no page whose subject is the cut: `DEVELOPMENT.md`
carries neither `2027-02-15` nor the word `token` in backticks (`grep`). The
announcement the brief names is the alpha.3 prerelease's notes — the
hand-written paragraph of `CHANGELOG.md`'s `## [0.1.0-alpha.3]` section
(committed in `3a1fa9df`), copied into the GitHub prerelease's body — and
that paragraph is in no template: `just release` re-renders CHANGELOG.md
whole with git-cliff at every cut, and the fold into the stable section
unions the prerelease sections' ENTRIES and drops their notes
(`scripts/changelog-prerelease.py`, `merged_body`: the prerelease bodies are
read for their groups alone). After that fold the one sentence that can
still say when the field went is the removing PR's title — hence the duty:
the cut that removes the field restates the deprecation in its notes.

**What changes**:

- `DEVELOPMENT.md`, at the end of "Changelog lifecycle: transient sections,
  fold on stable" (the paragraph that explains why a prerelease's notes are
  transient; inside the release section, from "## Cutting a release" to
  "## One-time setup"), one sentence with a bold lead: the top-level `token`
  of a mint answer (deprecated since `v0.1.0-alpha.3` in favour of
  `data.token`) is removed at the first release cut on or after 2027-02-15,
  and that cut's notes must restate the removal — its announcement lives in
  the alpha.3 notes alone, a prerelease's notes do not survive the fold (its
  entries do), and the changelog is re-rendered whole at every cut.
- `docs-site/docs/developers/api.md`, the credential paragraph's `token`
  sentence, one clause: "… kept for older clients until the first release
  cut on or after 2027-02-15, and that cut's notes restate the removal." No
  second sentence beside it: the page names the date once.

**What stays**: every other page that states the removal (above) — each is
right; the artifact's `deprecated` line and the spec's requirement are the
law's home, these two sentences are where a reader and a maintainer look.

**Pins** (`micro-pins.sh` under the lane's logs; rc 1 on any red; red at the
baseline on both pages — the two pages as they stand at `559ed6a6`, read in
a scratch root: `06c-items3-pins-at-baseline-phrase.log`):

- P3a `DEVELOPMENT.md`: exactly ONE paragraph (blank-line delimited, so the
  pin is wrap-proof) carries both `2027-02-15` and the phrase the brief
  names, `notes (must )?restate the removal` — a phrase, never the stem
  `restate`: the paragraph's own lead says "restated".
- P3b `docs-site/docs/developers/api.md`: the same, exactly one paragraph.
- P3c `DEVELOPMENT.md`: every line naming the date lies between
  `## Cutting a release` and `## One-time setup` (the release material:
  labels, changelog, `just release`, prereleases, the CI publish).
- P3d `api.md`: the paragraph is the one that names `data.token`.
- P3e `DEVELOPMENT.md` names the date on exactly one line (one sentence, not
  two); P3f `api.md` names the restatement phrase on exactly one line.

**Mutants** (each applied by exact-text replacement to a SCRATCH copy of the
two pages under the lane's logs `mut/`, read with `ROOT=<scratch>`, removed
after; never the tree; `item3-mutants.py`, `53-item3-mutants.log`):

- M3-1 the date without the restatement (api.md as it is at the baseline;
  DEVELOPMENT.md with "must restate the removal" replaced) → P3a, P3b, P3d,
  P3f red.
- M3-2 the restatement without the date (`2027-02-15` replaced by "its date"
  on both pages) → P3a, P3b, P3c, P3d, P3e red.
- M3-3 the sentence on one page alone: api.md alone → P3b, P3d, P3f red;
  DEVELOPMENT.md alone → P3a, P3c, P3e red.
- M3-4 (the lane's) the DEVELOPMENT.md paragraph moved out of the release
  material, under `## Maintainer workflows` → P3c red alone.
- M3-5 (the lane's) the date named twice in DEVELOPMENT.md (a second sentence
  under "Bump rules") → P3e red alone.

CONDUCT NOTE (the first mutants run, kept as `51-item3-mutants.log`): the
pin first read the stem `restate`, and M3-1 stayed green on DEVELOPMENT.md —
the lead's "restated" satisfied it; the pin now reads the phrase. M3-4 first
moved the paragraph under `## Labels`, which lies INSIDE the release
material, so the pin rightly stayed green; the mutant now moves it under
`## Maintainer workflows`. The pages were untouched by both.

### 4. The four stale pins of the docs micro: MOOT, all four; no page wrong

**The facts at `559ed6a6`** (`01-item4-pins-at-baseline.log`; the four run
as they stand, `06-items-4-pins-at-baseline.log`'s `STALE-PINS-AS-THEY-STAND`
line): P1a FAIL (5 lines), P1b FAIL (`action=0`), P1c PASS, P1e FAIL (1).
No committed test, script or workflow applies those four pins: none reads
`examples/ci/` or `docs-site/docs/send-results/ci.md` for what they forbid
(`grep` over `*.go`, `scripts/`, `web/tests/`: nothing; the docs build's
snippet embedder, `docs-site/remark/snippets.mjs`, reads the recipe files
for the seven regions `ci.md` embeds alone), so no committed pin is
wrong. Per pin:

- **P1a — MOOT** (the regex is stale, the pages are right). It forbade
  `releases/latest|releases/download|gh release download|raw/main|@main` under
  `examples/ci/`. PR #42 (`add-prerelease-client-assets`) rewrote the `run`
  recipes to fetch the client BY TAG from the tag's prerelease, which is
  `releases/download/${TESTORAMA_TAG}/testo-client_…` and
  `gh release download "$TESTORAMA_TAG"` — the two forms the regex forbids
  wholesale. The five hits: the tagged download line of `Jenkinsfile`'s
  `test-client` stage and of `gitlab-ci.yml`'s `test-client` job
  (`releases/download/${TESTORAMA_TAG}/testo-client_…`), a comment and the
  tagged `gh release download "$TESTORAMA_TAG"` step of `github-actions.yml`,
  and `README.md`'s prose naming the form (`releases/download/<tag>/…`). The
  law the pin protected — nothing floats on `latest` or `main` — holds:
  guard G4a (0 lines of `releases/latest|raw/main|@main`), G4b (every
  download command names `$TESTORAMA_TAG`; the HEAD probe of the documented
  URL on `v0.1.0-alpha.3` answers 200).
- **P1b — MOOT** (the pinned tag moved). It required the action at
  `@v0.1.0-alpha.2`; PR #43 ("Pin the docs and the examples to the alpha.3
  server image") moved every recipe to `v0.1.0-alpha.3`, the tag that exists
  (`git cat-file -e v0.1.0-alpha.3:.github/actions/upload/action.yml`).
- **P1c — MOOT** (already green again). It checks every recipe tag carries
  its file; it was red between PR #42's landing (the recipes named alpha.3
  before the cut) and the cut `3a1fa9df`. At `559ed6a6` it passes.
- **P1e — MOOT** (the forbidden thing became true and right). It forbade
  `client image|release assets|ghcr.io/burgdev/testo-client` in `ci.md`
  because, before PR #42, the client image was NOT a release asset and the
  page had said so. PR #42 publishes `ghcr.io/burgdev/testorama-client` with
  every prerelease, and `ci.md` documents it ("Or the client image as the
  job image — nothing to download."). The wrong NAME stays absent: guard G4e
  (`testo-client` as an image: 0; `testorama-client`: 1 line).

**What changes**: nothing under `examples/`, `docs-site/docs/send-results/`
or `web/`. The log script is a git-ignored record of a landed change, not
this lane's to edit. The guards G4a, G4b, G4e are in `micro-pins.sh` so the
decision is read by command, not by eye: green at the baseline, no edit.

## The deltas

- `specs/ci-release/spec.md`: one ADDED requirement, "The module files are
  tidy" (item 1: one paragraph, one scenario — the drift this pin closed, by
  its symptom and its mutant); one MODIFIED requirement, "A published release
  is verified by the job that published it" (item 2), carried WHOLE from the
  root spec at `559ed6a6` — its archive landed in that commit, no sibling
  delta is pending on it — plus one scenario ("A step names the notes file
  inside the checkout by another spelling").
- `specs/docs/spec.md`: one MODIFIED requirement, "Guides-first
  documentation" (item 3) — the requirement that already carries the mint
  pages' trail ("THE MINT EXAMPLES MIRROR THE WIRE"; its scenario names "the
  API page's credential section") — carried whole, plus one paragraph (the
  date sentence on both pages, and why) and one scenario.
- Both by the assembler under the lane's logs (`build-deltas.py --check
  --root <clone>`, rc 0): the previous letter is cut from the root's own
  history at `559ed6a6`, the root spec's working-tree block must equal it,
  each span is declared, and no word is lost (0 replaced, 0 lost).

## Silent on the brief, decided by the lane (for the review)

1. **"Run it under `scripts/compile-slot.sh`"** (item 1) is read as the
   GATE's run: the cell goes through the devtool (`just testf` takes the
   slot), and the test spawns `go mod tidy -diff` bare — the slot never
   nests, and tidy compiles nothing.
2. **The pin's file and name** (item 1): a new file,
   `cmd/devtool/go_mod_tidy_test.go`, `TestGoModTidyAnswersNothing` (the
   static pins of repository files live in that package; `release_workflow_test.go`
   is the pattern).
3. **"Where the removal cut is described"** (item 3): no line of
   `DEVELOPMENT.md` described it (neither the date nor `` `token` `` is on the
   page); the sentence is placed where the reason is — the end of the
   changelog-lifecycle subsection, which explains that a prerelease's notes
   are transient — inside the release section.
4. **api.md's edit is a clause, not a second sentence** (item 3): the page
   already names the date; the brief's "one line next to the `data.token`
   sentence" is the clause that completes that sentence, so the date is named
   once (P3f) and the pin is red at the baseline on the restatement's absence.
5. **Item 3's pin is a grep in the lane's log script**, as the brief names
   it, not a committed test: a Go pin over prose would turn every later
   rewording into a Go change. Flagged for the master: the docs micro's log
   pins rot exactly this way (item 4).
6. **Item 3's delta sits under `docs` alone**, both pages: the pages are what
   the pin reads. A `ci-release` paragraph on "Label-driven changelogs" for
   the process half (the cut's notes restate) was considered and not written.
7. **Item 1's mutants run on the tree** (mutate, run, restore byte for byte,
   `cmp`-proven), not on a scratch copy: a Go pin reads the tree. The
   record's own practice for this package's pins.
8. **Item 4: four moots, no file.** The guards (G4a, G4b, G4e) are the
   lane's, in the log script; none is proposed as a committed pin (the brief:
   "say 'moot' … and move on").
