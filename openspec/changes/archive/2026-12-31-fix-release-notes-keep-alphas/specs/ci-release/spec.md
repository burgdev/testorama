## ADDED Requirements

### Requirement: A pre-release section stands as its tag holds it

A pre-release cut SHALL put every EARLIER pre-release section of
`CHANGELOG.md` back as its own tag holds it — `vX.Y.Z-<pre>.N:CHANGELOG.md`,
the header and the body byte-equal — after git-cliff re-renders the file
and `scripts/changelog-prerelease.py fold` has kept the version's
pre-release sections, and before `git add CHANGELOG.md`, by
`scripts/changelog-prerelease.py restore --file CHANGELOG.md --except
<the version being cut>` (`just release cut <level> --pre <channel>`, the
justfile's `_release-cut`). (git-cliff renders the whole changelog from
commits at every cut and its body template prints pull-request-matched
commits alone, so a pre-release's hand-worded lines — its notes paragraph
and its lines without a pull request — live in the tagged file alone;
without the step they vanish at the next cut.) The section being cut
SHALL be left as the render and the fold made it. A pre-release section
whose tag the repository does not hold, or whose tagged file lacks the
section, SHALL stop the step with a message naming the tag, before
anything is written. The step SHALL run at a pre-release cut alone: the
stable cut's fold drops the pre-release sections by design ("Prerelease
flow"). The per-domain changelogs (`changelogs/*.md`) SHALL NOT be
restored: no hand-worded line lives in them (the release note is written
into `CHANGELOG.md`'s section alone).

#### Scenario: Two earlier alphas survive the next cut byte-equal
- **WHEN** a repository holds `v0.1.0-alpha.1` and `v0.1.0-alpha.2`, each
  tag's `CHANGELOG.md` carrying its section with the auto note, a
  hand-worded notes paragraph and a line without a pull request, and the
  file as the alpha.3 cut's render leaves it (both sections re-printed
  with their pull-request line alone, alpha.1's with no group at all)
  runs through the recipe's two steps, `fold --keep-version 0.1.0` then
  `restore --file CHANGELOG.md --except 0.1.0-alpha.3`
  (`cmd/devtool/changelog_restore_test.go`)
- **THEN** the alpha.1 and alpha.2 sections are byte-equal to their tags'
  (header, note, notes paragraph, every line, the compare link), the
  alpha.3 section is as the render wrote it, the preamble and the section
  order are unchanged, the step's one line names the two sections it
  restored, and a second run of the step changes no byte

#### Scenario: A tag is missing
- **WHEN** the step meets a pre-release section whose tag the repository
  does not hold (`v0.1.0-alpha.2` deleted)
- **THEN** it exits non-zero naming `v0.1.0-alpha.2` and writes nothing:
  the file is byte-identical to what the render left

#### Scenario: The cure reverted
- **WHEN** the `restore` call is gone from the justfile's `_release-cut`
  recipe (`TestReleaseCutRestoresEarlierPrereleaseSections`)
- **THEN** the pin fails: the recipe's steps are not fold < restore <
  `git add CHANGELOG.md`, the restore on the pre-release branch alone;
  the restore moved before the fold, or after `git add`, fails it the
  same way

#### Scenario: The step reads the working tree in place of the tag
- **WHEN** `restore` is made to take each section from the file as
  rendered instead of `git show <tag>:CHANGELOG.md` (the step a no-op)
- **THEN** the cell fails: both sections keep the render's line alone and
  have lost their notes paragraphs

### Requirement: The release checklist names the quiet-box run

Both places a cut is read from SHALL carry, BEFORE the cut's step in
each, the quiet-box run: the handbook's release checklist
(`DEVELOPMENT.md`, "Cutting a release") and the lane-master skill's
(`.agents/skills/lane-master/SKILL.md`, "The release checklist") — the
step the journey battery owes (`openspec/specs/journey-battery`: "The
quiet-box run SHALL be the same recipe in its strict form, run by hand on
a quiet box before a release"): `just scale quiet-box` green on a quiet
box, turbo off, the log named; or the owner's waiver in the ledger. Both
SHALL be prose: no recipe, no workflow and no lane law changes with them.

#### Scenario: A cut is read from the handbook or the skill
- **WHEN** a maintainer reads `DEVELOPMENT.md`'s "Cutting a release"
  section, or the master reads the lane-master skill's release checklist
- **THEN** each carries the step — `just scale quiet-box`, turbo off, the
  log named, or the owner's waiver in the ledger — before its cut step
  (`just release cut`); the step removed from either fails the pin
  (`cmd/devtool/release_checklist_test.go`), as does a step placed after
  the cut's
