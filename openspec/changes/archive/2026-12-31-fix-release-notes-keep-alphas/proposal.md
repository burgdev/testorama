# Proposal: fix-release-notes-keep-alphas

The SMALL class (A20): one lane, the spec and the code in one record, the
code review alone (an empty diff under `web/src`; no pixel, no route and no
behaviour moves, so no UI review is owed, A18).

## Why

The alpha.8 confirmation's D2 (`_work/briefs/train-confirmation-alpha8-opus.md`):
the cut deletes the hand-worded lines of every earlier alpha.

THE MECHANISM. `just release cut <level> --pre <channel>` (the justfile's
`_release-cut`) renders the WHOLE `CHANGELOG.md` again with
`git-cliff --config .cliff/cliff.toml --tag <next>`, and the config's body
template prints the commits matched to a pull request alone (its group
loop filters on `remote.pr_number`; `cmd/devtool/cliff_template_test.go`
pins that filter). Then `scripts/changelog-prerelease.py fold
--keep-version <base>` keeps the version's pre-release sections and gives
each its auto pre-release note. A pre-release's hand-worded lines — the
notes paragraph under the note, and a `####` group's lines without a pull
request — live in the committed `CHANGELOG.md` at its own tag alone: the
cut writes them after the recipe, by hand, into the release commit. The
next cut re-renders the file from commits and they are gone; the fold
keeps the section's header, the note and its pull-request lines.

PROVEN on the repository at `main` `05ae312c` (an ancestor of this
change's base `0d280b7e`): the alpha.6 section at `v0.1.0-alpha.6` holds
the notes paragraph, one feature line and five fix lines; the same section
on `main` holds the note and one line, `[#76]` — the one a pull request
matched. The notes paragraphs of alpha.3, alpha.4 and alpha.5 are gone the
same way (alpha.3's is the token deprecation `DEVELOPMENT.md` leans on).
Alpha.7's notes paragraph and its three lines are whole only because
they were written after its own cut: alpha.8's cut would delete them.
The master's helper (`/home/tobias/.tmp-ci/master/release-cut.sh`) repairs
each earlier section from its tag after the cut, by hand, outside the
recipe: a stopgap, not the cure.

## What Changes

1. THE RULING IS RULE ONE, THE RECIPE's: the recipe keeps every existing
   pre-release section as it stands at its tag. A pre-release cut runs,
   after the fold and before `git add CHANGELOG.md`,
   `scripts/changelog-prerelease.py restore --file CHANGELOG.md --except
   <the version being cut>`: every pre-release section of the file except
   the one being cut is replaced by that section as its own tag holds it
   (`git show vX.Y.Z-<pre>.N:CHANGELOG.md`), the header and the body
   byte-equal. The section being cut is left as the render and the fold
   made it; the hand-worded lines are written into it afterwards, as
   today, and stand whole at the next cut. The step reads the tag's own
   tree, which the render cannot touch, so the recipe needs no snapshot
   before the render: "before" and "after" read the same bytes.
2. THE STEP FAILS CLOSED. A pre-release section whose tag the repository
   does not hold, or whose tagged file lacks the section, stops the step
   with a message naming the tag before anything is written: a render
   left mutilated is never committed in silence. A file without
   GITHUB_TOKEN is the recipe's own refusal, unchanged.
3. THE STABLE CUT IS UNTOUCHED. The step runs at a pre-release cut alone:
   the stable cut's fold drops the pre-release sections by design
   ("Prerelease flow": the long-run changelog shows stable sections only;
   a pre-release's entries join the stable section, its notes do not).
4. THE RELEASE CHECKLIST gains D1's lasting step, before the cut, in both
   places a cut is read from (`DEVELOPMENT.md`, "Cutting a release"; the
   lane-master skill's "The release checklist"): `just scale quiet-box`
   green on a quiet box, turbo off, the log named; or the owner's waiver
   in the ledger. Prose alone; no recipe, no workflow and no lane law
   moves with it.
5. THE HANDBOOK says the step where it describes the cut ("What it does",
   "Changelog lifecycle"): a pre-release cut keeps every earlier
   pre-release section as its tag holds it.

### Considered and declined

- (b) The cliff config rendering the alpha sections from their tags:
  git-cliff renders commits, not files; it has no access to a file at a
  tag, and the only way to carry prose in a config is to write it into
  the template — the notes of every alpha in `.cliff/cliff.toml`, by
  hand, twice. Not honest, and it grows with every pre-release.
- A snapshot of the sections taken before the render: the same bytes as
  the tag's tree, one more temp file and one more failure (a dirty tree
  between the snapshot and the restore); the tag is immutable and is
  already there.
- The restore folded INTO `fold --keep-version`: `fold` is deterministic,
  stdlib-only and file-in file-out (its docstring; `release.yml` reads
  the file it wrote); a git call inside it hides the step and couples
  the fold to the repository. A subcommand of its own names the step,
  fails on its own, and is the one the master's repair of `main` can run
  by hand.
- Restoring the per-domain changelogs (`changelogs/*.md`) too: no
  hand-worded line lives in them (the release note is written into
  `CHANGELOG.md`'s section alone; the repository holds no `changelogs/`
  file today). Returned, with its shape: a hand-worded domain changelog
  needs the same step against its own tag path.
- A repair of `main`'s alpha.1 to alpha.6 sections here: the lane does
  not commit and `CHANGELOG.md` is the cut's file; the master runs
  `restore --file CHANGELOG.md` once, by hand, before alpha.8's cut (the
  same step, `--except` omitted), or lets alpha.8's cut do it — the
  recipe's step restores them at that cut.

## The cell and the mutants (A4)

- THE CELL (`cmd/devtool/changelog_restore_test.go`,
  `TestChangelogRestoreKeepsTaggedPrereleaseSections`): a scratch
  repository holds `v0.1.0-alpha.1` and `v0.1.0-alpha.2`, each tag's
  `CHANGELOG.md` carrying its section with the auto note, a hand-worded
  notes paragraph and a line without a pull request; the file as the
  alpha.3 cut's render leaves it (both sections re-printed with their
  pull-request line alone, alpha.1's with no group at all) runs through
  the recipe's two steps, `fold --keep-version 0.1.0` then `restore
  --file CHANGELOG.md --except 0.1.0-alpha.3`. Pinned: the alpha.1 and
  alpha.2 sections byte-equal to their tags' (header, note, paragraph,
  every line, the compare link); the alpha.3 section as the render wrote
  it; the preamble and the order unchanged; the step's one line names
  the two sections; a second run changes no byte. THE RENDER IS A
  FIXTURE, not git-cliff: the render needs the GitHub API for its labels,
  and the shape it prints is pinned where it lives
  (`cliff_template_test.go`) and proven on the repository's own tags (the
  Why). A missing tag (`v0.1.0-alpha.2` deleted) stops the step non-zero
  naming the tag, the file byte-identical.
- THE RECIPE PIN (`TestReleaseCutRestoresEarlierPrereleaseSections`, the
  same file): in the justfile's `_release-cut`, the steps read fold <
  restore < `git add CHANGELOG.md`, the restore on the pre-release branch
  (`if [ -n "$pre" ]`), `--except` naming the version being cut.
- THE CHECKLIST PIN (`cmd/devtool/release_checklist_test.go`,
  `TestReleaseChecklistNamesTheQuietBoxRun`): the handbook's "Cutting a
  release" and the skill's "The release checklist" each carry
  `just scale quiet-box`, turbo off, the log named, the owner's waiver
  in the ledger, before the cut's step.
- THE MUTANTS: M1, the cure reverted (the `restore` call gone from
  `_release-cut`) reds the recipe pin; M2, the step reading the file as
  rendered in place of the tag's tree (a no-op) reds the cell — both
  sections keep the render's lines and have lost their paragraphs; M3,
  the restore before the fold, or after `git add`, reds the recipe pin;
  M4, the step's line removed from the handbook or the skill reds the
  checklist pin, as does the step placed after the cut's.

## Returned

- THE MASTER's STOPGAP: `release-cut.sh`'s D2 block (the restore after
  `just release cut`) is redundant once this lands; it is the master's
  file, outside this lane's zone.
- THE PER-DOMAIN CHANGELOGS: see "Considered and declined".
- THE DOCS' OTHER RELEASE LISTS (`openspec/FOLLOWUPS.md`, the queue): D1
  named `QUEUE.md` and `dispatch-queue.txt` too; they are the master's.
