# Proposal: fix-micro-2026-12-24-batch-files-default

<change type="fix_micro" scope="internal/commands, docs-site/docs, openspec/specs/cli">A
config-and-pins micro of THE OWNER's RULING of Dec 24, carried verbatim:
"Change default". The client's `--batch-files` default returns to 50 for
`testo-client run` and `testo-client watch` (the alpha.7 release note had
moved it to 500); the adaptive mechanics stay as landed; the docs and the
spec's letter follow. A13's form: one spec-as-list, one lane that also
implements, one review, one landing. Zero `web/`, zero `web/src`, zero
migrations, zero justfile, no pixel moves, no UI review owed (A18: an
empty diff under `web/src`; the server's data does not move a cell).

## Why

THE OWNER's WORDS (the record `_work/briefs/ruling-1224-batch-files-default.md`:
"Change default", Dec 24, 06:15 CET), in their context: the alpha.7
release note names `--batch-files` moved from 50 to 500 with the storage
backpressure (the ceiling of the client's adaptive live batch size); the
master asked the owner to say so if the default should be reversed; the
owner's answer is the message above. THE MASTER's READING: the DEFAULT of
`--batch-files` returns to 50 for `testo-client run` and `testo-client
watch`; the adaptive mechanics are unchanged (the live batch size starts
at 50, doubles while the server answers within two seconds up to the
flag's value, halves on a 429); an operator who wants the larger ceiling
passes the flag; the docs and the spec's letter follow; the alpha.8
release note names the reversal (the master's). Hard rule 5: the owner's
explicit instructions ARE spec content, carried verbatim.

THE FACTS, read from the tree at `main` `a0068c98` (the dispatch's base;
every count by the brief's own commands, the logs under the lane's logs
dir `~/.tmp-ci/batch-default-logs/`):

- `--batch-files` is registered at the default 500 TWICE: `Run`
  (`internal/commands/run.go`) and `Watch`
  (`internal/commands/watch.go`), one string each: "max files per upload
  batch — the CEILING of the adaptive live size (starts at 50, doubles
  while the server answers fast, halves on a 429 storage-slow)". A THIRD
  registration, `Upload` (`internal/commands/upload.go`), defaults to 256
  and means another thing (a URL source's streaming batch): it was never
  50, the ruling names `run` and `watch`: not touched, RETURNED by name
  below.
- The adaptive mechanics (`liveSizeStart` 50, `liveSizeFloor` 10,
  `fastAnswer` two seconds; `initialLiveSize`, `growIfFast`, `throttle`):
  unchanged by this change. Under a ceiling of 50 `growIfFast` clamps
  every doubling to the ceiling, so the size stays 50; `initialLiveSize`
  starts a run at 50 under any ceiling of 50 or more.
- The wiring is the same line in both commands: the agent's `batchFiles`
  is `*batchFiles` and its `liveSize` is `initialLiveSize(*batchFiles)`.
  No cell reads the flag's default: the FlagSets are locals of `Run` and
  `Watch`, and the standing pins build the agent directly — `newBpAgent`
  calls itself "the production shape of testo run's agent (the ceiling
  500)" and `TestPin9TheAdaptiveGrowth` reads 50, 50, 100, 100, 200,
  200, 400, 400, 500, 500, 500. The rendered help IS the FlagSet's:
  `SubUsage` prints `fs.FlagUsages()` to the FlagSet's output, and
  `TestUploadProgressRedirectPinWatchJSON` and its kin already drive
  `Watch` end to end against a fake server in-process.
- The docs: `docs-site/docs/send-results/cli.md` says "`--batch-files`
  (default `500`) is the **ceiling** of an adaptive live batch size". The
  storage page's "Slow storage" subsection (`database-storage.md`) names
  no default of the flag (its `8` is `max_inflight`'s): nothing to change
  there. The docs letter ("The handbook documents slow storage") names
  `--batch-files` as the ceiling and states no default: true after this
  change, so no `docs` delta is owed.
- The generated reference page is a gitignored artifact
  (`docs-site/.generated/docs-cli/cli.md`) that the committed hand-written
  wrapper `docs-site/docs/reference/cli.md` embeds; `cmd/gendocs-cli`
  captures every command's help from a freshly built binary (the `_docs-cli`
  recipe, a dependency of the docs build). Nothing of it is committed; the
  docs build at the end regenerates it; it is never hand-edited.
- History: `CHANGELOG.md`'s alpha.7 note names the 50 to 500 change; it is
  immutable and stays. The history is said here, never in the letter.

## Item 1: the default returns to 50 (config, two sites)

### The rule

Both registrations default to 50 again, and the help's words are true to
the new default: "max files per upload batch — the CEILING of the adaptive
live size (starts at 50, doubles while the server answers within two
seconds up to this value, halves on a 429 storage-slow; at the default
the size stays 50)". pflag appends "(default 50)" itself. Nothing else in
either command changes: the validation (`batch-files ≥ 1`), the wiring
into the agent, the adaptive laws.

### What an operator gets

At the default, `testo run` and `testo watch` send batches of 50 files
that never grow (the ceiling is the start); a 429 still halves the size
to the floor. An operator who wants the larger ceiling passes the flag
(`--batch-files 500` restores alpha.7's behaviour exactly: the sizes read
50, 50, 100, 100, 200, 200, 400, 400, 500, 500, 500).

## Item 2: the pins (the cells re-cut; two new; the mutants)

- `newBpAgent` gains its ceiling as a parameter: the shape of testo run's
  agent under `--batch-files` at that value. Pins 8 (the 429 halving, the
  503 re-send) pass 50, the default; pins 9 (the growth, the slow answer's
  reset) pass 500 as a PASSED value: their sequences are the mechanics'
  pin and do not change; the helper's claim "the production shape … the
  ceiling 500" was the default's, and is gone with it.
- `TestPin10TheDefaultIsFiftyInTheHelp` (P1's stronger form): `--help` of
  `Run` and of `Watch`, each captured, the `--batch-files` line read: it
  carries "(default 50)", never "500", and the words the default needs
  ("up to this value", "at the default the size stays 50"). The default
  is read through each command's OWN FlagSet (the usage is the FlagSet
  rendered), never through a copy of the registration.
- `TestPin11TheCeilingIsTheFlagValue` (P2): `Watch --once` end to end
  against the recording server (`newBpServer` gains the create route the
  lane needs), the sizes read from the posts: at the default 1000 files
  go as twenty posts of 50; with `--batch-files 400` 2700 files go as
  50, 50, 100, 100, 200, 200, 400, 400, 400, 400, 400 (eleven posts).
  This is the existing growth cell re-cut to the flag: the ceiling the
  agent enforces is the value the command parsed.

## Item 3: the spec's letter (one MODIFIED delta, one span)

The `cli` capability's "Live agent" requirement, carried whole; the one
span is its growth scenario's WHEN and THEN: `--batch-files` is passed as
500 (a passed value, no longer "the default ceiling 500"), the doubling
goes up to the ceiling "which equals the flag's value"; one scenario
appended in the same span, "The default ceiling holds the live batch size
at 50" (the default, the help naming it, every batch 50; the two mutants
named: a default of 500 reds the help and the sizes; a ceiling that
ignores the flag reds the sizes at the default and when passed). The
alpha.7 sentence's reversal is history: said here, never in the letter.

## Item 4: the docs

- `docs-site/docs/send-results/cli.md`: the paragraph's first sentence
  reads "(default `50`)" and says what the default means: at the default
  the size stays at 50; pass a larger `--batch-files` to let it grow. The
  rest of the paragraph (the 429, the once line, the levers) is unchanged
  and true.
- `docs-site/docs/self-hosting/database-storage.md`: NOT touched — its
  "Slow storage" subsection names no default of the flag (the brief's
  "if it names the default").
- `docs-site/docs/reference/cli.md`: NOT touched by hand — the wrapper is
  committed and unchanged; the page it embeds is regenerated from a built
  binary by its own generator when the docs build runs at the end.

## The zone

Tracked, four files: `internal/commands/run.go` (the registration and its
help string), `internal/commands/watch.go` (the same),
`internal/commands/backpressure_test.go` (the helper's parameter, pins 10
and 11, the server's create route, the file's header),
`docs-site/docs/send-results/cli.md` (one paragraph's first sentence).
Untracked: this change folder (the proposal, the tasks, one delta).
`openspec/specs/cli/spec.md` is NOT edited (the delta carries the letter;
the archive applies it). Zero `web/`, zero `web/src`, zero `web/tests`,
zero migrations, zero justfile, zero recipes.

## The pins and the mutants (`pins.sh` and the cells; red at the base, then green)

- P1: the source grep — `fs.Int("batch-files", 50,` at exactly two sites
  (`run.go`, `watch.go`), no `"batch-files", 500` under
  `internal/commands` — AND the cell `TestPin10TheDefaultIsFiftyInTheHelp`
  (the stronger: named in the tasks). RED at the base (two sites at 500;
  the cell red on both commands). M1: ONE default set back to 500 in a
  copy — each registration in turn: the copy of `run.go` reds the cell's
  run line alone; the copy of `watch.go` reds its watch line and
  `TestPin11TheCeilingIsTheFlagValue`'s default leg.
- P2: `TestPin11TheCeilingIsTheFlagValue`: at the default twenty posts of
  50; passed 400, the series to 400 and eleven posts. RED at the base (the
  default leg reads 50, 50, 100, 100, 200, 200, 300; the passed leg is
  green at the base, as a passed ceiling should be). M2: the ceiling
  ignoring the flag in a copy of `watch.go`: the agent's `batchFiles` a
  constant 500 (both legs red) and a constant 50 (the passed leg red);
  M2b: `growIfFast` without its cap (both legs red).
- P3: no "500" as the default under the docs and the help: the CLI page's
  `batch-files` lines carrying "500" count 0 and its "(default `50`)"
  counts 1; the two help strings carry "(default 50)" by their
  registration; the built binary's `run -h` and `watch -h` carry
  "(default 50)" once and "(default 500)" never. RED at the base (one
  line). The alpha.7 release note and this proposal are HISTORY: the note
  stays. M3: a doc line saying 500 by default in a copy of the page: red.
- P4: the change's files carry no `path:line` citation and no L-word; the
  zone is exactly the four tracked files and the change folder.
- The mutants in COPIES of the touched files under the lane's logs
  (`scratch/`, a copy of the tree; the mutant applied to the copy, the
  focused cells run there under the compile slot with the devtool's
  cap), never the tree.

## The deltas (the rooted assembler, `--check --root` rc 0, zero lost words)

- `cli`, MODIFIED "Live agent" (the requirement the backpressure change
  archived), carried whole with ONE declared span: the growth scenario's
  WHEN and THEN re-cut (the ceiling equals the flag's value; 500 a passed
  value) and, appended in the same span, the scenario "The default ceiling
  holds the live batch size at 50".
- No `docs` delta: the docs letter names the ceiling and states no default.

## Silent on the brief (the decisions, for the review)

1. `Upload`'s `--batch-files` (256, a URL source's streaming batch) is not
   touched: the ruling names `run` and `watch`; it was never 50; RETURNED
   by name with its count (one site).
2. The P1 cell reads each command's rendered help rather than a
   `DefValue`: `Run` and `Watch` build their FlagSet as a local, and
   exposing it would be a product refactor, which is never a micro item.
   The rendering IS the FlagSet's (`fs.FlagUsages()`), captured through
   the lane's own `captureOutput`.
3. Pins 9 keep 500 as a PASSED ceiling (their sequences are the mechanics'
   pin): "the existing cell re-cut" is the helper's parameter (the
   ceiling's source) and the claim about the default, plus the new
   `TestPin11TheCeilingIsTheFlagValue`, which is the growth read through
   the flag.
4. The storage page's "Slow storage" subsection names no default of the
   flag: no edit (the brief's conditional).
5. The docs letter states no default: no `docs` delta; P3 pins the page.
6. The reference page is a gitignored artifact: regenerated at the docs
   build by its own generator; nothing of it is committed; the drift gate
   (`TestCLICaptureAgainstFreshBinary`) captures from a fresh binary.
7. The help gains "at the default the size stays 50": "doubles while the
   server answers fast" alone reads as a promise the default cannot keep.
8. `TestPin11TheCeilingIsTheFlagValue` drives `Watch --once` (the one of
   the two commands an in-process cell can drive whole; `Run` wraps a
   child): `run.go`'s default is pinned by `TestPin10`'s run line, and its
   wiring is the same line as `watch.go`'s.
9. The alpha.7 note stays as written (immutable); the alpha.8 note names
   the reversal (the master's, outside this zone).
